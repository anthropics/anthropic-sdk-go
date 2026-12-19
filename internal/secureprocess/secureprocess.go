// Package secureprocess is the one way to start a process and to signal one. There is no shell, no bare program name
// and no inherited environment, and [Run] and [Session.Exchange] have a time limit and a cap on the output.
// When the host process ends, each of their children gets SIGKILL, with its whole group. What has left the group keeps
// running, and so does a child whose start is in progress.
// Windows: the end of the host process stops no child, a stop ends the child alone, a value that starts with '/' passes
// Args, the loader also looks in the working directory of the child, and every child gets SYSTEMROOT and Ctrl-C.
package secureprocess

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/securefs"
)

// Code is why a call failed. It is an error, so errors.Is(err, secureprocess.TimedOut) works.
type Code string

const (
	InvalidArgument Code = "invalid-argument"
	CannotStart     Code = "cannot-start"
	TimedOut        Code = "timed-out"
	Aborted         Code = "aborted"
	UnexpectedExit  Code = "unexpected-exit"
	Killed          Code = "killed"
	Closed          Code = "closed"
)

var messages = map[Code]string{
	InvalidArgument: "not an argument this module accepts",
	CannotStart:     "could not be started",
	TimedOut:        "ran longer than its time limit",
	Aborted:         "was aborted",
	UnexpectedExit:  "ended with an exit code that is not expected",
	Killed:          "was ended by a signal",
	Closed:          "is not running any more",
}

func (c Code) Error() string { return string(c) }

type Error struct {
	Code     Code
	ExitCode int // of UnexpectedExit
	// Stderr is bounded and terminal-safe. It may contain host paths.
	Stderr string
	// Output is what stdout brought before an Exchange failed or a Run hit its time limit. Bounded and terminal-safe.
	Output  string
	message string
	cause   error
}

func (e *Error) Error() string { return e.message }

func (e *Error) Is(target error) bool { return target == e.Code }

// Unwrap gives context.Cause with Aborted.
func (e *Error) Unwrap() error { return e.cause }

// program: the file name only. Empty in Args. fact: the exit code, the signal or the system's words for the error.
func failure(code Code, program, fact, detail string) *Error {
	message := messages[code]
	if program != "" {
		message = program + " " + message
	}
	if fact != "" {
		message += " (" + fact + ")"
	}
	if detail != "" {
		message += ": " + detail
	}
	return &Error{Code: code, message: message}
}

// Program is a program file to run. Only Programs makes one. The zero value cannot be started.
type Program struct {
	file  string // what the kernel gets: every link followed
	argv0 string // what the program is told its name is
	name  string
}

// literal cannot be named outside this package, so only an untyped constant converts to it: text in the source.
type literal string

// Programs makes every Program, none from a directory that untrusted parties can write. It looks at no "#!" line and
// no cwd.
type Programs struct{ notInside []securefs.TrustedPath }

// ProgramsNotInside takes what untrusted parties can write, such as the workdir.
func ProgramsNotInside(dirs []securefs.TrustedPath) Programs { return Programs{dirs} }

// At takes a fixed absolute path, such as /bin/bash.
// It must not lead into a notInside directory or through a link in one.
func (p Programs) At(path literal) (Program, error) {
	// A .bat or a .cmd is started through cmd.exe, which reads the arguments once more.
	if windows && filepath.IsAbs(string(path)) && !windowsProgram.MatchString(string(path)) {
		return Program{}, invalid("on Windows a program is an .exe or a .com file", filepath.Base(string(path)))
	}
	return p.at(string(path))
}

var windowsProgram = regexp.MustCompile(`(?i)\.(exe|com)$`)

func (p Programs) at(path string) (Program, error) {
	name := filepath.Base(path)
	if !filepath.IsAbs(path) {
		return Program{}, invalid("the program is not an absolute path", name)
	}
	untrusted, err := p.untrusted(name)
	if err != nil {
		return Program{}, err
	}
	places, err := placesOf(path)
	if err != nil {
		return Program{}, cannotStart(name, err, "")
	}
	if untrusted(places) {
		return Program{}, invalid("the program is inside a notInside directory, or a link on the way to it is", name)
	}
	return Program{places[0], path, name}, nil
}

// Find gives the first program of that name on the host PATH, if there is one. What At would refuse is passed over.
func (p Programs) Find(name literal) (program Program, found bool, err error) {
	return p.find(string(name))
}

