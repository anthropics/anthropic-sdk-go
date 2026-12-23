package agenttoolset

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	anthropic "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/worklease"
	"github.com/stretchr/testify/require"
)

func mustJSON(t *testing.T, v any) json.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return b
}

func TestExecRead(t *testing.T) {
	work := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(work, "a.txt"), []byte("line1\nline2\nline3"), 0o644))
	env := &AgentToolContext{Workdir: work}

	tests := []struct {
		description string
		input       map[string]any
		want        string
		wantErr     bool
	}{
		{
			description: "reading an existing file returns its full contents with no error flag",
			input:       map[string]any{"file_path": "a.txt"},
			want:        "line1\nline2\nline3",
		},
		{
			description: "view_range slices the file by 1-indexed inclusive line numbers like the 1P read tool",
			input:       map[string]any{"file_path": "a.txt", "view_range": []int{2, 2}},
			want:        "line2",
		},
		{
			description: "reading a missing file surfaces the os error and sets is_error so the model can retry",
			input:       map[string]any{"file_path": "missing.txt"},
			wantErr:     true,
		},
		{
			description: "empty file_path is rejected with a clear validation message before touching the filesystem",
			input:       map[string]any{},
			wantErr:     true,
		},
		{
			description: "view_range with the wrong arity is rejected so the model gets a clear error",
			input:       map[string]any{"file_path": "a.txt", "view_range": []int{2}},
			wantErr:     true,
		},
		{
			description: "inverted view_range selects nothing and returns empty content rather than an error or a slice-bounds panic",
			input:       map[string]any{"file_path": "a.txt", "view_range": []int{3, 1}},
			want:        "",
		},
		{
			description: "empty view_range reads the whole file like an omitted one",
			input:       map[string]any{"file_path": "a.txt", "view_range": []int{}},
			want:        "line1\nline2\nline3",
		},
		{
			description: "end_line of 0 reads through to the end of the file",
			input:       map[string]any{"file_path": "a.txt", "view_range": []int{2, 0}},
			want:        "line2\nline3",
		},
		{
			description: "start_line past the end of the file returns empty content",
			input:       map[string]any{"file_path": "a.txt", "view_range": []int{10, 12}},
			want:        "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.description, func(t *testing.T) {
			got, isErr := runTool(t, BetaReadTool(env), mustJSON(t, tc.input))
			require.Equal(t, tc.wantErr, isErr, "is_error mismatch; output=%q", got)
			if !tc.wantErr {
				require.Equal(t, tc.want, got)
			}
		})
	}
}

// The read tool returns file bytes verbatim: CRLF and lone-CR line endings are
// never normalized, and view_range splits on "\n" only, so a trailing "\r"
// stays attached to its line.
func TestExecReadPreservesCRLF(t *testing.T) {
	work := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(work, "crlf.txt"), []byte("line1\r\nline2\r\nline3\r\n"), 0o644))
	tool := BetaReadTool(&AgentToolContext{Workdir: work})

	out, isErr := runTool(t, tool, mustJSON(t, map[string]any{"file_path": "crlf.txt"}))
	require.False(t, isErr, "output=%q", out)
	require.Equal(t, "line1\r\nline2\r\nline3\r\n", out)

	out, isErr = runTool(t, tool, mustJSON(t, map[string]any{"file_path": "crlf.txt", "view_range": []int{1, 2}}))
	require.False(t, isErr, "output=%q", out)
	require.Equal(t, "line1\r\nline2\r", out)
}

func TestExecReadPreservesLoneCR(t *testing.T) {
	work := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(work, "cr.txt"), []byte("a\rb\rc\r"), 0o644))
	tool := BetaReadTool(&AgentToolContext{Workdir: work})

	out, isErr := runTool(t, tool, mustJSON(t, map[string]any{"file_path": "cr.txt"}))
	require.False(t, isErr, "output=%q", out)
	require.Equal(t, "a\rb\rc\r", out)

	// A lone "\r" is not a line break, so the file is a single line and line 2
	// is past the end.
	out, isErr = runTool(t, tool, mustJSON(t, map[string]any{"file_path": "cr.txt", "view_range": []int{2, 2}}))
	require.False(t, isErr, "output=%q", out)
	require.Equal(t, "", out)
}

