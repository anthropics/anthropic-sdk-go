// Package securefs is the one way to the file system. An untrusted path is checked inside the call that uses it.
//   - Confinement: no call on a Root reaches anything outside it. This also holds against code that writes in the root
//     in the middle of a call, but not on js.
//   - Read-only directories: no call changes what the caller marked. This does not hold against such code, or against
//     whoever can rename the directory.
//   - Secrets and modes: what a call creates is owner-only, whatever the umask is, but for a download and for
//     WriteConfigFile. A secret or config file that another user could have written is refused. Its parent directories
//     are not checked, and the root user skips the owner check.
//   - Bounds: a call ends and stays within its caps, but not against such code. ReadUncheckedFile, OpenUploadFile and
//     WriteDownloadFile have none, and RemoveTree has no cap on depth.
//   - Terminal-safe text: what a call returns holds no character that a terminal acts on, but for the path from
//     Locate.
//   - Windows: it has no owners and none of these modes, so Secrets and modes does not hold. That code has not been
//     run.
package securefs

import (
	"bytes"
	"cmp"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"iter"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Code is why an operation was refused. It is an error, so errors.Is(err, securefs.NotFound) works.
type Code string

const (
	InvalidPath         Code = "invalid-path"
	EscapesRoot         Code = "escapes-root"
	NotFound            Code = "not-found"
	Exists              Code = "exists"
	NotAFile            Code = "not-a-file"
	NotADirectory       Code = "not-a-directory"
	ReadOnly            Code = "read-only"
	TooLarge            Code = "too-large"
	LimitExceeded       Code = "limit-exceeded"
	InsecurePermissions Code = "insecure-permissions"
	IO                  Code = "io"
)

var messages = map[Code]string{
	InvalidPath:         "not a path this module accepts",
	EscapesRoot:         "path leads outside the root",
	NotFound:            "no such file or directory",
	Exists:              "already exists",
	NotAFile:            "not a regular file",
	NotADirectory:       "not a directory",
	ReadOnly:            "inside a read-only directory",
	TooLarge:            "larger than the limit",
	LimitExceeded:       "more entries or bytes than the limit",
	InsecurePermissions: "owner or permissions are too open",
	IO:                  "file system error",
}

func (c Code) Error() string { return string(c) }

type Error struct {
	Code Code
	// Path is the path as the caller wrote it, made printable.
	Path string
	// Errno is the OS error, such as syscall.EACCES. Only with the code IO, and 0 if the OS gave none.
	Errno  syscall.Errno
	detail string
}

func (e *Error) Error() string {
	text := messages[e.Code]
	if e.Errno != 0 {
		text += " (" + e.Errno.Error() + ")"
	}
	text += `: "` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(e.Path) + `"`
	if e.detail != "" {
		text += ". " + e.detail
	}
	return text
}

func (e *Error) Is(target error) bool { return target == e.Code }

// Unwrap gives the bare errno, which holds no path, so errors.Is(err, fs.ErrPermission) works.
func (e *Error) Unwrap() error {
	if e.Errno == 0 {
		return nil
	}
	return e.Errno
}

// TrustedPath is a location chosen by someone the program trusts. The only way to name a place that is not inside a
// Root. The zero value names nothing.
type TrustedPath struct{ path, uncollapsed string }

// Trust states that whoever chose this string may point anywhere the process can reach.
func Trust(path string) (TrustedPath, error) {
	// On its own, filepath.Abs takes a working directory such as a/link from PWD, and then reads ".." as a.
	if directory, err := syscall.Getwd(); err == nil && !filepath.IsAbs(path) && runtime.GOOS != "windows" {
		path = joinUncollapsed(directory, path)
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return TrustedPath{}, translate(err, path)
	}
	if !filepath.IsAbs(path) {
		path = absolute
	}
	return TrustedPath{path: absolute, uncollapsed: path}, nil
}

func joinUncollapsed(directory, path string) string {
	const separator = string(filepath.Separator)
	return strings.TrimSuffix(directory, separator) + separator + path
}

// FromEnv is the value of an environment variable, trimmed. Unset or empty is false.
func FromEnv(variable string) (TrustedPath, bool, error) {
	value := strings.Trim(os.Getenv(variable), " \t\r\n")
	if value == "" {
		return TrustedPath{}, false, nil
	}
	path, err := Trust(value)
	return path, err == nil, err
}

func Home() (TrustedPath, error) {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return TrustedPath{}, refuseBecause(InvalidPath, "~", "the home directory is not known")
	}
	return Trust(home)
}

// Child is one more name, from anyone. A link at the name is followed.
func (p TrustedPath) Child(name string) (TrustedPath, error) {
	if p.path == "" {
		return TrustedPath{}, refuse(InvalidPath, "")
	}
	if err := parseName(name); err != nil {
		return TrustedPath{}, err
	}
	return TrustedPath{path: filepath.Join(p.path, name), uncollapsed: joinUncollapsed(p.uncollapsed, name)}, nil
}

// Value is to show to someone, or to hand to a process. It collapses "..", which uploads and downloads leave to the OS.
func (p TrustedPath) Value() string { return p.path }

// ReplacedFiles: a replaced file becomes 0600, or keeps its mode, for a tree that people edit too. A new file is
// owner-only. In each of the three option types the zero value is the strict one.
type ReplacedFiles int

const (
	OwnerOnly ReplacedFiles = iota
	KeepPermissions
)

// IfExists says what Write does about a file that is already there.
type IfExists int

const (
	RefuseExisting IfExists = iota
	ReplaceExisting
)

// IfUnlistable: SkipUnlistableNames passes over a name that cannot be handed back. SkipUnlistable also passes over what
// the OS does not show.
type IfUnlistable int

const (
	RefuseUnlistable IfUnlistable = iota
	SkipUnlistable
	SkipUnlistableNames
)

// Limit is a number of bytes, entries or levels. The zero value allows none.
type Limit struct{ most int64 }

func AtMost(n int64) Limit { return Limit{n} }

// NoLimit is the only off switch.
func NoLimit() Limit { return Limit{math.MaxInt64} }

// oneMore is how much to read to see that there is more than the limit allows.
func (l Limit) oneMore() int64 {
	if l.most == math.MaxInt64 {
		return l.most
	}
	return l.most + 1
}

type Kind string

const (
	KindFile  Kind = "file"
	KindDir   Kind = "dir"
	KindLink  Kind = "link"
	KindOther Kind = "other"
)

// Stat is what Root.Stat returns, where Kind is never KindLink, and what every Entry of a Walk has.
type Stat struct {
	Kind       Kind
	Size       int64
	MtimeNs    int64
	CtimeNs    int64 // the modification time where the platform has none
	Executable bool
}

