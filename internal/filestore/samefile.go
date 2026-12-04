package filestore

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Lstat is a variable so tests can simulate a disk that finds a file under several spellings.
// It follows no link, because a command can replace a protected folder with a link to the working directory.
var Lstat = os.Lstat

// IsInside reports whether the disk puts path in root, however the two are spelled. Both are resolved.
func IsInside(path, root string) (bool, error) {
	if rel, err := filepath.Rel(root, path); err == nil && filepath.IsLocal(rel) {
		return true, nil
	}
	for folder := path; ; folder = filepath.Dir(folder) {
		if same, err := IsSameFile(folder, root); same || err != nil {
			return same, err
		}
		if folder == filepath.Dir(folder) {
			return false, nil
		}
	}
}

// IsSameFile reports whether the disk has one file for a and b. If both are missing, or the disk
// cannot identify them, their names decide. It fails if the disk fails to answer.
func IsSameFile(a, b string) (bool, error) {
	foundA, errA := Lstat(a)
	foundB, errB := Lstat(b)
	for _, err := range []error{errA, errB} {
		if err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, syscall.ENOTDIR) {
			return false, err
		}
	}
	if (errA == nil) != (errB == nil) {
		return false, nil
	}
	isSameName := Fold(a) == Fold(b)
	if errA != nil || !hasIdentity(a, foundA) || !hasIdentity(b, foundB) {
		return isSameName, nil
	}
	if isSame := os.SameFile(foundA, foundB); isSame || !isSameName {
		return isSame, nil
	}
	// A network mount can make up an inode for each spelling of a name, but it lists only one of them.
	areListed, err := areBothListed(a, b)
	return !areListed && err == nil, err
}

func areBothListed(a, b string) (bool, error) {
	for ; a != b && a != filepath.Dir(a); a, b = filepath.Dir(a), filepath.Dir(b) {
		if filepath.Base(a) == filepath.Base(b) {
			continue
		}
		entries, err := os.ReadDir(filepath.Dir(a))
		if err != nil {
			return false, err
		}
		isListed := func(path string) bool {
			return slices.ContainsFunc(entries, func(entry fs.DirEntry) bool { return entry.Name() == filepath.Base(path) })
		}
		if isListed(a) && isListed(b) {
			return true, nil
		}
	}
	return false, nil
}

// hasIdentity is false for a file that Windows cannot open, and on a disk that gives all files one identity.
func hasIdentity(path string, found os.FileInfo) bool {
	parent, err := Lstat(filepath.Dir(path))
	return os.SameFile(found, found) && (err != nil || !os.SameFile(found, parent))
}

// Fold ignores letter case, the Unicode form and the characters that HFS+ ignores, as a macOS disk can.
func Fold(name string) string {
	kept := strings.Map(func(r rune) rune {
		if unicode.Is(ignoredByHFS, r) {
			return -1
		}
		return r
	}, name)
	// Some letters, such as the Greek sigma, have two lowercase forms but one uppercase form.
	return strings.ToLower(strings.ToUpper(norm.NFKC.String(kept)))
}

var ignoredByHFS = &unicode.RangeTable{R16: []unicode.Range16{
	{Lo: 0x200C, Hi: 0x200F, Stride: 1},
	{Lo: 0x202A, Hi: 0x202E, Stride: 1},
	{Lo: 0x206A, Hi: 0x206F, Stride: 1},
	{Lo: 0xFEFF, Hi: 0xFEFF, Stride: 1},
}}
