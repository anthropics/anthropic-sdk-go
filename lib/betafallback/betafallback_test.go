package betafallback_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/lib/betafallback"
	"github.com/anthropics/anthropic-sdk-go/v2/lib/betaresumption"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// scriptedTransport returns canned JSON responses in order and records every
// request body it sees. Statuses and headers parallel responses; missing
// entries are 200.
type scriptedTransport struct {
	t         *testing.T
	responses []string
	statuses  []int
	headers   []http.Header
	bodies    []map[string]any
	betas     [][]string
	helpers   [][]string
	closed    []*bool // whether each response's body was closed
}

func (s *scriptedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	buf, err := io.ReadAll(req.Body)
	require.NoError(s.t, err)
	var body map[string]any
	require.NoError(s.t, json.Unmarshal(buf, &body))
	s.bodies = append(s.bodies, body)
	s.betas = append(s.betas, req.Header.Values("anthropic-beta"))
	s.helpers = append(s.helpers, req.Header.Values("x-stainless-helper"))
	require.NotEmpty(s.t, s.responses, "more requests than scripted responses")
	next := s.responses[0]
	s.responses = s.responses[1:]
	status := http.StatusOK
	if len(s.statuses) > 0 {
		status = s.statuses[0]
		s.statuses = s.statuses[1:]
	}
	header := http.Header{"Content-Type": []string{"application/json"}}
	if len(s.headers) > 0 {
		maps.Copy(header, s.headers[0])
		s.headers = s.headers[1:]
	}
	closed := new(bool)
	s.closed = append(s.closed, closed)
	return &http.Response{
		StatusCode: status,
		Header:     header,
		Body:       trackedBody{strings.NewReader(next), closed},
	}, nil
}

// trackedBody records that it was closed.
type trackedBody struct {
	io.Reader
	closed *bool
}

func (b trackedBody) Close() error {
	*b.closed = true
	return nil
}

func (s *scriptedTransport) models() []string {
	models := make([]string, len(s.bodies))
	for i, body := range s.bodies {
		models[i], _ = body["model"].(string)
	}
	return models
}

func messageResponse(model string) string {
	return fmt.Sprintf(`{
		"id": "msg_1", "type": "message", "role": "assistant", "model": %q,
		"content": [], "stop_reason": "end_turn", "stop_sequence": null,
		"usage": {"input_tokens": 1, "output_tokens": 1}
	}`, model)
}

// creditTokenBody is the decoded object form the middleware sends when it
// redeems a refusal's fallback_credit_token: best_effort mode, so a token-layer
// failure still serves the retry.
func creditTokenBody(token string) map[string]any {
	return map[string]any{"token": token, "mode": "best_effort"}
}

func refusalResponse(model string, creditToken any) string {
	token, _ := json.Marshal(creditToken)
	return fmt.Sprintf(`{
		"id": "msg_1", "type": "message", "role": "assistant", "model": %q,
		"content": [], "stop_reason": "refusal", "stop_sequence": null,
		"stop_details": {"type": "refusal", "category": null, "explanation": null,
			"fallback_credit_token": %s, "recommended_model": null},
		"usage": {"input_tokens": 1, "output_tokens": 1}
	}`, model, token)
}

func fallbackTestClient(t *testing.T, responses []string, middleware option.Middleware) (anthropic.Client, *scriptedTransport) {
	transport := &scriptedTransport{t: t, responses: responses}
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(&http.Client{Transport: transport}),
		option.WithMaxRetries(0),
		option.WithMiddleware(middleware),
	)
	return client, transport
}

// betaRequest returns the request that a middleware gets from a beta method
// that posts body to v1/messages.
func betaRequest(t *testing.T, body io.Reader) *http.Request {
	t.Helper()
	var req *http.Request
	err := requestconfig.ExecuteNewRequest(context.Background(), http.MethodPost, "v1/messages", body, nil,
		option.WithBaseURL("https://api.anthropic.com"),
		requestconfig.WithQualifiers(map[string]string{"beta": "true"}),
		option.WithMiddleware(func(sent *http.Request, _ option.MiddlewareNext) (*http.Response, error) {
			req = sent
			return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
		}),
	)
	require.NoError(t, err)
	return req
}

var fallbackTestParams = anthropic.BetaMessageNewParams{
	Model:     "primary-model",
	MaxTokens: 1024,
	Messages:  []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock("hi"))},
}

func TestRefusalFallbackMiddlewareRetriesWithFallbackParamsAndCreditToken(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{refusalResponse("primary-model", "credit-token"), messageResponse("fallback-model")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		),
	)

	message, err := client.Beta.Messages.New(context.Background(), fallbackTestParams)
	require.NoError(t, err)
	assert.Equal(t, anthropic.Model("fallback-model"), message.Model)
	assert.Equal(t, anthropic.BetaStopReasonEndTurn, message.StopReason)
	assert.Equal(t, []string{"primary-model", "fallback-model"}, transport.models())
	assert.Equal(t, creditTokenBody("credit-token"), transport.bodies[1]["fallback_credit_token"])
	_, hasToken := transport.bodies[0]["fallback_credit_token"]
	assert.False(t, hasToken)
}

func TestRefusalFallbackMiddlewareTagsTheOriginalAndFallbackRequests(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{refusalResponse("primary-model", "credit-token"), messageResponse("fallback-model")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		),
	)

	_, err := client.Beta.Messages.New(context.Background(), fallbackTestParams)
	require.NoError(t, err)
	assert.Equal(t, [][]string{
		{"fallback-refusal-middleware"},
		{"fallback-refusal-middleware"},
	}, transport.helpers)
}

func TestRefusalFallbackMiddlewareAppendsToAnExistingHelperTag(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{messageResponse("primary-model")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		),
	)

	_, err := client.Beta.Messages.New(context.Background(), fallbackTestParams,
		option.WithHeader("X-Stainless-Helper", "BetaToolRunner"))
	require.NoError(t, err)
	assert.Equal(t, [][]string{{"BetaToolRunner, fallback-refusal-middleware"}}, transport.helpers)
}

func TestRefusalFallbackMiddlewareDoesNotTagRequestsItPassesThrough(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{messageResponse("primary-model")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		),
	)

	// the GA surface is not applicable to this middleware
	_, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     "primary-model",
		MaxTokens: 1024,
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock("hi"))},
	})
	require.NoError(t, err)
	assert.Equal(t, [][]string{nil}, transport.helpers)
}

func TestRefusalFallbackMiddlewarePinsTheConversationToTheAcceptedFallback(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{refusalResponse("primary-model", nil), messageResponse("fallback-model"), messageResponse("fallback-model")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		),
	)

	conversation := betafallback.WithBetaFallbackState(&betafallback.BetaFallbackState{})
	_, err := client.Beta.Messages.New(context.Background(), fallbackTestParams, conversation)
	require.NoError(t, err)

	// The follow-up goes straight to the pinned fallback in a single request.
	_, err = client.Beta.Messages.New(context.Background(), fallbackTestParams, conversation)
	require.NoError(t, err)
	assert.Equal(t, []string{"primary-model", "fallback-model", "fallback-model"}, transport.models())
}

