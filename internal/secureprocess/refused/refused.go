//go:build refused

// Package refused holds calls that must not compile.
// The compiler has to report each line marked refused with the text in quotes, and no other line.
package refused

import (
	"context"
	"os"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/securefs"
	sp "github.com/anthropics/anthropic-sdk-go/v2/internal/secureprocess"
)

var (
	ctx       = context.Background()
	untrusted = os.Getenv("UNTRUSTED")
	program   sp.Program
	dir       securefs.TrustedPath
	handed    securefs.SubprocessPath
	exits     = map[int]string{0: "ok"}
)

type lookAlike struct{}

func (lookAlike) Value() string { return "/work" }

func aProgramAndADirectoryAreNeverAString() {
	_, _ = sp.Run(ctx, program, sp.Args{}, handed, time.Second, 10, exits)
	_, _ = sp.Run(ctx, "rg", sp.Args{}, dir, time.Second, 10, exits)            // refused "as .*Program value"
	_ = sp.ProgramsNotInside([]string{"/work"})                                 // refused "as .*TrustedPath value"
	_, _ = sp.Run(ctx, program, sp.Args{}, "/work", time.Second, 10, exits)     // refused "string does not satisfy"
	_, _ = sp.Run(ctx, program, sp.Args{}, lookAlike{}, time.Second, 10, exits) // refused "lookAlike does not satisfy"
}

func theSourceNamesTheProgram(programs sp.Programs) {
	_, _ = programs.At("/bin/sh")
	_, _, _ = programs.Find("rg")
	_, _ = programs.At(dir.Value())             // refused "as .*literal value"
	_, _ = programs.At("/usr/bin/" + untrusted) // refused "as .*literal value"
	_, _, _ = programs.Find(untrusted)          // refused "as .*literal value"
	_, _, _ = programs.Find("rg-" + untrusted)  // refused "as .*literal value"
}

func literalTextStandsInTheSource() {
	_ = sp.Args{}.Literal("-n").Option("--pre=", untrusted).Value(untrusted).Path(dir).SubprocessPath(handed)
	_ = sp.Args{}.Literal(untrusted)                                                    // refused "as .*literal value"
	_ = sp.Args{}.Literal("--pre=" + untrusted)                                         // refused "as .*literal value"
	_ = sp.Args{}.Option("--"+untrusted, "x")                                           // refused "as .*literal value"
	_ = sp.Args{}.Value([]string{untrusted})                                            // refused "as string value"
	_, _ = sp.Run(ctx, program, []string{"-n", untrusted}, dir, time.Second, 10, exits) // refused "as .*Args value"
}

func aSessionGetsTheVariablesThatTheCallNames() {
	_, _ = sp.StartSession(program, sp.Args{}, sp.Exactly(nil), dir)
	_, _ = sp.StartSession(program, sp.Args{}, os.Environ(), dir) // refused "as .*Env value"
}

func theCallerPassesTheLimits(session *sp.Session, input func(string) string) {
	_, _ = session.Exchange(ctx, input, 10, time.Second)
	_, _ = sp.Run(ctx, program, sp.Args{}, dir, 10, exits)          // refused "not enough arguments"
	_, _ = sp.Run(ctx, program, sp.Args{}, dir, time.Second, exits) // refused "not enough arguments"
	_, _ = session.Exchange(ctx, input, 10)                         // refused "not enough arguments"
	_, _ = session.Exchange(ctx, input, time.Second)                // refused "not enough arguments"
}

func whatPathForSubprocessReturnsIsNoTrustedPath() {
	_ = securefs.TrustedPath(handed) // refused "cannot convert"
}
