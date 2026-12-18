package config

import (
	"errors"
	"os"
)

// errLockUnsupported reports that this build has no advisory file lock
// implementation. Callers treat it, like any other lock failure, as a reason
// to proceed without the lock rather than to fail the write.
var errLockUnsupported = errors.New("advisory file locking is not supported on this platform")

// credentialsLockPath returns the path of the lock file that guards path.
//
// It sits next to the credentials file because that file cannot carry the
// lock itself: every writer replaces it with a rename, which would leave the
// lock attached to a file that no longer exists.
func credentialsLockPath(path string) string { return path + ".lock" }

// lockCredentials takes an exclusive advisory lock on the lock file for path
// and returns the function that releases it.
//
// The lock file is created with mode 0600 when it is missing, and it is never
// removed, so that a process waiting on it does not end up holding a lock on
// a file that a later writer has since replaced.
func lockCredentials(path string) (unlock func(), err error) {
	f, err := lockFile(credentialsLockPath(path))
	if err != nil {
		return nil, err
	}
	return func() { unlockFile(f) }, nil
}

// openLockFile opens, creating when missing, the lock file at path.
func openLockFile(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
}