func TestRefusalFallbackMiddlewareKeepsSeparateConversationsIndependent(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{refusalResponse("primary-model", nil), messageResponse("fallback-model"), messageResponse("primary-model")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		),
	)

	_, err := client.Beta.Messages.New(context.Background(), fallbackTestParams,
		betafallback.WithBetaFallbackState(&betafallback.BetaFallbackState{}))
	require.NoError(t, err)

	_, err = client.Beta.Messages.New(context.Background(), fallbackTestParams,
		betafallback.WithBetaFallbackState(&betafallback.BetaFallbackState{}))
	require.NoError(t, err)
	assert.Equal(t, []string{"primary-model", "fallback-model", "primary-model"}, transport.models())
}

func TestRefusalFallbackMiddlewareLeavesAcceptedRequestsUntouched(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{messageResponse("primary-model")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		),
	)

	message, err := client.Beta.Messages.New(context.Background(), fallbackTestParams,
		betafallback.WithBetaFallbackState(&betafallback.BetaFallbackState{}))
	require.NoError(t, err)
	assert.Equal(t, anthropic.Model("primary-model"), message.Model)
	require.Len(t, transport.bodies, 1)
	_, hasToken := transport.bodies[0]["fallback_credit_token"]
	assert.False(t, hasToken)
}

func TestRefusalFallbackMiddlewareReportsEachHopThroughTheChain(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{
			refusalResponse("primary-model", "token-1"),
			refusalResponse("fallback-1", "token-2"),
			messageResponse("fallback-2"),
		},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-1"}, {Model: "fallback-2"}},
		),
	)

	message, err := client.Beta.Messages.New(context.Background(), fallbackTestParams)
	require.NoError(t, err)
	assert.Equal(t, anthropic.Model("fallback-2"), message.Model)
	assert.Equal(t, []string{"primary-model", "fallback-1", "fallback-2"}, transport.models())
	assert.Equal(t, creditTokenBody("token-1"), transport.bodies[1]["fallback_credit_token"])
	assert.Equal(t, creditTokenBody("token-2"), transport.bodies[2]["fallback_credit_token"])
}

func TestRefusalFallbackMiddlewareReturnsTheLastRefusalWhenTheChainIsExhausted(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{refusalResponse("primary-model", nil), refusalResponse("fallback-model", nil)},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		),
	)

	message, err := client.Beta.Messages.New(context.Background(), fallbackTestParams)
	require.NoError(t, err)
	assert.Equal(t, anthropic.BetaStopReasonRefusal, message.StopReason)
	assert.Equal(t, anthropic.Model("fallback-model"), message.Model)
	assert.Len(t, transport.bodies, 2)
}

func TestRefusalFallbackMiddlewareAppliesFallbackOverridesAndPreservesOtherFields(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{refusalResponse("primary-model", nil), messageResponse("fallback-model")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{
				Model:     "fallback-model",
				MaxTokens: anthropic.Int(2048),
				Thinking: anthropic.BetaFallbackParamThinkingUnion{
					OfDisabled: &anthropic.BetaThinkingConfigDisabledParam{},
				},
			}},
		),
	)

	params := fallbackTestParams
	params.InferenceGeo = anthropic.String("us")
	_, err := client.Beta.Messages.New(context.Background(), params)
	require.NoError(t, err)

	require.Len(t, transport.bodies, 2)
	retry := transport.bodies[1]
	assert.Equal(t, "fallback-model", retry["model"])
	assert.Equal(t, float64(2048), retry["max_tokens"])
	assert.Equal(t, map[string]any{"type": "disabled"}, retry["thinking"])
	assert.Equal(t, "us", retry["inference_geo"])
	assert.Equal(t, transport.bodies[0]["messages"], retry["messages"])
}

func TestRefusalFallbackMiddlewareNullOverrideUnsetsTheOriginalField(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{refusalResponse("primary-model", nil), messageResponse("fallback-model")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{
				Model:     "fallback-model",    // set: overrides the original
				MaxTokens: param.Null[int64](), // null: unsets the original
				// inference_geo absent: the original value is kept
			}},
		),
	)

	params := fallbackTestParams
	params.InferenceGeo = anthropic.String("us")
	_, err := client.Beta.Messages.New(context.Background(), params)
	require.NoError(t, err)

	require.Len(t, transport.bodies, 2)
	assert.Equal(t, float64(1024), transport.bodies[0]["max_tokens"])
	retry := transport.bodies[1]
	assert.Equal(t, "fallback-model", retry["model"])
	_, hasMaxTokens := retry["max_tokens"]
	assert.False(t, hasMaxTokens, "null override must remove the key, not send null or keep the original")
	assert.Equal(t, "us", retry["inference_geo"])
}

// betweenToolsParams spells the thinking config as raw JSON so the tests do
// not pin the variant's generated type name, which is still settling.
func betweenToolsParams() anthropic.BetaMessageNewParams {
	params := fallbackTestParams
	params.Thinking = param.Override[anthropic.BetaThinkingConfigParamUnion](json.RawMessage(`{"type":"between_tools"}`))
	return params
}

func TestRefusalFallbackMiddlewareDegradesBetweenToolsThinkingToDisabled(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{refusalResponse("primary-model", "credit-token"), messageResponse("fallback-model")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		),
	)

	_, err := client.Beta.Messages.New(context.Background(), betweenToolsParams())
	require.NoError(t, err)

	require.Len(t, transport.bodies, 2)
	assert.Equal(t, map[string]any{"type": "between_tools"}, transport.bodies[0]["thinking"])
	assert.Equal(t, map[string]any{"type": "disabled"}, transport.bodies[1]["thinking"])
}

func TestRefusalFallbackMiddlewareFallbackThinkingOverridesBetweenTools(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{refusalResponse("primary-model", "credit-token"), messageResponse("fallback-model")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{
				Model:    "fallback-model",
				Thinking: param.Override[anthropic.BetaFallbackParamThinkingUnion](json.RawMessage(`{"type":"between_tools"}`)),
			}},
		),
	)

	_, err := client.Beta.Messages.New(context.Background(), betweenToolsParams())
	require.NoError(t, err)

	require.Len(t, transport.bodies, 2)
	assert.Equal(t, map[string]any{"type": "between_tools"}, transport.bodies[1]["thinking"])
}

func TestRefusalFallbackMiddlewareEachHopPatchesTheOriginalParams(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{
			refusalResponse("primary-model", nil),
			refusalResponse("fallback-1", nil),
			messageResponse("fallback-2"),
		},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{
				{Model: "fallback-1", MaxTokens: anthropic.Int(2048), Speed: anthropic.BetaFallbackParamSpeedFast},
				{Model: "fallback-2"},
			},
		),
	)

	_, err := client.Beta.Messages.New(context.Background(), fallbackTestParams)
	require.NoError(t, err)

	require.Len(t, transport.bodies, 3)
	hop1, hop2 := transport.bodies[1], transport.bodies[2]
	assert.Equal(t, "fallback-1", hop1["model"])
	assert.Equal(t, float64(2048), hop1["max_tokens"])
	assert.Equal(t, "fast", hop1["speed"])
	// Hop 2 patches the original request, never hop 1's patched request.
	assert.Equal(t, "fallback-2", hop2["model"])
	assert.Equal(t, float64(1024), hop2["max_tokens"])
	_, hasSpeed := hop2["speed"]
	assert.False(t, hasSpeed, "hop 1's override must not leak into hop 2")
}

// outputConfigOverride builds an output_config overlay from raw subfields,
// since the typed effort field cannot spell an explicit null.
func outputConfigOverride(fields map[string]any) anthropic.BetaOutputConfigParam {
	var config anthropic.BetaOutputConfigParam
	config.SetExtraFields(fields)
	return config
}

