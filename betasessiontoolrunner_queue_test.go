package anthropic

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestResultQueueReleasesConsumedCalls(t *testing.T) {
	var q resultQueue
	calls := []DispatchedToolCall{
		{ToolUseID: "first"},
		{ToolUseID: "second", Custom: true},
	}
	for i, call := range calls {
		calls[i] = call.withResult(textOnlyResult(call.ToolUseID), false)
		q.push(calls[i])
	}
	slots := q.calls
	for i, want := range calls {
		call, ok := q.pop()
		require.True(t, ok)
		require.Equal(t, want, call)
		require.Zero(t, slots[i])
	}
}
