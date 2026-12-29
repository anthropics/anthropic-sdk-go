package betaresumption

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/ssestream"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

type joinedStream struct {
	ctx    context.Context
	cancel context.CancelFunc
	turn   *resumedTurn
	resume func(context.Context) *eventStream
	out    bytes.Buffer
	err    error

	mu     sync.Mutex
	stream *eventStream

	message       anthropic.BetaMessage
	lastEvent     anthropic.BetaRawMessageStreamEventUnion
	pendingText   strings.Builder
	blockStarts   int
	heldEnding    []anthropic.BetaRawMessageStreamEventUnion
	heldBlockStop string
}

type eventStream = ssestream.Stream[anthropic.BetaRawMessageStreamEventUnion]

func newEventStream(response *http.Response, err error) *eventStream {
	return ssestream.NewStream[anthropic.BetaRawMessageStreamEventUnion](ssestream.NewDecoder(response), err)
}

func (t *resumedTurn) JoinStreams(ctx context.Context, first *eventStream, resume func(context.Context) *eventStream) *eventStream {
	return newEventStream(&http.Response{Body: newJoinedStream(ctx, t, first, resume)}, nil)
}

func newJoinedStream(ctx context.Context, turn *resumedTurn, first *eventStream, resume func(context.Context) *eventStream) *joinedStream {
	s := &joinedStream{turn: turn, resume: resume}
	s.ctx, s.cancel = context.WithCancel(ctx)
	s.open(first)
	return s
}

func (s *joinedStream) open(stream *eventStream) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ctx.Err() != nil {
		stream.Close()
	}
	s.stream = stream
	s.message = anthropic.BetaMessage{}
	s.blockStarts = 0
	s.heldEnding = nil
}

func (s *joinedStream) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cancel()
	return s.stream.Close()
}

func (s *joinedStream) Read(p []byte) (int, error) {
	for s.out.Len() == 0 {
		if s.err = cmp.Or(s.err, errWithCause(s.ctx)); s.err != nil {
			if s.ctx.Err() == nil {
				keepRequestDumpable(s.err)
				s.cancel()
			}
			return 0, s.err
		}
		if s.stream.Next() {
			s.err = s.forward(s.stream.Current())
		} else if s.err = s.stream.Err(); s.err == nil {
			s.releaseEnding(nil)
			s.err = io.EOF
		}
	}
	return s.out.Read(p)
}

func (s *joinedStream) forward(event anthropic.BetaRawMessageStreamEventUnion) error {
	if err := s.accumulate(event); err != nil {
		return err
	}
	switch event.Type {
	case "message_start":
		if s.turn.resumes > 0 {
			return s.forwardWholeMessage(event.Message)
		}
	case "message_delta", "message_stop":
		s.heldEnding = append(s.heldEnding, event)
		if event.Type == "message_stop" {
			s.endResponse()
		}
		return nil
	case "content_block_start":
		s.blockStarts++
		if s.heldBlockStop != "" && s.blockStarts == 1 && event.ContentBlock.Type != "fallback" {
			return nil
		}
		s.releaseBlockStop()
	case "content_block_delta":
		if s.heldBlockStop != "" && event.Replayed {
			return nil
		}
	}

	data := event.RawJSON()
	if event.JSON.Index.Valid() {
		data, _ = sjson.Set(data, "index", event.Index+int64(len(s.turn.content)))
	}
	if event.Type == "content_block_stop" {
		s.heldBlockStop = ""
		if event.Incomplete {
			s.heldBlockStop = data
			return nil
		}
	}
	s.write(event.Type, data)
	return nil
}

func (s *joinedStream) forwardWholeMessage(message anthropic.BetaMessage) error {
	if message.StopReason == "" {
		return nil
	}
	for i, block := range message.Content {
		index := len(s.turn.content) + i
		s.releaseBlockStop()
		s.write("content_block_start", fmt.Sprintf(`{"type":"content_block_start","index":%d,"content_block":%s}`, index, block.RawJSON()))
		s.write("content_block_stop", fmt.Sprintf(`{"type":"content_block_stop","index":%d,"incomplete":false}`, index))
	}
	stop := gjson.Get(message.RawJSON(), "{stop_reason,stop_sequence,stop_details}")
	var delta anthropic.BetaRawMessageStreamEventUnion
	err := delta.UnmarshalJSON(fmt.Appendf(nil, `{"type":"message_delta","delta":%s,"usage":%s}`, stop.Raw, message.Usage.RawJSON()))
	s.heldEnding = append(s.heldEnding, delta)
	return err
}

// Accumulate copies a block's whole text on each delta, so consecutive deltas are added as one.
func (s *joinedStream) accumulate(event anthropic.BetaRawMessageStreamEventUnion) error {
	addsText := event.Delta.Type == "text_delta" || event.Delta.Type == "thinking_delta"
	if addsText && event.Delta.Type == s.lastEvent.Delta.Type && event.Index == s.lastEvent.Index {
		s.pendingText.WriteString(cmp.Or(event.Delta.Text, event.Delta.Thinking))
		return nil
	}
	if text := s.pendingText.String(); text != "" {
		s.lastEvent.Delta.Text, s.lastEvent.Delta.Thinking = text, text
		_ = s.message.Accumulate(s.lastEvent)
		s.pendingText.Reset()
	}
	s.lastEvent = event
	return s.message.Accumulate(event)
}

func (s *joinedStream) endResponse() {
	joined := s.turn.Join(s.message.RawJSON())
	if !s.turn.StartResume(joined) {
		s.releaseEnding(joined)
		return
	}
	for s.stream.Next() {
	}
	s.stream.Close()
	s.open(s.resume(s.ctx))
}

func (s *joinedStream) releaseEnding(joined *anthropic.BetaMessage) {
	s.releaseBlockStop()
	for i, event := range s.heldEnding {
		data := event.RawJSON()
		if event.Type == "message_delta" && joined != nil && s.turn.resumes > 0 {
			data, _ = sjson.SetRaw(data, "delta.container", joined.JSON.Container.Raw())
			data, _ = sjson.SetRaw(data, "usage", joined.JSON.Usage.Raw())
			// The resumed message_start was suppressed. Carry its metadata on the delta before message_stop.
			if i == len(s.heldEnding)-2 {
				if raw := joined.JSON.ContextManagement.Raw(); raw != "" && !event.JSON.ContextManagement.Valid() {
					data, _ = sjson.SetRaw(data, "context_management", raw)
				}
				if raw := joined.JSON.InputTransformations.Raw(); raw != "" && !event.JSON.InputTransformations.Valid() {
					data, _ = sjson.SetRaw(data, "input_transformations", raw)
				}
			}
		}
		s.write(event.Type, data)
	}
	s.heldEnding = nil
}

func (s *joinedStream) releaseBlockStop() {
	if s.heldBlockStop != "" {
		s.write("content_block_stop", s.heldBlockStop)
		s.heldBlockStop = ""
	}
}

func (s *joinedStream) write(eventType, data string) {
	fmt.Fprintf(&s.out, "event: %s\ndata: %s\n\n", eventType, data)
}

func errWithCause(ctx context.Context) error {
	err := ctx.Err()
	if cause := context.Cause(ctx); err != nil && cause != err {
		return fmt.Errorf("%w: %w", err, cause)
	}
	return err
}

func keepRequestDumpable(err error) {
	var apiErr *anthropic.Error
	if errors.As(err, &apiErr) && apiErr.Request != nil {
		apiErr.Request = apiErr.Request.WithContext(context.WithoutCancel(apiErr.Request.Context()))
	}
}
