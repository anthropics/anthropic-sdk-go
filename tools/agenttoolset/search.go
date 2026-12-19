package agenttoolset

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	anthropic "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/securefs"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/secureprocess"
)

const (
	globResultLimit  = 200
	grepOutputLimit  = 100 * 1024
	grepMaxFileBytes = 8 * 1024 * 1024
	grepTimeout      = 60 * time.Second
	walkMaxEntries   = 50_000
	walkMaxDepth     = 128 // Walk refuses to go deeper
)

const truncationNotice = "[output truncated]"

// BetaGlobTool returns an anthropic.BetaTool that globs under env.Workdir or
// an allowed root.
func BetaGlobTool(env *AgentToolContext) anthropic.BetaTool {
	return &funcTool{
		name:        "glob",
		description: "List paths matching a glob pattern (e.g. **/*.go), newest first.",
		schema: objectSchema(map[string]any{
			"pattern": prop("string", "Glob pattern, e.g. **/*.go (** matches any depth)."),
			"path":    prop("string", "Directory to search in. Defaults to the workdir."),
		}, "pattern"),
		env: env,
		run: textTool(execGlob),
	}
}

// BetaGrepTool returns an anthropic.BetaTool that searches file contents under
// env.Workdir or an allowed root. It searches with the first rg on PATH whose
// real path is outside env.Workdir and the allowed roots, or with a built-in
// search when there is none. rg runs for at most 60 seconds, and of the
// variables of the process it gets only the locale, TZ and TMPDIR.
func BetaGrepTool(env *AgentToolContext) anthropic.BetaTool {
	return &funcTool{
		name:        "grep",
		description: "Search file contents for a regex. Uses ripgrep if available, otherwise a built-in walker.",
		schema: objectSchema(map[string]any{
			"pattern": prop("string", "Regular expression to search for."),
			"path":    prop("string", "Directory to search in. Defaults to the workdir."),
		}, "pattern"),
		env: env,
		run: textTool(execGrep),
	}
}

func execGlob(_ context.Context, raw json.RawMessage, env *AgentToolContext) (string, bool) {
	var in anthropic.BetaManagedAgentsAgentToolset20260401GlobInput
	if err := json.Unmarshal(raw, &in); err != nil {
		return errorf("invalid glob input: %v", err)
	}
	if in.Pattern == "" {
		return errorf("glob: pattern is required")
	}

	if filepath.IsAbs(in.Pattern) {
		return errorf("glob: absolute pattern not permitted; pass a relative pattern (and optionally path)")
	}
	if hasParentDirSegment(in.Pattern) {
		return errorf("glob: pattern %q must not contain a %q segment", in.Pattern, "..")
	}
	root, rel, err := locate(env, cmp.Or(in.Path, "."))
	if err != nil {
		return errorf("glob: %v", err)
	}
	host, err := root.PathForSubprocess(rel)
	if err != nil {
		return errorf("glob: %v", err)
	}

	type entry struct {
		path  string
		mtime int64
	}
	var entries []entry
	visited := 0
	err = root.Walk(rel, securefs.SkipUnlistable, securefs.NoLimit(), securefs.AtMost(walkMaxDepth), func(e securefs.Entry) error {
		if visited++; visited > walkMaxEntries {
			return fs.SkipAll
		}
		name := strings.TrimPrefix(e.Path[len(rel):], "/")
		if globMatch(in.Pattern, name) {
			entries = append(entries, entry{path: filepath.Join(host.Value(), name), mtime: e.MtimeNs})
		}
		return nil
	})
	if err != nil {
		return errorf("glob: %v", err)
	}
	if len(entries) == 0 {
		return "no matches", false
	}

	sort.Slice(entries, func(i, j int) bool { return entries[i].mtime > entries[j].mtime })
	if len(entries) > globResultLimit {
		entries = entries[:globResultLimit]
	}
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.path
	}
	return strings.Join(out, "\n"), false
}

// hasParentDirSegment reports whether pattern contains a ".." path segment,
// which could escape the workdir when a pattern is matched against the
// filesystem.
func hasParentDirSegment(pattern string) bool {
	for _, seg := range strings.Split(filepath.ToSlash(pattern), "/") {
		if seg == ".." {
			return true
		}
	}
	return false
}

// globMatch reports whether rel — a slash-separated path relative to the search
// root — matches pattern. A "**" segment matches any number of path segments
// (including none); every other segment is matched against a single path
// segment with [filepath.Match] semantics (* ? [..]). This is the small subset
// of doublestar behaviour the glob tool actually documents, implemented with
// the standard library so the SDK carries no third-party glob dependency.
func globMatch(pattern, rel string) bool {
	return matchGlobSegments(strings.Split(pattern, "/"), strings.Split(rel, "/"))
}

// matchGlobSegments matches pat against name, treating "**" as zero or more
// path segments; memoized to avoid exponential backtracking.
func matchGlobSegments(pat, name []string) bool {
	return matchGlobSegmentsMemo(pat, name, make(map[[2]int]bool))
}

