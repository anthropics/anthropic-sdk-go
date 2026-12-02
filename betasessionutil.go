package anthropic

import "strings"

// BetaManagedAgentsEventAccumulator folds event_start / event_delta preview
// events into per-event-id agent.message snapshots. The zero value is ready
// to use.
//
//	var previews anthropic.BetaManagedAgentsEventAccumulator
//	for stream.Next() {
//		event := stream.Current()
//		previews.Accumulate(event)
//
//		if event.Type == "event_delta" {
//			fmt.Print(previews.AgentMessageText(event.EventID))
//		}
//	}
type BetaManagedAgentsEventAccumulator struct {
	// AgentMessages holds one snapshot per event id. Reconciled canonical
	// agent.message events persist across model requests; unreconciled previews
	// are dropped at span.model_request_end because the server will never
	// complete them. The buffered event stream is the authoritative transcript.
	AgentMessages map[string]BetaManagedAgentsAgentMessageEvent

	// textBuffers holds the builder behind each preview's growing text.
	textBuffers map[string]*strings.Builder
}

func (acc *BetaManagedAgentsEventAccumulator) Accumulate(event BetaManagedAgentsStreamSessionEventsUnion) {
	accumulateManagedAgentsEvent(acc, event.Type, event)
}

// AccumulateThread is [BetaManagedAgentsEventAccumulator.Accumulate] for the
// events of [BetaSessionThreadEventService.StreamEvents], the stream of one
// thread of a session.
func (acc *BetaManagedAgentsEventAccumulator) AccumulateThread(event BetaManagedAgentsStreamSessionThreadEventsUnion) {
	accumulateManagedAgentsEvent(acc, event.Type, event)
}

// AccumulateBedrock is [BetaManagedAgentsEventAccumulator.Accumulate] for the
// events of [BetaBedrockSessionEventService.StreamEvents], the stream of a
// session on Amazon Bedrock.
func (acc *BetaManagedAgentsEventAccumulator) AccumulateBedrock(event BetaManagedAgentsStreamBedrockSessionEventsUnion) {
	accumulateManagedAgentsEvent(acc, event.Type, event)
}

// AccumulateBedrockThread is [BetaManagedAgentsEventAccumulator.Accumulate] for
// the events of [BetaBedrockSessionThreadEventService.StreamEvents], the stream
// of one thread of a session on Amazon Bedrock.
func (acc *BetaManagedAgentsEventAccumulator) AccumulateBedrockThread(event BetaManagedAgentsStreamBedrockSessionThreadEventsUnion) {
	accumulateManagedAgentsEvent(acc, event.Type, event)
}

func (acc *BetaManagedAgentsEventAccumulator) AgentMessageText(eventID string) string {
	if acc == nil {
		return ""
	}
	content := acc.AgentMessages[eventID].Content
	if len(content) == 1 {
		return content[0].Text
	}
	var b strings.Builder
	for _, block := range content {
		b.WriteString(block.Text)
	}
	return b.String()
}

func accumulateManagedAgentsEvent[E interface {
	AsEventStart() BetaManagedAgentsStartEvent
	AsEventDelta() BetaManagedAgentsDeltaEvent
	AsAgentMessage() BetaManagedAgentsAgentMessageEvent
}](acc *BetaManagedAgentsEventAccumulator, eventType string, event E) {
	if acc == nil {
		return
	}
	if acc.AgentMessages == nil {
		acc.AgentMessages = map[string]BetaManagedAgentsAgentMessageEvent{}
	}
	if acc.textBuffers == nil {
		acc.textBuffers = map[string]*strings.Builder{}
	}

	switch eventType {
	case "event_start":
		start := event.AsEventStart()
		if start.Event.Type == "agent.message" {
			preview := start.Event.AsAgentMessage()
			acc.AgentMessages[preview.ID] = BetaManagedAgentsAgentMessageEvent{
				ID:   preview.ID,
				Type: "agent.message",
			}
		}

	case "event_delta":
		delta := event.AsEventDelta()
		msg, ok := acc.AgentMessages[delta.EventID]
		if !ok || msg.JSON.ProcessedAt.Valid() {
			return
		}
		idx := int(delta.Delta.Index)
		if idx < 0 || idx > len(msg.Content) {
			return
		}
		if idx == len(msg.Content) {
			var block BetaManagedAgentsAgentMessageEventContentUnion
			_ = block.UnmarshalJSON([]byte(delta.Delta.Content.RawJSON()))
			msg.Content = append(msg.Content, block)
		} else {
			acc.concat(delta.EventID, &msg.Content[idx].Text, delta.Delta.Content.Text)
		}
		acc.AgentMessages[delta.EventID] = msg

	case "agent.message":
		msg := event.AsAgentMessage()
		acc.AgentMessages[msg.ID] = msg
		delete(acc.textBuffers, msg.ID)

	case "span.model_request_end":
		for id, msg := range acc.AgentMessages {
			if !msg.JSON.ProcessedAt.Valid() {
				delete(acc.AgentMessages, id)
				delete(acc.textBuffers, id)
			}
		}
	}
}

// concat sets *dst to *dst + delta without re-copying *dst. The builder restarts when it does not
// hold *dst; otherwise the two strings share memory, so comparing them is a pointer check.
func (acc *BetaManagedAgentsEventAccumulator) concat(eventID string, dst *string, delta string) {
	b, ok := acc.textBuffers[eventID]
	if !ok || *dst != b.String() {
		b = &strings.Builder{}
		b.WriteString(*dst)
		acc.textBuffers[eventID] = b
	}
	b.WriteString(delta)
	*dst = b.String()
}
