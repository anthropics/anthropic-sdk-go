//go:build linux

package securefs

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"iter"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

const tempPrefix = ".secure-fs-tmp-"

// The tests need fifos, mode bits, /proc and names that are not UTF-8, and have only been run on Linux.

func TestCaseTable(t *testing.T) {
	raw, err := os.ReadFile("testdata/cases.json")
	ok(t, err)
	var table table
	ok(t, json.Unmarshal(raw, &table))
	unmet := []string{"portable-lookup", "capped-removal"}
	if os.Geteuid() == 0 {
		unmet = append(unmet, "not-root-user")
	}
	for _, c := range table.Cases {
		t.Run(c.Name, func(t *testing.T) {
			for _, need := range c.Requires {
				if slices.Contains(unmet, need) {
					t.Skip("needs " + need)
				}
			}
			noUmask(t)
			done := make(chan struct{})
			go func() { defer close(done); runCase(t, c, table.Fixtures) }()
			select {
			case <-done:
			case <-time.After(time.Minute): // one broken open of a fifo blocks for ever
				t.Fatal("still running")
			}
		})
	}
}

// What the table cannot say.

func TestAConfigFileThatTheRootUserOwnsIsRead(t *testing.T) {
	info, err := os.Stat("/etc/hostname")
	if err != nil || !info.Mode().IsRegular() || info.Sys().(*syscall.Stat_t).Uid != 0 || info.Mode()&0o022 != 0 {
		t.Skip("no /etc/hostname that only the root user can write")
	}
	hostname, err := Trust("/etc/hostname")
	ok(t, err)

	data, _, err := ReadConfigFile(hostname)

	ok(t, err)
	want, _ := os.ReadFile("/etc/hostname")
	equal(t, string(data), string(want))
}

func TestAConfigFileThatSomeoneElseOwns(t *testing.T) {
	owner := os.Geteuid()
	for reader, uid := range map[string]int{"another user": owner + 1, "the root user": 0} {
		t.Run("read by "+reader, func(t *testing.T) {
			if owner == 0 && uid != 0 {
				t.Skip("a file that the root user owns is fine for everyone")
			}
			w := newWorld(t)
			w.file("config", "")
			t.Cleanup(func() { euid = os.Geteuid })
			euid = func() int { return uid }

			_, _, err := ReadConfigFile(w.trust("config"))

			if uid == 0 {
				ok(t, err)
			} else {
				refused(t, err, InsecurePermissions)
			}
		})
	}
}

func TestANotFoundThatTheCallbackOfReadStreamReturnsDoesNotMeanThatThereIsNoFile(t *testing.T) {
	returned := refuse(NotFound, "elsewhere")

	_, err := newWorld(t).root.ReadStream("a.txt", func(File) error { return returned })

	equal(t, err, returned)
}

func TestReadOnlyAPathThroughALinkWhoseTargetIsNotValidUTF8RefusesEveryChange(t *testing.T) {
	w := newWorld(t)
	w.link("./", "root/\xc3\x28")
	w.link("\xc3\x28", "root/to-odd")
	guarded := w.root.WithReadOnly([]TrustedPath{w.trust("root/to-odd")})

	refused(t, guarded.Write("unrelated", Bytes([]byte("X")), ReplaceExisting), ReadOnly)
	refused(t, second(guarded.EnsureRoot("unrelated")), ReadOnly)
	ok(t, third(guarded.Read("a.txt", NoLimit())))
	refused(t, third(guarded.Read("to-odd/a.txt", NoLimit())), InvalidPath)
	// A string holds any bytes here, so the link is followed.
	ok(t, second(InsideAny([]TrustedPath{w.trust("root/to-odd")})))
	equal(t, w.names("root"), "a.txt d to-odd \xc3\x28")
	inside, err := InsideAny([]TrustedPath{w.trust("\xffABC")})
	ok(t, err)
	equal(t, inside(w.at("\xffabc/x")), true)
}

func TestTheTemporaryFileOfAReplacingWriteIsOwnerOnlyUntilItHasTheOldMode(t *testing.T) {
	w := newWorld(t)
	ok(t, os.Chmod(w.at("root/d/f"), 0o664))
	var seen []string
	disturb(t, func(step string) error {
		if step == "chmod" || step == "write" {
			seen = append(seen, step+" "+w.mode("root/d/"+w.temps("root/d")[0]))
		}
		return nil
	})

	ok(t, w.root.Write("d/f", Bytes([]byte("y")), ReplaceExisting))

	equal(t, fmt.Sprint(seen), "[chmod 600 write 664]")
	equal(t, w.mode("root/d/f"), "664")
}

