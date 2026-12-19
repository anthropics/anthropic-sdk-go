package secureprocess

import (
	"context"
	"os"
	"time"
)

const Truncated = "truncated"

// RunResult is what a child process left. A cut one has a Head and no Stdout, so that it cannot be read as a whole one.
type RunResult struct{ Exit, Stdout, Head string }

// Run starts the program with an empty stdin, a short list of variables and a fixed PATH, and waits for its end.
// At maxBytes of stdout the child is stopped. exits: what each expected exit code means. Any other one is an error.
func Run[Dir eitherPath](
	ctx context.Context, program Program, args Args, cwd Dir, timeout time.Duration, maxBytes int, exits map[int]string,
) (RunResult, error) {
	name := program.name
	if err := checkTimeout("timeout", timeout, name); err != nil {
		return RunResult{}, err
	}
	if err := checkMaxBytes(maxBytes, name); err != nil {
		return RunResult{}, err
	}
	stdout, stderr := head{room: maxBytes}, head{room: stderrMaxBytes}
	stopped := func(why Code) error {
		e := failure(why, name, "", "")
		e.Stderr = stderr.text()
		if why == Aborted {
			e.cause = context.Cause(ctx)
		} else {
			e.Output = stdout.text()
		}
		return e
	}
	if ctx.Err() != nil {
		return RunResult{}, stopped(Aborted)
	}

	outRead, outWrite, err := pipe(name)
	if err != nil {
		return RunResult{}, err
	}
	errRead, errWrite, err := pipe(name)
	if err != nil {
		closeAll(outRead, outWrite)
		return RunResult{}, err
	}
	defer closeAll(outRead, errRead)
	child, err := startChild(program, args, childOptions{
		env: minimalEnv(), dir: cwd.Value(), stdio: stdio{out: outWrite, err: errWrite}, ownSession: true,
		watched: []*os.File{outRead, errRead},
	})
	closeAll(outWrite, errWrite)
	if err != nil {
		return RunResult{}, err
	}

	full := make(chan struct{})
	outDone := read(outRead, func(chunk []byte) {
		before := stdout.overflowed
		if stdout.add(chunk); stdout.overflowed && !before {
			close(full)
		}
	})
	errDone := read(errRead, stderr.add)
	why := limits(ctx, timeout, child.ended(outDone, errDone), full)
	child.stop()
	closeAll(outRead, errRead)
	<-outDone
	<-errDone

	switch {
	case why != "":
		return RunResult{}, stopped(why)
	case stdout.overflowed:
		return RunResult{Exit: Truncated, Head: stdout.text()}, nil
	}
	exit, err := child.ending(name, stderr.text(), exits)
	if err != nil {
		return RunResult{}, err
	}
	return RunResult{Exit: exit, Stdout: stdout.text()}, nil
}