func TestRefusalFallbackMiddlewareOutputConfigSubfieldsMergeOneLevelDeep(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{refusalResponse("primary-model", nil), messageResponse("fallback-model")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{
				Model: "fallback-model",
				// effort set: overrides; task_budget null: unset; format
				// absent: kept from the original.
				OutputConfig: outputConfigOverride(map[string]any{"effort": "high", "task_budget": nil}),
			}},
		),
	)

	params := fallbackTestParams
	params.OutputConfig = anthropic.BetaOutputConfigParam{
		Effort:     anthropic.BetaOutputConfigEffortLow,
		Format:     anthropic.BetaJSONOutputFormatParam{Schema: map[string]any{"type": "object"}},
		TaskBudget: anthropic.BetaTokenTaskBudgetParam{Total: 4096},
	}
	_, err := client.Beta.Messages.New(context.Background(), params)
	require.NoError(t, err)

	require.Len(t, transport.bodies, 2)
	original, retry := transport.bodies[0]["output_config"], transport.bodies[1]["output_config"]
	assert.Equal(t, "low", original.(map[string]any)["effort"])
	assert.Equal(t, map[string]any{
		"effort": "high",
		"format": original.(map[string]any)["format"],
	}, retry, "set subfields override, null subfields unset, absent subfields survive")
}

func TestRefusalFallbackMiddlewareNullOutputConfigUnsetsTheWholeObject(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{refusalResponse("primary-model", nil), messageResponse("fallback-model")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{
				Model:        "fallback-model",
				OutputConfig: param.NullStruct[anthropic.BetaOutputConfigParam](),
			}},
		),
	)

	params := fallbackTestParams
	params.OutputConfig = anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffortLow}
	_, err := client.Beta.Messages.New(context.Background(), params)
	require.NoError(t, err)

	require.Len(t, transport.bodies, 2)
	assert.Contains(t, transport.bodies[0], "output_config")
	assert.NotContains(t, transport.bodies[1], "output_config")
}

func TestRefusalFallbackMiddlewareOutputConfigCreatedWhenTheOriginalHasNone(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{refusalResponse("primary-model", nil), messageResponse("fallback-model")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{
				Model:        "fallback-model",
				OutputConfig: outputConfigOverride(map[string]any{"effort": "high", "task_budget": nil}),
			}},
		),
	)

	_, err := client.Beta.Messages.New(context.Background(), fallbackTestParams)
	require.NoError(t, err)

	require.Len(t, transport.bodies, 2)
	assert.NotContains(t, transport.bodies[0], "output_config")
	assert.Equal(t, map[string]any{"effort": "high"}, transport.bodies[1]["output_config"],
		"set subfields land, null subfields are dropped")
}

func TestRefusalFallbackMiddlewareDropsOutputConfigWhenNoSubfieldsRemain(t *testing.T) {
	for _, test := range []struct {
		name     string
		original *anthropic.BetaOutputConfigParam
	}{
		// The original object's only subfield is unset by the overlay: the
		// key must be dropped, never sent as {}.
		{"UnsetsEveryOriginalSubfield", &anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffortLow}},
		// No original object and the overlay's only subfield is null: no
		// key is added.
		{"OverlayOnAnAbsentOriginal", nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			client, transport := fallbackTestClient(t,
				[]string{refusalResponse("primary-model", nil), messageResponse("fallback-model")},
				betafallback.BetaRefusalFallbackMiddleware(
					[]anthropic.BetaFallbackParam{{
						Model:        "fallback-model",
						OutputConfig: outputConfigOverride(map[string]any{"effort": nil}),
					}},
				),
			)

			params := fallbackTestParams
			if test.original != nil {
				params.OutputConfig = *test.original
			}
			_, err := client.Beta.Messages.New(context.Background(), params)
			require.NoError(t, err)

			require.Len(t, transport.bodies, 2)
			assert.NotContains(t, transport.bodies[1], "output_config",
				"an output_config left with no subfields is dropped, not sent as {}")
		})
	}
}

func TestRefusalFallbackMiddlewareEachHopPatchesTheOriginalOutputConfig(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{
			refusalResponse("primary-model", nil),
			refusalResponse("fallback-1", nil),
			messageResponse("fallback-2"),
		},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{
				{Model: "fallback-1", OutputConfig: outputConfigOverride(map[string]any{"effort": "max", "task_budget": nil})},
				{Model: "fallback-2", OutputConfig: outputConfigOverride(map[string]any{"effort": "high"})},
			},
		),
	)

	params := fallbackTestParams
	params.OutputConfig = anthropic.BetaOutputConfigParam{
		Effort:     anthropic.BetaOutputConfigEffortLow,
		TaskBudget: anthropic.BetaTokenTaskBudgetParam{Total: 4096},
	}
	_, err := client.Beta.Messages.New(context.Background(), params)
	require.NoError(t, err)

	require.Len(t, transport.bodies, 3)
	budget := transport.bodies[0]["output_config"].(map[string]any)["task_budget"]
	assert.Equal(t, map[string]any{"effort": "max"}, transport.bodies[1]["output_config"])
	// Hop 2 patches the original output_config: task_budget (unset only by
	// hop 1) returns, and hop 1's effort does not leak.
	assert.Equal(t, map[string]any{"effort": "high", "task_budget": budget}, transport.bodies[2]["output_config"])
}

func TestBetaFallbackStateIsConcurrencySafe(t *testing.T) {
	state := &betafallback.BetaFallbackState{}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := 0; n < 100; n++ {
				state.SetIndex(i % 2)
				_ = state.Index()
			}
		}()
	}
	wg.Wait()
	assert.Contains(t, []int{0, 1}, state.Index())
}

func TestRefusalFallbackMiddlewareErrorsOnAPinPastTheConfiguredChain(t *testing.T) {
	// A pin past the chain means the state was shared with a different
	// middleware; erroring beats silently picking another model.
	client, _ := fallbackTestClient(t,
		[]string{messageResponse("fallback-model")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		),
	)

	stale := &betafallback.BetaFallbackState{}
	stale.SetIndex(1)
	_, err := client.Beta.Messages.New(context.Background(), fallbackTestParams,
		betafallback.WithBetaFallbackState(stale))
	require.ErrorContains(t, err, "out of range")
}

func TestRefusalFallbackMiddlewareSkipsRequestsItDoesNotApplyTo(t *testing.T) {
	middleware := betafallback.BetaRefusalFallbackMiddleware(
		[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
	)

	for _, test := range []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"streaming request", http.MethodPost, "/v1/messages", `{"model": "primary-model", "stream": true}`},
		{"count_tokens shape", http.MethodPost, "/v1/messages/count_tokens", `{"model": "primary-model", "messages": []}`},
		{"non-POST", http.MethodGet, "/v1/messages", `{"model": "primary-model"}`},
		{"non-JSON body", http.MethodPost, "/v1/messages", `not json`},
	} {
		t.Run(test.name, func(t *testing.T) {
			calls := 0
			req, err := http.NewRequest(test.method, "https://api.anthropic.com"+test.path, strings.NewReader(test.body))
			require.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")
			res, err := middleware(req, func(req *http.Request) (*http.Response, error) {
				calls++
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				assert.Equal(t, test.body, string(body))
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(refusalResponse("primary-model", nil))),
				}, nil
			})
			require.NoError(t, err)
			assert.Equal(t, 1, calls)
			assert.NotNil(t, res)
		})
	}
}