type failure struct {
	step  string
	errno syscall.Errno
}

func TestADiskThatCannotDoAStepIsWrittenAllTheSame(t *testing.T) {
	for _, row := range []failure{
		{"sync", syscall.EINVAL}, {"sync", syscall.ENOTSUP}, {"sync", syscall.EOPNOTSUPP}, {"sync", syscall.ENOSYS},
		{"chmod", syscall.ENOTSUP},
	} {
		w := newWorld(t)
		disturb(t, failing(row.step, row.errno))

		ok(t, w.root.Write("a.txt", Bytes([]byte("new")), ReplaceExisting))

		data, _ := os.ReadFile(w.at("root/a.txt"))
		equal(t, string(data), "new")
	}
}

func TestAReplacingWriteThatFailsLeavesTheOldFileAndNothingElse(t *testing.T) {
	for _, row := range []failure{{"sync", syscall.EIO}, {"write", syscall.ENOSPC}, {"rename", syscall.EIO}} {
		w := newWorld(t)
		before := snapshot(w.at("root"))
		disturb(t, failing(row.step, row.errno))

		err := w.root.Write("a.txt", Bytes([]byte("new")), ReplaceExisting)

		refused(t, err, IO)
		equal(t, err.(*Error).Errno, row.errno)
		equal(t, snapshot(w.at("root")), before)
	}
}

func TestALinkThatLeavesPutThereRightBeforeAnyOneOSCall(t *testing.T) {
	var w *world
	fill := func(dir, tag string) {
		for _, name := range []string{"f", "g", "h", "m", "t/u/x"} {
			w.file(dir+"/"+name, tag)
		}
	}
	renew := func() {
		ok(t, os.RemoveAll(w.at("root")))
		fill("root/d", "inside")
		// A mode that a replacing write has to set, and that nothing outside has.
		ok(t, os.Chmod(w.at("root/d/g"), 0o640))
		w.file("root/top", "in")
	}
	listed := func(ifUnlistable IfUnlistable) (string, error) {
		var seen []string
		err := w.root.Walk("d", ifUnlistable, NoLimit(), NoLimit(), func(e Entry) error {
			if e.Kind == KindFile && e.Size == int64(len("OUTSIDE")) {
				e.Path += " OUTSIDE"
			}
			seen = append(seen, e.Path)
			return nil
		})
		return fmt.Sprint(seen), err
	}
	data := Bytes([]byte("DATA"))
	inD := func(use func(d *Root) error) error {
		d, err := w.root.EnsureRoot("d")
		if err != nil {
			return err
		}
		return use(d)
	}
	ops := []struct {
		name, entry string
		run         func() (string, error)
	}{
		{"read", "f", func() (string, error) {
			data, _, err := w.root.Read("d/f", NoLimit())
			return string(data), err
		}},
		{"readStream", "f", func() (string, error) {
			var s strings.Builder
			_, err := w.root.ReadStream("d/f", func(file File) error { return second(io.Copy(&s, file)) })
			return s.String(), err
		}},
		{"stat", "f", func() (string, error) {
			stat, _, err := w.root.Stat("d/f")
			if stat.Size == int64(len("OUTSIDE")) {
				return "OUTSIDE", err
			}
			return "", err
		}},
		{"walk, skip", "t", func() (string, error) { return listed(SkipUnlistable) }},
		{"walk, refuse", "t", func() (string, error) { return listed(RefuseUnlistable) }},
		{"write, refuse", "w", func() (string, error) { return "", w.root.Write("d/w", data, RefuseExisting) }},
		{"write, replace", "g", func() (string, error) { return "", w.root.Write("d/g", data, ReplaceExisting) }},
		{"remove", "h", func() (string, error) { return "", w.root.Remove("d/h") }},
		{"removeTree", "t", func() (string, error) { return "", w.root.RemoveTree("d/t") }},
		{"rename, from", "m", func() (string, error) { return "", w.root.Rename("d/m", "got") }},
		{"rename, to", "n", func() (string, error) { return "", w.root.Rename("top", "d/n") }},
		{"createRoot", "c", func() (string, error) {
			return "", inD(func(d *Root) error { return second(d.CreateRoot("c")) })
		}},
		{"ensureRoot", "e", func() (string, error) {
			return "", inD(func(d *Root) error {
				e, err := d.EnsureRoot("e")
				if err != nil {
					return err
				}
				return second(e.EnsureRoot("e"))
			})
		}},
		{"writeTree", "i", func() (string, error) {
			return "", inD(func(d *Root) error {
				entries := entriesOf(
					TreeFile{"a/b", true, strings.NewReader("DATA")}, TreeFile{"c", false, strings.NewReader("DATA")})
				return second(d.WriteTree("i", entries, NoLimit(), NoLimit()))
			})
		}},
		{"destroy", "o", func() (string, error) {
			return "", inD(func(d *Root) error {
				o, err := d.CreateRoot("o")
				if err != nil {
					return err
				}
				return o.Destroy()
			})
		}},
		{"pathForSubprocess", "f", func() (string, error) { return "", second(w.root.PathForSubprocess("d/f")) }},
	}
	for _, swapped := range []string{"the parent", "the entry", "the temporary name"} {
		for _, op := range ops {
			if swapped == "the temporary name" && op.name != "write, replace" && op.name != "writeTree" {
				continue
			}
			t.Run("in place of "+swapped+": "+op.name, func(t *testing.T) {
				w = newWorld(t)
				parent := w.at("root/d")
				fill("outside", "OUTSIDE")
				w.file("outside/only-outside", "")
				before := snapshot(w.at("outside"))
				renew()
				calls := 0
				disturb(t, func(string) error { calls++; return nil })
				ok(t, second(op.run()))

				for k := 1; k <= calls; k++ {
					renew()
					n, at := 0, ""
					disturb(t, func(step string) error {
						if n++; n != k {
							return nil
						}
						at = step
						if swapped == "the parent" {
							ok(t, os.Rename(parent, parent+".was"))
							return os.Symlink("../outside", parent)
						}
						names := []string{op.entry}
						if swapped == "the temporary name" {
							names = w.temps("root/d")
						}
						for _, name := range names {
							// A directory for a directory: through a link to a file, a package that follows it would only fail.
							alike := "f"
							if info, err := os.Lstat(parent + "/" + name); err == nil && info.IsDir() {
								alike = "t"
							}
							ok(t, os.RemoveAll(parent+"/"+name))
							ok(t, os.Symlink("../../outside/"+alike, parent+"/"+name))
						}
						return nil
					})
					value, err := op.run()
					if _, own := err.(*Error); err != nil && !own {
						t.Fatal(err)
					}
					tempLeft := strings.Contains(snapshot(w.at("root")), tempPrefix)
					if snapshot(w.at("outside")) != before || tempLeft || strings.Contains(value, "OUTSIDE") ||
						strings.Contains(value, "only-outside") {
						t.Errorf("call %d (%s)", k, at)
					}
				}
			})
		}
	}
}

