package anthropic

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/auth"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

const (
	resumptionBeta = "resumption-2026-10-08"
	callAJSON      = `{"type":"tool_use","id":"a","name":"read","input":{"path":"one"}}`
	callBJSON      = `{"type":"tool_use","id":"b","name":"read","input":{"path":"two-two"}}`
	longTextJSON   = `{"type":"text","text":"Take three steps."}`
	textAJSON      = `{"type":"text","text":"a"}`
	textEndJSON    = `{"type":"text","text":"end"}`
	thinkingJSON   = `{"type":"thinking","thinking":"plan","signature":"S"}`

	userPosingAsAssistantJSON = `{"role":"assistant","content":[` + callAJSON + `],"role":"user","content":"hi"}`
)

type turnPart struct {
	stop          string
	token         string
	blocks        []string
	cut, replayed int
	container     string
	iterations    string
}

func timedOut(token string, blocks ...string) turnPart {
	if blocks == nil {
		blocks = []string{textAJSON}
	}
	return turnPart{stop: "server_timeout", token: token, blocks: blocks}
}

func ended(blocks ...string) turnPart {
	if blocks == nil {
		blocks = []string{textEndJSON}
	}
	return turnPart{stop: "end_turn", blocks: blocks}
}

func (p turnPart) cutAt(cut int) turnPart {
	p.cut = cut
	return p
}

func (p turnPart) replaying(replayed int) turnPart {
	p.replayed = replayed
	return p
}

func (p turnPart) response(n int) threadResponse {
	resumption := `{"type":"unavailable"}`
	if p.token != "" {
		resumption = fmt.Sprintf(`{"type":"available","token":%q}`, p.token)
	}
	if p.container == "" {
		p.container = "null"
	}
	usage := `{"input_tokens":10,"output_tokens":5,"server_tool_use":{"web_search_requests":1}}`
	if p.iterations != "" {
		usage, _ = sjson.SetRaw(usage, "iterations", p.iterations)
	}
	start := fmt.Sprintf(`{"id":"m%d","type":"message","role":"assistant","model":"m","content":[],"incomplete_content":[],"stop_reason":null,"usage":%s}`, n, usage)
	delta := fmt.Sprintf(`{"stop_reason":%q,"stop_sequence":null,"stop_details":{"type":%[1]q,"resumption":%s},"container":%s}`, p.stop, resumption, p.container)

	content, incomplete := p.blocks, "[]"
	events := threadEvent("message_start", `{"type":"message_start","message":`+start+`}`)
	for i, block := range p.blocks {
		_, text := streamedField(block)
		replayed, isCut := 0, p.cut > 0 && i == len(p.blocks)-1
		if i == 0 {
			replayed = p.replayed
		}
		if isCut {
			text = text[:p.cut]
			content, incomplete = p.blocks[:i], messagesOf(incompleteJSON(block, text))
		}
		events += blockEvents(i, block, text[:replayed], text[replayed:], isCut)
	}
	events += threadEvent("message_delta", `{"type":"message_delta","delta":`+delta+`,"usage":`+usage+`}`) + messageStopEvent()

	body := mergeRaw(start, "", delta)
	body, _ = sjson.SetRaw(body, "content", messagesOf(content...))
	body, _ = sjson.SetRaw(body, "incomplete_content", incomplete)
	return threadResponse{header: map[string]string{"request-id": fmt.Sprintf("r%d", n)}, body: body, events: events}
}

func streamedField(block string) (field, text string) {
	if input := gjson.Get(block, "input"); input.Exists() {
		return "partial_json", input.Raw
	}
	field = gjson.Get(block, "type").Str
	return field, gjson.Get(block, field).Str
}

func incompleteJSON(block, text string) string {
	field, _ := streamedField(block)
	block, _ = sjson.Set(block, "type", "incomplete_"+gjson.Get(block, "type").Str)
	if id := gjson.Get(block, "id"); id.Exists() {
		block, _ = sjson.Delete(block, "id")
		block, _ = sjson.Set(block, "tool_use_id", id.Str)
	}
	block, _ = sjson.Delete(block, "input")
	block, _ = sjson.Set(block, field, text)
	return block
}

