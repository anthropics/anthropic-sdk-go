// Package agenttoolset provides Node-equivalent local executors for the
// `agent_toolset_20260401` tool set — `bash`, `read`, `write`, `edit`, `glob`,
// `grep` — plus the workdir/skills [AgentToolContext] and the skill-download
// helpers ([AgentToolContext.SetupSkillsFromSession], and the deprecated
// [AgentToolContext.SetupSkills] for a caller holding only a session id).
//
// This mirrors the SDK's other first-class tool modules: it is the explicit
// entry point for these implementations. Importing it pulls in os/exec,
// archive handling, etc., so it is kept separate from the rest of the SDK — depending
// on it is opt-in.
//
// The result of [BetaAgentToolset20260401] is a plain []anthropic.BetaTool; hand it to
// any tool runner — client.Beta.Messages.NewToolRunner(tools, …) for the
// Messages API, or client.Beta.Sessions.Events.NewToolRunner(…) for a
// managed-agents session:
//
//	import "github.com/anthropics/anthropic-sdk-go/v2/tools/agenttoolset"
//
//	env := &agenttoolset.AgentToolContext{Workdir: "/work"}
//	tools := agenttoolset.BetaAgentToolset20260401(env)
//
// Trust model — two tiers:
//
//   - The file tools ([BetaReadTool], [BetaWriteTool], [BetaEditTool],
//     [BetaGlobTool], [BetaGrepTool]) confine to Workdir plus any
//     AllowedRoots. They follow a relative symlink that stays inside its
//     directory, and refuse any other. read and grep also reach the files in
//     which bash saves long output.
//   - [BetaBashTool] runs an unrestricted /bin/bash and cannot be confined. Run
//     it — and, for defense in depth, the whole toolset — inside a sandbox the
//     host controls (e.g. a self-hosted environment runner).
package agenttoolset

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	anthropic "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/securefs"
)

// AgentToolContext carries per-session configuration the agent_toolset_20260401
// executors need.
//
// See the package-level trust model: the file tools resolve paths against
// Workdir and reject anything outside Workdir and AllowedRoots (symlinks
// resolved); [BetaBashTool] runs an unrestricted /bin/bash regardless.
type AgentToolContext struct {
	// Workdir is the base directory for resolving relative tool paths.
	Workdir string
	// Deprecated: no longer supported and slated for removal. The file tools are
	// always confined to Workdir plus AllowedRoots, so a true value is not
	// reinterpreted: every call to a tool built from this context fails with
	// ErrUnrestrictedPathsUnsupported instead. List extra directories the file
	// tools may reach in AllowedRoots.
	UnrestrictedPaths bool
	// AllowedRoots are directories outside Workdir the file tools may also
	// reach; the environment worker sets this to the session's memory-store
	// folders outside Workdir. Entries are resolved (symlinks followed) on every call, so an
	// entry reaches whatever it points at when the tool runs; empty entries are
	// ignored and relative entries resolve against the process working
	// directory, like Workdir. Does not constrain [BetaBashTool].
	AllowedRoots []string

	// MaxFileBytes caps the size of a file the read and edit tools will load
	// into memory: it applies to a whole-file read and to edit, which both read
	// the whole file. A read with view_range on a larger file streams it and
	// applies the cap to the selected lines instead. A replace_all edit of two
	// or more matches is also refused when its result would exceed the cap.
	// Zero (the default) uses the built-in caps of 110,000 bytes for read and
	// 256 KiB for edit; a positive value sets a custom cap for both; a negative
	// value disables the size cap entirely. Disabling it reintroduces the OOM
	// risk on a model-controlled path, so set it negative only when the sandbox
	// can absorb arbitrarily large files. The non-regular-file (FIFO/device)
	// guard always applies regardless of this value. The built-in caps do not
	// apply to the images and PDFs that read returns. A positive value does.
	MaxFileBytes int64

	// MaxImageBase64Bytes caps the base64 size of an image returned by read.
	// Zero uses the 5 MiB default. A negative value disables the cap. A
	// positive MaxFileBytes still applies.
	MaxImageBase64Bytes int64

	// MaxPDFBytes caps the raw size of a PDF returned by read. Zero uses the
	// 20 MiB default. A negative value disables the cap. A positive
	// MaxFileBytes still applies.
	MaxPDFBytes int64

	// Env sets the bash subprocess environment. When non-nil it fully replaces
	// the inherited environment with exactly these entries; when nil the
	// subprocess inherits the runner's environment with ANTHROPIC_* credentials
	// removed. Either way, the empty and relative entries of PATH and of the
	// loader's variables, such as LD_LIBRARY_PATH, are left out.
	//
	// ANTHROPIC_* entries of Env are kept, so a tool whose script calls the
	// Anthropic API can deliberately pass routing or config vars such as
	// ANTHROPIC_BASE_URL. For that same reason, do not build Env by copying
	// os.Environ() and adding a few entries — that leaks the runner's own
	// ANTHROPIC_* credentials into a model-driven shell. Populate Env with only
	// the variables the tools need.
	Env map[string]string

	// ReadOnlyRoots are directories the write and edit tools refuse to
	// modify, resolved on every call like AllowedRoots. The environment worker
	// sets this to the roots of read-only memory stores so the agent sees the
	// error at write time instead of the change silently never syncing; the
	// mechanism is generic to any directory. Does not constrain [BetaBashTool].
	ReadOnlyRoots []string

	// downloadedSkills are the per-skill directories
	// [AgentToolContext.SetupSkillsFromSession] created under {Workdir}/skills;
	// [AgentToolContext.Cleanup] removes exactly these and nothing else.
	downloadedSkills []downloadedSkill
}