// What only Go has.

func TestADirectoryThatBecomesALinkThatStaysInsideWhileItIsOpenedIsLookedUpAgain(t *testing.T) {
	w := newWorld(t)
	w.file("root/kept/f", "kept")
	guarded := w.root.WithReadOnly([]TrustedPath{w.trust("root/kept")})
	disturb(t, func(step string) error {
		if _, err := os.Readlink(w.at("root/d")); step == "open" && err != nil {
			ok(t, os.Rename(w.at("root/d"), w.at("root/was")))
			w.link("kept", "root/d")
		}
		return nil
	})

	refused(t, guarded.Write("d/f", Bytes(nil), ReplaceExisting), ReadOnly)
}

func TestAnErrorOfTheVisitorEndsTheWalkAndComesBack(t *testing.T) {
	w, why, seen := newWorld(t), errors.New("why"), 0

	err := w.root.Walk("", RefuseUnlistable, NoLimit(), NoLimit(), func(Entry) error { seen++; return why })

	equal(t, err, why)
	equal(t, seen, 1)
}

func TestReadStream(t *testing.T) {
	w := newWorld(t)
	w.file("root/big", strings.Repeat("0123456789", 20000))
	var kept File
	found, err := w.root.ReadStream("big", func(file File) error {
		kept = file
		equal(t, file.Size(), 200000)
		at := make([]byte, 4)
		_, err := file.ReadAt(at, 199998) // past the end: io.EOF comes through as itself
		equal(t, err, io.EOF)
		_, err = file.ReadAt(at, 15)
		ok(t, err)
		equal(t, string(at), "5678")
		// Two passes over one open file, which is how a caller reads a tar archive.
		for range 2 {
			n, err := io.Copy(io.Discard, io.NewSectionReader(file, 0, file.Size()))
			ok(t, err)
			equal(t, n, 200000)
		}
		n, err := io.Copy(io.Discard, file)
		equal(t, n, 200000)
		return err
	})
	ok(t, err)
	equal(t, found, true)
	equal(t, second(kept.Read(make([]byte, 1))) != nil, true) // closed
}