func TestExecWrite(t *testing.T) {
	work := t.TempDir()
	env := &AgentToolContext{Workdir: work}

	tests := []struct {
		description string
		input       map[string]any
		wantOnDisk  string
		wantErr     bool
	}{
		{
			description: "writing a new file creates it with the given content",
			input:       map[string]any{"file_path": "new.txt", "content": "hello"},
			wantOnDisk:  "hello",
		},
		{
			description: "missing file_path is rejected with a validation error",
			input:       map[string]any{"content": "x"},
			wantErr:     true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.description, func(t *testing.T) {
			_, isErr := execWrite(context.Background(), mustJSON(t, tc.input), env)
			require.Equal(t, tc.wantErr, isErr)
			if tc.wantErr {
				return
			}
			data, err := os.ReadFile(filepath.Join(work, tc.input["file_path"].(string)))
			require.NoError(t, err)
			require.Equal(t, tc.wantOnDisk, string(data))
		})
	}

	t.Run("writing the same path again overwrites rather than appending", func(t *testing.T) {
		_, isErr := execWrite(context.Background(), mustJSON(t, map[string]any{"file_path": "ow.txt", "content": "first"}), env)
		require.False(t, isErr)
		_, isErr = execWrite(context.Background(), mustJSON(t, map[string]any{"file_path": "ow.txt", "content": "second"}), env)
		require.False(t, isErr)
		data, _ := os.ReadFile(filepath.Join(work, "ow.txt"))
		require.Equal(t, "second", string(data))
	})
}

func TestExecWriteKeepsAnExistingFilesMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix permission bits")
	}
	path := filepath.Join(t.TempDir(), "shared.txt")
	require.NoError(t, os.WriteFile(path, []byte("v1"), 0o644))
	require.NoError(t, os.Chmod(path, 0o640))
	_, isErr := execWrite(context.Background(), mustJSON(t, map[string]any{"file_path": "shared.txt", "content": "v2"}), &AgentToolContext{Workdir: filepath.Dir(path)})
	require.False(t, isErr)
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o640), info.Mode().Perm())
}

func TestExecWriteCreatesAMissingWorkdir(t *testing.T) {
	work := filepath.Join(t.TempDir(), "missing")
	out, isErr := runTool(t, BetaWriteTool(&AgentToolContext{Workdir: work}), mustJSON(t, map[string]any{"file_path": "a.txt", "content": "x"}))
	require.False(t, isErr, "output=%q", out)
	require.FileExists(t, filepath.Join(work, "a.txt"))
}

func TestExecEdit(t *testing.T) {
	tests := []struct {
		description string
		initial     string
		input       map[string]any
		want        string
		wantErr     bool
	}{
		{
			description: "unique old_string is replaced once leaving the rest of the file untouched",
			initial:     "alpha\nbeta\ngamma",
			input:       map[string]any{"file_path": "f.txt", "old_string": "beta", "new_string": "BETA"},
			want:        "alpha\nBETA\ngamma",
		},
		{
			description: "ambiguous old_string without replace_all errors so the model must disambiguate",
			initial:     "x\nx\n",
			input:       map[string]any{"file_path": "f.txt", "old_string": "x", "new_string": "y"},
			wantErr:     true,
		},
		{
			description: "overlapping occurrences are ambiguous without replace_all",
			initial:     "ababa",
			input:       map[string]any{"file_path": "f.txt", "old_string": "aba", "new_string": "x"},
			wantErr:     true,
		},
		{
			description: "replace_all still replaces non-overlapping occurrences",
			initial:     "ababa",
			input:       map[string]any{"file_path": "f.txt", "old_string": "aba", "new_string": "x", "replace_all": true},
			want:        "xba",
		},
		{
			description: "overlapping multibyte matches are ambiguous without replace_all",
			initial:     "前猫猫猫後",
			input:       map[string]any{"file_path": "f.txt", "old_string": "猫猫", "new_string": "X"},
			wantErr:     true,
		},
		{
			description: "replace_all skips overlapping multibyte matches",
			initial:     "前猫猫猫後",
			input:       map[string]any{"file_path": "f.txt", "old_string": "猫猫", "new_string": "X", "replace_all": true},
			want:        "前X猫後",
		},
		{
			description: "ambiguous old_string with replace_all true rewrites every occurrence",
			initial:     "x\nx\n",
			input:       map[string]any{"file_path": "f.txt", "old_string": "x", "new_string": "y", "replace_all": true},
			want:        "y\ny\n",
		},
		{
			description: "the other bytes of a file that isn't valid UTF-8 are left as they are",
			initial:     "caf\xe9\nbeta\n",
			input:       map[string]any{"file_path": "f.txt", "old_string": "beta", "new_string": "BETA"},
			want:        "caf\xe9\nBETA\n",
		},
		{
			description: "old_string not present in the file errors rather than silently writing an unchanged file",
			initial:     "abc",
			input:       map[string]any{"file_path": "f.txt", "old_string": "zzz", "new_string": "y"},
			wantErr:     true,
		},
		{
			description: "empty old_string is rejected as a validation error before reading the file",
			initial:     "abc",
			input:       map[string]any{"file_path": "f.txt", "old_string": "", "new_string": "y"},
			wantErr:     true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.description, func(t *testing.T) {
			work := t.TempDir()
			env := &AgentToolContext{Workdir: work}
			require.NoError(t, os.WriteFile(filepath.Join(work, "f.txt"), []byte(tc.initial), 0o644))

			_, isErr := execEdit(context.Background(), mustJSON(t, tc.input), env)
			require.Equal(t, tc.wantErr, isErr)
			data, err := os.ReadFile(filepath.Join(work, "f.txt"))
			require.NoError(t, err)
			if tc.wantErr {
				require.Equal(t, tc.initial, string(data))
				return
			}
			require.Equal(t, tc.want, string(data))
		})
	}
}

