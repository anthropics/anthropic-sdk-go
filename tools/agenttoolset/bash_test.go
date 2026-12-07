//go:build !windows

package agenttoolset

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	anthropic "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/exitstack"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/testutil"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/worklease"
	"github.com/stretchr/testify/require"
)

func newBashTool(t *testing.T, dir string) anthropic.BetaTool {
	t.Helper()
	tool := BetaBashTool(&AgentToolContext{Workdir: dir})
	t.Cleanup(func() {
		if c, ok := tool.(io.Closer); ok {
			_ = c.Close()
		}
	})
	return tool
}

func runBash(t *testing.T, tool anthropic.BetaTool, command string) string {
	t.Helper()
	out, isErr := runTool(t, tool, mustJSON(t, map[string]any{"command": command}))
	require.False(t, isErr, "output=%q", out)
	return out
}

func cancelOnFile(t *testing.T, path string) context.Context {
	ctx, cancel := context.WithCancel(t.Context())
	go func() {
		defer cancel()
		for ctx.Err() == nil {
			if _, err := os.Stat(path); err == nil {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()
	return ctx
}

func restartBash(t *testing.T, tool anthropic.BetaTool) {
	t.Helper()
	out, _ := runTool(t, tool, []byte(`{"restart":true}`))
	require.Equal(t, "bash session restarted", out)
}

func startJob(t *testing.T, tool anthropic.BetaTool) string {
	t.Helper()
	return runBash(t, tool, "sleep 60 & echo $!")
}

func cancelBash(t *testing.T, tool anthropic.BetaTool, command string) {
	t.Helper()
	running := filepath.Join(t.TempDir(), "running")

	_, err := tool.Execute(cancelOnFile(t, running), mustJSON(t, map[string]any{"command": "(sleep 0.3; : >'" + running + "') & " + command}))

	require.EqualError(t, err, "bash: context canceled")
}

func requireGone(t *testing.T, pids ...string) {
	t.Helper()
	require.Eventually(t, func() bool {
		states, _ := exec.Command("ps", "-o", "stat=", "-p", strings.Join(pids, ",")).Output()
		return strings.Trim(string(states), "Z\n") == ""
	}, 10*time.Second, 20*time.Millisecond)
}

func TestBashSessionPersistence(t *testing.T) {
	tool := newBashTool(t, t.TempDir())

	tests := []struct {
		description string
		command     string
		want        string
	}{
		{
			description: "first command exports a variable into the persistent shell environment",
			command:     "export FOO=bar; echo set",
			want:        "set",
		},
		{
			description: "second command in the same session can read the variable exported by the first",
			command:     "echo $FOO",
			want:        "bar",
		},
		{
			description: "changing directory persists so a later pwd reflects the new location",
			command:     "cd /tmp && pwd",
			want:        "/tmp",
		},
		{
			description: "subsequent pwd without cd still reports /tmp confirming cwd survived across calls",
			command:     "pwd",
			want:        "/tmp",
		},
	}

	for _, tc := range tests {
		t.Run(tc.description, func(t *testing.T) {
			out, isErr := runTool(t, tool, mustJSON(t, map[string]any{"command": tc.command}))
			require.False(t, isErr, "unexpected error output: %q", out)
			require.Equal(t, tc.want, strings.TrimSpace(out))
		})
	}
}

func TestBashNoHistoryExpansion(t *testing.T) {
	tool := newBashTool(t, t.TempDir())

	tests := []struct {
		description string
		command     string
		want        string
	}{
		{
			description: "first command gives the shell a previous command to refer to",
			command:     "echo first",
			want:        "first",
		},
		{
			description: "a double exclamation mark is not replaced by the previous command",
			command:     `echo "All done!!"`,
			want:        "All done!!",
		},
		{
			description: "a shebang in double quotes is written to the file unchanged",
			command:     `echo "#!/bin/bash" > x.sh && cat x.sh`,
			want:        "#!/bin/bash",
		},
		{
			description: "an unquoted !$ is not replaced by the last word of the previous command",
			command:     "echo !$",
			want:        "!$",
		},
	}

	for _, tc := range tests {
		t.Run(tc.description, func(t *testing.T) {
			out, isErr := runTool(t, tool, mustJSON(t, map[string]any{"command": tc.command, "timeout_ms": 5000}))
			require.False(t, isErr, "unexpected error output: %q", out)
			require.Equal(t, tc.want, strings.TrimSpace(out))
		})
	}
}

func TestBashNoTabCompletion(t *testing.T) {
	work := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(work, "only-file.txt"), nil, 0o644))
	tool := newBashTool(t, work)

	tests := []struct {
		description string
		command     string
		want        string
	}{
		{
			description: "a tab inside quotes reaches the command",
			command:     "printf 'a\tb\\n'",
			want:        "a\tb",
		},
		{
			description: "a heredoc line starting with a tab keeps it and gains no file name",
			command:     "cat <<'EOF'\nall:\n\tgo build\nEOF",
			want:        "all:\n\tgo build",
		},
		{
			description: "a tab between words separates them",
			command:     "echo\tsep",
			want:        "sep",
		},
	}

	for _, tc := range tests {
		t.Run(tc.description, func(t *testing.T) {
			out, isErr := runTool(t, tool, mustJSON(t, map[string]any{"command": tc.command, "timeout_ms": 5000}))
			require.False(t, isErr, "unexpected error output: %q", out)
			require.Equal(t, tc.want, strings.TrimSpace(out))
		})
	}
}

func TestBashNoHistoryFile(t *testing.T) {
	home := t.TempDir()
	histFile := filepath.Join(home, ".bash_history")
	const seeded = "echo from-the-operator\n"
	require.NoError(t, os.WriteFile(histFile, []byte(seeded), 0o644))

	sess, err := NewBashSession(t.TempDir(), map[string]string{"HOME": home})
	require.NoError(t, err)
	t.Cleanup(func() { _ = sess.Close() })

	t.Run("the shell does not load the history file", func(t *testing.T) {
		out, code, err := sess.Exec(context.Background(), "history", 5*time.Second)
		require.NoError(t, err)
		require.Equal(t, 0, code)
		require.NotContains(t, out, "from-the-operator")
	})

	t.Run("the shell does not save to the history file when it exits", func(t *testing.T) {
		_, _, err := sess.Exec(context.Background(), "exit 0", 5*time.Second)
		require.ErrorIs(t, err, ErrBashTerminated)

		got, err := os.ReadFile(histFile)
		require.NoError(t, err)
		require.Equal(t, seeded, string(got))
	})
}

func TestBashDoesNotPassOnHistfile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HISTFILE", filepath.Join(home, "history"))

	runBash(t, newBashTool(t, home), "echo true | bash --norc -i")

	require.NoFileExists(t, filepath.Join(home, "history"))
}