func TestZeroValuesAreTheSafeOnes(t *testing.T) {
	w := newWorld(t)
	var nowhere TrustedPath
	// "" with a name after it is the top of the file system or the working directory.
	refused(t, third(RootAt(nowhere, OwnerOnly).Read("x", NoLimit())), InvalidPath)
	refused(t, RootAt(nowhere, OwnerOnly).Write("x", Bytes(nil), ReplaceExisting), InvalidPath)
	refused(t, second(nowhere.Child("x")), InvalidPath)
	refused(t, WriteSecretFile(nowhere, nil), InvalidPath)
	refused(t, w.root.WithReadOnly([]TrustedPath{nowhere}).Write("new", Bytes(nil), ReplaceExisting), ReadOnly)
	refused(t, third(w.root.Read("a.txt", Limit{})), TooLarge)
	refused(t, second(w.root.WriteTree("t", entriesOf(TreeDir{"a"}), Limit{}, Limit{})), LimitExceeded)
	refused(t, w.root.Write("a.txt", Bytes(nil), IfExists(0)), Exists)
	w.file("root/odd/bad\x01name", "")
	refused(t, w.root.Walk("odd", IfUnlistable(0), NoLimit(), NoLimit(), func(Entry) error { return nil }), InvalidPath)
	refused(t, w.root.Walk("d", SkipUnlistable, Limit{}, NoLimit(), func(Entry) error { return nil }), LimitExceeded)
	ok(t, os.Chmod(w.at("root/a.txt"), 0o666))
	ok(t, RootAt(w.trust("root"), ReplacedFiles(0)).Write("a.txt", Bytes(nil), ReplaceExisting))
	equal(t, w.mode("root/a.txt"), "600")
	data, _, err := w.root.Read("d/f", AtMost(math.MaxInt64))
	ok(t, err)
	equal(t, string(data), "inside")
}

func TestCreateTempRoot(t *testing.T) {
	noUmask(t)
	temp, err := CreateTempRoot()
	ok(t, err)
	defer temp.Destroy()
	ok(t, temp.Write("secret", Bytes([]byte("s")), RefuseExisting))
	host, err := temp.PathForSubprocess("secret")
	ok(t, err)
	path := host.Value()
	tempDir, err := filepath.EvalSymlinks(os.TempDir())
	ok(t, err)
	equal(t, filepath.Dir(filepath.Dir(path)), tempDir)
	for at, want := range map[string]fs.FileMode{path: 0o600, filepath.Dir(path): 0o700 | fs.ModeDir} {
		info, err := os.Lstat(at)
		ok(t, err)
		equal(t, info.Mode(), want)
	}
	another, err := CreateTempRoot()
	ok(t, err)
	ok(t, another.Destroy())
	ok(t, temp.Destroy())
	_, err = os.Lstat(filepath.Dir(path))
	equal(t, errors.Is(err, fs.ErrNotExist), true)
}

func TestWriteConfigFile(t *testing.T) {
	w := newWorld(t)
	syscall.Umask(0o077) // the mode is set whatever the umask is
	path := w.trust("cfg/app/configs/default.json")
	ok(t, WriteConfigFile(path, []byte("{}")))
	equal(t, w.mode("cfg/app/configs/default.json"), "644")
	data, found, err := ReadConfigFile(path)
	ok(t, err)
	equal(t, string(data)+fmt.Sprint(found), "{}true")
	ok(t, os.Chmod(w.at("cfg/app/configs/default.json"), 0o666))
	ok(t, WriteConfigFile(path, []byte("{2}")))
	equal(t, w.mode("cfg/app/configs/default.json"), "644")
	equal(t, w.names("cfg/app/configs"), "default.json")
	syscall.Umask(0)
	ok(t, WriteConfigFile(w.trust("cfg2/a/b"), nil))
	equal(t, w.mode("cfg2")+w.mode("cfg2/a"), "755755")
	w.file("cfg2/a/target", "old")
	w.link("target", "cfg2/a/l")
	ok(t, WriteConfigFile(w.trust("cfg2/a/l"), []byte("new")))
	equal(t, w.mode("cfg2/a/l"), "644")
	old, _ := os.ReadFile(w.at("cfg2/a/target"))
	equal(t, string(old), "old")
}