func (p Programs) find(name string) (Program, bool, error) {
	untrusted, err := p.untrusted(name)
	if err != nil {
		return Program{}, false, err
	}
	for _, dir := range keptEntries("PATH", os.Getenv("PATH")) {
		for _, fileName := range fileNamesFor(name) {
			// Not filepath.Join, which takes out a ".." before the links in front of it are followed.
			places, err := placesOf(dir + string(filepath.Separator) + fileName)
			if err == nil && !untrusted(places) && isExecutableFile(places[0]) {
				return Program{places[0], name, name}, true, nil
			}
		}
	}
	return Program{}, false, nil
}

// untrusted gives a test: whether one of these places is inside one of the directories.
func (p Programs) untrusted(name string) (func(places []string) bool, error) {
	inside, err := securefs.InsideAny(p.notInside)
	if err != nil {
		return nil, invalid("a notInside directory could not be resolved", name)
	}
	return func(places []string) bool { return slices.ContainsFunc(places, inside) }, nil
}

// Args is an argument list. The zero value is the empty list.
// A refused part is remembered, and Run and StartSession report it before anything starts.
type Args struct {
	list   []string
	values int
	err    *Error
}

// Literal adds text that is split on whitespace and trusted.
func (a Args) Literal(text literal) Args {
	return a.with(strings.FieldsFunc(string(text), func(r rune) bool { return strings.ContainsRune(" \t\n\v\f\r", r) })...)
}

// Value adds one argument, which meets no shell. One that starts with '-' is refused.
func (a Args) Value(value string) Args { return a.Option("", value) }

// Option adds one argument: the value with literal text attached in front of it, as in Option("--regexp=", pattern).
func (a Args) Option(prefix literal, value string) Args {
	a.values++
	position := "value " + strconv.Itoa(a.values)
	switch {
	case a.err != nil: // the first refusal is the one that is reported
	case strings.ContainsRune(value, 0):
		a.err = invalid(position+" contains a NUL", "")
	// With nothing but dashes in front, the value would choose the option.
	case prefix != "" && strings.Trim(string(prefix), "-") == "":
		a.err = invalid(position+" would name the option itself", "")
	case prefix == "" && strings.HasPrefix(value, "-"):
		a.err = invalid(position+` starts with '-'. Attach it to literal text, as in Option("--option=", value) or Option("./", value)`, "")
	}
	return a.with(string(prefix) + value)
}

// Path adds a path as one argument, under the rule of [Args.Value].
func (a Args) Path(path securefs.TrustedPath) Args { return a.Value(path.Value()) }

// SubprocessPath does the same. It has a name of its own because a method cannot take either type.
func (a Args) SubprocessPath(path securefs.SubprocessPath) Args { return a.Value(path.Value()) }

func (a Args) with(words ...string) Args {
	if a.err == nil {
		a.list = append(slices.Clip(a.list), words...) // clipped, so that two lists grown from one never share memory
	}
	return a
}

// eitherPath is what a child may get as its working directory. Only these two types satisfy it.
type eitherPath interface {
	securefs.TrustedPath | securefs.SubprocessPath
	Value() string
}

// Env is what the child of a Session sees. PATH and the loader's variables lose their empty and relative entries.
// What a program reads for itself (PYTHONPATH, BASH_ENV) is handed on.
type Env struct {
	host    bool // false in the zero value, which is Exactly(nil)
	without []string
	vars    map[string]string
}

// HostWithout is the host's variables without names. An entry is a name, or a prefix that ends in '*'. This is no
// boundary.
func HostWithout(names []string, add map[string]string) Env { return Env{true, names, add} }

// Exactly is these, and a PATH if they have none. Here and in add, an empty name, '=' in a name and a NUL are refused.
func Exactly(vars map[string]string) Env { return Env{vars: vars} }

// minimalEnv is a short allow-list and a fixed PATH. No HOME.
func minimalEnv() []string {
	vars := map[string]string{"PATH": fallbackPath}
	for _, name := range minimalNames {
		if value, ok := os.LookupEnv(name); ok {
			vars[name] = value
		}
	}
	return envList(vars)
}