// BetaAgentToolset20260401 returns the six built-in agent_toolset_20260401
// implementations bound to env, in the anthropic.BetaTool shape the SDK's tool
// runners accept. The slice is owned by the caller; filter or append before
// passing to a runner.
//
// [BetaBashTool] keeps a persistent shell open until its Close is called;
// [CloseAll] releases every tool in the slice that implements io.Closer.
// Every tool call fails with [ErrUnrestrictedPathsUnsupported] while the
// deprecated env.UnrestrictedPaths is set.
func BetaAgentToolset20260401(env *AgentToolContext) []anthropic.BetaTool {
	return []anthropic.BetaTool{
		BetaBashTool(env),
		BetaReadTool(env),
		BetaWriteTool(env),
		BetaEditTool(env),
		BetaGlobTool(env),
		BetaGrepTool(env),
	}
}

// ErrUnrestrictedPathsUnsupported is what every tool call returns, and the
// environment worker's Run/HandleItem wrap, when the deprecated
// UnrestrictedPaths option is set.
var ErrUnrestrictedPathsUnsupported = errors.New(
	"agenttoolset: UnrestrictedPaths is no longer supported; remove it and list any extra directories the file tools may reach in AllowedRoots")

func rejectUnrestrictedPaths(env *AgentToolContext) error {
	if env.UnrestrictedPaths {
		return ErrUnrestrictedPathsUnsupported
	}
	return nil
}

// CloseAll releases resources held by any tools that implement io.Closer. Each
// Close runs under its own recover so one panicking tool cannot skip cleanup
// for the rest of the slice. Errors and panics are swallowed — callers wanting
// visibility should close tools themselves and inspect the return values.
func CloseAll(ts []anthropic.BetaTool) {
	for _, t := range ts {
		func(t anthropic.BetaTool) {
			defer func() { _ = recover() }()
			if c, ok := t.(io.Closer); ok {
				_ = c.Close()
			}
		}(t)
	}
}

// ToolError is a tool's error result — a refused path, a missing argument,
// a failed command — carrying the text the model sees with is_error set.
type ToolError struct {
	// Content is the error-result text shown to the model.
	Content string
}

func (e *ToolError) Error() string { return e.Content }

// funcTool adapts a plain function into an anthropic.BetaTool. Used for
// stateless tools that only need the shared AgentToolContext.
type funcTool struct {
	name        string
	description string
	schema      anthropic.BetaToolInputSchemaParam
	env         *AgentToolContext
	run         func(ctx context.Context, input json.RawMessage, env *AgentToolContext) ([]anthropic.BetaToolResultBlockParamContentUnion, error)
}

