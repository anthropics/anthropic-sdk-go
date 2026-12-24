package agenttoolset

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestExecGlob(t *testing.T) {
	work := t.TempDir()
	env := &AgentToolContext{Workdir: work}

	write := func(rel string, mtime time.Time) {
		full := filepath.Join(work, rel)
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
		require.NoError(t, os.WriteFile(full, []byte("x"), 0o644))
		require.NoError(t, os.Chtimes(full, mtime, mtime))
	}
	now := time.Now()
	write("a.go", now.Add(-2*time.Hour))
	write("b.go", now)
	write("sub/c.go", now.Add(-1*time.Hour))
	write("d.txt", now)

	tests := []struct {
		description string
		pattern     string
		assert      func(t *testing.T, lines []string)
		wantErr     string
	}{
		{
			description: "doublestar pattern matches across directories and excludes non-matching extensions",
			pattern:     "**/*.go",
			assert: func(t *testing.T, lines []string) {
				require.Len(t, lines, 3)
				for _, l := range lines {
					require.True(t, strings.HasSuffix(l, ".go"), "non-go result leaked: %q", l)
				}
			},
		},
		{
			description: "results are ordered newest-mtime first so the model sees the most recently touched files",
			pattern:     "**/*.go",
			assert: func(t *testing.T, lines []string) {
				require.True(t, strings.HasSuffix(lines[0], "b.go"), "expected b.go first, got %q", lines[0])
				require.True(t, strings.HasSuffix(lines[len(lines)-1], "a.go"), "expected a.go last, got %q", lines[len(lines)-1])
			},
		},
		{
			description: "empty pattern is rejected before walking the filesystem",
			pattern:     "",
			wantErr:     "pattern is required",
		},
		{
			description: "absolute pattern is always rejected",
			pattern:     "/etc/*",
			wantErr:     "pass a relative pattern",
		},
		{
			description: "pattern containing a .. segment is rejected so it cannot escape the workdir",
			pattern:     "../*.go",
			wantErr:     "must not contain",
		},
		{
			description: "doublestar pattern with an embedded .. segment is also rejected",
			pattern:     "**/../*.go",
			wantErr:     "must not contain",
		},
	}

	for _, tc := range tests {
		t.Run(tc.description, func(t *testing.T) {
			out, isErr := execGlob(context.Background(), mustJSON(t, map[string]any{"pattern": tc.pattern}), env)
			require.Equal(t, tc.wantErr != "", isErr, "output=%q", out)
			if tc.wantErr != "" {
				require.Contains(t, out, tc.wantErr)
				return
			}
			if tc.assert == nil {
				return
			}
			tc.assert(t, strings.Split(strings.TrimSpace(out), "\n"))
		})
	}

	t.Run("pattern with no matches returns the sentinel string rather than empty output", func(t *testing.T) {
		out, isErr := execGlob(context.Background(), mustJSON(t, map[string]any{"pattern": "*.nomatch"}), env)
		require.False(t, isErr)
		require.Equal(t, "no matches", out)
	})

	t.Run("path argument scopes the search to a subdirectory of the workdir", func(t *testing.T) {
		out, isErr := execGlob(context.Background(), mustJSON(t, map[string]any{"pattern": "*.go", "path": "sub"}), env)
		require.False(t, isErr)
		require.Contains(t, out, "c.go")
		require.NotContains(t, out, "a.go")
	})

	t.Run("a symlinked workdir is searched through its canonical path by default", func(t *testing.T) {
		link := filepath.Join(t.TempDir(), "link")
		require.NoError(t, os.Symlink(work, link))
		out, isErr := execGlob(context.Background(), mustJSON(t, map[string]any{"pattern": "**/*.go"}), &AgentToolContext{Workdir: link})
		require.False(t, isErr, "output=%q", out)
		lines := strings.Split(strings.TrimSpace(out), "\n")
		require.Len(t, lines, 3)
		real, err := filepath.EvalSymlinks(work)
		require.NoError(t, err)
		for _, l := range lines {
			require.True(t, strings.HasPrefix(l, real+string(filepath.Separator)), "result %q is not under the canonical workdir", l)
		}
	})
}

