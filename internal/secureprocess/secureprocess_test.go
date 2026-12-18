//go:build linux

package secureprocess

// The tests read /proc and have only been run on Linux.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/securefs"
)

var (
	bg       = context.Background()
	onlyOK   = map[int]string{0: "ok"}
	anywhere = ProgramsNotInside(nil)
	// The test binary under one of these names is a test program, so the test programs need no second build.
	testPrograms = map[string]func(){"foreign-proc": foreignProc, "host": host}
)

func TestMain(m *testing.M) {
	if program, found := testPrograms[filepath.Base(os.Args[0])]; found {
		program()
		return
	}
	m.Run()
}

func self(t *testing.T, name string) string {
	link := filepath.Join(t.TempDir(), name)
	must(0, os.Symlink(must(os.Executable()), link))
	return link
}

func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

func eq[T any](t *testing.T, got, want T) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func refuses(t *testing.T, code Code, err error) *Error {
	t.Helper()
	var e *Error
	if !errors.As(err, &e) || e.Code != code {
		t.Fatalf("got %v, want %s", err, code)
	}
	return e
}

func need(t *testing.T, program string) {
	if _, found, _ := anywhere.find(program); !found {
		t.Skip("no " + program + " on the PATH")
	}
}

func isRunning(pid int) bool {
	stat, _ := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	at := bytes.LastIndexByte(stat, ')')
	return at >= 0 && stat[at+2] != 'Z' && stat[at+2] != 'X'
}

func trust(path string) securefs.TrustedPath { return must(securefs.Trust(path)) }

func plant(path, body string) string {
	must(0, os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755))
	return path
}

// The tests build their programs, so these paths are no literals.
func script(t *testing.T, body string) Program {
	return must(anywhere.at(plant(filepath.Join(t.TempDir(), "script"), body)))
}

func basic(program Program, args Args, base string) (RunResult, error) {
	return Run(bg, program, args, trust(base), long, 1000, onlyOK)
}

// sessionOf gives a Session that is closed when the test is over, however it ends.
func sessionOf(t *testing.T, program Program, env Env, base string) *Session {
	s := must(StartSession(program, Args{}, env, trust(base)))
	t.Cleanup(s.Close)
	return s
}

func shell(t *testing.T, env Env, base string) *Session {
	return sessionOf(t, must(anywhere.At("/bin/sh")), env, base)
}

// end is what ends an exchange of a shell.
func end(marker string) string { return "echo " + marker + " $?; echo " + marker + " >&2\n" }

// unanswered gives an input that does not ask for the marker.
func unanswered(input string) func(string) string {
	return func(string) string { return input + "\n" }
}

func until(t *testing.T, done func() bool) {
	t.Helper()
	for end := time.Now().Add(long); !done(); time.Sleep(pollEvery) {
		if time.Now().After(end) {
			t.Fatal("it did not come")
		}
	}
}

// written gives what the file holds, once it holds that many lines.
func written(t *testing.T, path string, lines int) (text []string) {
	t.Helper()
	until(t, func() bool {
		content, _ := os.ReadFile(path)
		text = strings.Split(string(content), "\n")
		return len(text) == lines+1
	})
	return text
}

func number(text string) int { return must(strconv.Atoi(strings.TrimSpace(text))) }

func TestWhatPathForSubprocessReturnsIsAWorkingDirectoryOrAnArgument(t *testing.T) {
	base := must(filepath.EvalSymlinks(t.TempDir()))
	must(0, os.Mkdir(base+"/work", 0o755))
	plant(base+"/work/tool", "true")
	root := securefs.RootAt(trust(base), securefs.OwnerOnly)
	work, tool := must(root.PathForSubprocess("work")), must(root.PathForSubprocess("work/tool"))

	result := must(Run(bg, script(t, `pwd; echo "$1"`), Args{}.SubprocessPath(tool), work, long, 1000, onlyOK))

	eq(t, result, RunResult{Exit: "ok", Stdout: base + "/work\n" + base + "/work/tool\n"})
}