func TestExecEditRejectsOversizedFile(t *testing.T) {
	work := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(work, "big.txt"), make([]byte, defaultMaxFileBytes+1), 0o644))
	out, isErr := runTool(t, BetaEditTool(&AgentToolContext{Workdir: work}), mustJSON(t, map[string]any{
		"file_path": "big.txt", "old_string": "a", "new_string": "b",
	}))
	require.True(t, isErr)
	require.Contains(t, out, "exceeds")
	require.NotContains(t, out, "bash", "the toolset may not include bash, so the error must not point at it")
}

func TestExecEditPreservesCRLF(t *testing.T) {
	work := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(work, "crlf.txt"), []byte("line1\r\nline2\r\nline3\r\n"), 0o644))
	out, isErr := runTool(t, BetaEditTool(&AgentToolContext{Workdir: work}), mustJSON(t, map[string]any{
		"file_path": "crlf.txt", "old_string": "line2", "new_string": "LINE2",
	}))
	require.False(t, isErr, "output=%q", out)
	data, err := os.ReadFile(filepath.Join(work, "crlf.txt"))
	require.NoError(t, err)
	require.Equal(t, []byte("line1\r\nLINE2\r\nline3\r\n"), data)
}

func TestExecEditAllowsAFileTooLargeToRead(t *testing.T) {
	work := t.TempDir()
	markedFile(t, work, 200_000)
	out, isErr := runTool(t, BetaEditTool(&AgentToolContext{Workdir: work}), mustJSON(t, map[string]any{
		"file_path": "f.txt", "old_string": "OLD", "new_string": "NEW",
	}))
	require.False(t, isErr, "output=%q", out)
}

func TestExecReadRejectsOversizedFile(t *testing.T) {
	work := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(work, "big.txt"), make([]byte, 110_001), 0o644))
	out, isErr := runTool(t, BetaReadTool(&AgentToolContext{Workdir: work}), mustJSON(t, map[string]any{"file_path": "big.txt"}))
	require.True(t, isErr)
	require.Contains(t, out, "exceeds")
	require.Contains(t, out, "view_range", "the error should steer the model to a ranged read")
	require.NotContains(t, out, "bash", "the toolset may not include bash, so the error must not point at it")
}

// markedFile writes a file whose contents are the unique marker "OLD" followed
// by pad zero bytes, so the edit tool has a unique old_string to replace while
// the file's total size is controllable.
func markedFile(t *testing.T, dir string, pad int) {
	t.Helper()
	content := append([]byte("OLD"), make([]byte, pad)...)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "f.txt"), content, 0o644))
}

func TestExecEditCustomMaxBytesRejectsBelowCap(t *testing.T) {
	work := t.TempDir()
	markedFile(t, work, 2000) // ~2 KiB file
	out, isErr := runTool(t, BetaEditTool(&AgentToolContext{Workdir: work, MaxFileBytes: 1000}), mustJSON(t, map[string]any{
		"file_path": "f.txt", "old_string": "OLD", "new_string": "NEW",
	}))
	require.True(t, isErr)
	require.Contains(t, out, "exceeds")
	require.NotContains(t, out, "bash")
}

func TestExecEditCustomMaxBytesAllowsAboveDefault(t *testing.T) {
	work := t.TempDir()
	markedFile(t, work, defaultMaxFileBytes) // just over the built-in default
	out, isErr := runTool(t, BetaEditTool(&AgentToolContext{Workdir: work, MaxFileBytes: defaultMaxFileBytes * 2}), mustJSON(t, map[string]any{
		"file_path": "f.txt", "old_string": "OLD", "new_string": "NEW",
	}))
	require.False(t, isErr, "output=%q", out)
	data, err := os.ReadFile(filepath.Join(work, "f.txt"))
	require.NoError(t, err)
	require.True(t, len(data) > defaultMaxFileBytes && string(data[:3]) == "NEW")
}

