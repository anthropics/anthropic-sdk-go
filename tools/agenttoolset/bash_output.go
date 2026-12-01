package agenttoolset

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
	"unicode/utf16"
	"unicode/utf8"
)

const (
	bashOutputLimit      = 30_000
	bashSavedOutputBytes = 32 << 20
)

// savedOutputDirs maps a canonical path to the *AgentToolContext whose read and grep tools may reach it.
var savedOutputDirs sync.Map

func savedOutputDir(env *AgentToolContext, path string) (found string) {
	savedOutputDirs.Range(func(dir, owner any) bool {
		if owner == env && within(path, dir.(string)) {
			found = dir.(string)
		}
		return found == ""
	})
	return found
}

func (s *BashSession) replaceSavedOutput() (*os.File, error) {
	if s.closed {
		return nil, errBashClosed
	}
	_ = s.removeSavedOutput()
	// A command can swap the new directory for a link, so only its parent is resolved.
	dir, err := os.MkdirTemp(canonicalRoot(os.TempDir()), "bash-output-*")
	if err != nil {
		return nil, err
	}
	s.savedDir = dir
	savedOutputDirs.Store(dir, s.owner)
	return os.CreateTemp(dir, "*.txt")
}

func (s *BashSession) removeSavedOutput() error {
	savedOutputDirs.Delete(s.savedDir)
	return os.RemoveAll(s.savedDir)
}

func (r *bashRun) output(code int, stderrEnd string, createFile func() (*os.File, error)) string {
	r.stdout.keep(r.stdout.pending)
	r.stderr.keep(append(r.stderr.pending, stderrEnd...))
	defer r.stdout.rest.Close()
	defer r.stderr.rest.Close()
	first, second := &r.stdout, &r.stderr
	// A long text loses its end, and the reason for a failure is usually in stderr.
	if code != 0 {
		first, second = second, first
	}
	separator := ""
	if len(r.stderr.start) > 0 {
		separator = "\n"
	}

	start := string(first.start) + separator + string(second.start)
	codeUnits := utf16.Encode([]rune(start))
	if len(codeUnits) <= bashOutputLimit {
		return strings.TrimRight(ansi.ReplaceAllString(start, ""), "\n")
	}

	cut := bashOutputLimit
	if last := codeUnits[cut-1]; 0xd800 <= last && last < 0xdc00 {
		cut--
	}
	kept := string(utf16.Decode(codeUnits[:cut]))
	cutLines := 1 + first.lineBreaks + len(separator) + second.lineBreaks - strings.Count(kept, "\n")
	saved := ""
	if first.restErr == nil && second.restErr == nil {
		saved = saveOutput(createFile, io.MultiReader(first.text(), strings.NewReader(separator), second.text()))
	}
	return fmt.Sprintf("%s\n\n... [%d lines truncated] %s...", ansi.ReplaceAllString(kept, ""), cutLines, saved)
}

// saveOutput returns the sentence that names the file, or "".
func saveOutput(createFile func() (*os.File, error), text io.Reader) string {
	file, err := createFile()
	if err != nil {
		return ""
	}
	defer file.Close()

	saved := "Full output"
	_, err = io.CopyN(file, text, bashSavedOutputBytes+1)
	if err == nil {
		saved = fmt.Sprintf("First %d MiB of output", bashSavedOutputBytes>>20)
		err = dropLastCharacter(file, bashSavedOutputBytes+1)
	}
	if err != nil && err != io.EOF {
		_ = file.Truncate(0)
		return ""
	}
	return fmt.Sprintf("%s saved to: %s — use read with view_range to read specific portions. ", saved, file.Name())
}

// dropLastCharacter leaves whole characters, also if the file ends in part of one.
func dropLastCharacter(file *os.File, size int64) error {
	end := make([]byte, utf8.UTFMax)
	_, err := file.ReadAt(end, size-utf8.UTFMax)
	last := len(end) - 1
	for last > 0 && !utf8.RuneStart(end[last]) {
		last--
	}
	return errors.Join(err, file.Truncate(size-utf8.UTFMax+int64(last)))
}

// bashStream keeps the start of the text in memory, and the rest in a nameless file.
type bashStream struct {
	ended  bool
	status int
	// pending is the end of the text so far, which can be the start of the sentinel.
	pending []byte
	// start is all of the text, or more than bashOutputLimit characters of it.
	start      []byte
	lineBreaks int
	rest       *os.File
	restBytes  int
	restErr    error
}

func (s *bashStream) feed(b []byte, sentinel string) {
	s.pending = append(s.pending, b...)
	body, tail, found := bytes.Cut(s.pending, []byte(sentinel))
	if !found {
		cut := max(0, len(s.pending)-len("\n"+sentinel))
		for i := 1; i < utf8.UTFMax && cut > 0 && !utf8.RuneStart(s.pending[cut]); i++ {
			cut--
		}
		s.keep(s.pending[:cut])
		s.pending = s.pending[cut:]
		return
	}
	status, _, found := bytes.Cut(tail, []byte("\n"))
	if !found {
		return
	}

	var err error
	if s.status, err = strconv.Atoi(string(status)); err != nil {
		s.status = -1
	}
	// A background job can print between the newline and the sentinel.
	s.pending = bytes.TrimSuffix(body, []byte("\n"))
	s.ended = true
}

func (s *bashStream) keep(b []byte) {
	s.lineBreaks += bytes.Count(b, []byte("\n"))
	if s.restBytes >= bashSavedOutputBytes || s.restErr != nil {
		return
	}
	b = []byte(string(bytes.Runes(b)))
	if len(s.start) <= utf8.UTFMax*bashOutputLimit {
		s.start = append(s.start, b...)
		return
	}
	if s.rest == nil {
		if s.rest, s.restErr = os.CreateTemp("", "bash-output-*"); s.restErr != nil {
			return
		}
		_ = os.Remove(s.rest.Name())
	}
	if _, s.restErr = s.rest.Write(b); s.restErr != nil {
		_ = s.rest.Close()
	}
	s.restBytes += len(b)
}

func (s *bashStream) text() io.Reader {
	return io.MultiReader(bytes.NewReader(s.start), io.NewSectionReader(s.rest, 0, int64(s.restBytes)))
}
