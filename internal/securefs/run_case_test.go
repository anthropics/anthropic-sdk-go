//go:build linux

package securefs

// Runs one case of testdata/cases.json.

import (
	"bytes"
	"cmp"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"iter"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

type object = map[string]any

type testCase struct {
	Name     string
	Requires []string
	Fixtures []string
	Tree     json.RawMessage
	Steps    json.RawMessage
	After    json.RawMessage
}

type table struct {
	Fixtures map[string]json.RawMessage
	Cases    []testCase
}

var tempNameRE = regexp.MustCompile(`^\.secure-fs-tmp-[0-9a-f]{16}$`)

var errnos = map[string]syscall.Errno{
	"EACCES": syscall.EACCES, "EINVAL": syscall.EINVAL, "EIO": syscall.EIO, "ELOOP": syscall.ELOOP,
}

// get is the value of a key. A key that is missing or null has none.
func get[T any](box *sandbox, from object, key string) (T, bool) {
	value, _ := from[key]
	if value == nil {
		var zero T
		return zero, false
	}
	typed, ok := value.(T)
	if !ok {
		box.failf("key %q is a %T", key, value)
	}
	return typed, true
}

func need[T any](box *sandbox, from object, key string) T {
	value, ok := get[T](box, from, key)
	if !ok {
		box.failf("key %q is missing", key)
	}
	return value
}

func bytesOf(box *sandbox, c object) (data []byte, hasContent bool) {
	text, hasContent := get[string](box, c, "text")
	piece := []byte(text)
	if encoded, ok := get[string](box, c, "hex"); ok {
		decoded, err := hex.DecodeString(encoded)
		box.ok(err)
		piece, hasContent = decoded, true
	}
	times, repeated := get[float64](box, c, "times")
	if !repeated {
		times = 1
	}
	return bytes.Repeat(piece, int(times)), hasContent
}

func expectBytes(box *sandbox, got []byte, want object, what string) {
	if wanted, _ := bytesOf(box, want); !bytes.Equal(got, wanted) {
		box.failf("%s: expected %.300v, got %d bytes %.40q", what, want, len(got), got)
	}
}

func octal(box *sandbox, mode string) uint32 {
	bits, err := strconv.ParseUint(mode, 8, 32)
	box.ok(err)
	return uint32(bits)
}

func modeOf(info fs.FileInfo) string {
	return strconv.FormatUint(uint64(info.Sys().(*syscall.Stat_t).Mode&0o7777), 8)
}

// snapshot is every entry at and below a path: its name, then its kind, mode, and content or link target.
func snapshot(at string) string {
	var out strings.Builder
	filepath.WalkDir(at, func(path string, entry fs.DirEntry, err error) error {
		var info fs.FileInfo
		if err == nil {
			info, err = entry.Info()
		}
		fmt.Fprint(&out, ".", strings.TrimPrefix(path, at), " ")
		switch {
		case err != nil:
			fmt.Fprintln(&out, errors.Unwrap(err))
		case info.Mode().IsRegular():
			data, _ := os.ReadFile(path)
			fmt.Fprintf(&out, "file %s %x\n", modeOf(info), data)
		case info.Mode()&fs.ModeSymlink != 0:
			target, _ := os.Readlink(path)
			fmt.Fprintf(&out, "link %q\n", target)
		default:
			fmt.Fprintln(&out, info.Mode().Type(), modeOf(info))
		}
		return nil
	})
	return out.String()
}

// sandbox is the temp directory of one case, and what the runner itself does to the disk.
type sandbox struct {
	t       *testing.T
	base    string
	where   string
	roots   map[string]any  // *Root or *OwnedRoot
	planted map[string]bool // temp names the case itself put there
	before  map[string]string
}

func (box *sandbox) failf(format string, args ...any) {
	box.t.Helper()
	box.t.Fatalf("%s: %s", box.where, fmt.Sprintf(format, args...))
}

func (box *sandbox) ok(err error) {
	box.t.Helper()
	if err != nil {
		box.failf("%v", err)
	}
}

// fill replaces the placeholder in every string of a part of a case.
func (box *sandbox) fill(raw json.RawMessage) (list []any) {
	if raw != nil {
		box.ok(json.Unmarshal(bytes.ReplaceAll(raw, []byte("$"+"{BASE}"), []byte(box.base)), &list))
	}
	return list
}

func (box *sandbox) at(relative string) string { return box.base + "/" + relative }

func (box *sandbox) rawBytes(raw string) string {
	decoded, err := url.PathUnescape(raw)
	box.ok(err)
	return decoded
}

// path takes the spelling that a Go string can hold: bytes, and no UTF-16 units.
func (box *sandbox) path(from object) string {
	if raw, ok := get[string](box, from, "rawPath"); ok {
		return box.rawBytes(raw)
	}
	return need[string](box, from, "path")
}

func (box *sandbox) make(entry object) {
	at, mode := box.at(box.path(entry)), "644"
	box.ok(os.MkdirAll(filepath.Dir(at), 0o755))
	if tempNameRE.MatchString(filepath.Base(at)) {
		box.planted[at] = true
	}
	switch kind := need[string](box, entry, "kind"); kind {
	case "link":
		box.ok(os.Symlink(need[string](box, entry, "target"), at))
		return
	case "hard-link":
		box.ok(os.Link(box.at(need[string](box, entry, "target")), at))
		return
	case "dir":
		box.ok(os.MkdirAll(at, 0o755))
		mode = "755"
	case "file":
		data, _ := bytesOf(box, entry)
		box.ok(os.WriteFile(at, data, 0o644))
	case "fifo":
		box.ok(syscall.Mkfifo(at, 0o644))
	default:
		box.failf("unknown kind %q", kind)
	}
	if said, ok := get[string](box, entry, "mode"); ok {
		mode = said
	}
	box.ok(syscall.Chmod(at, octal(box, mode)))
}

func (box *sandbox) host(step object) {
	text := func(key string) string { return need[string](box, step, key) }
	switch action := text("host"); action {
	case "add":
		for _, entry := range need[[]any](box, step, "entries") {
			box.make(entry.(object))
		}
	case "remove":
		_, err := os.Lstat(box.at(text("path")))
		box.ok(cmp.Or(err, os.RemoveAll(box.at(text("path")))))
	case "rename":
		box.ok(os.Rename(box.at(text("from")), box.at(text("to"))))
	case "chmod":
		box.ok(syscall.Chmod(box.at(text("path")), octal(box, text("mode"))))
	case "umask":
		syscall.Umask(int(octal(box, text("mode"))))
	case "set-env":
		box.t.Setenv(text("name"), text("value"))
	case "unset-env":
		box.t.Setenv(text("name"), "")
		box.ok(os.Unsetenv(text("name")))
	default:
		box.failf("unknown host step %q", action)
	}
}

// during is what the runner's own code does in the middle of a call.
func (box *sandbox) during(steps []any) {
	for _, step := range steps {
		if step := step.(object); step["host"] != nil {
			box.host(step)
		} else {
			for _, a := range need[[]any](box, step, "check") {
				box.check(a.(object))
			}
		}
	}
}

func (box *sandbox) check(a object) {
	path, is := need[string](box, a, "path"), need[string](box, a, "is")
	at := box.at(path)
	if is == "unchanged" {
		if now := snapshot(at); now != box.before[path] {
			box.failf("%s changed from\n%sto\n%s", path, box.before[path], now)
		}
		return
	}
	info, err := os.Lstat(at)
	found := "other"
	switch {
	case err != nil:
		found = "missing"
	case info.Mode().IsRegular():
		found = "file"
	case info.IsDir():
		found = "dir"
	case info.Mode()&fs.ModeSymlink != 0:
		found = "link"
	}
	if found != is {
		box.failf("%s is %s, want %s", path, found, is)
	}
	if mode, ok := get[string](box, a, "mode"); ok && modeOf(info) != mode {
		box.failf("mode of %s is %s, want %s", path, modeOf(info), mode)
	}
	if _, hasContent := bytesOf(box, a); hasContent {
		data, _ := os.ReadFile(at)
		expectBytes(box, data, a, "content of "+path)
	}
	if names, ok := get[[]any](box, a, "names"); ok {
		entries, _ := os.ReadDir(at)
		got := []any{}
		for _, entry := range entries {
			got = append(got, entry.Name())
		}
		if !slices.Equal(got, names) {
			box.failf("names in %s are %q, want %q", path, got, names)
		}
	}
	if target, ok := get[string](box, a, "target"); ok {
		if got, _ := os.Readlink(at); got != target {
			box.failf("target of %s is %q, want %q", path, got, target)
		}
	}
}

func (box *sandbox) leftoverTempNames() (left []string) {
	filepath.WalkDir(box.base, func(path string, _ fs.DirEntry, _ error) error {
		if tempNameRE.MatchString(filepath.Base(path)) && !box.planted[path] {
			left = append(left, path)
		}
		return nil
	})
	return left
}

// dispose is for t.TempDir, which removes the directory: a case can leave a directory with mode 0.
func (box *sandbox) dispose() {
	filepath.WalkDir(box.base, func(path string, entry fs.DirEntry, _ error) error {
		if entry != nil && entry.IsDir() {
			os.Chmod(path, 0o700)
		}
		return nil
	})
}

func (box *sandbox) trusted(t object) (at TrustedPath, found bool, err error) {
	found = true
	if path, ok := get[string](box, t, "trust"); ok {
		at, err = Trust(path)
	} else if variable, ok := get[string](box, t, "fromEnv"); ok {
		at, found, err = FromEnv(variable)
	} else if t["home"] == true {
		at, err = Home()
	} else {
		box.failf("unknown trusted path %v", t)
	}
	names, _ := get[[]any](box, t, "child")
	raw, _ := get[[]any](box, t, "rawChild")
	for _, name := range raw {
		names = append(slices.Clip(names), box.rawBytes(name.(string)))
	}
	for _, name := range names {
		if err == nil {
			at, err = at.Child(name.(string))
		}
	}
	return at, found && err == nil, err
}

func (box *sandbox) mustTrust(from object, key string) TrustedPath {
	at, _, err := box.trusted(need[object](box, from, key))
	box.ok(err)
	return at
}

// limit is the cap under a key, where null is no limit.
func (box *sandbox) limit(step object, key string) Limit {
	if n, ok := get[float64](box, step, key); ok {
		return AtMost(int64(n))
	}
	return NoLimit()
}

func pick[T any](box *sandbox, step object, key string, choices map[string]T) T {
	choice, ok := choices[need[string](box, step, key)]
	if !ok {
		box.failf("unknown value of %q", key)
	}
	return choice
}

// outcome is what a call returned, whatever its results are.
type outcome struct {
	err    error
	absent bool
	value  any // []byte, string, bool, Stat, []Entry, *Root, *OwnedRoot or nil
	size   int64
}

func found[T any](value T, found bool, err error) outcome {
	return outcome{value: value, absent: !found && err == nil, err: err}
}

// call makes the call a step describes.
func (box *sandbox) call(step object, root *Root) outcome {
	at := func() string { return box.path(step) }
	text := func(key string) string { return need[string](box, step, key) }
	dirs := func() (dirs []TrustedPath) {
		for _, dir := range need[[]any](box, step, "dirs") {
			dirs = append(dirs, box.mustTrust(object{"dir": dir}, "dir"))
		}
		return dirs
	}
	replacedFiles := func() ReplacedFiles {
		return pick(box, step, "replacedFiles", map[string]ReplacedFiles{
			"keep-permissions": KeepPermissions, "owner-only": OwnerOnly,
		})
	}
	ifExists := func() IfExists {
		return pick(box, step, "ifExists", map[string]IfExists{"replace": ReplaceExisting, "refuse": RefuseExisting})
	}
	meanwhile, _ := get[[]any](box, step, "during")
	switch step["call"] {
	case "trusted-path":
		return found(box.trusted(need[object](box, step, "trusted")))
	case "root-at":
		return outcome{value: RootAt(box.mustTrust(step, "dir"), replacedFiles())}
	case "root-ensure":
		made, err := EnsureRootAt(box.mustTrust(step, "dir"), replacedFiles())
		return outcome{value: made, err: err}
	case "locate":
		located, path, err := Locate(dirs(), at(), replacedFiles())
		if name, ok := get[string](box, step, "as"); ok && err == nil {
			box.roots[name] = located
		}
		return outcome{value: path, err: err}
	case "read-secret-file":
		return found(ReadSecretFile(box.mustTrust(step, "file")))
	case "read-config-file":
		return found(ReadConfigFile(box.mustTrust(step, "file")))
	case "read-unchecked-file":
		return found(ReadUncheckedFile(box.mustTrust(step, "file")))
	case "write-secret-file":
		data, _ := bytesOf(box, step)
		return outcome{err: WriteSecretFile(box.mustTrust(step, "file"), data)}
	case "open-upload-file":
		file, err := OpenUploadFile(box.mustTrust(step, "file"))
		if err != nil {
			return outcome{err: err}
		}
		defer file.Close()
		data, err := io.ReadAll(file)
		return outcome{value: data, err: err}
	case "write-download-file":
		data, _ := bytesOf(box, step)
		return outcome{err: WriteDownloadFile(box.mustTrust(step, "file"), bytes.NewReader(data), ifExists())}
	case "read":
		return found(root.Read(at(), box.limit(step, "maxBytes")))
	case "read-stream":
		var got outcome
		isThere, err := root.ReadStream(at(), func(file File) (err error) {
			got.size = file.Size()
			if step["readChunks"] != false {
				got.value, err = io.ReadAll(file)
			}
			return err
		})
		got.absent, got.err = !isThere && err == nil, err
		return got
	case "stat":
		return found(root.Stat(at()))
	case "walk":
		ifUnlistable := pick(box, step, "ifUnlistable", map[string]IfUnlistable{
			"skip": SkipUnlistable, "skip-names": SkipUnlistableNames, "refuse": RefuseUnlistable,
		})
		skipAt, _ := get[[]any](box, step, "skipAt")
		entries := []Entry{}
		err := root.Walk(at(), ifUnlistable, box.limit(step, "maxEntries"), box.limit(step, "maxDepth"), func(entry Entry) error {
			entries = append(entries, entry)
			if entry.Path == step["duringAt"] {
				box.during(meanwhile)
			}
			switch {
			case entry.Path == step["stopAt"]:
				return fs.SkipAll
			case slices.Contains(skipAt, any(entry.Path)):
				return fs.SkipDir
			}
			return nil
		})
		return outcome{value: entries, err: err}
	case "write":
		whole, _ := bytesOf(box, step)
		data := Bytes(whole)
		if chunks, ok := get[[]any](box, step, "chunks"); ok {
			data = Stream(&chunkReader{chunks, func() { box.during(meanwhile) }}, box.limit(step, "maxBytes"))
		}
		return outcome{err: root.Write(at(), data, ifExists())}
	case "remove":
		return outcome{err: root.Remove(at())}
	case "remove-tree":
		return outcome{err: root.RemoveTree(at())}
	case "rename":
		return outcome{err: root.Rename(text("from"), text("to"))}
	case "write-tree":
		var entries iter.Seq2[TreeEntry, error] = func(yield func(TreeEntry, error) bool) {
			for _, e := range need[[]any](box, step, "entries") {
				e := e.(object)
				if e["host"] != nil || e["check"] != nil {
					box.during([]any{e})
					continue
				}
				var entry TreeEntry = TreeDir{Path: box.path(e)}
				if e["kind"] == "file" {
					data, _ := bytesOf(box, e)
					entry = TreeFile{box.path(e), need[bool](box, e, "executable"), bytes.NewReader(data)}
				}
				if !yield(entry, nil) {
					return
				}
			}
		}
		made, err := root.WriteTree(at(), entries, box.limit(step, "maxEntries"), box.limit(step, "maxTotalBytes"))
		return outcome{value: made, err: err}
	case "ensure-root":
		made, err := root.EnsureRoot(at())
		return outcome{value: made, err: err}
	case "create-root":
		made, err := root.CreateRoot(at())
		return outcome{value: made, err: err}
	case "with-read-only":
		return outcome{value: root.WithReadOnly(dirs())}
	case "path-for-subprocess":
		host, err := root.PathForSubprocess(at())
		return outcome{value: host.Value(), err: err}
	case "inside-any":
		inside, err := InsideAny(dirs())
		if err != nil {
			return outcome{err: err}
		}
		return outcome{value: inside(text("resolved"))}
	case "name-accepted":
		return outcome{value: nameProblem(text("name"), need[bool](box, step, "windows")) == ""}
	case "same-name":
		windows := need[bool](box, step, "windows")
		return outcome{value: FoldName(text("a"), windows) == FoldName(text("b"), windows)}
	case "destroy":
		owned, ok := box.roots[text("on")].(*OwnedRoot)
		if !ok {
			box.failf("not an owned root")
		}
		return outcome{err: owned.Destroy()}
	}
	box.failf("unknown call %v", step["call"])
	return outcome{}
}

type chunkReader struct {
	chunks []any
	atEnd  func()
}

func (c *chunkReader) Read(p []byte) (int, error) {
	if len(c.chunks) == 0 {
		c.atEnd()
		return 0, io.EOF
	}
	n := copy(p, c.chunks[0].(string))
	c.chunks = c.chunks[1:]
	return n, nil
}

func (box *sandbox) expectInfo(got Stat, want object, what string) {
	if size, ok := get[float64](box, want, "size"); ok && got.Size != int64(size) {
		box.failf("size of %s is %d, want %v", what, got.Size, size)
	}
	if executable, ok := get[bool](box, want, "executable"); ok && got.Executable != executable {
		box.failf("executable bit of %s is %v", what, got.Executable)
	}
	if path, ok := get[string](box, want, "sameTimesAs"); ok {
		info, err := os.Lstat(box.at(path))
		box.ok(err)
		if st := info.Sys().(*syscall.Stat_t); got.MtimeNs != st.Mtim.Nano() || got.CtimeNs != st.Ctim.Nano() {
			box.failf("times of %s differ from those of %s", what, path)
		}
	}
}

func (box *sandbox) expectValue(step object, got outcome) {
	want := need[object](box, step, "expect")
	if want["error"] != nil {
		box.failf("expected %v, but it succeeded with %.300v", want, got.value)
	}
	if got.absent != (want["absent"] == true) {
		box.failf("expected %v, absent is %v", want, got.absent)
	}
	_, hasContent := bytesOf(box, want)
	switch {
	case want["absent"] == true, want["ok"] == true:
	case want["root"] != nil:
		if _, owned := got.value.(*OwnedRoot); owned != (want["root"] == "owned") {
			box.failf("kind of root: %T", got.value)
		}
	case want["string"] != nil, want["boolean"] != nil:
		if wanted := cmp.Or(want["string"], want["boolean"]); got.value != wanted {
			box.failf("got %q, want %q", got.value, wanted)
		}
	case want["stat"] != nil:
		stat, wanted := got.value.(Stat), want["stat"].(object)
		if string(stat.Kind) != wanted["kind"] {
			box.failf("kind %s", stat.Kind)
		}
		box.expectInfo(stat, wanted, "it")
	case want["entries"] != nil:
		entries, wanted := got.value.([]Entry), want["entries"].([]any)
		line := func(kind, path any) string { return fmt.Sprint(kind, " ", path) }
		var lines, wantedLines []string
		for _, entry := range entries {
			lines = append(lines, line(entry.Kind, entry.Path))
		}
		for _, entry := range wanted {
			wantedLines = append(wantedLines, line(entry.(object)["kind"], entry.(object)["path"]))
		}
		if !slices.Equal(lines, wantedLines) {
			box.failf("entries %q, want %q", lines, wantedLines)
		}
		for i, entry := range wanted {
			box.expectInfo(entries[i].Stat, entry.(object), entries[i].Path)
		}
	case hasContent || want["size"] != nil:
		if size, ok := get[float64](box, want, "size"); ok && got.size != int64(size) {
			box.failf("reported size %d", got.size)
		}
		if hasContent {
			expectBytes(box, got.value.([]byte), want, "content")
		}
	default:
		box.failf("unknown expectation %v", want)
	}
}

func (box *sandbox) expectError(step object, err error) {
	want := need[object](box, step, "expect")
	e, own := err.(*Error)
	if !own || string(e.Code) != want["error"] || !errors.Is(err, e.Code) {
		box.failf("expected %v, got %v", want, err)
	}
	if name, ok := get[string](box, want, "errno"); ok && (errnos[name] == 0 || e.Errno != errnos[name]) {
		box.failf("errno %v, want %s", e.Errno, name)
	}
	if path, ok := get[string](box, want, "errorPath"); ok && e.Path != path {
		box.failf("the error has the path %q, want %q", e.Path, path)
	}
	if step["on"] != nil && strings.Contains(e.Error(), box.base) {
		box.failf("host path in %v", e)
	}
	for key, has := range map[string]bool{"messageHas": true, "messageLacks": false} {
		parts, _ := get[[]any](box, want, key)
		for _, part := range parts {
			if strings.Contains(e.Error(), part.(string)) != has {
				box.failf("%s %q: %q", key, part, e)
			}
		}
	}
}

func openDescriptors(t *testing.T) int {
	t.Helper()
	entries, err := os.ReadDir("/proc/self/fd")
	ok(t, err)
	return len(entries)
}

func (box *sandbox) runStep(step object) {
	if step["host"] != nil || step["check"] != nil {
		box.during([]any{step})
		return
	}
	var root *Root
	if name, ok := get[string](box, step, "on"); ok {
		switch held := box.roots[name].(type) {
		case *Root:
			root = held
		case *OwnedRoot:
			root = held.root
		default:
			box.failf("no root is called %s", name)
		}
	}
	got := box.call(step, root)
	if got.err != nil {
		box.expectError(step, got.err)
		return
	}
	box.expectValue(step, got)
	if name, ok := get[string](box, step, "as"); ok && step["call"] != "locate" {
		box.roots[name] = got.value
	}
}

func runCase(t *testing.T, c testCase, fixtures map[string]json.RawMessage) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	ok(t, err)
	box := &sandbox{t, base, "tree", map[string]any{}, map[string]bool{}, map[string]string{}}
	t.Cleanup(box.dispose)
	for _, name := range c.Fixtures {
		if fixtures[name] == nil {
			box.failf("unknown fixture %q", name)
		}
		box.host(object{"host": "add", "entries": box.fill(fixtures[name])})
	}
	box.host(object{"host": "add", "entries": box.fill(c.Tree)})
	steps := box.fill(c.Steps)
	// No case changes anything outside its roots.
	after := append(box.fill(c.After), object{"path": "outside", "is": "unchanged"})
	checks := slices.Clone(after)
	for _, step := range steps {
		list, _ := get[[]any](box, step.(object), "check")
		checks = append(checks, list...)
	}
	for _, a := range checks {
		if a := a.(object); a["is"] == "unchanged" {
			box.before[a["path"].(string)] = snapshot(box.at(a["path"].(string)))
		}
	}
	open := openDescriptors(t)
	for i, step := range steps {
		box.where = fmt.Sprintf("step %d %.300v", i+1, step)
		box.runStep(step.(object))
	}
	box.where = "after"
	box.during([]any{object{"check": after}})
	if now := openDescriptors(t); now != open {
		box.failf("%d descriptors were open before the steps, %d after", open, now)
	}
	if left := box.leftoverTempNames(); left != nil {
		box.failf("temp names left behind: %q", left)
	}
}
