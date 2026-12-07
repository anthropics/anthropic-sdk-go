package agenttoolset

import (
	"bufio"
	"cmp"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	anthropic "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/exitstack"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/worklease"
)

const (
	// bashTimeout is the default, and the most that the model can ask for.
	bashTimeout = 295 * time.Second
	// bashExitDrain is bounded because a background job can hold the pipe open.
	bashExitDrain = 200 * time.Millisecond
)

// credentialEnvPrefixes are the environment-variable namespaces stripped from
// the bash tool's spawned shell. The runner is typically started with
// ANTHROPIC_* credentials in its environment (API key, auth token, the
// environment key the SDK and the environment worker read); none of those
// belong in a model-controlled shell, so the whole namespace is dropped.
// PATH, HOME, locale, etc. are kept so the shell still behaves normally.
var credentialEnvPrefixes = []string{"ANTHROPIC_"}

// scrubbedEnviron returns os.Environ() with every credential-bearing variable
// (see credentialEnvPrefixes) removed, so the processes the bash and grep tools
// start do not get the runner's credentials.
func scrubbedEnviron() []string {
	src := os.Environ()
	out := make([]string, 0, len(src))
	for _, kv := range src {
		name := kv
		if i := strings.IndexByte(kv, '='); i >= 0 {
			name = kv[:i]
		}
		scrub := false
		for _, prefix := range credentialEnvPrefixes {
			if strings.HasPrefix(strings.ToUpper(name), prefix) {
				scrub = true
				break
			}
		}
		if !scrub {
			out = append(out, kv)
		}
	}
	return out
}

var ansi = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)

// BashSession is a persistent /bin/bash process. State (cwd, env, background
// jobs) survives across Exec calls.
type BashSession struct {
	// owner is set under the bash tool, where a restart replaces the shell and owner's read and grep reach the saved output.
	owner *AgentToolContext
	// endsWith kills the shell, and is guarded by the mutex of the bash tool.
	endsWith *exitstack.Stack
	// turn is held for the length of an Exec.
	turn chan struct{}

	mu     sync.Mutex
	closed bool
	// shell is nil until a command needs it, and stays after it has ended until a restart.
	shell *bashShell
	// savedDir is guarded by mu.
	savedDir string
}

var _ io.Closer = (*BashSession)(nil)

// NewBashSession starts bash in dir.
//
// env selects the base environment for the spawned shell. When nil the shell
// inherits the runner's environment minus its ANTHROPIC_* credentials (see
// scrubbedEnviron), so a model-issued command cannot read the API key / auth
// token / environment key out of its own environment. When non-nil it FULLY
// REPLACES that default — the mapping is used verbatim and is NOT merged with
// the scrubbed process environment. PS1/PS2/TERM are always overlaid on the
// chosen base so output stays clean and parseable regardless of the base.
// HISTFILE is always emptied so that a nested shell leaves history files alone,
// and BASH_ENV so that no startup file brings the credentials back.
func NewBashSession(dir string, env map[string]string) (*BashSession, error) {
	s := &BashSession{turn: make(chan struct{}, 1)}
	if err := s.startShell(dir, env); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *BashSession) startShell(dir string, env map[string]string) error {
	return s.startShellWithWatchdog(dir, env, startWatchdog)
}

func (s *BashSession) startShellWithWatchdog(dir string, env map[string]string, watchdog func(int, ...*os.File) *exec.Cmd) error {
	cmd := exec.Command("/bin/bash", "--noprofile", "--norc")
	cmd.Dir = dir
	// When env is nil, spawn the shell with the runner's environment minus
	// its ANTHROPIC_* credentials. When env is non-nil it FULLY REPLACES
	// that default — the mapping is used verbatim, nothing is merged in.
	base := scrubbedEnviron()
	if env != nil {
		base = make([]string, 0, len(env))
		for k, v := range env {
			base = append(base, k+"="+v)
		}
	}
	cmd.Env = append(base, "PS1=", "PS2=", "TERM=dumb", "HISTFILE=", "BASH_ENV=")
	cmd.SysProcAttr = newSessionAttr()
	// With pipes of its own, Wait does not wait for the output to end.
	stdout, shellStdout, stdoutErr := os.Pipe()
	stderr, shellStderr, stderrErr := os.Pipe()
	defer shellStdout.Close()
	defer shellStderr.Close()
	cmd.Stdout, cmd.Stderr = shellStdout, shellStderr
	stdin, err := cmd.StdinPipe()
	if err = errors.Join(stdoutErr, stderrErr, err); err == nil {
		err = cmd.Start()
	}
	if err != nil {
		_ = stdout.Close()
		_ = stderr.Close()
		return fmt.Errorf("start bash: %w", err)
	}
	_, _ = io.WriteString(stdin, bashSetup)

	sh := &bashShell{cmd: cmd, stdin: stdin, watchdog: watchdog(cmd.Process.Pid, stdout, stderr), drained: make(chan struct{}), exited: make(chan struct{})}
	go s.drain(sh, stdout, stderr)
	go func() {
		_ = cmd.Wait()
		close(sh.exited)
		sh.killAfterOutput()
	}()
	s.shell = sh
	return nil
}