func TestBashDoesNotReadBashEnv(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "env"), []byte("export ANTHROPIC_API_KEY=key"), 0o644))
	t.Setenv("BASH_ENV", filepath.Join(dir, "env"))

	require.Equal(t, "[]", runBash(t, newBashTool(t, dir), "echo [$ANTHROPIC_API_KEY]"))
}

func TestBashRestart(t *testing.T) {
	tool := newBashTool(t, t.TempDir())

	_, isErr := runTool(t, tool, mustJSON(t, map[string]any{"command": "export GONE=1"}))
	require.False(t, isErr)

	out, isErr := runTool(t, tool, mustJSON(t, map[string]any{"restart": true, "command": "echo [$GONE]"}))
	require.False(t, isErr, "output=%q", out)
	require.Equal(t, "[]", strings.TrimSpace(out), "variable should be unset after restart")
}

const shellGone = "[The shell is gone. Call bash with restart set to true to start a new one. " +
	"It starts in the original working directory, without the old shell's variables, activated environments and background jobs.]"

const commandNotRun = "[This command did not run, because the shell is gone. Call bash with restart set to true to start a new one. " +
	"It starts in the original working directory, without the old shell's variables, activated environments and background jobs.]"

func TestBashResults(t *testing.T) {
	longLine := strings.Repeat("é'\"$`\\!\x03\x04\x10\x15\x17", 5000)
	tests := []struct {
		description string
		command     string
		want        string
		wantErr     bool
		keepsShell  bool
	}{
		{"a non-zero exit is an error with only the output", "echo out; (exit 7)", "out", true, true},
		{"a silent failure says so", "false", "(no output)", true, true},
		{"stdout is first after a success", "echo a; echo b >&2; echo c", "a\nc\n\nb", false, true},
		{"stderr is first after a failure", "echo a; echo b >&2; echo c; false", "b\n\na\nc", true, true},
		{"stderr alone follows a newline after a success", "echo err >&2", "\nerr", false, true},
		{"stderr alone is the error of a failure", "echo err >&2; false", "err", true, true},
		{"there is no terminal to page to or read from", "[ -t 1 ] || read line 2>/dev/null </dev/tty || echo out", "out", false, true},
		{"a carriage return is kept", `printf 'a\r\nb\rc'`, "a\r\nb\rc", false, true},
		{"each invalid byte is replaced", `printf 'a\xff\xfeb'`, "a\uFFFD\uFFFDb", false, true},
		{"a command killed by SIGINT does not hang", "sh -c 'kill -INT $$'; echo -n", "", false, true},
		{"redirected output does not hide the end of the command", "exec >/dev/null 2>&1 31>&1; echo hidden", "", false, true},
		{"programs do not get the spare descriptors of the shell", "sh -c '[ -e /dev/fd/30 ] || [ -e /dev/fd/31 ]' || echo out", "out", false, true},
		{"a low limit of open files keeps the shell", "ulimit -n 20; echo out; false", "out", true, true},
		{"a shell that lost its input is an error", `echo out; exec 2>/dev/null; for fd in {3..40}; do eval "exec $fd>&-"; done; false`, "out", true, false},
		{"a long line of special characters arrives unchanged", "cat <<'EOF' | wc -c | tr -d ' '\n" + longLine + "\nEOF", "65001", false, true},
		{"a carriage return does not end a comment", "echo out # x\recho hidden", "out", false, true},
		{"exit keeps the output", "echo out; echo err >&2; exit 3", "err\n\nout", true, false},
		{"exit 0 is not an error", "echo out; exit 0", "out", false, false},
		{"a silent exit says so", "exit 0", "(no output)", false, false},
		{"exit is noticed while a background job holds the output open", "sleep 60 & echo out; exit 3", "out", true, false},
		{"errexit keeps the output", "set -e; echo out; false; echo unreached", "out", true, false},
		{"errexit spares a failure that it is meant to ignore", "set -e; false && echo unreached", "(no output)", true, true},
		{"the exit code does not depend on IFS", "IFS=1; (exit 10)", "(no output)", true, true},
		{"a final backslash continues nothing", "echo out \\", "out", false, true},
		{"a function named printf does not hide the end of the command", "printf() { :; }; echo out", "out", false, true},
		{"a RETURN trap fires once", "f() { trap 'echo out' RETURN; }; f", "out", false, true},
		{"an EXIT trap can explain errexit", "set -e; trap 'echo why' EXIT; false", "why", true, false},
		{"a comment alone is a command", "# nothing", "", false, true},
		{"the watchdog is not a job", "jobs; wait; echo $!", "", false, true},
		{"a killed shell is an error", "echo out; kill -9 $$", "out", true, false},
		{"a timeout keeps the output", "echo out; echo err >&2; sleep 60; echo unreached", "err\n\ncommand timed out after 2.5s\n\nout", true, false},
	}
	for _, tc := range tests {
		t.Run(tc.description, func(t *testing.T) {
			tool := newBashTool(t, t.TempDir())
			runBash(t, tool, "export KEPT=true")

			out, isErr := runTool(t, tool, mustJSON(t, map[string]any{"command": tc.command, "timeout_ms": 2500}))

			if !tc.keepsShell {
				tc.want += "\n" + shellGone
			}
			require.Equal(t, tc.want, out)
			require.Equal(t, tc.wantErr, isErr)
			if !tc.keepsShell {
				restartBash(t, tool)
			}
			require.Equal(t, fmt.Sprint(tc.keepsShell, "\n\nerr"), runBash(t, tool, "echo ${KEPT-false}; echo err >&2"))
		})
	}
}

