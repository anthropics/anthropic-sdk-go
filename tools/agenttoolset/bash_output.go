package agenttoolset

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf16"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/securefs"
)

const (
	bashOutputLimit = 30_000
	// All of it is in memory until the command ends.
	bashSavedOutputBytes = 8 << 20
)

// savedOutputDirs maps a canonical path to the *AgentToolContext whose read and grep tools may reach it.
var savedOutputDirs sync.Map

func savedOutputDirsOf(env *AgentToolContext) (dirs []string) {
	savedOutputDirs.Range(func(dir, owner any) bool {
		if owner == env {
			dirs = append(dirs, dir.(string))
		}
		return true
	})
	return dirs
}

// output takes all that the command printed or, if cut, the start of it.
func (s *BashSession) output(stdout, stderr string, cut bool, code int) string {
	// A long text loses its end, and the reason for a failure is usually in stderr.
	first, second := stdout, stderr
	if code != 0 {
		first, second = stderr, stdout
	}
	if stderr != "" {
		first += "\n"
	}
	whole := first + second
	kept, room := whole, bashOutputLimit
	for i, char := range whole {
		if room -= utf16.RuneLen(char); room < 0 {
			kept = whole[:i]
			break
		}
	}
	// What a stopped command printed can have been cut at the cap too.
	cut = cut || len(whole) >= bashSavedOutputBytes
	if !cut && len(kept) == len(whole) {
		return strings.TrimRight(whole, "\n")
	}

	atLeast, what := "", "Full output"
	if cut {
		atLeast, what = "at least ", fmt.Sprintf("First %d MiB of output", bashSavedOutputBytes>>20)
	}
	saved := ""
	if path, err := s.replaceSavedOutput(whole); err == nil {
		saved = fmt.Sprintf("%s saved to: %s — use read with view_range to read specific portions. ", what, path)
	}
	cutLines := 1 + strings.Count(whole[len(kept):], "\n")
	return fmt.Sprintf("%s\n\n... [%s%d lines truncated] %s...", kept, atLeast, cutLines, saved)
}

func (s *BashSession) replaceSavedOutput(text string) (path string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return "", errBashClosed
	}
	_ = s.removeSavedOutput()
	root, err := securefs.CreateTempRoot()
	if err != nil {
		return "", err
	}
	s.saved = root
	dir, err := root.PathForSubprocess("")
	if err != nil {
		return "", err
	}
	s.savedDir = dir.Value()
	savedOutputDirs.Store(s.savedDir, s.owner)
	// A character that does not fit whole is left out.
	text = strings.ToValidUTF8(text[:min(len(text), bashSavedOutputBytes)], "")
	return filepath.Join(s.savedDir, "output.txt"), root.Write("output.txt", securefs.Bytes([]byte(text)), securefs.RefuseExisting)
}

func (s *BashSession) removeSavedOutput() error {
	if s.saved == nil {
		return nil
	}
	savedOutputDirs.Delete(s.savedDir)
	err := s.saved.Destroy()
	s.saved = nil
	return err
}