// TestGlobAndGrepReachAnAllowedRoot: a memory folder mounted outside the
// workdir is searchable when listed in AllowedRoots.
func TestGlobAndGrepReachAnAllowedRoot(t *testing.T) {
	tmp := t.TempDir()
	work := filepath.Join(tmp, "work")
	mount := filepath.Join(tmp, "mnt", "notes")
	for _, d := range []string{work, mount} {
		require.NoError(t, os.MkdirAll(d, 0o755))
	}
	require.NoError(t, os.WriteFile(filepath.Join(mount, "note.md"), []byte("remembered fact"), 0o644))
	env := &AgentToolContext{Workdir: work, AllowedRoots: []string{mount}}

	out, isErr := execGlob(context.Background(), mustJSON(t, map[string]any{"pattern": "*.md", "path": mount}), env)
	require.False(t, isErr, "output=%q", out)
	real, err := filepath.EvalSymlinks(mount)
	require.NoError(t, err)
	require.Equal(t, filepath.Join(real, "note.md"), out)

	for _, tc := range []struct {
		description string
		hidePath    bool
	}{
		{description: "grep via ripgrep when it is on PATH"},
		{description: "grep via the built-in walker", hidePath: true},
	} {
		t.Run(tc.description, func(t *testing.T) {
			if tc.hidePath {
				t.Setenv("PATH", "")
			}
			out, isErr := execGrep(context.Background(), mustJSON(t, map[string]any{"pattern": "remembered", "path": mount}), env)
			require.False(t, isErr, "output=%q", out)
			require.Contains(t, out, "note.md")
		})
	}
}

func TestExecGrep(t *testing.T) {
	work := t.TempDir()
	env := &AgentToolContext{Workdir: work}
	require.NoError(t, os.WriteFile(filepath.Join(work, "a.txt"), []byte("hello world\nfoo bar\nhello again"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(work, "b.txt"), []byte("nothing here"), 0o644))

	tests := []struct {
		description string
		pattern     string
		hidePath    bool
		assert      func(t *testing.T, out string)
		wantErr     bool
	}{
		{
			description: "literal pattern matching multiple lines reports each hit with file:line: prefix",
			pattern:     "hello",
			assert: func(t *testing.T, out string) {
				require.Contains(t, out, "a.txt:1:")
				require.Contains(t, out, "a.txt:3:")
				require.NotContains(t, out, "b.txt")
			},
		},
		{
			description: "no-match pattern returns the sentinel rather than an error so the model can continue",
			pattern:     "zzz_absent",
			assert: func(t *testing.T, out string) {
				require.Equal(t, "no matches", out)
			},
		},
		{
			description: "empty pattern is rejected as a validation error",
			pattern:     "",
			wantErr:     true,
		},
		{
			description: "fallback walker handles the same query when ripgrep is absent from PATH",
			pattern:     "hello",
			hidePath:    true,
			assert: func(t *testing.T, out string) {
				require.Contains(t, out, "a.txt:1:")
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.description, func(t *testing.T) {
			if tc.hidePath {
				t.Setenv("PATH", "")
			}
			out, isErr := execGrep(context.Background(), mustJSON(t, map[string]any{"pattern": tc.pattern}), env)
			require.Equal(t, tc.wantErr, isErr, "output=%q", out)
			if tc.assert != nil {
				tc.assert(t, out)
			}
		})
	}
}

func TestExecGrepIgnoresRipgrepConfig(t *testing.T) {
	if _, err := exec.LookPath("rg"); err != nil {
		t.Skip("ripgrep is not on PATH")
	}
	work := t.TempDir()
	outside := t.TempDir()
	config := filepath.Join(outside, "ripgreprc")
	require.NoError(t, os.WriteFile(config, []byte("--follow\n"), 0o644))
	t.Setenv("RIPGREP_CONFIG_PATH", config)
	require.NoError(t, os.WriteFile(filepath.Join(work, "notes.txt"), []byte("needle"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("needle"), 0o600))
	require.NoError(t, os.Symlink(filepath.Join(outside, "secret.txt"), filepath.Join(work, "leak")))

	out, isErr := execGrep(context.Background(), mustJSON(t, map[string]any{"pattern": "needle"}), &AgentToolContext{Workdir: work})
	require.False(t, isErr, "output=%q", out)
	require.Contains(t, out, "notes.txt")
	require.NotContains(t, out, "leak")
}

func TestGrepRunsOnlyARipgrepThatItCanTrustAndThatRuns(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in rg is a shell script")
	}
	const prints, builtIn = "echo from rg", "a.txt:2:beta"
	for _, tc := range []struct {
		description, dir, script, want string
		isErr                          bool
	}{
		{"outside the permitted directories", "system", prints, "from rg\n", false},
		{"in the workdir", "work", prints, builtIn, false},
		{"in an allowed root", "allowed", prints, builtIn, false},
		{"that does not find its program", "system", `exec version-manager exec rg "$@"`, builtIn, false},
		{"that cannot run", "system", "exit 126", builtIn, false},
		{"that finds nothing", "system", "exit 1", "no matches", false},
		{"that fails", "system", "echo 'regex parse error' >&2; exit 2", "grep: rg ended with an exit code that is not expected (2)\nregex parse error", true},
		{"that prints too much", "system", "while :; do echo 0123456789; done", "[output truncated]", false},
	} {
		t.Run(tc.description, func(t *testing.T) {
			host := t.TempDir()
			env := &AgentToolContext{Workdir: filepath.Join(host, "work"), AllowedRoots: []string{filepath.Join(host, "allowed")}}
			for _, dir := range []string{"work", "allowed", "system"} {
				require.NoError(t, os.Mkdir(filepath.Join(host, dir), 0o755))
			}
			require.NoError(t, os.WriteFile(filepath.Join(host, "work", "a.txt"), []byte("alpha\nbeta\n"), 0o644))
			bin := filepath.Join(host, tc.dir)
			require.NoError(t, os.WriteFile(filepath.Join(bin, "rg"), []byte("#!/bin/sh\n"+tc.script+"\n"), 0o755))
			t.Setenv("PATH", bin)

			out, isErr := runTool(t, BetaGrepTool(env), mustJSON(t, map[string]any{"pattern": "beta"}))

			require.Equal(t, tc.isErr, isErr, "output=%q", out)
			require.True(t, strings.HasSuffix(out, tc.want), "output=%q", out)
		})
	}
}

func TestGrepRunsNoRipgrepWhenAPermittedDirectoryCannotBeResolved(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in rg is a shell script")
	}
	host := t.TempDir()
	loop := filepath.Join(host, "loop")
	require.NoError(t, os.Symlink("loop", loop))
	require.NoError(t, os.WriteFile(filepath.Join(host, "rg"), []byte("#!/bin/sh\necho from rg\n"), 0o755))
	t.Setenv("PATH", host)

	out, isErr := runTool(t, BetaGrepTool(&AgentToolContext{Workdir: t.TempDir(), AllowedRoots: []string{loop}}), mustJSON(t, map[string]any{"pattern": "beta"}))

	require.False(t, isErr, "output=%q", out)
	require.Equal(t, "no matches", out)
}

func TestGrepKeepsTheEqualsSignsAtTheStartOfAPattern(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in rg is a shell script")
	}
	bin := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(bin, "rg"), []byte("#!/bin/sh\necho \"$@\"\n"), 0o755))
	t.Setenv("PATH", bin)

	out, isErr := runTool(t, BetaGrepTool(&AgentToolContext{Workdir: t.TempDir()}), mustJSON(t, map[string]any{"pattern": "==+ x"}))

	require.False(t, isErr, "output=%q", out)
	require.Contains(t, out, "--regexp=[=]=+ x")
}

