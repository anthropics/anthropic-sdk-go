// Package autoresume lets threads and tool runners use lib/betaresumption, which they
// cannot import. Message and Event stand for the root package's types.
package autoresume

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/ssestream"
	"github.com/tidwall/gjson"
)

type Call[Message, Event any] struct {
	FromThread bool
	// Turn is nil without a betaresumption option.
	Turn Turn[Message, Event]
}

type Turn[Message, Event any] interface {
	Join(message string) *Message
	StartResume(joined *Message) bool
	JoinStreams(ctx context.Context, first *ssestream.Stream[Event], resume func(context.Context) *ssestream.Stream[Event]) *ssestream.Stream[Event]
	// LastStop is nil until the turn is resumed.
	LastStop() *Message
	LastID() string
}

type callKey struct{}

func WithCall[Message, Event any](opts []requestconfig.RequestOption) ([]requestconfig.RequestOption, *Call[Message, Event]) {
	for _, opt := range opts {
		if call, ok := opt.(*Call[Message, Event]); ok {
			return opts, call
		}
	}
	call := &Call[Message, Event]{}
	return append(slices.Clip(opts), call), call
}

func (c *Call[Message, Event]) Apply(r *requestconfig.RequestConfig) error {
	if r.OuterMiddleware != nil {
		r.Request = r.Request.WithContext(context.WithValue(r.Request.Context(), callKey{}, c))
	}
	return nil
}

func TakeCall[Message, Event any](req *http.Request) (*http.Request, *Call[Message, Event]) {
	if call, ok := req.Context().Value(callKey{}).(*Call[Message, Event]); ok {
		return req.WithContext(context.WithValue(req.Context(), callKey{}, nil)), call
	}
	return req, &Call[Message, Event]{}
}

func AssistantMessage(data []byte) (message map[string]json.RawMessage, ok bool) {
	// The API reads the last copy of a repeated key, and gjson would read the first.
	err := json.Unmarshal(data, &message)
	return message, err == nil && gjson.ParseBytes(message["role"]).Str == "assistant"
}

func Blocks(message map[string]json.RawMessage) (blocks []json.RawMessage) {
	content := gjson.ParseBytes(message["content"])
	if content.Type == gjson.String && content.Str != "" {
		return []json.RawMessage{json.RawMessage(`{"type":"text","text":` + content.Raw + `}`)}
	}
	if content.IsArray() {
		_ = json.Unmarshal([]byte(content.Raw), &blocks)
	}
	return blocks
}