func blockEvents(index int, block, replayed, rest string, incomplete bool) string {
	field, text := streamedField(block)
	start, deltaType := block, field+"_delta"
	if field == "partial_json" {
		start, _ = sjson.SetRaw(start, "input", "{}")
		deltaType = "input_json_delta"
	} else if text != "" {
		start, _ = sjson.Set(start, field, "")
	}
	events := threadEvent("content_block_start", fmt.Sprintf(`{"type":"content_block_start","index":%d,"content_block":%s}`, index, start))
	for i, text := range []string{replayed, rest} {
		if text != "" {
			events += threadEvent("content_block_delta", fmt.Sprintf(`{"type":"content_block_delta","index":%d,"replayed":%t,"delta":{"type":%q,%q:%s}}`, index, i == 0, deltaType, field, jsonString(text)))
		}
	}
	return events + threadEvent("content_block_stop", fmt.Sprintf(`{"type":"content_block_stop","index":%d,"incomplete":%t}`, index, incomplete))
}

func failed(status int) threadResponse {
	response := plainError(status, "x")
	response.header = map[string]string{"retry-after-ms": "1"}
	return response
}

func newResumeServer(t *testing.T, script ...any) *threadServer {
	t.Helper()
	responses := make([]threadResponse, len(script))
	for i, step := range script {
		if part, ok := step.(turnPart); ok {
			responses[i] = part.response(i + 1)
		} else {
			responses[i] = step.(threadResponse)
		}
	}
	return newThreadServer(t, responses...)
}

// The external test package sets these, because this one cannot import lib/betaresumption.
var (
	autoResume   func(int) option.RequestOption
	autoResumeIf func(func(ResumeContextForTest) bool) option.RequestOption

	AutoResumeForTest, AutoResumeIfForTest = &autoResume, &autoResumeIf
)

type ResumeContextForTest struct {
	Message      *BetaMessage
	Request      *http.Request
	RequestID    string
	ResumesTaken map[BetaStopReason]int
}

func messageParams() BetaMessageNewParams {
	return BetaMessageNewParams{Model: "m", MaxTokens: 8000, Messages: []BetaMessageParam{userMessage("hi")}}
}

func withRawMessage(params BetaMessageNewParams, message string) BetaMessageNewParams {
	params.Messages = append(params.Messages, param.Override[BetaMessageParam](json.RawMessage(message)))
	return params
}

func call(client Client, stream bool, params BetaMessageNewParams, opts ...option.RequestOption) (*BetaMessage, error) {
	if !stream {
		return client.Beta.Messages.New(context.Background(), params, opts...)
	}
	message := &BetaMessage{}
	reply := client.Beta.Messages.NewStreaming(context.Background(), params, opts...)
	defer reply.Close()
	for reply.Next() {
		if err := message.Accumulate(reply.Current()); err != nil {
			return nil, err
		}
	}
	return message, reply.Err()
}

func mustCall(t *testing.T, client Client, stream bool, params BetaMessageNewParams, opts ...option.RequestOption) *BetaMessage {
	t.Helper()
	message, err := call(client, stream, params, opts...)
	require.NoError(t, err)
	return message
}

func requireContent(t *testing.T, message *BetaMessage, blocks ...string) {
	t.Helper()
	requireJSONEqual(t, gjson.Get(message.RawJSON(), "content").Raw, messagesOf(blocks...))
}

func requireResume(t *testing.T, request threadRequest, token string, messages ...string) {
	t.Helper()
	requireJSONEqual(t, request.field("resumption"), fmt.Sprintf(`{"type":"enabled","token":%q}`, token))
	requireJSONEqual(t, messagesOf(rawArrayItems(string(request.body), "messages")[1:]...), messagesOf(messages...))
}

