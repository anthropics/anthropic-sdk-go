package agenttoolset

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	anthropic "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/exitstack"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/securefs"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/secureprocess"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/worklease"
)

const (
	// bashTimeout is the default, and the most that the model can ask for.
	bashTimeout      = 295 * time.Second
	bashStartTimeout = 30 * time.Second
	// bashDefaultPath is where bash looks for programs without a PATH.
	bashDefaultPath = "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
	// bashMaxTimeout is the most that secureprocess takes.
	bashMaxTimeout = (1<<31 - 1) * time.Millisecond
)

// BashSession is a persistent /bin/bash process. State (cwd, env, background
// jobs) survives across Exec calls.
type BashSession struct {
	// owner is set under the bash tool, where a restart replaces the shell and owner's read and grep reach the saved output.
	owner *AgentToolContext
	// endsWith kills the shell, and is guarded by the mutex of the bash tool.
	endsWith *exitstack.Stack
	// turn is held for the length of an Exec.
	turn chan struct{}
	// isSetUp says that shell has run bashSetup, and is guarded by turn.
	isSetUp bool

	mu     sync.Mutex
	closed bool
	// shell is nil until a command needs it, and stays after it has ended until a restart.
	shell *secureprocess.Session
	// saved is guarded by mu. It is nil while there is no saved output.
	saved    *securefs.OwnedRoot
	savedDir string
}

var _ io.Closer = (*BashSession)(nil)

// NewBashSession starts bash in dir.
//
// env selects the base environment for the spawned shell. When nil the shell
// inherits the runner's environment minus its ANTHROPIC_* credentials, so a
// model-issued command cannot read the API key / auth token / environment key
// out of its own environment. When non-nil it FULLY REPLACES that default — the
// mapping is NOT merged with the scrubbed process environment. Either way, the
// empty and relative entries of PATH and of the loader's variables, such as
// LD_LIBRARY_PATH, are left out. PS1/PS2/TERM are always overlaid on the chosen base so output
// stays clean regardless of the base.
// HISTFILE is always emptied so that a nested shell leaves history files alone,
// and BASH_ENV so that no startup file brings the credentials back. PWD is
// always dir.
func NewBashSession(dir string, env map[string]string) (*BashSession, error) {
	s := &BashSession{turn: make(chan struct{}, 1)}
	var err error
	if s.shell, err = startBash(dir, env); err != nil {
		return nil, err
	}
	return s, nil
}