func (t *funcTool) Name() string                                    { return t.name }
func (t *funcTool) Description() string                             { return t.description }
func (t *funcTool) InputSchema() anthropic.BetaToolInputSchemaParam { return t.schema }
func (t *funcTool) Execute(ctx context.Context, input json.RawMessage) ([]anthropic.BetaToolResultBlockParamContentUnion, error) {
	if err := rejectUnrestrictedPaths(t.env); err != nil {
		return nil, err
	}
	return t.run(ctx, input, t.env)
}

// textTool adapts a function that only returns text into a funcTool.run.
func textTool(run func(ctx context.Context, input json.RawMessage, env *AgentToolContext) (string, bool)) func(context.Context, json.RawMessage, *AgentToolContext) ([]anthropic.BetaToolResultBlockParamContentUnion, error) {
	return func(ctx context.Context, input json.RawMessage, env *AgentToolContext) ([]anthropic.BetaToolResultBlockParamContentUnion, error) {
		return textOrError(run(ctx, input, env))
	}
}

// textOrError turns a soft tool failure (the (string, true) return) into a
// *[ToolError] so the surrounding tool runner surfaces it to the model as an
// error result.
func textOrError(content string, isErr bool) ([]anthropic.BetaToolResultBlockParamContentUnion, error) {
	if isErr {
		return nil, &ToolError{Content: content}
	}
	return textResult(content), nil
}

// textResult wraps a plain string as a single text tool-result block.
func textResult(s string) []anthropic.BetaToolResultBlockParamContentUnion {
	return []anthropic.BetaToolResultBlockParamContentUnion{{OfText: &anthropic.BetaTextBlockParam{Text: s}}}
}

func objectSchema(properties map[string]any, required ...string) anthropic.BetaToolInputSchemaParam {
	return anthropic.BetaToolInputSchemaParam{Properties: properties, Required: required}
}

func prop(typ, description string) map[string]any {
	return map[string]any{"type": typ, "description": description}
}

func errorf(format string, a ...any) (string, bool) {
	return fmt.Sprintf(format, a...), true
}

func toolErrorf(format string, a ...any) error {
	return &ToolError{Content: fmt.Sprintf(format, a...)}
}

// locate gives the permitted directory that p is in, and the way from there.
func locate(env *AgentToolContext, p string) (*securefs.Root, string, error) {
	dirs, err := permittedDirs(env)
	if err != nil {
		return nil, "", err
	}
	return securefs.Locate(dirs, p, securefs.KeepPermissions)
}

// locateReadable also finds the output that this context's bash tool saved.
func locateReadable(env *AgentToolContext, p string) (*securefs.Root, string, error) {
	for _, dir := range savedOutputDirsOf(env) {
		real, err := realPath(env, p)
		if err != nil {
			return nil, "", err
		}
		sep := string(filepath.Separator)
		if strings.HasPrefix(real+sep, dir+sep) {
			return locate(&AgentToolContext{Workdir: dir}, real)
		}
	}
	return locate(env, p)
}

func realPath(env *AgentToolContext, p string) (string, error) {
	if !filepath.IsAbs(p) {
		p = filepath.Join(env.Workdir, p)
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	places, err := securefs.ResolveTrusted(abs)
	if err != nil {
		return "", err
	}
	return places[0], nil
}

// permittedDirs are the directories that the file tools reach.
func permittedDirs(env *AgentToolContext) ([]securefs.TrustedPath, error) {
	dirs := []string{env.Workdir}
	for _, dir := range env.AllowedRoots {
		if dir != "" {
			dirs = append(dirs, dir)
		}
	}
	return trusted(dirs)
}

func trusted(dirs []string) (paths []securefs.TrustedPath, err error) {
	for _, dir := range dirs {
		path, err := securefs.Trust(dir)
		if err != nil {
			return nil, err
		}
		paths = append(paths, path)
	}
	return paths, nil
}