func TestAnExpectedExitCodeComesBackAsTheCallersWordAndAnyOtherIsAnErrorWithATerminalSafeStderr(t *testing.T) {
	program := script(t, `printf "\033[31mproblem\n" >&2; exit "$1"`)
	exits := map[int]string{0: "found", 1: "nothing"}

	result := must(Run(bg, program, Args{}.Literal("1"), trust("/"), long, 1000, exits))
	_, err := Run(bg, program, Args{}.Literal("3"), trust("/"), long, 1000, exits)

	eq(t, result, RunResult{Exit: "nothing"})
	e := refuses(t, UnexpectedExit, err)
	eq(t, []string{e.Error(), e.Stderr}, []string{"script ended with an exit code that is not expected (3)", "problem\n"})
}

func TestTheEndByASignalIsNotAnExitCode(t *testing.T) {
	_, err := basic(script(t, "kill -KILL $$"), Args{}, "/")

	eq(t, strings.Contains(refuses(t, Killed, err).Error(), "(9)"), true)
}

func TestAChildProcessThatRunStartsReadsNothingFromStdin(t *testing.T) {
	result := must(basic(must(anywhere.At("/bin/cat")), Args{}, "/"))

	eq(t, result, RunResult{Exit: "ok"})
}

func TestAtTheTimeLimitTheChildAndItsChildrenAreGoneAndTheErrorHasWhatWasReadTerminalSafe(t *testing.T) {
	program := script(t, `/bin/sleep 60 & printf "\033[31m$!\n"; wait`)

	_, err := Run(bg, program, Args{}, trust("/"), 5*time.Second, 1000, onlyOK)

	pid := number(refuses(t, TimedOut, err).Output)
	until(t, func() bool { return !isRunning(pid) })
}

func TestAtTheCapTheChildIsStoppedAndTheResultHasAHeadAndNoStdout(t *testing.T) {
	base := t.TempDir()
	program := script(t, "echo $$ > pid; while :; do echo 123456789; done")

	cut := must(Run(bg, program, Args{}, trust(base), long, 15, onlyOK))

	eq(t, cut, RunResult{Exit: Truncated, Head: "123456789\n12345"})
	eq(t, isRunning(number(written(t, base+"/pid", 1)[0])), false)
}

func TestAfterTheExitOfTheChildItsOutputIsReadToTheEndOfThePipesForAtMost2SAndNeverPastTheTimeLimit(t *testing.T) {
	need(t, "setsid")
	base := t.TempDir()
	program := script(t, `setsid /bin/sh -c 'echo $$ > "$0"; while kill -0 "$1" 2> /dev/null; do /bin/sleep 0.01; done
echo late; exec /bin/sleep 30' "$1" $$ & until [ -s "$1" ]; do /bin/sleep 0.01; done; echo bye`)

	result := must(basic(program, Args{}.Literal("one"), base))
	start := time.Now()
	_, err := Run(bg, program, Args{}.Literal("two"), trust(base), time.Second, 1000, onlyOK)
	took := time.Since(start)
	// On a slow machine the second background process can be gone already, or its file missing.
	must(basic(script(t, "kill -KILL $(cat one two); true"), Args{}, base))

	eq(t, result, RunResult{Exit: "ok", Stdout: "bye\nlate\n"})
	refuses(t, TimedOut, err)
	eq(t, took < 2*time.Second, true)
}

func TestACancelThatHasFiredStartsNothingAndALaterOneStopsTheChild(t *testing.T) {
	base, why := t.TempDir(), errors.New("why")
	program := script(t, "echo $$ > started; exec /bin/sleep 60")
	fired, cancel := context.WithCancelCause(bg)
	cancel(why)
	later, cancel := context.WithCancelCause(bg)

	_, before := Run(fired, program, Args{}, trust(base), long, 1000, onlyOK)
	_, startedBefore := os.Stat(base + "/started")
	call := make(chan error)
	go func() {
		_, err := Run(later, program, Args{}, trust(base), long, 1000, onlyOK)
		call <- err
	}()
	pid := number(written(t, base+"/started", 1)[0])
	cancel(why)
	during := <-call

	eq(t, errors.Is(refuses(t, Aborted, before), why), true)
	eq(t, os.IsNotExist(startedBefore), true)
	eq(t, errors.Is(refuses(t, Aborted, during), why), true)
	eq(t, isRunning(pid), false)
}