func TestBashSyntaxErrorKeepsTheShell(t *testing.T) {
	for _, command := range []string{"if then", "echo 'open", "}", "cat <<EOF |"} {
		t.Run(command, func(t *testing.T) {
			tool := newBashTool(t, t.TempDir())
			runBash(t, tool, "KEPT=true")

			out, isErr := runTool(t, tool, mustJSON(t, map[string]any{"command": command, "timeout_ms": 20_000}))

			require.True(t, isErr)
			require.Regexp(t, "syntax error|unexpected EOF", out)
			require.Equal(t, "true", runBash(t, tool, "echo $KEPT"))
		})
	}
}

func TestBashRunsNothingOfAMalformedCommand(t *testing.T) {
	for _, end := range []string{" &&", " |", "\necho )", "; cat <<EOF", "\nif true; then", "\necho 'open", "\necho $(", "\na=(1 2", "\na+=(1", "\ndeclare -A a=([k]=1", "\nf() { a=(1"} {
		t.Run(end, func(t *testing.T) {
			work := t.TempDir()
			tool := newBashTool(t, work)

			_, isErr := runTool(t, tool, mustJSON(t, map[string]any{"command": ": >ran" + end, "timeout_ms": 20_000}))

			require.True(t, isErr)
			require.NoFileExists(t, filepath.Join(work, "ran"))
			next, _ := runTool(t, tool, []byte(`{"command":"X=set; echo $X"}`))
			require.Contains(t, []string{"set", commandNotRun}, next)
		})
	}
}

func TestBashRunsNothingMoreOfACommandAfterAFailedExpansion(t *testing.T) {
	for _, line := range []string{"X=${a.b}", "echo $((1/0))", "shopt -s failglob; echo *.missing"} {
		t.Run(line, func(t *testing.T) {
			work := t.TempDir()

			_, isErr := runTool(t, newBashTool(t, work), mustJSON(t, map[string]any{"command": line + "\n: >ran"}))

			require.True(t, isErr)
			require.NoFileExists(t, filepath.Join(work, "ran"))
		})
	}
}

func TestBashRunsCommandsAfterAFunctionOrAliasHidesABuiltin(t *testing.T) {
	for _, name := range []string{"eval", "command", "unset", "printf", "exit"} {
		for _, hide := range []string{name + "() { :; }", "shopt -s expand_aliases; alias " + name + "=:"} {
			t.Run(hide, func(t *testing.T) {
				tool := newBashTool(t, t.TempDir())
				runBash(t, tool, hide)

				out, isErr := runTool(t, tool, []byte(`{"command":"echo out; false","timeout_ms":5000}`))

				require.True(t, isErr)
				require.Equal(t, "out", out)
			})
		}
	}
}

func TestBashKeepsTrapsAndArgumentsBetweenCalls(t *testing.T) {
	tool := newBashTool(t, t.TempDir())
	runBash(t, tool, "trap 'echo failed' ERR; set -- kept; declare X=kept")

	require.Equal(t, "failed\nkept kept", runBash(t, tool, "false; echo $1 $X"))
}

func TestBashAllexportDoesNotExportTheCommand(t *testing.T) {
	tool := newBashTool(t, t.TempDir())
	runBash(t, tool, "set -a")

	require.Equal(t, "0", runBash(t, tool, "env | grep -c 'text of the command' || :"))
}

func TestBashReadsTheExitCodeUnderATrace(t *testing.T) {
	for _, trace := range []string{"set -x", "trap 'echo $BASH_COMMAND' DEBUG"} {
		sess, err := NewBashSession(t.TempDir(), nil)
		require.NoError(t, err)
		t.Cleanup(func() { _ = sess.Close() })

		out, code, err := sess.Exec(context.Background(), trace+"; (exit 3)", 0)

		require.NoError(t, err)
		require.Equal(t, 3, code)
		require.NotContains(t, out, "__ANT_CMD_")
	}
}

func TestBashReturnsOnlyWhatTheCommandPrintsToStderr(t *testing.T) {
	t.Setenv("LC_ALL", "no_SUCH.locale")
	tool := newBashTool(t, t.TempDir())

	require.Equal(t, "out", runBash(t, tool, "echo out"))
	runBash(t, tool, "set -xv")
	require.NotContains(t, runBash(t, tool, "true"), "printf")
}

func TestBashRefusesEveryCommandAfterTheShellEndedUntilARestart(t *testing.T) {
	for name, end := range map[string]func(*testing.T, anthropic.BetaTool){
		"timeout": func(t *testing.T, tool anthropic.BetaTool) {
			runTool(t, tool, []byte(`{"command":"sleep 60","timeout_ms":100}`))
		},
		"cancellation": func(t *testing.T, tool anthropic.BetaTool) { cancelBash(t, tool, "sleep 60") },
		"exit":         func(t *testing.T, tool anthropic.BetaTool) { runBash(t, tool, "exit") },
		"killed": func(t *testing.T, tool anthropic.BetaTool) {
			shell := runBash(t, tool, "echo $$")
			require.NoError(t, exec.Command("kill", "-9", shell).Run())
			require.Eventually(t, func() bool { return exec.Command("kill", "-0", shell).Run() != nil }, 10*time.Second, 20*time.Millisecond)
		},
	} {
		for input, want := range map[string]string{
			`{"command":"echo out","restart":true}`: "out",
			`{"restart":true}`:                      "bash session restarted",
		} {
			t.Run(name+"/"+input, func(t *testing.T) {
				t.Parallel()
				work := t.TempDir()
				tool := newBashTool(t, work)
				end(t, tool)

				for range 2 {
					_, err := tool.Execute(t.Context(), []byte(`{"command":": >ran"}`))
					require.EqualError(t, err, commandNotRun)
				}
				_, err := tool.Execute(t.Context(), []byte(`{}`))
				require.EqualError(t, err, "bash: command is required")
				out, isErr := runTool(t, tool, []byte(input))

				require.False(t, isErr)
				require.Equal(t, want, out)
				require.Equal(t, "after", runBash(t, tool, "echo after"))
				require.NoFileExists(t, filepath.Join(work, "ran"))
			})
		}
	}
}