func TestBetaAutoResume_JoinsTextCutTwice(t *testing.T) {
	forEachRunner(t, func(t *testing.T, stream bool) {
		last := ended(longTextJSON).replaying(12)
		last.iterations = `[{"type":"message","model":null},{"type":"message","model":"refused"},{"type":"fallback_message","model":"m"}]`
		server := newResumeServer(t,
			timedOut("T1", thinkingJSON, longTextJSON).cutAt(6),
			turnPart{stop: "max_tokens", token: "T2", blocks: []string{longTextJSON}, cut: 12, replayed: 6,
				iterations: `[{"type":"compaction"},{"type":"message","model":null}]`},
			last,
		)
		var seen []ResumeContextForTest
		record := autoResumeIf(func(resume ResumeContextForTest) bool {
			seen = append(seen, resume)
			original, _ := io.ReadAll(resume.Request.Body)
			require.Equal(t, "m", gjson.GetBytes(original, "model").Str)
			require.False(t, gjson.GetBytes(original, "resumption").Exists())
			return true
		})

		message := mustCall(t, server.client(record), stream, messageParams())

		requireContent(t, message, thinkingJSON, longTextJSON)
		requests := server.requireRequests(t, 3)
		requireResume(t, requests[1], "T1", partialJSON(thinkingJSON))
		requireResume(t, requests[2], "T2", partialJSON(thinkingJSON))
		require.Len(t, seen, 2)
		for i, resume := range seen {
			require.Equal(t, fmt.Sprintf("m%d", i+1), resume.Message.ID)
			require.Equal(t, fmt.Sprintf("r%d", i+1), resume.RequestID)
			require.Equal(t, fmt.Sprintf("T%d", i+1), resume.Message.StopDetails.Resumption.Token)
			require.Equal(t, int64(5*(i+1)), resume.Message.Usage.OutputTokens)
		}
		require.Equal(t, "Take t", seen[0].Message.IncompleteContent[0].Text)
		require.Equal(t, map[BetaStopReason]int{"server_timeout": 1, "max_tokens": 0}, seen[1].ResumesTaken)
		require.Equal(t, int64(30), message.Usage.InputTokens)
		require.Equal(t, int64(15), message.Usage.OutputTokens)
		require.Equal(t, int64(3), message.Usage.ServerToolUse.WebSearchRequests)
		var models []Model
		for _, iteration := range message.Usage.Iterations {
			models = append(models, iteration.Model)
		}
		require.Equal(t, []Model{"m", "", "m", "refused", "refused", "m"}, models)
	})
}

func TestBetaAutoResume_StreamsTheBlockThatReplacesAnIncompleteOne(t *testing.T) {
	for _, block := range []string{textEndJSON, fallbackBlockJSON} {
		_, text := streamedField(block)
		blocks := blockEvents(0, thinkingJSON, "", "pl", true) + blockEvents(0, block, "", text, false)
		server := newResumeServer(t, threadResponse{stream: true, body: messageStartEvent("m1") + blocks + messageStopEvent()})

		requireContent(t, mustCall(t, server.client(autoResume(1)), true, messageParams()), block)
	}
}