func TestAMissingWorkingDirectoryIsToldApartFromAMissingProgram(t *testing.T) {
	base := t.TempDir()
	program := must(anywhere.at(plant(base+"/script", "true")))

	_, noDirectory := basic(program, Args{}, base+"/missing")
	must(0, os.Remove(base+"/script"))
	_, noProgram := basic(program, Args{}, base)

	missing := "the working directory is missing"
	eq(t, strings.Contains(refuses(t, CannotStart, noDirectory).Error(), missing), true)
	eq(t, strings.Contains(refuses(t, CannotStart, noProgram).Error(), missing), false)
}

func TestASessionAnswersCallsOneAtATime(t *testing.T) {
	s, answers := shell(t, Exactly(nil), "/"), make([]Exchange, 2)

	var calls sync.WaitGroup
	for i, word := range []string{"one", "two"} {
		calls.Go(func() {
			input := func(marker string) string { return "echo " + word + "; echo not " + word + " >&2; " + end(marker) }
			answers[i] = must(s.Exchange(bg, input, 100, long))
		})
	}
	calls.Wait()

	eq(t, answers, []Exchange{
		{Stdout: "one\n", Stderr: "not one\n", Rest: " 0"}, {Stdout: "two\n", Stderr: "not two\n", Rest: " 0"},
	})
}

func TestATimeLimitClosesTheSessionAndStopsWhatTheShellStartedAlsoOutsideItsGroup(t *testing.T) {
	need(t, "setsid")
	s := shell(t, HostWithout(nil, nil), "/")
	input := unanswered(`setsid /bin/sh -c 'setsid /bin/sleep 60 & printf "\033[31m$!\n"; wait' & wait`)

	_, err := s.Exchange(bg, input, 100, 5*time.Second)
	_, next := s.Exchange(bg, unanswered(""), 100, 500*time.Millisecond)

	eq(t, isRunning(number(refuses(t, TimedOut, err).Output)), false)
	eq(t, s.Closed(), true)
	refuses(t, Closed, next)
}

func TestAShellThatEndsInTheMiddleOfAnExchangeIsAnErrorWithWhatItSaid(t *testing.T) {
	s := shell(t, Exactly(nil), "/")

	_, err := s.Exchange(bg, unanswered(`printf "a\033[31mb\n"; printf "c\033[31md\n" >&2; exit 3`), 100, long)
	_, killed := shell(t, Exactly(nil), "/").Exchange(bg, unanswered("echo out; kill -KILL $$"), 100, long)

	e := refuses(t, UnexpectedExit, err)
	eq(t, []any{e.ExitCode, e.Output, e.Stderr}, []any{3, "ab\n", "cd\n"})
	eq(t, s.Closed(), true)
	e = refuses(t, Killed, killed)
	eq(t, []any{e.ExitCode, e.Output, strings.Contains(e.Error(), "(9)")}, []any{0, "out\n", true})
}

func TestInputForAChildThatNeverReadsDoesNotOutlastTheTimeLimit(t *testing.T) {
	s := sessionOf(t, script(t, "exec /bin/sleep 60"), Exactly(nil), "/")

	_, err := s.Exchange(bg, unanswered(strings.Repeat("x", 4<<20)), 10, time.Second)

	refuses(t, TimedOut, err)
}

func TestASessionThatCannotStartSaysSoAtTheStart(t *testing.T) {
	_, err := StartSession(must(anywhere.At("/bin/sh")), Args{}, Exactly(nil), trust(t.TempDir()+"/missing"))

	message := "sh could not be started (no such file or directory): the working directory is missing"
	eq(t, refuses(t, CannotStart, err).Error(), message)
}

