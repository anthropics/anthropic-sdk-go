package securelint

import (
	"slices"
	"testing"
)

// The common functions that take a path, and not those that take an open file or only the text of a path.
var rawFS = map[string][]string{
	"os": {
		"Chmod", "Chown", "Chtimes", "CopyFS", "Create", "CreateTemp", "DirFS", "Lchown", "Link", "Lstat", "Mkdir", "MkdirAll",
		"MkdirTemp", "Open", "OpenFile", "OpenInRoot", "OpenRoot", "ReadDir", "ReadFile", "Readlink", "Remove", "RemoveAll",
		"Rename", "Stat", "Symlink", "Truncate", "WriteFile",
	},
	"path/filepath": {"EvalSymlinks", "Glob", "Walk", "WalkDir"},
	"io/ioutil":     {"ReadDir", "ReadFile", "TempDir", "TempFile", "WriteFile"},
	"archive/zip":   {"OpenReader"},
}

func inspectFS(name string, source []byte) (raw []string, err error) {
	err = eachQualifiedName(name, source, func(from, selected, at string) {
		if slices.Contains(rawFS[from], selected) {
			raw = append(raw, at)
		}
	})
	return raw, err
}

func TestFileSystemCallsGoThroughSecureFS(t *testing.T) {
	// secureprocess reads /proc, and looks programs up on the PATH.
	for _, at := range rawCalls(t, inspectFS, append(rawFSFiles, "internal/securefs", "internal/secureprocess")) {
		t.Errorf("%s: use internal/securefs instead", at)
	}
}

func TestInspectFS(t *testing.T) {
	for source, want := range map[string]int{
		`import "os"; var _, _ = os.ReadFile("x")`:                                               1,
		`import "os"; var _ = os.Open`:                                                           1,
		`import system "os"; var _ = system.Remove("x")`:                                         1,
		`import "path/filepath"; var _, _ = filepath.Glob("*")`:                                  1,
		`import "io/ioutil"; var _, _ = ioutil.ReadFile("x")`:                                    1,
		`import "archive/zip"; var _, _ = zip.OpenReader("x")`:                                   1,
		`import "os"; var _ = os.Getenv("X"); var _ *os.File = os.Stdin; var _ = os.ErrNotExist`: 0,
		`import "path/filepath"; var _ = filepath.Join("a", "b")`:                                0,
		`import "io/fs"; var _ = fs.ErrNotExist`:                                                 0,
		`import "example.com/other"; var _ = other.ReadFile`:                                     0,
	} {
		raw, err := inspectFS("x.go", []byte("package x;"+source))
		if err != nil || len(raw) != want {
			t.Errorf("%s: got %v, %v", source, raw, err)
		}
	}
}