func TestBetaAutoResume_KeepsMetadataFromTheResumedMessageStart(t *testing.T) {
	contextEdit := `{"applied_edits":[{"type":"clear_tool_uses_20250919","cleared_tool_uses":2,"cleared_input_tokens":128}]}`
	transformations := `[{"type":"thinking_dropped","path":"messages.1.content.0","reason":"prefix_binding_mismatch"}]`
	fields := `"context_management":` + contextEdit + `,"input_transformations":` + transformations
	resumed := ended().response(2)
	whole := mergeRaw(resumed.body, "", "{"+fields+"}")
	streamed := strings.Replace(resumed.events, `"message":{`, `"message":{`+fields+",", 1)
	terminalNull := strings.Replace(streamed, `"type":"message_delta",`, `"type":"message_delta","context_management":null,"input_transformations":null,`, 1)
	for name, events := range map[string]string{
		"terminal null": terminalNull,
		"streamed":      streamed,
		"whole":         threadEvent("message_start", `{"type":"message_start","message":`+whole+`}`) + messageStopEvent(),
	} {
		t.Run(name, func(t *testing.T) {
			server := newResumeServer(t, paused("P"), threadResponse{stream: true, body: events})
			message := mustCall(t, server.client(autoResume(1)), true, messageParams())
			require.JSONEq(t, contextEdit, gjson.Get(message.RawJSON(), "context_management").Raw)
			require.JSONEq(t, transformations, gjson.Get(message.RawJSON(), "input_transformations").Raw)
			require.Equal(t, int64(128), message.ContextManagement.AppliedEdits[0].ClearedInputTokens)
			require.Equal(t, "thinking_dropped", message.InputTransformations[0].Type)
		})
	}
	t.Run("only the terminal delta reports its replacements", func(t *testing.T) {
		last := threadEvent("message_delta", `{"type":"message_delta","delta":{"stop_reason":"end_turn"},"context_management":{"applied_edits":[]},"input_transformations":[],"usage":{"output_tokens":5}}`)
		events := strings.Replace(streamed, messageStopEvent(), last+messageStopEvent(), 1)
		server := newResumeServer(t, paused("P"), threadResponse{stream: true, body: events})
		client := server.client(autoResume(1))
		reply := client.Beta.Messages.NewStreaming(context.Background(), messageParams())
		defer reply.Close()

		var seen [][2]string
		for reply.Next() {
			if event := reply.Current(); event.Type == "message_delta" {
				seen = append(seen, [2]string{event.JSON.ContextManagement.Raw(), event.JSON.InputTransformations.Raw()})
			}
		}
		require.NoError(t, reply.Err())
		require.Equal(t, [][2]string{{"", ""}, {`{"applied_edits":[]}`, "[]"}}, seen)
	})
}

func TestBetaAutoResume_StreamsAResumeThatArrivesWholeInMessageStart(t *testing.T) {
	whole := turnPart{stop: "tool_use", blocks: []string{callAJSON, callBJSON}, container: `{"id":"c1"}`}.response(2)
	whole.events = threadEvent("message_start", `{"type":"message_start","message":`+whole.body+`}`) + messageStopEvent()
	server := newResumeServer(t, paused("P"), whole)

	message := mustCall(t, server.client(autoResume(1)), true, messageParams())

	requireContent(t, message, textAJSON, callAJSON, callBJSON)
	require.Equal(t, BetaStopReasonToolUse, message.StopReason)
	require.Equal(t, "c1", message.Container.ID)
	require.Equal(t, int64(10), message.Usage.OutputTokens)
}

func TestBetaAutoResume_DoesNotCopyABlockOnEachDelta(t *testing.T) {
	const deltas = 2000
	text := strings.Repeat("a", 500)
	for _, field := range []string{"text", "thinking"} {
		response := timedOut("T1", fmt.Sprintf(`{"type":%q,%[1]q:%q}`, field, text)).response(1)
		delta := strings.SplitAfter(response.events, "\n\n")[2]
		response.events = strings.Replace(response.events, delta, strings.Repeat(delta, deltas), 1)
		server := newResumeServer(t, response, ended())
		client := server.client(autoResume(1))
		var before, after runtime.MemStats

		runtime.ReadMemStats(&before)
		for stream := client.Beta.Messages.NewStreaming(context.Background(), messageParams()); stream.Next(); {
		}
		runtime.ReadMemStats(&after)

		require.Equal(t, jsonString(strings.Repeat(text, deltas)), server.requireRequests(t, 2)[1].field("messages.1.content.0."+field))
		require.Less(t, after.TotalAlloc-before.TotalAlloc, uint64(deltas*deltas*len(text)/2))
	}
}

func TestBetaAutoResume_SendsBackABlockOfAnUnknownType(t *testing.T) {
	forEachRunner(t, func(t *testing.T, stream bool) {
		block := `{"type":"new_type","signature":"S"}`
		server := newResumeServer(t, timedOut("T1", block), ended())

		mustCall(t, server.client(autoResume(1)), stream, messageParams())

		requireResume(t, server.requireRequests(t, 2)[1], "T1", partialJSON(block))
	})
}

