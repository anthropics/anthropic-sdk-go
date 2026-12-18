package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWriteCredentialsCreatesTheLockFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credentials.json")

	if err := WriteCredentials(path, Credentials{AccessToken: "token"}); err != nil {
		t.Fatalf("WriteCredentials: %v", err)
	}

	info, err := os.Stat(credentialsLockPath(path))
	if err != nil {
		t.Fatalf("lock file not created: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("lock file mode = %o, want 600", perm)
	}
}

func TestWriteCredentialsWaitsForTheLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credentials.json")

	unlock, err := lockCredentials(path)
	if err != nil {
		t.Skipf("no advisory lock on this platform: %v", err)
	}
	held := true
	defer func() {
		if held {
			unlock()
		}
	}()

	done := make(chan error, 1)
	go func() {
		done <- WriteCredentials(path, Credentials{AccessToken: "token"})
	}()

	select {
	case err := <-done:
		t.Fatalf("WriteCredentials returned while another holder had the lock: %v", err)
	case <-time.After(250 * time.Millisecond):
	}
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("credentials file was written while the lock was held: %v", err)
	}

	unlock()
	held = false

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("WriteCredentials after the lock was released: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("WriteCredentials did not finish after the lock was released")
	}
}

func TestWriteCredentialsWritesWhenTheLockCannotBeTaken(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credentials.json")
	// A directory where the lock file belongs makes the lock impossible to
	// take, which is the "file system without locks" case.
	if err := os.Mkdir(credentialsLockPath(path), 0o700); err != nil {
		t.Fatal(err)
	}

	if err := WriteCredentials(path, Credentials{AccessToken: "token"}); err != nil {
		t.Fatalf("WriteCredentials with an unusable lock file: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("credentials file not written: %v", err)
	}
}

func TestRemoveCredentialsWaitsForTheLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credentials.json")
	if err := WriteCredentials(path, Credentials{AccessToken: "token"}); err != nil {
		t.Fatalf("WriteCredentials: %v", err)
	}

	unlock, err := lockCredentials(path)
	if err != nil {
		t.Skipf("no advisory lock on this platform: %v", err)
	}
	held := true
	defer func() {
		if held {
			unlock()
		}
	}()

	done := make(chan error, 1)
	go func() { done <- RemoveCredentials(path) }()

	select {
	case err := <-done:
		t.Fatalf("RemoveCredentials returned while another holder had the lock: %v", err)
	case <-time.After(250 * time.Millisecond):
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("credentials file removed while the lock was held: %v", err)
	}

	unlock()
	held = false

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("RemoveCredentials after the lock was released: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("RemoveCredentials did not finish after the lock was released")
	}
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("credentials file still present after RemoveCredentials: %v", err)
	}
	if _, err := os.Stat(credentialsLockPath(path)); err != nil {
		t.Errorf("lock file was removed: %v", err)
	}
}

func TestRemoveCredentialsMissingFileIsNotAnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credentials.json")
	if err := RemoveCredentials(path); err != nil {
		t.Fatalf("RemoveCredentials on a missing file: %v", err)
	}
}
