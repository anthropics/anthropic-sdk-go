//go:build !linux && !openbsd && !dragonfly && !solaris && !darwin && !freebsd && !netbsd

package securefs

import "io/fs"

func ctimeNs(info fs.FileInfo) int64 { return info.ModTime().UnixNano() }
