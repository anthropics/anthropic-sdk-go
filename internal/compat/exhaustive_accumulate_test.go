package compat

import (
	"reflect"
	"sort"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

// TestAccumulateExhaustive fails when the generated code gains a variant
// that Accumulate does not handle, so no new variant is dropped silently. On
// failure, handle the named variant in Accumulate, then add it to the list.
func TestAccumulateExhaustive(t *testing.T) {
	deltas := []string{
		"citations_delta", "input_json_delta", "signature_delta",
		"text_delta", "thinking_delta",
	}
	for _, tt := range []struct {
		name    string
		union   any
		handled []string
	}{
		{"deltas", anthropic.RawContentBlockDeltaUnion{}, deltas},
		{"beta deltas", anthropic.BetaRawContentBlockDeltaUnion{}, append([]string{"compaction_delta"}, deltas...)},
		{"beta incomplete content", anthropic.BetaIncompleteContentBlockUnion{}, []string{
			"incomplete_mcp_tool_use", "incomplete_server_tool_use", "incomplete_text",
			"incomplete_thinking", "incomplete_tool_use",
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			generated := variants(t, tt.union)
			if extra := diff(generated, tt.handled); len(extra) > 0 {
				t.Errorf("new %s variants %q: handle them in Accumulate, then list them here", tt.name, extra)
			}
			if stale := diff(tt.handled, generated); len(stale) > 0 {
				t.Errorf("listed %s variants no longer generated %q: remove them", tt.name, stale)
			}
		})
	}
}

func TestAutoResumeIterationsExhaustive(t *testing.T) {
	handled := []string{"advisor_message", "compaction", "fallback_message", "message"}
	if extra := diff(variants(t, anthropic.BetaIterationsUsageItemUnion{}), handled); len(extra) > 0 {
		t.Errorf("new iteration variants %q: handle them in betaresumption's resumedTurn.Join, then list them here", extra)
	}
}

// variants lists the wire discriminant of every variant of a union.
func variants(t *testing.T, union any) []string {
	t.Helper()
	var out []string
	for _, v := range unionVariants(reflect.TypeOf(union)) {
		out = append(out, wireType(t, v))
	}
	return out
}

// diff returns the members of a that b lacks, sorted.
func diff(a, b []string) []string {
	lacks := map[string]bool{}
	for _, s := range b {
		lacks[s] = true
	}
	var out []string
	for _, s := range a {
		if !lacks[s] {
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

// TestAccumulateDeltaFieldsExhaustive fails when a message_delta type gains a
// field that Accumulate does not merge into the message. Every value the final
// message_delta carries has to reach the accumulated Message: an ignored one
// leaves the streamed Message differing from the non-streaming one. On failure,
// merge the named field in Accumulate, then add it to the list below.
func TestAccumulateDeltaFieldsExhaustive(t *testing.T) {
	usage := []string{
		"CacheCreationInputTokens", "CacheReadInputTokens", "InputTokens",
		"OutputTokens", "OutputTokensDetails", "ServerToolUse",
	}
	delta := []string{"Container", "StopDetails", "StopReason", "StopSequence"}
	event := []string{"Delta", "Type", "Usage"}
	for _, tt := range []struct {
		name    string
		value   any
		handled []string
	}{
		{"delta usage", anthropic.MessageDeltaUsage{}, usage},
		{"beta delta usage", anthropic.BetaMessageDeltaUsage{}, append([]string{"FallbackCredit", "Iterations"}, usage...)},
		{"delta", anthropic.MessageDeltaEventDelta{}, delta},
		{"beta delta", anthropic.BetaRawMessageDeltaEventDelta{}, delta},
		{"delta event", anthropic.MessageDeltaEvent{}, event},
		{"beta delta event", anthropic.BetaRawMessageDeltaEvent{}, append([]string{"ContextManagement", "InputTransformations"}, event...)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			generated := fields(tt.value)
			if extra := diff(generated, tt.handled); len(extra) > 0 {
				t.Errorf("new %s fields %q: merge them in Accumulate, then list them here", tt.name, extra)
			}
			if stale := diff(tt.handled, generated); len(stale) > 0 {
				t.Errorf("listed %s fields no longer generated %q: remove them", tt.name, stale)
			}
		})
	}
}

func TestThreadResumeFieldsExhaustive(t *testing.T) {
	handled := []string{
		"Betas", "BillingPolicy", "CacheControl", "Compaction", "Container", "ContextManagement", "Diagnostics", "FallbackCreditToken",
		"Fallbacks", "InferenceGeo", "MaxTokens", "MCPServers", "Messages", "Metadata", "Model", "Resumption", "ServerTimeoutMinutes",
		"ServiceTier", "Speed", "StopSequences", "System", "Thinking", "ToolChoice", "Tools", "UserProfileID", "WorkspaceID",
	}
	if extra := diff(fields(anthropic.BetaMessageThreadSendParams{}), handled); len(extra) > 0 {
		t.Errorf("new send fields %q: clear any that a resume must not send again in carriedOverrides, then list them here", extra)
	}
}

// fields lists the exported fields of a struct, minus the JSON metadata one.
func fields(value any) []string {
	typ := reflect.TypeOf(value)
	var out []string
	for i := range typ.NumField() {
		field := typ.Field(i)
		if !field.IsExported() || field.Name == "JSON" {
			continue
		}
		out = append(out, field.Name)
	}
	return out
}