func TestGrepBuiltInSearchSniffsAFileBeforeReadingAllOfIt(t *testing.T) {
	f, err := os.Open("/proc/self/pagemap")
	if err != nil {
		t.Skip("needs a readable /proc/self/pagemap")
	}
	require.NoError(t, f.Close())
	t.Setenv("PATH", "")
	out, isErr := runTool(t, BetaGrepTool(&AgentToolContext{Workdir: "/"}), mustJSON(t, map[string]any{"pattern": "needle", "path": "/proc/self/pagemap"}))
	require.False(t, isErr, "output=%q", out)
	require.Equal(t, "no matches", out)
}

// TestGlobMatchDeepDoublestarBacktracking checks that a pattern alternating
// "**" and a literal segment matches a deeply nested path without exponential
// backtracking. Without memoization, ~30 alternating "**"/"x" segments against
// a 30-deep "x/x/.../x" path is ~2^30 recursive calls; with memoization it is
// O(n^2). Bound the wall time so a regression fails fast rather than hanging
// the suite.
func TestGlobMatchDeepDoublestarBacktracking(t *testing.T) {
	const depth = 30
	patSegs := make([]string, 0, depth*2)
	nameSegs := make([]string, 0, depth)
	for i := 0; i < depth; i++ {
		patSegs = append(patSegs, "**", "x")
		nameSegs = append(nameSegs, "x")
	}
	pat := strings.Join(patSegs, "/")
	name := strings.Join(nameSegs, "/")

	start := time.Now()
	require.True(t, globMatch(pat, name), "pattern %q should match %q", pat, name)
	// A non-match (one extra trailing literal that the path lacks) is the
	// worst case for a backtracking matcher: it explores every failed branch.
	require.False(t, globMatch(pat+"/y", name))
	elapsed := time.Since(start)
	require.Less(t, elapsed, 5*time.Second,
		"globMatch took %v for a %d-deep ** pattern; backtracking is unbounded", elapsed, depth)
}