func TestARelativePathStartsAtTheRealWorkingDirectory(t *testing.T) {
	w := newWorld(t)
	w.link("root/d", "l")
	t.Chdir(w.at("l")) // and PWD

	path, err := Trust("../a.txt")

	ok(t, err)
	equal(t, path.Value(), w.at("root/a.txt"))
}

func TestAnUploadAndADownloadGoUpFromWhereALinkLeads(t *testing.T) {
	w := newWorld(t)
	w.link("root/d", "l")
	t.Setenv("SECURE_FS_FILE", "l/../from-env")
	t.Chdir(w.base)
	absolute, err := Trust(w.base + "/l/../absolute")
	ok(t, err)
	relative, err := Trust("l/../relative")
	ok(t, err)
	parent, err := Trust("l/..")
	ok(t, err)
	child, err := parent.Child("child")
	ok(t, err)
	fromEnv, _, err := FromEnv("SECURE_FS_FILE")
	ok(t, err)
	t.Chdir(w.at("root/d"))

	for _, path := range []TrustedPath{absolute, relative, child, fromEnv} {
		ok(t, WriteDownloadFile(path, strings.NewReader(""), RefuseExisting))
		file, err := OpenUploadFile(path)
		ok(t, err)
		ok(t, file.Close())
	}

	equal(t, w.names("root"), "a.txt absolute child d from-env relative")
}

type world struct {
	t    *testing.T
	base string
	root *Root
}

func newWorld(t *testing.T) *world {
	t.Helper()
	noUmask(t)
	base, err := filepath.EvalSymlinks(t.TempDir())
	ok(t, err)
	w := &world{t: t, base: base}
	w.file("root/d/f", "inside")
	w.file("root/a.txt", "A")
	w.root = RootAt(w.trust("root"), KeepPermissions)
	open := openDescriptors(t)
	t.Cleanup(func() { equal(t, openDescriptors(t), open) })
	return w
}

// The modes the package sets must not depend on it, and a case may have set its own.
func noUmask(t *testing.T) {
	umask := syscall.Umask(0)
	t.Cleanup(func() { syscall.Umask(umask) })
}

func (w *world) at(path string) string { return filepath.Join(w.base, path) }

func (w *world) trust(path string) TrustedPath {
	w.t.Helper()
	trusted, err := Trust(w.at(path))
	ok(w.t, err)
	return trusted
}

func (w *world) file(path, text string) {
	w.t.Helper()
	ok(w.t, os.MkdirAll(filepath.Dir(w.at(path)), 0o755))
	ok(w.t, os.WriteFile(w.at(path), []byte(text), 0o644))
}

func (w *world) link(target, path string) {
	w.t.Helper()
	ok(w.t, os.Symlink(target, w.at(path)))
}

func (w *world) mode(path string) string {
	w.t.Helper()
	info, err := os.Lstat(w.at(path))
	ok(w.t, err)
	return modeOf(info)
}

func (w *world) names(path string) string {
	entries, _ := os.ReadDir(w.at(path))
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return strings.Join(names, " ")
}

func (w *world) temps(path string) []string {
	return slices.DeleteFunc(strings.Fields(w.names(path)), func(name string) bool {
		return !strings.HasPrefix(name, tempPrefix)
	})
}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func equal[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func refused(t *testing.T, err error, code Code) {
	t.Helper()
	if _, own := err.(*Error); !own || !errors.Is(err, code) {
		t.Fatalf("got %v, want %s", err, code)
	}
}

func second[T any](_ T, err error) error { return err }

func third[T, U any](_ T, _ U, err error) error { return err }

func entriesOf(list ...TreeEntry) iter.Seq2[TreeEntry, error] {
	return func(yield func(TreeEntry, error) bool) {
		for _, entry := range list {
			if !yield(entry, nil) {
				return
			}
		}
	}
}

// disturb runs hook right before each step of the package, until the test ends.
// It can change the disk, or return what the step is to fail with.
func disturb(t *testing.T, hook func(step string) error) {
	t.Helper()
	t.Cleanup(func() { before = func(string) error { return nil } })
	before = hook
}

// failing makes the first step of that name fail with errno.
func failing(step string, errno syscall.Errno) func(string) error {
	done := false
	return func(now string) error {
		if now != step || done {
			return nil
		}
		done = true
		return errno
	}
}
