//go:build linux

package refused

import (
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var (
	marked   = regexp.MustCompile(`// refused "(.*)"`)
	reported = regexp.MustCompile(`(?m)^refused/refused\.go:(\d+):\d+: (.*)$`)
)

func TestWhatTheCompilerRefuses(t *testing.T) {
	source, err := os.ReadFile("refused.go")
	if err != nil {
		t.Fatal(err)
	}
	// -e: report every error, not only the first ten.
	cmd := exec.Command("go", "build", "-tags", "refused", "-gcflags=-e", "./refused")
	cmd.Dir = ".."
	output, _ := cmd.CombinedOutput()
	errors := map[int]string{}
	for _, match := range reported.FindAllStringSubmatch(string(output), -1) {
		line, _ := strconv.Atoi(match[1])
		errors[line] += match[2]
	}
	if len(errors) == 0 {
		t.Fatal(string(output))
	}
	for i, text := range strings.Split(string(source), "\n") {
		got, want := errors[i+1], marked.FindStringSubmatch(text)
		switch {
		case want == nil && got != "":
			t.Errorf("line %d must compile, but: %s", i+1, got)
		case want != nil && !regexp.MustCompile(want[1]).MatchString(got):
			t.Errorf("line %d must be refused with %q, but: %s", i+1, want[1], got)
		}
	}
}