// Entry is one entry of a Walk. Path is relative to the root, with "/" between names.
type Entry struct {
	Path string
	Stat
}

// File is an open file, for as long as the function it was handed to runs.
type File interface {
	io.Reader
	io.ReaderAt
	Size() int64
}

// Data is what Write writes.
type Data struct {
	bytes  []byte
	source io.Reader
	limit  Limit
}

// Bytes is the whole content, in memory.
func Bytes(content []byte) Data { return Data{bytes: content, limit: NoLimit()} }

// Stream is content that is read as it is written.
// A write that is refused before it starts never touches the source, so the caller closes it.
func Stream(source io.Reader, maxBytes Limit) Data { return Data{source: source, limit: maxBytes} }

// TreeEntry is a TreeDir or a TreeFile.
type TreeEntry interface {
	parts() (path string, file *TreeFile)
}

type TreeDir struct{ Path string }

// TreeFile's Content is read before the sequence is asked for its next entry.
type TreeFile struct {
	Path       string
	Executable bool
	Content    io.Reader
}

func (d TreeDir) parts() (string, *TreeFile)  { return d.Path, nil }
func (f TreeFile) parts() (string, *TreeFile) { return f.Path, &f }

// Root is a directory that untrusted paths cannot leave. A path is relative and from anyone, and "" is the root.
// It needs no Close.
type Root struct{ state state }

// RootAt is the directory at a trusted path. Links on the way are followed, so no untrusted party may write on the way.
func RootAt(dir TrustedPath, replacedFiles ReplacedFiles) *Root {
	return &Root{state{top: dir.path, keepPermissions: replacedFiles == KeepPermissions}}
}

// EnsureRootAt is the same, created owner-only with any missing parents. One that is there is taken as it is, owner and
// mode too.
func EnsureRootAt(dir TrustedPath, replacedFiles ReplacedFiles) (*Root, error) {
	return ensureRootAt(dir, replacedFiles, dirMode)
}

// Locate gives the first of dirs that holds path, and the way from there. A relative path starts at the first.
func Locate(dirs []TrustedPath, path string, replacedFiles ReplacedFiles) (*Root, string, error) {
	absolute := path
	if len(dirs) > 0 && !filepath.IsAbs(path) {
		absolute = filepath.Join(dirs[0].path, path)
	}
	names := splitPath(filepath.Clean(absolute))
	for _, dir := range dirs {
		tops := []string{dir.path}
		if real, err := filepath.EvalSymlinks(dir.path); err == nil {
			tops = append(tops, real)
		}
		for _, top := range tops {
			if prefix := splitPath(top); startsWith(names, prefix) {
				return RootAt(dir, replacedFiles), strings.Join(names[len(prefix):], "/"), nil
			}
		}
	}
	return nil, "", refuse(EscapesRoot, path)
}

// CreateTempRoot makes a new private directory in the system's temp directory. The caller destroys it.
func CreateTempRoot() (*OwnedRoot, error) {
	dir, err := Trust(os.TempDir())
	if err != nil {
		return nil, err
	}
	return state{top: dir.path}.makeRoot(tempName(), dir.path)
}

// Read returns the whole file. found is false if there is none.
func (r *Root) Read(path string, maxBytes Limit) (data []byte, found bool, err error) {
	found, err = present(r.state.withFile(path, func(file *os.File, _ int64) (err error) {
		data, err = readCapped(file, maxBytes, path)
		return err
	}))
	return data, found, err
}

// ReadStream hands the open file to use. found is false if there is none. It is closed when use ends.
func (r *Root) ReadStream(path string, use func(File) error) (found bool, err error) {
	// A NotFound that use itself returns does not mean that there is no file.
	opened := false
	err = r.state.withFile(path, func(file *os.File, size int64) error {
		opened = true
		return use(openFile{file, size})
	})
	if opened {
		return err == nil, err
	}
	return present(err)
}

// Stat says what is at the path. found is false if nothing is.
func (r *Root) Stat(path string) (stat Stat, found bool, err error) {
	found, err = present(r.state.at(path, lookupOptions{followLeaf: true}, func(at location) error {
		info, err := at.dir.Lstat(cmp.Or(at.leaf, "."))
		if err == nil {
			stat = statOf(info)
		}
		return err
	}))
	return stat, found, err
}

// Walk calls visit for every entry below path, sorted, parents first. Links are reported and never entered.
// visit can return fs.SkipDir to stay out of a directory, or fs.SkipAll. A directory more than 128 levels down is
// refused. maxEntries is how many entries the call may list in all. maxDepth: 1 lists the directory itself.
func (r *Root) Walk(path string, ifUnlistable IfUnlistable, maxEntries, maxDepth Limit, visit func(Entry) error) error {
	entriesLeft := maxEntries.most
	skipAll := ifUnlistable == SkipUnlistable
	// An entry that was removed since it was listed is not a gap in the listing.
	gone := func(err error) bool { return errors.Is(err, fs.ErrNotExist) || skipAll && hasErrno(err) }
	var descend func(dir *os.Root, names []string, depth int64) (goOn bool, err error)
	descend = func(dir *os.Root, names []string, depth int64) (bool, error) {
		defer dir.Close()
		listed, err := list(dir, func(name string) (bool, error) {
			if isTempName(name) {
				return false, nil
			}
			// Only names that the other methods would take back.
			if nameProblem(name, windows) != "" {
				if ifUnlistable == RefuseUnlistable {
					return false, refuseBecause(InvalidPath, path, "the directory has a name that cannot be listed")
				}
				return false, nil
			}
			if entriesLeft--; entriesLeft < 0 {
				return false, refuse(LimitExceeded, path)
			}
			return true, nil
		})
		if err != nil && (depth == 1 || !gone(err)) {
			return false, err
		}
		slices.Sort(listed)
		for _, name := range listed {
			info, err := dir.Lstat(name)
			if err != nil && !gone(err) {
				return false, err
			}
			if err != nil {
				continue
			}
			below := append(slices.Clip(names), name)
			entry := Entry{Path: strings.Join(below, "/"), Stat: statOf(info)}
			verdict := visit(entry)
			if verdict == fs.SkipAll {
				return false, nil
			}
			if verdict != nil && verdict != fs.SkipDir {
				return false, verdict
			}
			if entry.Kind != KindDir || verdict == fs.SkipDir || depth >= maxDepth.most {
				continue
			}
			if depth > maxLevels {
				return false, refuse(InvalidPath, path)
			}
			child, _, err := openDir(dir, name)
			if err != nil && err != errChanged && !gone(err) {
				return false, err
			}
			if child == nil {
				continue
			}
			if goOn, err := descend(child, below, depth+1); !goOn || err != nil {
				return false, err
			}
		}
		return true, nil
	}
	names, err := parsePath(path)
	if err != nil {
		return err
	}
	return r.state.lookup(names, path, lookupOptions{followLeaf: true}, func(at location) error {
		dir, err := openLeafDir(at, path)
		if err != nil {
			return err
		}
		_, err = descend(dir, names, 1)
		return err
	})
}