func sessionEnv(env Env) ([]string, error) {
	for name, value := range env.vars {
		if name == "" || strings.ContainsAny(name, "=\x00") || strings.Contains(value, "\x00") {
			return nil, invalid("a variable has an empty name, '=' or a NUL in its name, or a NUL in its value", "")
		}
	}
	fold := func(name string) string { return name }
	if windows {
		fold = strings.ToUpper // there the case of a name does not count, and the host spells it Path
	}
	given := map[string]string{}
	for _, pair := range os.Environ() {
		name, value, ok := strings.Cut(pair, "=")
		if ok && env.host && !slices.ContainsFunc(env.without, func(entry string) bool {
			prefix, isPrefix := strings.CutSuffix(fold(entry), "*")
			return isPrefix && strings.HasPrefix(fold(name), prefix) || fold(entry) == fold(name)
		}) {
			given[fold(name)] = value
		}
	}
	for name, value := range env.vars {
		given[fold(name)] = value
	}
	vars := map[string]string{"PATH": fallbackPath}
	for name, value := range given {
		if name == "PATH" || !windows && (loaderPath.MatchString(name) || loaderFiles.MatchString(name)) {
			value = strings.Join(keptEntries(name, value), string(filepath.ListSeparator))
			if value == "" {
				continue // a variable of the loader's of which nothing is left is not passed on
			}
		}
		vars[name] = value
	}
	return envList(vars), nil
}

// envList holds a PATH, so it is never nil: to os/exec a nil list means the whole environment of the host.
func envList(vars map[string]string) []string {
	list := make([]string, 0, len(vars))
	for name, value := range vars {
		list = append(list, name+"="+value)
	}
	return list
}

// Where the loader looks for the libraries of a program, and which files it pulls in, before the program runs a line of
// its own. The DYLD_ names are those of macOS.
var (
	loaderPath  = regexp.MustCompile(`^(LD_LIBRARY|DYLD_([A-Z]+_)?(LIBRARY|FRAMEWORK))_PATH$`)
	loaderFiles = regexp.MustCompile(`^(LD_PRELOAD|LD_AUDIT|DYLD_INSERT_LIBRARIES)$`)
)

// An empty or relative entry means the working directory. glibc takes ';' in its search path too, ' ' in LD_PRELOAD.
// It looks for a file name with no slash on that path, not in the working directory, so it stays.
func keptEntries(name, value string) []string {
	if loaderPath.MatchString(name) {
		value = strings.ReplaceAll(value, ";", string(filepath.ListSeparator))
	} else if name == "LD_PRELOAD" {
		value = strings.ReplaceAll(value, " ", string(filepath.ListSeparator))
	}
	return slices.DeleteFunc(strings.Split(value, string(filepath.ListSeparator)), func(entry string) bool {
		bare := entry != "" && !strings.Contains(entry, "/") && (name == "LD_PRELOAD" || name == "LD_AUDIT")
		return !filepath.IsAbs(entry) && !bare
	})
}

func checkTimeout(what string, timeout time.Duration, program string) error {
	if timeout < time.Millisecond || timeout > maxTimeout {
		return invalid(what+" must be from 1 ms to "+strconv.FormatInt(maxTimeout.Milliseconds(), 10)+" ms", program)
	}
	return nil
}

// 0 is a cap like any other.
func checkMaxBytes(maxBytes int, program string) error {
	if maxBytes < 0 {
		return invalid("maxBytes must be a whole number that is not negative", program)
	}
	return nil
}

// limits waits for one or the other. "": one of them came before the time limit and before a cancel.
func limits(ctx context.Context, timeout time.Duration, one, other <-chan struct{}) Code {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-one:
	case <-other:
	case <-timer.C:
		return TimedOut
	case <-ctx.Done():
		return Aborted
	}
	return ""
}

func invalid(detail, program string) *Error { return failure(InvalidArgument, program, "", detail) }

// cannotStart keeps the errno only: the errors of os and os/exec name the path.
func cannotStart(program string, err error, detail string) *Error {
	var errno syscall.Errno
	if errors.As(err, &errno) {
		return failure(CannotStart, program, errno.Error(), detail)
	}
	return failure(CannotStart, program, "", detail)
}

// Where a path leads, then where each link on the way sits. Fails if nothing is there.
func placesOf(path string) ([]string, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, err
	}
	return securefs.ResolveTrusted(path)
}

const (
	linux          = runtime.GOOS == "linux"
	windows        = runtime.GOOS == "windows"
	stderrMaxBytes = 8 * 1024
	restMaxBytes   = 1024
	maxTimeout     = (1<<31 - 1) * time.Millisecond
	// How long a process outside the group may hold the pipes open after the child has exited.
	drainWait = 2 * time.Second
	// How long what got SIGKILL has to disappear before the call returns without it.
	reapWait = 2 * time.Second
	// How often that wait looks whether they are gone.
	pollEvery = 20 * time.Millisecond
)
