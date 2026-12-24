//go:build unix

package securefs

import (
	"io/fs"
	"syscall"
)

// So that opening a FIFO returns at once, and the check on the handle can refuse it.
const nonblocking = syscall.O_NONBLOCK

func ownerOf(info fs.FileInfo) int { return int(info.Sys().(*syscall.Stat_t).Uid) }
