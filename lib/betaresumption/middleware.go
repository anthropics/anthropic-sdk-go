package betaresumption

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/autoresume"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/stainlessheader"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

func middleware(cfg config) option.Middleware {
	return func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		if !strings.HasSuffix(req.URL.Path, "/v1/messages") || requestconfig.Qualifiers(req)["beta"] != "true" {
			return next(req)
		}

		req, call := autoresume.TakeCall[anthropic.BetaMessage, anthropic.BetaRawMessageStreamEventUnion](req)
		body, err := io.ReadAll(req.Body)
		req.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("betaresumption: reading request body: %w", err)
		}
		original := requestconfig.RequestWithBody(req, body)
		if gjson.GetBytes(body, "thread").IsObject() && !call.FromThread {
			return next(original)
		}
		if req.GetBody != nil {
			original.Body, original.GetBody = nil, req.GetBody
		}

		if call.Turn == nil || call.Turn.LastStop() == nil {
			call.Turn = newResumedTurn(cfg, original)
		}
		turn := call.Turn.(*resumedTurn)

		addBetaHeader(req.Header, anthropic.AnthropicBetaResumption2026_10_08)
		stainlessheader.AppendHeaderValue(req.Header, stainlessheader.AutoResumeMiddleware)
		// With resumption enabled, the API continues a paused turn only from a token.
		if !gjson.GetBytes(body, "resumption").Exists() && !continuesPausedTurn(body) {
			body, _ = sjson.SetRawBytes(body, "resumption", []byte(`{"type":"enabled"}`))
		}
		enabled := gjson.GetBytes(body, "resumption.type").Str == "enabled"

		res, err := next(requestconfig.RequestWithBody(req, body))
		turn.response = res
		if !enabled || call.FromThread || err != nil {
			return res, err
		}
		resume := func(ctx context.Context) (err error) {
			turn.response, err = next(requestconfig.RequestWithBody(req.WithContext(ctx), turn.nextBody(body)))
			return err
		}
		if gjson.GetBytes(body, "stream").Bool() {
			return responseWithBody(res, newJoinedStream(req.Context(), turn, newEventStream(res, nil), func(ctx context.Context) *eventStream {
				err := resume(ctx)
				return newEventStream(turn.response, err)
			}), -1), nil
		}

		var message []byte
		for {
			message, err = io.ReadAll(turn.response.Body)
			turn.response.Body.Close()
			if err != nil {
				return nil, fmt.Errorf("betaresumption: reading response body: %w", err)
			}
			// Let the normal response decoder report a malformed continuation instead of
			// replacing its bytes with the content from a previous successful response.
			if turn.resumes > 0 && !json.Valid(message) {
				break
			}
			joined := turn.Join(string(message))
			if !turn.StartResume(joined) {
				if turn.resumes > 0 {
					message = []byte(joined.RawJSON())
				}
				break
			}
			if err := resume(req.Context()); err != nil {
				return turn.response, err
			}
		}
		return responseWithBody(turn.response, io.NopCloser(bytes.NewReader(message)), int64(len(message))), nil
	}
}

func addBetaHeader(header http.Header, beta anthropic.AnthropicBeta) {
	betas := strings.Join(header.Values("anthropic-beta"), ",")
	if !slices.Contains(strings.Split(strings.ReplaceAll(betas, " ", ""), ","), string(beta)) {
		header.Set("anthropic-beta", strings.TrimPrefix(betas+","+string(beta), ","))
	}
}

func continuesPausedTurn(body []byte) bool {
	messages := gjson.GetBytes(body, "messages").Array()
	if len(messages) == 0 {
		return true
	}
	content := messages[len(messages)-1].Get("content")
	if !content.IsArray() {
		return false
	}
	blockType := content.Get("@reverse.0.type").Str
	return strings.HasSuffix(blockType, "_tool_use") || strings.HasSuffix(blockType, "_tool_result")
}

func responseWithBody(res *http.Response, body io.ReadCloser, length int64) *http.Response {
	out := *res
	out.Header = res.Header.Clone()
	out.Header.Del("Content-Length")
	out.Body, out.ContentLength = body, length
	return &out
}

type resumedTurn struct {
	cfg      config
	request  *http.Request
	response *http.Response
	lastStop *anthropic.BetaMessage
	lastID   string

	content      []json.RawMessage
	container    json.RawMessage
	usageByModel map[anthropic.Model]map[string]any
	iterations   []any

	resumes      int
	resumesTaken map[anthropic.BetaStopReason]int
}