func TestBetaAutoResume_ReadsTheLastCopyOfARepeatedKey(t *testing.T) {
	for name, test := range map[string]struct {
		message string
		want    []string
	}{
		"user": {userPosingAsAssistantJSON, []string{userPosingAsAssistantJSON, partialJSON(textAJSON)}},
		"assistant": {
			`{"role":"assistant","content":"first","content":"last","extra":"e"}`,
			[]string{`{"role":"assistant","content":` + messagesOf(textBlockJSON("last"), textAJSON) + `,"extra":"e"}`},
		},
	} {
		t.Run(name, func(t *testing.T) {
			forEachRunner(t, func(t *testing.T, stream bool) {
				server := newResumeServer(t, timedOut("T1", textAJSON), ended())

				mustCall(t, server.client(autoResume(1)), stream, withRawMessage(messageParams(), test.message))

				requireResume(t, server.requireRequests(t, 2)[1], "T1", test.want...)
			})
		})
	}
}

func TestBetaAutoResume_ResumeIfDeclines(t *testing.T) {
	forEachRunner(t, func(t *testing.T, stream bool) {
		server := newResumeServer(t, timedOut("T1", callAJSON, callBJSON).cutAt(5), timedOut("T2", callBJSON).cutAt(9).replaying(5))
		once := autoResumeIf(func(resume ResumeContextForTest) bool { return resume.ResumesTaken[resume.Message.StopReason] == 0 })

		message := mustCall(t, server.client(once), stream, messageParams())

		requireContent(t, message, callAJSON)
		require.Equal(t, "T2", message.StopDetails.Resumption.Token)
		require.Equal(t, "b", message.IncompleteContent[0].ToolUseID)
		require.Equal(t, `{"path":"`, message.IncompleteContent[0].PartialJSON)
	})
}

func TestBetaAutoResume_EnablesResumptionUnlessTheRequestCannotTakeIt(t *testing.T) {
	endsWith := func(blockType string) option.RequestOption {
		return option.WithJSONSet("messages.1", map[string]any{"role": "assistant", "content": []any{map[string]string{"type": blockType}}})
	}
	for name, test := range map[string]struct {
		opt  option.RequestOption
		want string
	}{
		"tool result":        {endsWith("tool_result"), `{"type":"enabled"}`},
		"count of zero":      {autoResume(0), `{"type":"enabled"}`},
		"paused server tool": {endsWith("server_tool_use"), ""},
		"paused MCP tool":    {endsWith("mcp_tool_result"), ""},
		"disabled":           {option.WithJSONSet("resumption", map[string]string{"type": "disabled"}), `{"type":"disabled"}`},
	} {
		t.Run(name, func(t *testing.T) {
			server := newResumeServer(t, ended())

			mustCall(t, server.client(autoResume(3)), false, messageParams(), test.opt)

			require.Equal(t, test.want, server.requests()[0].field("resumption"))
		})
	}
}

func TestBetaAutoResume_LeavesOtherEndpointsAlone(t *testing.T) {
	server := newResumeServer(t, timedOut("T1"), ended())
	client := server.client(autoResume(3))

	_, err := client.Messages.New(context.Background(), MessageNewParams{Model: "m", MaxTokens: 10})
	require.NoError(t, err)
	_, err = client.Beta.Messages.CountTokens(context.Background(), BetaMessageCountTokensParams{Model: "m"})
	require.NoError(t, err)

	for _, request := range server.requireRequests(t, 2) {
		require.Empty(t, request.field("resumption"))
		require.NotContains(t, request.betas(), resumptionBeta)
	}
}

func TestBetaAutoResume_KeepsTheOtherFieldsOfContainerAndResumption(t *testing.T) {
	forEachRunner(t, func(t *testing.T, stream bool) {
		first := timedOut("T1")
		first.container = `{"id":"c1"}`
		server := newResumeServer(t, first, ended())

		mustCall(t, server.client(autoResume(3)), stream, messageParams(), option.WithJSONSet("container.skills", "s"),
			option.WithJSONSet("resumption", map[string]string{"type": "enabled", "extra": "e"}))

		resume := server.requireRequests(t, 2)[1]
		require.Equal(t, `{"skills":"s","id":"c1"}`, resume.field("container"))
		requireJSONEqual(t, resume.field("resumption"), `{"type":"enabled","extra":"e","token":"T1"}`)
	})
}

