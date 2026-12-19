//go:build darwin || freebsd || netbsd

package securefs

import (
	"io/fs"
	"syscall"
)

func ctimeNs(info fs.FileInfo) int64 { return info.Sys().(*syscall.Stat_t).Ctimespec.Nano() }