func TestExecEditUncappedAllowsOversized(t *testing.T) {
	work := t.TempDir()
	markedFile(t, work, defaultMaxFileBytes) // would exceed the default cap
	out, isErr := runTool(t, BetaEditTool(&AgentToolContext{Workdir: work, MaxFileBytes: -1}), mustJSON(t, map[string]any{
		"file_path": "f.txt", "old_string": "OLD", "new_string": "NEW",
	}))
	require.False(t, isErr, "output=%q", out)
}

func TestExecEditCapsTheResultOfReplaceAll(t *testing.T) {
	many, long := strings.Repeat("é", 512), strings.Repeat("b", 513)
	tests := []struct {
		description  string
		maxFileBytes int64
		seed         string
		newString    string
		replaceAll   bool
		wantErr      bool
		wantOutput   string
		wantFile     string
	}{
		{"a result at the cap is written", 12, "é-é-", "ééb", true, false, "edited", "ééb-ééb-"},
		{"a result one byte over the cap is refused", 11, "é-é-", "ééb", true, true, "2 replacements would make f.txt 12 bytes", "é-é-"},
		{"the default cap applies", 0, many, long, true, true, "exceeds 262144-byte limit", many},
		{"no cap writes any size", -1, many, long, true, false, "edited", strings.Repeat(long, 512)},
		{"a single match may pass the cap", 4, "é-", "bbbb", true, false, "edited", "bbbb-"},
		{"an edit without replace_all may pass the cap", 4, "é-", "bbbb", false, false, "edited", "bbbb-"},
	}
	for _, tc := range tests {
		t.Run(tc.description, func(t *testing.T) {
			work := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(work, "f.txt"), []byte(tc.seed), 0o644))

			out, isErr := runTool(t, BetaEditTool(&AgentToolContext{Workdir: work, MaxFileBytes: tc.maxFileBytes}), mustJSON(t, map[string]any{
				"file_path": "f.txt", "old_string": "é", "new_string": tc.newString, "replace_all": tc.replaceAll,
			}))

			require.Equal(t, tc.wantErr, isErr, "output=%q", out)
			require.Contains(t, out, tc.wantOutput)
			data, err := os.ReadFile(filepath.Join(work, "f.txt"))
			require.NoError(t, err)
			require.Equal(t, tc.wantFile, string(data))
		})
	}
}

func TestExecReadCustomMaxBytesRejectsBelowCap(t *testing.T) {
	work := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(work, "f.txt"), make([]byte, 2000), 0o644))
	out, isErr := runTool(t, BetaReadTool(&AgentToolContext{Workdir: work, MaxFileBytes: 1000}), mustJSON(t, map[string]any{"file_path": "f.txt"}))
	require.True(t, isErr)
	require.Contains(t, out, "exceeds")
	require.Contains(t, out, "view_range")
	require.NotContains(t, out, "bash")
}

func TestExecReadViewRangeStreamsFileOverCap(t *testing.T) {
	work := t.TempDir()
	// 18 bytes, over the 16-byte cap below.
	require.NoError(t, os.WriteFile(filepath.Join(work, "a.txt"), []byte("line1\nline2\nline3\n"), 0o644))
	// A single 100-byte line followed by a short one.
	require.NoError(t, os.WriteFile(filepath.Join(work, "long.txt"), []byte(strings.Repeat("x", 100)+"\nok\n"), 0o644))
	env := &AgentToolContext{Workdir: work, MaxFileBytes: 16}

	tests := []struct {
		description  string
		input        map[string]any
		want         string
		wantErr      bool
		errContains  string
		errOmitsBash bool
	}{
		{
			description: "a single line of a file over the cap is streamed and returned",
			input:       map[string]any{"file_path": "a.txt", "view_range": []int{2, 2}},
			want:        "line2",
		},
		{
			description: "end_line of 0 streams through to the end of the file and keeps the trailing newline like the whole-file path",
			input:       map[string]any{"file_path": "a.txt", "view_range": []int{2, 0}},
			want:        "line2\nline3\n",
		},
		{
			description:  "a view_range whose selected lines exceed the cap is rejected with advice to narrow it, not to use bash",
			input:        map[string]any{"file_path": "a.txt", "view_range": []int{1, 3}},
			wantErr:      true,
			errContains:  "Narrow the view_range",
			errOmitsBash: true,
		},
		{
			description:  "a single line that alone exceeds the cap is rejected because read cannot return part of a line",
			input:        map[string]any{"file_path": "long.txt", "view_range": []int{1, 1}},
			wantErr:      true,
			errContains:  "cannot return part of a line",
			errOmitsBash: true,
		},
		{
			description: "a short line after an over-cap line is still reachable",
			input:       map[string]any{"file_path": "long.txt", "view_range": []int{2, 2}},
			want:        "ok",
		},
		{
			description: "an inverted view_range on a file over the cap selects nothing rather than erroring",
			input:       map[string]any{"file_path": "a.txt", "view_range": []int{3, 1}},
			want:        "",
		},
		{
			description: "start_line past the end of a file over the cap returns empty content",
			input:       map[string]any{"file_path": "a.txt", "view_range": []int{10, 12}},
			want:        "",
		},
		{
			description: "view_range with the wrong arity is rejected before the size check",
			input:       map[string]any{"file_path": "a.txt", "view_range": []int{2}},
			wantErr:     true,
			errContains: "view_range must be [start_line, end_line]",
		},
	}

	for _, tc := range tests {
		t.Run(tc.description, func(t *testing.T) {
			got, isErr := runTool(t, BetaReadTool(env), mustJSON(t, tc.input))
			require.Equal(t, tc.wantErr, isErr, "is_error mismatch; output=%q", got)
			if !tc.wantErr {
				require.Equal(t, tc.want, got)
				return
			}
			require.Contains(t, got, tc.errContains)
			if tc.errOmitsBash {
				require.NotContains(t, got, "bash")
			}
		})
	}
}

