//go:build linux

package secureprocess

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/securefs"
)

type part struct{ Literal, Attached, Value, Path *string }

// The methods of Args cannot write text that touches a value, and a list is no string to the compiler.
var unmet = []string{"args-template", "untyped-values"}

const long = 20 * time.Second // ends a call that hangs, and measures nothing

// TestCaseTable runs the cases of cases.json. What the child got is read back from a file that it writes, because the
// package takes escape sequences and control characters out of output.
func TestCaseTable(t *testing.T) {
	text, err := os.ReadFile("testdata/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	dir := must(filepath.EvalSymlinks(t.TempDir()))
	var table struct {
		Tree []struct {
			Dir, Link, To, File, Script string
			Executable                  bool
		}
		Args []struct {
			Name     string
			Requires []string
			Parts    []part
			Argv     []string
			Refused  bool
		}
		Env []struct {
			Name string
			Host map[string]string
			Call struct {
				Kind      string
				Add, Vars map[string]string
				Names     []string
			}
			Sees    map[string]string
			Refused bool
		}
		Programs []struct {
			Name      string
			Host      map[string]string
			NotInside []string
			Find, At  *string
			Parts     []part
			Prints    string
			Answer    string
			Refused   bool
		}
		Clean []struct {
			Name, Hex  string
			MaxBytes   *int
			Text, Head *string
		}
		Marker []struct {
			Name           string
			Stdout, Stderr []string
			Pause          bool
			MaxBytes       int
			Answer         json.RawMessage
		}
	}
	must(0, json.Unmarshal([]byte(strings.ReplaceAll(string(text), "${BASE}", dir)), &table))
	for _, entry := range table.Tree {
		switch {
		case entry.Dir != "":
			must(0, os.MkdirAll(filepath.Join(dir, entry.Dir), 0o755))
		case entry.Link != "":
			must(0, os.Symlink(entry.To, filepath.Join(dir, entry.Link)))
		default:
			mode := map[bool]os.FileMode{true: 0o755, false: 0o644}[entry.Executable]
			must(0, os.WriteFile(filepath.Join(dir, entry.File), []byte("#!/bin/sh\n"+entry.Script+"\n"), mode))
		}
	}
	out, sh := filepath.Join(dir, "out"), must(anywhere.At("/bin/sh"))
	written := func() []string {
		all := strings.Split(string(must(os.ReadFile(out))), "\x00")
		return all[:len(all)-1]
	}
	run := func(program Program, args Args, maxBytes int) (RunResult, error) {
		return Run(bg, program, args, trust(dir), long, maxBytes, onlyOK)
	}
	isRefused := func(t *testing.T, err error, want bool) bool {
		t.Helper()
		if want {
			refuses(t, InvalidArgument, err)
		} else if err != nil {
			t.Fatal(err)
		}
		return want
	}
	build := func(a Args, parts []part) Args {
		for _, p := range parts {
			switch {
			case p.Literal != nil:
				a = a.Literal(literal(*p.Literal))
			case p.Attached != nil:
				a = a.Option(literal(*p.Attached), *p.Value)
			case p.Value != nil:
				a = a.Value(*p.Value)
			default:
				a = a.Path(trust(*p.Path))
			}
		}
		return a
	}
	// programsOn gives this process the variables of a case until the case ends.
	programsOn := func(t *testing.T, host map[string]string, notInside []string) Programs {
		was := os.Environ()
		t.Cleanup(func() {
			os.Clearenv()
			for _, entry := range was {
				name, value, _ := strings.Cut(entry, "=")
				os.Setenv(name, value)
			}
		})
		os.Clearenv()
		for name, value := range host {
			os.Setenv(name, value)
		}
		var dirs []securefs.TrustedPath
		for _, path := range notInside {
			dirs = append(dirs, trust(path))
		}
		return ProgramsNotInside(dirs)
	}
	for _, c := range table.Args {
		t.Run("args: "+c.Name, func(t *testing.T) {
			for _, word := range c.Requires {
				if slices.Contains(unmet, word) {
					t.Skip("needs " + word)
				}
			}
			os.Remove(out)
			dump := `out=$1; shift; for a; do printf "%s\0" "$a"; done > "$out"`
			_, err := run(sh, build(Args{}.Literal("-c").Value(dump).Literal("sh").Path(trust(out)), c.Parts), 1<<20)
			if isRefused(t, err, c.Refused) {
				_, err = os.Stat(out) // Args reports its refusal from Run, so this shows that no child was started
				eq(t, os.IsNotExist(err), true)
			} else {
				eq(t, written(), append([]string{}, c.Argv...))
			}
		})
	}
	for _, c := range table.Env {
		t.Run("env: "+c.Name, func(t *testing.T) {
			os.Remove(out)
			// With no shell in between: a shell adds variables of its own.
			cp, args := must(programsOn(t, c.Host, nil).At("/usr/bin/cp")), Args{}.Literal("/proc/self/environ").Path(trust(out))
			if c.Call.Kind == "run" {
				must(run(cp, args, 1<<20))
			} else {
				env := Exactly(c.Call.Vars)
				if c.Call.Kind == "host-without" {
					env = HostWithout(c.Call.Names, c.Call.Add)
				}
				s, err := StartSession(cp, args, env, trust(dir))
				if isRefused(t, err, c.Refused) {
					return
				}
				<-s.ended
				s.Close()
			}
			sees := map[string]string{}
			for _, entry := range written() {
				name, value, _ := strings.Cut(entry, "=")
				sees[name] = value
			}
			eq(t, fmt.Sprint(sees), fmt.Sprint(c.Sees))
		})
	}
	for _, c := range table.Programs {
		t.Run("programs: "+c.Name, func(t *testing.T) {
			programs, found := programsOn(t, c.Host, c.NotInside), true
			var program Program
			var result RunResult
			var err error
			if c.Find != nil {
				program, found, err = programs.find(*c.Find)
			} else {
				program, err = programs.at(*c.At)
			}
			if found && err == nil {
				result, err = run(program, build(Args{}, c.Parts), 1<<20)
			}
			switch {
			case c.Answer == "none":
				eq(t, []any{found, err}, []any{false, nil})
			case c.Answer != "":
				refuses(t, Code(c.Answer), err)
			case !isRefused(t, err, c.Refused):
				eq(t, result, RunResult{Exit: "ok", Stdout: c.Prints})
			}
		})
	}
	octal := func(hexed string) string {
		var text strings.Builder
		for _, b := range must(hex.DecodeString(hexed)) {
			fmt.Fprintf(&text, "\\%03o", b)
		}
		return text.String()
	}
	for _, c := range table.Clean {
		t.Run("clean: "+c.Name, func(t *testing.T) {
			maxBytes := 1 << 20
			if c.MaxBytes != nil {
				maxBytes = *c.MaxBytes
			}
			got := must(run(sh, Args{}.Literal("-c").Value("printf '"+octal(c.Hex)+"'"), maxBytes))
			if c.Head != nil {
				eq(t, got, RunResult{Exit: Truncated, Head: *c.Head})
			} else {
				eq(t, got, RunResult{Exit: "ok", Stdout: *c.Text})
			}
		})
	}
	shell := must(StartSession(sh, Args{}, Exactly(nil), trust(dir)))
	defer shell.Close()
	placeholder := regexp.MustCompile(`\{MARK(?::(\d+):(\d+))?\}`)
	for _, c := range table.Marker {
		t.Run("marker: "+c.Name, func(t *testing.T) {
			previous, marker := "", ""
			filled := func(text string) string {
				text = strings.ReplaceAll(text, "{PREVIOUS}", previous)
				return placeholder.ReplaceAllStringFunc(text, func(found string) string {
					if m := placeholder.FindStringSubmatch(found); m[1] != "" {
						return marker[must(strconv.Atoi(m[1])):must(strconv.Atoi(m[2]))]
					}
					return marker
				})
			}
			// The call before this one, so that there is a marker that no longer counts. It also takes in whatever
			// followed the marker's line in the case before.
			must(shell.Exchange(bg, func(made string) string {
				previous = made
				return end(made)
			}, 10, long))
			got := must(shell.Exchange(bg, func(made string) string {
				marker = made
				var writes []string
				for i, w := range slices.Concat(c.Stdout, c.Stderr) {
					if strings.HasPrefix(w, "{") {
						w = filled(w)
					} else {
						w = octal(w)
					}
					writes = append(writes, "printf '"+w+"'"+map[bool]string{true: " >&2"}[i >= len(c.Stdout)])
				}
				return strings.Join(writes, map[bool]string{true: "; /bin/sleep 0.02; ", false: "; "}[c.Pause]) + "\n"
			}, c.MaxBytes, long))
			var want Exchange
			must(0, json.Unmarshal([]byte(filled(string(c.Answer))), &want))
			eq(t, got, want)
		})
	}
}
