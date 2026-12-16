package secureprocess

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
	"os"
	"sync"
	"time"
)

// Exchange is one answer. Rest: what follows the marker on its line of stdout.
// The cap counts for each stream. Over it the answer is Truncated, and the heads are kept in place of Stdout and Stderr.
type Exchange struct {
	Stdout, Stderr, StdoutHead, StderrHead, Rest string
	Truncated                                    bool
}

// Session is a program that stays, such as a shell, and answers one exchange after the other.
type Session struct {
	name                  string
	child                 *child
	stdin, stdout, stderr *os.File
	ended                 <-chan struct{}
	turn, lock            sync.Mutex
	closed                bool
	// The exchange in flight, if settled is not nil. It is closed once both answers are over, or at Close.
	out, err answer
	settled  chan struct{}
}

// StartSession fails if the child cannot be started.
func StartSession[Dir eitherPath](program Program, args Args, env Env, cwd Dir) (*Session, error) {
	name := program.name
	vars, err := sessionEnv(env)
	if err != nil {
		return nil, err
	}
	inRead, inWrite, inErr := pipe(name)
	outRead, outWrite, outErr := pipe(name)
	errRead, errWrite, errErr := pipe(name)
	s := &Session{name: name, stdin: inWrite, stdout: outRead, stderr: errRead}
	if err = cmp.Or(inErr, outErr, errErr); err == nil {
		s.child, err = startChild(program, args, childOptions{
			env: vars, dir: cwd.Value(), stdio: stdio{inRead, outWrite, errWrite}, ownSession: true, isSession: true,
			watched: []*os.File{outRead, errRead},
		})
	}
	closeAll(inRead, outWrite, errWrite)
	if err != nil {
		closeAll(inWrite, outRead, errRead)
		return nil, err
	}
	s.ended = s.child.ended(s.read(outRead, &s.out), s.read(errRead, &s.err))
	go func() {
		<-s.ended
		closeAll(inWrite, outRead, errRead)
	}()
	return s, nil
}

// Closed is true from a time limit, a canceled ctx, Close or the exit of the child on.
func (s *Session) Closed() bool {
	s.lock.Lock()
	defer s.lock.Unlock()
	return s.closed || s.child.hasExited()
}

// Exchange writes what input returns, then reads stdout and stderr, each up to the marker and the end of its line.
// Calls run one at a time. A time limit, a canceled ctx or the end of the child closes the session.
func (s *Session) Exchange(
	ctx context.Context, input func(marker string) string, maxBytes int, timeout time.Duration,
) (Exchange, error) {
	s.turn.Lock()
	defer s.turn.Unlock()
	if err := checkTimeout("timeout", timeout, s.name); err != nil {
		return Exchange{}, err
	}
	if err := checkMaxBytes(maxBytes, s.name); err != nil {
		return Exchange{}, err
	}
	fail := func(code Code) *Error {
		e := failure(code, s.name, "", "")
		if code == Aborted {
			e.cause = context.Cause(ctx)
		}
		return e
	}
	// Nothing has been written yet, so the session is still good for the next call.
	if ctx.Err() != nil {
		return Exchange{}, fail(Aborted)
	}
	// Fresh for every call, and nothing in it needs quoting in a shell. This rules out a match by accident, not one on
	// purpose: the child can read the marker, and so can whatever an earlier call left running.
	random := make([]byte, 16)
	rand.Read(random)
	marker := "end-" + hex.EncodeToString(random)
	text := input(marker)
	nothing, settled := answer{marker: []byte(marker), output: head{room: maxBytes}}, make(chan struct{})
	s.lock.Lock()
	if s.closed || s.child.hasExited() {
		s.lock.Unlock()
		s.Close()
		return Exchange{}, fail(Closed)
	}
	s.out, s.err, s.settled = nothing, nothing, settled
	s.lock.Unlock()
	// On its own, so that a child that does not read cannot hold the call past its time limit. Close ends the write.
	go io.WriteString(s.stdin, text)

	why := limits(ctx, timeout, settled, s.ended)
	s.lock.Lock()
	out, err, closed := s.out, s.err, s.closed
	s.out, s.err, s.settled = answer{}, answer{}, nil
	s.lock.Unlock()
	if !out.over || !err.over {
		// The caller hears why once the stop is over.
		s.Close()
		e := fail(cmp.Or(why, Closed))
		if why == "" && !closed {
			_, ending := s.child.ending(s.name, "", nil)
			e = ending.(*Error)
		}
		e.Output, e.Stderr = out.text(), err.text()
		return Exchange{}, e
	}
	if out.output.overflowed || err.output.overflowed {
		return Exchange{StdoutHead: out.text(), StderrHead: err.text(), Rest: out.rest, Truncated: true}, nil
	}
	return Exchange{Stdout: out.text(), Stderr: err.text(), Rest: out.rest}, nil
}

// Close stops the child and what it started, any number of times. It returns once they are gone.
func (s *Session) Close() {
	s.lock.Lock()
	s.closed = true
	if s.settled != nil {
		close(s.settled)
		s.settled = nil
	}
	s.lock.Unlock()
	s.child.stop()
	// Not before: a writer would die of a broken pipe, and the shell that started it would go on.
	closeAll(s.stdin, s.stdout, s.stderr)
}

func (s *Session) read(from *os.File, into *answer) <-chan struct{} {
	return read(from, func(chunk []byte) {
		s.lock.Lock()
		defer s.lock.Unlock()
		// Output that nobody waits for, such as a background job's, is read and dropped, so that its writer never blocks.
		if s.settled == nil {
			return
		}
		into.add(chunk)
		if s.out.over && s.err.over {
			close(s.settled)
			s.settled = nil
		}
	})
}