func TestExecReadViewRangeStreamsAcrossChunkBoundaries(t *testing.T) {
	work := t.TempDir()
	// ~500 KB, over the default cap and several read chunks long, so chunk
	// boundaries land mid-line.
	var sb strings.Builder
	rows := make([]string, 0, 5000)
	for i := 1; i <= 5000; i++ {
		row := fmt.Sprintf("row%04d", i) + strings.Repeat(".", 90)
		rows = append(rows, row)
		sb.WriteString(row)
		sb.WriteByte('\n')
	}
	require.Greater(t, sb.Len(), defaultMaxFileBytes)
	require.Greater(t, sb.Len(), 2*readChunkBytes)
	require.NoError(t, os.WriteFile(filepath.Join(work, "big.txt"), []byte(sb.String()), 0o644))

	got, isErr := runTool(t, BetaReadTool(&AgentToolContext{Workdir: work}), mustJSON(t, map[string]any{"file_path": "big.txt", "view_range": []int{1000, 1002}}))
	require.False(t, isErr, "output=%q", got)
	require.Equal(t, strings.Join(rows[999:1002], "\n"), got)
}

func TestExecReadUncappedAllowsOversized(t *testing.T) {
	work := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(work, "big.txt"), make([]byte, defaultMaxFileBytes+1), 0o644))
	_, isErr := runTool(t, BetaReadTool(&AgentToolContext{Workdir: work, MaxFileBytes: -1}), mustJSON(t, map[string]any{"file_path": "big.txt"}))
	require.False(t, isErr)
}

func TestReadAndEditCapAFileThatHoldsMoreThanItReports(t *testing.T) {
	const file = "/proc/self/status"
	capped := &AgentToolContext{Workdir: "/", MaxFileBytes: 64}
	uncapped := &AgentToolContext{Workdir: "/", MaxFileBytes: -1}

	for _, tc := range []struct {
		description string
		tool        anthropic.BetaTool
		input       map[string]any
		wantErr     bool
		wantPrefix  string
	}{
		{
			description: "read",
			tool:        BetaReadTool(capped),
			input:       map[string]any{"file_path": file},
			wantErr:     true,
			wantPrefix:  "read: /proc/self/status is 65 bytes, exceeds 64-byte limit.",
		},
		{
			description: "edit",
			tool:        BetaEditTool(capped),
			input:       map[string]any{"file_path": file, "old_string": "zzz_absent", "new_string": "x"},
			wantErr:     true,
			wantPrefix:  "edit: /proc/self/status exceeds 64-byte limit.",
		},
		{
			description: "read with view_range",
			tool:        BetaReadTool(capped),
			input:       map[string]any{"file_path": file, "view_range": []int{1, 1}},
			wantPrefix:  "Name:\t",
		},
		{
			description: "read with the cap turned off",
			tool:        BetaReadTool(uncapped),
			input:       map[string]any{"file_path": file},
			wantPrefix:  "Name:\t",
		},
	} {
		t.Run(tc.description, func(t *testing.T) {
			f, err := os.Open(tc.input["file_path"].(string))
			if err != nil {
				t.Skip("needs a readable /proc")
			}
			require.NoError(t, f.Close())
			out, isErr := runTool(t, tc.tool, mustJSON(t, tc.input))
			require.Equal(t, tc.wantErr, isErr, "output=%q", out)
			require.True(t, strings.HasPrefix(out, tc.wantPrefix), "output=%q", out)
		})
	}
}