func newResumedTurn(cfg config, request *http.Request) *resumedTurn {
	return &resumedTurn{
		cfg:          cfg,
		request:      request,
		content:      []json.RawMessage{},
		usageByModel: map[anthropic.Model]map[string]any{},
		resumesTaken: map[anthropic.BetaStopReason]int{},
	}
}

func (t *resumedTurn) LastStop() *anthropic.BetaMessage { return t.lastStop }

func (t *resumedTurn) LastID() string { return t.lastID }

func (t *resumedTurn) Join(message string) *anthropic.BetaMessage {
	var response struct {
		Content   []json.RawMessage `json:"content"`
		Container json.RawMessage   `json:"container"`
		Model     anthropic.Model   `json:"model"`
		Usage     map[string]any    `json:"usage"`
	}
	_ = json.Unmarshal([]byte(message), &response)
	t.content = append(t.content, response.Content...)
	if response.Container != nil && string(response.Container) != "null" {
		t.container = response.Container
	}

	usage := response.Usage
	if iterations, _ := usage["iterations"].([]any); len(iterations) > 0 {
		var model any = response.Model
		for _, iteration := range slices.Backward(iterations) {
			iteration, _ := iteration.(map[string]any)
			switch {
			case iteration["type"] != "message" && iteration["type"] != "fallback_message":
			case iteration["model"] != nil:
				model = iteration["model"]
			case iteration["type"] == "message":
				iteration["model"] = model
			}
		}
		t.iterations = append(t.iterations, iterations...)
	} else {
		iteration := map[string]any{"type": "message", "model": response.Model}
		maps.Copy(iteration, usage)
		t.iterations = append(t.iterations, iteration)
	}
	total := addCounts(t.usageByModel[response.Model], usage)
	total["iterations"] = t.iterations
	t.usageByModel[response.Model] = total

	message, _ = sjson.Set(message, "content", t.content)
	message, _ = sjson.Set(message, "container", t.container)
	message, _ = sjson.Set(message, "usage", total)
	joined := &anthropic.BetaMessage{}
	_ = joined.UnmarshalJSON([]byte(message))
	t.lastID = joined.ID
	return joined
}

func addCounts(total, usage map[string]any) map[string]any {
	if total == nil {
		total = map[string]any{}
	}
	for key, value := range usage {
		switch value := value.(type) {
		case map[string]any:
			nested, _ := total[key].(map[string]any)
			total[key] = addCounts(nested, value)
		case float64:
			count, _ := total[key].(float64)
			total[key] = count + value
		default:
			if value != nil || total[key] == nil {
				total[key] = value
			}
		}
	}
	return total
}

func (t *resumedTurn) StartResume(joined *anthropic.BetaMessage) bool {
	if joined.StopDetails.Resumption.Type != "available" || t.cfg.maxResumes.Valid() && t.resumes >= t.cfg.maxResumes.Value {
		return false
	}
	if t.cfg.shouldResume != nil {
		t.request.Body, _ = t.request.GetBody()
		resumesTaken := maps.Clone(t.resumesTaken)
		resumesTaken[joined.StopReason] = t.resumesTaken[joined.StopReason]
		if !t.cfg.shouldResume(Context{
			Message:      joined,
			Request:      t.request,
			RequestID:    t.response.Header.Get("request-id"),
			ResumesTaken: resumesTaken,
		}) {
			return false
		}
	}
	t.resumesTaken[joined.StopReason]++
	t.resumes++
	t.lastStop = joined
	return true
}

func (t *resumedTurn) nextBody(body []byte) []byte {
	body, _ = sjson.SetBytes(body, "resumption.token", t.lastStop.StopDetails.Resumption.Token)
	if len(t.content) > 0 {
		messages := gjson.GetBytes(body, "messages").Array()
		index, reply := len(messages), map[string]json.RawMessage{"role": json.RawMessage(`"assistant"`)}
		if index > 0 {
			if last, ok := autoresume.AssistantMessage([]byte(messages[index-1].Raw)); ok {
				index, reply = index-1, last
			}
		}
		reply["content"], _ = json.Marshal(append(autoresume.Blocks(reply), t.content...))
		body, _ = sjson.SetBytes(body, fmt.Sprintf("messages.%d", index), reply)
	}
	if t.container != nil {
		path := "container"
		if gjson.GetBytes(body, path).IsObject() {
			path = "container.id"
		}
		body, _ = sjson.SetBytes(body, path, gjson.GetBytes(t.container, "id").Str)
	}
	return body
}
