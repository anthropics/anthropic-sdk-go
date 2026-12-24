package agenttoolset

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	anthropic "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/stretchr/testify/require"
)

func TestFileToolsRefuseAPathThatLeadsOutOfTheWorkdir(t *testing.T) {
	env := &AgentToolContext{Workdir: t.TempDir()}
	require.NoError(t, os.Symlink("..", filepath.Join(env.Workdir, "link")))
	for _, call := range []struct {
		tool  anthropic.BetaTool
		input map[string]any
	}{
		{BetaReadTool(env), map[string]any{"file_path": "link/x"}},
		{BetaWriteTool(env), map[string]any{"file_path": "link/x", "content": "x"}},
		{BetaEditTool(env), map[string]any{"file_path": "link/x", "old_string": "a", "new_string": "b"}},
		{BetaGlobTool(env), map[string]any{"pattern": "*", "path": "link/x"}},
		{BetaGrepTool(env), map[string]any{"pattern": "a", "path": "link/x"}},
	} {
		t.Run(call.tool.Name(), func(t *testing.T) {
			out, isErr := runTool(t, call.tool, mustJSON(t, call.input))
			require.True(t, isErr)
			require.Equal(t, call.tool.Name()+`: path leads outside the root: "link/x"`, out)
		})
	}
}

func TestAnEmptyAllowedRootGrantsNothing(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.WriteFile("x", []byte("secret"), 0o644))
	cwd, err := os.Getwd()
	require.NoError(t, err)

	out, isErr := runTool(t, BetaReadTool(&AgentToolContext{Workdir: t.TempDir(), AllowedRoots: []string{""}}),
		mustJSON(t, map[string]any{"file_path": filepath.Join(cwd, "x")}))

	require.True(t, isErr)
	require.Contains(t, out, "leads outside the root")
}

// Every tool built from a context still carrying the deprecated flag refuses
// to run, so the misconfiguration surfaces on the first call rather than as a
// silently different confinement policy.
func TestToolsRefuseToRunWithUnrestrictedPaths(t *testing.T) {
	env := &AgentToolContext{Workdir: t.TempDir(), UnrestrictedPaths: true}
	tools := BetaAgentToolset20260401(env)
	t.Cleanup(func() { CloseAll(tools) })
	require.Len(t, tools, 6)
	for _, tool := range tools {
		t.Run(tool.Name(), func(t *testing.T) {
			_, err := tool.Execute(context.Background(), json.RawMessage(`{}`))
			require.ErrorIs(t, err, ErrUnrestrictedPathsUnsupported)
			var toolErr *ToolError
			require.False(t, errors.As(err, &toolErr), "a configuration error, not a tool refusal shown to the model as its own mistake")
		})
	}
}

func TestBetaAgentToolset(t *testing.T) {
	ts := BetaAgentToolset20260401(&AgentToolContext{Workdir: t.TempDir()})
	defer CloseAll(ts)
	got := map[string]bool{}
	for _, tool := range ts {
		got[tool.Name()] = true
		require.NotEmpty(t, tool.Description(), "tool %q must have a description", tool.Name())
	}
	for _, name := range []string{"bash", "read", "write", "edit", "glob", "grep"} {
		require.True(t, got[name], "agent_toolset_20260401 tool %q must be returned by BetaAgentToolset20260401", name)
	}
}

// closerTool is a BetaTool whose Close behaviour is controlled by onClose. Used
// to verify CloseAll's per-tool isolation.
type closerTool struct {
	name    string
	onClose func() error
	closed  bool
}

func (c *closerTool) Name() string        { return c.name }
func (c *closerTool) Description() string { return c.name }
func (c *closerTool) InputSchema() anthropic.BetaToolInputSchemaParam {
	return anthropic.BetaToolInputSchemaParam{Properties: map[string]any{}}
}
func (c *closerTool) Execute(context.Context, json.RawMessage) ([]anthropic.BetaToolResultBlockParamContentUnion, error) {
	return nil, nil
}
func (c *closerTool) Close() error {
	c.closed = true
	if c.onClose != nil {
		return c.onClose()
	}
	return nil
}

func TestCloseAllIsolatesPanicsAndErrors(t *testing.T) {
	good := &closerTool{name: "good"}
	panicker := &closerTool{name: "panicker", onClose: func() error {
		panic("simulated tool close panic")
	}}
	errored := &closerTool{name: "errored", onClose: func() error {
		return errors.New("simulated tool close error")
	}}

	// Order chosen so the panicking tool sits between two well-behaved ones:
	// this verifies CloseAll doesn't short-circuit on either side.
	CloseAll([]anthropic.BetaTool{good, panicker, errored})

	require.True(t, good.closed,
		"tool before the panicker must still see Close")
	require.True(t, errored.closed,
		"tool after the panicker must still see Close — per-tool recover keeps the loop running")
}

// A tool-input refusal is matchable by name, not only by its wording.
func TestToolRefusalIsAToolError(t *testing.T) {
	env := &AgentToolContext{Workdir: t.TempDir()}
	tools := []anthropic.BetaTool{BetaReadTool(env), BetaBashTool(env)}
	defer CloseAll(tools)

	tests := []struct {
		description string
		tool        anthropic.BetaTool
		input       map[string]any
		wantContent string
	}{
		{
			description: "a file path that escapes the workdir is refused as a *ToolError",
			tool:        tools[0],
			input:       map[string]any{"file_path": "../outside.txt"},
			wantContent: `read: path leads outside the root: "../outside.txt"`,
		},
		{
			description: "a missing required argument is refused as a *ToolError",
			tool:        tools[1],
			input:       map[string]any{},
			wantContent: "bash: command is required",
		},
	}

	for _, tc := range tests {
		t.Run(tc.description, func(t *testing.T) {
			_, err := tc.tool.Execute(context.Background(), mustJSON(t, tc.input))
			var toolErr *ToolError
			require.ErrorAs(t, err, &toolErr)
			require.Equal(t, tc.wantContent, toolErr.Content)
			require.EqualError(t, err, tc.wantContent, "the typed error keeps the exact message")
		})
	}
}
