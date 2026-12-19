//go:build !unix

package securefs

import "io/fs"

const nonblocking = 0

// Never called on Windows: os.Geteuid is -1 there, and the checks are skipped.
func ownerOf(fs.FileInfo) int { return -1 }