func startBash(dir string, env map[string]string) (*secureprocess.Session, error) {
	workdir, err := securefs.Trust(dir)
	if err != nil {
		return nil, fmt.Errorf("start bash: %w", err)
	}
	own := map[string]string{"PWD": workdir.Value(), "PS1": "", "PS2": "", "TERM": "dumb", "HISTFILE": "", "BASH_ENV": ""}
	var credentials []string
	for _, pair := range os.Environ() {
		if name, _, _ := strings.Cut(pair, "="); strings.HasPrefix(strings.ToUpper(name), "ANTHROPIC_") {
			credentials = append(credentials, name)
		}
	}
	vars := secureprocess.HostWithout(credentials, own)
	if env != nil {
		all := map[string]string{"PATH": bashDefaultPath}
		maps.Copy(all, env)
		maps.Copy(all, own)
		vars = secureprocess.Exactly(all)
	}
	programs := secureprocess.ProgramsNotInside(nil)
	bash, err := programs.At("/bin/bash")
	if runtime.GOOS == "windows" {
		bash, err = programs.At(`C:\bin\bash.exe`)
	}
	if err != nil {
		return nil, fmt.Errorf("start bash: %w", err)
	}
	shell, err := secureprocess.StartSession(bash, secureprocess.Args{}.Literal("--noprofile --norc"), vars, workdir)
	if err != nil {
		return nil, fmt.Errorf("start bash: %w", err)
	}
	return shell, nil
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
	timeout = min(max(timeout, time.Millisecond), bashMaxTimeout)
	select {
	case s.turn <- struct{}{}:
		defer func() { <-s.turn }()
	case <-ctx.Done():
	}
	if restart && ctx.Err() == nil {
		_ = s.killShell()
		s.mu.Lock()
		s.shell = nil
		s.isSetUp = false
		s.mu.Unlock()
		if cmd == "" {
			return "bash session restarted", 0, nil
		}
	}
	if err := ctx.Err(); err != nil {
		return "", -1, err
	}
	shell, err := s.liveShell()
	if err != nil {
		return "", -1, err
	}
	if !s.isSetUp {
		// The answer has what the shell printed at its start, such as a locale warning.
		setup := func(marker string) string { return bashSetup + "; " + bashReport(marker, "0") + "\n" }
		if _, err := shell.Exchange(ctx, setup, 0, bashStartTimeout); err != nil {
			shell.Close()
			return "", -1, cmp.Or(ctx.Err(), fmt.Errorf("start bash: %w", err))
		}
		s.isSetUp = true
	}
	script := func(marker string) string { return bashScript(cmd, marker) }
	answer, err := shell.Exchange(ctx, script, bashSavedOutputBytes, timeout)
	if err == nil {
		if code, err = strconv.Atoi(answer.Rest); err != nil {
			code = -1
		}
		return s.output(answer.Stdout+answer.StdoutHead, answer.Stderr+answer.StderrHead, answer.Truncated, code), code, nil
	}

	var stopped *secureprocess.Error
	errors.As(err, &stopped)
	stderr := stopped.Stderr
	code = -1
	switch stopped.Code {
	case secureprocess.TimedOut:
		stderr += fmt.Sprintf("\ncommand timed out after %gs\n", timeout.Seconds())
		err = ErrTimedOut
	case secureprocess.Aborted:
		err = ctx.Err()
	case secureprocess.UnexpectedExit:
		code = stopped.ExitCode
		err = ErrBashTerminated
	default:
		err = ErrBashTerminated
	}
	return s.output(stopped.Output, stderr, false, code), code, err
}

func (s *BashSession) liveShell() (shell *secureprocess.Session, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case s.closed:
		return nil, errBashClosed
	case s.shell == nil:
		s.shell, err = startBash(s.owner.Workdir, s.owner.Env)
	case s.shell.Closed() && s.owner == nil:
		return nil, ErrBashTerminated
	case s.shell.Closed():
		return nil, errBashCommandNotRun
	}
	return s.shell, err
}

// Commands get the pipes from 30 and 31, numbers that scripts rarely use. They are copies of 10 and 11, where the shell
// saves 1 and 2 inside the braces, so the programs that it runs do not get them. The shell's own output drops what traps
// and `set -xv` print around a command.
const bashSetup = "exec 10>&- 11>&-; { exec 30>&10 31>&11; } >/dev/null 2>&1; exec >/dev/null 2>&1"

func bashScript(cmd, marker string) string {
	// eval keeps most syntax errors from ending the shell, and its braces keep any of the command from running then.
	// A final backslash needs both newlines. The assignment keeps `set -e` from failing `false && x`.
	eval := `\builtin unset __ant_status; { \builtin eval '{ :` + "\n" + strings.ReplaceAll(cmd, "'", `'\''`) + "\n\n}\n__ant_status=$?'; }"
	// A command that reads stdin gets EOF. Redirecting both outputs restores them after an `exec >file`.
	// The status is 1 for a shell that ends here because it could not get its input back.
	run := eval + ` </dev/null >&30 2>&31; ! \builtin : "${__ant_status=$?}"`
	// After `set -m`, an interrupt drops the rest of the line.
	// The assignment fails in bash 5.3 after `a=(1`, as would every later one.
	return run + "\n__ant_status=${__ant_status-$?} && " + bashReport(marker, `"$__ant_status"`) + " || \\builtin exit\n"
}

func bashReport(marker, status string) string {
	// The split keeps a DEBUG trap from printing the marker. `\builtin` skips functions and aliases.
	report := `\builtin printf '%s%s%d\n' ` + marker[:8] + " " + marker[8:] + " " + status
	return report + " >&31 && " + report + " >&30"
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
	shell := s.shell
	err := s.removeSavedOutput()
	s.mu.Unlock()

	if shell != nil {
		shell.Close()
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
