package anthropic_test

import (
	"encoding/json"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

// The accumulators append streamed text in place. These tests hold what callers
// see of that: the fields are up to date after each event, and theirs to change.

// textDeltas has one way to accumulate per case: text and thinking, in both
// message types.
var textDeltas = []struct {
	name string
	new  func(testing.TB) accumulating
}{
	{"text", func(tb testing.TB) accumulating { return newMessage(tb, "text", "text") }},
	{"thinking", func(tb testing.TB) accumulating { return newMessage(tb, "thinking", "thinking") }},
	{"beta text", func(tb testing.TB) accumulating { return newBetaMessage(tb, "text", "text") }},
	{"beta thinking", func(tb testing.TB) accumulating { return newBetaMessage(tb, "thinking", "thinking") }},
	{"session text", newSession},
}

// accumulating is a message whose blocks 0 and 1 are open.
type accumulating struct {
	// decode returns a function that accumulates this delta.
	decode func(index int, delta string) func()
	// field is the streamed field of a block.
	field func(index int) *string
}

func decode[E any](tb testing.TB, raw string) E {
	tb.Helper()
	var event E
	if err := json.Unmarshal([]byte(raw), &event); err != nil {
		tb.Fatal(err)
	}
	return event
}

func start(index int, kind, field string) string {
	return fmt.Sprintf(`{"type":"content_block_start","index":%d,"content_block":{"type":%q,%q:""}}`, index, kind, field)
}

func newMessage(tb testing.TB, kind, field string) accumulating {
	message := &anthropic.Message{}
	accumulate := func(raw string) func() {
		event := decode[anthropic.MessageStreamEventUnion](tb, raw)
		return func() {
			if err := message.Accumulate(event); err != nil {
				tb.Fatal(err)
			}
		}
	}
	accumulate(start(0, kind, field))()
	accumulate(start(1, kind, field))()
	return accumulating{
		decode: func(index int, delta string) func() {
			return accumulate(fmt.Sprintf(`{"type":"content_block_delta","index":%d,"delta":{"type":"%s_delta",%q:%q}}`, index, kind, field, delta))
		},
		field: func(index int) *string {
			if kind == "text" {
				return &message.Content[index].Text
			}
			return &message.Content[index].Thinking
		},
	}
}

func newBetaMessage(tb testing.TB, kind, field string) accumulating {
	message := &anthropic.BetaMessage{}
	accumulate := func(raw string) func() {
		event := decode[anthropic.BetaRawMessageStreamEventUnion](tb, raw)
		return func() {
			if err := message.Accumulate(event); err != nil {
				tb.Fatal(err)
			}
		}
	}
	accumulate(start(0, kind, field))()
	accumulate(start(1, kind, field))()
	return accumulating{
		decode: func(index int, delta string) func() {
			return accumulate(fmt.Sprintf(`{"type":"content_block_delta","index":%d,"delta":{"type":"%s_delta",%q:%q}}`, index, kind, field, delta))
		},
		field: func(index int) *string {
			if kind == "text" {
				return &message.Content[index].Text
			}
			return &message.Content[index].Thinking
		},
	}
}

func newSession(tb testing.TB) accumulating {
	session := &anthropic.BetaManagedAgentsEventAccumulator{}
	accumulate := func(raw string) func() {
		event := decode[anthropic.BetaManagedAgentsStreamSessionEventsUnion](tb, raw)
		return func() { session.Accumulate(event) }
	}
	delta := func(index int, text string) func() {
		return accumulate(fmt.Sprintf(`{"type":"event_delta","event_id":"evt_1","delta":{"type":"content_delta","index":%d,"content":{"type":"text","text":%q}}}`, index, text))
	}
	accumulate(`{"type":"event_start","event":{"type":"agent.message","id":"evt_1"}}`)()
	delta(0, "")()
	delta(1, "")()
	return accumulating{
		decode: delta,
		field:  func(index int) *string { return &session.AgentMessages["evt_1"].Content[index].Text },
	}
}

func TestAccumulateTextIsUpToDateAfterEachDelta(t *testing.T) {
	for _, c := range textDeltas {
		t.Run(c.name, func(t *testing.T) {
			message := c.new(t)
			var want [2]string
			var read, expected []string
			for i := range 200 { // the blocks take turns
				word := fmt.Sprintf("%d é ", i)
				message.decode(i%2, word)()
				want[i%2] += word
				read, expected = append(read, *message.field(i % 2)), append(expected, want[i%2])
			}
			// Text that was read earlier must not change with later deltas.
			if !slices.Equal(read, expected) {
				t.Errorf("read %q, want %q", read, expected)
			}
		})
	}
}

func TestAccumulateExtendsTextThatTheCallerAssigned(t *testing.T) {
	for _, c := range textDeltas {
		t.Run(c.name, func(t *testing.T) {
			message := c.new(t)
			message.decode(0, "ab")()
			earlier := *message.field(0)
			for _, assigned := range []string{"xy", "", "a longer text"} { // the first has the length of the old one
				*message.field(0) = assigned
				message.decode(0, "c")()
				if got := *message.field(0); got != assigned+"c" {
					t.Errorf("after %q was assigned: got %q", assigned, got)
				}
			}
			if earlier != "ab" {
				t.Errorf("text read earlier is now %q", earlier)
			}
		})
	}
}

// Run with -race: a copy that has its own Content shares nothing that is written.
func TestAccumulateIntoACopyIsIndependent(t *testing.T) {
	event := func(text string) anthropic.MessageStreamEventUnion {
		return decode[anthropic.MessageStreamEventUnion](t, fmt.Sprintf(`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":%q}}`, text))
	}
	var message anthropic.Message
	for _, e := range []anthropic.MessageStreamEventUnion{decode[anthropic.MessageStreamEventUnion](t, start(0, "text", "text")), event("both ")} {
		if err := message.Accumulate(e); err != nil {
			t.Fatal(err)
		}
	}
	other := message
	other.Content = slices.Clone(message.Content)

	mine, its := event("a"), event("b")
	done := make(chan error)
	go func() {
		var err error
		for range 100 {
			err = other.Accumulate(its)
		}
		done <- err
	}()
	for range 100 {
		if err := message.Accumulate(mine); err != nil {
			t.Error(err)
		}
	}
	if err := <-done; err != nil {
		t.Error(err)
	}
	if got := message.Content[0].Text; got != "both "+strings.Repeat("a", 100) {
		t.Errorf("the message has %q", got)
	}
	if got := other.Content[0].Text; got != "both "+strings.Repeat("b", 100) {
		t.Errorf("the copy has %q", got)
	}
}

// Twice the deltas take about twice the memory. Copying the text for each took four times.
func TestAccumulateTextTakesLinearMemory(t *testing.T) {
	for _, c := range textDeltas {
		t.Run(c.name, func(t *testing.T) {
			bytes := func(deltas int) uint64 {
				message := c.new(t)
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				accumulateDeltas(message, deltas)
				runtime.ReadMemStats(&after)
				return after.TotalAlloc - before.TotalAlloc
			}
			if once, twice := bytes(4000), bytes(8000); twice > 3*once {
				t.Errorf("4000 deltas allocate %d bytes, 8000 allocate %d", once, twice)
			}
		})
	}
}

func accumulateDeltas(message accumulating, deltas int) {
	add := message.decode(0, "answer ")
	for range deltas {
		add()
	}
}

func BenchmarkAccumulateText(b *testing.B) {
	for _, c := range textDeltas {
		for _, deltas := range []int{800, 8000} {
			b.Run(fmt.Sprintf("%s/deltas=%d", c.name, deltas), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					accumulateDeltas(c.new(b), deltas)
				}
			})
		}
	}
}