// Write creates the file. If one is there already, ReplaceExisting swaps it atomically and RefuseExisting fails.
func (r *Root) Write(path string, data Data, ifExists IfExists) error {
	replace := ifExists == ReplaceExisting
	return r.state.at(path, lookupOptions{followLeaf: replace, makeParents: true, changes: true}, func(at location) error {
		existing, err := lstatIfThere(at.dir, cmp.Or(at.leaf, "."))
		switch {
		case err != nil:
			return err
		case existing != nil && !replace:
			return refuse(Exists, path)
		case existing != nil && !existing.Mode().IsRegular():
			return refuse(NotAFile, path)
		}
		mode := fileMode
		if existing != nil && r.state.keepPermissions {
			mode = existing.Mode().Perm()
		}
		if replace {
			return writeViaTemp(at.dir, at.leaf, mode, data, path)
		}
		return writeExclusive(at.dir, at.leaf, mode, data, path, nil)
	})
}

// Remove removes a file or a link.
func (r *Root) Remove(path string) error {
	return r.state.withEntry(path, func(at location) error {
		info, err := at.dir.Lstat(at.leaf)
		if err != nil {
			return err
		}
		// os.Root.Remove would take an empty directory as well.
		if info.IsDir() {
			return refuse(NotAFile, path)
		}
		return remove(at.dir, at.leaf)
	})
}

// RemoveTree removes what is at the path, with everything in it. Nothing there is no failure. Links are removed, not
// entered. The root itself is refused.
func (r *Root) RemoveTree(path string) error {
	err := r.state.withEntry(path, func(at location) error { return removeAll(at.dir, at.leaf) })
	if errors.Is(err, NotFound) {
		return nil
	}
	return err
}

// Rename moves a file or directory. It refuses if the destination exists.
func (r *Root) Rename(from, to string) error {
	floor := len(r.state.floor)
	return r.state.withEntry(from, func(source location) error {
		if _, err := source.dir.Lstat(source.leaf); err != nil {
			return err
		}
		return r.state.at(to, lookupOptions{makeParents: true, changes: true}, func(target location) error {
			if target.leaf == "" {
				return refuse(Exists, to)
			}
			if err := refuseExisting(target.dir, target.leaf, to); err != nil {
				return err
			}
			// os.Root renames between two names below one directory, so this goes by the real names from the root.
			// It stays inside the root. But os.Root looks the names up again, so the read-only check can be raced here.
			return r.state.lookup(nil, to, lookupOptions{}, func(root location) error {
				return rename(root.dir, filepath.Join(source.names[floor:]...), filepath.Join(target.names[floor:]...))
			})
		})
	})
}

// WriteTree writes a whole directory in this one, or nothing. One name, from anyone. Refuses if it exists at the start.
// maxEntries counts what the call creates, not what is handed in.
func (r *Root) WriteTree(
	name string, entries iter.Seq2[TreeEntry, error], maxEntries, maxTotalBytes Limit,
) (*OwnedRoot, error) {
	if err := parseName(name); err != nil {
		return nil, err
	}
	entriesLeft, budget := maxEntries.most, maxTotalBytes.most
	count := func() error {
		if entriesLeft--; entriesLeft < 0 {
			return refuse(LimitExceeded, name)
		}
		return nil
	}
	made := r.state
	made.keepPermissions = false
	// The parent stays open throughout, so that the last step and the removal after a failure reach the same directory.
	err := r.state.lookup([]string{name}, name, lookupOptions{changes: true}, func(at location) error {
		if err := refuseExisting(at.dir, name, name); err != nil {
			return err
		}
		temp := tempName()
		if err := at.dir.Mkdir(temp, dirMode); err != nil {
			return err
		}
		defer removeAll(at.dir, temp) // nothing has that name once the tree is in place
		staged := made
		staged.floor = append(slices.Clone(at.names[:len(at.names)-1]), temp)
		for entry, err := range entries {
			if err != nil {
				return err
			}
			path, file := entry.parts()
			err := staged.at(path, lookupOptions{makeParents: true, onMkdir: count}, func(at location) error {
				if at.leaf == "" {
					return refuse(InvalidPath, path)
				}
				if file == nil {
					err := at.dir.Mkdir(at.leaf, dirMode)
					if errors.Is(err, fs.ErrExist) {
						return nil
					}
					return cmp.Or(err, count())
				}
				if err := count(); err != nil {
					return err
				}
				mode := fileMode
				if file.Executable {
					mode = executableMode
				}
				return writeExclusive(at.dir, at.leaf, mode, Stream(file.Content, NoLimit()), path, &budget)
			})
			if err != nil {
				return err
			}
		}
		made.floor = slices.Clone(at.names)
		return rename(at.dir, temp, name)
	})
	if err != nil {
		return nil, err
	}
	return &OwnedRoot{&Root{made}}, nil
}

// EnsureRoot is a narrower root at a directory in this one, created if it is missing.
// One name, from anyone, and never a path.
func (r *Root) EnsureRoot(name string) (*Root, error) {
	if err := parseName(name); err != nil {
		return nil, err
	}
	narrower := r.state
	err := r.state.lookup([]string{name}, name, lookupOptions{followLeaf: true}, func(at location) error {
		dir, err := openLeafDir(at, name)
		if err != nil {
			return err
		}
		narrower.floor = slices.Clone(at.names)
		return dir.Close()
	})
	if errors.Is(err, NotFound) {
		// The extra name is never touched: it makes the directory itself one of the parents to create.
		options := lookupOptions{makeParents: true, changes: true}
		err = r.state.lookup([]string{name, tempName()}, name, options, func(at location) error {
			narrower.floor = slices.Clone(at.names[:len(at.names)-1])
			return nil
		})
	}
	if err != nil {
		return nil, err
	}
	return &Root{narrower}, nil
}

// CreateRoot makes a new directory in this one. It refuses if anything is already there. One name, like EnsureRoot.
func (r *Root) CreateRoot(name string) (*OwnedRoot, error) {
	if err := parseName(name); err != nil {
		return nil, err
	}
	return r.state.makeRoot(name, name)
}

