//go:build !windows

package agenttoolset

import (
	"os"
	"syscall"
)

// newSessionAttr leaves a process without a terminal, as the leader of its own group.
func newSessionAttr() *syscall.SysProcAttr { return &syscall.SysProcAttr{Setsid: true} }

func killGroup(leader int) { _ = syscall.Kill(-leader, syscall.SIGKILL) }

// duplicate returns a copy to pass to a process, or nil. Passing f would make each read of it occupy a thread.
func duplicate(f *os.File) (copied *os.File) {
	syscall.ForkLock.RLock()
	defer syscall.ForkLock.RUnlock()
	conn, _ := f.SyscallConn()
	_ = conn.Control(func(fd uintptr) {
		if dup, err := syscall.Dup(int(fd)); err == nil {
			syscall.CloseOnExec(dup)
			copied = os.NewFile(uintptr(dup), f.Name())
		}
	})
	return copied
}