func TestRefusalFallbackMiddlewareErrorsWhenAFallbackHasNoModel(t *testing.T) {
	// A zero-model fallback merges to a no-op that silently re-sends the
	// refused request.
	middleware := betafallback.BetaRefusalFallbackMiddleware(
		[]anthropic.BetaFallbackParam{{MaxTokens: anthropic.Int(2048)}},
	)

	req := betaRequest(t, strings.NewReader(`{"model": "primary-model", "messages": [], "max_tokens": 16}`))
	req.Header.Set("Content-Type", "application/json")
	_, err := middleware(req, func(*http.Request) (*http.Response, error) {
		t.Fatal("request should not be sent")
		return nil, nil
	})
	require.ErrorContains(t, err, "fallbacks[0] has no model")

	// Requests the middleware would not handle are unaffected by the bad config.
	other, err := http.NewRequest(http.MethodGet, "https://api.anthropic.com/v1/models", nil)
	require.NoError(t, err)
	res, err := middleware(other, func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("{}"))}, nil
	})
	require.NoError(t, err)
	require.NotNil(t, res)

	// Streaming requests are handled too; the bad chain fails them just as
	// loudly.
	streaming := betaRequest(t, strings.NewReader(`{"model": "primary-model", "messages": [], "max_tokens": 16, "stream": true}`))
	streaming.Header.Set("Content-Type", "application/json")
	_, err = middleware(streaming, func(*http.Request) (*http.Response, error) {
		t.Fatal("request should not be sent")
		return nil, nil
	})
	require.ErrorContains(t, err, "fallbacks[0] has no model")
}

func TestRefusalFallbackMiddlewareWithAnEmptyChainDoesNotOptIntoTheBeta(t *testing.T) {
	// The opt-in changes what the server returns; an empty chain gets no
	// benefit from it.
	client, transport := fallbackTestClient(t,
		[]string{messageResponse("primary-model")},
		betafallback.BetaRefusalFallbackMiddleware(nil),
	)

	_, err := client.Beta.Messages.New(context.Background(), fallbackTestParams)
	require.NoError(t, err)
	require.Len(t, transport.betas, 1)
	assert.NotContains(t, transport.betas[0], string(anthropic.AnthropicBetaFallbackCredit2026_07_01))
}

func TestRefusalFallbackMiddlewareDropsAStaleCreditToken(t *testing.T) {
	// A token on the original params was minted for an earlier refusal; it
	// must not survive onto a retry whose refusal supplied none.
	client, transport := fallbackTestClient(t,
		[]string{refusalResponse("primary-model", nil), messageResponse("fallback-model")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		),
	)

	params := fallbackTestParams
	params.FallbackCreditToken = anthropic.BetaMessageNewParamsFallbackCreditTokenUnion{
		OfString: anthropic.String("stale-token"),
	}
	_, err := client.Beta.Messages.New(context.Background(), params)
	require.NoError(t, err)

	require.Len(t, transport.bodies, 2)
	assert.Equal(t, "stale-token", transport.bodies[0]["fallback_credit_token"])
	_, hasToken := transport.bodies[1]["fallback_credit_token"]
	assert.False(t, hasToken)
}

func TestRefusalFallbackMiddlewareRehydratesAPersistedPin(t *testing.T) {
	// A pin persisted by a previous process is restored with SetIndex and
	// readable with Index after the turn.
	client, transport := fallbackTestClient(t,
		[]string{refusalResponse("primary-model", nil), messageResponse("fallback-model"), messageResponse("fallback-model")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		),
	)

	state := &betafallback.BetaFallbackState{}
	assert.Equal(t, -1, state.Index())
	_, err := client.Beta.Messages.New(context.Background(), fallbackTestParams,
		betafallback.WithBetaFallbackState(state))
	require.NoError(t, err)
	assert.Equal(t, 0, state.Index())

	rehydrated := &betafallback.BetaFallbackState{}
	rehydrated.SetIndex(state.Index())
	_, err = client.Beta.Messages.New(context.Background(), fallbackTestParams,
		betafallback.WithBetaFallbackState(rehydrated))
	require.NoError(t, err)
	assert.Equal(t, []string{"primary-model", "fallback-model", "fallback-model"}, transport.models())

	reset := &betafallback.BetaFallbackState{}
	reset.SetIndex(-5)
	assert.Equal(t, -1, reset.Index())
}

func TestRefusalFallbackMiddlewareSendsTheTokenWithAllOverrides(t *testing.T) {
	// The server adjudicates what a redemption permits; the client always
	// attaches the token.
	client, transport := fallbackTestClient(t,
		[]string{
			refusalResponse("primary-model", "token-1"),
			refusalResponse("fallback-1", "token-2"),
			messageResponse("fallback-2"),
		},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{
				{Model: "fallback-1", Thinking: anthropic.BetaFallbackParamThinkingUnion{
					OfDisabled: &anthropic.BetaThinkingConfigDisabledParam{},
				}},
				{Model: "fallback-2", MaxTokens: anthropic.Int(2048)},
			},
		),
	)

	_, err := client.Beta.Messages.New(context.Background(), fallbackTestParams)
	require.NoError(t, err)
	require.Len(t, transport.bodies, 3)
	assert.Equal(t, creditTokenBody("token-1"), transport.bodies[1]["fallback_credit_token"], "the token rides with every override")
	assert.Equal(t, creditTokenBody("token-2"), transport.bodies[2]["fallback_credit_token"])
}

func TestRefusalFallbackMiddlewareErrorsWhenServerSideFallbacksAreRequested(t *testing.T) {
	// Only one chain can adjudicate refusals; erroring beats silently
	// picking one.
	client, transport := fallbackTestClient(t,
		[]string{refusalResponse("primary-model", "credit-token")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		),
	)

	params := fallbackTestParams
	params.Fallbacks = anthropic.BetaFallbacksParamUnion{
		OfBetaFallbackArray: []anthropic.BetaFallbackParam{{Model: "server-side-fallback"}},
	}
	_, err := client.Beta.Messages.New(context.Background(), params)
	require.ErrorContains(t, err, "Sending the `fallbacks:` request param is not supported when using the `BetaRefusalFallbackMiddleware` middleware. You should either remove the middleware and send `fallbacks:` with the `server-side-fallback-2026-07-01` beta header to let the API handle refusal fallbacks, or omit the `fallbacks:` param if you'd like the `BetaRefusalFallbackMiddleware` middleware to handle fallbacks on the client side.")
	assert.Empty(t, transport.bodies, "no request reaches the server")
}

func TestRefusalFallbackMiddlewareErrorsWhenResumptionIsEnabled(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{messageResponse("primary-model")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		),
	)
	ctx := context.Background()
	const want = "`BetaRefusalFallbackMiddleware` does not support `resumption`"

	params := fallbackTestParams
	params.Resumption = anthropic.BetaResumptionParamUnion{OfEnabled: &anthropic.BetaResumptionEnabledParam{}}
	_, err := client.Beta.Messages.New(ctx, params)
	require.ErrorContains(t, err, want)
	require.ErrorContains(t, client.Beta.Messages.NewStreaming(ctx, params).Err(), want)
	_, err = client.Beta.Messages.New(ctx, fallbackTestParams, betaresumption.WithResumes(1))
	require.ErrorContains(t, err, want)
	assert.Empty(t, transport.bodies, "no request reaches the server")

	params.Resumption = anthropic.BetaResumptionParamUnion{OfDisabled: anthropic.Ptr(anthropic.NewBetaResumptionDisabledParam())}
	_, err = client.Beta.Messages.New(ctx, params)
	require.NoError(t, err)
}