// startWatchdog starts a process that kills group when this process dies, which ends its input.
// It keeps the pipes open until then, because SIGPIPE ends a writer and lets its parent go on.
func startWatchdog(group int, pipes ...*os.File) *exec.Cmd {
	cmd := exec.Command("/bin/bash", "--noprofile", "--norc", "-c", fmt.Sprint("read; kill -KILL -- -", group))
	return startWatchdogCommand(cmd, pipes...)
}

func startWatchdogCommand(cmd *exec.Cmd, pipes ...*os.File) *exec.Cmd {
	cmd.Dir, cmd.Env, cmd.SysProcAttr = "/", []string{}, newSessionAttr()
	for _, pipe := range pipes {
		if copied := duplicate(pipe); copied != nil {
			defer copied.Close()
			cmd.ExtraFiles = append(cmd.ExtraFiles, copied)
		}
	}
	stdin, err := cmd.StdinPipe()
	if err == nil {
		err = cmd.Start()
		if err != nil {
			_ = stdin.Close()
		}
	}
	if err != nil {
		slog.Default().Warn("Could not start bash watchdog; cleanup on parent-process exit is unavailable", slog.Any("error", err))
		return nil
	}
	return cmd
}

type bashShell struct {
	cmd      *exec.Cmd
	stdin    io.Writer
	watchdog *exec.Cmd // nil if it could not start
	drained  chan struct{}
	exited   chan struct{}
	killOnce sync.Once
	// run is guarded by the mutex of the session. It is nil between commands.
	run *bashRun
}

func (s *BashSession) drain(sh *bashShell, stdout, stderr *os.File) {
	defer close(sh.drained)
	var wg sync.WaitGroup
	wg.Go(func() {
		defer stdout.Close()
		s.drainStream(sh, stdout, func(run *bashRun) *bashStream { return &run.stdout })
	})
	wg.Go(func() {
		defer stderr.Close()
		buffered := bufio.NewReader(stderr)
		_, _ = buffered.ReadBytes(0)
		s.drainStream(sh, buffered, func(run *bashRun) *bashStream { return &run.stderr })
	})
	wg.Wait()
}

func (s *BashSession) drainStream(sh *bashShell, pipe io.Reader, streamOf func(*bashRun) *bashStream) {
	tmp := make([]byte, 32*1024)
	for {
		n, err := pipe.Read(tmp)
		s.mu.Lock()
		if sh.run != nil {
			sh.run.feed(streamOf(sh.run), tmp[:n])
		}
		s.mu.Unlock()
		if err != nil {
			return
		}
	}
}

