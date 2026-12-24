package securelint

import (
	"slices"
	"testing"
)

// All of os/exec, and what starts, replaces or signals a process without it.
var rawProcess = map[string][]string{
	"os":      {"FindProcess", "StartProcess"},
	"syscall": {"Exec", "ForkExec", "Kill", "StartProcess"},
}

func inspectProcess(name string, source []byte) (raw []string, err error) {
	err = eachQualifiedName(name, source, func(from, selected, at string) {
		if from == "os/exec" && selected == "" || slices.Contains(rawProcess[from], selected) {
			raw = append(raw, at)
		}
	})
	return raw, err
}

func TestProcessesGoThroughSecureProcess(t *testing.T) {
	for _, at := range rawCalls(t, inspectProcess, append(rawProcessFiles, "internal/secureprocess")) {
		t.Errorf("%s: use internal/secureprocess instead", at)
	}
}

func TestInspectProcess(t *testing.T) {
	for source, want := range map[string]int{
		`import "os/exec"; var _ = exec.Command("x")`:                                              1,
		`import run "os/exec"; var _ *run.ExitError`:                                               1,
		`import _ "os/exec"`:                                                                       1,
		`import "os"; var _, _ = os.StartProcess("x", nil, nil)`:                                   1,
		`import "syscall"; var _, _ = syscall.ForkExec("x", nil, nil); var _ = syscall.Kill(2, 9)`: 2,
		`import system "syscall"; var _ = system.Exec("x", nil, nil)`:                              1,
		`import "os"; var _ = os.Getpid(); var _ *os.Process; var _ = os.Args`:                     0,
		`import "syscall"; var _ = syscall.SIGTERM; var _ = syscall.Getpid()`:                      0,
	} {
		raw, err := inspectProcess("x.go", []byte("package x;"+source))
		if err != nil || len(raw) != want {
			t.Errorf("%s: got %v, %v", source, raw, err)
		}
	}
}