func TestRefusalFallbackMiddlewareRetriesARejectedTokenOnceWithoutIt(t *testing.T) {
	// The credit contract's documented recovery for a redemption-failure 400
	// is to retry without the token.
	rejection := `{"type": "error", "error": {"type": "invalid_request_error", "message": "fallback_credit_token: does not match"}}`
	transport := &scriptedTransport{t: t}
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(&http.Client{Transport: transport}),
		option.WithMaxRetries(0),
		option.WithMiddleware(betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		)),
	)
	transport.statuses = []int{http.StatusOK, http.StatusBadRequest, http.StatusOK}
	transport.responses = []string{
		refusalResponse("primary-model", "credit-token"),
		rejection,
		messageResponse("fallback-model"),
	}

	message, err := client.Beta.Messages.New(context.Background(), fallbackTestParams)
	require.NoError(t, err)
	assert.Equal(t, anthropic.Model("fallback-model"), message.Model)
	require.Len(t, transport.bodies, 3)
	assert.Equal(t, creditTokenBody("credit-token"), transport.bodies[1]["fallback_credit_token"])
	_, hasToken := transport.bodies[2]["fallback_credit_token"]
	assert.False(t, hasToken, "recovery retry must omit the token")
}

func TestRefusalFallbackMiddlewareSurfacesAnUnrelatedRejectionAfterOneResend(t *testing.T) {
	// The middleware cannot tell a token rejection from any other 400, so an
	// unrelated one costs one duplicate tokenless request.
	rejection := `{"type": "error", "error": {"type": "invalid_request_error", "message": "max_tokens: too large"}}`
	transport := &scriptedTransport{
		t:         t,
		responses: []string{refusalResponse("primary-model", "credit-token"), rejection, rejection},
		statuses:  []int{http.StatusOK, http.StatusBadRequest, http.StatusBadRequest},
	}
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(&http.Client{Transport: transport}),
		option.WithMaxRetries(0),
		option.WithMiddleware(betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		)),
	)

	_, err := client.Beta.Messages.New(context.Background(), fallbackTestParams)
	var apierr *anthropic.Error
	require.ErrorAs(t, err, &apierr)
	assert.Equal(t, http.StatusBadRequest, apierr.StatusCode)
	require.Len(t, transport.bodies, 3)
	_, hasToken := transport.bodies[2]["fallback_credit_token"]
	assert.False(t, hasToken, "the resend must omit the token")
}

func TestRefusalFallbackMiddlewareReentersTheChainWhenTheClientRetries(t *testing.T) {
	overloaded := `{"type": "error", "error": {"type": "overloaded_error", "message": "Overloaded"}}`
	transport := &scriptedTransport{
		t: t,
		responses: []string{
			refusalResponse("primary-model", "token-1"),
			overloaded,
			refusalResponse("primary-model", "token-2"),
			messageResponse("fallback-model"),
		},
		statuses: []int{http.StatusOK, 529, http.StatusOK, http.StatusOK},
		headers:  []http.Header{nil, {"Retry-After": []string{"0"}}},
	}
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(&http.Client{Transport: transport}),
		option.WithMaxRetries(1),
		option.WithMiddleware(betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		)),
	)

	message, err := client.Beta.Messages.New(context.Background(), fallbackTestParams)
	require.NoError(t, err)
	assert.Equal(t, anthropic.Model("fallback-model"), message.Model)
	assert.Equal(t, []string{"primary-model", "fallback-model", "primary-model", "fallback-model"}, transport.models())
	assert.Equal(t, creditTokenBody("token-1"), transport.bodies[1]["fallback_credit_token"])
	assert.Equal(t, creditTokenBody("token-2"), transport.bodies[3]["fallback_credit_token"], "the re-entered chain redeems the fresh token")
}

func TestRefusalFallbackMiddlewareReentersAtThePinWhenTheClientRetries(t *testing.T) {
	overloaded := `{"type": "error", "error": {"type": "overloaded_error", "message": "Overloaded"}}`
	transport := &scriptedTransport{
		t: t,
		responses: []string{
			refusalResponse("primary-model", "credit-token"),
			overloaded,
			messageResponse("fallback-model"),
		},
		statuses: []int{http.StatusOK, 529, http.StatusOK},
		headers:  []http.Header{nil, {"Retry-After": []string{"0"}}},
	}
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(&http.Client{Transport: transport}),
		option.WithMaxRetries(1),
		option.WithMiddleware(betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		)),
	)

	message, err := client.Beta.Messages.New(context.Background(), fallbackTestParams,
		betafallback.WithBetaFallbackState(&betafallback.BetaFallbackState{}))
	require.NoError(t, err)
	assert.Equal(t, anthropic.Model("fallback-model"), message.Model)
	assert.Equal(t, []string{"primary-model", "fallback-model", "fallback-model"}, transport.models())
	_, hasToken := transport.bodies[2]["fallback_credit_token"]
	assert.False(t, hasToken, "the pinned re-entry has no refusal to redeem")
}

func TestRefusalFallbackMiddlewareSkipsEncodedResponseBodies(t *testing.T) {
	// A still-encoded body (caller-set Accept-Encoding) can't be inspected;
	// pass it through.
	middleware := betafallback.BetaRefusalFallbackMiddleware(
		[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
	)

	calls := 0
	req := betaRequest(t, strings.NewReader(`{"model": "primary-model"}`))
	req.Header.Set("Content-Type", "application/json")
	res, err := middleware(req, func(*http.Request) (*http.Response, error) {
		calls++
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Encoding": []string{"gzip"}},
			Body:       io.NopCloser(strings.NewReader("\x1f\x8b not really gzip")),
		}, nil
	})
	require.NoError(t, err)
	assert.Equal(t, 1, calls)
	assert.NotNil(t, res)
}

func TestRefusalFallbackMiddlewareOptsEveryAttemptIntoTheCreditBeta(t *testing.T) {
	// Minting and redeeming both require the fallback-credit beta header;
	// installing the middleware is the opt-in.
	client, transport := fallbackTestClient(t,
		[]string{refusalResponse("primary-model", "credit-token"), messageResponse("fallback-model")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		),
	)

	_, err := client.Beta.Messages.New(context.Background(), fallbackTestParams)
	require.NoError(t, err)
	require.Len(t, transport.betas, 2)
	for i, betas := range transport.betas {
		assert.Contains(t, betas, string(anthropic.AnthropicBetaFallbackCredit2026_07_01), "request %d", i)
	}
}

func TestRefusalFallbackMiddlewareKeepsACallerSuppliedCreditBeta(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{messageResponse("primary-model")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		),
	)

	_, err := client.Beta.Messages.New(context.Background(), fallbackTestParams,
		option.WithHeaderAdd("anthropic-beta", string(anthropic.AnthropicBetaFallbackCredit2026_07_01)))
	require.NoError(t, err)
	require.Len(t, transport.betas, 1)
	assert.Equal(t, []string{string(anthropic.AnthropicBetaFallbackCredit2026_07_01)}, transport.betas[0])
}