// TestFileToolsConfinementMatrix drives the path policy through the real
// tools: a memory folder mounted outside the workdir works, and a read-only
// memory folder reads but refuses writes.
func TestFileToolsConfinementMatrix(t *testing.T) {
	tmp := t.TempDir()
	work := filepath.Join(tmp, "work")
	notes := filepath.Join(tmp, "mnt", "notes")
	facts := filepath.Join(tmp, "mnt", "facts")
	for _, d := range []string{work, notes, facts} {
		require.NoError(t, os.MkdirAll(d, 0o755))
	}
	require.NoError(t, os.WriteFile(filepath.Join(facts, "facts.md"), []byte("immutable"), 0o644))

	env := &AgentToolContext{Workdir: work, AllowedRoots: []string{notes, facts}, ReadOnlyRoots: []string{facts}}
	read, write, edit := BetaReadTool(env), BetaWriteTool(env), BetaEditTool(env)

	note := filepath.Join(notes, "note.md")
	msg, isErr := runTool(t, write, mustJSON(t, map[string]any{"file_path": note, "content": "remembered"}))
	require.False(t, isErr, msg)
	msg, isErr = runTool(t, read, mustJSON(t, map[string]any{"file_path": note}))
	require.False(t, isErr, msg)
	require.Equal(t, "remembered", msg)
	msg, isErr = runTool(t, edit, mustJSON(t, map[string]any{"file_path": note, "old_string": "remembered", "new_string": "edited"}))
	require.False(t, isErr, msg)
	got, err := os.ReadFile(note)
	require.NoError(t, err)
	require.Equal(t, "edited", string(got))

	msg, isErr = runTool(t, read, mustJSON(t, map[string]any{"file_path": filepath.Join(facts, "facts.md")}))
	require.False(t, isErr, msg)
	require.Equal(t, "immutable", msg)
	msg, isErr = runTool(t, write, mustJSON(t, map[string]any{"file_path": filepath.Join(facts, "facts.md"), "content": "x"}))
	require.True(t, isErr)
	require.Contains(t, msg, "read-only")
	got, err = os.ReadFile(filepath.Join(facts, "facts.md"))
	require.NoError(t, err)
	require.Equal(t, "immutable", string(got))
}

func TestAMemoryFileInAReadOnlyDirectoryIsNotSaved(t *testing.T) {
	work := t.TempDir()
	env := &AgentToolContext{Workdir: work, ReadOnlyRoots: []string{filepath.Join(work, "notes")}}
	saved := false
	ctx := worklease.NewContext(context.Background(), worklease.Lease{
		WriteMemoryFile: func(context.Context, string, string, *string) (bool, error) {
			saved = true
			return true, nil
		},
	})

	out, isErr := execWrite(ctx, mustJSON(t, map[string]any{"file_path": "notes/a.md", "content": "x"}), env)

	require.True(t, isErr)
	require.Contains(t, out, "read-only")
	require.False(t, saved)
}

var (
	jpegBytes = append([]byte{0xff, 0xd8, 0xff, 0xe0}, make([]byte, 32)...)
	pngBytes  = append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, make([]byte, 32)...)
	gifBytes  = append([]byte("GIF89a"), 0xff, 0xfe)
	webpBytes = append([]byte("RIFF\x24\x00\x00\x00WEBPVP8 "), 0xff, 0xfe)
	pdfBytes  = append([]byte("%PDF-1.4\n%"), 0xe2, 0xe3, 0xcf, 0xd3, '\n')
)

func TestExecReadReturnsImagesAndPDFsAsContentBlocks(t *testing.T) {
	tests := []struct {
		filename      string
		data          []byte
		wantType      string
		wantMediaType string
	}{
		{"slide.jpg", jpegBytes, "image", "image/jpeg"},
		{"slide.JPEG", jpegBytes, "image", "image/jpeg"},
		{"chart.png", pngBytes, "image", "image/png"},
		{"loop.gif", gifBytes, "image", "image/gif"},
		{"photo.webp", webpBytes, "image", "image/webp"},
		{"doc.pdf", pdfBytes, "document", "application/pdf"},
		{"jpeg-named.png", jpegBytes, "image", "image/jpeg"},
		{"pdf-named.png", pdfBytes, "document", "application/pdf"},
	}
	for _, tc := range tests {
		t.Run(tc.filename, func(t *testing.T) {
			work := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(work, tc.filename), tc.data, 0o644))

			out, err := BetaReadTool(&AgentToolContext{Workdir: work}).Execute(context.Background(), mustJSON(t, map[string]any{"file_path": tc.filename}))

			require.NoError(t, err)
			require.JSONEq(t,
				fmt.Sprintf(`[{"type":%q,"source":{"type":"base64","media_type":%q,"data":%q}}]`, tc.wantType, tc.wantMediaType, base64.StdEncoding.EncodeToString(tc.data)),
				string(mustJSON(t, out)))
		})
	}
}