// WithReadOnly is the same root, refusing every change under these directories, by any path or link. Touches nothing.
func (r *Root) WithReadOnly(dirs []TrustedPath) *Root {
	guarded := r.state
	guarded.readOnly = slices.Clip(guarded.readOnly)
	for _, dir := range dirs {
		guarded.readOnly = append(guarded.readOnly, dir.path)
	}
	return &Root{guarded}
}

// PathForSubprocess is where something inside this root is on the host, for a process to be spawned on it.
// The process looks the path up again, so what was checked here holds for this instant only.
func (r *Root) PathForSubprocess(path string) (host SubprocessPath, err error) {
	err = r.state.at(path, lookupOptions{followLeaf: true}, func(at location) error {
		if _, err := at.dir.Lstat(cmp.Or(at.leaf, ".")); err != nil {
			return err
		}
		top, err := filepath.EvalSymlinks(r.state.top)
		host = SubprocessPath{filepath.Join(append([]string{top}, at.names...)...)}
		return err
	})
	if err != nil {
		return SubprocessPath{}, err
	}
	return host, nil
}

// OwnedRoot is a root this process created. Only such a root can delete itself.
type OwnedRoot struct{ *root }

// root makes the field of an OwnedRoot one that no other package can set.
type root = Root

// Destroy removes the directory and everything in it.
func (r *OwnedRoot) Destroy() error {
	last := len(r.state.floor) - 1
	parent := r.state
	parent.floor = r.state.floor[:last]
	_, err := present(parent.lookup([]string{r.state.floor[last]}, "", lookupOptions{changes: true}, func(at location) error {
		if existing, err := lstatIfThere(at.dir, at.leaf); err != nil || existing != nil && !existing.IsDir() {
			return cmp.Or(err, refuse(NotADirectory, ""))
		}
		return removeAll(at.dir, at.leaf)
	}))
	return err
}

// SubprocessPath is where something in a Root is on the host, for a process. Its name may come from anyone, so it is no
// TrustedPath.
type SubprocessPath struct{ value string }

func (p SubprocessPath) Value() string { return p.value }

// ReadSecretFile reads a secret this program wrote. found is false if there is none.
// It is refused if anyone else can read or write it.
func ReadSecretFile(path TrustedPath) (data []byte, found bool, err error) {
	return readChecked(path, check{forbidden: 0o077, fix: "chmod 600"})
}

// ReadConfigFile reads a file that decides where secrets go. found is false if there is none.
// It is refused if anyone else can change it.
func ReadConfigFile(path TrustedPath) (data []byte, found bool, err error) {
	return readChecked(path, check{forbidden: 0o022, fix: "chmod go-w"})
}

// ReadUncheckedFile has no checks and no caps. found is false if there is no file.
// It is for a file that someone else puts in place and rotates, such as a projected token.
func ReadUncheckedFile(path TrustedPath) (data []byte, found bool, err error) {
	data, err = os.ReadFile(path.path)
	found, err = present(translate(err, path.path))
	return data, found, err
}

// WriteSecretFile writes a file that is owner-only from the first instant, replaced atomically.
// Missing parents are owner-only. A link there is replaced.
func WriteSecretFile(path TrustedPath, data []byte) error {
	return writeTrusted(path, data, fileMode, dirMode)
}

// WriteConfigFile writes a file that everyone may read and only the owner may change, replaced atomically.
// Missing parents get what the umask leaves of 0755. A link there is replaced.
func WriteConfigFile(path TrustedPath, data []byte) error {
	return writeTrusted(path, data, publicFileMode, publicDirMode)
}

// OpenUploadFile opens a file to send, read-only. The errors are those of package os. The caller closes it.
func OpenUploadFile(path TrustedPath) (*os.File, error) { return os.Open(path.uncollapsed) }

// WriteDownloadFile saves a response, written in place. A new file gets what the umask leaves of 0666. The errors are
// those of package os.
func WriteDownloadFile(path TrustedPath, data io.Reader, ifExists IfExists) error {
	how := os.O_EXCL
	if ifExists == ReplaceExisting {
		how = os.O_TRUNC
	}
	file, err := os.OpenFile(path.uncollapsed, os.O_WRONLY|os.O_CREATE|how, 0o666)
	if err != nil {
		return err
	}
	_, err = io.Copy(file, data)
	return cmp.Or(err, file.Close())
}

// ResolveTrusted is where a trusted path leads, then where each link on the way sits.
// Missing names are kept as written.
func ResolveTrusted(path string) ([]string, error) {
	places, _, err := walkTrusted(path)
	return places, translate(err, path)
}

// InsideAny says whether a resolved host path is inside one of the directories.
// It is for the process package, so that both fold alike.
func InsideAny(dirs []TrustedPath) (func(resolved string) bool, error) {
	var prefixes [][]string
	for _, dir := range dirs {
		places, err := ResolveTrusted(dir.path)
		if err != nil {
			return nil, err
		}
		prefixes = append(prefixes, fold(splitPath(places[0])))
	}
	return func(resolved string) bool {
		names := fold(splitPath(resolved))
		return slices.ContainsFunc(prefixes, func(prefix []string) bool { return startsWith(names, prefix) })
	}, nil
}

// FoldName gives one spelling to the names that some file system takes for one entry. Only for refusing: it folds too
// much.
func FoldName(name string, windows bool) string {
	name = strings.Map(func(r rune) rune { // without the characters that HFS+ ignores
		if 0x200c <= r && r <= 0x200f || 0x202a <= r && r <= 0x202e || 0x206a <= r && r <= 0x206f || r == 0xfeff {
			return -1
		}
		return r
	}, name)
	// Lower case alone keeps the long s, the dotless i and the final sigma apart, upper case alone the capital sharp s.
	name = fullFolding.Replace(strings.ToLower(strings.ToUpper(norm.NFD.String(name))))
	if windows { // without a stream and without trailing dots and spaces
		name, _, _ = strings.Cut(name, ":")
		name = strings.TrimRight(name, ". ")
	}
	return name
}

func fold(names []string) []string {
	folded := make([]string, len(names))
	for i, name := range names {
		folded[i] = FoldName(name, windows)
	}
	return folded
}

// fullFolding holds letters whose case folding is more than one letter, each in front of its folding. Of the 104 lines
// with status F in CaseFolding.txt of Unicode 17.0 these 16 are left once FoldName has done the rest.
var fullFolding = strings.NewReplacer(strings.Fields("\u00df ss \u0149 \u02bcn \u0587 \u0565\u0582 \u1e9a a\u02be " +
	"\ufb00 ff \ufb01 fi \ufb02 fl \ufb03 ffi \ufb04 ffl \ufb05 st \ufb06 st " +
	"\ufb13 \u0574\u0576 \ufb14 \u0574\u0565 \ufb15 \u0574\u056b \ufb16 \u057e\u0576 \ufb17 \u0574\u056d")...)