func TestBashEndedShellOfOneSessionDoesNotRefuseAnother(t *testing.T) {
	tool := newBashTool(t, t.TempDir())
	first := &exitstack.Stack{Name: "first/"}
	_, err := tool.Execute(exitstack.NewContext(t.Context(), first), []byte(`{"command":"true"}`))
	require.NoError(t, err)
	first.Close()

	_, err = tool.Execute(exitstack.NewContext(t.Context(), &exitstack.Stack{Name: "second/"}), []byte(`{"command":"true"}`))

	require.NoError(t, err)
}

func TestBashKillsTheJobsOfAShellThatEnded(t *testing.T) {
	for _, end := range []string{"exit", "kill -9 $$", "set -e; false", "kill 0"} {
		t.Run(end, func(t *testing.T) {
			tool := newBashTool(t, t.TempDir())
			job := runBash(t, tool, "(trap '' TERM; : >ignores; sleep 60) & until [ -e ignores ]; do sleep 0.01; done; echo $!")

			runTool(t, tool, mustJSON(t, map[string]any{"command": end}))

			requireGone(t, job)
		})
	}
}

// TestBashWorker is the process that other tests start. It runs each line of BASH_TEST_COMMANDS in a new shell.
func TestBashWorker(t *testing.T) {
	tool := newBashTool(t, ".")
	for command := range strings.Lines(os.Getenv("BASH_TEST_COMMANDS")) {
		runTool(t, tool, mustJSON(t, map[string]any{"command": command, "restart": true}))
	}
}

func newBashWorker(work, commands string, launcher ...string) *exec.Cmd {
	args := append(launcher, os.Args[0], "-test.run=^TestBashWorker$")
	worker := exec.Command(args[0], args[1:]...)
	worker.Dir, worker.Env = work, append(os.Environ(), "BASH_TEST_COMMANDS="+commands)
	return worker
}

func TestBashCommandDiesWithTheWorker(t *testing.T) {
	for name, sign := range map[string]int{"process": 1, "group": -1} {
		t.Run(name, func(t *testing.T) {
			work := t.TempDir()
			worker := newBashWorker(work, "sleep 60 & echo $$ $! >pids; : >running; wait")
			worker.SysProcAttr = newSessionAttr()
			require.NoError(t, worker.Start())
			<-cancelOnFile(t, filepath.Join(work, "running")).Done()

			require.NoError(t, syscall.Kill(sign*worker.Process.Pid, syscall.SIGKILL))
			_ = worker.Wait()

			pids, err := os.ReadFile(filepath.Join(work, "pids"))
			require.NoError(t, err)
			requireGone(t, strings.Fields(string(pids))...)
		})
	}
}

func TestBashCommandGetsNoSIGPIPEWhenTheWorkerDies(t *testing.T) {
	work := t.TempDir()
	worker := newBashWorker(work, `pgrep -f "KILL -- -$$\$" >watchdog; kill -STOP $(<watchdog); echo $$ >pid; : >running; yes >&2 || : >continued`)
	worker.Env = append(worker.Env, "TMPDIR="+work)
	require.NoError(t, worker.Start())
	<-cancelOnFile(t, filepath.Join(work, "running")).Done()

	require.NoError(t, worker.Process.Kill())
	_ = worker.Wait()
	time.Sleep(300 * time.Millisecond)
	require.NoError(t, exec.Command("bash", "-c", `kill -CONT $(<"$0")`, filepath.Join(work, "watchdog")).Run())

	shell, err := os.ReadFile(filepath.Join(work, "pid"))
	require.NoError(t, err)
	requireGone(t, strings.TrimSpace(string(shell)))
	require.NoFileExists(t, filepath.Join(work, "continued"))
}

func TestBashProcessThatSurvivesTheKillCanStillPrint(t *testing.T) {
	work := t.TempDir()

	runTool(t, newBashTool(t, work), mustJSON(t, map[string]any{"command": `set -m; : >"made_$(sleep 1; echo log >&2; echo all)" & wait`, "timeout_ms": 200}))

	require.Eventually(t, func() bool {
		made, _ := filepath.Glob(filepath.Join(work, "made_*"))
		return len(made) > 0
	}, 5*time.Second, 10*time.Millisecond)
	require.FileExists(t, filepath.Join(work, "made_all"))
}

func TestBashLeavesNoZombiesWhenTheWorkerIsPID1(t *testing.T) {
	asPID1 := []string{"unshare", "--map-root-user", "--pid", "--fork", "--mount-proc"}
	if exec.Command(asPID1[0], append(asPID1[1:], "true")...).Run() != nil {
		t.Skip("needs a PID namespace")
	}
	work := t.TempDir()

	require.NoError(t, newBashWorker(work, "true\nexit\nsleep 0.5; ps -eo stat= >states", asPID1...).Run())

	states, err := os.ReadFile(filepath.Join(work, "states"))
	require.NoError(t, err)
	require.NotContains(t, string(states), "Z")
}

func TestBashRunsConcurrentCallsOneAtATime(t *testing.T) {
	tool := newBashTool(t, t.TempDir())
	outs := make([]string, 8)
	var wg sync.WaitGroup

	for i := range outs {
		wg.Go(func() { outs[i], _ = runTool(t, tool, mustJSON(t, map[string]any{"command": fmt.Sprint("echo ", i)})) })
	}
	wg.Wait()

	require.Equal(t, []string{"0", "1", "2", "3", "4", "5", "6", "7"}, outs)
}

func TestBashRestartWaitsForTheRunningCommand(t *testing.T) {
	dir := t.TempDir()
	tool := newBashTool(t, dir)
	var first string
	var wg sync.WaitGroup

	wg.Go(func() { first, _ = runTool(t, tool, []byte(`{"command":"X=first; : >running; sleep 0.3; echo $X"}`)) })
	require.Eventually(t, func() bool { _, err := os.Stat(filepath.Join(dir, "running")); return err == nil }, 5*time.Second, 5*time.Millisecond)
	second, _ := runTool(t, tool, []byte(`{"command":"echo ${X-second}","restart":true}`))
	wg.Wait()

	require.Equal(t, []string{"first", "second"}, []string{first, second})
}

func TestBashTimeout(t *testing.T) {
	sess, err := NewBashSession(t.TempDir(), nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = sess.Close() })

	out, code, err := sess.Exec(context.Background(), "echo before; sleep 60", time.Second)

	require.Equal(t, ErrTimedOut, err)
	require.Equal(t, -1, code)
	require.Equal(t, "\ncommand timed out after 1s\n\nbefore", out)
	_, _, err = sess.Exec(context.Background(), "echo after", time.Second)
	require.Equal(t, ErrBashTerminated, err)
}

