//go:build !windows

package filestore

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
)

func TestIsInsideComparesNamesOnlyWhereTheDiskCannotTell(t *testing.T) {
	withoutInodes := func(path string) (os.FileInfo, error) {
		info, err := os.Lstat(path)
		if err == nil {
			info.Sys().(*syscall.Stat_t).Ino = 0
		}
		return info, err
	}
	inodes := map[string]uint64{}
	// Finds notes by NOTES too.
	inodesMadeUp := func(path string) (os.FileInfo, error) {
		info, err := os.Lstat(filepath.Join(filepath.Dir(path), strings.ToLower(filepath.Base(path))))
		if err == nil {
			if _, known := inodes[path]; !known {
				inodes[path] = uint64(len(inodes) + 1)
			}
			info.Sys().(*syscall.Stat_t).Ino = inodes[path]
		}
		return info, err
	}
	for name, test := range map[string]struct {
		lstat func(string) (os.FileInfo, error)
		dirs  []string
		want  bool
	}{
		"without inodes": {withoutInodes, []string{"notes", "NOTES"}, true},
		"inodes made up": {inodesMadeUp, []string{"notes"}, true},
		"two folders":    {os.Lstat, []string{"notes", "NOTES"}, false},
		"both missing":   {os.Lstat, nil, true},
		"root missing":   {os.Lstat, []string{"NOTES"}, false},
		"path missing":   {os.Lstat, []string{"notes"}, false},
	} {
		t.Run(name, func(t *testing.T) {
			if !test.want && runtime.GOOS == "darwin" {
				t.Skip("the disk may not tell the two folders apart")
			}
			dir := t.TempDir()
			for _, name := range test.dirs {
				if err := os.MkdirAll(filepath.Join(dir, name), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			lstat := Lstat
			Lstat = test.lstat
			t.Cleanup(func() { Lstat = lstat })

			root := filepath.Join(dir, "notes")
			if got, err := IsInside(filepath.Join(dir, "NOTES", "new.md"), root); got != test.want || err != nil {
				t.Errorf("IsInside for another spelling = %v, %v, want %v", got, err, test.want)
			}
			if got, err := IsInside(filepath.Join(dir, "scratch.md"), root); got || err != nil {
				t.Errorf("IsInside for a path outside the folder = %v, %v", got, err)
			}
		})
	}
}

func TestIsInsideFailsWhenTheListingThatDecidesFails(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "parent")
	for _, name := range []string{"notes", "NOTES"} {
		if err := os.MkdirAll(filepath.Join(dir, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(dir, 0o300); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	if _, err := os.ReadDir(dir); err == nil {
		t.Skip("this user may list every directory")
	}

	if _, err := IsInside(filepath.Join(dir, "NOTES", "new.md"), filepath.Join(dir, "notes")); err == nil {
		t.Error("IsInside did not fail")
	}
}