func TestAnEmptyOrRelativePATHEntryIsNotSearchedAlthoughTheWorkingDirectoryHasTheProgram(t *testing.T) {
	base := t.TempDir()
	plant(base+"/tool", "true")
	t.Chdir(base)
	t.Setenv("PATH", ":.:")

	_, found, err := anywhere.Find("tool")

	eq(t, []any{found, err}, []any{false, nil})
}

func TestTimeoutAndMaxBytesAreCheckedBeforeAnythingStarts(t *testing.T) {
	base := t.TempDir()
	program, s := script(t, "echo > started"), shell(t, Exactly(nil), "/")
	input := func(string) string { t.Error("input was called"); return "" }

	for _, wrong := range []struct {
		timeout  time.Duration
		maxBytes int
	}{{0, 0}, {-1, 0}, {time.Millisecond - 1, 0}, {maxTimeout + 1, 0}, {long, -1}} {
		_, err := Run(bg, program, Args{}, trust(base), wrong.timeout, wrong.maxBytes, onlyOK)
		refuses(t, InvalidArgument, err)
		_, err = s.Exchange(bg, input, wrong.maxBytes, wrong.timeout)
		refuses(t, InvalidArgument, err)
	}

	_, err := os.Stat(base + "/started")
	eq(t, os.IsNotExist(err), true)
}

func TestACancelThatHasFiredLeavesTheSessionUsableAndALaterOneClosesIt(t *testing.T) {
	base, why := t.TempDir(), errors.New("why")
	s := shell(t, Exactly(nil), base)
	fired, cancel := context.WithCancelCause(bg)
	cancel(why)
	later, cancel := context.WithCancelCause(bg)

	_, before := s.Exchange(fired, func(string) string { t.Error("input was called"); return "" }, 100, long)
	call := make(chan error)
	go func() {
		_, err := s.Exchange(later, unanswered("echo $$ > pid; /bin/sleep 60"), 100, long)
		call <- err
	}()
	pid := number(written(t, base+"/pid", 1)[0])
	cancel(why)
	during := <-call

	eq(t, errors.Is(refuses(t, Aborted, before), why), true)
	eq(t, errors.Is(refuses(t, Aborted, during), why), true)
	eq(t, s.Closed(), true)
	eq(t, isRunning(pid), false)
}

func TestAStopSendsNothingButSIGKILLToTheGroupAndToEachProcessByItsOwnNumber(t *testing.T) {
	s := shell(t, Exactly(nil), "/")
	answer := must(s.Exchange(bg, func(marker string) string {
		return "/bin/sh -c 'echo $PPID $$; " + strings.TrimSpace(end(marker)) + "; exec /bin/sleep 60' &\n"
	}, 100, long))
	var leader, job int
	must(fmt.Sscan(answer.Stdout, &leader, &job))
	sent := map[[2]int]bool{}
	kill = func(pid int, signal syscall.Signal) error {
		if signal != 0 {
			sent[[2]int{pid, int(signal)}] = true
		}
		return syscall.Kill(pid, signal)
	}
	defer func() { kill = syscall.Kill }()

	s.Close()

	killed := int(syscall.SIGKILL)
	delete(sent, [2]int{leader, killed}) // only Linux lists the leader too
	eq(t, sent, map[[2]int]bool{{-leader, killed}: true, {job, killed}: true})
}

func TestAStopFindsAProcessInTheSessionOfTheChildThatHasLeftTheGroupAndLostItsParent(t *testing.T) {
	need(t, "timeout")
	base := t.TempDir()
	s := shell(t, HostWithout(nil, nil), base)
	// timeout makes a group of its own, and the shell in brackets is gone at once.
	must(s.Exchange(bg, func(marker string) string {
		return `(timeout 60 /bin/sh -c "echo \$\$ > pid; exec /bin/sleep 60" &); ` + end(marker)
	}, 100, long))
	pid := number(written(t, base+"/pid", 1)[0])

	s.Close()

	eq(t, isRunning(pid), false)
}