func TestBashTimeoutOutOfRangeUsesTheDefault(t *testing.T) {
	for name, timeout := range map[string]int64{"zero": 0, "negative": -5, "wraps to one millisecond": 1<<58 + 1} {
		t.Run(name, func(t *testing.T) {
			tool := newBashTool(t, t.TempDir())

			out, isErr := runTool(t, tool, mustJSON(t, map[string]any{"command": "sleep 0.2; echo out", "timeout_ms": timeout}))

			require.False(t, isErr, "output=%q", out)
		})
	}
}

func TestBashTimeoutKillsTheCommandAndItsShell(t *testing.T) {
	for _, command := range []string{
		"sleep 60; : >after",
		"sleep 60\n: >after",
		"while :; do :; done; : >after",
		"for i in 1 2 3; do sleep 60; done; : >after",
		"sleep 60 | cat; : >after",
		"x=$(sleep 60); : >after",
		"wait; : >after",
		"f() { sleep 60; : >after; }; f; : >after",
		"set -euo pipefail; sleep 60; : >after",
		"echo 'sleep 60; : >after' >script; . ./script; : >after",
		"(trap '' INT; sleep 60; : >after)",
		"exec sleep 60",
		`bash -c 'trap "exit 0" INT; while :; do sleep 0.01; done'; : >after`,
	} {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			work := t.TempDir()
			tool := newBashTool(t, work)
			runBash(t, tool, "mkdir sub; cd sub; X=lost")
			job := startJob(t, tool)

			out, isErr := runTool(t, tool, mustJSON(t, map[string]any{"command": "echo so far; echo err >&2; " + command, "timeout_ms": 1000}))

			require.True(t, isErr)
			require.Equal(t, "err\n\ncommand timed out after 1s\n\nso far\n"+shellGone, out)
			requireGone(t, job)
			restartBash(t, tool)
			require.Equal(t, filepath.Base(work)+" []", runBash(t, tool, `echo "${PWD##*/} [$X]"`))
			require.NoFileExists(t, filepath.Join(work, "sub", "after"))
		})
	}
}

func TestBashCancellationKillsTheCommandAndItsShell(t *testing.T) {
	work := t.TempDir()
	tool := newBashTool(t, work)
	job := startJob(t, tool)

	cancelBash(t, tool, "sh -c 'echo $$ >child; exec sleep 60'; echo stale")

	child, err := os.ReadFile(filepath.Join(work, "child"))
	require.NoError(t, err)
	requireGone(t, job, strings.TrimSpace(string(child)))
}

func TestBashCancellationDuringARestartRunsNothing(t *testing.T) {
	work := t.TempDir()
	tool := newBashTool(t, work)
	// The job is in a group of its own, so the restart waits for its output.
	runBash(t, tool, "set -m; (while kill -0 $$; do :; done; : >ended; sleep 1) &")

	_, err := tool.Execute(cancelOnFile(t, filepath.Join(work, "ended")), []byte(`{"command":"true","restart":true}`))

	require.EqualError(t, err, "bash: context canceled")
	require.Equal(t, "after", runBash(t, tool, "echo after"))
}

func TestBashRunsNothingMoreOfAStoppedCommand(t *testing.T) {
	for name, stop := range map[string]func(*testing.T, anthropic.BetaTool, string){
		"timeout": func(t *testing.T, tool anthropic.BetaTool, command string) {
			runTool(t, tool, mustJSON(t, map[string]any{"command": command, "timeout_ms": 300}))
		},
		"cancellation": cancelBash,
	} {
		for _, command := range []string{
			`rm -rf "data/$(sleep 60)"`,
			`: > "data/file$(sleep 60)"`,
			`(bash -c 'trap "exit 1" INT; while :; do sleep 0.01; done'; rm data/file)`,
			"trap : INT; sleep 60; rm data/file",
			"while :; do :; done > >(trap '' INT; read -r line; : >data/file)",
		} {
			t.Run(name+"/"+command, func(t *testing.T) {
				t.Parallel()
				work := t.TempDir()
				file := filepath.Join(work, "data", "file")
				require.NoError(t, os.Mkdir(filepath.Dir(file), 0o755))
				require.NoError(t, os.WriteFile(file, []byte("kept"), 0o644))
				tool := newBashTool(t, work)

				stop(t, tool, command)
				time.Sleep(100 * time.Millisecond)

				kept, err := os.ReadFile(file)
				require.NoError(t, err)
				require.Equal(t, "kept", string(kept))
			})
		}
	}
}

func TestBashCancellationAtAnyMomentKeepsTheShellOrSaysSo(t *testing.T) {
	tool := newBashTool(t, t.TempDir())
	command := mustJSON(t, map[string]any{"command": ": " + strings.Repeat("x", 5000) + "; echo stale"})

	for i := range 100 {
		runTool(t, tool, []byte(`{"command":"X=kept","restart":true}`))
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(i)*20*time.Microsecond)
		_, _ = tool.Execute(ctx, command)
		cancel()

		out, _ := runTool(t, tool, []byte(`{"command":"echo ${X-lost}"}`))
		require.Contains(t, []string{"kept", commandNotRun}, out)
	}
}

func TestBashKillsAShellThatIsNotReading(t *testing.T) {
	t.Parallel()
	tool := newBashTool(t, t.TempDir())
	require.NoError(t, exec.Command("kill", "-STOP", runBash(t, tool, "echo $$")).Run())
	moreThanThePipeBuffers := ": " + strings.Repeat("x", 500_000)

	out, isErr := runTool(t, tool, mustJSON(t, map[string]any{"command": moreThanThePipeBuffers, "timeout_ms": 100}))

	require.True(t, isErr)
	require.Contains(t, out, shellGone)
}