// nameProblem says why a name from untrusted input is refused, or "".
func nameProblem(name string, windows bool) string {
	switch {
	case strings.ContainsFunc(name, isUnprintable), !utf8.ValidString(name):
		// Walk would not list a name that is not valid UTF-8.
		return "the name has a character that cannot be shown"
	case isTempName(name):
		// What a listing leaves out, no input can name. Or an archive could plant what nobody sees.
		return "the name is reserved for temporary files"
	case windows && windowsAlias.MatchString(name):
		return "Windows takes the name for another file or for a device"
	}
	return ""
}

func checkName(name, shown string) error {
	if why := nameProblem(name, windows); why != "" {
		return refuseBecause(InvalidPath, shown, why)
	}
	return nil
}

// parsePath turns a relative path into a list of names. The empty list is the root itself.
func parsePath(path string) ([]string, error) {
	if len(path) > maxPathBytes {
		return nil, refuseBecause(InvalidPath, path, "the path is too long")
	}
	if path != "" && isSeparator(rune(path[0])) {
		return nil, refuseBecause(InvalidPath, path, "the path must be relative")
	}
	var names []string
	for _, part := range splitPath(path) {
		// Collapsed before lookup, as filepath.Clean does: a/../b is b, whatever a is.
		if part != ".." {
			names = append(names, part)
		} else if len(names) == 0 {
			return nil, refuse(EscapesRoot, path)
		} else {
			names = names[:len(names)-1]
		}
	}
	if len(names) > maxLevels {
		return nil, refuseBecause(InvalidPath, path, "the path is too long")
	}
	for _, name := range names {
		if err := checkName(name, path); err != nil {
			return nil, err
		}
	}
	return names, nil
}

func parseName(name string) error {
	if name == "" || name == "." || name == ".." || strings.ContainsFunc(name, isSeparator) {
		return refuseBecause(InvalidPath, name, "one file name is expected")
	}
	return checkName(name, name)
}

func tempName() string {
	var random [8]byte
	rand.Read(random[:]) // never fails: it crashes the program instead
	return ".secure-fs-tmp-" + hex.EncodeToString(random[:])
}

func startsWith(names, prefix []string) bool {
	return len(names) >= len(prefix) && slices.Equal(names[:len(prefix)], prefix)
}

func splitPath(path string) []string {
	return slices.DeleteFunc(strings.FieldsFunc(path, isSeparator), func(part string) bool { return part == "." })
}

// state is what a root is: a trusted directory, and the real names from there down to the root. Nothing is held open.
type state struct {
	top             string
	floor           []string
	keepPermissions bool
	readOnly        []string
}

type location struct {
	// dir is the open parent of the leaf, or the root's own directory when leaf is "".
	dir  *os.Root
	leaf string
	// names are the real names from the top, after every link was resolved.
	names []string
}

type lookupOptions struct {
	followLeaf  bool
	makeParents bool
	changes     bool
	onMkdir     func() error
}

// at looks up a path as it came in.
func (s state) at(path string, options lookupOptions, use func(location) error) error {
	names, err := parsePath(path)
	if err != nil {
		return err
	}
	return s.lookup(names, path, options, use)
}

// lookup looks names up one at a time below the root and hands over the open parent of the last one.
func (s state) lookup(names []string, shown string, options lookupOptions, use func(location) error) error {
	guard := func([]string, *os.Root, string, bool) error { return nil }
	if options.changes && len(s.readOnly) > 0 {
		var err error
		if guard, err = s.readOnlyGuard(shown); err != nil {
			return err
		}
	}
	floor := len(s.floor)
	parts := slices.Concat(s.floor, names)
	links, steps := 0, 0
	spendLink := func() error {
		if links++; links > maxLinks {
			return refuse(EscapesRoot, shown)
		}
		return nil
	}
	follow := func(i int, target string) error {
		if i < floor || filepath.IsAbs(target) || target != "" && isSeparator(rune(target[0])) {
			return refuse(EscapesRoot, shown)
		}
		if err := spendLink(); err != nil {
			return err
		}
		targetParts := splitPath(target)
		for _, part := range targetParts {
			if part == ".." {
				continue
			}
			if err := checkName(part, shown); err != nil {
				return err
			}
		}
		parts = slices.Replace(parts, i, i+1, targetParts...)
		return nil
	}
	ownPath := func(err error) error {
		if errors.Is(err, notADirectory) {
			return refuseBecause(NotADirectory, "", "the root is not a directory")
		}
		return err
	}
	// One pass from the top. again means that parts changed, and the pass has to start over.
	pass := func() (again bool, err error) {
		dir, err := openTop(s.top)
		if err != nil {
			return false, ownPath(err)
		}
		defer func() { dir.Close() }()
		for i := 0; i < len(parts); i++ {
			part := parts[i]
			if steps++; steps > maxSteps {
				return false, refuse(EscapesRoot, shown)
			}
			// Only a link's target has "..". What comes before it is real, so dropping one name is what the OS does.
			if part == ".." {
				if i <= floor {
					return false, refuse(EscapesRoot, shown)
				}
				parts = slices.Delete(parts, i-1, i+1)
				return true, nil
			}
			// Everything before position i is real by the time this runs, so the comparison is on real names.
			if err := guard(parts[:i+1], dir, part, false); err != nil {
				return false, err
			}
			if i == len(parts)-1 && i >= floor {
				if !options.followLeaf {
					break
				}
				target, isLink, err := readLink(dir, part)
				if err != nil {
					return false, err
				}
				if !isLink {
					break
				}
				return true, follow(i, target)
			}
			if options.makeParents && i >= floor {
				err := dir.Mkdir(part, dirMode)
				if err == nil && options.onMkdir != nil {
					err = options.onMkdir()
				}
				if err != nil && !errors.Is(err, fs.ErrExist) {
					return false, err
				}
			}
			child, target, err := openDir(dir, part)
			switch {
			case err == errChanged:
				return true, spendLink()
			case err != nil && i < floor:
				return false, ownPath(err)
			case err != nil:
				return false, err
			case child == nil:
				return true, follow(i, target)
			}
			dir.Close()
			dir = child
		}
		at := location{dir: dir, names: parts}
		if len(parts) > floor {
			at.leaf = parts[len(parts)-1]
		}
		if err := guard(parts, dir, cmp.Or(at.leaf, "."), true); err != nil {
			return false, err
		}
		before("use")
		return false, use(at)
	}
	for {
		again, err := pass()
		if err != nil {
			return translate(err, shown)
		}
		if !again {
			return nil
		}
	}
}