func isClosed(ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

// kill leaves the pipes open for the processes that survive it.
func (sh *bashShell) kill() {
	sh.killOnce.Do(func() {
		// The group is first, because a process that reads from the shell goes on once the shell has ended.
		killGroup(sh.cmd.Process.Pid)
		_ = sh.cmd.Process.Kill()
		if sh.watchdog != nil {
			_ = sh.watchdog.Process.Kill()
			_ = sh.watchdog.Wait()
		}
		<-sh.exited
		sh.waitForOutput()
	})
}

// killAfterOutput is for a shell that has exited, whose last output can still be on its way through a job.
func (sh *bashShell) killAfterOutput() {
	sh.waitForOutput()
	sh.kill()
}

// Exec runs cmd in the persistent shell and returns its output and exit code.
// The output is stdout and then stderr, or stderr first if cmd failed. A
// timeout that is not positive uses the default of 295s.
//
// A timeout or a cancellation kills the shell and everything it started, and so
// does a command that ends the shell. The output so far is returned, with a
// line about a timeout after stderr.
//
// Output over 30,000 characters is cut, and ends with the path of a file that
// holds all of it until the next long output or Close.
func (s *BashSession) Exec(ctx context.Context, cmd string, timeout time.Duration) (string, int, error) {
	return s.exec(ctx, cmd, timeout, false)
}

func (s *BashSession) exec(ctx context.Context, cmd string, timeout time.Duration, restart bool) (out string, code int, err error) {
	if timeout <= 0 {
		timeout = bashTimeout
	}
	select {
	case s.turn <- struct{}{}:
		defer func() { <-s.turn }()
	case <-ctx.Done():
	}
	if restart && ctx.Err() == nil {
		_ = s.killShell()
		s.mu.Lock()
		s.shell = nil
		s.mu.Unlock()
		if cmd == "" {
			return "bash session restarted", 0, nil
		}
	}
	if err := ctx.Err(); err != nil {
		return "", -1, err
	}
	sh, run, err := s.newRun()
	if err != nil {
		return "", -1, err
	}
	// The write blocks while the shell is not reading, and fails only once it is gone.
	go io.WriteString(sh.stdin, run.script(cmd))

	timer := time.NewTimer(timeout)
	defer timer.Stop()
	var stderrEnd string
	select {
	case <-run.finished:
	case <-sh.exited:
		sh.killAfterOutput()
		code = sh.cmd.ProcessState.ExitCode()
		return s.endRun(sh, code, ""), code, ErrBashTerminated
	case <-ctx.Done():
		err = ctx.Err()
	case <-timer.C:
		err = ErrTimedOut
		stderrEnd = fmt.Sprintf("\ncommand timed out after %gs\n", timeout.Seconds())
	}

	if isClosed(run.finished) {
		return s.endRun(sh, run.stderr.status, ""), run.stderr.status, nil
	}
	// After SIGINT in `$(...)`, bash 5.1 and later still run the outer command, with that part empty.
	sh.kill()
	return s.endRun(sh, -1, stderrEnd), -1, err
}

func (sh *bashShell) waitForOutput() {
	select {
	case <-sh.drained:
	case <-time.After(bashExitDrain):
	}
}

func (s *BashSession) newRun() (*bashShell, *bashRun, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, nil, errBashClosed
	}
	if s.shell == nil {
		if err := s.startShell(s.owner.Workdir, s.owner.Env); err != nil {
			return nil, nil, err
		}
	} else if isClosed(s.shell.exited) {
		if s.owner == nil {
			return nil, nil, ErrBashTerminated
		}
		return nil, nil, errBashCommandNotRun
	}
	sh := s.shell
	sh.run = &bashRun{sentinel: newSentinel(), finished: make(chan struct{})}
	return sh, sh.run, nil
}

func (s *BashSession) endRun(sh *bashShell, code int, stderrEnd string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	run := sh.run
	sh.run = nil
	return run.output(code, stderrEnd, s.replaceSavedOutput)
}

type bashRun struct {
	sentinel string
	// finished is closed when the sentinel was read from both streams.
	finished       chan struct{}
	stdout, stderr bashStream
}

// With bashSetup, commands get the pipes from 30 and 31, numbers that scripts rarely use. They are copies of 10 and 11,
// where the shell saves 1 and 2 inside the braces, so the programs that it runs do not get them. The shell's own output drops
// what traps and `set -xv` print around a command, and the NUL ends what it printed at its start, such as a locale warning.
const bashSetup = `exec 10>&- 11>&-; { exec 30>&10 31>&11; } >/dev/null 2>&1; exec >/dev/null 2>&1; command printf '\0' >&31` + "\n"

func (r *bashRun) script(cmd string) string {
	// eval keeps most syntax errors from ending the shell, and its braces keep any of the command from running then.
	// A final backslash needs both newlines. The assignment keeps `set -e` from failing `false && x`.
	eval := `\builtin unset __ant_status; { \builtin eval '{ :` + "\n" + strings.ReplaceAll(cmd, "'", `'\''`) + "\n\n}\n__ant_status=$?'; }"
	// A command that reads stdin gets EOF. Redirecting both outputs restores them after an `exec >file`.
	// The status is 1 for a shell that ends here because it could not get its input back.
	run := eval + ` </dev/null >&30 2>&31; ! \builtin : "${__ant_status=$?}"`
	// After `set -m`, an interrupt drops the rest of the line. The split keeps a DEBUG trap from printing the sentinel.
	// The assignment fails in bash 5.3 after `a=(1`, as would every later one. `\builtin` skips functions and aliases.
	report := `\builtin printf '\n%s%s%d\n' ` + r.sentinel[:8] + " " + r.sentinel[8:]
	return run + "\n__ant_status=${__ant_status-$?} && " + report + ` "$__ant_status" >&31 && ` + report + " 0 >&30 || \\builtin exit\n"
}

func (r *bashRun) feed(stream *bashStream, b []byte) {
	if stream.ended {
		return
	}
	stream.feed(b, r.sentinel)
	if r.stdout.ended && r.stderr.ended {
		close(r.finished)
	}
}

// newSentinel returns a per-call completion marker carrying a random nonce so
// a command can't predict and emit it to spoof the exit-code framing.
func newSentinel() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return "__ANT_CMD_" + hex.EncodeToString(b) + "_DONE__"
}

// ErrTimedOut signals the command did not complete before the per-call
// deadline and was killed with the shell; the caller must restart the session.
var ErrTimedOut = errors.New("bash: command timed out")

// ErrBashTerminated signals the shell has ended; the caller must restart the session.
var ErrBashTerminated = errors.New("bash session terminated")