func TestExecReadCapsImagesAndPDFs(t *testing.T) {
	const defaultMaxImageBytes = defaultMaxImageBase64Bytes / 4 * 3
	tests := []struct {
		description string
		env         AgentToolContext
		filename    string
		header      []byte
		size        int64
		wantErr     string
	}{
		{
			description: "the default text cap does not apply to an image",
			filename:    "a.png", header: pngBytes, size: defaultMaxReadBytes + 1,
		},
		{
			description: "an image whose base64 form is exactly the default cap is returned",
			filename:    "a.png", header: pngBytes, size: defaultMaxImageBytes,
		},
		{
			description: "an image over the default cap is refused even with MaxFileBytes disabled",
			env:         AgentToolContext{MaxFileBytes: -1},
			filename:    "a.png", header: pngBytes, size: defaultMaxImageBytes + 1,
			wantErr: "read: a.png is 3932161 bytes, exceeds 3932160-byte limit for image/PDF files.",
		},
		{
			description: "a PDF over the default cap is refused",
			filename:    "a.pdf", header: pdfBytes, size: defaultMaxPDFBytes + 1,
			wantErr: "read: a.pdf is 20971521 bytes, exceeds 20971520-byte limit for image/PDF files.",
		},
		{
			description: "MaxImageBase64Bytes counts base64 bytes",
			env:         AgentToolContext{MaxImageBase64Bytes: 1024},
			filename:    "a.png", header: pngBytes, size: 769,
			wantErr: "read: a.png is 769 bytes, exceeds 768-byte limit for image/PDF files.",
		},
		{
			description: "MaxPDFBytes counts raw bytes",
			env:         AgentToolContext{MaxPDFBytes: 1024},
			filename:    "a.pdf", header: pdfBytes, size: 1025,
			wantErr: "read: a.pdf is 1025 bytes, exceeds 1024-byte limit for image/PDF files.",
		},
		{
			description: "a negative MaxImageBase64Bytes disables the image cap",
			env:         AgentToolContext{MaxImageBase64Bytes: -1},
			filename:    "a.png", header: pngBytes, size: defaultMaxImageBytes + 1,
		},
		{
			description: "a negative MaxPDFBytes disables the PDF cap",
			env:         AgentToolContext{MaxPDFBytes: -1},
			filename:    "a.pdf", header: pdfBytes, size: defaultMaxPDFBytes + 1,
		},
		{
			description: "a positive MaxFileBytes below the media cap applies",
			env:         AgentToolContext{MaxFileBytes: 1024},
			filename:    "a.png", header: pngBytes, size: 1025,
			wantErr: "read: a.png is 1025 bytes, exceeds 1024-byte limit for image/PDF files.",
		},
		{
			description: "a positive MaxFileBytes applies with the media cap disabled",
			env:         AgentToolContext{MaxFileBytes: 1024, MaxPDFBytes: -1},
			filename:    "a.pdf", header: pdfBytes, size: 1025,
			wantErr: "read: a.pdf is 1025 bytes, exceeds 1024-byte limit for image/PDF files.",
		},
		{
			description: "a positive MaxFileBytes above the media cap does not raise it",
			env:         AgentToolContext{MaxFileBytes: 4096, MaxPDFBytes: 1024},
			filename:    "a.pdf", header: pdfBytes, size: 1025,
			wantErr: "read: a.pdf is 1025 bytes, exceeds 1024-byte limit for image/PDF files.",
		},
	}
	for _, tc := range tests {
		t.Run(tc.description, func(t *testing.T) {
			tc.env.Workdir = t.TempDir()
			path := filepath.Join(tc.env.Workdir, tc.filename)
			require.NoError(t, os.WriteFile(path, tc.header, 0o644))
			require.NoError(t, os.Truncate(path, tc.size))

			out, err := BetaReadTool(&tc.env).Execute(context.Background(), mustJSON(t, map[string]any{"file_path": tc.filename}))

			if tc.wantErr != "" {
				require.Equal(t, &ToolError{Content: tc.wantErr}, err)
				return
			}
			require.NoError(t, err)
			require.Len(t, out, 1)
			require.Nil(t, out[0].OfText)
		})
	}
}