func matchGlobSegmentsMemo(pat, name []string, memo map[[2]int]bool) bool {
	key := [2]int{len(pat), len(name)}
	if v, ok := memo[key]; ok {
		return v
	}
	res := func() bool {
		for len(pat) > 0 {
			if pat[0] == "**" {
				// Collapse consecutive "**" segments — they are equivalent.
				for len(pat) > 0 && pat[0] == "**" {
					pat = pat[1:]
				}
				if len(pat) == 0 {
					return true // trailing "**" matches whatever remains
				}
				// Try matching the rest of the pattern at every suffix of name.
				for i := 0; i <= len(name); i++ {
					if matchGlobSegmentsMemo(pat, name[i:], memo) {
						return true
					}
				}
				return false
			}
			if len(name) == 0 {
				return false
			}
			ok, err := filepath.Match(pat[0], name[0])
			if err != nil || !ok {
				return false
			}
			pat, name = pat[1:], name[1:]
		}
		return len(name) == 0
	}()
	memo[key] = res
	return res
}

func execGrep(ctx context.Context, raw json.RawMessage, env *AgentToolContext) (string, bool) {
	var in anthropic.BetaManagedAgentsAgentToolset20260401GrepInput
	if err := json.Unmarshal(raw, &in); err != nil {
		return errorf("invalid grep input: %v", err)
	}
	if in.Pattern == "" {
		return errorf("grep: pattern is required")
	}
	root, rel, err := locateReadable(env, cmp.Or(in.Path, "."))
	if err != nil {
		return errorf("grep: %v", err)
	}
	host, err := root.PathForSubprocess(rel)
	if err != nil {
		return errorf("grep: %v", err)
	}

	writable, err := permittedDirs(env)
	if err != nil {
		return errorf("grep: %v", err)
	}
	rg, found, err := secureprocess.ProgramsNotInside(writable).Find("rg")
	if err == nil && found {
		if content, isErr, ran := runRipgrep(ctx, rg, in.Pattern, host); ran {
			return content, isErr
		}
	}
	return runWalkGrep(in.Pattern, root, rel, host.Value())
}

// ran is false if rg is a script that cannot find its program, such as a version manager's.
func runRipgrep(ctx context.Context, rg secureprocess.Program, pattern string, path securefs.SubprocessPath) (content string, isErr, ran bool) {
	// rg 13 and older drop every "=" at the start of the pattern.
	if rest, ok := strings.CutPrefix(pattern, "="); ok {
		pattern = "[=]" + rest
	}
	args := secureprocess.Args{}.Literal("--no-config -n --no-heading --max-filesize 8M").
		Option("--regexp=", pattern).Literal("--").SubprocessPath(path)
	cwd, err := securefs.Trust("/")
	if err != nil {
		return "", false, false
	}
	const matches, noMatches, notFound = "matches", "no matches", "not found"
	exits := map[int]string{0: matches, 1: noMatches, 126: notFound, 127: notFound}
	result, err := secureprocess.Run(ctx, rg, args, cwd, grepTimeout, grepOutputLimit, exits)
	var failure *secureprocess.Error
	if errors.As(err, &failure) {
		return strings.TrimRight(fmt.Sprintf("grep: %v\n%s%s", err, failure.Stderr, failure.Output), "\n"), true, true
	}
	switch result.Exit {
	case secureprocess.Truncated:
		return result.Head + "\n" + truncationNotice, false, true
	case matches:
		return result.Stdout, false, true
	}
	return result.Exit, false, result.Exit == noMatches
}

func runWalkGrep(pattern string, root *securefs.Root, rel, host string) (string, bool) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return errorf("grep: invalid regex: %v", err)
	}
	var hits []string
	budget := grepOutputLimit
	push := func(line string) bool {
		budget -= len(line) + 1
		if budget < 0 {
			hits = append(hits, truncationNotice)
			return false
		}
		hits = append(hits, line)
		return true
	}
	seen := 0
	search := func(e securefs.Entry) error {
		if name := path.Base(e.Path); e.Kind == securefs.KindDir && (name == ".git" || name == "node_modules") {
			return fs.SkipDir
		}
		if e.Kind != securefs.KindFile {
			return nil
		}
		if seen++; seen > walkMaxEntries {
			return fs.SkipAll
		}
		_, err := root.ReadStream(e.Path, func(file securefs.File) error {
			// Sniffed before the rest is read: a file under /proc reports a size of 0.
			if head, _ := readHead(file); bytes.IndexByte(head, 0) >= 0 {
				return nil
			}
			data, size, err := readAtMost(file, grepMaxFileBytes)
			if err != nil || size > grepMaxFileBytes {
				return err
			}
			for i, line := range strings.Split(string(data), "\n") {
				if re.MatchString(line) && !push(fmt.Sprintf("%s:%d:%s", filepath.Join(host, e.Path[len(rel):]), i+1, line)) {
					return fs.SkipAll
				}
			}
			return nil
		})
		if err == fs.SkipAll {
			return err
		}
		return nil // a file that cannot be read is passed over
	}
	stat, _, err := root.Stat(rel)
	if err == nil && stat.Kind == securefs.KindFile {
		_ = search(securefs.Entry{Path: rel, Stat: stat})
	} else if err == nil {
		err = root.Walk(rel, securefs.SkipUnlistable, securefs.NoLimit(), securefs.AtMost(walkMaxDepth), search)
	}
	if err != nil {
		return errorf("grep: %v", err)
	}
	if len(hits) == 0 {
		return "no matches", false
	}
	return strings.Join(hits, "\n"), false
}