func openLeafDir(at location, shown string) (*os.Root, error) {
	// For the root itself a second handle, because the caller closes what it is given.
	child, _, err := openDir(at.dir, cmp.Or(at.leaf, "."))
	if err == nil && child == nil || err == errChanged {
		return nil, refuse(EscapesRoot, shown)
	}
	return child, err
}

// A directory reached during a lookup is an *os.Root, and every operation on an entry hands it one name.
// So names resolve against an open descriptor, and a swapped parent cannot redirect them.
func openTop(path string) (*os.Root, error) {
	if path == "" {
		return nil, refuse(InvalidPath, path)
	}
	if !windows {
		// With "/." only a directory opens. Without it, a FIFO at the path would block the open for good.
		path += "/."
	}
	dir, err := os.OpenRoot(path)
	if err != nil && !hasErrno(err) {
		// os.OpenRoot has one failure of its own, and it is not an errno.
		return nil, notADirectory
	}
	return dir, err
}

// openDir opens the child directory, or returns the target if the entry is a link (child is then nil). os.Root follows
// a link that stays inside it. So the entry is looked at first, and what was opened has to be that same directory.
func openDir(dir *os.Root, name string) (child *os.Root, link string, err error) {
	seen, err := dir.Lstat(name)
	if err != nil {
		return nil, "", err
	}
	if seen.Mode()&fs.ModeSymlink != 0 {
		link, err = dir.Readlink(name)
		return nil, link, err
	}
	if !seen.IsDir() {
		return nil, "", notADirectory
	}
	if err := before("open"); err != nil {
		return nil, "", err
	}
	// With "/." only a directory opens. Without it, a FIFO swapped in just now would block the open for good.
	child, err = dir.OpenRoot(name + "/.")
	if err != nil {
		if !hasErrno(err) {
			return nil, "", errChanged
		}
		return nil, "", err
	}
	opened, err := child.Stat(".")
	if err = cmp.Or(err, before("compare")); err == nil && !os.SameFile(seen, opened) {
		err = errChanged
	}
	if err != nil {
		child.Close()
		return nil, "", err
	}
	return child, "", nil
}

// errChanged says that an entry turned into something else while it was being opened.
var errChanged = errors.New("changed")

var notADirectory = func() syscall.Errno {
	if windows {
		return 267 // ERROR_DIRECTORY. syscall.ENOTDIR is also what Windows says of a missing parent.
	}
	return syscall.ENOTDIR
}()

func readLink(dir *os.Root, name string) (target string, isLink bool, err error) {
	info, err := lstatIfThere(dir, name)
	if err != nil || info == nil || info.Mode()&fs.ModeSymlink == 0 {
		return "", false, err
	}
	target, err = dir.Readlink(name)
	return target, err == nil, err
}

// lstatIfThere is nil, nil when nothing is there.
func lstatIfThere(dir *os.Root, name string) (fs.FileInfo, error) {
	info, err := dir.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return info, err
}

func refuseExisting(dir *os.Root, name, shown string) error {
	if existing, err := lstatIfThere(dir, name); existing != nil || err != nil {
		return cmp.Or(err, refuse(Exists, shown))
	}
	return nil
}

// places is what ResolveTrusted returns.
// ups is each ".." on the way, as an entry of the directory it steps out of. Moving that directory moves the path.
func walkTrusted(path string) (places, ups []string, err error) {
	if !filepath.IsAbs(path) {
		return nil, nil, syscall.EINVAL // the zero TrustedPath
	}
	var links []string
	topOf := func(absolute string) string { return filepath.VolumeName(absolute) + string(filepath.Separator) }
	at := topOf(path)
	// Cut behind the volume name, not behind at: a share on Windows (\\host\share) has no separator after it.
	steps := 0
	for rest := splitPath(path[len(at)-1:]); len(rest) > 0; {
		if steps++; steps > maxSteps {
			return nil, nil, syscall.ELOOP
		}
		name := rest[0]
		rest = rest[1:]
		// Join steps up for "..". A link's target can contain it, and so can a path that is handed over as written.
		next := filepath.Join(at, name)
		if name == ".." {
			ups = append(ups, at+string(filepath.Separator)+name)
		}
		info, err := os.Lstat(next)
		// Go takes a Windows junction for an irregular file.
		isLink := err == nil && (info.Mode()&fs.ModeSymlink != 0 || windows && info.Mode().Type() == fs.ModeIrregular)
		switch {
		case name == "..", err == nil && !isLink, errors.Is(err, fs.ErrNotExist), errors.Is(err, syscall.ENOTDIR):
			at = next
			// On Windows an entry can have a short name too. This gives the long one.
			if windows && err == nil {
				if at, err = filepath.EvalSymlinks(next); err != nil {
					return nil, nil, err
				}
			}
			continue
		case err != nil:
			return nil, nil, err
		}
		target, err := os.Readlink(next)
		if err != nil {
			return nil, nil, err
		}
		if links = append(links, next); len(links) > maxTrustedLinks {
			return nil, nil, syscall.ELOOP
		}
		if filepath.IsAbs(target) {
			at = topOf(target)
			target = target[len(at)-1:]
		}
		rest = append(splitPath(target), rest...)
	}
	return append([]string{at}, links...), ups, nil
}

// readOnlyGuard refuses an entry of dir, with its names counted from the top, that is inside a read-only directory.
// whole: or that contains one.
// Both sides are resolved first. Every link and every ".." that a read-only path goes through is read-only too.
func (s state) readOnlyGuard(shown string) (func(names []string, dir *os.Root, name string, whole bool) error, error) {
	// Some disks give an entry a second name, such as the short names of a Windows disk on Linux. So an entry counts under
	// the names of the first path that led to it. Windows itself has no such names left: parsePath refuses them.
	type known struct {
		fs.FileInfo
		names []string
	}
	var entries []known
	enter := func(parent []string, name string, info fs.FileInfo) []string {
		names := slices.Concat(parent, fold([]string{name}))
		if info == nil || windows {
			return names
		}
		for _, entry := range entries {
			if os.SameFile(info, entry.FileInfo) {
				return entry.names
			}
		}
		entries = append(entries, known{info, names})
		return names
	}
	namesAt := map[string][]string{}
	var namesOf func(path string) []string
	namesOf = func(path string) []string {
		names, ok := namesAt[path]
		if up := filepath.Dir(path); !ok && up == path {
			names = fold(splitPath(path))
		} else if !ok {
			info, err := os.Lstat(path)
			if err != nil {
				info = nil
			}
			names = enter(namesOf(up), filepath.Base(path), info)
		}
		namesAt[path] = names
		return names
	}
	var top []string
	var dirs [][]string
	for i, path := range append([]string{s.top}, s.readOnly...) {
		places, ups, err := walkTrusted(path)
		if err != nil {
			return nil, refuseBecause(ReadOnly, shown, "a read-only directory could not be resolved")
		}
		if i == 0 {
			top = namesOf(places[0])
			continue
		}
		for _, place := range places {
			dirs = append(dirs, namesOf(place))
		}
		for _, up := range ups {
			dirs = append(dirs, append(slices.Clone(namesOf(filepath.Dir(up))), ".."))
		}
	}
	// What the names lead to so far, by their number. The lookup asks about each entry on the way in turn.
	real := map[int][]string{0: top}
	return func(names []string, dir *os.Root, name string, whole bool) error {
		last := len(names)
		if last > 0 {
			info, err := lstatIfThere(dir, name)
			if err != nil {
				return err
			}
			real[last] = enter(real[last-1], names[last-1], info)
		}
		for _, readOnly := range dirs {
			if startsWith(real[last], readOnly) || whole && startsWith(readOnly, real[last]) {
				return refuse(ReadOnly, shown)
			}
		}
		return nil
	}, nil
}

