package anthropic

import (
	"encoding/json"
	"fmt"
	"testing"
)

func decodeEvent[E any](t *testing.T, raw string) E {
	t.Helper()
	var ev E
	if err := json.Unmarshal([]byte(raw), &ev); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return ev
}

func sseEvent(t *testing.T, raw string) BetaManagedAgentsStreamSessionEventsUnion {
	t.Helper()
	return decodeEvent[BetaManagedAgentsStreamSessionEventsUnion](t, raw)
}

func eventStart(t *testing.T, eventID string) BetaManagedAgentsStreamSessionEventsUnion {
	return sseEvent(t, fmt.Sprintf(`{"type":"event_start","event":{"type":"agent.message","id":%q}}`, eventID))
}

func eventDelta(t *testing.T, eventID, text string, index int) BetaManagedAgentsStreamSessionEventsUnion {
	return sseEvent(t, fmt.Sprintf(`{"type":"event_delta","event_id":%q,"delta":{"type":"content_delta","index":%d,"content":{"type":"text","text":%q}}}`, eventID, index, text))
}

func feed(acc *BetaManagedAgentsEventAccumulator, evs ...BetaManagedAgentsStreamSessionEventsUnion) {
	for _, ev := range evs {
		acc.Accumulate(ev)
	}
}

func TestBetaManagedAgentsEventAccumulator_StartOpensEmptyPreview(t *testing.T) {
	var acc BetaManagedAgentsEventAccumulator
	feed(&acc, eventStart(t, "evt_1"))
	msg, ok := acc.AgentMessages["evt_1"]
	if !ok {
		t.Fatal("expected preview")
	}
	if msg.ID != "evt_1" || msg.Type != "agent.message" || len(msg.Content) != 0 {
		t.Fatalf("unexpected seed: %+v", msg)
	}
}

func TestBetaManagedAgentsEventAccumulator_StartIgnoresNonAgentMessage(t *testing.T) {
	var acc BetaManagedAgentsEventAccumulator
	feed(&acc, sseEvent(t, `{"type":"event_start","event":{"type":"agent.thinking","id":"evt_1"}}`))
	if _, ok := acc.AgentMessages["evt_1"]; ok {
		t.Fatal("expected no preview for agent.thinking start")
	}
}

func TestBetaManagedAgentsEventAccumulator_DeltaForIgnoredPreviewIsNoOp(t *testing.T) {
	var acc BetaManagedAgentsEventAccumulator
	feed(&acc,
		sseEvent(t, `{"type":"event_start","event":{"type":"agent.thinking","id":"evt_1"}}`),
		eventDelta(t, "evt_1", "x", 0),
	)
	if _, ok := acc.AgentMessages["evt_1"]; ok {
		t.Fatal("expected no preview for ignored type")
	}
}

func TestBetaManagedAgentsEventAccumulator_DeltaAppendsAndInserts(t *testing.T) {
	var acc BetaManagedAgentsEventAccumulator
	feed(&acc,
		eventStart(t, "evt_1"),
		eventDelta(t, "evt_1", "Hel", 0),
		eventDelta(t, "evt_1", "lo", 0),
		eventDelta(t, "evt_1", "World", 1),
	)
	msg := acc.AgentMessages["evt_1"]
	if len(msg.Content) != 2 || msg.Content[0].Text != "Hello" || msg.Content[1].Text != "World" {
		t.Fatalf("unexpected content: %+v", msg.Content)
	}
	if text := acc.AgentMessageText("evt_1"); text != "HelloWorld" {
		t.Fatalf("unexpected joined text: %q", text)
	}
}

func TestBetaManagedAgentsEventAccumulator_OneBlockTextIsNotCopied(t *testing.T) {
	var acc BetaManagedAgentsEventAccumulator
	feed(&acc,
		eventStart(t, "evt_1"),
		eventDelta(t, "evt_1", "Hel", 0),
		eventDelta(t, "evt_1", "lo", 0),
	)
	var text string
	allocs := testing.AllocsPerRun(100, func() { text = acc.AgentMessageText("evt_1") })
	if text != "Hello" || allocs != 0 {
		t.Fatalf("expected %q with no allocation, got %q with %v per call", "Hello", text, allocs)
	}
}