func TestRefusalFallbackMiddlewareDoesNotAddTheBetaToPassthroughRequests(t *testing.T) {
	middleware := betafallback.BetaRefusalFallbackMiddleware(
		[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
	)

	req := betaRequest(t, strings.NewReader(`{"model": "primary-model", "stream": true}`))
	req.Header.Set("Content-Type", "application/json")
	_, err := middleware(req, func(seen *http.Request) (*http.Response, error) {
		assert.Empty(t, seen.Header.Values("anthropic-beta"))
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("{}"))}, nil
	})
	require.NoError(t, err)
}

func TestRefusalFallbackMiddlewarePassesErrorResponsesThrough(t *testing.T) {
	middleware := betafallback.BetaRefusalFallbackMiddleware(
		[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
	)

	calls := 0
	req := betaRequest(t, strings.NewReader(`{"model": "primary-model", "messages": [], "max_tokens": 16}`))
	req.Header.Set("Content-Type", "application/json")
	errorBody := `{"type": "error", "error": {"type": "invalid_request_error", "message": "nope"}}`
	res, err := middleware(req, func(*http.Request) (*http.Response, error) {
		calls++
		return &http.Response{
			StatusCode: http.StatusBadRequest,
			Body:       io.NopCloser(strings.NewReader(errorBody)),
		}, nil
	})
	require.NoError(t, err)
	assert.Equal(t, 1, calls)
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Equal(t, errorBody, string(body))
}

func TestRefusalFallbackMiddlewarePassesNonJSONContentTypesThroughUnread(t *testing.T) {
	middleware := betafallback.BetaRefusalFallbackMiddleware(
		[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
	)

	req := betaRequest(t, strings.NewReader("--boundary--"))
	req.Header.Set("Content-Type", "multipart/form-data; boundary=boundary")
	calls := 0
	_, err := middleware(req, func(seen *http.Request) (*http.Response, error) {
		calls++
		body, err := io.ReadAll(seen.Body)
		require.NoError(t, err)
		assert.Equal(t, "--boundary--", string(body))
		assert.Empty(t, seen.Header.Values("anthropic-beta"))
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("{}"))}, nil
	})
	require.NoError(t, err)
	assert.Equal(t, 1, calls)
}

// opaqueReader hides the concrete reader type so http.NewRequest cannot set
// GetBody, modeling requests built from plain io.Readers.
type opaqueReader struct{ io.Reader }

func TestRefusalFallbackMiddlewareWorksWithUnbufferableRequestBodies(t *testing.T) {
	middleware := betafallback.BetaRefusalFallbackMiddleware(
		[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
	)

	req := betaRequest(t, opaqueReader{strings.NewReader(`{"model": "primary-model", "max_tokens": 16, "messages": []}`)})
	require.Nil(t, req.GetBody, "test requires an unbufferable body")
	req.Header.Set("Content-Type", "application/json")

	var bodies []map[string]any
	responses := []string{refusalResponse("primary-model", "credit-token"), messageResponse("fallback-model")}
	res, err := middleware(req, func(seen *http.Request) (*http.Response, error) {
		buf, err := io.ReadAll(seen.Body)
		require.NoError(t, err)
		var body map[string]any
		require.NoError(t, json.Unmarshal(buf, &body))
		bodies = append(bodies, body)
		next := responses[0]
		responses = responses[1:]
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(next)),
		}, nil
	})
	require.NoError(t, err)
	require.Len(t, bodies, 2)
	assert.Equal(t, "fallback-model", bodies[1]["model"])
	assert.Equal(t, creditTokenBody("credit-token"), bodies[1]["fallback_credit_token"])
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Contains(t, string(body), "end_turn")
}

// fakePlatformTransform stands in for the Bedrock/Vertex adapters below user
// middleware: it moves the model from the body into the URL and "signs" the
// final body.
func fakePlatformTransform(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
	buf, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(buf, &body); err != nil {
		return nil, err
	}
	var model string
	_ = json.Unmarshal(body["model"], &model)
	delete(body, "model")
	rewritten, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	r := req.Clone(req.Context())
	r.URL.Path = "/model/" + model + "/invoke"
	r.Body = io.NopCloser(strings.NewReader(string(rewritten)))
	r.ContentLength = int64(len(rewritten))
	r.Header.Set("X-Fake-Signature", fmt.Sprintf("%x", sha256.Sum256(rewritten)))
	return next(r)
}

func TestRefusalFallbackMiddlewareRedirectsThroughAPlatformTransform(t *testing.T) {
	// The fallback middleware runs above the platform transform: its model
	// swap must redirect the attempt through the transform and the signature
	// must cover the rewritten body.
	var paths []string
	transport := &scriptedTransport{t: t, responses: []string{
		refusalResponse("primary-model", "credit-token"), messageResponse("fallback-model"),
	}}
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			paths = append(paths, req.URL.Path)
			sig := req.Header.Get("X-Fake-Signature")
			buf, err := io.ReadAll(req.Body)
			require.NoError(t, err)
			assert.Equal(t, fmt.Sprintf("%x", sha256.Sum256(buf)), sig, "signature must cover the body the middleware produced")
			req.Body = io.NopCloser(strings.NewReader(string(buf)))
			return transport.RoundTrip(req)
		})}),
		option.WithMaxRetries(0),
		option.WithMiddleware(
			betafallback.BetaRefusalFallbackMiddleware(
				[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
			),
			fakePlatformTransform,
		),
	)

	message, err := client.Beta.Messages.New(context.Background(), fallbackTestParams)
	require.NoError(t, err)
	assert.Equal(t, anthropic.Model("fallback-model"), message.Model)
	assert.Equal(t, []string{"/model/primary-model/invoke", "/model/fallback-model/invoke"}, paths)
	require.Len(t, transport.bodies, 2)
	_, hasModel := transport.bodies[1]["model"]
	assert.False(t, hasModel, "the transform moved the model out of the body")
	assert.Equal(t, creditTokenBody("credit-token"), transport.bodies[1]["fallback_credit_token"])
}

// roundTripFunc adapts a function to http.RoundTripper.
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestRefusalFallbackMiddlewareLeavesTokenCountingAloneEvenWhenPinned(t *testing.T) {
	// Token-counting bodies share model+messages but lack max_tokens; a
	// pinned state must not rewrite them.
	client, transport := fallbackTestClient(t,
		[]string{`{"input_tokens": 10}`},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model", MaxTokens: anthropic.Int(2048)}},
		),
	)

	state := &betafallback.BetaFallbackState{}
	state.SetIndex(0)
	_, err := client.Beta.Messages.CountTokens(context.Background(), anthropic.BetaMessageCountTokensParams{
		Model:    "primary-model",
		Messages: []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock("hi"))},
	}, betafallback.WithBetaFallbackState(state))
	require.NoError(t, err)
	require.Len(t, transport.bodies, 1)
	assert.Equal(t, "primary-model", transport.bodies[0]["model"], "pin must not rewrite token counting")
	_, hasMax := transport.bodies[0]["max_tokens"]
	assert.False(t, hasMax)
	assert.Empty(t, transport.betas[0])
}

func TestRefusalFallbackMiddlewareArmsTheCreditBetaOnEveryLeg(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{refusalResponse("primary-model", "credit-token"), messageResponse("fallback-model")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		),
	)

	_, err := client.Beta.Messages.New(context.Background(), fallbackTestParams)
	require.NoError(t, err)
	for i := range transport.betas {
		assert.Contains(t, transport.betas[i], "fallback-credit-2026-07-01", "request %d", i)
	}
}