// errBashClosed is returned when Exec is called on a closed session.
var errBashClosed = errors.New("session closed")

// Close kills the shell and its background jobs, and removes the saved output.
// Safe to call multiple times.
func (s *BashSession) Close() error {
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
	return s.killShell()
}

func (s *BashSession) killShell() error {
	s.mu.Lock()
	sh := s.shell
	err := s.removeSavedOutput()
	s.mu.Unlock()

	if sh != nil {
		sh.kill()
	}
	return err
}

// BetaBashTool returns an anthropic.BetaTool backed by a persistent bash
// session rooted at env.Workdir. The session is created lazily on first use and
// persists across calls; the returned tool implements io.Closer. Once the shell
// has ended, every call is refused until one passes restart. Under a session
// tool runner, each session thread has its own shell.
//
// bash is the one explicitly-unrestricted tool in the set — it runs /bin/bash
// directly and ignores the AgentToolContext path policy (Workdir/AllowedRoots/
// ReadOnlyRoots). Run it inside a sandbox you control.
func BetaBashTool(env *AgentToolContext) anthropic.BetaTool {
	return &bashTool{env: env, sessions: map[string]*BashSession{}}
}

type bashTool struct {
	env *AgentToolContext
	mu  sync.Mutex
	// sessions has a shell for each session thread, and one under "" for calls from outside a runner.
	sessions map[string]*BashSession
}

func (t *bashTool) Name() string { return "bash" }

func (t *bashTool) Description() string {
	return "Run a bash command in a persistent shell. State (cwd, env vars) persists across calls."
}

func (t *bashTool) InputSchema() anthropic.BetaToolInputSchemaParam {
	return objectSchema(map[string]any{
		"command":    prop("string", "The command to run"),
		"restart":    prop("boolean", "Restart the persistent shell before running"),
		"timeout_ms": prop("integer", "Per-call timeout in milliseconds"),
	})
}

func (t *bashTool) Execute(ctx context.Context, raw json.RawMessage) ([]anthropic.BetaToolResultBlockParamContentUnion, error) {
	if err := rejectUnrestrictedPaths(t.env); err != nil {
		return nil, err
	}
	content, isErr := t.run(ctx, raw)
	if isErr {
		return nil, &ToolError{Content: content}
	}
	return textResult(content), nil
}

// session fails if ctx is done, because the shell may by then belong to a later call.
func (t *bashTool) session(ctx context.Context, thread *exitstack.Stack) (*BashSession, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	name := cmp.Or(thread, &exitstack.Stack{}).Name
	s := t.sessions[name]
	if s == nil {
		s = &BashSession{owner: t.env, turn: make(chan struct{}, 1)}
		t.sessions[name] = s
	}
	if s.endsWith != thread {
		s.endsWith = thread
		thread.Push(func() { _ = s.killShell() })
	}
	return s, nil
}

func (t *bashTool) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	var errs []error
	for _, s := range t.sessions {
		errs = append(errs, s.Close())
	}
	clear(t.sessions)
	return errors.Join(errs...)
}

const (
	bashHowToRestart = "Call bash with restart set to true to start a new one. " +
		"It starts in the original working directory, without the old shell's variables, activated environments and background jobs."
	bashShellGone = "[The shell is gone. " + bashHowToRestart + "]"
)

var errBashCommandNotRun = errors.New("[This command did not run, because the shell is gone. " + bashHowToRestart + "]")

func (t *bashTool) run(ctx context.Context, raw json.RawMessage) (string, bool) {
	var in anthropic.BetaManagedAgentsAgentToolset20260401BashInput
	if err := json.Unmarshal(raw, &in); err != nil {
		return errorf("invalid bash input: %v", err)
	}
	if in.Command == "" && !in.Restart {
		return errorf("bash: command is required")
	}
	sess, err := t.session(ctx, exitstack.FromContext(ctx))
	if err != nil {
		return errorf("bash: %v", err)
	}
	timeout := bashTimeout
	if in.TimeoutMs > 0 && in.TimeoutMs < timeout.Milliseconds() {
		timeout = time.Duration(in.TimeoutMs) * time.Millisecond
	}

	out, code, err := sess.exec(ctx, in.Command, timeout, in.Restart)
	switch {
	case err == ErrTimedOut || err == ErrBashTerminated:
		out = cmp.Or(out, "(no output)") + "\n" + bashShellGone
	case err == errBashCommandNotRun:
		return err.Error(), true
	case err != nil:
		return errorf("bash: %v", err)
	case code != 0:
		out = cmp.Or(out, "(no output)")
	}

	if lease, ok := worklease.FromContext(ctx); ok && in.Command != "" {
		if note := lease.SaveMemoryFiles(ctx); note != "" {
			out = cmp.Or(out, "(no output)") + "\n" + note
		}
	}
	return out, code != 0
}