func TestBetaManagedAgentsEventAccumulator_InterleavedDeltasExtendTheirOwnBlock(t *testing.T) {
	var acc BetaManagedAgentsEventAccumulator
	feed(&acc,
		eventStart(t, "evt_1"),
		eventDelta(t, "evt_1", "a", 0),
		eventDelta(t, "evt_1", "b", 0),
		eventDelta(t, "evt_1", "x", 1),
		eventDelta(t, "evt_1", "y", 1),
		eventDelta(t, "evt_1", "c", 0),
	)
	msg := acc.AgentMessages["evt_1"]
	if len(msg.Content) != 2 || msg.Content[0].Text != "abc" || msg.Content[1].Text != "xy" {
		t.Fatalf("unexpected content: %+v", msg.Content)
	}
}

func TestBetaManagedAgentsEventAccumulator_DeltaDefaultsIndexZero(t *testing.T) {
	var acc BetaManagedAgentsEventAccumulator
	feed(&acc,
		eventStart(t, "evt_1"),
		sseEvent(t, `{"type":"event_delta","event_id":"evt_1","delta":{"type":"content_delta","content":{"type":"text","text":"a"}}}`),
		sseEvent(t, `{"type":"event_delta","event_id":"evt_1","delta":{"type":"content_delta","content":{"type":"text","text":"b"}}}`),
	)
	if text := acc.AgentMessageText("evt_1"); text != "ab" {
		t.Fatalf("unexpected joined text: %q", text)
	}
}

func TestBetaManagedAgentsEventAccumulator_DeltaSeedsTheUnionVariant(t *testing.T) {
	var acc BetaManagedAgentsEventAccumulator
	feed(&acc,
		eventStart(t, "evt_1"),
		eventDelta(t, "evt_1", "Hel", 0),
	)
	block := acc.AgentMessages["evt_1"].Content[0]
	if _, ok := block.AsAny().(BetaManagedAgentsTextBlock); !ok {
		t.Fatalf("expected preview block to report the text variant, got %T", block.AsAny())
	}
}

func TestBetaManagedAgentsEventAccumulator_ContentlessDeltaKeepsIndexAlignment(t *testing.T) {
	// Deltas address entries by index, so a fragment carrying no content still
	// has to occupy its slot or every later fragment falls out of range.
	var acc BetaManagedAgentsEventAccumulator
	feed(&acc,
		eventStart(t, "evt_1"),
		sseEvent(t, `{"type":"event_delta","event_id":"evt_1","delta":{"type":"content_delta","index":0}}`),
		eventDelta(t, "evt_1", "World", 1),
	)
	msg := acc.AgentMessages["evt_1"]
	if len(msg.Content) != 2 || msg.Content[1].Text != "World" {
		t.Fatalf("unexpected content: %+v", msg.Content)
	}
}

func TestBetaManagedAgentsEventAccumulator_DeltaBeforeStartIsNoOp(t *testing.T) {
	var acc BetaManagedAgentsEventAccumulator
	feed(&acc, eventDelta(t, "evt_1", "x", 0))
	if _, ok := acc.AgentMessages["evt_1"]; ok {
		t.Fatal("expected no preview without event_start")
	}
}

func TestBetaManagedAgentsEventAccumulator_OutOfRangeIndexIsNoOp(t *testing.T) {
	var acc BetaManagedAgentsEventAccumulator
	feed(&acc,
		eventStart(t, "evt_1"),
		eventDelta(t, "evt_1", "x", 2),
		eventDelta(t, "evt_1", "y", -1),
	)
	if len(acc.AgentMessages["evt_1"].Content) != 0 {
		t.Fatalf("expected out-of-range deltas to be dropped, got %+v", acc.AgentMessages["evt_1"].Content)
	}
}

func TestBetaManagedAgentsEventAccumulator_BufferedEventReplacesPreview(t *testing.T) {
	var acc BetaManagedAgentsEventAccumulator
	feed(&acc,
		eventStart(t, "evt_1"),
		eventDelta(t, "evt_1", "partial", 0),
		sseEvent(t, `{"type":"agent.message","id":"evt_1","processed_at":"2024-01-01T00:00:00Z","content":[{"type":"text","text":"complete"}]}`),
	)
	if text := acc.AgentMessageText("evt_1"); text != "complete" {
		t.Fatalf("expected final event to replace preview, got %q", text)
	}
}