func (s state) withFile(path string, use func(file *os.File, size int64) error) error {
	return s.at(path, lookupOptions{followLeaf: true}, func(at location) error {
		if at.leaf == "" {
			return refuse(NotAFile, path)
		}
		file, err := at.dir.OpenFile(at.leaf, os.O_RDONLY|nonblocking, 0)
		if err != nil {
			return err
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return refuse(NotAFile, path)
		}
		return use(file, info.Size())
	})
}

// readCapped reads to the end, not to the size stat reported: the file can grow in between.
func readCapped(file *os.File, maxBytes Limit, shown string) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(file, maxBytes.oneMore()))
	if err == nil && int64(len(data)) > maxBytes.most {
		return nil, refuse(TooLarge, shown)
	}
	return data, err
}

type check struct {
	forbidden fs.FileMode // the permission bits that must not be set
	fix       string
}

func readChecked(path TrustedPath, check check) ([]byte, bool, error) {
	shown := path.path
	read := func() ([]byte, error) {
		file, err := os.OpenFile(shown, os.O_RDONLY|nonblocking, 0)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, refuse(NotAFile, shown)
		}
		// Windows has neither uids nor these mode bits.
		if uid := euid(); uid != -1 {
			owner := ownerOf(info)
			// A container that runs as the root user and reads a bind-mounted home is common.
			ownerOk := uid == 0 || owner == uid || owner == 0
			if mode := info.Mode().Perm(); !ownerOk || mode&check.forbidden != 0 {
				if !ownerOk {
					check.fix = fmt.Sprint("chown ", uid)
				}
				return nil, refuseBecause(InsecurePermissions, shown, fmt.Sprintf(
					"It belongs to uid %d with mode %04o. It must belong to uid %d or to the root user, with none of the bits %04o. Fix: %s",
					owner, mode, uid, check.forbidden, check.fix))
			}
		}
		return readCapped(file, AtMost(maxCheckedBytes), shown)
	}
	data, err := read()
	found, err := present(translate(err, shown))
	return data, found, err
}

func statOf(info fs.FileInfo) Stat {
	kind := KindOther
	switch mode := info.Mode(); {
	case mode.IsRegular():
		kind = KindFile
	case mode.IsDir():
		kind = KindDir
	case mode&fs.ModeSymlink != 0:
		kind = KindLink
	}
	return Stat{kind, info.Size(), info.ModTime().UnixNano(), ctimeNs(info), info.Mode()&0o100 != 0}
}

// openFile keeps the rest of *os.File away from the caller.
type openFile struct {
	file *os.File
	size int64
}

func (f openFile) Size() int64                                { return f.size }
func (f openFile) Read(p []byte) (int, error)                 { return f.file.Read(p) }
func (f openFile) ReadAt(p []byte, offset int64) (int, error) { return f.file.ReadAt(p, offset) }