func TestAStopFindsWhatStartsWhileItListsTheProcesses(t *testing.T) {
	need(t, "timeout")
	base := t.TempDir()
	s := shell(t, HostWithout(nil, nil), base)
	must(s.Exchange(bg, func(marker string) string {
		return `timeout 60 /bin/sh -c "echo > late; echo > ready; while :; do (sleep 0.3; echo >> late) & /bin/true; done" & ` + end(marker)
	}, 100, long))
	written(t, base+"/ready", 1)

	s.Close()

	before := must(os.Stat(base + "/late")).Size()
	time.Sleep(600 * time.Millisecond)
	eq(t, must(os.Stat(base+"/late")).Size(), before)
}

func TestAProcOfAnotherPidNamespaceIsNotUsedAndTheGroupIsStillStopped(t *testing.T) {
	if said, err := exec.Command("unshare", "-Urpf", "/bin/true").CombinedOutput(); err != nil {
		t.Skip("this host lets nobody make a namespace: ", string(said))
	}
	// The shell stays as pid 1 in there and reaps the orphans.
	said, _ := exec.Command("unshare", "-Urpf", "/bin/sh", "-c", `"$0"; exit $?`, self(t, "foreign-proc")).CombinedOutput()

	eq(t, string(said), "0 false false\n")
}

// foreignProc stops a shell with a job. It prints how many processes a listing has and whether the two still answer.
func foreignProc() {
	s := must(StartSession(must(anywhere.At("/bin/sh")), Args{}, Exactly(nil), trust("/")))
	answer := must(s.Exchange(bg, func(marker string) string { return "/bin/sleep 60 & echo $$ $!; " + end(marker) }, 100, long))
	var leader, job int
	must(fmt.Sscan(answer.Stdout, &leader, &job))
	s.Close()
	for end := time.Now().Add(long); send(job, 0) && time.Now().Before(end); { // it answers until pid 1 has reaped it
		time.Sleep(pollEvery)
	}
	fmt.Println(len(processTable()), send(leader, 0), send(job, 0))
}

func TestWhenASignalKillsTheHostProcessItsChildrenAreStopped(t *testing.T) {
	base := t.TempDir()
	host := exec.Command(self(t, "host"), base)
	must(0, host.Start())
	pids := []int{number(written(t, base+"/session", 1)[0]), number(written(t, base+"/run", 1)[0])}

	host.Process.Kill()
	host.Wait()

	until(t, func() bool { return !isRunning(pids[0]) && !isRunning(pids[1]) })
}

func host() {
	sh, base := must(anywhere.At("/bin/sh")), trust(os.Args[1])
	s := must(StartSession(sh, Args{}, Exactly(nil), base))
	go s.Exchange(bg, unanswered("echo $$ > session; exec /bin/sleep 60"), 100, long)
	// The pause is for the watchdog, which starts after the child.
	Run(bg, sh, Args{}.Literal("-c").Value("/bin/sleep 0.5; echo $$ > run; exec /bin/sleep 60"), base, long, 100, onlyOK)
}

func TestTwoListsGrownFromOneDoNotShareMemory(t *testing.T) {
	common := Args{}.Literal("a").Value("b").Literal("c") // grown word by word, an array would have room for a fourth

	one, two := common.Value("one"), common.Value("two")

	eq(t, [][]string{one.list, two.list}, [][]string{{"a", "b", "c", "one"}, {"a", "b", "c", "two"}})
}

func TestTheZeroPathIsNoWorkingDirectory(t *testing.T) { // to os/exec "" means the directory of the host
	_, err := Run(bg, must(anywhere.At("/bin/pwd")), Args{}, securefs.TrustedPath{}, long, 1000, onlyOK)
	refuses(t, InvalidArgument, err)
	_, err = StartSession(must(anywhere.At("/bin/sh")), Args{}, Exactly(nil), securefs.SubprocessPath{})
	refuses(t, InvalidArgument, err)
}