func TestBetaManagedAgentsEventAccumulator_StragglerDeltaAfterBufferedEventIsDropped(t *testing.T) {
	var acc BetaManagedAgentsEventAccumulator
	feed(&acc,
		eventStart(t, "evt_1"),
		eventDelta(t, "evt_1", "partial", 0),
		sseEvent(t, `{"type":"agent.message","id":"evt_1","processed_at":"2024-01-01T00:00:00Z","content":[{"type":"text","text":"complete"}]}`),
		eventDelta(t, "evt_1", "straggler", 0),
	)
	if text := acc.AgentMessageText("evt_1"); text != "complete" {
		t.Fatalf("expected straggler delta after the canonical event to be dropped, got %q", text)
	}
}

func TestBetaManagedAgentsEventAccumulator_ModelRequestEndClearsPreviews(t *testing.T) {
	var acc BetaManagedAgentsEventAccumulator
	feed(&acc,
		eventStart(t, "evt_1"),
		eventDelta(t, "evt_1", "x", 0),
		sseEvent(t, `{"type":"span.model_request_end","id":"sevt_2","model_request_start_id":"sevt_1","is_error":true,"processed_at":"2024-01-01T00:00:00Z"}`),
	)
	if len(acc.AgentMessages) != 0 {
		t.Fatal("expected previews to be cleared by span.model_request_end")
	}
}

func TestBetaManagedAgentsEventAccumulator_ModelRequestEndKeepsCanonicalMessages(t *testing.T) {
	var acc BetaManagedAgentsEventAccumulator
	feed(&acc,
		eventStart(t, "evt_1"),
		eventDelta(t, "evt_1", "partial", 0),
		sseEvent(t, `{"type":"agent.message","id":"evt_1","processed_at":"2024-01-01T00:00:00Z","content":[{"type":"text","text":"complete"}]}`),
		eventStart(t, "evt_2"),
		eventDelta(t, "evt_2", "open", 0),
		sseEvent(t, `{"type":"span.model_request_end","id":"sevt_2","model_request_start_id":"sevt_1","is_error":true,"processed_at":"2024-01-01T00:00:00Z"}`),
	)
	if text := acc.AgentMessageText("evt_1"); text != "complete" {
		t.Fatalf("expected canonical message to survive span.model_request_end, got %q", text)
	}
	if _, ok := acc.AgentMessages["evt_2"]; ok {
		t.Fatal("expected open preview to be discarded by span.model_request_end")
	}
}

func TestBetaManagedAgentsEventAccumulator_OtherEventsAreNoOps(t *testing.T) {
	var acc BetaManagedAgentsEventAccumulator
	feed(&acc, sseEvent(t, `{"type":"session.status_running","id":"sevt_1","processed_at":"2024-01-01T00:00:00Z"}`))
	if _, ok := acc.AgentMessages["sevt_1"]; ok {
		t.Fatal("expected no preview")
	}
}

func TestBetaManagedAgentsEventAccumulator_UnrecognizedEventTypeIsNoOp(t *testing.T) {
	var acc BetaManagedAgentsEventAccumulator
	feed(&acc,
		eventStart(t, "evt_1"),
		eventDelta(t, "evt_1", "Hi", 0),
		sseEvent(t, `{"type":"session.some_future_event","id":"evt_1","result":{"type":"object"}}`),
	)
	if text := acc.AgentMessageText("evt_1"); text != "Hi" {
		t.Fatalf("expected preview to be untouched by an unrecognized event type, got %q", text)
	}
}

