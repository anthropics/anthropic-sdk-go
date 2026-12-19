//go:build unix

package secureprocess

import (
	"log/slog"
	"maps"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"time"
)

func sysProcAttr(ownSession bool) *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setsid: ownSession}
}

func startWatchdog(group int, output []*os.File) *exec.Cmd {
	watchdog := &exec.Cmd{
		Path:        "/bin/sh",
		Args:        []string{"/bin/sh", "-c", "read _; kill -KILL -$0", strconv.Itoa(group)},
		Env:         []string{},
		Dir:         "/",
		SysProcAttr: sysProcAttr(true),
	}
	return startWatchdogCommand(watchdog, output)
}

func startWatchdogCommand(watchdog *exec.Cmd, output []*os.File) *exec.Cmd {
	// A pipe that nobody reads ends a writer with SIGPIPE, and the shell that started it then goes on.
	for _, pipe := range output {
		if copied := duplicate(pipe); copied != nil {
			defer copied.Close()
			watchdog.ExtraFiles = append(watchdog.ExtraFiles, copied)
		}
	}
	// Its stdin ends when this process does, whatever ends it.
	stdin, err := watchdog.StdinPipe()
	if err == nil {
		err = watchdog.Start()
		if err != nil {
			stdin.Close()
		}
	}
	if err != nil {
		slog.Warn("Could not start process watchdog; cleanup on parent-process exit is unavailable", "error", err)
		return nil
	}
	return watchdog
}

// duplicate is for os/exec, which makes a file that it passes on blocking.
func duplicate(file *os.File) (copied *os.File) {
	syscall.ForkLock.RLock()
	defer syscall.ForkLock.RUnlock()
	conn, err := file.SyscallConn()
	if err != nil {
		return nil
	}
	conn.Control(func(fd uintptr) {
		if copy, err := syscall.Dup(int(fd)); err == nil {
			syscall.CloseOnExec(copy)
			copied = os.NewFile(uintptr(copy), file.Name())
		}
	})
	return copied
}

// stopTree sends SIGKILL to the group and, for a Session, to every process that descends from the leader or (Linux) is
// in its session.
func (c *child) stopTree() {
	// Once a parent is gone, nothing leads to a child that left the group, and a ps has nothing to go by.
	lists := c.isSession && (linux || !c.hasExited())
	all := map[int]proc{}
	// A listing misses what starts while it is made. So on Linux another one follows until it adds nothing, because a
	// process that got SIGKILL starts no more.
	for end, more := time.Now().Add(reapWait), true; more; {
		var table []proc
		if lists {
			table = processTable()
		}
		known := len(all)
		maps.Copy(all, c.sweep(table))
		more = linux && len(all) > known && time.Now().Before(end)
	}
	// So that the leader and what was listed are gone when the call returns. A process that is stuck in the kernel
	// does not die on time, and the caller's time limit still has to hold.
	for end := time.Now().Add(reapWait); c.left(all) && time.Now().Before(end); {
		time.Sleep(pollEvery)
	}
}

// sweep sends the signals for one listing and returns what it found there.
func (c *child) sweep(table []proc) map[int]proc {
	leader := c.cmd.Process.Pid
	// Until the leader is reaped the number is ours. After that it stays reserved while its group or its session has
	// members, so a process that answers to it now is a stranger.
	ours := !c.hasExited() || !send(leader, 0)
	found := map[int]proc{}
	for before := -1; before != len(found); {
		before = len(found)
		for _, p := range table {
			if _, below := found[p.ppid]; below || ours && (p.ppid == leader || p.session == leader) {
				found[p.pid] = p
			}
		}
	}
	if ours {
		send(-leader, syscall.SIGKILL)
	}
	// To each by its own number as well, or one that leaves the group right after the listing would get none.
	for pid := range found {
		send(pid, syscall.SIGKILL)
	}
	return found
}

// left says whether the leader, or something in found, is still running.
func (c *child) left(found map[int]proc) bool {
	for _, p := range found {
		if runs(p) {
			return true
		}
	}
	return !c.hasExited() || !linux && send(-c.cmd.Process.Pid, 0)
}

// False: it did not get the signal. With 0, which only asks: nobody is there.
func send(pid int, signal syscall.Signal) bool {
	if -1 <= pid && pid <= 1 { // 0 is this process's own group, 1 is init, -1 is everything this user runs
		return false
	}
	err := kill(pid, signal)
	return err == nil || signal == 0 && err == syscall.EPERM // somebody is there, and belongs to another user
}

var kill = syscall.Kill // a variable, so that a test can record what is sent

func fileNamesFor(name string) []string { return []string{name} }

func isExecutableFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && syscall.Access(path, 1 /* X_OK */) == nil
}

var minimalNames = []string{"LANG", "LC_ALL", "LC_CTYPE", "TZ", "TMPDIR"}

// The PATH of every child process of Run, and of any other child with nothing left of its own. To glibc and to bash an
// empty PATH means the working directory, and without one bash takes the PATH it was built with.
const fallbackPath = "/usr/bin:/bin"
