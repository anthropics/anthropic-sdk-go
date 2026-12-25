//go:build !linux && !darwin && !freebsd && !netbsd && !openbsd && !dragonfly && !windows

package config

import "os"

// lockFile reports that this platform has no advisory file lock here, so the
// caller writes the credentials file as it did before.
func lockFile(string) (*os.File, error) {
	return nil, errLockUnsupported
}

// unlockFile is unreachable while lockFile always fails.
func unlockFile(*os.File) {}