// list reads the names a batch at a time, so that no more than keep lets through is held.
func list(dir *os.Root, keep func(name string) (bool, error)) (listed []string, err error) {
	before("list")
	handle, err := dir.Open(".")
	if err != nil {
		return nil, err
	}
	defer handle.Close()
	for {
		names, err := handle.Readdirnames(1024)
		for _, name := range names {
			if kept, err := keep(name); err != nil {
				return nil, err
			} else if kept {
				listed = append(listed, name)
			}
		}
		if err == io.EOF {
			return listed, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

func writeViaTemp(dir *os.Root, leaf string, mode fs.FileMode, data Data, shown string) error {
	temp := tempName()
	if err := writeExclusive(dir, temp, mode, data, shown, nil); err != nil {
		return err
	}
	err := rename(dir, temp, leaf)
	if err != nil {
		remove(dir, temp)
	}
	// os.Root says EEXIST for a directory at the new name, where the kernel says EISDIR.
	if errors.Is(err, fs.ErrExist) {
		return refuse(NotAFile, shown)
	}
	return err
}

// common is what is left of a limit on all the files of a tree together.
func writeExclusive(dir *os.Root, name string, mode fs.FileMode, data Data, shown string, common *int64) (err error) {
	file, err := dir.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, fileMode)
	if err != nil {
		return err
	}
	defer func() {
		// Some network disks say only now that the data did not fit.
		if err = cmp.Or(err, file.Close()); err != nil {
			remove(dir, name)
		}
	}()
	// On the open file, and before any data is in it. Without it the file stays owner-only.
	if mode != fileMode {
		if err := attempt("chmod", func() error { return file.Chmod(mode) }); err != nil && !notOnThisDisk(err) {
			return err
		}
	}
	if data.source == nil {
		data.source = bytes.NewReader(data.bytes)
	}
	left, tooMuch := &data.limit.most, TooLarge
	if common != nil {
		left, tooMuch = common, LimitExceeded
	}
	var written int64
	err = attempt("write", func() (err error) {
		written, err = io.Copy(file, io.LimitReader(data.source, Limit{*left}.oneMore()))
		return err
	})
	if *left -= written; err == nil && *left < 0 {
		err = refuse(tooMuch, shown)
	}
	// No sync for an entry of a tree that is being staged: nothing syncs the rename that puts the tree in place.
	if err != nil || common != nil {
		return err
	}
	if err := attempt("sync", file.Sync); err != nil && !notOnThisDisk(err) {
		return err
	}
	return nil
}

// makeRoot's name may be one that the package reserved for itself.
func (s state) makeRoot(name, shown string) (*OwnedRoot, error) {
	made := s
	made.keepPermissions = false
	err := s.lookup([]string{name}, shown, lookupOptions{changes: true}, func(at location) error {
		made.floor = slices.Clone(at.names)
		return at.dir.Mkdir(at.leaf, dirMode)
	})
	if err != nil {
		return nil, err
	}
	return &OwnedRoot{&Root{made}}, nil
}

func ensureRootAt(dir TrustedPath, replacedFiles ReplacedFiles, mode fs.FileMode) (*Root, error) {
	err := os.MkdirAll(dir.path, mode)
	if errors.Is(err, fs.ErrExist) { // a link that leads nowhere or to itself
		return nil, refuse(NotADirectory, dir.path)
	}
	if err != nil {
		return nil, translate(err, dir.path)
	}
	return RootAt(dir, replacedFiles), nil
}

func writeTrusted(path TrustedPath, data []byte, mode, parentMode fs.FileMode) error {
	if path.path == "" { // filepath.Dir would make it the working directory
		return refuse(InvalidPath, "")
	}
	parent, err := ensureRootAt(TrustedPath{path: filepath.Dir(path.path)}, OwnerOnly, parentMode)
	if err != nil {
		return err
	}
	return parent.state.lookup([]string{filepath.Base(path.path)}, path.path, lookupOptions{}, func(at location) error {
		if err := writeViaTemp(at.dir, at.leaf, mode, Bytes(data), path.path); err != nil {
			return err
		}
		// So that the rename itself is on disk after a crash. Best effort: not every file system allows it.
		if handle, err := at.dir.Open("."); err == nil {
			attempt("sync", handle.Sync)
			handle.Close()
		}
		return nil
	})
}

// withEntry is for a call that removes or moves what is at the path. The root itself is refused.
func (s state) withEntry(path string, use func(location) error) error {
	return s.at(path, lookupOptions{changes: true}, func(at location) error {
		if at.leaf == "" {
			return refuse(InvalidPath, path)
		}
		return use(at)
	})
}

func rename(dir *os.Root, from, to string) error {
	return attempt("rename", func() error { return dir.Rename(from, to) })
}

func remove(dir *os.Root, name string) error {
	return attempt("remove", func() error { return dir.Remove(name) })
}

func removeAll(dir *os.Root, name string) error {
	return attempt("remove", func() error { return dir.RemoveAll(name) })
}

// attempt does one step that changes the disk.
func attempt(step string, do func() error) error {
	if err := before(step); err != nil {
		return err
	}
	return do()
}

func refuse(code Code, path string) error { return refuseBecause(code, path, "") }

func refuseBecause(code Code, path, detail string) error {
	return &Error{Code: code, Path: printable(path), detail: detail}
}

// printable makes a path fit for an error, which ends up in a terminal or a log.
func printable(path string) string {
	// Bytes that are not UTF-8 come out as U+FFFD too.
	return strings.Map(func(r rune) rune {
		if isUnprintable(r) {
			return utf8.RuneError
		}
		return r
	}, path)
}

// The file system errors of the standard library have host paths in their text, so they are translated.
func translate(err error, shown string) error {
	switch err.(type) {
	case *fs.PathError, *os.LinkError, *os.SyscallError, syscall.Errno:
	default:
		return err
	}
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return refuse(NotFound, shown)
	case errors.Is(err, fs.ErrExist):
		return refuse(Exists, shown)
	case errors.Is(err, syscall.EISDIR):
		return refuse(NotAFile, shown)
	case errors.Is(err, notADirectory):
		return refuse(NotADirectory, shown)
	case errors.Is(err, syscall.ENAMETOOLONG):
		return refuse(InvalidPath, shown)
	}
	var errno syscall.Errno
	errors.As(err, &errno)
	return &Error{Code: IO, Path: printable(shown), Errno: errno}
}

// A file that is not there, also because its parent is a file, is an ordinary answer. Every other refusal is an error.
// So is a root that is itself no directory, which is the path "". Or a caller would take the root for gone.
func present(err error) (found bool, _ error) {
	if own, ok := err.(*Error); ok && (own.Code == NotFound || own.Code == NotADirectory && own.Path != "") {
		return false, nil
	}
	return err == nil, err
}

func hasErrno(err error) bool {
	var errno syscall.Errno
	return errors.As(err, &errno)
}

// notOnThisDisk is true for the error of a step that some disks cannot do at all, such as network and FUSE mounts.
func notOnThisDisk(err error) bool {
	return errors.Is(err, errors.ErrUnsupported) || errors.Is(err, syscall.EINVAL)
}

const (
	fileMode       fs.FileMode = 0o600
	executableMode fs.FileMode = 0o700 // WriteTree entries only
	dirMode        fs.FileMode = 0o700
	publicFileMode fs.FileMode = 0o644 // WriteConfigFile only
	publicDirMode  fs.FileMode = 0o755 // WriteConfigFile only
	// links followed in one lookup, which is os.Root's limit too. An entry that changes while it is opened counts as one
	maxLinks = 8
	// names looked at in one lookup. A link, and each ".." in its target, starts again from the top
	maxSteps        = 8192
	maxPathBytes    = 4096        // the OS limit for a path. The lookup never hands the OS the whole path
	maxLevels       = 128         // names in a path. Walk goes one level deeper
	maxTrustedLinks = 40          // the kernel's limit, for a path the OS would resolve itself
	maxCheckedBytes = 1024 * 1024 // the readers that check the owner and the mode of a file
	windows         = runtime.GOOS == "windows"
)

var (
	isTempName = regexp.MustCompile(`^\.secure-fs-tmp-[0-9a-f]{16}$`).MatchString
	// A trailing dot or space, a colon, a short name, a device with or without an extension.
	windowsAlias = regexp.MustCompile(`(?i)[. ]$|:|~[0-9]|^(con|prn|aux|nul|(com|lpt)[1-9¹²³]|con(in|out)\$) *(\.|$)`)
)

func isSeparator(r rune) bool { return r == '/' || r < utf8.RuneSelf && os.IsPathSeparator(uint8(r)) }

// isUnprintable is true for C0, DEL, C1, the line separators and the characters that reorder text.
func isUnprintable(r rune) bool {
	return r < 0x20 || 0x7f <= r && r <= 0x9f || r == 0x061c || r == 0x200e || r == 0x200f ||
		0x2028 <= r && r <= 0x202e || 0x2066 <= r && r <= 0x2069
}

// Only the tests of the package replace these two. before runs ahead of each step that acts on what an earlier step
// saw: to change the tree at that instant, or to return the error that the step fails with (not for use and list).
var (
	before = func(step string) error { return nil }
	euid   = os.Geteuid
)