func TestBetaAutoResume_EachResumeHasTheRetriesOfTheClient(t *testing.T) {
	forEachRunner(t, func(t *testing.T, stream bool) {
		server := newResumeServer(t, failed(529), timedOut("T1"), failed(529), timedOut("T2"), failed(529), failed(529))

		_, err := call(server.client(autoResume(3), option.WithMaxRetries(1)), stream, messageParams())

		requireStatus(t, err, 529)
		var retryCounts []string
		for _, request := range server.requests() {
			retryCounts = append(retryCounts, request.header.Get("X-Stainless-Retry-Count"))
		}
		require.Equal(t, []string{"0", "1", "0", "1", "0", "1"}, retryCounts)
	})
}

func TestBetaAutoResume_RetriesAResumeWhoseBodyIsCutOff(t *testing.T) {
	cutOff := threadResponse{header: map[string]string{"retry-after-ms": "1"}, body: "{", cutOff: true}
	server := newResumeServer(t, timedOut("T1"), cutOff, ended())

	message := mustCall(t, server.client(autoResume(1), option.WithMaxRetries(1)), false, messageParams())

	requireContent(t, message, textAJSON, textEndJSON)
}

func TestBetaAutoResume_RunsMiddlewareOnEachRequest(t *testing.T) {
	forEachRunner(t, func(t *testing.T, stream bool) {
		server := newResumeServer(t, timedOut("T1"), failed(500), failed(400))
		seen := 0
		gateway := option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
			seen++
			req.URL.Host = server.Listener.Addr().String()
			req.Header.Del("Authorization")
			req.Header.Set("X-Api-Key", "gateway-key")
			return next(req)
		})

		_, err := call(server.client(option.WithBaseURL("http://client.invalid"), option.WithMaxRetries(1), gateway, autoResume(1)), stream, messageParams())

		require.Equal(t, 3, seen)
		for _, request := range server.requireRequests(t, 3) {
			require.Empty(t, request.header.Get("Authorization"))
			require.Equal(t, "gateway-key", request.header.Get("X-Api-Key"))
		}
		var apiErr *Error
		require.ErrorAs(t, err, &apiErr)
		require.NotContains(t, apiErr.Request.Header.Values("X-Api-Key"), "gateway-key")
	})
}

func TestBetaAutoResume_RenewsAnExpiredAccessToken(t *testing.T) {
	forEachRunner(t, func(t *testing.T, stream bool) {
		server := newResumeServer(t, timedOut("T1"), failed(http.StatusUnauthorized), ended())
		issued := 0
		credential := auth.WithAuthMiddleware(func(context.Context, string, func(*http.Request) (*http.Response, error)) (*auth.AccessToken, error) {
			issued++
			return &auth.AccessToken{Token: fmt.Sprint(issued), ExpiresAt: Ptr(time.Now())}, nil
		})

		mustCall(t, NewClient(option.WithBaseURL(server.URL), credential, autoResume(1)), stream, messageParams())

		requests := server.requireRequests(t, 3)
		require.Equal(t, "Bearer 2", requests[1].header.Get("Authorization"))
		require.Equal(t, "Bearer 3", requests[2].header.Get("Authorization"))
		requireResume(t, requests[2], "T1", partialJSON(textAJSON))
	})
}

func TestBetaAutoResume_EachRequestHasTheWholeTimeout(t *testing.T) {
	forEachRunner(t, func(t *testing.T, stream bool) {
		whileLive := autoResumeIf(func(resume ResumeContextForTest) bool { return resume.Request.Context().Err() == nil })
		server := newResumeServer(t, timedOut("T1"), timedOut("T2"), timedOut("T3"), ended())
		slow := option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
			time.Sleep(200 * time.Millisecond)
			return next(req)
		})

		message := mustCall(t, server.client(whileLive, slow), stream, messageParams(), option.WithRequestTimeout(500*time.Millisecond))

		require.Equal(t, BetaStopReasonEndTurn, message.StopReason)
		server.requireRequests(t, 4)
	})
}

