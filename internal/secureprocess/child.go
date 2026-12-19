package secureprocess

import (
	"os"
	"os/exec"
	"strconv"
	"sync"
	"syscall"
	"time"
)

type childOptions struct {
	env   []string
	dir   string
	stdio stdio
	// A new session: the child leads a group that can be signaled as one, and has no terminal to prompt on.
	ownSession bool
	// The output of a child that must not outlive this process, as a browser may. Empty: it gets no watchdog.
	watched []*os.File
	// A stop also finds what has left the group.
	isSession bool
}

// stdio is what the child gets as descriptors 0, 1 and 2. nil is the null device.
type stdio struct{ in, out, err *os.File }

// child is one started process and what it started.
type child struct {
	cmd       *exec.Cmd
	isSession bool
	exited    chan struct{} // closed once the child itself is gone, even if something else still holds its pipes
	stopped   sync.Once
	// Kills the group once this process is gone. It can be nil.
	watchdog *exec.Cmd
}

func startChild(program Program, args Args, options childOptions) (*child, error) {
	return startChildWithWatchdog(program, args, options, startWatchdog)
}

func startChildWithWatchdog(program Program, args Args, options childOptions, watch func(int, []*os.File) *exec.Cmd) (*child, error) {
	if args.err != nil {
		return nil, args.err
	}
	if options.dir == "" { // to os/exec that is the directory of this process
		return nil, invalid("the working directory is the zero path", program.name)
	}
	// Path is set here and not by exec.Command, so nothing is ever looked up on PATH.
	argv := append([]string{program.argv0}, args.list...)
	cmd := &exec.Cmd{Path: program.file, Args: argv, Env: options.env, Dir: options.dir}
	// A nil *os.File in an interface is not nil, and only a nil interface means the null device.
	if options.stdio.in != nil {
		cmd.Stdin = options.stdio.in
	}
	if options.stdio.out != nil {
		cmd.Stdout = options.stdio.out
	}
	if options.stdio.err != nil {
		cmd.Stderr = options.stdio.err
	}
	cmd.SysProcAttr = sysProcAttr(options.ownSession)
	if err := cmd.Start(); err != nil {
		// ENOENT does not say which of the two is missing.
		if info, statErr := os.Stat(options.dir); statErr != nil || !info.IsDir() {
			return nil, cannotStart(program.name, err, "the working directory is missing")
		}
		return nil, cannotStart(program.name, err, "")
	}
	c := &child{cmd: cmd, isSession: options.isSession, exited: make(chan struct{})}
	if len(options.watched) > 0 {
		c.watchdog = watch(cmd.Process.Pid, options.watched)
	}
	go func() {
		cmd.Wait() // every descriptor is a file, so this returns at the exit of the leader, not at the end of the pipes
		close(c.exited)
	}()
	return c, nil
}

// ended is closed once the child is gone, what it left is stopped and its output has been read.
func (c *child) ended(read ...<-chan struct{}) <-chan struct{} {
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		<-c.exited
		// What the child wrote last is still in the pipes, and they end once it is read. Only a process that no stop
		// finds can keep them open.
		drain := time.After(drainWait)
		c.stop()
		for _, done := range read {
			select {
			case <-done:
			case <-drain:
				return
			}
		}
	}()
	return ended
}

// stop stops the child and what it started, any number of times.
func (c *child) stop() {
	c.stopped.Do(func() {
		c.stopTree()
		if c.watchdog != nil {
			c.watchdog.Process.Kill()
			go c.watchdog.Wait()
		}
	})
}

func (c *child) hasExited() bool {
	select {
	case <-c.exited:
		return true
	default:
		return false
	}
}

// ending turns the state of a reaped child into the word for its exit code, or into an error.
func (c *child) ending(program, stderr string, exits map[int]string) (string, error) {
	state := c.cmd.ProcessState
	word, expected := exits[state.ExitCode()]
	e := failure(UnexpectedExit, program, strconv.Itoa(state.ExitCode()), "")
	e.ExitCode = state.ExitCode()
	if state == nil {
		e = failure(Killed, program, "unknown", "")
	} else if status, ok := state.Sys().(syscall.WaitStatus); ok && status.Signaled() {
		e = failure(Killed, program, strconv.Itoa(int(status.Signal())), "")
	} else if expected {
		return word, nil
	}
	e.Stderr = stderr
	return "", e
}

// start tells a process from a later one with the same pid. over: it has ended and only waits to be reaped.
type proc struct {
	pid, ppid, session int // only Linux fills session
	start              string
	over               bool
}

func pipe(program string) (read, write *os.File, err error) {
	read, write, err = os.Pipe()
	if err != nil {
		return nil, nil, cannotStart(program, err, "")
	}
	return read, write, nil
}

// read reads a pipe to its end, whatever take keeps of it, so that a noisy child never blocks on a full pipe.
func read(from *os.File, take func(chunk []byte)) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		buffer := make([]byte, 64<<10)
		for {
			n, err := from.Read(buffer)
			take(buffer[:n])
			if err != nil {
				return
			}
		}
	}()
	return done
}

func closeAll(files ...*os.File) {
	for _, file := range files {
		file.Close() // a nil file and a closed file only answer with an error
	}
}