func TestRefusalFallbackMiddlewareTrimsReplayedFallbackTurns(t *testing.T) {
	// A fallback block in replayed history is rejected by the server; the
	// request goes out with the turn trimmed.
	client, transport := fallbackTestClient(t,
		[]string{messageResponse("primary-model")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		),
	)

	history := []map[string]any{
		{"role": "user", "content": "hi"},
		{"role": "assistant", "content": []map[string]any{
			{"type": "fallback", "from": map[string]any{"model": "primary-model"}, "to": map[string]any{"model": "fallback-model"}},
			{"type": "text", "text": "answer"},
		}},
		{"role": "user", "content": "continue"},
	}
	_, err := client.Beta.Messages.New(context.Background(), fallbackTestParams,
		option.WithJSONSet("messages", history))
	require.NoError(t, err)
	assert.Equal(t, []string{"primary-model"}, transport.models(), "a fallback block does not pin")
	sent := transport.bodies[0]["messages"].([]any)
	for _, block := range sent[1].(map[string]any)["content"].([]any) {
		assert.NotEqual(t, "fallback", block.(map[string]any)["type"], "the fallback block is removed")
	}
}

func TestRefusalFallbackMiddlewareStandsDownOffTheBetaSurface(t *testing.T) {
	// The plain (non-beta) Messages surface gets stock behavior: one wire
	// request, no credit beta armed, the refusal surfaces verbatim.
	middleware := betafallback.BetaRefusalFallbackMiddleware(
		[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
	)
	req, err := http.NewRequest(http.MethodPost, "https://api.anthropic.com/v1/messages",
		strings.NewReader(`{"model": "primary-model", "messages": [], "max_tokens": 16}`))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	calls := 0
	res, err := middleware(req, func(seen *http.Request) (*http.Response, error) {
		calls++
		assert.Empty(t, seen.Header.Values("anthropic-beta"))
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(refusalResponse("primary-model", "credit-token"))),
		}, nil
	})
	require.NoError(t, err)
	assert.Equal(t, 1, calls)
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Contains(t, string(body), `"refusal"`)
}

func TestRefusalFallbackMiddlewareHandlesARequestWithTheBetaQualifier(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{refusalResponse("primary-model", "credit-token"), messageResponse("fallback-model")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		),
	)

	err := client.Post(context.Background(), "v1/messages", fallbackTestParams, nil,
		requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	require.NoError(t, err)
	assert.Equal(t, []string{"primary-model", "fallback-model"}, transport.models())
}

func TestRefusalFallbackMiddlewareIgnoresTheBetaQuery(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{refusalResponse("primary-model", "credit-token")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		),
	)

	err := client.Post(context.Background(), "v1/messages?beta=true", fallbackTestParams, nil)
	require.NoError(t, err)
	assert.Equal(t, []string{"primary-model"}, transport.models())
	assert.Equal(t, [][]string{nil}, transport.betas)
	assert.Equal(t, [][]string{nil}, transport.helpers)
}