func TestBetaAutoResume_OneSpanCoversTheTurn(t *testing.T) {
	forEachRunner(t, func(t *testing.T, stream bool) {
		server := newResumeServer(t, timedOut("T1"), ended())
		spans := tracetest.NewSpanRecorder()
		traced := option.WithTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans)))

		mustCall(t, server.client(autoResume(1), traced), stream, messageParams())

		require.Len(t, spans.Ended(), 1)
		require.Contains(t, spans.Ended()[0].Attributes(), attribute.Int("gen_ai.usage.output_tokens", 10))
	})
}

func TestBetaAutoResume_TheSpanOfACanceledCallKeepsTheLastStatus(t *testing.T) {
	spans := tracetest.NewSpanRecorder()
	traced := option.WithTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans)))
	ctx, cancel := context.WithCancel(context.Background())
	client := newResumeServer(t, failed(529)).client(autoResume(1), traced, option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		defer cancel()
		return next(req)
	}))

	_, err := client.Beta.Messages.New(ctx, messageParams())

	require.ErrorIs(t, err, context.Canceled)
	require.Contains(t, spans.Ended()[0].Attributes(), attribute.Int("http.response.status_code", 529))
}

func TestBetaAutoResume_ClosingTheStreamClosesTheResponse(t *testing.T) {
	server := newResumeServer(t, timedOut("T1"), heldStream(messageStartEvent("m2"), textStartEvent(0)))
	client := server.client(autoResume(3))
	stream := client.Beta.Messages.NewStreaming(context.Background(), messageParams())
	for range 5 {
		require.True(t, stream.Next())
	}

	require.NoError(t, stream.Close())

	server.Close()
}

func TestBetaAutoResume_ClosingTheStreamDuringAResumeEndsTheTurn(t *testing.T) {
	server := newResumeServer(t, timedOut("T1"), failed(429), ended())
	onResponse := func() {}
	client := server.client(autoResume(3), option.WithMaxRetries(1), option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		defer onResponse()
		return next(req)
	}))
	stream := client.Beta.Messages.NewStreaming(context.Background(), messageParams())
	onResponse = func() { stream.Close() }

	for stream.Next() {
	}

	server.requireRequests(t, 2)
	require.ErrorIs(t, stream.Err(), context.Canceled)
}

func TestBetaAutoResume_ACanceledStreamKeepsTheCauseUnchanged(t *testing.T) {
	client := newResumeServer(t, failed(400), heldStream(messageStartEvent("m2"))).client(autoResume(1))
	_, cause := call(client, false, messageParams())
	var apiErr *Error
	require.ErrorAs(t, cause, &apiErr)
	request := apiErr.Request
	ctx, cancel := context.WithCancelCause(context.Background())
	stream := client.Beta.Messages.NewStreaming(ctx, messageParams())
	defer stream.Close()
	require.True(t, stream.Next())

	cancel(cause)

	require.False(t, stream.Next())
	require.ErrorIs(t, stream.Err(), cause)
	require.ErrorIs(t, stream.Err(), context.Canceled)
	require.Same(t, request, apiErr.Request)
}

func TestBetaAutoResume_KeepsAResponseWhoseConnectionDropsAfterMessageStop(t *testing.T) {
	server := newResumeServer(t, cutOffStream(timedOut("T1").response(1).events), cutOffStream(ended().response(2).events))

	message, err := call(server.client(autoResume(1)), true, messageParams())

	require.ErrorIs(t, err, io.ErrUnexpectedEOF)
	require.Equal(t, BetaStopReasonEndTurn, message.StopReason)
	requireContent(t, message, textAJSON, textEndJSON)
}

func TestBetaAutoResume_AFailedResumeKeepsItsRequestAndResponse(t *testing.T) {
	forEachRunner(t, func(t *testing.T, stream bool) {
		server := newResumeServer(t, timedOut("T1"), failed(400))
		var response *http.Response

		_, err := call(server.client(autoResume(1)), stream, messageParams(), option.WithResponseInto(&response))

		var apiErr *Error
		require.ErrorAs(t, err, &apiErr)
		require.Contains(t, string(apiErr.DumpRequest(true)), `"token":"T1"`)
		if !stream {
			require.Same(t, apiErr.Response, response)
		}
	})
}
