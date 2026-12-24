//go:build windows

package secureprocess

import (
	"os"
	"os/exec"
	"syscall"
	"time"
)

func startWatchdog(int, []*os.File) *exec.Cmd { return nil }

func sysProcAttr(bool) *syscall.SysProcAttr { return &syscall.SysProcAttr{HideWindow: true} }

// stopTree ends the leader only: Windows has no group to signal.
func (c *child) stopTree() {
	c.cmd.Process.Kill()
	select {
	case <-c.exited:
	case <-time.After(reapWait):
	}
}

// PATHEXT is ignored: it can name script types, and those need a shell.
func fileNamesFor(name string) []string {
	if windowsProgram.MatchString(name) {
		return []string{name}
	}
	return []string{name + ".exe", name + ".com"}
}

func isExecutableFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

var minimalNames = []string{"LANG", "LC_ALL", "LC_CTYPE", "TZ", "TMPDIR", "SYSTEMROOT", "TEMP", "TMP"}

const fallbackPath = `C:\Windows\System32`