func TestBashCloseAndRestartKillBackgroundJobs(t *testing.T) {
	for name, end := range map[string]func(*testing.T, anthropic.BetaTool){
		"close":   func(t *testing.T, tool anthropic.BetaTool) { CloseAll([]anthropic.BetaTool{tool}) },
		"restart": restartBash,
	} {
		t.Run(name, func(t *testing.T) {
			tool := newBashTool(t, t.TempDir())
			disowned := runBash(t, tool, "nohup sleep 60 >/dev/null 2>&1 & disown; echo $!")

			end(t, tool)

			requireGone(t, disowned)
		})
	}
}

func TestBashCancellationBeforeTheCommandIsSentKeepsTheShell(t *testing.T) {
	for _, tc := range []struct{ name, running, input string }{
		{"already cancelled", "", `{"command":"X=changed"}`},
		{"waiting its turn", ": >running; sleep 0.5", `{"command":"X=changed"}`},
		{"restart waiting its turn", ": >running; sleep 0.5", `{"restart":true}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			work := t.TempDir()
			tool := newBashTool(t, work)
			runBash(t, tool, "X=kept")
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var wg sync.WaitGroup
			if tc.running == "" {
				cancel()
			} else {
				wg.Go(func() { runTool(t, tool, mustJSON(t, map[string]any{"command": tc.running})) })
				<-cancelOnFile(t, filepath.Join(work, "running")).Done()
				time.AfterFunc(100*time.Millisecond, cancel)
			}

			_, err := tool.Execute(ctx, []byte(tc.input))
			wg.Wait()

			require.EqualError(t, err, "bash: context canceled")
			require.Equal(t, "kept", runBash(t, tool, "echo $X"))
		})
	}
}

func TestBashMissingCommand(t *testing.T) {
	tool := newBashTool(t, t.TempDir())
	_, isErr := runTool(t, tool, mustJSON(t, map[string]any{}))
	require.True(t, isErr, "empty command without restart must be rejected")
}

// TestBashScrubsAnthropicCredentials verifies the spawned shell does not
// inherit the runner's ANTHROPIC_* credentials (API key, auth/session tokens),
// while ordinary variables like PATH still pass through.
func TestBashScrubsAnthropicCredentials(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-should-not-leak")
	t.Setenv("ANTHROPIC_AUTH_TOKEN", "tok-should-not-leak")
	tool := newBashTool(t, t.TempDir())

	out, isErr := runTool(t, tool, mustJSON(t, map[string]any{
		"command": `echo "key=[$ANTHROPIC_API_KEY] token=[$ANTHROPIC_AUTH_TOKEN] path=[${PATH:+set}]"`,
	}))
	require.False(t, isErr, "output=%q", out)
	require.Contains(t, out, "key=[]", "ANTHROPIC_API_KEY must not be visible to the spawned shell")
	require.Contains(t, out, "token=[]", "ANTHROPIC_AUTH_TOKEN must not be visible to the spawned shell")
	require.Contains(t, out, "path=[set]", "PATH must survive the credential scrub")
}

// TestBashEnvFullyReplaces verifies that a non-nil AgentToolContext.Env FULLY
// REPLACES the default scrubbed process environment rather than being merged
// into it: only the provided keys are visible, and an inherited variable like
// PATH is gone.
func TestBashEnvFullyReplaces(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-should-not-leak")
	t.Setenv("BASH_TEST_INHERITED", "from-process")

	tool := BetaBashTool(&AgentToolContext{
		Workdir: t.TempDir(),
		Env:     map[string]string{"CUSTOM_ONLY": "yes"},
	})
	t.Cleanup(func() {
		if c, ok := tool.(io.Closer); ok {
			_ = c.Close()
		}
	})

	// BASH_TEST_INHERITED is a non-ANTHROPIC process var: it would survive the
	// credential scrub and so would be visible if Env were merged into the
	// default instead of replacing it. Its absence proves full replacement.
	// (PATH is not a reliable probe — bash synthesizes a compiled-in default
	// PATH even when started with an empty environment.)
	out, isErr := runTool(t, tool, mustJSON(t, map[string]any{
		"command": `echo "custom=[$CUSTOM_ONLY] inherited=[$BASH_TEST_INHERITED] key=[$ANTHROPIC_API_KEY]"`,
	}))
	require.False(t, isErr, "output=%q", out)
	require.Contains(t, out, "custom=[yes]", "the provided Env mapping must be used verbatim")
	require.Contains(t, out, "inherited=[]",
		"a non-nil Env FULLY REPLACES the default; inherited process vars must not leak in")
	require.Contains(t, out, "key=[]", "ANTHROPIC_* credentials must never be visible")
}

func TestBashSentinelNotSpoofable(t *testing.T) {
	sess, err := NewBashSession(t.TempDir(), nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = sess.Close() })

	// A command that prints a hardcoded sentinel-like marker must not truncate
	// its own output or spoof the exit code: the per-call random nonce makes
	// the real marker unguessable.
	out, code, err := sess.Exec(context.Background(), "printf '__ANT_CMD_DONE__7\\nafter\\n'; (exit 3)", 0)
	require.NoError(t, err)
	require.Contains(t, out, "__ANT_CMD_DONE__7")
	require.Contains(t, out, "after")
	require.Equal(t, 3, code)
}

func TestBashStdinRedirect(t *testing.T) {
	sess, err := NewBashSession(t.TempDir(), nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = sess.Close() })

	// `cat` with an open stdin would block until the timeout; the </dev/null
	// redirect on the wrapper lets it exit cleanly with EOF.
	out, code, err := sess.Exec(context.Background(), "cat; echo done", 2*time.Second)
	require.NoError(t, err)
	require.Equal(t, "done", strings.TrimSpace(out))
	require.Equal(t, 0, code)
}

var savedOutputPath = regexp.MustCompile(` saved to: (\S+) — `)

func TestBashLongOutputIsCutAndSaved(t *testing.T) {
	var lines strings.Builder
	for n := range 50_000 {
		fmt.Fprintln(&lines, n+1)
	}
	seq := lines.String()
	for _, tc := range []struct {
		command, whole string
		keptRunes      int
	}{
		{"seq 50000; echo err >&2", seq + "\nerr\n", 30_000},
		{"seq 50000; echo err >&2; false", "err\n\n" + seq, 30_000},
		{"seq 50000 >&2; echo out", "out\n\n" + seq, 30_000},
		{"seq 50000 >&2; echo out; exit 1", seq + "\nout\n", 30_000},
		{"seq 50000 >&2; seq 50000 | tr 1 x; false", seq + "\n" + strings.ReplaceAll(seq, "1", "x"), 30_000},
		{"seq 50000; echo err >&2; sleep 60", "err\n\ncommand timed out after 1s\n\n" + seq, 30_000},
		{"printf 'x%.0s' {1..29999}; printf y >&2", strings.Repeat("x", 29_999) + "\ny", 30_000},
		{"printf 'x%.0s' {1..29990}; yes '' | head -200", strings.Repeat("x", 29_990) + strings.Repeat("\n", 200), 30_000},
		{"printf 'é%.0s' {1..30001}", strings.Repeat("é", 30_001), 30_000},
		{"printf '😀%.0s' {1..15001}", strings.Repeat("😀", 15_001), 15_000},
		{"printf x; printf '😀%.0s' {1..15000}", "x" + strings.Repeat("😀", 15_000), 15_000},
	} {
		t.Run(tc.command, func(t *testing.T) {
			tool := newBashTool(t, t.TempDir())

			out, _ := runTool(t, tool, mustJSON(t, map[string]any{"command": tc.command, "timeout_ms": 1000}))

			path := savedOutputPath.FindStringSubmatch(out)[1]
			kept := string([]rune(tc.whole)[:tc.keptRunes])
			require.Equal(t, fmt.Sprintf("%s\n\n... [%d lines truncated] Full output saved to: %s — use read with view_range to read specific portions. ...",
				kept, 1+strings.Count(tc.whole[len(kept):], "\n"), path), strings.TrimSuffix(out, "\n"+shellGone))
			saved, err := os.ReadFile(path)
			require.NoError(t, err)
			require.Equal(t, tc.whole, string(saved))
		})
	}
}

func TestBashSavedOutputIsPrivateAndReadable(t *testing.T) {
	env := &AgentToolContext{Workdir: t.TempDir()}
	tool := BetaBashTool(env)
	t.Cleanup(func() { CloseAll([]anthropic.BetaTool{tool}) })

	out, isErr := runTool(t, tool, mustJSON(t, map[string]any{"command": `printf 'é%.0s' $(seq 40000); printf '\nEND\n'; exit 1`}))

	require.True(t, isErr)
	path := savedOutputPath.FindStringSubmatch(out)[1]
	read, _ := runTool(t, BetaReadTool(env), mustJSON(t, map[string]any{"file_path": path}))
	require.Equal(t, strings.Repeat("é", 40_000)+"\nEND\n", read)
	relative, err := filepath.Rel(canonicalRoot(env.Workdir), path)
	require.NoError(t, err)
	readByRelativePath, _ := runTool(t, BetaReadTool(env), mustJSON(t, map[string]any{"file_path": relative}))
	require.Equal(t, read, readByRelativePath)
	found, _ := runTool(t, BetaGrepTool(env), mustJSON(t, map[string]any{"pattern": "^END", "path": path}))
	require.Contains(t, found, "2:END")
	require.Equal(t, "-rw-------\ndrwx------", runBash(t, newBashTool(t, "/"), "ls -ld "+path+" "+filepath.Dir(path)+" | cut -c-10 | LC_ALL=C sort"))
}

func TestBashSavedOutputIsBounded(t *testing.T) {
	for _, command := range []string{"printf x; yes é | head -c 39999999", "yes é | head -c 39999999 >&2"} {
		out := runBash(t, newBashTool(t, t.TempDir()), command)

		require.Contains(t, out, "... [13318335 lines truncated] First 32 MiB of output saved to: ")
		info, err := os.Stat(savedOutputPath.FindStringSubmatch(out)[1])
		require.NoError(t, err)
		require.EqualValues(t, 32<<20-1, info.Size())
	}
}

func TestBashLongOutputThatCannotBeSavedNamesNoFile(t *testing.T) {
	for bytes, cutLines := range map[string]string{"30001": "1", "300000": "135001"} {
		tool := newBashTool(t, t.TempDir())
		t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))

		out := runBash(t, tool, "yes | head -c "+bytes)

		require.Equal(t, strings.Repeat("y\n", 15_000)+"\n\n... ["+cutLines+" lines truncated] ...", out)
	}
}

func TestBashOutputThatWasSavedInPartTakesNoSpace(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	tool := newBashTool(t, t.TempDir())
	var limit syscall.Rlimit
	require.NoError(t, syscall.Getrlimit(syscall.RLIMIT_FSIZE, &limit))
	require.NoError(t, syscall.Setrlimit(syscall.RLIMIT_FSIZE, &syscall.Rlimit{Cur: 4_000_000, Max: limit.Max}))
	t.Cleanup(func() { _ = syscall.Setrlimit(syscall.RLIMIT_FSIZE, &limit) })

	out := runBash(t, tool, "seq 400000; seq 400000 >&2")

	require.True(t, strings.HasSuffix(out, " lines truncated] ..."))
	require.Equal(t, "0", runBash(t, tool, `cat "$TMPDIR"/*/* | wc -c | tr -d ' '`))
}

func TestBashSavedOutputIsOutOfReach(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	env := &AgentToolContext{Workdir: tmp}
	tool := BetaBashTool(env)
	t.Cleanup(func() { CloseAll([]anthropic.BetaTool{tool}) })
	path := savedOutputPath.FindStringSubmatch(runBash(t, tool, "seq 10000"))[1]
	testutil.LenientDisk(t, canonicalRoot(tmp))

	for name, call := range map[string]struct {
		tool  anthropic.BetaTool
		input map[string]any
	}{
		"of write":                     {BetaWriteTool(env), map[string]any{"file_path": path, "content": "x"}},
		"of write in another spelling": {BetaWriteTool(env), map[string]any{"file_path": strings.Replace(path, "bash-", "BASH-", 1), "content": "x"}},
		"of edit":                      {BetaEditTool(env), map[string]any{"file_path": path, "old_string": "10000", "new_string": "x"}},
		"of another context":           {BetaReadTool(&AgentToolContext{Workdir: t.TempDir()}), map[string]any{"file_path": path}},
	} {
		t.Run(name, func(t *testing.T) {
			out, isErr := runTool(t, call.tool, mustJSON(t, call.input))

			require.True(t, isErr)
			require.Regexp(t, "read-only|outside", out)
		})
	}
}

func TestBashSavedOutputDoesNotLeadElsewhere(t *testing.T) {
	for name, link := range map[string]string{
		"through a link in the directory":    "ln -s /etc $dir/etc",
		"through a link in place of the dir": "rm -r $dir && ln -s / $dir",
	} {
		t.Run(name, func(t *testing.T) {
			env := &AgentToolContext{Workdir: t.TempDir()}
			tool := BetaBashTool(env)
			t.Cleanup(func() { CloseAll([]anthropic.BetaTool{tool}) })
			dir := filepath.Dir(savedOutputPath.FindStringSubmatch(runBash(t, tool, "seq 10000"))[1])
			runBash(t, tool, "dir="+dir+"; "+link)
			hosts := filepath.Join(dir, "etc", "hosts")

			read, _ := runTool(t, BetaReadTool(env), mustJSON(t, map[string]any{"file_path": hosts}))
			found, _ := runTool(t, BetaGrepTool(env), mustJSON(t, map[string]any{"pattern": ".", "path": hosts}))
			_, writeFailed := runTool(t, BetaWriteTool(env), mustJSON(t, map[string]any{"file_path": "w.txt", "content": "x"}))

			require.FileExists(t, hosts)
			require.False(t, writeFailed)
			require.Contains(t, read, "outside")
			require.Contains(t, found, "outside")
		})
	}
}

func TestBashSavedOutputIsRemoved(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	tool := newBashTool(t, tmp)
	first := savedOutputPath.FindStringSubmatch(runBash(t, tool, "seq 10000"))[1]

	runBash(t, tool, "seq 50000")
	require.NoFileExists(t, first)

	CloseAll([]anthropic.BetaTool{tool})
	left, err := os.ReadDir(tmp)
	require.NoError(t, err)
	require.Empty(t, left)
}

// A shell dying mid-command returns ErrBashTerminated, distinct from the
// errBashClosed of an Exec after Close.
func TestBashSessionTerminatedIsMatchable(t *testing.T) {
	sess, err := NewBashSession(t.TempDir(), nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = sess.Close() })

	_, _, err = sess.Exec(context.Background(), "exit 0", 5*time.Second)
	require.ErrorIs(t, err, ErrBashTerminated, "a shell that exits mid-command is reported by name")
	require.NotErrorIs(t, err, errBashClosed, "a dead shell is not the same failure as an Exec after Close")
	_, _, err = sess.Exec(context.Background(), "echo after", 5*time.Second)
	require.ErrorIs(t, err, ErrBashTerminated, "the session stays ended")

	_ = sess.Close()
	_, _, err = sess.Exec(context.Background(), "echo after", 5*time.Second)
	require.ErrorIs(t, err, errBashClosed, "Exec on a closed session is reported as closed")
}

func TestBashWatchdogFailureWarnsAndKeepsSessionUsable(t *testing.T) {
	for _, operation := range []string{"stdin", "start"} {
		t.Run(operation, func(t *testing.T) {
			var logs bytes.Buffer
			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
			t.Cleanup(func() { slog.SetDefault(previous) })
			session := &BashSession{turn: make(chan struct{}, 1)}
			require.NoError(t, session.startShellWithWatchdog(t.TempDir(), nil, func(group int, pipes ...*os.File) *exec.Cmd {
				cmd := exec.Command(filepath.Join(t.TempDir(), "missing-watchdog"))
				if operation == "stdin" {
					cmd.Stdin = strings.NewReader("")
				}
				return startWatchdogCommand(cmd, pipes...)
			}))
			t.Cleanup(func() { _ = session.Close() })
			require.Nil(t, session.shell.watchdog)
			output, code, err := session.Exec(t.Context(), "sleep 60 & echo $!", 5*time.Second)
			require.NoError(t, err)
			require.Zero(t, code)
			require.NoError(t, session.Close())
			requireGone(t, strings.TrimSpace(output))
			require.NotEmpty(t, logs.String(), "watchdog startup failure must be observable")
			records := strings.Split(strings.TrimSpace(logs.String()), "\n")
			require.Len(t, records, 1)
			var record map[string]any
			require.NoError(t, json.Unmarshal([]byte(records[0]), &record))
			require.Equal(t, "WARN", record["level"])
			require.Equal(t, "Could not start bash watchdog; cleanup on parent-process exit is unavailable", record["msg"])
			require.NotEmpty(t, record["error"])
			if operation == "stdin" {
				require.Contains(t, record["error"], "Stdin already set")
			} else {
				require.Contains(t, record["error"], "missing-watchdog")
			}
		})
	}
}

func TestBashWatchdogSuccessIsSilentAndReapedOnClose(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	session, err := NewBashSession(t.TempDir(), nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close() })
	require.NotNil(t, session.shell.watchdog)
	watchdog := session.shell.watchdog
	output, code, err := session.Exec(t.Context(), "printf ready", 5*time.Second)
	require.NoError(t, err)
	require.Zero(t, code)
	require.Equal(t, "ready", output)
	require.NoError(t, session.Close())
	require.NotNil(t, watchdog.ProcessState)
	requireGone(t, fmt.Sprint(watchdog.Process.Pid))
	require.Empty(t, logs.String())
}

func TestBashResultEndsWithTheNoteOnMemoryFiles(t *testing.T) {
	ctx := worklease.NewContext(context.Background(), worklease.Lease{SaveMemoryFiles: func(context.Context) string { return "note" }})
	tool := newBashTool(t, t.TempDir())

	out, err := tool.Execute(ctx, mustJSON(t, map[string]any{"command": "echo out"}))
	require.NoError(t, err)
	require.Equal(t, textResult("out\nnote"), out)

	_, err = tool.Execute(ctx, mustJSON(t, map[string]any{"command": "false"}))
	require.EqualError(t, err, "(no output)\nnote")

	_, err = tool.Execute(ctx, mustJSON(t, map[string]any{"command": "exit 1"}))
	require.EqualError(t, err, "(no output)\n"+bashShellGone+"\nnote")

	out, err = tool.Execute(ctx, mustJSON(t, map[string]any{"restart": true}))
	require.NoError(t, err)
	require.Equal(t, textResult("bash session restarted"), out)
}