func TestExecReadGoesByTheExtensionOfALinkToAnImage(t *testing.T) {
	work := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(work, "ab12cd"), pngBytes, 0o644))
	require.NoError(t, os.Symlink("ab12cd", filepath.Join(work, "photo.png")))

	out, err := BetaReadTool(&AgentToolContext{Workdir: work}).Execute(context.Background(), mustJSON(t, map[string]any{"file_path": "photo.png"}))

	require.NoError(t, err)
	require.Len(t, out, 1)
	require.NotNil(t, out[0].OfImage)
}

func TestExecReadRefusesViewRangeOfAnImage(t *testing.T) {
	work := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(work, "slide.jpg"), jpegBytes, 0o644))

	out, isErr := runTool(t, BetaReadTool(&AgentToolContext{Workdir: work}), mustJSON(t, map[string]any{"file_path": "slide.jpg", "view_range": []int{1, 2}}))

	require.True(t, isErr)
	require.Equal(t, "read: view_range is not supported for image/PDF files", out)
}

func TestExecReadReturnsTextNamedAsAnImageAsText(t *testing.T) {
	const lfsPointer = "version https://git-lfs.github.com/spec/v1\noid sha256:0\nsize 1\n"
	tests := []struct {
		description string
		content     string
		input       map[string]any
		want        string
	}{
		{
			description: "a Git LFS pointer",
			content:     lfsPointer,
			input:       map[string]any{"file_path": "chart.png"},
			want:        lfsPointer,
		},
		{
			description: "an empty file",
			content:     "",
			input:       map[string]any{"file_path": "chart.png"},
			want:        "",
		},
		{
			description: "view_range applies as it does to any text file",
			content:     lfsPointer,
			input:       map[string]any{"file_path": "chart.png", "view_range": []int{2, 2}},
			want:        "oid sha256:0",
		},
	}
	for _, tc := range tests {
		t.Run(tc.description, func(t *testing.T) {
			work := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(work, "chart.png"), []byte(tc.content), 0o644))

			out, err := BetaReadTool(&AgentToolContext{Workdir: work}).Execute(context.Background(), mustJSON(t, tc.input))

			require.NoError(t, err)
			require.Equal(t, textResult(tc.want), out)
		})
	}
}

func TestExecReadRefusesInvalidUTF8(t *testing.T) {
	const refusal = "not valid UTF-8 text, and not a PNG, JPEG, GIF, WebP or PDF file with its usual extension. The view_range parameter can still read lines that are valid UTF-8."
	work := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(work, "blob.bin"), []byte{0xff, 0xfe, 0x00, 0x01}, 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(work, "blob.pdf"), []byte{0xff, 0xfe, 0x00, 0x01}, 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(work, "latin1.log"), []byte("one\ntwo\ncaf\xe9\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(work, "big.log"), bytes.Repeat([]byte{0xe9, '\n'}, defaultMaxReadBytes), 0o644))

	tests := []struct {
		description string
		input       map[string]any
		want        string
		wantErr     bool
	}{
		{
			description: "a binary file is refused",
			input:       map[string]any{"file_path": "blob.bin"},
			want:        "read: blob.bin: " + refusal,
			wantErr:     true,
		},
		{
			description: "a binary file that is named as a PDF and is not one is refused",
			input:       map[string]any{"file_path": "blob.pdf"},
			want:        "read: blob.pdf: " + refusal,
			wantErr:     true,
		},
		{
			description: "a text file with one invalid byte is refused",
			input:       map[string]any{"file_path": "latin1.log"},
			want:        "read: latin1.log: " + refusal,
			wantErr:     true,
		},
		{
			description: "view_range returns the valid lines of such a file",
			input:       map[string]any{"file_path": "latin1.log", "view_range": []int{1, 2}},
			want:        "one\ntwo",
		},
		{
			description: "view_range of an invalid line is refused",
			input:       map[string]any{"file_path": "latin1.log", "view_range": []int{3, 3}},
			want:        "read: latin1.log: " + refusal,
			wantErr:     true,
		},
		{
			description: "view_range of an invalid line in a file over the size cap is refused",
			input:       map[string]any{"file_path": "big.log", "view_range": []int{1, 2}},
			want:        "read: big.log: " + refusal,
			wantErr:     true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.description, func(t *testing.T) {
			got, isErr := runTool(t, BetaReadTool(&AgentToolContext{Workdir: work}), mustJSON(t, tc.input))

			require.Equal(t, tc.wantErr, isErr, "is_error mismatch; output=%q", got)
			require.Equal(t, tc.want, got)
			require.NotContains(t, got, "bash", "the toolset may not include bash, so the error must not point at it")
		})
	}
}
