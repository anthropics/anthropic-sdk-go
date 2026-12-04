package testutil

import (
	"io/fs"
	"os"
	"strings"
	"syscall"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/filestore"
)

// LenientDisk lets files under dir, whose names are lowercase, be found in any letter case and with a U+2060.
func LenientDisk(t *testing.T, dir string) {
	t.Helper()
	lstat := filestore.Lstat
	filestore.Lstat = func(path string) (os.FileInfo, error) {
		if rest, ok := strings.CutPrefix(path, dir); ok {
			path = dir + strings.ReplaceAll(strings.ToLower(rest), "\u2060", "")
		}
		return os.Lstat(path)
	}
	t.Cleanup(func() { filestore.Lstat = lstat })
}

// FailLookupsOf makes the lookup of path fail as if it were not permitted.
func FailLookupsOf(t *testing.T, path string) {
	t.Helper()
	lstat := filestore.Lstat
	filestore.Lstat = func(name string) (os.FileInfo, error) {
		if name == path {
			return nil, &fs.PathError{Op: "lstat", Path: name, Err: syscall.EACCES}
		}
		return lstat(name)
	}
	t.Cleanup(func() { filestore.Lstat = lstat })
}