func TestBetaManagedAgentsEventAccumulator_EveryStreamFoldsTheSameWay(t *testing.T) {
	entryPoints := map[string]func(*testing.T, *BetaManagedAgentsEventAccumulator, string){
		"Accumulate": func(t *testing.T, acc *BetaManagedAgentsEventAccumulator, raw string) {
			acc.Accumulate(sseEvent(t, raw))
		},
		"AccumulateThread": func(t *testing.T, acc *BetaManagedAgentsEventAccumulator, raw string) {
			acc.AccumulateThread(decodeEvent[BetaManagedAgentsStreamSessionThreadEventsUnion](t, raw))
		},
		"AccumulateBedrock": func(t *testing.T, acc *BetaManagedAgentsEventAccumulator, raw string) {
			acc.AccumulateBedrock(decodeEvent[BetaManagedAgentsStreamBedrockSessionEventsUnion](t, raw))
		},
		"AccumulateBedrockThread": func(t *testing.T, acc *BetaManagedAgentsEventAccumulator, raw string) {
			acc.AccumulateBedrockThread(decodeEvent[BetaManagedAgentsStreamBedrockSessionThreadEventsUnion](t, raw))
		},
	}
	for name, accumulate := range entryPoints {
		t.Run(name, func(t *testing.T) {
			var acc BetaManagedAgentsEventAccumulator
			for _, raw := range []string{
				`{"type":"event_start","event":{"type":"agent.message","id":"evt_1"}}`,
				`{"type":"event_delta","event_id":"evt_1","delta":{"type":"content_delta","index":0,"content":{"type":"text","text":"Hel"}}}`,
				`{"type":"agent.tool_result","id":"evt_2","tool_use_id":"evt_0","content":[{"type":"text","text":"ok"}],"is_error":false,"processed_at":null}`,
				`{"type":"session.some_future_event","id":"evt_1","result":{"type":"object"}}`,
				`{"type":"event_delta","event_id":"evt_1","delta":{"type":"content_delta","index":0,"content":{"type":"text","text":"lo"}}}`,
			} {
				accumulate(t, &acc, raw)
			}
			if text := acc.AgentMessageText("evt_1"); text != "Hello" {
				t.Fatalf("unexpected preview text: %q", text)
			}
			if len(acc.AgentMessages) != 1 {
				t.Fatalf("expected the other events to open no preview, got %+v", acc.AgentMessages)
			}

			for _, raw := range []string{
				`{"type":"agent.message","id":"evt_1","processed_at":"2024-01-01T00:00:00Z","content":[{"type":"text","text":"Hello!"}]}`,
				`{"type":"event_start","event":{"type":"agent.message","id":"evt_3"}}`,
				`{"type":"event_delta","event_id":"evt_3","delta":{"type":"content_delta","index":0,"content":{"type":"text","text":"open"}}}`,
				`{"type":"span.model_request_end","id":"sevt_2","model_request_start_id":"sevt_1","is_error":true,"processed_at":"2024-01-01T00:00:00Z"}`,
			} {
				accumulate(t, &acc, raw)
			}
			if text := acc.AgentMessageText("evt_1"); text != "Hello!" {
				t.Fatalf("expected the final event to replace the preview, got %q", text)
			}
			if _, ok := acc.AgentMessages["evt_3"]; ok {
				t.Fatal("expected the open preview to be discarded by span.model_request_end")
			}
		})
	}
}

func TestBetaManagedAgentsEventAccumulator_MultiplePreviews(t *testing.T) {
	var acc BetaManagedAgentsEventAccumulator
	feed(&acc,
		eventStart(t, "evt_a"),
		eventDelta(t, "evt_a", "alpha", 0),
		eventStart(t, "evt_b"),
		eventDelta(t, "evt_b", "beta", 0),
		sseEvent(t, `{"type":"event_start","event":{"type":"agent.thinking","id":"evt_c"}}`),
	)
	if len(acc.AgentMessages) != 2 {
		t.Fatalf("expected 2 previews, got %d", len(acc.AgentMessages))
	}
	if acc.AgentMessageText("evt_a") != "alpha" || acc.AgentMessageText("evt_b") != "beta" {
		t.Fatalf("unexpected: a=%q b=%q", acc.AgentMessageText("evt_a"), acc.AgentMessageText("evt_b"))
	}
}

func TestBetaManagedAgentsEventAccumulator_ZeroValue(t *testing.T) {
	var acc BetaManagedAgentsEventAccumulator
	if acc.AgentMessageText("evt_1") != "" {
		t.Fatal("expected empty text from zero value")
	}
	if len(acc.AgentMessages) != 0 {
		t.Fatal("expected empty map from zero value")
	}
}