func TestRefusalFallbackMiddlewarePrependsFallbackBlockWhenCallerArmedTheBeta(t *testing.T) {
	// A caller already opted into the credit beta sees the same stitched
	// envelope the server's own chain produces: a fallback boundary block
	// prepended to the serving hop's content.
	middleware := betafallback.BetaRefusalFallbackMiddleware(
		[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
	)
	req := betaRequest(t, strings.NewReader(`{"model": "primary-model", "messages": [], "max_tokens": 16}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("anthropic-beta", string(anthropic.AnthropicBetaFallbackCredit2026_07_01))

	served := `{
		"id": "msg_2", "type": "message", "role": "assistant", "model": "fallback-model",
		"content": [{"type": "text", "text": "served"}], "stop_reason": "end_turn",
		"stop_sequence": null, "usage": {"input_tokens": 1, "output_tokens": 1}
	}`
	responses := []string{refusalResponse("primary-model", "credit-token"), served}
	res, err := middleware(req, func(*http.Request) (*http.Response, error) {
		next := responses[0]
		responses = responses[1:]
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(next)),
		}, nil
	})
	require.NoError(t, err)
	buf, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	var message struct {
		Content []map[string]any `json:"content"`
	}
	require.NoError(t, json.Unmarshal(buf, &message))
	require.Len(t, message.Content, 2)
	assert.Equal(t, map[string]any{
		"type":    "fallback",
		"from":    map[string]any{"model": "primary-model"},
		"to":      map[string]any{"model": "fallback-model"},
		"trigger": map[string]any{"type": "refusal", "category": nil},
	}, message.Content[0])
	assert.Equal(t, "served", message.Content[1]["text"])
	assert.Equal(t, int64(len(buf)), res.ContentLength)
}

func TestRefusalFallbackMiddlewarePrependsFallbackBlockWhenMiddlewareArmedTheBeta(t *testing.T) {
	// The seam is unconditional: an auto-armed retry stitches the same
	// envelope a caller-armed one does.
	client, transport := fallbackTestClient(t,
		[]string{refusalResponse("primary-model", "credit-token"), `{
			"id": "msg_2", "type": "message", "role": "assistant", "model": "fallback-model",
			"content": [{"type": "text", "text": "served"}], "stop_reason": "end_turn",
			"stop_sequence": null, "usage": {"input_tokens": 1, "output_tokens": 1}
		}`},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		),
	)
	message, err := client.Beta.Messages.New(context.Background(), fallbackTestParams)
	require.NoError(t, err)
	require.Len(t, transport.bodies, 2)
	require.Len(t, message.Content, 2)
	assert.Equal(t, "fallback", string(message.Content[0].Type))
	assert.Equal(t, "served", message.Content[1].Text)
}

const hopRejection = `{"type": "error", "error": {"type": "api_error", "message": "rejected"}}`

const absent = "<absent>"

// speedKeys lists the speed each request body carried, absent for a body
// without the key.
func speedKeys(bodies []map[string]any) []any {
	speeds := make([]any, len(bodies))
	for i, body := range bodies {
		speeds[i] = absent
		if speed, ok := body["speed"]; ok {
			speeds[i] = speed
		}
	}
	return speeds
}

// hopShape is what the resends of one entry can shed from its body.
type hopShape struct {
	speed          any
	token, prefill bool
}

func hopShapes(bodies []map[string]any) []hopShape {
	shapes := make([]hopShape, len(bodies))
	for i, speed := range speedKeys(bodies) {
		_, token := bodies[i]["fallback_credit_token"]
		messages := bodies[i]["messages"].([]any)
		last := messages[len(messages)-1].(map[string]any)
		shapes[i] = hopShape{speed: speed, token: token, prefill: last["role"] == "assistant"}
	}
	return shapes
}

func withoutSpeed(body map[string]any) map[string]any {
	trimmed := maps.Clone(body)
	delete(trimmed, "speed")
	return trimmed
}

func TestRefusalFallbackMiddlewareResendsARateLimitedFastHopWithoutSpeed(t *testing.T) {
	for _, status := range []int{429, 529} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			client, transport := fallbackTestClient(t,
				[]string{refusalResponse("primary-model", "credit-token"), hopRejection, messageResponse("fallback-model")},
				betafallback.BetaRefusalFallbackMiddleware(
					[]anthropic.BetaFallbackParam{{Model: "fallback-model", MaxTokens: anthropic.Int(2048)}},
				),
			)
			transport.statuses = []int{http.StatusOK, status, http.StatusOK}
			params := fallbackTestParams
			params.Speed = anthropic.BetaMessageNewParamsSpeedFast

			message, err := client.Beta.Messages.New(context.Background(), params)

			require.NoError(t, err)
			require.Len(t, message.Content, 1)
			assert.Equal(t, anthropic.Model("fallback-model"), message.Content[0].AsFallback().To.Model)
			require.Len(t, transport.bodies, 3)
			assert.Equal(t, "fast", transport.bodies[1]["speed"])
			assert.Equal(t, creditTokenBody("credit-token"), transport.bodies[1]["fallback_credit_token"])
			assert.Equal(t, withoutSpeed(transport.bodies[1]), transport.bodies[2])
			assert.True(t, *transport.closed[1], "the rejected response's body is closed")
		})
	}
}

// keptSpeedTests script the statuses that the requests to a one-entry chain's
// fallback get, after the primary refused with a credit token, and the speed
// each of those requests must carry.
var keptSpeedTests = []struct {
	name        string
	speed       anthropic.BetaMessageNewParamsSpeed
	entrySpeed  anthropic.BetaFallbackParamSpeed
	hopStatuses []int
	wantSpeeds  []any
}{
	{"an entry with speed fast opts out", "fast", "fast", []int{429}, []any{"fast"}},
	{"a request without speed", "", "", []int{429}, []any{absent}},
	{"a standard request", "standard", "", []int{429}, []any{"standard"}},
	{"500", "fast", "", []int{500}, []any{"fast"}},
	{"400 only sheds the credit token", "fast", "", []int{400, 400}, []any{"fast", "fast"}},
}

func TestRefusalFallbackMiddlewareKeepsSpeedOnOtherFailedHops(t *testing.T) {
	for _, test := range keptSpeedTests {
		t.Run(test.name, func(t *testing.T) {
			client, transport := fallbackTestClient(t,
				append([]string{refusalResponse("primary-model", "credit-token")},
					slices.Repeat([]string{hopRejection}, len(test.hopStatuses))...),
				betafallback.BetaRefusalFallbackMiddleware(
					[]anthropic.BetaFallbackParam{{Model: "fallback-model", Speed: test.entrySpeed}},
				),
			)
			transport.statuses = append([]int{http.StatusOK}, test.hopStatuses...)
			params := fallbackTestParams
			params.Speed = test.speed

			_, err := client.Beta.Messages.New(context.Background(), params)

			var apierr *anthropic.Error
			require.ErrorAs(t, err, &apierr)
			assert.Equal(t, test.hopStatuses[0], apierr.StatusCode)
			assert.Equal(t, test.wantSpeeds, speedKeys(transport.bodies[1:]))
		})
	}
}

func TestRefusalFallbackMiddlewareSurfacesARejectedFastHopResend(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{refusalResponse("primary-model", "credit-token"), hopRejection, hopRejection},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-1"}, {Model: "fallback-2"}},
		),
	)
	transport.statuses = []int{http.StatusOK, http.StatusTooManyRequests, http.StatusTooManyRequests}
	params := fallbackTestParams
	params.Speed = anthropic.BetaMessageNewParamsSpeedFast

	_, err := client.Beta.Messages.New(context.Background(), params)

	var apierr *anthropic.Error
	require.ErrorAs(t, err, &apierr)
	assert.Equal(t, http.StatusTooManyRequests, apierr.StatusCode)
	assert.Equal(t, []string{"primary-model", "fallback-1", "fallback-1"}, transport.models())
	assert.Equal(t, []any{"fast", absent}, speedKeys(transport.bodies[1:]))
}

func TestRefusalFallbackMiddlewareDropsSpeedOncePerEntry(t *testing.T) {
	for _, test := range []struct {
		name        string
		hopStatuses []int
		want        []hopShape
	}{
		{"429 then 400", []int{429, 400, 200}, []hopShape{
			{speed: "fast", token: true},
			{speed: absent, token: true},
			{speed: absent},
		}},
		{"400 then 429", []int{400, 429, 200}, []hopShape{
			{speed: "fast", token: true},
			{speed: "fast"},
			{speed: absent},
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			client, transport := fallbackTestClient(t,
				[]string{refusalResponse("primary-model", "credit-token"), hopRejection, hopRejection, messageResponse("fallback-model")},
				betafallback.BetaRefusalFallbackMiddleware(
					[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
				),
			)
			transport.statuses = append([]int{http.StatusOK}, test.hopStatuses...)
			params := fallbackTestParams
			params.Speed = anthropic.BetaMessageNewParamsSpeedFast

			message, err := client.Beta.Messages.New(context.Background(), params)

			require.NoError(t, err)
			assert.Equal(t, anthropic.Model("fallback-model"), message.Model)
			assert.Equal(t, test.want, hopShapes(transport.bodies[1:]))
		})
	}
}

func TestRefusalFallbackMiddlewareStartsTheNextEntryFastAgain(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{
			refusalResponse("primary-model", "token-1"),
			hopRejection,
			refusalResponse("fallback-1", "token-2"),
			messageResponse("fallback-2"),
		},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-1"}, {Model: "fallback-2"}},
		),
	)
	transport.statuses = []int{http.StatusOK, http.StatusTooManyRequests, http.StatusOK, http.StatusOK}
	params := fallbackTestParams
	params.Speed = anthropic.BetaMessageNewParamsSpeedFast

	message, err := client.Beta.Messages.New(context.Background(), params)

	require.NoError(t, err)
	assert.Equal(t, anthropic.Model("fallback-2"), message.Model)
	assert.Equal(t, []string{"primary-model", "fallback-1", "fallback-1", "fallback-2"}, transport.models())
	assert.Equal(t, []any{"fast", absent, "fast"}, speedKeys(transport.bodies[1:]))
}

func TestRefusalFallbackMiddlewareResendsARateLimitedFastPinnedRequestWithoutSpeed(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{hopRejection, messageResponse("fallback-model")},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		),
	)
	transport.statuses = []int{http.StatusTooManyRequests, http.StatusOK}
	state := &betafallback.BetaFallbackState{}
	state.SetIndex(0)
	params := fallbackTestParams
	params.Speed = anthropic.BetaMessageNewParamsSpeedFast

	message, err := client.Beta.Messages.New(context.Background(), params,
		betafallback.WithBetaFallbackState(state))

	require.NoError(t, err)
	assert.Equal(t, anthropic.Model("fallback-model"), message.Model)
	require.Len(t, transport.bodies, 2)
	assert.Equal(t, "fallback-model", transport.bodies[0]["model"])
	assert.Equal(t, "fast", transport.bodies[0]["speed"])
	assert.Equal(t, withoutSpeed(transport.bodies[0]), transport.bodies[1])
	assert.True(t, *transport.closed[0], "the rejected response's body is closed")
}

func TestRefusalFallbackMiddlewareLeavesARateLimitedFastPrimaryAlone(t *testing.T) {
	client, transport := fallbackTestClient(t,
		[]string{hopRejection},
		betafallback.BetaRefusalFallbackMiddleware(
			[]anthropic.BetaFallbackParam{{Model: "fallback-model"}},
		),
	)
	transport.statuses = []int{http.StatusTooManyRequests}
	params := fallbackTestParams
	params.Speed = anthropic.BetaMessageNewParamsSpeedFast

	_, err := client.Beta.Messages.New(context.Background(), params)

	var apierr *anthropic.Error
	require.ErrorAs(t, err, &apierr)
	assert.Equal(t, http.StatusTooManyRequests, apierr.StatusCode)
	assert.Equal(t, []any{"fast"}, speedKeys(transport.bodies))
}
