package anthropic

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/apijson"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/respjson"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/ssestream"
	"github.com/anthropics/anthropic-sdk-go/v2/shared/constant"
)

// BetaMessageService contains methods and other services that help with
// interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaMessageService] method instead.
type BetaMessageService struct {
	Options []option.RequestOption
	Batches BetaMessageBatchService
}

// NewBetaMessageService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewBetaMessageService(opts ...option.RequestOption) (r BetaMessageService) {
	r = BetaMessageService{}
	r.Options = opts
	r.Batches = NewBetaMessageBatchService(opts...)
	return
}

// Send a structured list of input messages with text and/or image content, and the
// model will generate the next message in the conversation.
//
// The Messages API can be used for either single queries or stateless multi-turn
// conversations.
//
// Learn more about the Messages API in our
// [user guide](https://platform.claude.com/docs/en/get-started)
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeAvailableToolsLimitExceeded] (HTTP 400)
//   - [ErrorCodeClaudeCodeKeyCreatorNotMember] (HTTP 400)
//   - [ErrorCodeClaudeCodeVersionTooOld] (HTTP 400)
//   - [ErrorCodeCMEKKeyDisabled] (HTTP 400)
//   - [ErrorCodeCMEKKeyNetworkBlocked] (HTTP 400)
//   - [ErrorCodeCMEKNotApproved] (HTTP 400)
//   - [ErrorCodeCompactionBlockAmbiguous] (HTTP 400)
//   - [ErrorCodeCompactionBlockMisplaced] (HTTP 400)
//   - [ErrorCodeCompactionContentMismatch] (HTTP 400)
//   - [ErrorCodeCompactionIncompleteTurn] (HTTP 400)
//   - [ErrorCodeCompactionNothingToSummarize] (HTTP 400)
//   - [ErrorCodeCompactionSignatureInvalid] (HTTP 400)
//   - [ErrorCodeCompactionTooManyToolReferences] (HTTP 400)
//   - [ErrorCodeCompactionToolChangesMismatch] (HTTP 400)
//   - [ErrorCodeImageDimensionsTooLarge] (HTTP 400)
//   - [ErrorCodeInferenceGeoRequired] (HTTP 400)
//   - [ErrorCodeBetaMCPServerNameInvalid] (HTTP 400)
//   - [ErrorCodeMediaDownloadFailed] (HTTP 400)
//   - [ErrorCodeMediaProcessingFailed] (HTTP 400)
//   - [ErrorCodeOrganizationOnHold] (HTTP 400)
//   - [ErrorCodeOrganizationURLFetchDisabled] (HTTP 400)
//   - [ErrorCodeRequestBodyEncodingInvalid] (HTTP 400)
//   - [ErrorCodeRequestBodyEncodingUnsupported] (HTTP 400)
//   - [ErrorCodeRequestJSONValuesLimitExceeded] (HTTP 400)
//   - [ErrorCodeBetaResumptionRequestChanged] (HTTP 400)
//   - [ErrorCodeBetaResumptionTokenInvalid] (HTTP 400)
//   - [ErrorCodeBetaResumptionTokenRequired] (HTTP 400)
//   - [ErrorCodeBetaResumptionTokenUnusable] (HTTP 400)
//   - [ErrorCodeThreadAlreadyContinued] (HTTP 400)
//   - [ErrorCodeThreadContinueInFlight] (HTTP 400)
//   - [ErrorCodeThreadFingerprintMismatch] (HTTP 400)
//   - [ErrorCodeThreadUnsupportedRequest] (HTTP 400)
//   - [ErrorCodeToolNameConflict] (HTTP 400)
//   - [ErrorCodeToolReferenceUnresolved] (HTTP 400)
//   - [ErrorCodeUserProfileRequired] (HTTP 400)
//   - [ErrorCodeLinkedOrganizationBillingUnavailable] (HTTP 402)
//   - [ErrorCodeLinkedOrganizationSpendLimitReached] (HTTP 402)
//   - [ErrorCodeLinkedBillingRequired] (HTTP 403)
//   - [ErrorCodeBetaOrganizationMCPServersDisabled] (HTTP 403)
//   - [ErrorCodeOrganizationMediaURLsDisabled] (HTTP 403)
//   - [ErrorCodeUserProfileBillingNotAuthorized] (HTTP 403)
//   - [ErrorCodeUserProfileNotBillable] (HTTP 403)
//   - [ErrorCodeThreadNotFound] (HTTP 404)
//   - [ErrorCodeSkillReadBlockedUndecryptable] (HTTP 409)
//   - [ErrorCodeRequestBodyTooLargeAfterDecoding] (HTTP 413)
//   - [ErrorCodeContractSpendLimitReached] (HTTP 429)
//   - [ErrorCodeEnforcedSpendLimitReached] (HTTP 429)
//   - [ErrorCodeRampLimitExceeded] (HTTP 429)
//   - [ErrorCodeSchemaCompilationRateLimitExceeded] (HTTP 429)
//   - [ErrorCodeCMEKKeyUnreachable] (HTTP 503)
//   - [ErrorCodeStorageNotReady] (HTTP 503)
//   - [ErrorCodeCompactionUnavailable] (HTTP 529)
//   - [ErrorCodeBetaResumptionTokenCheckUnavailable] (HTTP 529)
//
// Note: If you choose to set a timeout for this request, we recommend 10 minutes.
func (r *BetaMessageService) New(ctx context.Context, params BetaMessageNewParams, opts ...option.RequestOption) (res *BetaMessage, err error) {
	opts = slices.Clip(opts)
	if len(params.Betas) > 0 {
		headerValues := make([]string, len(params.Betas))
		for i, v := range params.Betas {
			headerValues[i] = fmt.Sprintf("%v", v)
		}
		opts = append(opts, requestconfig.RequestOptionFunc(func(cfg *requestconfig.RequestConfig) error {
			cfg.Request.Header.Set("anthropic-beta", strings.Join(append(headerValues, cfg.Request.Header.Values("anthropic-beta")...), ","))
			return nil
		}))
	}
	if !param.IsOmitted(params.UserProfileID) {
		opts = append(opts, option.WithHeader("anthropic-user-profile-id", fmt.Sprintf("%v", params.UserProfileID.Value)))
	}
	if !param.IsOmitted(params.WorkspaceID) {
		opts = append(opts, option.WithHeader("anthropic-workspace-id", fmt.Sprintf("%v", params.WorkspaceID.Value)))
	}
	opts = append([]option.RequestOption{requestconfig.WithSpanRequestAttributes(params.spanAttributes)}, opts...)
	opts = slices.Concat(r.Options, opts)
	warnIfThinkingEnabled(params.Model, params.Thinking.OfEnabled != nil)

	// For non-streaming requests, calculate the appropriate timeout based on maxTokens
	// and check against model-specific limits
	timeout, timeoutErr := CalculateNonStreamingTimeout(int(params.MaxTokens), params.Model, opts)
	if timeoutErr != nil {
		return nil, timeoutErr
	}
	opts = append(opts, option.WithRequestTimeout(timeout))

	path := "v1/messages"
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.messages.create", "/v1/messages"), betaMessagesCreateSpan(params, &res))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	if err != nil {
		return nil, err
	}
	if dest, ok := outputFormatDest(params); ok {
		if parseErr := parseOutputContent(res, dest); parseErr != nil {
			return res, parseErr
		}
	}
	return res, err
}

// Send a structured list of input messages with text and/or image content, and the
// model will generate the next message in the conversation.
//
// The Messages API can be used for either single queries or stateless multi-turn
// conversations.
//
// Learn more about the Messages API in our
// [user guide](https://platform.claude.com/docs/en/get-started)
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeAvailableToolsLimitExceeded] (HTTP 400)
//   - [ErrorCodeClaudeCodeKeyCreatorNotMember] (HTTP 400)
//   - [ErrorCodeClaudeCodeVersionTooOld] (HTTP 400)
//   - [ErrorCodeCMEKKeyDisabled] (HTTP 400)
//   - [ErrorCodeCMEKKeyNetworkBlocked] (HTTP 400)
//   - [ErrorCodeCMEKNotApproved] (HTTP 400)
//   - [ErrorCodeCompactionBlockAmbiguous] (HTTP 400)
//   - [ErrorCodeCompactionBlockMisplaced] (HTTP 400)
//   - [ErrorCodeCompactionContentMismatch] (HTTP 400)
//   - [ErrorCodeCompactionIncompleteTurn] (HTTP 400)
//   - [ErrorCodeCompactionNothingToSummarize] (HTTP 400)
//   - [ErrorCodeCompactionSignatureInvalid] (HTTP 400)
//   - [ErrorCodeCompactionTooManyToolReferences] (HTTP 400)
//   - [ErrorCodeCompactionToolChangesMismatch] (HTTP 400)
//   - [ErrorCodeImageDimensionsTooLarge] (HTTP 400)
//   - [ErrorCodeInferenceGeoRequired] (HTTP 400)
//   - [ErrorCodeBetaMCPServerNameInvalid] (HTTP 400)
//   - [ErrorCodeMediaDownloadFailed] (HTTP 400)
//   - [ErrorCodeMediaProcessingFailed] (HTTP 400)
//   - [ErrorCodeOrganizationOnHold] (HTTP 400)
//   - [ErrorCodeOrganizationURLFetchDisabled] (HTTP 400)
//   - [ErrorCodeRequestBodyEncodingInvalid] (HTTP 400)
//   - [ErrorCodeRequestBodyEncodingUnsupported] (HTTP 400)
//   - [ErrorCodeRequestJSONValuesLimitExceeded] (HTTP 400)
//   - [ErrorCodeBetaResumptionRequestChanged] (HTTP 400)
//   - [ErrorCodeBetaResumptionTokenInvalid] (HTTP 400)
//   - [ErrorCodeBetaResumptionTokenRequired] (HTTP 400)
//   - [ErrorCodeBetaResumptionTokenUnusable] (HTTP 400)
//   - [ErrorCodeThreadAlreadyContinued] (HTTP 400)
//   - [ErrorCodeThreadContinueInFlight] (HTTP 400)
//   - [ErrorCodeThreadFingerprintMismatch] (HTTP 400)
//   - [ErrorCodeThreadUnsupportedRequest] (HTTP 400)
//   - [ErrorCodeToolNameConflict] (HTTP 400)
//   - [ErrorCodeToolReferenceUnresolved] (HTTP 400)
//   - [ErrorCodeUserProfileRequired] (HTTP 400)
//   - [ErrorCodeLinkedOrganizationBillingUnavailable] (HTTP 402)
//   - [ErrorCodeLinkedOrganizationSpendLimitReached] (HTTP 402)
//   - [ErrorCodeLinkedBillingRequired] (HTTP 403)
//   - [ErrorCodeBetaOrganizationMCPServersDisabled] (HTTP 403)
//   - [ErrorCodeOrganizationMediaURLsDisabled] (HTTP 403)
//   - [ErrorCodeUserProfileBillingNotAuthorized] (HTTP 403)
//   - [ErrorCodeUserProfileNotBillable] (HTTP 403)
//   - [ErrorCodeThreadNotFound] (HTTP 404)
//   - [ErrorCodeSkillReadBlockedUndecryptable] (HTTP 409)
//   - [ErrorCodeRequestBodyTooLargeAfterDecoding] (HTTP 413)
//   - [ErrorCodeContractSpendLimitReached] (HTTP 429)
//   - [ErrorCodeEnforcedSpendLimitReached] (HTTP 429)
//   - [ErrorCodeRampLimitExceeded] (HTTP 429)
//   - [ErrorCodeSchemaCompilationRateLimitExceeded] (HTTP 429)
//   - [ErrorCodeCMEKKeyUnreachable] (HTTP 503)
//   - [ErrorCodeStorageNotReady] (HTTP 503)
//   - [ErrorCodeCompactionUnavailable] (HTTP 529)
//   - [ErrorCodeBetaResumptionTokenCheckUnavailable] (HTTP 529)
//
// Note: If you choose to set a timeout for this request, we recommend 10 minutes.
func (r *BetaMessageService) NewStreaming(ctx context.Context, params BetaMessageNewParams, opts ...option.RequestOption) (stream *ssestream.Stream[BetaRawMessageStreamEventUnion]) {
	var (
		raw *http.Response
		err error
	)
	opts = slices.Clip(opts)
	if len(params.Betas) > 0 {
		headerValues := make([]string, len(params.Betas))
		for i, v := range params.Betas {
			headerValues[i] = fmt.Sprintf("%v", v)
		}
		opts = append(opts, requestconfig.RequestOptionFunc(func(cfg *requestconfig.RequestConfig) error {
			cfg.Request.Header.Set("anthropic-beta", strings.Join(append(headerValues, cfg.Request.Header.Values("anthropic-beta")...), ","))
			return nil
		}))
	}
	if !param.IsOmitted(params.UserProfileID) {
		opts = append(opts, option.WithHeader("anthropic-user-profile-id", fmt.Sprintf("%v", params.UserProfileID.Value)))
	}
	if !param.IsOmitted(params.WorkspaceID) {
		opts = append(opts, option.WithHeader("anthropic-workspace-id", fmt.Sprintf("%v", params.WorkspaceID.Value)))
	}
	opts = append([]option.RequestOption{requestconfig.WithSpanRequestAttributes(params.spanAttributes)}, opts...)
	opts = slices.Concat(r.Options, opts)
	warnIfThinkingEnabled(params.Model, params.Thinking.OfEnabled != nil)
	opts = append(opts, option.WithJSONSet("stream", true))
	opts = append(opts, requestconfig.WithStreamingMiddleware())
	path := "v1/messages"
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.messages.create", "/v1/messages"), betaMessagesCreateSpan(params, nil))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &raw, opts...)
	return ssestream.NewStream[BetaRawMessageStreamEventUnion](ssestream.NewDecoder(raw), err)
}

// Count the number of tokens in a Message.
//
// The Token Count API can be used to count the number of tokens in a Message,
// including tools, images, and documents, without creating it.
//
// Learn more about token counting in our
// [user guide](https://platform.claude.com/docs/en/build-with-claude/token-counting)
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeAvailableToolsLimitExceeded] (HTTP 400)
//   - [ErrorCodeClaudeCodeKeyCreatorNotMember] (HTTP 400)
//   - [ErrorCodeCompactionBlockAmbiguous] (HTTP 400)
//   - [ErrorCodeCompactionBlockMisplaced] (HTTP 400)
//   - [ErrorCodeCompactionContentMismatch] (HTTP 400)
//   - [ErrorCodeCompactionNothingToSummarize] (HTTP 400)
//   - [ErrorCodeCompactionSignatureInvalid] (HTTP 400)
//   - [ErrorCodeCompactionToolChangesMismatch] (HTTP 400)
//   - [ErrorCodeDocumentTextLimitExceeded] (HTTP 400)
//   - [ErrorCodeBetaMCPServerNameInvalid] (HTTP 400)
//   - [ErrorCodeMediaProcessingFailed] (HTTP 400)
//   - [ErrorCodeOrganizationOnHold] (HTTP 400)
//   - [ErrorCodeOrganizationURLFetchDisabled] (HTTP 400)
//   - [ErrorCodeRequestBodyEncodingInvalid] (HTTP 400)
//   - [ErrorCodeRequestBodyEncodingUnsupported] (HTTP 400)
//   - [ErrorCodeRequestJSONValuesLimitExceeded] (HTTP 400)
//   - [ErrorCodeBetaResumptionRequestChanged] (HTTP 400)
//   - [ErrorCodeBetaResumptionTokenInvalid] (HTTP 400)
//   - [ErrorCodeBetaResumptionTokenRequired] (HTTP 400)
//   - [ErrorCodeBetaResumptionTokenUnusable] (HTTP 400)
//   - [ErrorCodeToolNameConflict] (HTTP 400)
//   - [ErrorCodeToolReferenceUnresolved] (HTTP 400)
//   - [ErrorCodeBetaOrganizationMCPServersDisabled] (HTTP 403)
//   - [ErrorCodeOrganizationMediaURLsDisabled] (HTTP 403)
//   - [ErrorCodeRequestBodyTooLargeAfterDecoding] (HTTP 413)
//   - [ErrorCodeEnforcedSpendLimitReached] (HTTP 429)
//   - [ErrorCodeCompactionUnavailable] (HTTP 529)
//   - [ErrorCodeBetaResumptionTokenCheckUnavailable] (HTTP 529)
func (r *BetaMessageService) CountTokens(ctx context.Context, params BetaMessageCountTokensParams, opts ...option.RequestOption) (res *BetaMessageTokensCount, err error) {
	opts = slices.Clip(opts)
	if len(params.Betas) > 0 {
		headerValues := make([]string, len(params.Betas))
		for i, v := range params.Betas {
			headerValues[i] = fmt.Sprintf("%v", v)
		}
		opts = append(opts, requestconfig.RequestOptionFunc(func(cfg *requestconfig.RequestConfig) error {
			cfg.Request.Header.Set("anthropic-beta", strings.Join(append(headerValues, cfg.Request.Header.Values("anthropic-beta")...), ","))
			return nil
		}))
	}
	if !param.IsOmitted(params.UserProfileID) {
		opts = append(opts, option.WithHeader("anthropic-user-profile-id", fmt.Sprintf("%v", params.UserProfileID.Value)))
	}
	if !param.IsOmitted(params.WorkspaceID) {
		opts = append(opts, option.WithHeader("anthropic-workspace-id", fmt.Sprintf("%v", params.WorkspaceID.Value)))
	}
	opts = append([]option.RequestOption{requestconfig.WithSpanRequestAttributes(params.spanAttributes)}, opts...)
	opts = slices.Concat(r.Options, opts)
	path := "v1/messages/count_tokens"
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.messages.count_tokens", "/v1/messages/count_tokens"))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Token usage for an advisor sub-inference iteration.
type BetaAdvisorMessageIterationUsage struct {
	// Breakdown of cached tokens by TTL
	CacheCreation BetaCacheCreation `json:"cache_creation" api:"required"`
	// The number of input tokens used to create the cache entry.
	CacheCreationInputTokens int64 `json:"cache_creation_input_tokens" api:"required"`
	// The number of input tokens read from the cache.
	CacheReadInputTokens int64 `json:"cache_read_input_tokens" api:"required"`
	// The number of input tokens which were used.
	InputTokens int64 `json:"input_tokens" api:"required"`
	// The model that will complete your prompt.
	//
	// See [models](https://docs.anthropic.com/en/docs/models-overview) for additional
	// details and options.
	Model Model `json:"model" api:"required"`
	// The number of output tokens which were used.
	OutputTokens int64 `json:"output_tokens" api:"required"`
	// Usage for an advisor sub-inference iteration
	Type constant.AdvisorMessage `json:"type" default:"advisor_message"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CacheCreation            respjson.Field
		CacheCreationInputTokens respjson.Field
		CacheReadInputTokens     respjson.Field
		InputTokens              respjson.Field
		Model                    respjson.Field
		OutputTokens             respjson.Field
		Type                     respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

type BetaAdvisorRedactedResultBlock struct {
	// Opaque blob containing the advisor's output. Round-trip verbatim; do not inspect
	// or modify.
	EncryptedContent string `json:"encrypted_content" api:"required"`
	// The advisor sub-inference's stop reason (same values as the top-level message
	// `stop_reason`).
	StopReason string                         `json:"stop_reason" api:"required"`
	Type       constant.AdvisorRedactedResult `json:"type" default:"advisor_redacted_result"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EncryptedContent respjson.Field
		StopReason       respjson.Field
		Type             respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// The properties EncryptedContent, Type are required.
type BetaAdvisorRedactedResultBlockParam struct {
	// Opaque blob produced by a prior response; must be round-tripped verbatim.
	EncryptedContent string            `json:"encrypted_content" api:"required"`
	StopReason       param.Opt[string] `json:"stop_reason,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "advisor_redacted_result".
	Type constant.AdvisorRedactedResult `json:"type" default:"advisor_redacted_result"`
	paramObj
}

type BetaAdvisorResultBlock struct {
	// The advisor sub-inference's stop reason (same values as the top-level message
	// `stop_reason`). `max_tokens` indicates the advisor's output was truncated at the
	// tool's `max_tokens` value or the advisor model's policy cap.
	StopReason string                 `json:"stop_reason" api:"required"`
	Text       string                 `json:"text" api:"required"`
	Type       constant.AdvisorResult `json:"type" default:"advisor_result"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		StopReason  respjson.Field
		Text        respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The properties Text, Type are required.
type BetaAdvisorResultBlockParam struct {
	Text       string            `json:"text" api:"required"`
	StopReason param.Opt[string] `json:"stop_reason,omitzero"`
	// This field can be elided, and will marshal its zero value as "advisor_result".
	Type constant.AdvisorResult `json:"type" default:"advisor_result"`
	paramObj
}

type BetaAdvisorTool20260301 struct {
	// The model that will complete your prompt.
	//
	// See [models](https://docs.anthropic.com/en/docs/models-overview) for additional
	// details and options.
	Model Model `json:"model" api:"required"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.Advisor         `json:"name" default:"advisor"`
	Type constant.Advisor20260301 `json:"type" default:"advisor_20260301"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// Caching for the advisor's own prompt. When set, each advisor call writes a cache
	// entry at the given TTL so subsequent calls in the same conversation read the
	// stable prefix. When omitted, the advisor prompt is not cached.
	Caching BetaCacheControlEphemeral `json:"caching" api:"nullable"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading bool `json:"defer_loading"`
	// Bounds the advisor's total output (thinking + text) per call. When the advisor
	// hits this cap, the returned advisor_result or advisor_redacted_result block
	// carries stop_reason='max_tokens', and a truncation note is appended to the
	// advice text the worker model sees (inside the encrypted blob in redacted mode).
	// When set, the API also passes the advisor its remaining-token budget, so the
	// advisor shapes its output toward the cap. When omitted, the advisor model's
	// default output cap applies and the API doesn't pass a budget.
	MaxTokens int64 `json:"max_tokens" api:"nullable"`
	// Maximum number of times the tool can be used in the API request.
	MaxUses int64 `json:"max_uses" api:"nullable"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Model          respjson.Field
		Name           respjson.Field
		Type           respjson.Field
		AllowedCallers respjson.Field
		CacheControl   respjson.Field
		Caching        respjson.Field
		DeferLoading   respjson.Field
		MaxTokens      respjson.Field
		MaxUses        respjson.Field
		Strict         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// The properties Model, Name, Type are required.
type BetaAdvisorTool20260301Param struct {
	// The model that will complete your prompt.
	//
	// See [models](https://docs.anthropic.com/en/docs/models-overview) for additional
	// details and options.
	Model Model `json:"model,omitzero" api:"required"`
	// Bounds the advisor's total output (thinking + text) per call. When the advisor
	// hits this cap, the returned advisor_result or advisor_redacted_result block
	// carries stop_reason='max_tokens', and a truncation note is appended to the
	// advice text the worker model sees (inside the encrypted blob in redacted mode).
	// When set, the API also passes the advisor its remaining-token budget, so the
	// advisor shapes its output toward the cap. When omitted, the advisor model's
	// default output cap applies and the API doesn't pass a budget.
	MaxTokens param.Opt[int64] `json:"max_tokens,omitzero"`
	// Maximum number of times the tool can be used in the API request.
	MaxUses param.Opt[int64] `json:"max_uses,omitzero"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// Caching for the advisor's own prompt. When set, each advisor call writes a cache
	// entry at the given TTL so subsequent calls in the same conversation read the
	// stable prefix. When omitted, the advisor prompt is not cached.
	Caching BetaCacheControlEphemeralParam `json:"caching,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as "advisor".
	Name constant.Advisor `json:"name" default:"advisor"`
	// This field can be elided, and will marshal its zero value as "advisor_20260301".
	Type constant.Advisor20260301 `json:"type" default:"advisor_20260301"`
	paramObj
}

type BetaAdvisorToolResultBlock struct {
	Content   BetaAdvisorToolResultBlockContentUnion `json:"content" api:"required"`
	ToolUseID string                                 `json:"tool_use_id" api:"required"`
	Type      constant.AdvisorToolResult             `json:"type" default:"advisor_tool_result"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content     respjson.Field
		ToolUseID   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// BetaAdvisorToolResultBlockContentUnion contains all possible properties and
// values from [BetaAdvisorToolResultErrorObject], [BetaAdvisorResultBlock],
// [BetaAdvisorRedactedResultBlock].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaAdvisorToolResultBlockContentUnion struct {
	// This field is from variant [BetaAdvisorToolResultErrorObject].
	ErrorCode  BetaAdvisorToolResultErrorObjectErrorCode `json:"error_code"`
	Type       string                                    `json:"type"`
	StopReason string                                    `json:"stop_reason"`
	// This field is from variant [BetaAdvisorResultBlock].
	Text string `json:"text"`
	// This field is from variant [BetaAdvisorRedactedResultBlock].
	EncryptedContent string `json:"encrypted_content"`
	JSON             struct {
		ErrorCode        respjson.Field
		Type             respjson.Field
		StopReason       respjson.Field
		Text             respjson.Field
		EncryptedContent respjson.Field
		raw              string
	} `json:"-"`
}

// The properties Content, ToolUseID, Type are required.
type BetaAdvisorToolResultBlockParam struct {
	Content   BetaAdvisorToolResultBlockParamContentUnion `json:"content,omitzero" api:"required"`
	ToolUseID string                                      `json:"tool_use_id" api:"required"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "advisor_tool_result".
	Type constant.AdvisorToolResult `json:"type" default:"advisor_tool_result"`
	paramObj
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaAdvisorToolResultBlockParamContentUnion struct {
	OfRequestAdvisorToolResultError     *BetaAdvisorToolResultErrorParam     `json:",omitzero,inline"`
	OfRequestAdvisorResultBlock         *BetaAdvisorResultBlockParam         `json:",omitzero,inline"`
	OfRequestAdvisorRedactedResultBlock *BetaAdvisorRedactedResultBlockParam `json:",omitzero,inline"`
	paramUnion
}

type BetaAdvisorToolResultErrorObject struct {
	// Any of "max_uses_exceeded", "prompt_too_long", "too_many_requests",
	// "overloaded", "unavailable", "execution_time_exceeded", "model_not_found".
	ErrorCode BetaAdvisorToolResultErrorObjectErrorCode `json:"error_code" api:"required"`
	Type      constant.AdvisorToolResultError           `json:"type" default:"advisor_tool_result_error"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ErrorCode   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaAdvisorToolResultErrorObjectErrorCode string

const (
	BetaAdvisorToolResultErrorObjectErrorCodeMaxUsesExceeded       BetaAdvisorToolResultErrorObjectErrorCode = "max_uses_exceeded"
	BetaAdvisorToolResultErrorObjectErrorCodePromptTooLong         BetaAdvisorToolResultErrorObjectErrorCode = "prompt_too_long"
	BetaAdvisorToolResultErrorObjectErrorCodeTooManyRequests       BetaAdvisorToolResultErrorObjectErrorCode = "too_many_requests"
	BetaAdvisorToolResultErrorObjectErrorCodeOverloaded            BetaAdvisorToolResultErrorObjectErrorCode = "overloaded"
	BetaAdvisorToolResultErrorObjectErrorCodeUnavailable           BetaAdvisorToolResultErrorObjectErrorCode = "unavailable"
	BetaAdvisorToolResultErrorObjectErrorCodeExecutionTimeExceeded BetaAdvisorToolResultErrorObjectErrorCode = "execution_time_exceeded"
	BetaAdvisorToolResultErrorObjectErrorCodeModelNotFound         BetaAdvisorToolResultErrorObjectErrorCode = "model_not_found"
)

// The properties ErrorCode, Type are required.
type BetaAdvisorToolResultErrorParam struct {
	// Any of "max_uses_exceeded", "prompt_too_long", "too_many_requests",
	// "overloaded", "unavailable", "execution_time_exceeded", "model_not_found".
	ErrorCode BetaAdvisorToolResultErrorParamErrorCode `json:"error_code,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "advisor_tool_result_error".
	Type constant.AdvisorToolResultError `json:"type" default:"advisor_tool_result_error"`
	paramObj
}

type BetaAdvisorToolResultErrorParamErrorCode string

const (
	BetaAdvisorToolResultErrorParamErrorCodeMaxUsesExceeded       BetaAdvisorToolResultErrorParamErrorCode = "max_uses_exceeded"
	BetaAdvisorToolResultErrorParamErrorCodePromptTooLong         BetaAdvisorToolResultErrorParamErrorCode = "prompt_too_long"
	BetaAdvisorToolResultErrorParamErrorCodeTooManyRequests       BetaAdvisorToolResultErrorParamErrorCode = "too_many_requests"
	BetaAdvisorToolResultErrorParamErrorCodeOverloaded            BetaAdvisorToolResultErrorParamErrorCode = "overloaded"
	BetaAdvisorToolResultErrorParamErrorCodeUnavailable           BetaAdvisorToolResultErrorParamErrorCode = "unavailable"
	BetaAdvisorToolResultErrorParamErrorCodeExecutionTimeExceeded BetaAdvisorToolResultErrorParamErrorCode = "execution_time_exceeded"
	BetaAdvisorToolResultErrorParamErrorCodeModelNotFound         BetaAdvisorToolResultErrorParamErrorCode = "model_not_found"
)

func NewBetaAllThinkingTurnsParam() BetaAllThinkingTurnsParam {
	return BetaAllThinkingTurnsParam{
		Type: "all",
	}
}

// This struct has a constant value, construct it with
// [NewBetaAllThinkingTurnsParam].
type BetaAllThinkingTurnsParam struct {
	Type constant.All `json:"type" default:"all"`
	paramObj
}

// The properties Content, Role are required.
type BetaAssistantMessageParam struct {
	Content []BetaContentBlockParamUnion `json:"content,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "assistant".
	Role constant.Assistant `json:"role" default:"assistant"`
	paramObj
}

type BetaBase64ImageSource struct {
	Data string `json:"data" api:"required" format:"byte"`
	// Any of "image/jpeg", "image/png", "image/gif", "image/webp".
	MediaType BetaBase64ImageSourceMediaType `json:"media_type" api:"required"`
	Type      constant.Base64                `json:"type" default:"base64"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		MediaType   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBase64ImageSourceMediaType string

const (
	BetaBase64ImageSourceMediaTypeImageJPEG BetaBase64ImageSourceMediaType = "image/jpeg"
	BetaBase64ImageSourceMediaTypeImagePNG  BetaBase64ImageSourceMediaType = "image/png"
	BetaBase64ImageSourceMediaTypeImageGIF  BetaBase64ImageSourceMediaType = "image/gif"
	BetaBase64ImageSourceMediaTypeImageWebP BetaBase64ImageSourceMediaType = "image/webp"
)

// The properties Data, MediaType, Type are required.
type BetaBase64ImageSourceParam struct {
	Data string `json:"data" api:"required" format:"byte"`
	// Any of "image/jpeg", "image/png", "image/gif", "image/webp".
	MediaType BetaBase64ImageSourceMediaType `json:"media_type,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "base64".
	Type constant.Base64 `json:"type" default:"base64"`
	paramObj
}

type BetaBase64PDFSource struct {
	Data      string                  `json:"data" api:"required" format:"byte"`
	MediaType constant.ApplicationPDF `json:"media_type" default:"application/pdf"`
	Type      constant.Base64         `json:"type" default:"base64"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		MediaType   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The properties Data, MediaType, Type are required.
type BetaBase64PDFSourceParam struct {
	Data string `json:"data" api:"required" format:"byte"`
	// This field can be elided, and will marshal its zero value as "application/pdf".
	MediaType constant.ApplicationPDF `json:"media_type" default:"application/pdf"`
	// This field can be elided, and will marshal its zero value as "base64".
	Type constant.Base64 `json:"type" default:"base64"`
	paramObj
}

type BetaBashCodeExecutionOutputBlock struct {
	FileID string                           `json:"file_id" api:"required"`
	Type   constant.BashCodeExecutionOutput `json:"type" default:"bash_code_execution_output"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FileID      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The properties FileID, Type are required.
type BetaBashCodeExecutionOutputBlockParam struct {
	FileID string `json:"file_id" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "bash_code_execution_output".
	Type constant.BashCodeExecutionOutput `json:"type" default:"bash_code_execution_output"`
	paramObj
}

type BetaBashCodeExecutionResultBlock struct {
	Content    []BetaBashCodeExecutionOutputBlock `json:"content" api:"required"`
	ReturnCode int64                              `json:"return_code" api:"required"`
	Stderr     string                             `json:"stderr" api:"required"`
	Stdout     string                             `json:"stdout" api:"required"`
	Type       constant.BashCodeExecutionResult   `json:"type" default:"bash_code_execution_result"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content     respjson.Field
		ReturnCode  respjson.Field
		Stderr      respjson.Field
		Stdout      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The properties Content, ReturnCode, Stderr, Stdout, Type are required.
type BetaBashCodeExecutionResultBlockParam struct {
	Content    []BetaBashCodeExecutionOutputBlockParam `json:"content,omitzero" api:"required"`
	ReturnCode int64                                   `json:"return_code" api:"required"`
	Stderr     string                                  `json:"stderr" api:"required"`
	Stdout     string                                  `json:"stdout" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "bash_code_execution_result".
	Type constant.BashCodeExecutionResult `json:"type" default:"bash_code_execution_result"`
	paramObj
}

type BetaBashCodeExecutionToolResultBlock struct {
	Content   BetaBashCodeExecutionToolResultBlockContentUnion `json:"content" api:"required"`
	ToolUseID string                                           `json:"tool_use_id" api:"required"`
	Type      constant.BashCodeExecutionToolResult             `json:"type" default:"bash_code_execution_tool_result"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content     respjson.Field
		ToolUseID   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// BetaBashCodeExecutionToolResultBlockContentUnion contains all possible
// properties and values from [BetaBashCodeExecutionToolResultErrorObject],
// [BetaBashCodeExecutionResultBlock].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaBashCodeExecutionToolResultBlockContentUnion struct {
	// This field is from variant [BetaBashCodeExecutionToolResultErrorObject].
	ErrorCode BetaBashCodeExecutionToolResultErrorObjectErrorCode `json:"error_code"`
	Type      string                                              `json:"type"`
	// This field is from variant [BetaBashCodeExecutionResultBlock].
	Content []BetaBashCodeExecutionOutputBlock `json:"content"`
	// This field is from variant [BetaBashCodeExecutionResultBlock].
	ReturnCode int64 `json:"return_code"`
	// This field is from variant [BetaBashCodeExecutionResultBlock].
	Stderr string `json:"stderr"`
	// This field is from variant [BetaBashCodeExecutionResultBlock].
	Stdout string `json:"stdout"`
	JSON   struct {
		ErrorCode  respjson.Field
		Type       respjson.Field
		Content    respjson.Field
		ReturnCode respjson.Field
		Stderr     respjson.Field
		Stdout     respjson.Field
		raw        string
	} `json:"-"`
}

// The properties Content, ToolUseID, Type are required.
type BetaBashCodeExecutionToolResultBlockParam struct {
	Content   BetaBashCodeExecutionToolResultBlockParamContentUnion `json:"content,omitzero" api:"required"`
	ToolUseID string                                                `json:"tool_use_id" api:"required"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "bash_code_execution_tool_result".
	Type constant.BashCodeExecutionToolResult `json:"type" default:"bash_code_execution_tool_result"`
	paramObj
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaBashCodeExecutionToolResultBlockParamContentUnion struct {
	OfRequestBashCodeExecutionToolResultError *BetaBashCodeExecutionToolResultErrorParam `json:",omitzero,inline"`
	OfRequestBashCodeExecutionResultBlock     *BetaBashCodeExecutionResultBlockParam     `json:",omitzero,inline"`
	paramUnion
}

type BetaBashCodeExecutionToolResultErrorObject struct {
	// Any of "invalid_tool_input", "unavailable", "too_many_requests",
	// "execution_time_exceeded", "output_file_too_large".
	ErrorCode BetaBashCodeExecutionToolResultErrorObjectErrorCode `json:"error_code" api:"required"`
	Type      constant.BashCodeExecutionToolResultError           `json:"type" default:"bash_code_execution_tool_result_error"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ErrorCode   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBashCodeExecutionToolResultErrorObjectErrorCode string

const (
	BetaBashCodeExecutionToolResultErrorObjectErrorCodeInvalidToolInput      BetaBashCodeExecutionToolResultErrorObjectErrorCode = "invalid_tool_input"
	BetaBashCodeExecutionToolResultErrorObjectErrorCodeUnavailable           BetaBashCodeExecutionToolResultErrorObjectErrorCode = "unavailable"
	BetaBashCodeExecutionToolResultErrorObjectErrorCodeTooManyRequests       BetaBashCodeExecutionToolResultErrorObjectErrorCode = "too_many_requests"
	BetaBashCodeExecutionToolResultErrorObjectErrorCodeExecutionTimeExceeded BetaBashCodeExecutionToolResultErrorObjectErrorCode = "execution_time_exceeded"
	BetaBashCodeExecutionToolResultErrorObjectErrorCodeOutputFileTooLarge    BetaBashCodeExecutionToolResultErrorObjectErrorCode = "output_file_too_large"
)

// The properties ErrorCode, Type are required.
type BetaBashCodeExecutionToolResultErrorParam struct {
	// Any of "invalid_tool_input", "unavailable", "too_many_requests",
	// "execution_time_exceeded", "output_file_too_large".
	ErrorCode BetaBashCodeExecutionToolResultErrorParamErrorCode `json:"error_code,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "bash_code_execution_tool_result_error".
	Type constant.BashCodeExecutionToolResultError `json:"type" default:"bash_code_execution_tool_result_error"`
	paramObj
}

type BetaBashCodeExecutionToolResultErrorParamErrorCode string

const (
	BetaBashCodeExecutionToolResultErrorParamErrorCodeInvalidToolInput      BetaBashCodeExecutionToolResultErrorParamErrorCode = "invalid_tool_input"
	BetaBashCodeExecutionToolResultErrorParamErrorCodeUnavailable           BetaBashCodeExecutionToolResultErrorParamErrorCode = "unavailable"
	BetaBashCodeExecutionToolResultErrorParamErrorCodeTooManyRequests       BetaBashCodeExecutionToolResultErrorParamErrorCode = "too_many_requests"
	BetaBashCodeExecutionToolResultErrorParamErrorCodeExecutionTimeExceeded BetaBashCodeExecutionToolResultErrorParamErrorCode = "execution_time_exceeded"
	BetaBashCodeExecutionToolResultErrorParamErrorCodeOutputFileTooLarge    BetaBashCodeExecutionToolResultErrorParamErrorCode = "output_file_too_large"
)

// Who is billed for a request.
type BetaBillTo string

const (
	BetaBillToSelf        BetaBillTo = "self"
	BetaBillToUserProfile BetaBillTo = "user_profile"
)

// Declares which organization is billed for the request.
//
// The property Type is required.
type BetaBillingPolicyParam struct {
	// Who is billed. `self`, the default, bills your organization, as if
	// `billing_policy` were omitted. `user_profile` bills the customer behind the user
	// profile the request names; if that customer has not linked an Anthropic
	// organization to the profile, or has not allowed your organization to bill it,
	// the request is rejected rather than billed to you.
	//
	// Any of "self", "user_profile".
	BillTo BetaBillTo `json:"bill_to,omitzero"`
	// This field can be elided, and will marshal its zero value as "billing_policy".
	Type constant.BillingPolicy `json:"type" default:"billing_policy"`
	paramObj
}

// Where to act: either a viewport coordinate or an element reference.
//
// BetaBrowserClickTargetUnion contains all possible properties and values from
// [BetaBrowserCoordinateTarget], [BetaBrowserRefTarget].
//
// Use the [BetaBrowserClickTargetUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaBrowserClickTargetUnion struct {
	// Any of "coordinate", "ref".
	Type string `json:"type"`
	// This field is from variant [BetaBrowserCoordinateTarget].
	X int64 `json:"x"`
	// This field is from variant [BetaBrowserCoordinateTarget].
	Y int64 `json:"y"`
	// This field is from variant [BetaBrowserRefTarget].
	Ref  string `json:"ref"`
	JSON struct {
		Type respjson.Field
		X    respjson.Field
		Y    respjson.Field
		Ref  respjson.Field
		raw  string
	} `json:"-"`
}

// `close_tab`'s config overrides.
type BetaBrowserCloseTabConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `close_tab`'s config overrides.
type BetaBrowserCloseTabConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Close the tab with the given tab_id.
type BetaBrowserCloseTabInput struct {
	// The tab to close.
	TabID string `json:"tab_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserCloseTabToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Close the tab with the given tab_id.
	Input       BetaBrowserCloseTabInput `json:"input" api:"required"`
	Name        constant.CloseTab        `json:"name" default:"close_tab"`
	ToolsetName constant.Browser         `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse         `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// A point in the browser viewport, in viewport pixels (the same frame as a
// full-viewport screenshot).
type BetaBrowserCoordinateTarget struct {
	Type constant.Coordinate `json:"type" default:"coordinate"`
	// Pixels from the left edge of the viewport.
	X int64 `json:"x" api:"required"`
	// Pixels from the top edge of the viewport.
	Y int64 `json:"y" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		X           respjson.Field
		Y           respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `double_click`'s config overrides.
type BetaBrowserDoubleClickConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `double_click`'s config overrides.
type BetaBrowserDoubleClickConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Double left-click at a viewport coordinate or on an element by reference.
type BetaBrowserDoubleClickInput struct {
	// Where to act: either a viewport coordinate or an element reference.
	Target BetaBrowserClickTargetUnion `json:"target" api:"required"`
	// Optional modifier key chord to hold for the duration of this action (e.g.
	// "shift", "ctrl+shift", "cmd+alt").
	Modifiers string `json:"modifiers" api:"nullable"`
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Target      respjson.Field
		Modifiers   respjson.Field
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserDoubleClickToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Double left-click at a viewport coordinate or on an element by reference.
	Input       BetaBrowserDoubleClickInput `json:"input" api:"required"`
	Name        constant.DoubleClick        `json:"name" default:"double_click"`
	ToolsetName constant.Browser            `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse            `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `file_upload`'s config overrides.
type BetaBrowserFileUploadConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `file_upload`'s config overrides.
type BetaBrowserFileUploadConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Set the value of a file-input element to one or more files. The target must be
// an element reference; at least one of paths or document_ids is required.
type BetaBrowserFileUploadInput struct {
	// An element on the page, identified by a reference from a prior `read_page` or
	// `find` result. References are scoped to the tab that produced them and become
	// stale after navigation or a major re-render.
	Target BetaBrowserRefTarget `json:"target" api:"required"`
	// References to files the harness has staged, for deployments where the browser
	// executor cannot read the caller's filesystem.
	DocumentIDs []string `json:"document_ids" api:"nullable"`
	// File paths on the browser executor's filesystem.
	Paths []string `json:"paths" api:"nullable"`
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Target      respjson.Field
		DocumentIDs respjson.Field
		Paths       respjson.Field
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserFileUploadToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Set the value of a file-input element to one or more files. The target must be
	// an element reference; at least one of paths or document_ids is required.
	Input       BetaBrowserFileUploadInput `json:"input" api:"required"`
	Name        constant.FileUpload        `json:"name" default:"file_upload"`
	ToolsetName constant.Browser           `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse           `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `find`'s config overrides.
type BetaBrowserFindConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `find`'s config overrides.
type BetaBrowserFindConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Find elements matching a natural-language description (e.g. "search bar", "add
// to cart button") and return up to 20 matches with element references.
type BetaBrowserFindInput struct {
	// Natural-language description of the element(s) to find.
	Query string `json:"query" api:"required"`
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Query       respjson.Field
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserFindToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Find elements matching a natural-language description (e.g. "search bar", "add
	// to cart button") and return up to 20 matches with element references.
	Input       BetaBrowserFindInput `json:"input" api:"required"`
	Name        constant.Find        `json:"name" default:"find"`
	ToolsetName constant.Browser     `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse     `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `form_input`'s config overrides.
type BetaBrowserFormInputConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `form_input`'s config overrides.
type BetaBrowserFormInputConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Set the value of a form element (input, textarea, select, checkbox). Use a
// boolean for checkboxes, an option value or text for selects.
type BetaBrowserFormInputInput struct {
	// An element on the page, identified by a reference from a prior `read_page` or
	// `find` result. References are scoped to the tab that produced them and become
	// stale after navigation or a major re-render.
	Target BetaBrowserRefTarget `json:"target" api:"required"`
	// The value to set.
	Value BetaBrowserFormInputValueUnion `json:"value" api:"required"`
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Target      respjson.Field
		Value       respjson.Field
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserFormInputToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Set the value of a form element (input, textarea, select, checkbox). Use a
	// boolean for checkboxes, an option value or text for selects.
	Input       BetaBrowserFormInputInput `json:"input" api:"required"`
	Name        constant.FormInput        `json:"name" default:"form_input"`
	ToolsetName constant.Browser          `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse          `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// BetaBrowserFormInputValueUnion contains all possible properties and values from
// [string], [float64], [bool].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool]
type BetaBrowserFormInputValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	JSON   struct {
		OfString respjson.Field
		OfFloat  respjson.Field
		OfBool   respjson.Field
		raw      string
	} `json:"-"`
}

// `get_page_text`'s config overrides.
type BetaBrowserGetPageTextConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `get_page_text`'s config overrides.
type BetaBrowserGetPageTextConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Return the page's visible text content as plain text, prioritizing article
// content. Suited to articles, documentation, and other text-heavy pages.
type BetaBrowserGetPageTextInput struct {
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserGetPageTextToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Return the page's visible text content as plain text, prioritizing article
	// content. Suited to articles, documentation, and other text-heavy pages.
	Input       BetaBrowserGetPageTextInput `json:"input" api:"required"`
	Name        constant.GetPageText        `json:"name" default:"get_page_text"`
	ToolsetName constant.Browser            `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse            `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `hold_key`'s config overrides.
type BetaBrowserHoldKeyConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `hold_key`'s config overrides.
type BetaBrowserHoldKeyConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Hold a key or key chord down for a duration, then release it. Uses the same key
// names and "+" chord syntax as the key action.
type BetaBrowserHoldKeyInput struct {
	// Seconds to hold the key down (maximum 30).
	Duration float64 `json:"duration" api:"required"`
	// The key or chord to hold.
	Text string `json:"text" api:"required"`
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Duration    respjson.Field
		Text        respjson.Field
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserHoldKeyToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Hold a key or key chord down for a duration, then release it. Uses the same key
	// names and "+" chord syntax as the key action.
	Input       BetaBrowserHoldKeyInput `json:"input" api:"required"`
	Name        constant.HoldKey        `json:"name" default:"hold_key"`
	ToolsetName constant.Browser        `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse        `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `hover`'s config overrides.
type BetaBrowserHoverConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `hover`'s config overrides.
type BetaBrowserHoverConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Move the cursor to a coordinate or element without clicking.
type BetaBrowserHoverInput struct {
	// Where to act: either a viewport coordinate or an element reference.
	Target BetaBrowserClickTargetUnion `json:"target" api:"required"`
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Target      respjson.Field
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserHoverToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Move the cursor to a coordinate or element without clicking.
	Input       BetaBrowserHoverInput `json:"input" api:"required"`
	Name        constant.Hover        `json:"name" default:"hover"`
	ToolsetName constant.Browser      `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse      `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `javascript_exec`'s config overrides.
type BetaBrowserJavascriptExecConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `javascript_exec`'s config overrides.
type BetaBrowserJavascriptExecConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Execute JavaScript in the page context and return the value of the last
// expression. The code runs with access to the DOM, `window`, and page variables.
// Write the expression you want evaluated — do NOT use `return`.
type BetaBrowserJavascriptExecInput struct {
	// JavaScript to execute in the page context.
	Text string `json:"text" api:"required"`
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Text        respjson.Field
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserJavascriptExecToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Execute JavaScript in the page context and return the value of the last
	// expression. The code runs with access to the DOM, `window`, and page variables.
	// Write the expression you want evaluated — do NOT use `return`.
	Input       BetaBrowserJavascriptExecInput `json:"input" api:"required"`
	Name        constant.JavascriptExec        `json:"name" default:"javascript_exec"`
	ToolsetName constant.Browser               `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse               `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `key`'s config overrides.
type BetaBrowserKeyConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `key`'s config overrides.
type BetaBrowserKeyConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Press a key or key chord. Use "+" to combine modifiers with a key (e.g.
// "ctrl+a", "cmd+shift+p") and space to sequence presses (e.g. "Backspace
// Backspace Delete"). Common names like "Return", "Tab", "Escape", "BackSpace" are
// supported.
type BetaBrowserKeyInput struct {
	// The key, chord, or space-separated sequence to press.
	Text string `json:"text" api:"required"`
	// Number of times to repeat. Default 1.
	Repeat int64 `json:"repeat" api:"nullable"`
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Text        respjson.Field
		Repeat      respjson.Field
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserKeyToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Press a key or key chord. Use "+" to combine modifiers with a key (e.g.
	// "ctrl+a", "cmd+shift+p") and space to sequence presses (e.g. "Backspace
	// Backspace Delete"). Common names like "Return", "Tab", "Escape", "BackSpace" are
	// supported.
	Input       BetaBrowserKeyInput `json:"input" api:"required"`
	Name        constant.Key        `json:"name" default:"key"`
	ToolsetName constant.Browser    `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse    `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `left_click`'s config overrides.
type BetaBrowserLeftClickConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `left_click`'s config overrides.
type BetaBrowserLeftClickConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// `left_click_drag`'s config overrides.
type BetaBrowserLeftClickDragConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `left_click_drag`'s config overrides.
type BetaBrowserLeftClickDragConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Press at `from`, drag to `target`, release. Both must be coordinate targets.
type BetaBrowserLeftClickDragInput struct {
	// A point in the browser viewport, in viewport pixels (the same frame as a
	// full-viewport screenshot).
	From BetaBrowserCoordinateTarget `json:"from" api:"required"`
	// A point in the browser viewport, in viewport pixels (the same frame as a
	// full-viewport screenshot).
	Target BetaBrowserCoordinateTarget `json:"target" api:"required"`
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		From        respjson.Field
		Target      respjson.Field
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserLeftClickDragToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Press at `from`, drag to `target`, release. Both must be coordinate targets.
	Input       BetaBrowserLeftClickDragInput `json:"input" api:"required"`
	Name        constant.LeftClickDrag        `json:"name" default:"left_click_drag"`
	ToolsetName constant.Browser              `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse              `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Left-click at a viewport coordinate or on an element by reference.
type BetaBrowserLeftClickInput struct {
	// Where to act: either a viewport coordinate or an element reference.
	Target BetaBrowserClickTargetUnion `json:"target" api:"required"`
	// Optional modifier key chord to hold for the duration of this action (e.g.
	// "shift", "ctrl+shift", "cmd+alt").
	Modifiers string `json:"modifiers" api:"nullable"`
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Target      respjson.Field
		Modifiers   respjson.Field
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserLeftClickToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Left-click at a viewport coordinate or on an element by reference.
	Input       BetaBrowserLeftClickInput `json:"input" api:"required"`
	Name        constant.LeftClick        `json:"name" default:"left_click"`
	ToolsetName constant.Browser          `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse          `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `left_mouse_down`'s config overrides.
type BetaBrowserLeftMouseDownConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `left_mouse_down`'s config overrides.
type BetaBrowserLeftMouseDownConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Press and hold the left mouse button at a viewport coordinate. Pair with
// left_mouse_up to perform a custom drag.
type BetaBrowserLeftMouseDownInput struct {
	// A point in the browser viewport, in viewport pixels (the same frame as a
	// full-viewport screenshot).
	Target BetaBrowserCoordinateTarget `json:"target" api:"required"`
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Target      respjson.Field
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserLeftMouseDownToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Press and hold the left mouse button at a viewport coordinate. Pair with
	// left_mouse_up to perform a custom drag.
	Input       BetaBrowserLeftMouseDownInput `json:"input" api:"required"`
	Name        constant.LeftMouseDown        `json:"name" default:"left_mouse_down"`
	ToolsetName constant.Browser              `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse              `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `left_mouse_up`'s config overrides.
type BetaBrowserLeftMouseUpConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `left_mouse_up`'s config overrides.
type BetaBrowserLeftMouseUpConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Release the left mouse button at a viewport coordinate.
type BetaBrowserLeftMouseUpInput struct {
	// A point in the browser viewport, in viewport pixels (the same frame as a
	// full-viewport screenshot).
	Target BetaBrowserCoordinateTarget `json:"target" api:"required"`
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Target      respjson.Field
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserLeftMouseUpToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Release the left mouse button at a viewport coordinate.
	Input       BetaBrowserLeftMouseUpInput `json:"input" api:"required"`
	Name        constant.LeftMouseUp        `json:"name" default:"left_mouse_up"`
	ToolsetName constant.Browser            `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse            `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `list_tabs`'s config overrides.
type BetaBrowserListTabsConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `list_tabs`'s config overrides.
type BetaBrowserListTabsConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// List all open tabs with each tab's tab_id, title, and URL.
type BetaBrowserListTabsInput struct {
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserListTabsToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// List all open tabs with each tab's tab_id, title, and URL.
	Input       BetaBrowserListTabsInput `json:"input" api:"required"`
	Name        constant.ListTabs        `json:"name" default:"list_tabs"`
	ToolsetName constant.Browser         `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse         `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `middle_click`'s config overrides.
type BetaBrowserMiddleClickConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `middle_click`'s config overrides.
type BetaBrowserMiddleClickConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Middle-click at a viewport coordinate or on an element by reference.
type BetaBrowserMiddleClickInput struct {
	// Where to act: either a viewport coordinate or an element reference.
	Target BetaBrowserClickTargetUnion `json:"target" api:"required"`
	// Optional modifier key chord to hold for the duration of this action (e.g.
	// "shift", "ctrl+shift", "cmd+alt").
	Modifiers string `json:"modifiers" api:"nullable"`
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Target      respjson.Field
		Modifiers   respjson.Field
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserMiddleClickToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Middle-click at a viewport coordinate or on an element by reference.
	Input       BetaBrowserMiddleClickInput `json:"input" api:"required"`
	Name        constant.MiddleClick        `json:"name" default:"middle_click"`
	ToolsetName constant.Browser            `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse            `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `mouse_move`'s config overrides.
type BetaBrowserMouseMoveConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `mouse_move`'s config overrides.
type BetaBrowserMouseMoveConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Move the pointer to a viewport coordinate without clicking.
type BetaBrowserMouseMoveInput struct {
	// A point in the browser viewport, in viewport pixels (the same frame as a
	// full-viewport screenshot).
	Target BetaBrowserCoordinateTarget `json:"target" api:"required"`
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Target      respjson.Field
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserMouseMoveToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Move the pointer to a viewport coordinate without clicking.
	Input       BetaBrowserMouseMoveInput `json:"input" api:"required"`
	Name        constant.MouseMove        `json:"name" default:"mouse_move"`
	ToolsetName constant.Browser          `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse          `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `navigate`'s config overrides.
type BetaBrowserNavigateConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `navigate`'s config overrides.
type BetaBrowserNavigateConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Navigate to a URL, or go back/forward/reload in history. The protocol may be
// omitted (defaults to https://).
type BetaBrowserNavigateInput struct {
	// The URL to navigate to, or "back" / "forward" / "reload" for history navigation.
	URL string `json:"url" api:"required"`
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		URL         respjson.Field
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserNavigateToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Navigate to a URL, or go back/forward/reload in history. The protocol may be
	// omitted (defaults to https://).
	Input       BetaBrowserNavigateInput `json:"input" api:"required"`
	Name        constant.Navigate        `json:"name" default:"navigate"`
	ToolsetName constant.Browser         `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse         `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `new_tab`'s config overrides.
type BetaBrowserNewTabConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `new_tab`'s config overrides.
type BetaBrowserNewTabConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Open a new empty tab and return its tab_id.
type BetaBrowserNewTabInput struct {
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserNewTabToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Open a new empty tab and return its tab_id.
	Input       BetaBrowserNewTabInput `json:"input" api:"required"`
	Name        constant.NewTab        `json:"name" default:"new_tab"`
	ToolsetName constant.Browser       `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse       `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `read_console`'s config overrides.
type BetaBrowserReadConsoleConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `read_console`'s config overrides.
type BetaBrowserReadConsoleConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Return console output (log entries, errors, warnings) accumulated since the
// driver attached to the tab and since the last read, one line per entry. An empty
// result does not mean no traffic for a tab that predates attach.
type BetaBrowserReadConsoleInput struct {
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserReadConsoleToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Return console output (log entries, errors, warnings) accumulated since the
	// driver attached to the tab and since the last read, one line per entry. An empty
	// result does not mean no traffic for a tab that predates attach.
	Input       BetaBrowserReadConsoleInput `json:"input" api:"required"`
	Name        constant.ReadConsole        `json:"name" default:"read_console"`
	ToolsetName constant.Browser            `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse            `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `read_network`'s config overrides.
type BetaBrowserReadNetworkConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `read_network`'s config overrides.
type BetaBrowserReadNetworkConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Return the network requests (method, URL, status, MIME type, timing) recorded
// since the driver attached to the tab and since the last read, one line per
// entry. An empty result does not mean no traffic for a tab that predates attach.
type BetaBrowserReadNetworkInput struct {
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserReadNetworkToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Return the network requests (method, URL, status, MIME type, timing) recorded
	// since the driver attached to the tab and since the last read, one line per
	// entry. An empty result does not mean no traffic for a tab that predates attach.
	Input       BetaBrowserReadNetworkInput `json:"input" api:"required"`
	Name        constant.ReadNetwork        `json:"name" default:"read_network"`
	ToolsetName constant.Browser            `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse            `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `read_page`'s config overrides.
type BetaBrowserReadPageConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `read_page`'s config overrides.
type BetaBrowserReadPageConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

type BetaBrowserReadPageFilter string

const (
	BetaBrowserReadPageFilterAll         BetaBrowserReadPageFilter = "all"
	BetaBrowserReadPageFilterInteractive BetaBrowserReadPageFilter = "interactive"
)

// Return a structured accessibility tree of the page (or the subtree rooted at
// `ref`), with element references like [ref_7] that can be used as targets on
// later actions. Output is capped at 50,000 characters — narrow with `ref` or a
// smaller `depth` when exceeded.
type BetaBrowserReadPageInput struct {
	// Maximum tree depth. Default 15.
	Depth int64 `json:"depth" api:"nullable"`
	// Which elements to include. Omitted: every visible element. "interactive":
	// interactive elements only. "all": additionally includes off-viewport elements.
	//
	// Any of "all", "interactive".
	Filter BetaBrowserReadPageFilter `json:"filter" api:"nullable"`
	// Element reference to read a subtree from. Omit to read from the page root.
	Ref string `json:"ref" api:"nullable"`
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Depth       respjson.Field
		Filter      respjson.Field
		Ref         respjson.Field
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserReadPageToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Return a structured accessibility tree of the page (or the subtree rooted at
	// `ref`), with element references like [ref_7] that can be used as targets on
	// later actions. Output is capped at 50,000 characters — narrow with `ref` or a
	// smaller `depth` when exceeded.
	Input       BetaBrowserReadPageInput `json:"input" api:"required"`
	Name        constant.ReadPage        `json:"name" default:"read_page"`
	ToolsetName constant.Browser         `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse         `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// An element on the page, identified by a reference from a prior `read_page` or
// `find` result. References are scoped to the tab that produced them and become
// stale after navigation or a major re-render.
type BetaBrowserRefTarget struct {
	// An element reference (e.g. "ref_7") returned by a prior `read_page` or `find`
	// result.
	Ref  string       `json:"ref" api:"required"`
	Type constant.Ref `json:"type" default:"ref"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Ref         respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `right_click`'s config overrides.
type BetaBrowserRightClickConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `right_click`'s config overrides.
type BetaBrowserRightClickConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Right-click at a viewport coordinate or on an element by reference.
type BetaBrowserRightClickInput struct {
	// Where to act: either a viewport coordinate or an element reference.
	Target BetaBrowserClickTargetUnion `json:"target" api:"required"`
	// Optional modifier key chord to hold for the duration of this action (e.g.
	// "shift", "ctrl+shift", "cmd+alt").
	Modifiers string `json:"modifiers" api:"nullable"`
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Target      respjson.Field
		Modifiers   respjson.Field
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserRightClickToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Right-click at a viewport coordinate or on an element by reference.
	Input       BetaBrowserRightClickInput `json:"input" api:"required"`
	Name        constant.RightClick        `json:"name" default:"right_click"`
	ToolsetName constant.Browser           `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse           `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `screenshot`'s config overrides.
type BetaBrowserScreenshotConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `screenshot`'s config overrides.
type BetaBrowserScreenshotConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Capture the current browser viewport.
type BetaBrowserScreenshotInput struct {
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserScreenshotToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Capture the current browser viewport.
	Input       BetaBrowserScreenshotInput `json:"input" api:"required"`
	Name        constant.Screenshot        `json:"name" default:"screenshot"`
	ToolsetName constant.Browser           `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse           `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `scroll`'s config overrides.
type BetaBrowserScrollConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `scroll`'s config overrides.
type BetaBrowserScrollConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

type BetaBrowserScrollDirection string

const (
	BetaBrowserScrollDirectionUp    BetaBrowserScrollDirection = "up"
	BetaBrowserScrollDirectionDown  BetaBrowserScrollDirection = "down"
	BetaBrowserScrollDirectionLeft  BetaBrowserScrollDirection = "left"
	BetaBrowserScrollDirectionRight BetaBrowserScrollDirection = "right"
)

// Scroll at a viewport position. `target` must be a coordinate target.
type BetaBrowserScrollInput struct {
	// Any of "up", "down", "left", "right".
	ScrollDirection BetaBrowserScrollDirection `json:"scroll_direction" api:"required"`
	// A point in the browser viewport, in viewport pixels (the same frame as a
	// full-viewport screenshot).
	Target BetaBrowserCoordinateTarget `json:"target" api:"required"`
	// Scroll-wheel notches (1–10). Default 3.
	ScrollAmount int64 `json:"scroll_amount" api:"nullable"`
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ScrollDirection respjson.Field
		Target          respjson.Field
		ScrollAmount    respjson.Field
		TabID           respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// `scroll_to`'s config overrides.
type BetaBrowserScrollToConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `scroll_to`'s config overrides.
type BetaBrowserScrollToConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Scroll an element into view.
type BetaBrowserScrollToInput struct {
	// An element on the page, identified by a reference from a prior `read_page` or
	// `find` result. References are scoped to the tab that produced them and become
	// stale after navigation or a major re-render.
	Target BetaBrowserRefTarget `json:"target" api:"required"`
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Target      respjson.Field
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserScrollToToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Scroll an element into view.
	Input       BetaBrowserScrollToInput `json:"input" api:"required"`
	Name        constant.ScrollTo        `json:"name" default:"scroll_to"`
	ToolsetName constant.Browser         `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse         `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserScrollToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Scroll at a viewport position. `target` must be a coordinate target.
	Input       BetaBrowserScrollInput `json:"input" api:"required"`
	Name        constant.Scroll        `json:"name" default:"scroll"`
	ToolsetName constant.Browser       `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse       `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The caller's browser state after a browser toolset member call — the full
// inventory of open tabs, which tab is active, and any side effects (tabs opened,
// download state changes) the call produced.
//
// At most one per `tool_result`, only on a non-error result answering a browser
// toolset member `tool_use`. The server renders the model-visible text from it;
// the model never sees the raw fields.
//
// The properties Tabs, Type are required.
type BetaBrowserStateBlockParam struct {
	// All tabs open in the browser after this call — the full inventory, not a delta.
	// May be empty. Whenever non-empty, exactly one entry carries `active: true`.
	Tabs []BetaBrowserStateTabEntryParam `json:"tabs,omitzero" api:"required"`
	// Tabs opened and download state changes during this call. "Nothing to report" is
	// expressed by omitting the field, never by an empty list.
	StateChanges []BetaBrowserStateChangeUnionParam `json:"state_changes,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// This field can be elided, and will marshal its zero value as "browser_state".
	Type constant.BrowserState `json:"type" default:"browser_state"`
	paramObj
}

func BetaBrowserStateChangeParamOfTabOpened(tabID string) BetaBrowserStateChangeUnionParam {
	var tabOpened BetaBrowserStateChangeTabOpenedParam
	tabOpened.TabID = tabID
	return BetaBrowserStateChangeUnionParam{OfTabOpened: &tabOpened}
}

func BetaBrowserStateChangeParamOfDownloadStarted(downloadID string, url string) BetaBrowserStateChangeUnionParam {
	var downloadStarted BetaBrowserStateChangeDownloadStartedParam
	downloadStarted.DownloadID = downloadID
	downloadStarted.URL = url
	return BetaBrowserStateChangeUnionParam{OfDownloadStarted: &downloadStarted}
}

func BetaBrowserStateChangeParamOfDownloadCompleted(downloadID string, url string) BetaBrowserStateChangeUnionParam {
	var downloadCompleted BetaBrowserStateChangeDownloadCompletedParam
	downloadCompleted.DownloadID = downloadID
	downloadCompleted.URL = url
	return BetaBrowserStateChangeUnionParam{OfDownloadCompleted: &downloadCompleted}
}

func BetaBrowserStateChangeParamOfDownloadFailed(downloadID string, url string) BetaBrowserStateChangeUnionParam {
	var downloadFailed BetaBrowserStateChangeDownloadFailedParam
	downloadFailed.DownloadID = downloadID
	downloadFailed.URL = url
	return BetaBrowserStateChangeUnionParam{OfDownloadFailed: &downloadFailed}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaBrowserStateChangeUnionParam struct {
	OfTabOpened         *BetaBrowserStateChangeTabOpenedParam         `json:",omitzero,inline" variant:"tab_opened"`
	OfDownloadStarted   *BetaBrowserStateChangeDownloadStartedParam   `json:",omitzero,inline" variant:"download_started"`
	OfDownloadCompleted *BetaBrowserStateChangeDownloadCompletedParam `json:",omitzero,inline" variant:"download_completed"`
	OfDownloadFailed    *BetaBrowserStateChangeDownloadFailedParam    `json:",omitzero,inline" variant:"download_failed"`
	paramUnion          `discriminator:"type"`
}

// A file download that finished during this call, reported with the same
// `download_id` as its `download_started` — or without a prior `download_started`,
// when the download finished during the call that started it (at most one state
// change per `download_id` per result).
//
// The properties DownloadID, Type, URL are required.
type BetaBrowserStateChangeDownloadCompletedParam struct {
	// The caller-assigned identifier for this download, stable across the state
	// changes reporting it.
	DownloadID string `json:"download_id" api:"required"`
	// The final post-redirect URL the download was served from.
	URL string `json:"url" api:"required"`
	// Where the executor saved the file, on the executor's filesystem. Only included
	// when another tool in the same environment can read the file at that path.
	Path param.Opt[string] `json:"path,omitzero"`
	// The completed download's size.
	SizeBytes param.Opt[int64] `json:"size_bytes,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "download_completed".
	Type constant.DownloadCompleted `json:"type" default:"download_completed"`
	paramObj
}

// A file download that failed — or was cancelled — during this call.
//
// The properties DownloadID, Type, URL are required.
type BetaBrowserStateChangeDownloadFailedParam struct {
	// The caller-assigned identifier for this download, stable across the state
	// changes reporting it.
	DownloadID string `json:"download_id" api:"required"`
	// The final post-redirect URL the download was served from.
	URL string `json:"url" api:"required"`
	// The failure or cancellation detail, when known.
	Error param.Opt[string] `json:"error,omitzero"`
	// This field can be elided, and will marshal its zero value as "download_failed".
	Type constant.DownloadFailed `json:"type" default:"download_failed"`
	paramObj
}

// A file download that started during this call.
//
// The properties DownloadID, Type, URL are required.
type BetaBrowserStateChangeDownloadStartedParam struct {
	// The caller-assigned identifier for this download, stable across the state
	// changes reporting it.
	DownloadID string `json:"download_id" api:"required"`
	// The final post-redirect URL the download was served from.
	URL string `json:"url" api:"required"`
	// This field can be elided, and will marshal its zero value as "download_started".
	Type constant.DownloadStarted `json:"type" default:"download_started"`
	paramObj
}

// A tab this call's execution opened that remains open at its end — the creation
// delta of the `tabs` inventory, not an event log.
//
// Carries only the `tab_id`; the tab's `title` and `url` live on its `tabs` entry,
// which must include the same `tab_id`. A tab opened during a failed call gets no
// deferred `tab_opened`; it simply appears in the next result's `tabs` inventory.
//
// The properties TabID, Type are required.
type BetaBrowserStateChangeTabOpenedParam struct {
	// The `tab_id` of the opened tab, present in `tabs`.
	TabID string `json:"tab_id" api:"required"`
	// This field can be elided, and will marshal its zero value as "tab_opened".
	Type constant.TabOpened `json:"type" default:"tab_opened"`
	paramObj
}

// One open browser tab reported in a `browser_state` block's `tabs` inventory.
//
// `tab_id` is the caller-assigned identifier for the tab; `title` and `url`
// describe the page the tab is currently showing and may be empty strings (a blank
// tab legitimately has both empty). `active` marks the tab that is active after
// this call; whenever `tabs` is non-empty, exactly one entry is marked.
//
// The properties TabID, Title, URL are required.
type BetaBrowserStateTabEntryParam struct {
	// The caller-assigned identifier for this tab, unique within the inventory.
	TabID string `json:"tab_id" api:"required"`
	// The title of the page the tab is showing. May be empty.
	Title string `json:"title" api:"required"`
	// The URL of the page the tab is showing. May be empty.
	URL string `json:"url" api:"required"`
	// Whether this tab is the active tab after this call. Whenever `tabs` is
	// non-empty, exactly one entry is marked `active: true`.
	Active param.Opt[bool] `json:"active,omitzero"`
	paramObj
}

// `switch_tab`'s config overrides.
type BetaBrowserSwitchTabConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `switch_tab`'s config overrides.
type BetaBrowserSwitchTabConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Make the tab with the given tab_id the active tab — the tab that actions without
// a tab_id apply to.
type BetaBrowserSwitchTabInput struct {
	// The tab to switch to.
	TabID string `json:"tab_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserSwitchTabToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Make the tab with the given tab_id the active tab — the tab that actions without
	// a tab_id apply to.
	Input       BetaBrowserSwitchTabInput `json:"input" api:"required"`
	Name        constant.SwitchTab        `json:"name" default:"switch_tab"`
	ToolsetName constant.Browser          `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse          `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// BetaBrowserToolUseBlockUnion contains all possible properties and values from
// [BetaBrowserNavigateToolUseBlock], [BetaBrowserListTabsToolUseBlock],
// [BetaBrowserNewTabToolUseBlock], [BetaBrowserSwitchTabToolUseBlock],
// [BetaBrowserCloseTabToolUseBlock], [BetaBrowserReadPageToolUseBlock],
// [BetaBrowserGetPageTextToolUseBlock], [BetaBrowserReadConsoleToolUseBlock],
// [BetaBrowserReadNetworkToolUseBlock], [BetaBrowserFindToolUseBlock],
// [BetaBrowserFormInputToolUseBlock], [BetaBrowserFileUploadToolUseBlock],
// [BetaBrowserScrollToToolUseBlock], [BetaBrowserScreenshotToolUseBlock],
// [BetaBrowserZoomToolUseBlock], [BetaBrowserLeftClickToolUseBlock],
// [BetaBrowserRightClickToolUseBlock], [BetaBrowserMiddleClickToolUseBlock],
// [BetaBrowserDoubleClickToolUseBlock], [BetaBrowserTripleClickToolUseBlock],
// [BetaBrowserHoverToolUseBlock], [BetaBrowserLeftClickDragToolUseBlock],
// [BetaBrowserLeftMouseDownToolUseBlock], [BetaBrowserLeftMouseUpToolUseBlock],
// [BetaBrowserMouseMoveToolUseBlock], [BetaBrowserScrollToolUseBlock],
// [BetaBrowserTypeToolUseBlock], [BetaBrowserKeyToolUseBlock],
// [BetaBrowserHoldKeyToolUseBlock], [BetaBrowserWaitToolUseBlock],
// [BetaBrowserJavascriptExecToolUseBlock].
//
// Use the [BetaBrowserToolUseBlockUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaBrowserToolUseBlockUnion struct {
	ID string `json:"id"`
	// This field is a union of [BetaBrowserNavigateInput], [BetaBrowserListTabsInput],
	// [BetaBrowserNewTabInput], [BetaBrowserSwitchTabInput],
	// [BetaBrowserCloseTabInput], [BetaBrowserReadPageInput],
	// [BetaBrowserGetPageTextInput], [BetaBrowserReadConsoleInput],
	// [BetaBrowserReadNetworkInput], [BetaBrowserFindInput],
	// [BetaBrowserFormInputInput], [BetaBrowserFileUploadInput],
	// [BetaBrowserScrollToInput], [BetaBrowserScreenshotInput],
	// [BetaBrowserZoomInput], [BetaBrowserLeftClickInput],
	// [BetaBrowserRightClickInput], [BetaBrowserMiddleClickInput],
	// [BetaBrowserDoubleClickInput], [BetaBrowserTripleClickInput],
	// [BetaBrowserHoverInput], [BetaBrowserLeftClickDragInput],
	// [BetaBrowserLeftMouseDownInput], [BetaBrowserLeftMouseUpInput],
	// [BetaBrowserMouseMoveInput], [BetaBrowserScrollInput], [BetaBrowserTypeInput],
	// [BetaBrowserKeyInput], [BetaBrowserHoldKeyInput], [BetaBrowserWaitInput],
	// [BetaBrowserJavascriptExecInput]
	Input BetaBrowserToolUseBlockUnionInput `json:"input"`
	// Any of "navigate", "list_tabs", "new_tab", "switch_tab", "close_tab",
	// "read_page", "get_page_text", "read_console", "read_network", "find",
	// "form_input", "file_upload", "scroll_to", "screenshot", "zoom", "left_click",
	// "right_click", "middle_click", "double_click", "triple_click", "hover",
	// "left_click_drag", "left_mouse_down", "left_mouse_up", "mouse_move", "scroll",
	// "type", "key", "hold_key", "wait", "javascript_exec".
	Name string `json:"name"`
	// This field is from variant [BetaBrowserNavigateToolUseBlock].
	ToolsetName constant.Browser `json:"toolset_name"`
	// This field is from variant [BetaBrowserNavigateToolUseBlock].
	Type constant.ToolUse `json:"type"`
	// This field is from variant [BetaBrowserNavigateToolUseBlock].
	Caller BetaToolUseCallerUnion `json:"caller"`
	JSON   struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		raw         string
	} `json:"-"`
}

// BetaBrowserToolUseBlockUnionInput is an implicit subunion of
// [BetaBrowserToolUseBlockUnion]. BetaBrowserToolUseBlockUnionInput provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaBrowserToolUseBlockUnion].
type BetaBrowserToolUseBlockUnionInput struct {
	// This field is from variant [BetaBrowserNavigateInput].
	URL   string `json:"url"`
	TabID string `json:"tab_id"`
	// This field is from variant [BetaBrowserReadPageInput].
	Depth int64 `json:"depth"`
	// This field is from variant [BetaBrowserReadPageInput].
	Filter BetaBrowserReadPageFilter `json:"filter"`
	// This field is from variant [BetaBrowserReadPageInput].
	Ref string `json:"ref"`
	// This field is from variant [BetaBrowserFindInput].
	Query string `json:"query"`
	// This field is a union of [BetaBrowserRefTarget], [BetaBrowserClickTargetUnion],
	// [BetaBrowserCoordinateTarget]
	Target BetaBrowserToolUseBlockUnionInputTarget `json:"target"`
	// This field is from variant [BetaBrowserFormInputInput].
	Value BetaBrowserFormInputValueUnion `json:"value"`
	// This field is from variant [BetaBrowserFileUploadInput].
	DocumentIDs []string `json:"document_ids"`
	// This field is from variant [BetaBrowserFileUploadInput].
	Paths []string `json:"paths"`
	// This field is from variant [BetaBrowserZoomInput].
	Region    []int64 `json:"region"`
	Modifiers string  `json:"modifiers"`
	// This field is from variant [BetaBrowserLeftClickDragInput].
	From BetaBrowserCoordinateTarget `json:"from"`
	// This field is from variant [BetaBrowserScrollInput].
	ScrollDirection BetaBrowserScrollDirection `json:"scroll_direction"`
	// This field is from variant [BetaBrowserScrollInput].
	ScrollAmount int64  `json:"scroll_amount"`
	Text         string `json:"text"`
	// This field is from variant [BetaBrowserKeyInput].
	Repeat   int64   `json:"repeat"`
	Duration float64 `json:"duration"`
	JSON     struct {
		URL             respjson.Field
		TabID           respjson.Field
		Depth           respjson.Field
		Filter          respjson.Field
		Ref             respjson.Field
		Query           respjson.Field
		Target          respjson.Field
		Value           respjson.Field
		DocumentIDs     respjson.Field
		Paths           respjson.Field
		Region          respjson.Field
		Modifiers       respjson.Field
		From            respjson.Field
		ScrollDirection respjson.Field
		ScrollAmount    respjson.Field
		Text            respjson.Field
		Repeat          respjson.Field
		Duration        respjson.Field
		raw             string
	} `json:"-"`
}

// BetaBrowserToolUseBlockUnionInputTarget is an implicit subunion of
// [BetaBrowserToolUseBlockUnion]. BetaBrowserToolUseBlockUnionInputTarget provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaBrowserToolUseBlockUnion].
type BetaBrowserToolUseBlockUnionInputTarget struct {
	// This field is from variant [BetaBrowserRefTarget],
	// [BetaBrowserClickTargetUnion].
	Ref  string `json:"ref"`
	Type string `json:"type"`
	// This field is from variant [BetaBrowserClickTargetUnion],
	// [BetaBrowserCoordinateTarget].
	X int64 `json:"x"`
	// This field is from variant [BetaBrowserClickTargetUnion],
	// [BetaBrowserCoordinateTarget].
	Y    int64 `json:"y"`
	JSON struct {
		Ref  respjson.Field
		Type respjson.Field
		X    respjson.Field
		Y    respjson.Field
		raw  string
	} `json:"-"`
}

// The browser toolset: a single `tools[]` entry (carrying no `name`) that declares
// the browser tool family. The model is served the family's tool with any members
// disabled via `configs` removed from its schema.
type BetaBrowserToolset20260801 struct {
	Type constant.BrowserToolset20260801 `json:"type" default:"browser_toolset_20260801"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// Sparse per-member overrides, keyed by member name. Absent, null, and {} are
	// equivalent; a member's defaults apply wherever its key is absent.
	Configs BetaBrowserToolsetConfigs `json:"configs" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type         respjson.Field
		CacheControl respjson.Field
		Configs      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// The browser toolset: a single `tools[]` entry (carrying no `name`) that declares
// the browser tool family. The model is served the family's tool with any members
// disabled via `configs` removed from its schema.
//
// The property Type is required.
type BetaBrowserToolset20260801Param struct {
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// Sparse per-member overrides, keyed by member name. Absent, null, and {} are
	// equivalent; a member's defaults apply wherever its key is absent.
	Configs BetaBrowserToolsetConfigsParam `json:"configs,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "browser_toolset_20260801".
	Type constant.BrowserToolset20260801 `json:"type" default:"browser_toolset_20260801"`
	paramObj
}

// Per-member configuration for `browser_toolset_20260801`: one optional field per
// member tool, keyed by the member name — the same name the member's `tool_use`
// blocks carry. Every member is an accepted key, and a member's defaults apply
// wherever its key is absent. Unknown keys are rejected: the field set is this
// toolset version's complete member set.
type BetaBrowserToolsetConfigs struct {
	// `close_tab`'s config overrides.
	CloseTab BetaBrowserCloseTabConfig `json:"close_tab" api:"nullable"`
	// `double_click`'s config overrides.
	DoubleClick BetaBrowserDoubleClickConfig `json:"double_click" api:"nullable"`
	// `file_upload`'s config overrides.
	FileUpload BetaBrowserFileUploadConfig `json:"file_upload" api:"nullable"`
	// `find`'s config overrides.
	Find BetaBrowserFindConfig `json:"find" api:"nullable"`
	// `form_input`'s config overrides.
	FormInput BetaBrowserFormInputConfig `json:"form_input" api:"nullable"`
	// `get_page_text`'s config overrides.
	GetPageText BetaBrowserGetPageTextConfig `json:"get_page_text" api:"nullable"`
	// `hold_key`'s config overrides.
	HoldKey BetaBrowserHoldKeyConfig `json:"hold_key" api:"nullable"`
	// `hover`'s config overrides.
	Hover BetaBrowserHoverConfig `json:"hover" api:"nullable"`
	// `javascript_exec`'s config overrides.
	JavascriptExec BetaBrowserJavascriptExecConfig `json:"javascript_exec" api:"nullable"`
	// `key`'s config overrides.
	Key BetaBrowserKeyConfig `json:"key" api:"nullable"`
	// `left_click`'s config overrides.
	LeftClick BetaBrowserLeftClickConfig `json:"left_click" api:"nullable"`
	// `left_click_drag`'s config overrides.
	LeftClickDrag BetaBrowserLeftClickDragConfig `json:"left_click_drag" api:"nullable"`
	// `left_mouse_down`'s config overrides.
	LeftMouseDown BetaBrowserLeftMouseDownConfig `json:"left_mouse_down" api:"nullable"`
	// `left_mouse_up`'s config overrides.
	LeftMouseUp BetaBrowserLeftMouseUpConfig `json:"left_mouse_up" api:"nullable"`
	// `list_tabs`'s config overrides.
	ListTabs BetaBrowserListTabsConfig `json:"list_tabs" api:"nullable"`
	// `middle_click`'s config overrides.
	MiddleClick BetaBrowserMiddleClickConfig `json:"middle_click" api:"nullable"`
	// `mouse_move`'s config overrides.
	MouseMove BetaBrowserMouseMoveConfig `json:"mouse_move" api:"nullable"`
	// `navigate`'s config overrides.
	Navigate BetaBrowserNavigateConfig `json:"navigate" api:"nullable"`
	// `new_tab`'s config overrides.
	NewTab BetaBrowserNewTabConfig `json:"new_tab" api:"nullable"`
	// `read_console`'s config overrides.
	ReadConsole BetaBrowserReadConsoleConfig `json:"read_console" api:"nullable"`
	// `read_network`'s config overrides.
	ReadNetwork BetaBrowserReadNetworkConfig `json:"read_network" api:"nullable"`
	// `read_page`'s config overrides.
	ReadPage BetaBrowserReadPageConfig `json:"read_page" api:"nullable"`
	// `right_click`'s config overrides.
	RightClick BetaBrowserRightClickConfig `json:"right_click" api:"nullable"`
	// `screenshot`'s config overrides.
	Screenshot BetaBrowserScreenshotConfig `json:"screenshot" api:"nullable"`
	// `scroll`'s config overrides.
	Scroll BetaBrowserScrollConfig `json:"scroll" api:"nullable"`
	// `scroll_to`'s config overrides.
	ScrollTo BetaBrowserScrollToConfig `json:"scroll_to" api:"nullable"`
	// `switch_tab`'s config overrides.
	SwitchTab BetaBrowserSwitchTabConfig `json:"switch_tab" api:"nullable"`
	// `triple_click`'s config overrides.
	TripleClick BetaBrowserTripleClickConfig `json:"triple_click" api:"nullable"`
	// `type`'s config overrides.
	Type BetaBrowserTypeConfig `json:"type" api:"nullable"`
	// `wait`'s config overrides.
	Wait BetaBrowserWaitConfig `json:"wait" api:"nullable"`
	// `zoom`'s config overrides.
	Zoom BetaBrowserZoomConfig `json:"zoom" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CloseTab       respjson.Field
		DoubleClick    respjson.Field
		FileUpload     respjson.Field
		Find           respjson.Field
		FormInput      respjson.Field
		GetPageText    respjson.Field
		HoldKey        respjson.Field
		Hover          respjson.Field
		JavascriptExec respjson.Field
		Key            respjson.Field
		LeftClick      respjson.Field
		LeftClickDrag  respjson.Field
		LeftMouseDown  respjson.Field
		LeftMouseUp    respjson.Field
		ListTabs       respjson.Field
		MiddleClick    respjson.Field
		MouseMove      respjson.Field
		Navigate       respjson.Field
		NewTab         respjson.Field
		ReadConsole    respjson.Field
		ReadNetwork    respjson.Field
		ReadPage       respjson.Field
		RightClick     respjson.Field
		Screenshot     respjson.Field
		Scroll         respjson.Field
		ScrollTo       respjson.Field
		SwitchTab      respjson.Field
		TripleClick    respjson.Field
		Type           respjson.Field
		Wait           respjson.Field
		Zoom           respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Per-member configuration for `browser_toolset_20260801`: one optional field per
// member tool, keyed by the member name — the same name the member's `tool_use`
// blocks carry. Every member is an accepted key, and a member's defaults apply
// wherever its key is absent. Unknown keys are rejected: the field set is this
// toolset version's complete member set.
type BetaBrowserToolsetConfigsParam struct {
	// `close_tab`'s config overrides.
	CloseTab BetaBrowserCloseTabConfigParam `json:"close_tab,omitzero"`
	// `double_click`'s config overrides.
	DoubleClick BetaBrowserDoubleClickConfigParam `json:"double_click,omitzero"`
	// `file_upload`'s config overrides.
	FileUpload BetaBrowserFileUploadConfigParam `json:"file_upload,omitzero"`
	// `find`'s config overrides.
	Find BetaBrowserFindConfigParam `json:"find,omitzero"`
	// `form_input`'s config overrides.
	FormInput BetaBrowserFormInputConfigParam `json:"form_input,omitzero"`
	// `get_page_text`'s config overrides.
	GetPageText BetaBrowserGetPageTextConfigParam `json:"get_page_text,omitzero"`
	// `hold_key`'s config overrides.
	HoldKey BetaBrowserHoldKeyConfigParam `json:"hold_key,omitzero"`
	// `hover`'s config overrides.
	Hover BetaBrowserHoverConfigParam `json:"hover,omitzero"`
	// `javascript_exec`'s config overrides.
	JavascriptExec BetaBrowserJavascriptExecConfigParam `json:"javascript_exec,omitzero"`
	// `key`'s config overrides.
	Key BetaBrowserKeyConfigParam `json:"key,omitzero"`
	// `left_click`'s config overrides.
	LeftClick BetaBrowserLeftClickConfigParam `json:"left_click,omitzero"`
	// `left_click_drag`'s config overrides.
	LeftClickDrag BetaBrowserLeftClickDragConfigParam `json:"left_click_drag,omitzero"`
	// `left_mouse_down`'s config overrides.
	LeftMouseDown BetaBrowserLeftMouseDownConfigParam `json:"left_mouse_down,omitzero"`
	// `left_mouse_up`'s config overrides.
	LeftMouseUp BetaBrowserLeftMouseUpConfigParam `json:"left_mouse_up,omitzero"`
	// `list_tabs`'s config overrides.
	ListTabs BetaBrowserListTabsConfigParam `json:"list_tabs,omitzero"`
	// `middle_click`'s config overrides.
	MiddleClick BetaBrowserMiddleClickConfigParam `json:"middle_click,omitzero"`
	// `mouse_move`'s config overrides.
	MouseMove BetaBrowserMouseMoveConfigParam `json:"mouse_move,omitzero"`
	// `navigate`'s config overrides.
	Navigate BetaBrowserNavigateConfigParam `json:"navigate,omitzero"`
	// `new_tab`'s config overrides.
	NewTab BetaBrowserNewTabConfigParam `json:"new_tab,omitzero"`
	// `read_console`'s config overrides.
	ReadConsole BetaBrowserReadConsoleConfigParam `json:"read_console,omitzero"`
	// `read_network`'s config overrides.
	ReadNetwork BetaBrowserReadNetworkConfigParam `json:"read_network,omitzero"`
	// `read_page`'s config overrides.
	ReadPage BetaBrowserReadPageConfigParam `json:"read_page,omitzero"`
	// `right_click`'s config overrides.
	RightClick BetaBrowserRightClickConfigParam `json:"right_click,omitzero"`
	// `screenshot`'s config overrides.
	Screenshot BetaBrowserScreenshotConfigParam `json:"screenshot,omitzero"`
	// `scroll`'s config overrides.
	Scroll BetaBrowserScrollConfigParam `json:"scroll,omitzero"`
	// `scroll_to`'s config overrides.
	ScrollTo BetaBrowserScrollToConfigParam `json:"scroll_to,omitzero"`
	// `switch_tab`'s config overrides.
	SwitchTab BetaBrowserSwitchTabConfigParam `json:"switch_tab,omitzero"`
	// `triple_click`'s config overrides.
	TripleClick BetaBrowserTripleClickConfigParam `json:"triple_click,omitzero"`
	// `type`'s config overrides.
	Type BetaBrowserTypeConfigParam `json:"type,omitzero"`
	// `wait`'s config overrides.
	Wait BetaBrowserWaitConfigParam `json:"wait,omitzero"`
	// `zoom`'s config overrides.
	Zoom BetaBrowserZoomConfigParam `json:"zoom,omitzero"`
	paramObj
}

// `triple_click`'s config overrides.
type BetaBrowserTripleClickConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `triple_click`'s config overrides.
type BetaBrowserTripleClickConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Triple left-click at a viewport coordinate or on an element by reference
// (typically selects a line or paragraph).
type BetaBrowserTripleClickInput struct {
	// Where to act: either a viewport coordinate or an element reference.
	Target BetaBrowserClickTargetUnion `json:"target" api:"required"`
	// Optional modifier key chord to hold for the duration of this action (e.g.
	// "shift", "ctrl+shift", "cmd+alt").
	Modifiers string `json:"modifiers" api:"nullable"`
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Target      respjson.Field
		Modifiers   respjson.Field
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserTripleClickToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Triple left-click at a viewport coordinate or on an element by reference
	// (typically selects a line or paragraph).
	Input       BetaBrowserTripleClickInput `json:"input" api:"required"`
	Name        constant.TripleClick        `json:"name" default:"triple_click"`
	ToolsetName constant.Browser            `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse            `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `type`'s config overrides.
type BetaBrowserTypeConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `type`'s config overrides.
type BetaBrowserTypeConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Type a literal string at the current focus.
type BetaBrowserTypeInput struct {
	// The text to type.
	Text string `json:"text" api:"required"`
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Text        respjson.Field
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserTypeToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Type a literal string at the current focus.
	Input       BetaBrowserTypeInput `json:"input" api:"required"`
	Name        constant.Type        `json:"name" default:"type"`
	ToolsetName constant.Browser     `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse     `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `wait`'s config overrides.
type BetaBrowserWaitConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `wait`'s config overrides.
type BetaBrowserWaitConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Pause for the given duration.
type BetaBrowserWaitInput struct {
	// Seconds to wait (maximum 30).
	Duration float64 `json:"duration" api:"required"`
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Duration    respjson.Field
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserWaitToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Pause for the given duration.
	Input       BetaBrowserWaitInput `json:"input" api:"required"`
	Name        constant.Wait        `json:"name" default:"wait"`
	ToolsetName constant.Browser     `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse     `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `zoom`'s config overrides.
type BetaBrowserZoomConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `zoom`'s config overrides.
type BetaBrowserZoomConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Return a cropped screenshot of the given viewport region, scaled up for closer
// inspection — useful for small icons, buttons, or text. Coordinates are in the
// same viewport-pixel space as a full screenshot.
type BetaBrowserZoomInput struct {
	// [x0, y0, x1, y1] in viewport pixels.
	Region []int64 `json:"region" api:"required"`
	// Tab to act on. Defaults to the active tab when omitted.
	TabID string `json:"tab_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Region      respjson.Field
		TabID       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaBrowserZoomToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Return a cropped screenshot of the given viewport region, scaled up for closer
	// inspection — useful for small icons, buttons, or text. Coordinates are in the
	// same viewport-pixel space as a full screenshot.
	Input       BetaBrowserZoomInput `json:"input" api:"required"`
	Name        constant.Zoom        `json:"name" default:"zoom"`
	ToolsetName constant.Browser     `json:"toolset_name" default:"browser"`
	Type        constant.ToolUse     `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaCacheControlEphemeral struct {
	Type constant.Ephemeral `json:"type" default:"ephemeral"`
	// The time-to-live for the cache control breakpoint.
	//
	// This may be one the following values:
	//
	//   - `5m`: 5 minutes
	//   - `1h`: 1 hour
	//
	// Defaults to `5m`. See
	// [prompt caching pricing](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
	// for details.
	//
	// Any of "5m", "1h".
	TTL BetaCacheControlEphemeralTTL `json:"ttl"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		TTL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The time-to-live for the cache control breakpoint.
//
// This may be one the following values:
//
//   - `5m`: 5 minutes
//   - `1h`: 1 hour
//
// Defaults to `5m`. See
// [prompt caching pricing](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
// for details.
type BetaCacheControlEphemeralTTL string

const (
	BetaCacheControlEphemeralTTLTTL5m BetaCacheControlEphemeralTTL = "5m"
	BetaCacheControlEphemeralTTLTTL1h BetaCacheControlEphemeralTTL = "1h"
)

func NewBetaCacheControlEphemeralParam() BetaCacheControlEphemeralParam {
	return BetaCacheControlEphemeralParam{
		Type: "ephemeral",
	}
}

// This struct has a constant value, construct it with
// [NewBetaCacheControlEphemeralParam].
type BetaCacheControlEphemeralParam struct {
	// The time-to-live for the cache control breakpoint.
	//
	// This may be one the following values:
	//
	//   - `5m`: 5 minutes
	//   - `1h`: 1 hour
	//
	// Defaults to `5m`. See
	// [prompt caching pricing](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
	// for details.
	//
	// Any of "5m", "1h".
	TTL  BetaCacheControlEphemeralTTL `json:"ttl,omitzero"`
	Type constant.Ephemeral           `json:"type" default:"ephemeral"`
	paramObj
}

type BetaCacheCreation struct {
	// The number of input tokens used to create the 1 hour cache entry.
	Ephemeral1hInputTokens int64 `json:"ephemeral_1h_input_tokens" api:"required"`
	// The number of input tokens used to create the 5 minute cache entry.
	Ephemeral5mInputTokens int64 `json:"ephemeral_5m_input_tokens" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Ephemeral1hInputTokens respjson.Field
		Ephemeral5mInputTokens respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// A `cache_miss_reason` for a request whose `messages` differ from the previous
// request's in an earlier entry, instead of only having entries appended. The
// `model`, `system`, and `tools` match.
//
// See the
// [cache diagnostics guide](https://platform.claude.com/docs/en/build-with-claude/cache-diagnostics#cache-miss-reason-types)
// to learn what to change for each reason.
type BetaCacheMissMessagesChanged struct {
	// Approximate number of input tokens that would have been read from cache had the
	// prefix matched the previous request.
	CacheMissedInputTokens int64                    `json:"cache_missed_input_tokens" api:"required"`
	Type                   constant.MessagesChanged `json:"type" default:"messages_changed"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CacheMissedInputTokens respjson.Field
		Type                   respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// A `cache_miss_reason` for a request whose `model` or `speed` differs from the
// previous request's.
//
// See the
// [cache diagnostics guide](https://platform.claude.com/docs/en/build-with-claude/cache-diagnostics#cache-miss-reason-types)
// to learn what to change for each reason.
type BetaCacheMissModelChanged struct {
	// Approximate number of input tokens that would have been read from cache had the
	// prefix matched the previous request.
	CacheMissedInputTokens int64                 `json:"cache_missed_input_tokens" api:"required"`
	Type                   constant.ModelChanged `json:"type" default:"model_changed"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CacheMissedInputTokens respjson.Field
		Type                   respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// A `cache_miss_reason` for when the API doesn't have a stored record of the
// request that `diagnostics.previous_message_id` references.
//
// This doesn't mean that this request changed.
//
// See the
// [cache diagnostics guide](https://platform.claude.com/docs/en/build-with-claude/cache-diagnostics#cache-miss-reason-types)
// to learn what to change for each reason.
type BetaCacheMissPreviousMessageNotFound struct {
	Type constant.PreviousMessageNotFound `json:"type" default:"previous_message_not_found"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// BetaCacheMissReasonUnion contains all possible properties and values from
// [BetaCacheMissModelChanged], [BetaCacheMissSystemChanged],
// [BetaCacheMissToolsChanged], [BetaCacheMissMessagesChanged],
// [BetaCacheMissPreviousMessageNotFound], [BetaCacheMissUnavailable].
//
// Use the [BetaCacheMissReasonUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaCacheMissReasonUnion struct {
	CacheMissedInputTokens int64 `json:"cache_missed_input_tokens"`
	// Any of "model_changed", "system_changed", "tools_changed", "messages_changed",
	// "previous_message_not_found", "unavailable".
	Type string `json:"type"`
	JSON struct {
		CacheMissedInputTokens respjson.Field
		Type                   respjson.Field
		raw                    string
	} `json:"-"`
}

// A `cache_miss_reason` for a request whose `system` differs from the previous
// request's.
//
// See the
// [cache diagnostics guide](https://platform.claude.com/docs/en/build-with-claude/cache-diagnostics#cache-miss-reason-types)
// to learn what to change for each reason.
type BetaCacheMissSystemChanged struct {
	// Approximate number of input tokens that would have been read from cache had the
	// prefix matched the previous request.
	CacheMissedInputTokens int64                  `json:"cache_missed_input_tokens" api:"required"`
	Type                   constant.SystemChanged `json:"type" default:"system_changed"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CacheMissedInputTokens respjson.Field
		Type                   respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// A `cache_miss_reason` for a request whose `tools` differ from the previous
// request's, for example because tools were added, removed, or reordered.
//
// See the
// [cache diagnostics guide](https://platform.claude.com/docs/en/build-with-claude/cache-diagnostics#cache-miss-reason-types)
// to learn what to change for each reason.
type BetaCacheMissToolsChanged struct {
	// Approximate number of input tokens that would have been read from cache had the
	// prefix matched the previous request.
	CacheMissedInputTokens int64                 `json:"cache_missed_input_tokens" api:"required"`
	Type                   constant.ToolsChanged `json:"type" default:"tools_changed"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CacheMissedInputTokens respjson.Field
		Type                   respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// A `cache_miss_reason` for when the API can't give a diagnosis. The request
// itself was processed normally.
//
// This includes a request whose `model`, `system`, and `tools` match the previous
// request's but whose other prompt-affecting parameters, such as `thinking` or
// `tool_choice`, differ.
//
// See the
// [cache diagnostics guide](https://platform.claude.com/docs/en/build-with-claude/cache-diagnostics#cache-miss-reason-types)
// to learn what to change for each reason.
type BetaCacheMissUnavailable struct {
	Type constant.Unavailable `json:"type" default:"unavailable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaCitationCharLocation struct {
	CitedText      string                `json:"cited_text" api:"required"`
	DocumentIndex  int64                 `json:"document_index" api:"required"`
	DocumentTitle  string                `json:"document_title" api:"required"`
	EndCharIndex   int64                 `json:"end_char_index" api:"required"`
	FileID         string                `json:"file_id" api:"required"`
	StartCharIndex int64                 `json:"start_char_index" api:"required"`
	Type           constant.CharLocation `json:"type" default:"char_location"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CitedText      respjson.Field
		DocumentIndex  respjson.Field
		DocumentTitle  respjson.Field
		EndCharIndex   respjson.Field
		FileID         respjson.Field
		StartCharIndex respjson.Field
		Type           respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// The properties CitedText, DocumentIndex, DocumentTitle, EndCharIndex,
// StartCharIndex, Type are required.
type BetaCitationCharLocationParam struct {
	DocumentTitle  param.Opt[string] `json:"document_title,omitzero" api:"required"`
	CitedText      string            `json:"cited_text" api:"required"`
	DocumentIndex  int64             `json:"document_index" api:"required"`
	EndCharIndex   int64             `json:"end_char_index" api:"required"`
	StartCharIndex int64             `json:"start_char_index" api:"required"`
	// This field can be elided, and will marshal its zero value as "char_location".
	Type constant.CharLocation `json:"type" default:"char_location"`
	paramObj
}

type BetaCitationConfig struct {
	Enabled bool `json:"enabled" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Enabled     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaCitationContentBlockLocation struct {
	// The full text of the cited block range, concatenated.
	//
	// Always equals the contents of `content[start_block_index:end_block_index]`
	// joined together. The text block is the minimal citable unit; this field is never
	// a substring of a single block. Not counted toward output tokens, and not counted
	// toward input tokens when sent back in subsequent turns.
	CitedText     string `json:"cited_text" api:"required"`
	DocumentIndex int64  `json:"document_index" api:"required"`
	DocumentTitle string `json:"document_title" api:"required"`
	// Exclusive 0-based end index of the cited block range in the source's `content`
	// array.
	//
	// Always greater than `start_block_index`; a single-block citation has
	// `end_block_index = start_block_index + 1`.
	EndBlockIndex int64  `json:"end_block_index" api:"required"`
	FileID        string `json:"file_id" api:"required"`
	// 0-based index of the first cited block in the source's `content` array.
	StartBlockIndex int64                         `json:"start_block_index" api:"required"`
	Type            constant.ContentBlockLocation `json:"type" default:"content_block_location"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CitedText       respjson.Field
		DocumentIndex   respjson.Field
		DocumentTitle   respjson.Field
		EndBlockIndex   respjson.Field
		FileID          respjson.Field
		StartBlockIndex respjson.Field
		Type            respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// The properties CitedText, DocumentIndex, DocumentTitle, EndBlockIndex,
// StartBlockIndex, Type are required.
type BetaCitationContentBlockLocationParam struct {
	DocumentTitle param.Opt[string] `json:"document_title,omitzero" api:"required"`
	// The full text of the cited block range, concatenated.
	//
	// Always equals the contents of `content[start_block_index:end_block_index]`
	// joined together. The text block is the minimal citable unit; this field is never
	// a substring of a single block. Not counted toward output tokens, and not counted
	// toward input tokens when sent back in subsequent turns.
	CitedText     string `json:"cited_text" api:"required"`
	DocumentIndex int64  `json:"document_index" api:"required"`
	// Exclusive 0-based end index of the cited block range in the source's `content`
	// array.
	//
	// Always greater than `start_block_index`; a single-block citation has
	// `end_block_index = start_block_index + 1`.
	EndBlockIndex int64 `json:"end_block_index" api:"required"`
	// 0-based index of the first cited block in the source's `content` array.
	StartBlockIndex int64 `json:"start_block_index" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "content_block_location".
	Type constant.ContentBlockLocation `json:"type" default:"content_block_location"`
	paramObj
}

type BetaCitationPageLocation struct {
	CitedText       string                `json:"cited_text" api:"required"`
	DocumentIndex   int64                 `json:"document_index" api:"required"`
	DocumentTitle   string                `json:"document_title" api:"required"`
	EndPageNumber   int64                 `json:"end_page_number" api:"required"`
	FileID          string                `json:"file_id" api:"required"`
	StartPageNumber int64                 `json:"start_page_number" api:"required"`
	Type            constant.PageLocation `json:"type" default:"page_location"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CitedText       respjson.Field
		DocumentIndex   respjson.Field
		DocumentTitle   respjson.Field
		EndPageNumber   respjson.Field
		FileID          respjson.Field
		StartPageNumber respjson.Field
		Type            respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// The properties CitedText, DocumentIndex, DocumentTitle, EndPageNumber,
// StartPageNumber, Type are required.
type BetaCitationPageLocationParam struct {
	DocumentTitle   param.Opt[string] `json:"document_title,omitzero" api:"required"`
	CitedText       string            `json:"cited_text" api:"required"`
	DocumentIndex   int64             `json:"document_index" api:"required"`
	EndPageNumber   int64             `json:"end_page_number" api:"required"`
	StartPageNumber int64             `json:"start_page_number" api:"required"`
	// This field can be elided, and will marshal its zero value as "page_location".
	Type constant.PageLocation `json:"type" default:"page_location"`
	paramObj
}

type BetaCitationSearchResultLocation struct {
	// The full text of the cited block range, concatenated.
	//
	// Always equals the contents of `content[start_block_index:end_block_index]`
	// joined together. The text block is the minimal citable unit; this field is never
	// a substring of a single block. Not counted toward output tokens, and not counted
	// toward input tokens when sent back in subsequent turns.
	CitedText string `json:"cited_text" api:"required"`
	// Exclusive 0-based end index of the cited block range in the source's `content`
	// array.
	//
	// Always greater than `start_block_index`; a single-block citation has
	// `end_block_index = start_block_index + 1`.
	EndBlockIndex int64 `json:"end_block_index" api:"required"`
	// 0-based index of the cited search result among all `search_result` content
	// blocks in the request, in the order they appear across messages and tool
	// results.
	//
	// Counted separately from `document_index`; server-side web search results are not
	// included in this count.
	SearchResultIndex int64  `json:"search_result_index" api:"required"`
	Source            string `json:"source" api:"required"`
	// 0-based index of the first cited block in the source's `content` array.
	StartBlockIndex int64                         `json:"start_block_index" api:"required"`
	Title           string                        `json:"title" api:"required"`
	Type            constant.SearchResultLocation `json:"type" default:"search_result_location"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CitedText         respjson.Field
		EndBlockIndex     respjson.Field
		SearchResultIndex respjson.Field
		Source            respjson.Field
		StartBlockIndex   respjson.Field
		Title             respjson.Field
		Type              respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// The properties CitedText, EndBlockIndex, SearchResultIndex, Source,
// StartBlockIndex, Title, Type are required.
type BetaCitationSearchResultLocationParam struct {
	Title param.Opt[string] `json:"title,omitzero" api:"required"`
	// The full text of the cited block range, concatenated.
	//
	// Always equals the contents of `content[start_block_index:end_block_index]`
	// joined together. The text block is the minimal citable unit; this field is never
	// a substring of a single block. Not counted toward output tokens, and not counted
	// toward input tokens when sent back in subsequent turns.
	CitedText string `json:"cited_text" api:"required"`
	// Exclusive 0-based end index of the cited block range in the source's `content`
	// array.
	//
	// Always greater than `start_block_index`; a single-block citation has
	// `end_block_index = start_block_index + 1`.
	EndBlockIndex int64 `json:"end_block_index" api:"required"`
	// 0-based index of the cited search result among all `search_result` content
	// blocks in the request, in the order they appear across messages and tool
	// results.
	//
	// Counted separately from `document_index`; server-side web search results are not
	// included in this count.
	SearchResultIndex int64  `json:"search_result_index" api:"required"`
	Source            string `json:"source" api:"required"`
	// 0-based index of the first cited block in the source's `content` array.
	StartBlockIndex int64 `json:"start_block_index" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "search_result_location".
	Type constant.SearchResultLocation `json:"type" default:"search_result_location"`
	paramObj
}

// The properties CitedText, EncryptedIndex, Title, Type, URL are required.
type BetaCitationWebSearchResultLocationParam struct {
	Title          param.Opt[string] `json:"title,omitzero" api:"required"`
	CitedText      string            `json:"cited_text" api:"required"`
	EncryptedIndex string            `json:"encrypted_index" api:"required"`
	URL            string            `json:"url" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "web_search_result_location".
	Type constant.WebSearchResultLocation `json:"type" default:"web_search_result_location"`
	paramObj
}

type BetaCitationsConfigParamResp struct {
	Enabled bool `json:"enabled"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Enabled     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaCitationsConfigParam struct {
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

type BetaCitationsDelta struct {
	Citation BetaCitationsDeltaCitationUnion `json:"citation" api:"required"`
	Type     constant.CitationsDelta         `json:"type" default:"citations_delta"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Citation    respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// BetaCitationsDeltaCitationUnion contains all possible properties and values from
// [BetaCitationCharLocation], [BetaCitationPageLocation],
// [BetaCitationContentBlockLocation], [BetaCitationsWebSearchResultLocation],
// [BetaCitationSearchResultLocation].
//
// Use the [BetaCitationsDeltaCitationUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaCitationsDeltaCitationUnion struct {
	CitedText     string `json:"cited_text"`
	DocumentIndex int64  `json:"document_index"`
	DocumentTitle string `json:"document_title"`
	// This field is from variant [BetaCitationCharLocation].
	EndCharIndex int64  `json:"end_char_index"`
	FileID       string `json:"file_id"`
	// This field is from variant [BetaCitationCharLocation].
	StartCharIndex int64 `json:"start_char_index"`
	// Any of "char_location", "page_location", "content_block_location",
	// "web_search_result_location", "search_result_location".
	Type string `json:"type"`
	// This field is from variant [BetaCitationPageLocation].
	EndPageNumber int64 `json:"end_page_number"`
	// This field is from variant [BetaCitationPageLocation].
	StartPageNumber int64 `json:"start_page_number"`
	EndBlockIndex   int64 `json:"end_block_index"`
	StartBlockIndex int64 `json:"start_block_index"`
	// This field is from variant [BetaCitationsWebSearchResultLocation].
	EncryptedIndex string `json:"encrypted_index"`
	Title          string `json:"title"`
	// This field is from variant [BetaCitationsWebSearchResultLocation].
	URL string `json:"url"`
	// This field is from variant [BetaCitationSearchResultLocation].
	SearchResultIndex int64 `json:"search_result_index"`
	// This field is from variant [BetaCitationSearchResultLocation].
	Source string `json:"source"`
	JSON   struct {
		CitedText         respjson.Field
		DocumentIndex     respjson.Field
		DocumentTitle     respjson.Field
		EndCharIndex      respjson.Field
		FileID            respjson.Field
		StartCharIndex    respjson.Field
		Type              respjson.Field
		EndPageNumber     respjson.Field
		StartPageNumber   respjson.Field
		EndBlockIndex     respjson.Field
		StartBlockIndex   respjson.Field
		EncryptedIndex    respjson.Field
		Title             respjson.Field
		URL               respjson.Field
		SearchResultIndex respjson.Field
		Source            respjson.Field
		raw               string
	} `json:"-"`
}

type BetaCitationsWebSearchResultLocation struct {
	CitedText      string                           `json:"cited_text" api:"required"`
	EncryptedIndex string                           `json:"encrypted_index" api:"required"`
	Title          string                           `json:"title" api:"required"`
	Type           constant.WebSearchResultLocation `json:"type" default:"web_search_result_location"`
	URL            string                           `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CitedText      respjson.Field
		EncryptedIndex respjson.Field
		Title          respjson.Field
		Type           respjson.Field
		URL            respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// The property Type is required.
type BetaClearThinking20251015EditParam struct {
	// Number of most recent assistant turns to keep thinking blocks for. Older turns
	// will have their thinking blocks removed.
	Keep BetaClearThinking20251015EditKeepUnionParam `json:"keep,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "clear_thinking_20251015".
	Type constant.ClearThinking20251015 `json:"type" default:"clear_thinking_20251015"`
	paramObj
}

// Number of most recent assistant turns to keep thinking blocks for. Older turns
// will have their thinking blocks removed.
//
// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaClearThinking20251015EditKeepUnionParam struct {
	OfThinkingTurns    *BetaThinkingTurnsParam    `json:",omitzero,inline"`
	OfAllThinkingTurns *BetaAllThinkingTurnsParam `json:",omitzero,inline"`
	// Construct this variant with constant.ValueOf[constant.All]()
	OfAll constant.All `json:",omitzero,inline"`
	paramUnion
}

type BetaClearThinking20251015EditResponse struct {
	// Number of input tokens cleared by this edit.
	ClearedInputTokens int64 `json:"cleared_input_tokens" api:"required"`
	// Number of thinking turns that were cleared.
	ClearedThinkingTurns int64 `json:"cleared_thinking_turns" api:"required"`
	// The type of context management edit applied.
	Type constant.ClearThinking20251015 `json:"type" default:"clear_thinking_20251015"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ClearedInputTokens   respjson.Field
		ClearedThinkingTurns respjson.Field
		Type                 respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// The property Type is required.
type BetaClearToolUses20250919EditParam struct {
	// Whether to clear all tool inputs (bool) or specific tool inputs to clear (list)
	ClearToolInputs BetaClearToolUses20250919EditClearToolInputsUnionParam `json:"clear_tool_inputs,omitzero"`
	// Tool names whose uses are preserved from clearing
	ExcludeTools []string `json:"exclude_tools,omitzero"`
	// Minimum number of tokens that must be cleared when triggered. Context will only
	// be modified if at least this many tokens can be removed.
	ClearAtLeast BetaInputTokensClearAtLeastParam `json:"clear_at_least,omitzero"`
	// Number of tool uses to retain in the conversation
	Keep BetaToolUsesKeepParam `json:"keep,omitzero"`
	// Condition that triggers the context management strategy
	Trigger BetaClearToolUses20250919EditTriggerUnionParam `json:"trigger,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "clear_tool_uses_20250919".
	Type constant.ClearToolUses20250919 `json:"type" default:"clear_tool_uses_20250919"`
	paramObj
}

// Whether to clear all tool inputs (bool) or specific tool inputs to clear (list)
//
// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaClearToolUses20250919EditClearToolInputsUnionParam struct {
	OfBool        param.Opt[bool] `json:",omitzero,inline"`
	OfStringArray []string        `json:",omitzero,inline"`
	paramUnion
}

// Condition that triggers the context management strategy
//
// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaClearToolUses20250919EditTriggerUnionParam struct {
	OfInputTokens *BetaInputTokensTriggerParam `json:",omitzero,inline" variant:"input_tokens"`
	OfToolUses    *BetaToolUsesTriggerParam    `json:",omitzero,inline" variant:"tool_uses"`
	paramUnion    `discriminator:"type"`
}

type BetaClearToolUses20250919EditResponse struct {
	// Number of input tokens cleared by this edit.
	ClearedInputTokens int64 `json:"cleared_input_tokens" api:"required"`
	// Number of tool uses that were cleared.
	ClearedToolUses int64 `json:"cleared_tool_uses" api:"required"`
	// The type of context management edit applied.
	Type constant.ClearToolUses20250919 `json:"type" default:"clear_tool_uses_20250919"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ClearedInputTokens respjson.Field
		ClearedToolUses    respjson.Field
		Type               respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

type BetaCodeExecutionOutputBlock struct {
	FileID string                       `json:"file_id" api:"required"`
	Type   constant.CodeExecutionOutput `json:"type" default:"code_execution_output"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FileID      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The properties FileID, Type are required.
type BetaCodeExecutionOutputBlockParam struct {
	FileID string `json:"file_id" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "code_execution_output".
	Type constant.CodeExecutionOutput `json:"type" default:"code_execution_output"`
	paramObj
}

type BetaCodeExecutionResultBlock struct {
	Content    []BetaCodeExecutionOutputBlock `json:"content" api:"required"`
	ReturnCode int64                          `json:"return_code" api:"required"`
	Stderr     string                         `json:"stderr" api:"required"`
	Stdout     string                         `json:"stdout" api:"required"`
	Type       constant.CodeExecutionResult   `json:"type" default:"code_execution_result"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content     respjson.Field
		ReturnCode  respjson.Field
		Stderr      respjson.Field
		Stdout      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The properties Content, ReturnCode, Stderr, Stdout, Type are required.
type BetaCodeExecutionResultBlockParam struct {
	Content    []BetaCodeExecutionOutputBlockParam `json:"content,omitzero" api:"required"`
	ReturnCode int64                               `json:"return_code" api:"required"`
	Stderr     string                              `json:"stderr" api:"required"`
	Stdout     string                              `json:"stdout" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "code_execution_result".
	Type constant.CodeExecutionResult `json:"type" default:"code_execution_result"`
	paramObj
}

type BetaCodeExecutionTool20250522 struct {
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.CodeExecution         `json:"name" default:"code_execution"`
	Type constant.CodeExecution20250522 `json:"type" default:"code_execution_20250522"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading bool `json:"defer_loading"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name           respjson.Field
		Type           respjson.Field
		AllowedCallers respjson.Field
		CacheControl   respjson.Field
		DeferLoading   respjson.Field
		Strict         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// The properties Name, Type are required.
type BetaCodeExecutionTool20250522Param struct {
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as "code_execution".
	Name constant.CodeExecution `json:"name" default:"code_execution"`
	// This field can be elided, and will marshal its zero value as
	// "code_execution_20250522".
	Type constant.CodeExecution20250522 `json:"type" default:"code_execution_20250522"`
	paramObj
}

type BetaCodeExecutionTool20250825 struct {
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.CodeExecution         `json:"name" default:"code_execution"`
	Type constant.CodeExecution20250825 `json:"type" default:"code_execution_20250825"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading bool `json:"defer_loading"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name           respjson.Field
		Type           respjson.Field
		AllowedCallers respjson.Field
		CacheControl   respjson.Field
		DeferLoading   respjson.Field
		Strict         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// The properties Name, Type are required.
type BetaCodeExecutionTool20250825Param struct {
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as "code_execution".
	Name constant.CodeExecution `json:"name" default:"code_execution"`
	// This field can be elided, and will marshal its zero value as
	// "code_execution_20250825".
	Type constant.CodeExecution20250825 `json:"type" default:"code_execution_20250825"`
	paramObj
}

// A `tools` entry for the code execution tool, version `code_execution_20260120`.
// It adds REPL state persistence to version `code_execution_20250825`.
//
// REPL state persistence applies with programmatic tool calling. With it, the
// Python interpreter state, such as variable bindings, persists across requests
// that reuse the container.
//
// See the
// [code execution tool guide](https://platform.claude.com/docs/en/agents-and-tools/tool-use/code-execution-tool#tool-versions)
// to learn what each tool version adds.
type BetaCodeExecutionTool20260120 struct {
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.CodeExecution         `json:"name" default:"code_execution"`
	Type constant.CodeExecution20260120 `json:"type" default:"code_execution_20260120"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading bool `json:"defer_loading"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name           respjson.Field
		Type           respjson.Field
		AllowedCallers respjson.Field
		CacheControl   respjson.Field
		DeferLoading   respjson.Field
		Strict         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// A `tools` entry for the code execution tool, version `code_execution_20260120`.
// It adds REPL state persistence to version `code_execution_20250825`.
//
// REPL state persistence applies with programmatic tool calling. With it, the
// Python interpreter state, such as variable bindings, persists across requests
// that reuse the container.
//
// See the
// [code execution tool guide](https://platform.claude.com/docs/en/agents-and-tools/tool-use/code-execution-tool#tool-versions)
// to learn what each tool version adds.
//
// The properties Name, Type are required.
type BetaCodeExecutionTool20260120Param struct {
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as "code_execution".
	Name constant.CodeExecution `json:"name" default:"code_execution"`
	// This field can be elided, and will marshal its zero value as
	// "code_execution_20260120".
	Type constant.CodeExecution20260120 `json:"type" default:"code_execution_20260120"`
	paramObj
}

// Code execution tool with REPL state persistence.
type BetaCodeExecutionTool20260521 struct {
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.CodeExecution         `json:"name" default:"code_execution"`
	Type constant.CodeExecution20260521 `json:"type" default:"code_execution_20260521"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading bool `json:"defer_loading"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name           respjson.Field
		Type           respjson.Field
		AllowedCallers respjson.Field
		CacheControl   respjson.Field
		DeferLoading   respjson.Field
		Strict         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Code execution tool with REPL state persistence.
//
// The properties Name, Type are required.
type BetaCodeExecutionTool20260521Param struct {
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as "code_execution".
	Name constant.CodeExecution `json:"name" default:"code_execution"`
	// This field can be elided, and will marshal its zero value as
	// "code_execution_20260521".
	Type constant.CodeExecution20260521 `json:"type" default:"code_execution_20260521"`
	paramObj
}

type BetaCodeExecutionToolResultBlock struct {
	Content   BetaCodeExecutionToolResultBlockContentUnion `json:"content" api:"required"`
	ToolUseID string                                       `json:"tool_use_id" api:"required"`
	Type      constant.CodeExecutionToolResult             `json:"type" default:"code_execution_tool_result"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content     respjson.Field
		ToolUseID   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// BetaCodeExecutionToolResultBlockContentUnion contains all possible properties
// and values from [BetaCodeExecutionToolResultErrorObject],
// [BetaCodeExecutionResultBlock], [BetaEncryptedCodeExecutionResultBlock].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaCodeExecutionToolResultBlockContentUnion struct {
	// This field is from variant [BetaCodeExecutionToolResultErrorObject].
	ErrorCode  BetaCodeExecutionToolResultErrorCode `json:"error_code"`
	Type       string                               `json:"type"`
	Content    []BetaCodeExecutionOutputBlock       `json:"content"`
	ReturnCode int64                                `json:"return_code"`
	Stderr     string                               `json:"stderr"`
	// This field is from variant [BetaCodeExecutionResultBlock].
	Stdout string `json:"stdout"`
	// This field is from variant [BetaEncryptedCodeExecutionResultBlock].
	EncryptedStdout string `json:"encrypted_stdout"`
	JSON            struct {
		ErrorCode       respjson.Field
		Type            respjson.Field
		Content         respjson.Field
		ReturnCode      respjson.Field
		Stderr          respjson.Field
		Stdout          respjson.Field
		EncryptedStdout respjson.Field
		raw             string
	} `json:"-"`
}

// The properties Content, ToolUseID, Type are required.
type BetaCodeExecutionToolResultBlockParam struct {
	Content   BetaCodeExecutionToolResultBlockParamContentUnion `json:"content,omitzero" api:"required"`
	ToolUseID string                                            `json:"tool_use_id" api:"required"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "code_execution_tool_result".
	Type constant.CodeExecutionToolResult `json:"type" default:"code_execution_tool_result"`
	paramObj
}

func BetaNewCodeExecutionToolRequestError(errorCode BetaCodeExecutionToolResultErrorCode) BetaCodeExecutionToolResultBlockParamContentUnion {
	var variant BetaCodeExecutionToolResultErrorParam
	variant.ErrorCode = errorCode
	return BetaCodeExecutionToolResultBlockParamContentUnion{OfError: &variant}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaCodeExecutionToolResultBlockParamContentUnion struct {
	OfError                                    *BetaCodeExecutionToolResultErrorParam      `json:",omitzero,inline"`
	OfResultBlock                              *BetaCodeExecutionResultBlockParam          `json:",omitzero,inline"`
	OfRequestEncryptedCodeExecutionResultBlock *BetaEncryptedCodeExecutionResultBlockParam `json:",omitzero,inline"`
	paramUnion
}

type BetaCodeExecutionToolResultErrorCode string

const (
	BetaCodeExecutionToolResultErrorCodeInvalidToolInput      BetaCodeExecutionToolResultErrorCode = "invalid_tool_input"
	BetaCodeExecutionToolResultErrorCodeUnavailable           BetaCodeExecutionToolResultErrorCode = "unavailable"
	BetaCodeExecutionToolResultErrorCodeTooManyRequests       BetaCodeExecutionToolResultErrorCode = "too_many_requests"
	BetaCodeExecutionToolResultErrorCodeExecutionTimeExceeded BetaCodeExecutionToolResultErrorCode = "execution_time_exceeded"
)

type BetaCodeExecutionToolResultErrorObject struct {
	// Any of "invalid_tool_input", "unavailable", "too_many_requests",
	// "execution_time_exceeded".
	ErrorCode BetaCodeExecutionToolResultErrorCode  `json:"error_code" api:"required"`
	Type      constant.CodeExecutionToolResultError `json:"type" default:"code_execution_tool_result_error"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ErrorCode   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The properties ErrorCode, Type are required.
type BetaCodeExecutionToolResultErrorParam struct {
	// Any of "invalid_tool_input", "unavailable", "too_many_requests",
	// "execution_time_exceeded".
	ErrorCode BetaCodeExecutionToolResultErrorCode `json:"error_code,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "code_execution_tool_result_error".
	Type constant.CodeExecutionToolResultError `json:"type" default:"code_execution_tool_result_error"`
	paramObj
}

// Automatically compact older context when reaching the configured trigger
// threshold.
//
// The property Type is required.
type BetaCompact20260112EditParam struct {
	// Additional instructions for summarization.
	Instructions param.Opt[string] `json:"instructions,omitzero"`
	// Whether to pause after compaction and return the compaction block to the user.
	PauseAfterCompaction param.Opt[bool] `json:"pause_after_compaction,omitzero"`
	// When to trigger compaction. Defaults to 150000 input tokens.
	Trigger BetaInputTokensTriggerParam `json:"trigger,omitzero"`
	// This field can be elided, and will marshal its zero value as "compact_20260112".
	Type constant.Compact20260112 `json:"type" default:"compact_20260112"`
	paramObj
}

// A summary that stands in for the messages it summarizes.
//
// A block that carries a `signature` (the compact-2026-09-04 beta) never has null
// content. A block without a `signature` has null content when no summary was
// produced. A block with null content can be sent back as returned, and the server
// ignores it.
type BetaCompactionBlock struct {
	// The summary text, or null when no summary was produced. Never null on a block
	// that carries a `signature`.
	Content string `json:"content" api:"required"`
	// Opaque metadata from prior compaction, to be round-tripped verbatim
	EncryptedContent string              `json:"encrypted_content" api:"required"`
	Type             constant.Compaction `json:"type" default:"compaction"`
	// Signature over the summary, to be sent back with the block verbatim
	Signature string `json:"signature" api:"nullable"`
	// Under compact-2026-09-04, the `tool_addition` and `tool_removal` blocks that
	// take the request's `tools` to the tool set in effect when the summarized
	// messages end. Absent, never `[]`, when those messages held no tool block or the
	// server did not record the changes. The request's `tools` then apply after the
	// summary, and a caller that still needs the changes sends them itself in a
	// `role: "system"` message after the block. Send the block back unchanged. `null`
	// and `[]` sent back mean absent.
	ToolChanges []BetaCompactionBlockToolChangeUnion `json:"tool_changes" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content          respjson.Field
		EncryptedContent respjson.Field
		Type             respjson.Field
		Signature        respjson.Field
		ToolChanges      respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// BetaCompactionBlockToolChangeUnion contains all possible properties and values
// from [BetaResponseToolAdditionBlock], [BetaResponseToolRemovalBlock].
//
// Use the [BetaCompactionBlockToolChangeUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaCompactionBlockToolChangeUnion struct {
	// This field is a union of [BetaResponseToolAdditionBlockToolUnion],
	// [BetaResponseToolRemovalBlockToolUnion]
	Tool BetaCompactionBlockToolChangeUnionTool `json:"tool"`
	// Any of "tool_addition", "tool_removal".
	Type string `json:"type"`
	JSON struct {
		Tool respjson.Field
		Type respjson.Field
		raw  string
	} `json:"-"`
}

// BetaCompactionBlockToolChangeUnionTool is an implicit subunion of
// [BetaCompactionBlockToolChangeUnion]. BetaCompactionBlockToolChangeUnionTool
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaCompactionBlockToolChangeUnion].
type BetaCompactionBlockToolChangeUnionTool struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	ServerName string `json:"server_name"`
	// This field is from variant [BetaResponseToolAdditionBlockToolUnion].
	Definition BetaResponseToolUnion `json:"definition"`
	JSON       struct {
		Name       respjson.Field
		Type       respjson.Field
		ServerName respjson.Field
		Definition respjson.Field
		raw        string
	} `json:"-"`
}

// A compaction block containing summary of previous context.
//
// Users should round-trip these blocks from responses to subsequent requests to
// maintain context across compaction boundaries.
//
// When content is None, the block represents a failed compaction. The server
// treats these as no-ops. Empty string content is not allowed.
//
// The property Type is required.
type BetaCompactionBlockParam struct {
	// Summary of previously compacted content, or null if compaction failed
	Content param.Opt[string] `json:"content,omitzero"`
	// Opaque metadata from prior compaction, to be round-tripped verbatim
	EncryptedContent param.Opt[string] `json:"encrypted_content,omitzero"`
	// The block's signature as returned, to be sent back verbatim
	Signature param.Opt[string] `json:"signature,omitzero"`
	// The tool changes of the compacted range, as the server returned them on this
	// block: the `tool_addition` and `tool_removal` entries that take the request's
	// `tools` to the tool set in effect at the end of the range. Send them back
	// unchanged with the block.
	ToolChanges []BetaCompactionBlockParamToolChangeUnion `json:"tool_changes,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// This field can be elided, and will marshal its zero value as "compaction".
	Type constant.Compaction `json:"type" default:"compaction"`
	paramObj
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaCompactionBlockParamToolChangeUnion struct {
	OfToolAddition *BetaRequestToolAdditionBlockParam `json:",omitzero,inline" variant:"tool_addition"`
	OfToolRemoval  *BetaRequestToolRemovalBlockParam  `json:",omitzero,inline" variant:"tool_removal"`
	paramUnion     `discriminator:"type"`
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaCompactionConfigUnionParam struct {
	OfSummarize *BetaSummarizeCompactionParam `json:",omitzero,inline" variant:"summarize"`
	paramUnion  `discriminator:"type"`
}

func (u BetaCompactionConfigUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfSummarize)
}
func (u *BetaCompactionConfigUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaCompactionConfigUnionParam) asAny() any {
	if !param.IsOmitted(u.OfSummarize) {
		return u.OfSummarize
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaCompactionConfigUnionParam) GetInstructions() *string {
	if vt := u.OfSummarize; vt != nil && vt.Instructions.Valid() {
		return &vt.Instructions.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaCompactionConfigUnionParam) GetType() *string {
	if vt := u.OfSummarize; vt != nil {
		return (*string)(&vt.Type)
	}
	return nil
}

type BetaCompactionContentBlockDelta struct {
	Content string `json:"content" api:"required"`
	// Opaque metadata from prior compaction, to be round-tripped verbatim
	EncryptedContent string                   `json:"encrypted_content" api:"required"`
	Type             constant.CompactionDelta `json:"type" default:"compaction_delta"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content          respjson.Field
		EncryptedContent respjson.Field
		Type             respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Token usage for a compaction iteration.
type BetaCompactionIterationUsage struct {
	// Breakdown of cached tokens by TTL
	CacheCreation BetaCacheCreation `json:"cache_creation" api:"required"`
	// The number of input tokens used to create the cache entry.
	CacheCreationInputTokens int64 `json:"cache_creation_input_tokens" api:"required"`
	// The number of input tokens read from the cache.
	CacheReadInputTokens int64 `json:"cache_read_input_tokens" api:"required"`
	// The number of input tokens which were used.
	InputTokens int64 `json:"input_tokens" api:"required"`
	// The number of output tokens which were used.
	OutputTokens int64 `json:"output_tokens" api:"required"`
	// Usage for a compaction iteration
	Type constant.Compaction `json:"type" default:"compaction"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CacheCreation            respjson.Field
		CacheCreationInputTokens respjson.Field
		CacheReadInputTokens     respjson.Field
		InputTokens              respjson.Field
		OutputTokens             respjson.Field
		Type                     respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// The server compacted the conversation.
type BetaCompactionStopDetails struct {
	Type constant.Compaction `json:"type" default:"compaction"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `cursor_position`'s config overrides.
type BetaComputerCursorPositionConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `cursor_position`'s config overrides.
type BetaComputerCursorPositionConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Get the current (x, y) pixel coordinate of the cursor.
type BetaComputerCursorPositionInput struct {
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaComputerCursorPositionToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Get the current (x, y) pixel coordinate of the cursor.
	Input       BetaComputerCursorPositionInput `json:"input" api:"required"`
	Name        constant.CursorPosition         `json:"name" default:"cursor_position"`
	ToolsetName constant.Computer               `json:"toolset_name" default:"computer"`
	Type        constant.ToolUse                `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `double_click`'s config overrides.
type BetaComputerDoubleClickConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `double_click`'s config overrides.
type BetaComputerDoubleClickConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Double-click the left mouse button at the specified (x, y) pixel coordinate, or
// the current cursor position if `coordinate` is omitted.
type BetaComputerDoubleClickInput struct {
	// (x, y): x pixels from the left edge, y pixels from the top edge.
	Coordinate []int64 `json:"coordinate" api:"nullable"`
	// Optional key combination to hold down during this action (e.g. "ctrl", "shift",
	// "ctrl+shift").
	Text string `json:"text" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Coordinate  respjson.Field
		Text        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaComputerDoubleClickToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Double-click the left mouse button at the specified (x, y) pixel coordinate, or
	// the current cursor position if `coordinate` is omitted.
	Input       BetaComputerDoubleClickInput `json:"input" api:"required"`
	Name        constant.DoubleClick         `json:"name" default:"double_click"`
	ToolsetName constant.Computer            `json:"toolset_name" default:"computer"`
	Type        constant.ToolUse             `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `hold_key`'s config overrides.
type BetaComputerHoldKeyConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `hold_key`'s config overrides.
type BetaComputerHoldKeyConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Hold down a key or key-combination for a specified duration. Uses the same key
// syntax as `key`.
type BetaComputerHoldKeyInput struct {
	// Duration to hold the key, in seconds.
	Duration int64 `json:"duration" api:"required"`
	// The key or key-combination to hold.
	Text string `json:"text" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Duration    respjson.Field
		Text        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaComputerHoldKeyToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Hold down a key or key-combination for a specified duration. Uses the same key
	// syntax as `key`.
	Input       BetaComputerHoldKeyInput `json:"input" api:"required"`
	Name        constant.HoldKey         `json:"name" default:"hold_key"`
	ToolsetName constant.Computer        `json:"toolset_name" default:"computer"`
	Type        constant.ToolUse         `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `key`'s config overrides.
type BetaComputerKeyConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `key`'s config overrides.
type BetaComputerKeyConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Press a key or key-combination on the keyboard. Use "+" to combine modifiers
// with a key (e.g. "ctrl+s", "alt+Tab", "ctrl+shift+Escape"). Key names are
// case-insensitive; common names like "Return", "Tab", "Escape", "Up", "Down",
// "Left", "Right", "Home", "End", "Page_Up", "Page_Down", "Delete", "BackSpace"
// are supported.
type BetaComputerKeyInput struct {
	// The key or key-combination to press.
	Text string `json:"text" api:"required"`
	// Number of times to repeat the key press. Default is 1.
	Repeat int64 `json:"repeat" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Text        respjson.Field
		Repeat      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaComputerKeyToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Press a key or key-combination on the keyboard. Use "+" to combine modifiers
	// with a key (e.g. "ctrl+s", "alt+Tab", "ctrl+shift+Escape"). Key names are
	// case-insensitive; common names like "Return", "Tab", "Escape", "Up", "Down",
	// "Left", "Right", "Home", "End", "Page_Up", "Page_Down", "Delete", "BackSpace"
	// are supported.
	Input       BetaComputerKeyInput `json:"input" api:"required"`
	Name        constant.Key         `json:"name" default:"key"`
	ToolsetName constant.Computer    `json:"toolset_name" default:"computer"`
	Type        constant.ToolUse     `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `left_click`'s config overrides.
type BetaComputerLeftClickConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `left_click`'s config overrides.
type BetaComputerLeftClickConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// `left_click_drag`'s config overrides.
type BetaComputerLeftClickDragConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `left_click_drag`'s config overrides.
type BetaComputerLeftClickDragConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Click and drag the cursor from `start_coordinate` to `coordinate`.
type BetaComputerLeftClickDragInput struct {
	// (x, y): x pixels from the left edge, y pixels from the top edge.
	Coordinate []int64 `json:"coordinate" api:"required"`
	// (x, y): x pixels from the left edge, y pixels from the top edge.
	StartCoordinate []int64 `json:"start_coordinate" api:"required"`
	// Optional key combination to hold down during this action (e.g. "ctrl", "shift",
	// "ctrl+shift").
	Text string `json:"text" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Coordinate      respjson.Field
		StartCoordinate respjson.Field
		Text            respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

type BetaComputerLeftClickDragToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Click and drag the cursor from `start_coordinate` to `coordinate`.
	Input       BetaComputerLeftClickDragInput `json:"input" api:"required"`
	Name        constant.LeftClickDrag         `json:"name" default:"left_click_drag"`
	ToolsetName constant.Computer              `json:"toolset_name" default:"computer"`
	Type        constant.ToolUse               `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Click the left mouse button at the specified (x, y) pixel coordinate, or the
// current cursor position if `coordinate` is omitted.
type BetaComputerLeftClickInput struct {
	// (x, y): x pixels from the left edge, y pixels from the top edge.
	Coordinate []int64 `json:"coordinate" api:"nullable"`
	// Optional key combination to hold down during this action (e.g. "ctrl", "shift",
	// "ctrl+shift").
	Text string `json:"text" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Coordinate  respjson.Field
		Text        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaComputerLeftClickToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Click the left mouse button at the specified (x, y) pixel coordinate, or the
	// current cursor position if `coordinate` is omitted.
	Input       BetaComputerLeftClickInput `json:"input" api:"required"`
	Name        constant.LeftClick         `json:"name" default:"left_click"`
	ToolsetName constant.Computer          `json:"toolset_name" default:"computer"`
	Type        constant.ToolUse           `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `left_mouse_down`'s config overrides.
type BetaComputerLeftMouseDownConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `left_mouse_down`'s config overrides.
type BetaComputerLeftMouseDownConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Press and hold the left mouse button at the current cursor position.
type BetaComputerLeftMouseDownInput struct {
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaComputerLeftMouseDownToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Press and hold the left mouse button at the current cursor position.
	Input       BetaComputerLeftMouseDownInput `json:"input" api:"required"`
	Name        constant.LeftMouseDown         `json:"name" default:"left_mouse_down"`
	ToolsetName constant.Computer              `json:"toolset_name" default:"computer"`
	Type        constant.ToolUse               `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `left_mouse_up`'s config overrides.
type BetaComputerLeftMouseUpConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `left_mouse_up`'s config overrides.
type BetaComputerLeftMouseUpConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Release the left mouse button.
type BetaComputerLeftMouseUpInput struct {
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaComputerLeftMouseUpToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Release the left mouse button.
	Input       BetaComputerLeftMouseUpInput `json:"input" api:"required"`
	Name        constant.LeftMouseUp         `json:"name" default:"left_mouse_up"`
	ToolsetName constant.Computer            `json:"toolset_name" default:"computer"`
	Type        constant.ToolUse             `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `middle_click`'s config overrides.
type BetaComputerMiddleClickConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `middle_click`'s config overrides.
type BetaComputerMiddleClickConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Click the middle mouse button at the specified (x, y) pixel coordinate, or the
// current cursor position if `coordinate` is omitted.
type BetaComputerMiddleClickInput struct {
	// (x, y): x pixels from the left edge, y pixels from the top edge.
	Coordinate []int64 `json:"coordinate" api:"nullable"`
	// Optional key combination to hold down during this action (e.g. "ctrl", "shift",
	// "ctrl+shift").
	Text string `json:"text" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Coordinate  respjson.Field
		Text        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaComputerMiddleClickToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Click the middle mouse button at the specified (x, y) pixel coordinate, or the
	// current cursor position if `coordinate` is omitted.
	Input       BetaComputerMiddleClickInput `json:"input" api:"required"`
	Name        constant.MiddleClick         `json:"name" default:"middle_click"`
	ToolsetName constant.Computer            `json:"toolset_name" default:"computer"`
	Type        constant.ToolUse             `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `mouse_move`'s config overrides.
type BetaComputerMouseMoveConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `mouse_move`'s config overrides.
type BetaComputerMouseMoveConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Move the cursor to a specified (x, y) pixel coordinate. Use this ONLY to hover
// without clicking; otherwise use a click action directly.
type BetaComputerMouseMoveInput struct {
	// (x, y): x pixels from the left edge, y pixels from the top edge.
	Coordinate []int64 `json:"coordinate" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Coordinate  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaComputerMouseMoveToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Move the cursor to a specified (x, y) pixel coordinate. Use this ONLY to hover
	// without clicking; otherwise use a click action directly.
	Input       BetaComputerMouseMoveInput `json:"input" api:"required"`
	Name        constant.MouseMove         `json:"name" default:"mouse_move"`
	ToolsetName constant.Computer          `json:"toolset_name" default:"computer"`
	Type        constant.ToolUse           `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `right_click`'s config overrides.
type BetaComputerRightClickConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `right_click`'s config overrides.
type BetaComputerRightClickConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Click the right mouse button at the specified (x, y) pixel coordinate, or the
// current cursor position if `coordinate` is omitted.
type BetaComputerRightClickInput struct {
	// (x, y): x pixels from the left edge, y pixels from the top edge.
	Coordinate []int64 `json:"coordinate" api:"nullable"`
	// Optional key combination to hold down during this action (e.g. "ctrl", "shift",
	// "ctrl+shift").
	Text string `json:"text" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Coordinate  respjson.Field
		Text        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaComputerRightClickToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Click the right mouse button at the specified (x, y) pixel coordinate, or the
	// current cursor position if `coordinate` is omitted.
	Input       BetaComputerRightClickInput `json:"input" api:"required"`
	Name        constant.RightClick         `json:"name" default:"right_click"`
	ToolsetName constant.Computer           `json:"toolset_name" default:"computer"`
	Type        constant.ToolUse            `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `screenshot`'s config overrides.
type BetaComputerScreenshotConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `screenshot`'s config overrides.
type BetaComputerScreenshotConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Take a screenshot of the screen.
type BetaComputerScreenshotInput struct {
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaComputerScreenshotToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Take a screenshot of the screen.
	Input       BetaComputerScreenshotInput `json:"input" api:"required"`
	Name        constant.Screenshot         `json:"name" default:"screenshot"`
	ToolsetName constant.Computer           `json:"toolset_name" default:"computer"`
	Type        constant.ToolUse            `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `scroll`'s config overrides.
type BetaComputerScrollConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `scroll`'s config overrides.
type BetaComputerScrollConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

type BetaComputerScrollDirection string

const (
	BetaComputerScrollDirectionUp    BetaComputerScrollDirection = "up"
	BetaComputerScrollDirectionDown  BetaComputerScrollDirection = "down"
	BetaComputerScrollDirectionLeft  BetaComputerScrollDirection = "left"
	BetaComputerScrollDirectionRight BetaComputerScrollDirection = "right"
)

// Scroll the screen at the specified (x, y) pixel coordinate, or the current
// cursor position if `coordinate` is omitted. Do NOT use PageUp/PageDown to
// scroll.
type BetaComputerScrollInput struct {
	// Number of 'clicks' of the scroll wheel.
	ScrollAmount int64 `json:"scroll_amount" api:"required"`
	// Any of "up", "down", "left", "right".
	ScrollDirection BetaComputerScrollDirection `json:"scroll_direction" api:"required"`
	// (x, y): x pixels from the left edge, y pixels from the top edge.
	Coordinate []int64 `json:"coordinate" api:"nullable"`
	// Optional key combination to hold down during this action (e.g. "ctrl", "shift",
	// "ctrl+shift").
	Text string `json:"text" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ScrollAmount    respjson.Field
		ScrollDirection respjson.Field
		Coordinate      respjson.Field
		Text            respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

type BetaComputerScrollToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Scroll the screen at the specified (x, y) pixel coordinate, or the current
	// cursor position if `coordinate` is omitted. Do NOT use PageUp/PageDown to
	// scroll.
	Input       BetaComputerScrollInput `json:"input" api:"required"`
	Name        constant.Scroll         `json:"name" default:"scroll"`
	ToolsetName constant.Computer       `json:"toolset_name" default:"computer"`
	Type        constant.ToolUse        `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// BetaComputerToolUseBlockUnion contains all possible properties and values from
// [BetaComputerKeyToolUseBlock], [BetaComputerHoldKeyToolUseBlock],
// [BetaComputerTypeToolUseBlock], [BetaComputerCursorPositionToolUseBlock],
// [BetaComputerMouseMoveToolUseBlock], [BetaComputerLeftMouseDownToolUseBlock],
// [BetaComputerLeftMouseUpToolUseBlock], [BetaComputerLeftClickToolUseBlock],
// [BetaComputerLeftClickDragToolUseBlock], [BetaComputerRightClickToolUseBlock],
// [BetaComputerMiddleClickToolUseBlock], [BetaComputerDoubleClickToolUseBlock],
// [BetaComputerTripleClickToolUseBlock], [BetaComputerScrollToolUseBlock],
// [BetaComputerWaitToolUseBlock], [BetaComputerScreenshotToolUseBlock],
// [BetaComputerZoomToolUseBlock].
//
// Use the [BetaComputerToolUseBlockUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaComputerToolUseBlockUnion struct {
	ID string `json:"id"`
	// This field is a union of [BetaComputerKeyInput], [BetaComputerHoldKeyInput],
	// [BetaComputerTypeInput], [BetaComputerCursorPositionInput],
	// [BetaComputerMouseMoveInput], [BetaComputerLeftMouseDownInput],
	// [BetaComputerLeftMouseUpInput], [BetaComputerLeftClickInput],
	// [BetaComputerLeftClickDragInput], [BetaComputerRightClickInput],
	// [BetaComputerMiddleClickInput], [BetaComputerDoubleClickInput],
	// [BetaComputerTripleClickInput], [BetaComputerScrollInput],
	// [BetaComputerWaitInput], [BetaComputerScreenshotInput], [BetaComputerZoomInput]
	Input BetaComputerToolUseBlockUnionInput `json:"input"`
	// Any of "key", "hold_key", "type", "cursor_position", "mouse_move",
	// "left_mouse_down", "left_mouse_up", "left_click", "left_click_drag",
	// "right_click", "middle_click", "double_click", "triple_click", "scroll", "wait",
	// "screenshot", "zoom".
	Name string `json:"name"`
	// This field is from variant [BetaComputerKeyToolUseBlock].
	ToolsetName constant.Computer `json:"toolset_name"`
	// This field is from variant [BetaComputerKeyToolUseBlock].
	Type constant.ToolUse `json:"type"`
	// This field is from variant [BetaComputerKeyToolUseBlock].
	Caller BetaToolUseCallerUnion `json:"caller"`
	JSON   struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		raw         string
	} `json:"-"`
}

// BetaComputerToolUseBlockUnionInput is an implicit subunion of
// [BetaComputerToolUseBlockUnion]. BetaComputerToolUseBlockUnionInput provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaComputerToolUseBlockUnion].
type BetaComputerToolUseBlockUnionInput struct {
	Text string `json:"text"`
	// This field is from variant [BetaComputerKeyInput].
	Repeat     int64   `json:"repeat"`
	Duration   int64   `json:"duration"`
	Coordinate []int64 `json:"coordinate"`
	// This field is from variant [BetaComputerLeftClickDragInput].
	StartCoordinate []int64 `json:"start_coordinate"`
	// This field is from variant [BetaComputerScrollInput].
	ScrollAmount int64 `json:"scroll_amount"`
	// This field is from variant [BetaComputerScrollInput].
	ScrollDirection BetaComputerScrollDirection `json:"scroll_direction"`
	// This field is from variant [BetaComputerZoomInput].
	Region []int64 `json:"region"`
	JSON   struct {
		Text            respjson.Field
		Repeat          respjson.Field
		Duration        respjson.Field
		Coordinate      respjson.Field
		StartCoordinate respjson.Field
		ScrollAmount    respjson.Field
		ScrollDirection respjson.Field
		Region          respjson.Field
		raw             string
	} `json:"-"`
}

// The computer toolset: a single `tools[]` entry (carrying no `name`) that
// declares the computer tool family. The model is served the family's tool with
// any members disabled via `configs` removed from its schema. Every member is
// enabled by default, zoom included. The single-tool options `display_number` and
// `enable_zoom` are not fields of a toolset entry — it carries only `type`,
// `configs`, and `cache_control`; zoom is controlled via `configs.zoom.enabled`.
type BetaComputerToolset20260801 struct {
	Type constant.ComputerToolset20260801 `json:"type" default:"computer_toolset_20260801"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// Sparse per-member overrides, keyed by member name. Absent, null, and {} are
	// equivalent; a member's defaults apply wherever its key is absent.
	Configs BetaComputerToolsetConfigs `json:"configs" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type         respjson.Field
		CacheControl respjson.Field
		Configs      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// The computer toolset: a single `tools[]` entry (carrying no `name`) that
// declares the computer tool family. The model is served the family's tool with
// any members disabled via `configs` removed from its schema. Every member is
// enabled by default, zoom included. The single-tool options `display_number` and
// `enable_zoom` are not fields of a toolset entry — it carries only `type`,
// `configs`, and `cache_control`; zoom is controlled via `configs.zoom.enabled`.
//
// The property Type is required.
type BetaComputerToolset20260801Param struct {
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// Sparse per-member overrides, keyed by member name. Absent, null, and {} are
	// equivalent; a member's defaults apply wherever its key is absent.
	Configs BetaComputerToolsetConfigsParam `json:"configs,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "computer_toolset_20260801".
	Type constant.ComputerToolset20260801 `json:"type" default:"computer_toolset_20260801"`
	paramObj
}

// Per-member configuration for `computer_toolset_20260801`: one optional field per
// member tool, keyed by the member name — the same name the member's `tool_use`
// blocks carry. Every member is an accepted key, and a member's defaults apply
// wherever its key is absent. Unknown keys are rejected: the field set is this
// toolset version's complete member set.
type BetaComputerToolsetConfigs struct {
	// `cursor_position`'s config overrides.
	CursorPosition BetaComputerCursorPositionConfig `json:"cursor_position" api:"nullable"`
	// `double_click`'s config overrides.
	DoubleClick BetaComputerDoubleClickConfig `json:"double_click" api:"nullable"`
	// `hold_key`'s config overrides.
	HoldKey BetaComputerHoldKeyConfig `json:"hold_key" api:"nullable"`
	// `key`'s config overrides.
	Key BetaComputerKeyConfig `json:"key" api:"nullable"`
	// `left_click`'s config overrides.
	LeftClick BetaComputerLeftClickConfig `json:"left_click" api:"nullable"`
	// `left_click_drag`'s config overrides.
	LeftClickDrag BetaComputerLeftClickDragConfig `json:"left_click_drag" api:"nullable"`
	// `left_mouse_down`'s config overrides.
	LeftMouseDown BetaComputerLeftMouseDownConfig `json:"left_mouse_down" api:"nullable"`
	// `left_mouse_up`'s config overrides.
	LeftMouseUp BetaComputerLeftMouseUpConfig `json:"left_mouse_up" api:"nullable"`
	// `middle_click`'s config overrides.
	MiddleClick BetaComputerMiddleClickConfig `json:"middle_click" api:"nullable"`
	// `mouse_move`'s config overrides.
	MouseMove BetaComputerMouseMoveConfig `json:"mouse_move" api:"nullable"`
	// `right_click`'s config overrides.
	RightClick BetaComputerRightClickConfig `json:"right_click" api:"nullable"`
	// `screenshot`'s config overrides.
	Screenshot BetaComputerScreenshotConfig `json:"screenshot" api:"nullable"`
	// `scroll`'s config overrides.
	Scroll BetaComputerScrollConfig `json:"scroll" api:"nullable"`
	// `triple_click`'s config overrides.
	TripleClick BetaComputerTripleClickConfig `json:"triple_click" api:"nullable"`
	// `type`'s config overrides.
	Type BetaComputerTypeConfig `json:"type" api:"nullable"`
	// `wait`'s config overrides.
	Wait BetaComputerWaitConfig `json:"wait" api:"nullable"`
	// `zoom`'s config overrides.
	Zoom BetaComputerZoomConfig `json:"zoom" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CursorPosition respjson.Field
		DoubleClick    respjson.Field
		HoldKey        respjson.Field
		Key            respjson.Field
		LeftClick      respjson.Field
		LeftClickDrag  respjson.Field
		LeftMouseDown  respjson.Field
		LeftMouseUp    respjson.Field
		MiddleClick    respjson.Field
		MouseMove      respjson.Field
		RightClick     respjson.Field
		Screenshot     respjson.Field
		Scroll         respjson.Field
		TripleClick    respjson.Field
		Type           respjson.Field
		Wait           respjson.Field
		Zoom           respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Per-member configuration for `computer_toolset_20260801`: one optional field per
// member tool, keyed by the member name — the same name the member's `tool_use`
// blocks carry. Every member is an accepted key, and a member's defaults apply
// wherever its key is absent. Unknown keys are rejected: the field set is this
// toolset version's complete member set.
type BetaComputerToolsetConfigsParam struct {
	// `cursor_position`'s config overrides.
	CursorPosition BetaComputerCursorPositionConfigParam `json:"cursor_position,omitzero"`
	// `double_click`'s config overrides.
	DoubleClick BetaComputerDoubleClickConfigParam `json:"double_click,omitzero"`
	// `hold_key`'s config overrides.
	HoldKey BetaComputerHoldKeyConfigParam `json:"hold_key,omitzero"`
	// `key`'s config overrides.
	Key BetaComputerKeyConfigParam `json:"key,omitzero"`
	// `left_click`'s config overrides.
	LeftClick BetaComputerLeftClickConfigParam `json:"left_click,omitzero"`
	// `left_click_drag`'s config overrides.
	LeftClickDrag BetaComputerLeftClickDragConfigParam `json:"left_click_drag,omitzero"`
	// `left_mouse_down`'s config overrides.
	LeftMouseDown BetaComputerLeftMouseDownConfigParam `json:"left_mouse_down,omitzero"`
	// `left_mouse_up`'s config overrides.
	LeftMouseUp BetaComputerLeftMouseUpConfigParam `json:"left_mouse_up,omitzero"`
	// `middle_click`'s config overrides.
	MiddleClick BetaComputerMiddleClickConfigParam `json:"middle_click,omitzero"`
	// `mouse_move`'s config overrides.
	MouseMove BetaComputerMouseMoveConfigParam `json:"mouse_move,omitzero"`
	// `right_click`'s config overrides.
	RightClick BetaComputerRightClickConfigParam `json:"right_click,omitzero"`
	// `screenshot`'s config overrides.
	Screenshot BetaComputerScreenshotConfigParam `json:"screenshot,omitzero"`
	// `scroll`'s config overrides.
	Scroll BetaComputerScrollConfigParam `json:"scroll,omitzero"`
	// `triple_click`'s config overrides.
	TripleClick BetaComputerTripleClickConfigParam `json:"triple_click,omitzero"`
	// `type`'s config overrides.
	Type BetaComputerTypeConfigParam `json:"type,omitzero"`
	// `wait`'s config overrides.
	Wait BetaComputerWaitConfigParam `json:"wait,omitzero"`
	// `zoom`'s config overrides.
	Zoom BetaComputerZoomConfigParam `json:"zoom,omitzero"`
	paramObj
}

// `triple_click`'s config overrides.
type BetaComputerTripleClickConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `triple_click`'s config overrides.
type BetaComputerTripleClickConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Triple-click the left mouse button at the specified (x, y) pixel coordinate, or
// the current cursor position if `coordinate` is omitted.
type BetaComputerTripleClickInput struct {
	// (x, y): x pixels from the left edge, y pixels from the top edge.
	Coordinate []int64 `json:"coordinate" api:"nullable"`
	// Optional key combination to hold down during this action (e.g. "ctrl", "shift",
	// "ctrl+shift").
	Text string `json:"text" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Coordinate  respjson.Field
		Text        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaComputerTripleClickToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Triple-click the left mouse button at the specified (x, y) pixel coordinate, or
	// the current cursor position if `coordinate` is omitted.
	Input       BetaComputerTripleClickInput `json:"input" api:"required"`
	Name        constant.TripleClick         `json:"name" default:"triple_click"`
	ToolsetName constant.Computer            `json:"toolset_name" default:"computer"`
	Type        constant.ToolUse             `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `type`'s config overrides.
type BetaComputerTypeConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `type`'s config overrides.
type BetaComputerTypeConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Type a string of text on the keyboard.
type BetaComputerTypeInput struct {
	// The text to type.
	Text string `json:"text" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Text        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaComputerTypeToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Type a string of text on the keyboard.
	Input       BetaComputerTypeInput `json:"input" api:"required"`
	Name        constant.Type         `json:"name" default:"type"`
	ToolsetName constant.Computer     `json:"toolset_name" default:"computer"`
	Type        constant.ToolUse      `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `wait`'s config overrides.
type BetaComputerWaitConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `wait`'s config overrides.
type BetaComputerWaitConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Wait for a specified duration.
type BetaComputerWaitInput struct {
	// Duration to wait, in seconds.
	Duration int64 `json:"duration" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Duration    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaComputerWaitToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Wait for a specified duration.
	Input       BetaComputerWaitInput `json:"input" api:"required"`
	Name        constant.Wait         `json:"name" default:"wait"`
	ToolsetName constant.Computer     `json:"toolset_name" default:"computer"`
	Type        constant.ToolUse      `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// `zoom`'s config overrides.
type BetaComputerZoomConfig struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading bool `json:"defer_loading" api:"nullable"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled bool `json:"enabled" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// `zoom`'s config overrides.
type BetaComputerZoomConfigParam struct {
	// Defer loading for this member. Must resolve to the same value on every enabled
	// member of the toolset.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether this member is offered to the model. Default is per member, per the
	// toolset's documentation. A member whose enabled resolves false is withheld from
	// the served schema.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Take a screenshot of a rectangular region. Region coordinates are in the
// full-screenshot space (not physical display pixels). The crop is scaled up to
// fill the image budget so fine details become legible.
type BetaComputerZoomInput struct {
	// (x0, y0, x1, y1): The region to capture.
	Region []int64 `json:"region" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Region      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaComputerZoomToolUseBlock struct {
	ID string `json:"id" api:"required"`
	// Take a screenshot of a rectangular region. Region coordinates are in the
	// full-screenshot space (not physical display pixels). The crop is scaled up to
	// fill the image budget so fine details become legible.
	Input       BetaComputerZoomInput `json:"input" api:"required"`
	Name        constant.Zoom         `json:"name" default:"zoom"`
	ToolsetName constant.Computer     `json:"toolset_name" default:"computer"`
	Type        constant.ToolUse      `json:"type" default:"tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Information about the container used in the request (for the code execution
// tool)
type BetaContainer struct {
	// Identifier for the container used in this request
	ID string `json:"id" api:"required"`
	// The time at which the container will expire.
	ExpiresAt time.Time `json:"expires_at" api:"required" format:"date-time"`
	// Skills loaded in the container
	Skills []BetaContainerSkill `json:"skills" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExpiresAt   respjson.Field
		Skills      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Container parameters with skills to be loaded.
type BetaContainerParams struct {
	// Container id
	ID param.Opt[string] `json:"id,omitzero"`
	// List of skills to load in the container
	Skills []BetaSkillParams `json:"skills,omitzero"`
	paramObj
}

// A skill that was loaded in a container (response model).
type BetaContainerSkill struct {
	// Skill ID
	SkillID string `json:"skill_id" api:"required"`
	// Type of skill - either 'anthropic' (built-in) or 'custom' (user-defined)
	//
	// Any of "anthropic", "custom".
	Type BetaContainerSkillType `json:"type" api:"required"`
	// The resolved version: a skill version ID for custom skills.
	Version string `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SkillID     respjson.Field
		Type        respjson.Field
		Version     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Type of skill - either 'anthropic' (built-in) or 'custom' (user-defined)
type BetaContainerSkillType string

const (
	BetaContainerSkillTypeAnthropic BetaContainerSkillType = "anthropic"
	BetaContainerSkillTypeCustom    BetaContainerSkillType = "custom"
)

// Response model for a file uploaded to the container.
type BetaContainerUploadBlock struct {
	FileID string                   `json:"file_id" api:"required"`
	Type   constant.ContainerUpload `json:"type" default:"container_upload"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FileID      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// A content block that represents a file to be uploaded to the container Files
// uploaded via this block will be available in the container's input directory.
//
// The properties FileID, Type are required.
type BetaContainerUploadBlockParam struct {
	FileID string `json:"file_id" api:"required"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// This field can be elided, and will marshal its zero value as "container_upload".
	Type constant.ContainerUpload `json:"type" default:"container_upload"`
	paramObj
}

// BetaContentBlockUnion contains all possible properties and values from
// [BetaTextBlock], [BetaThinkingBlock], [BetaRedactedThinkingBlock],
// [BetaToolUseBlock], [BetaServerToolUseBlock], [BetaWebSearchToolResultBlock],
// [BetaWebFetchToolResultBlock], [BetaAdvisorToolResultBlock],
// [BetaCodeExecutionToolResultBlock], [BetaBashCodeExecutionToolResultBlock],
// [BetaTextEditorCodeExecutionToolResultBlock], [BetaToolSearchToolResultBlock],
// [BetaMCPToolUseBlock], [BetaMCPToolResultBlock], [BetaContainerUploadBlock],
// [BetaCompactionBlock], [BetaFallbackBlock], [BetaMCPToolListingBlock].
//
// Use the [BetaContentBlockUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaContentBlockUnion struct {
	// This field is from variant [BetaTextBlock].
	Citations []BetaTextCitationUnion `json:"citations"`
	// This field is from variant [BetaTextBlock].
	Text string `json:"text"`
	// Any of "text", "thinking", "redacted_thinking", "tool_use", "server_tool_use",
	// "web_search_tool_result", "web_fetch_tool_result", "advisor_tool_result",
	// "code_execution_tool_result", "bash_code_execution_tool_result",
	// "text_editor_code_execution_tool_result", "tool_search_tool_result",
	// "mcp_tool_use", "mcp_tool_result", "container_upload", "compaction", "fallback",
	// "mcp_tool_listing".
	Type      string `json:"type"`
	Signature string `json:"signature"`
	// This field is from variant [BetaThinkingBlock].
	Thinking string `json:"thinking"`
	// This field is from variant [BetaRedactedThinkingBlock].
	Data string `json:"data"`
	ID   string `json:"id"`
	// necessary custom code modification
	Input json.RawMessage `json:"input"`
	Name  string          `json:"name"`
	// This field is a union of [BetaToolUseBlockCallerUnion],
	// [BetaServerToolUseBlockCallerUnion], [BetaWebSearchToolResultBlockCallerUnion],
	// [BetaWebFetchToolResultBlockCallerUnion]
	Caller BetaContentBlockUnionCaller `json:"caller"`
	// This field is from variant [BetaToolUseBlock].
	ToolsetName string `json:"toolset_name"`
	// This field is a union of [BetaWebSearchToolResultBlockContentUnion],
	// [BetaWebFetchToolResultBlockContentUnion],
	// [BetaAdvisorToolResultBlockContentUnion],
	// [BetaCodeExecutionToolResultBlockContentUnion],
	// [BetaBashCodeExecutionToolResultBlockContentUnion],
	// [BetaTextEditorCodeExecutionToolResultBlockContentUnion],
	// [BetaToolSearchToolResultBlockContentUnion],
	// [BetaMCPToolResultBlockContentUnion], [string]
	Content   BetaContentBlockUnionContent `json:"content"`
	ToolUseID string                       `json:"tool_use_id"`
	// This field is from variant [BetaMCPToolUseBlock].
	ServerName string `json:"server_name"`
	// This field is from variant [BetaMCPToolResultBlock].
	IsError bool `json:"is_error"`
	// This field is from variant [BetaContainerUploadBlock].
	FileID string `json:"file_id"`
	// This field is from variant [BetaCompactionBlock].
	EncryptedContent string `json:"encrypted_content"`
	// This field is from variant [BetaCompactionBlock].
	ToolChanges []BetaCompactionBlockToolChangeUnion `json:"tool_changes"`
	// This field is from variant [BetaFallbackBlock].
	From BetaFallbackInfo `json:"from"`
	// This field is from variant [BetaFallbackBlock].
	To BetaFallbackInfo `json:"to"`
	// This field is from variant [BetaFallbackBlock].
	Trigger BetaFallbackRefusalTrigger `json:"trigger"`
	// This field is from variant [BetaMCPToolListingBlock].
	MCPServerName string `json:"mcp_server_name"`
	// This field is from variant [BetaMCPToolListingBlock].
	Tools []BetaMCPTool `json:"tools"`
	JSON  struct {
		Citations        respjson.Field
		Text             respjson.Field
		Type             respjson.Field
		Signature        respjson.Field
		Thinking         respjson.Field
		Data             respjson.Field
		ID               respjson.Field
		Input            respjson.Field
		Name             respjson.Field
		Caller           respjson.Field
		ToolsetName      respjson.Field
		Content          respjson.Field
		ToolUseID        respjson.Field
		ServerName       respjson.Field
		IsError          respjson.Field
		FileID           respjson.Field
		EncryptedContent respjson.Field
		ToolChanges      respjson.Field
		From             respjson.Field
		To               respjson.Field
		Trigger          respjson.Field
		MCPServerName    respjson.Field
		Tools            respjson.Field
		raw              string
	} `json:"-"`
}

// BetaContentBlockUnionCaller is an implicit subunion of [BetaContentBlockUnion].
// BetaContentBlockUnionCaller provides convenient access to the sub-properties of
// the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaContentBlockUnion].
type BetaContentBlockUnionCaller struct {
	Type   string `json:"type"`
	ToolID string `json:"tool_id"`
	JSON   struct {
		Type   respjson.Field
		ToolID respjson.Field
		raw    string
	} `json:"-"`
}

// BetaContentBlockUnionContent is an implicit subunion of [BetaContentBlockUnion].
// BetaContentBlockUnionContent provides convenient access to the sub-properties of
// the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaContentBlockUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfBetaWebSearchResultBlockArray OfString
// OfBetaMCPToolResultBlockContent]
type BetaContentBlockUnionContent struct {
	// This field will be present if the value is a [[]BetaWebSearchResultBlock]
	// instead of an object.
	OfBetaWebSearchResultBlockArray []BetaWebSearchResultBlock `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [[]BetaMCPToolResultContentUnion]
	// instead of an object.
	OfBetaMCPToolResultBlockContent []BetaMCPToolResultContentUnion `json:",inline"`
	ErrorCode                       string                          `json:"error_code"`
	Type                            string                          `json:"type"`
	// This field is a union of [BetaDocumentBlock], [[]BetaCodeExecutionOutputBlock],
	// [[]BetaCodeExecutionOutputBlock], [[]BetaBashCodeExecutionOutputBlock], [string]
	Content BetaContentBlockUnionContentContent `json:"content"`
	// This field is from variant [BetaWebFetchToolResultBlockContentUnion].
	RetrievedAt string `json:"retrieved_at"`
	// This field is from variant [BetaWebFetchToolResultBlockContentUnion].
	URL        string `json:"url"`
	StopReason string `json:"stop_reason"`
	// This field is from variant [BetaAdvisorToolResultBlockContentUnion].
	Text string `json:"text"`
	// This field is from variant [BetaAdvisorToolResultBlockContentUnion].
	EncryptedContent string `json:"encrypted_content"`
	ReturnCode       int64  `json:"return_code"`
	Stderr           string `json:"stderr"`
	Stdout           string `json:"stdout"`
	// This field is from variant [BetaCodeExecutionToolResultBlockContentUnion].
	EncryptedStdout string `json:"encrypted_stdout"`
	ErrorMessage    string `json:"error_message"`
	// This field is from variant
	// [BetaTextEditorCodeExecutionToolResultBlockContentUnion].
	FileType BetaTextEditorCodeExecutionViewResultBlockFileType `json:"file_type"`
	// This field is from variant
	// [BetaTextEditorCodeExecutionToolResultBlockContentUnion].
	NumLines int64 `json:"num_lines"`
	// This field is from variant
	// [BetaTextEditorCodeExecutionToolResultBlockContentUnion].
	StartLine int64 `json:"start_line"`
	// This field is from variant
	// [BetaTextEditorCodeExecutionToolResultBlockContentUnion].
	TotalLines int64 `json:"total_lines"`
	// This field is from variant
	// [BetaTextEditorCodeExecutionToolResultBlockContentUnion].
	IsFileUpdate bool `json:"is_file_update"`
	// This field is from variant
	// [BetaTextEditorCodeExecutionToolResultBlockContentUnion].
	Lines []string `json:"lines"`
	// This field is from variant
	// [BetaTextEditorCodeExecutionToolResultBlockContentUnion].
	NewLines int64 `json:"new_lines"`
	// This field is from variant
	// [BetaTextEditorCodeExecutionToolResultBlockContentUnion].
	NewStart int64 `json:"new_start"`
	// This field is from variant
	// [BetaTextEditorCodeExecutionToolResultBlockContentUnion].
	OldLines int64 `json:"old_lines"`
	// This field is from variant
	// [BetaTextEditorCodeExecutionToolResultBlockContentUnion].
	OldStart int64 `json:"old_start"`
	// This field is from variant [BetaToolSearchToolResultBlockContentUnion].
	ToolReferences []BetaToolReferenceBlock `json:"tool_references"`
	JSON           struct {
		OfBetaWebSearchResultBlockArray respjson.Field
		OfString                        respjson.Field
		OfBetaMCPToolResultBlockContent respjson.Field
		ErrorCode                       respjson.Field
		Type                            respjson.Field
		Content                         respjson.Field
		RetrievedAt                     respjson.Field
		URL                             respjson.Field
		StopReason                      respjson.Field
		Text                            respjson.Field
		EncryptedContent                respjson.Field
		ReturnCode                      respjson.Field
		Stderr                          respjson.Field
		Stdout                          respjson.Field
		EncryptedStdout                 respjson.Field
		ErrorMessage                    respjson.Field
		FileType                        respjson.Field
		NumLines                        respjson.Field
		StartLine                       respjson.Field
		TotalLines                      respjson.Field
		IsFileUpdate                    respjson.Field
		Lines                           respjson.Field
		NewLines                        respjson.Field
		NewStart                        respjson.Field
		OldLines                        respjson.Field
		OldStart                        respjson.Field
		ToolReferences                  respjson.Field
		raw                             string
	} `json:"-"`
}

// BetaContentBlockUnionContentContent is an implicit subunion of
// [BetaContentBlockUnion]. BetaContentBlockUnionContentContent provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaContentBlockUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfContent OfString]
type BetaContentBlockUnionContentContent struct {
	// This field will be present if the value is a [[]BetaCodeExecutionOutputBlock]
	// instead of an object.
	OfContent []BetaCodeExecutionOutputBlock `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant [BetaDocumentBlock].
	Citations BetaCitationConfig `json:"citations"`
	// This field is from variant [BetaDocumentBlock].
	Source BetaDocumentBlockSourceUnion `json:"source"`
	// This field is from variant [BetaDocumentBlock].
	Title string `json:"title"`
	// This field is from variant [BetaDocumentBlock].
	Type constant.Document `json:"type"`
	JSON struct {
		OfContent respjson.Field
		OfString  respjson.Field
		Citations respjson.Field
		Source    respjson.Field
		Title     respjson.Field
		Type      respjson.Field
		raw       string
	} `json:"-"`
}

func NewBetaTextBlock(text string) BetaContentBlockParamUnion {
	var variant BetaTextBlockParam
	variant.Text = text
	return BetaContentBlockParamUnion{OfText: &variant}
}

func NewBetaImageBlock[
	T BetaBase64ImageSourceParam | BetaURLImageSourceParam | BetaFileImageSourceParam,
](source T) BetaContentBlockParamUnion {
	var image BetaImageBlockParam
	switch v := any(source).(type) {
	case BetaBase64ImageSourceParam:
		image.Source.OfBase64 = &v
	case BetaURLImageSourceParam:
		image.Source.OfURL = &v
	case BetaFileImageSourceParam:
		image.Source.OfFile = &v
	}
	return BetaContentBlockParamUnion{OfImage: &image}
}

func NewBetaDocumentBlock[
	T BetaBase64PDFSourceParam | BetaPlainTextSourceParam | BetaContentBlockSourceParam | BetaURLPDFSourceParam | BetaFileDocumentSourceParam,
](source T) BetaContentBlockParamUnion {
	var document BetaRequestDocumentBlockParam
	switch v := any(source).(type) {
	case BetaBase64PDFSourceParam:
		document.Source.OfBase64 = &v
	case BetaPlainTextSourceParam:
		document.Source.OfText = &v
	case BetaContentBlockSourceParam:
		document.Source.OfContent = &v
	case BetaURLPDFSourceParam:
		document.Source.OfURL = &v
	case BetaFileDocumentSourceParam:
		document.Source.OfFile = &v
	}
	return BetaContentBlockParamUnion{OfDocument: &document}
}

func NewBetaSearchResultBlock(content []BetaTextBlockParam, source string, title string) BetaContentBlockParamUnion {
	var searchResult BetaSearchResultBlockParam
	searchResult.Content = content
	searchResult.Source = source
	searchResult.Title = title
	return BetaContentBlockParamUnion{OfSearchResult: &searchResult}
}

func NewBetaThinkingBlock(signature string, thinking string) BetaContentBlockParamUnion {
	var variant BetaThinkingBlockParam
	variant.Signature = signature
	variant.Thinking = thinking
	return BetaContentBlockParamUnion{OfThinking: &variant}
}

func NewBetaRedactedThinkingBlock(data string) BetaContentBlockParamUnion {
	var redactedThinking BetaRedactedThinkingBlockParam
	redactedThinking.Data = data
	return BetaContentBlockParamUnion{OfRedactedThinking: &redactedThinking}
}

func NewBetaToolUseBlock(id string, input any, name string) BetaContentBlockParamUnion {
	var toolUse BetaToolUseBlockParam
	toolUse.ID = id
	toolUse.Input = input
	toolUse.Name = name
	return BetaContentBlockParamUnion{OfToolUse: &toolUse}
}

func NewBetaToolResultBlock(toolUseID string, content string, isError bool) BetaContentBlockParamUnion {
	var toolBlock BetaToolResultBlockParam
	toolBlock.ToolUseID = toolUseID
	toolBlock.Content = []BetaToolResultBlockParamContentUnion{
		{OfText: &BetaTextBlockParam{Text: content}},
	}
	if isError {
		toolBlock.IsError = Bool(true)
	}
	return BetaContentBlockParamUnion{OfToolResult: &toolBlock}
}

func NewBetaServerToolUseBlock(id string, input any, name BetaServerToolUseBlockParamName) BetaContentBlockParamUnion {
	var serverToolUse BetaServerToolUseBlockParam
	serverToolUse.ID = id
	serverToolUse.Input = input
	serverToolUse.Name = name
	return BetaContentBlockParamUnion{OfServerToolUse: &serverToolUse}
}

func NewBetaWebSearchToolResultBlock[
	T []BetaWebSearchResultBlockParam | BetaWebSearchToolRequestErrorObjectParam,
](content T, toolUseID string) BetaContentBlockParamUnion {
	var webSearchToolResult BetaWebSearchToolResultBlockParam
	switch v := any(content).(type) {
	case []BetaWebSearchResultBlockParam:
		webSearchToolResult.Content.OfResultBlock = v
	case BetaWebSearchToolRequestErrorObjectParam:
		webSearchToolResult.Content.OfError = &v
	}
	webSearchToolResult.ToolUseID = toolUseID
	return BetaContentBlockParamUnion{OfWebSearchToolResult: &webSearchToolResult}
}

func NewBetaWebFetchToolResultBlock[
	T BetaWebFetchToolResultErrorBlockParam | BetaWebFetchBlockParam,
](content T, toolUseID string) BetaContentBlockParamUnion {
	var webFetchToolResult BetaWebFetchToolResultBlockParam
	switch v := any(content).(type) {
	case BetaWebFetchToolResultErrorBlockParam:
		webFetchToolResult.Content.OfRequestWebFetchToolResultError = &v
	case BetaWebFetchBlockParam:
		webFetchToolResult.Content.OfRequestWebFetchResultBlock = &v
	}
	webFetchToolResult.ToolUseID = toolUseID
	return BetaContentBlockParamUnion{OfWebFetchToolResult: &webFetchToolResult}
}

func NewBetaAdvisorToolResultBlock[
	T BetaAdvisorToolResultErrorParam | BetaAdvisorResultBlockParam | BetaAdvisorRedactedResultBlockParam,
](content T, toolUseID string) BetaContentBlockParamUnion {
	var advisorToolResult BetaAdvisorToolResultBlockParam
	switch v := any(content).(type) {
	case BetaAdvisorToolResultErrorParam:
		advisorToolResult.Content.OfRequestAdvisorToolResultError = &v
	case BetaAdvisorResultBlockParam:
		advisorToolResult.Content.OfRequestAdvisorResultBlock = &v
	case BetaAdvisorRedactedResultBlockParam:
		advisorToolResult.Content.OfRequestAdvisorRedactedResultBlock = &v
	}
	advisorToolResult.ToolUseID = toolUseID
	return BetaContentBlockParamUnion{OfAdvisorToolResult: &advisorToolResult}
}

func NewBetaCodeExecutionToolResultBlock[
	T BetaCodeExecutionToolResultErrorParam | BetaCodeExecutionResultBlockParam | BetaEncryptedCodeExecutionResultBlockParam,
](content T, toolUseID string) BetaContentBlockParamUnion {
	var codeExecutionToolResult BetaCodeExecutionToolResultBlockParam
	switch v := any(content).(type) {
	case BetaCodeExecutionToolResultErrorParam:
		codeExecutionToolResult.Content.OfError = &v
	case BetaCodeExecutionResultBlockParam:
		codeExecutionToolResult.Content.OfResultBlock = &v
	case BetaEncryptedCodeExecutionResultBlockParam:
		codeExecutionToolResult.Content.OfRequestEncryptedCodeExecutionResultBlock = &v
	}
	codeExecutionToolResult.ToolUseID = toolUseID
	return BetaContentBlockParamUnion{OfCodeExecutionToolResult: &codeExecutionToolResult}
}

func NewBetaBashCodeExecutionToolResultBlock[
	T BetaBashCodeExecutionToolResultErrorParam | BetaBashCodeExecutionResultBlockParam,
](content T, toolUseID string) BetaContentBlockParamUnion {
	var bashCodeExecutionToolResult BetaBashCodeExecutionToolResultBlockParam
	switch v := any(content).(type) {
	case BetaBashCodeExecutionToolResultErrorParam:
		bashCodeExecutionToolResult.Content.OfRequestBashCodeExecutionToolResultError = &v
	case BetaBashCodeExecutionResultBlockParam:
		bashCodeExecutionToolResult.Content.OfRequestBashCodeExecutionResultBlock = &v
	}
	bashCodeExecutionToolResult.ToolUseID = toolUseID
	return BetaContentBlockParamUnion{OfBashCodeExecutionToolResult: &bashCodeExecutionToolResult}
}

func NewBetaTextEditorCodeExecutionToolResultBlock[
	T BetaTextEditorCodeExecutionToolResultErrorParam | BetaTextEditorCodeExecutionViewResultBlockParam | BetaTextEditorCodeExecutionCreateResultBlockParam | BetaTextEditorCodeExecutionStrReplaceResultBlockParam,
](content T, toolUseID string) BetaContentBlockParamUnion {
	var textEditorCodeExecutionToolResult BetaTextEditorCodeExecutionToolResultBlockParam
	switch v := any(content).(type) {
	case BetaTextEditorCodeExecutionToolResultErrorParam:
		textEditorCodeExecutionToolResult.Content.OfRequestTextEditorCodeExecutionToolResultError = &v
	case BetaTextEditorCodeExecutionViewResultBlockParam:
		textEditorCodeExecutionToolResult.Content.OfRequestTextEditorCodeExecutionViewResultBlock = &v
	case BetaTextEditorCodeExecutionCreateResultBlockParam:
		textEditorCodeExecutionToolResult.Content.OfRequestTextEditorCodeExecutionCreateResultBlock = &v
	case BetaTextEditorCodeExecutionStrReplaceResultBlockParam:
		textEditorCodeExecutionToolResult.Content.OfRequestTextEditorCodeExecutionStrReplaceResultBlock = &v
	}
	textEditorCodeExecutionToolResult.ToolUseID = toolUseID
	return BetaContentBlockParamUnion{OfTextEditorCodeExecutionToolResult: &textEditorCodeExecutionToolResult}
}

func NewBetaToolSearchToolResultBlock[
	T BetaToolSearchToolResultErrorParam | BetaToolSearchToolSearchResultBlockParam,
](content T, toolUseID string) BetaContentBlockParamUnion {
	var toolSearchToolResult BetaToolSearchToolResultBlockParam
	switch v := any(content).(type) {
	case BetaToolSearchToolResultErrorParam:
		toolSearchToolResult.Content.OfRequestToolSearchToolResultError = &v
	case BetaToolSearchToolSearchResultBlockParam:
		toolSearchToolResult.Content.OfRequestToolSearchToolSearchResultBlock = &v
	}
	toolSearchToolResult.ToolUseID = toolUseID
	return BetaContentBlockParamUnion{OfToolSearchToolResult: &toolSearchToolResult}
}

func NewBetaMCPToolResultBlock(toolUseID string) BetaContentBlockParamUnion {
	var mcpToolResult BetaRequestMCPToolResultBlockParam
	mcpToolResult.ToolUseID = toolUseID
	return BetaContentBlockParamUnion{OfMCPToolResult: &mcpToolResult}
}

func NewBetaContainerUploadBlock(fileID string) BetaContentBlockParamUnion {
	var containerUpload BetaContainerUploadBlockParam
	containerUpload.FileID = fileID
	return BetaContentBlockParamUnion{OfContainerUpload: &containerUpload}
}

func NewBetaToolAdditionBlock[
	T BetaToolChangeToolReferenceParam | BetaToolChangeMCPToolReferenceParam | BetaToolChangeMCPToolsetReferenceParam | BetaToolChangeToolDefinitionParam,
](tool T) BetaContentBlockParamUnion {
	var toolAddition BetaRequestToolAdditionBlockParam
	switch v := any(tool).(type) {
	case BetaToolChangeToolReferenceParam:
		toolAddition.Tool.OfToolReference = &v
	case BetaToolChangeMCPToolReferenceParam:
		toolAddition.Tool.OfMCPToolReference = &v
	case BetaToolChangeMCPToolsetReferenceParam:
		toolAddition.Tool.OfMCPToolsetReference = &v
	case BetaToolChangeToolDefinitionParam:
		toolAddition.Tool.OfToolDefinition = &v
	}
	return BetaContentBlockParamUnion{OfToolAddition: &toolAddition}
}

func NewBetaToolRemovalBlock[
	T BetaToolChangeToolReferenceParam | BetaToolChangeMCPToolReferenceParam | BetaToolChangeMCPToolsetReferenceParam,
](tool T) BetaContentBlockParamUnion {
	var toolRemoval BetaRequestToolRemovalBlockParam
	switch v := any(tool).(type) {
	case BetaToolChangeToolReferenceParam:
		toolRemoval.Tool.OfToolReference = &v
	case BetaToolChangeMCPToolReferenceParam:
		toolRemoval.Tool.OfMCPToolReference = &v
	case BetaToolChangeMCPToolsetReferenceParam:
		toolRemoval.Tool.OfMCPToolsetReference = &v
	}
	return BetaContentBlockParamUnion{OfToolRemoval: &toolRemoval}
}

func NewBetaMCPToolListingBlock(mcpServerName string, tools []BetaMCPToolParam) BetaContentBlockParamUnion {
	var mcpToolListing BetaMCPToolListingBlockParam
	mcpToolListing.MCPServerName = mcpServerName
	mcpToolListing.Tools = tools
	return BetaContentBlockParamUnion{OfMCPToolListing: &mcpToolListing}
}

func NewBetaFallbackBlock(from BetaFallbackInfoParam, to BetaFallbackInfoParam) BetaContentBlockParamUnion {
	var fallback BetaFallbackBlockParam
	fallback.From = from
	fallback.To = to
	return BetaContentBlockParamUnion{OfFallback: &fallback}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaContentBlockParamUnion struct {
	OfText                              *BetaTextBlockParam                              `json:",omitzero,inline" variant:"text"`
	OfImage                             *BetaImageBlockParam                             `json:",omitzero,inline" variant:"image"`
	OfDocument                          *BetaRequestDocumentBlockParam                   `json:",omitzero,inline" variant:"document"`
	OfSearchResult                      *BetaSearchResultBlockParam                      `json:",omitzero,inline" variant:"search_result"`
	OfThinking                          *BetaThinkingBlockParam                          `json:",omitzero,inline" variant:"thinking"`
	OfRedactedThinking                  *BetaRedactedThinkingBlockParam                  `json:",omitzero,inline" variant:"redacted_thinking"`
	OfToolUse                           *BetaToolUseBlockParam                           `json:",omitzero,inline" variant:"tool_use"`
	OfToolResult                        *BetaToolResultBlockParam                        `json:",omitzero,inline" variant:"tool_result"`
	OfServerToolUse                     *BetaServerToolUseBlockParam                     `json:",omitzero,inline" variant:"server_tool_use"`
	OfWebSearchToolResult               *BetaWebSearchToolResultBlockParam               `json:",omitzero,inline" variant:"web_search_tool_result"`
	OfWebFetchToolResult                *BetaWebFetchToolResultBlockParam                `json:",omitzero,inline" variant:"web_fetch_tool_result"`
	OfAdvisorToolResult                 *BetaAdvisorToolResultBlockParam                 `json:",omitzero,inline" variant:"advisor_tool_result"`
	OfCodeExecutionToolResult           *BetaCodeExecutionToolResultBlockParam           `json:",omitzero,inline" variant:"code_execution_tool_result"`
	OfBashCodeExecutionToolResult       *BetaBashCodeExecutionToolResultBlockParam       `json:",omitzero,inline" variant:"bash_code_execution_tool_result"`
	OfTextEditorCodeExecutionToolResult *BetaTextEditorCodeExecutionToolResultBlockParam `json:",omitzero,inline" variant:"text_editor_code_execution_tool_result"`
	OfToolSearchToolResult              *BetaToolSearchToolResultBlockParam              `json:",omitzero,inline" variant:"tool_search_tool_result"`
	OfMCPToolUse                        *BetaMCPToolUseBlockParam                        `json:",omitzero,inline" variant:"mcp_tool_use"`
	OfMCPToolResult                     *BetaRequestMCPToolResultBlockParam              `json:",omitzero,inline" variant:"mcp_tool_result"`
	OfContainerUpload                   *BetaContainerUploadBlockParam                   `json:",omitzero,inline" variant:"container_upload"`
	OfCompaction                        *BetaCompactionBlockParam                        `json:",omitzero,inline" variant:"compaction"`
	OfToolAddition                      *BetaRequestToolAdditionBlockParam               `json:",omitzero,inline" variant:"tool_addition"`
	OfToolRemoval                       *BetaRequestToolRemovalBlockParam                `json:",omitzero,inline" variant:"tool_removal"`
	OfMCPToolListing                    *BetaMCPToolListingBlockParam                    `json:",omitzero,inline" variant:"mcp_tool_listing"`
	OfFallback                          *BetaFallbackBlockParam                          `json:",omitzero,inline" variant:"fallback"`
	paramUnion                          `discriminator:"type"`
}

// The properties Content, Type are required.
type BetaContentBlockSourceParam struct {
	Content BetaContentBlockSourceContentUnionParam `json:"content,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "content".
	Type constant.Content `json:"type" default:"content"`
	paramObj
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaContentBlockSourceContentUnionParam struct {
	OfString                        param.Opt[string]                         `json:",omitzero,inline"`
	OfBetaContentBlockSourceContent []BetaContentBlockSourceContentUnionParam `json:",omitzero,inline"`
	paramUnion
}

type BetaContextManagementConfigParam struct {
	// List of context management edits to apply
	Edits []BetaContextManagementConfigEditUnionParam `json:"edits,omitzero"`
	paramObj
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaContextManagementConfigEditUnionParam struct {
	OfClearToolUses20250919 *BetaClearToolUses20250919EditParam `json:",omitzero,inline" variant:"clear_tool_uses_20250919"`
	OfClearThinking20251015 *BetaClearThinking20251015EditParam `json:",omitzero,inline" variant:"clear_thinking_20251015"`
	OfCompact20260112       *BetaCompact20260112EditParam       `json:",omitzero,inline" variant:"compact_20260112"`
	paramUnion              `discriminator:"type"`
}

type BetaContextManagementResponse struct {
	// List of context management edits that were applied.
	AppliedEdits []BetaContextManagementResponseAppliedEditUnion `json:"applied_edits" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AppliedEdits respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// BetaContextManagementResponseAppliedEditUnion contains all possible properties
// and values from [BetaClearToolUses20250919EditResponse],
// [BetaClearThinking20251015EditResponse].
//
// Use the [BetaContextManagementResponseAppliedEditUnion.AsAny] method to switch
// on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaContextManagementResponseAppliedEditUnion struct {
	ClearedInputTokens int64 `json:"cleared_input_tokens"`
	// This field is from variant [BetaClearToolUses20250919EditResponse].
	ClearedToolUses int64 `json:"cleared_tool_uses"`
	// Any of "clear_tool_uses_20250919", "clear_thinking_20251015".
	Type string `json:"type"`
	// This field is from variant [BetaClearThinking20251015EditResponse].
	ClearedThinkingTurns int64 `json:"cleared_thinking_turns"`
	JSON                 struct {
		ClearedInputTokens   respjson.Field
		ClearedToolUses      respjson.Field
		Type                 respjson.Field
		ClearedThinkingTurns respjson.Field
		raw                  string
	} `json:"-"`
}

type BetaCountTokensContextManagementResponse struct {
	// The original token count before context management was applied
	OriginalInputTokens int64 `json:"original_input_tokens" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		OriginalInputTokens respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Request-level diagnostics: why the prompt cache could not fully reuse the prefix
// of the request named by `diagnostics.previous_message_id`.
type BetaDiagnostics struct {
	// Explains why the prompt cache could not fully reuse the prefix from the request
	// identified by `diagnostics.previous_message_id`. `null` means diagnosis is still
	// pending — the response was serialized before the background comparison
	// completed.
	CacheMissReason BetaCacheMissReasonUnion `json:"cache_miss_reason" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CacheMissReason respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Request-level diagnostics. Currently carries the previous response id for
// prompt-cache divergence reporting.
type BetaDiagnosticsParam struct {
	// The `id` (`msg_...`) from this client's previous /v1/messages response. The
	// server compares that request's prompt fingerprint against this one and returns
	// `diagnostics.cache_miss_reason` when the prompt-cache prefix could not be
	// reused. Pass `null` on the first turn to opt in without a prior message to
	// compare.
	PreviousMessageID param.Opt[string] `json:"previous_message_id,omitzero"`
	paramObj
}

// Tool invocation directly from the model.
type BetaDirectCaller struct {
	Type constant.Direct `json:"type" default:"direct"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

func NewBetaDirectCallerParam() BetaDirectCallerParam {
	return BetaDirectCallerParam{
		Type: "direct",
	}
}

// Tool invocation directly from the model.
//
// This struct has a constant value, construct it with [NewBetaDirectCallerParam].
type BetaDirectCallerParam struct {
	Type constant.Direct `json:"type" default:"direct"`
	paramObj
}

type BetaDocumentBlock struct {
	// Citation configuration for the document
	Citations BetaCitationConfig           `json:"citations" api:"required"`
	Source    BetaDocumentBlockSourceUnion `json:"source" api:"required"`
	// The title of the document
	Title string            `json:"title" api:"required"`
	Type  constant.Document `json:"type" default:"document"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Citations   respjson.Field
		Source      respjson.Field
		Title       respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// BetaDocumentBlockSourceUnion contains all possible properties and values from
// [BetaBase64PDFSource], [BetaPlainTextSource].
//
// Use the [BetaDocumentBlockSourceUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaDocumentBlockSourceUnion struct {
	Data      string `json:"data"`
	MediaType string `json:"media_type"`
	// Any of "base64", "text".
	Type string `json:"type"`
	JSON struct {
		Data      respjson.Field
		MediaType respjson.Field
		Type      respjson.Field
		raw       string
	} `json:"-"`
}

// The output and exit code of Python code that Claude ran with the code execution
// tool, with standard output in encrypted form.
//
// The API returns this block in place of `code_execution_result` when the code
// called the web search tool.
//
// See the
// [programmatic tool calling guide](https://platform.claude.com/docs/en/agents-and-tools/tool-use/programmatic-tool-calling)
// to learn more about programmatic tool calling.
type BetaEncryptedCodeExecutionResultBlock struct {
	Content         []BetaCodeExecutionOutputBlock        `json:"content" api:"required"`
	EncryptedStdout string                                `json:"encrypted_stdout" api:"required"`
	ReturnCode      int64                                 `json:"return_code" api:"required"`
	Stderr          string                                `json:"stderr" api:"required"`
	Type            constant.EncryptedCodeExecutionResult `json:"type" default:"encrypted_code_execution_result"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content         respjson.Field
		EncryptedStdout respjson.Field
		ReturnCode      respjson.Field
		Stderr          respjson.Field
		Type            respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// The output and exit code of Python code that Claude ran with the code execution
// tool, with standard output in encrypted form, sent back in a later request.
//
// The properties Content, EncryptedStdout, ReturnCode, Stderr, Type are required.
type BetaEncryptedCodeExecutionResultBlockParam struct {
	Content         []BetaCodeExecutionOutputBlockParam `json:"content,omitzero" api:"required"`
	EncryptedStdout string                              `json:"encrypted_stdout" api:"required"`
	ReturnCode      int64                               `json:"return_code" api:"required"`
	Stderr          string                              `json:"stderr" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "encrypted_code_execution_result".
	Type constant.EncryptedCodeExecutionResult `json:"type" default:"encrypted_code_execution_result"`
	paramObj
}

// The model reached a natural stopping point.
type BetaEndTurnStopDetails struct {
	Type constant.EndTurn `json:"type" default:"end_turn"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Marks the point in `content` where one model's output gives way to the next.
//
// One block appears per hop where a preceding model actually ran this turn and
// declined. A turn where no preceding model ran and declined has no such boundary
// and carries no block — the signal for whether a fallback model served the
// response is the presence of a `fallback_message` entry in `usage.iterations`,
// not this block.
//
// The block is treated like a server-tool content block for streaming: it arrives
// via the standard `content_block_start` / `content_block_stop` pair and carries
// no deltas.
type BetaFallbackBlock struct {
	// The model whose output ends at this point — the model that declined at this hop.
	// When the declining hop is the requested model, its `model` echoes the top-level
	// `model` string the caller sent (alias or canonical); when the declining hop is a
	// fallback model, its `model` is that model's canonical id.
	From BetaFallbackInfo `json:"from" api:"required"`
	// The fallback model producing the content that follows this block. Its `model` is
	// always the canonical id.
	To BetaFallbackInfo `json:"to" api:"required"`
	// What caused the `from` model to hand over at this hop.
	Trigger BetaFallbackRefusalTrigger `json:"trigger" api:"required"`
	Type    constant.Fallback          `json:"type" default:"fallback"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		From        respjson.Field
		To          respjson.Field
		Trigger     respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// A `fallback` block echoed back from a prior response.
//
// Accepted in `messages[].content` and not rendered into the prompt; not validated
// against the request's `fallbacks` chain or top-level `model`.
//
// When you send the assistant turn back, keep this block in its original position.
// The block marks the boundary between content produced before and after a
// fallback hop, and the server relies on that boundary to validate the turn: when
// thinking runs flank the boundary, omitting the block merges them into one span
// the server cannot validate (the request is rejected), and moving it into the
// middle of a single run is likewise rejected; between non-thinking blocks the
// block's placement has no effect on thinking validation.
//
// Some blocks from before the turn's final `fallback` block must be left out when
// you send the turn back, and no `tool_result` is sent for a `tool_use` block you
// left out.
//
// See the
// [refusals and fallback guide](https://platform.claude.com/docs/en/build-with-claude/refusals-and-fallback#continuing-the-conversation)
// to learn which blocks to keep.
//
// The properties From, To, Type are required.
type BetaFallbackBlockParam struct {
	// Identifies one hop of a fallback transition.
	From BetaFallbackInfoParam `json:"from,omitzero" api:"required"`
	// Identifies one hop of a fallback transition.
	To BetaFallbackInfoParam `json:"to,omitzero" api:"required"`
	// The response block's `trigger`, echoed verbatim. Accepted and ignored by the
	// server; any object or `null` is allowed.
	Trigger any `json:"trigger,omitzero"`
	// This field can be elided, and will marshal its zero value as "fallback".
	Type constant.Fallback `json:"type" default:"fallback"`
	paramObj
}

// No reprice was applied; `reason` says why.
type BetaFallbackCreditNotApplied struct {
	// Why the reprice was not applied.
	//
	// A closed enum; additions to the redemption-check vocabulary arrive as deliberate
	// schema updates.
	//
	// Any of "body_mismatch", "continuation_excluded", "continuation_only", "expired",
	// "invalid_target_model", "not_enabled", "reprice_unavailable",
	// "temporarily_unavailable", "variant_fields_present", "wrong_organization",
	// "wrong_platform", "wrong_workspace".
	Reason BetaFallbackCreditNotAppliedReason `json:"reason" api:"required"`
	Type   constant.NotApplied                `json:"type" default:"not_applied"`
	// Request fields to remove before retrying, so the retry can redeem this token.
	//
	// Present exactly when `reason` is `variant_fields_present` — never null, never an
	// empty array; absent otherwise. Fields are named only from your own request, and
	// only after the sealed variant hash matched. A served best-effort retry has
	// already been billed at normal price; nothing redeems retroactively, but a
	// corrected re-send inside the token's five-minute window can still redeem.
	RemoveToRedeem []string `json:"remove_to_redeem" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Reason         respjson.Field
		Type           respjson.Field
		RemoveToRedeem respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Why the reprice was not applied.
//
// A closed enum; additions to the redemption-check vocabulary arrive as deliberate
// schema updates.
type BetaFallbackCreditNotAppliedReason string

const (
	BetaFallbackCreditNotAppliedReasonBodyMismatch           BetaFallbackCreditNotAppliedReason = "body_mismatch"
	BetaFallbackCreditNotAppliedReasonContinuationExcluded   BetaFallbackCreditNotAppliedReason = "continuation_excluded"
	BetaFallbackCreditNotAppliedReasonContinuationOnly       BetaFallbackCreditNotAppliedReason = "continuation_only"
	BetaFallbackCreditNotAppliedReasonExpired                BetaFallbackCreditNotAppliedReason = "expired"
	BetaFallbackCreditNotAppliedReasonInvalidTargetModel     BetaFallbackCreditNotAppliedReason = "invalid_target_model"
	BetaFallbackCreditNotAppliedReasonNotEnabled             BetaFallbackCreditNotAppliedReason = "not_enabled"
	BetaFallbackCreditNotAppliedReasonRepriceUnavailable     BetaFallbackCreditNotAppliedReason = "reprice_unavailable"
	BetaFallbackCreditNotAppliedReasonTemporarilyUnavailable BetaFallbackCreditNotAppliedReason = "temporarily_unavailable"
	BetaFallbackCreditNotAppliedReasonVariantFieldsPresent   BetaFallbackCreditNotAppliedReason = "variant_fields_present"
	BetaFallbackCreditNotAppliedReasonWrongOrganization      BetaFallbackCreditNotAppliedReason = "wrong_organization"
	BetaFallbackCreditNotAppliedReasonWrongPlatform          BetaFallbackCreditNotAppliedReason = "wrong_platform"
	BetaFallbackCreditNotAppliedReasonWrongWorkspace         BetaFallbackCreditNotAppliedReason = "wrong_workspace"
)

// The reprice was applied: the retry is billed as if the conversation had been on
// the retry model all along.
type BetaFallbackCreditRedeemed struct {
	Type constant.Redeemed `json:"type" default:"redeemed"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Object form of `fallback_credit_token`: the token plus a redemption mode.
//
// Requires `anthropic-beta: fallback-credit-2026-07-01`; without that header the
// field accepts the bare string only. The bare string and the mode-less object are
// equivalent (both select `strict`), so wrapping an existing token changes nothing
// by itself.
//
// The property Token is required.
type BetaFallbackCreditTokenParam struct {
	// The opaque `fallback_credit_token` from a prior refusal's `stop_details` — the
	// same string the bare-string form carries.
	Token string `json:"token" api:"required"`
	// How a failing token affects the retry. `strict` (the default, and the
	// bare-string behavior): a failing redemption is a 400 and the retry is not
	// served. `best_effort`: the retry is served either way — a token-layer failure no
	// longer rejects the request; the retry proceeds at normal price and the outcome
	// is reported on the response's `usage.fallback_credit`. Two failures stay hard in
	// both modes: a malformed token, and combining `fallback_credit_token` with
	// `fallbacks`.
	//
	// Any of "strict", "best_effort".
	Mode BetaFallbackCreditTokenParamMode `json:"mode,omitzero"`
	paramObj
}

// How a failing token affects the retry. `strict` (the default, and the
// bare-string behavior): a failing redemption is a 400 and the retry is not
// served. `best_effort`: the retry is served either way — a token-layer failure no
// longer rejects the request; the retry proceeds at normal price and the outcome
// is reported on the response's `usage.fallback_credit`. Two failures stay hard in
// both modes: a malformed token, and combining `fallback_credit_token` with
// `fallbacks`.
type BetaFallbackCreditTokenParamMode string

const (
	BetaFallbackCreditTokenParamModeStrict     BetaFallbackCreditTokenParamMode = "strict"
	BetaFallbackCreditTokenParamModeBestEffort BetaFallbackCreditTokenParamMode = "best_effort"
)

// Outcome of the `fallback_credit_token` presented on this request.
type BetaFallbackCreditUsage struct {
	// Whether the fallback-credit reprice was applied to this response's billing.
	//
	// A union discriminated on `type`. `redeemed`: the retry is billed as if the
	// conversation had been on the retry model all along — including when the
	// resulting shift is zero because there was nothing to move. `not_applied`: no
	// reprice was applied; the arm's `reason` says why.
	Status BetaFallbackCreditUsageStatusUnion `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Whether the fallback-credit reprice was applied to this response's billing.
//
// A union discriminated on `type`. `redeemed`: the retry is billed as if the
// conversation had been on the retry model all along — including when the
// resulting shift is zero because there was nothing to move. `not_applied`: no
// reprice was applied; the arm's `reason` says why.
//
// BetaFallbackCreditUsageStatusUnion contains all possible properties and values
// from [BetaFallbackCreditRedeemed], [BetaFallbackCreditNotApplied].
//
// Use the [BetaFallbackCreditUsageStatusUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaFallbackCreditUsageStatusUnion struct {
	// Any of "redeemed", "not_applied".
	Type string `json:"type"`
	// This field is from variant [BetaFallbackCreditNotApplied].
	Reason BetaFallbackCreditNotAppliedReason `json:"reason"`
	// This field is from variant [BetaFallbackCreditNotApplied].
	RemoveToRedeem []string `json:"remove_to_redeem"`
	JSON           struct {
		Type           respjson.Field
		Reason         respjson.Field
		RemoveToRedeem respjson.Field
		raw            string
	} `json:"-"`
}

// Identifies one hop of a fallback transition.
type BetaFallbackInfo struct {
	// The model that will complete your prompt.
	//
	// See [models](https://docs.anthropic.com/en/docs/models-overview) for additional
	// details and options.
	Model Model `json:"model" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Model       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Identifies one hop of a fallback transition.
//
// The property Model is required.
type BetaFallbackInfoParam struct {
	// The model that will complete your prompt.
	//
	// See [models](https://docs.anthropic.com/en/docs/models-overview) for additional
	// details and options.
	Model Model `json:"model,omitzero" api:"required"`
	paramObj
}

// Token usage for the fallback-model attempt of a server-side fallback request.
//
// The terminal entry of a fallback-served turn: when a fallback hop's output is
// the returned message, the entry for the iteration that completed it carries this
// type in place of `message`. A declined hop and the serving hop's earlier
// tool-loop iterations produce `message` entries. Whether a fallback model served
// the response is signalled by the presence of this entry in `usage.iterations`.
type BetaFallbackMessageIterationUsage struct {
	// Breakdown of cached tokens by TTL
	CacheCreation BetaCacheCreation `json:"cache_creation" api:"required"`
	// The number of input tokens used to create the cache entry.
	CacheCreationInputTokens int64 `json:"cache_creation_input_tokens" api:"required"`
	// The number of input tokens read from the cache.
	CacheReadInputTokens int64 `json:"cache_read_input_tokens" api:"required"`
	// The number of input tokens which were used.
	InputTokens int64 `json:"input_tokens" api:"required"`
	// The model that will complete your prompt.
	//
	// See [models](https://docs.anthropic.com/en/docs/models-overview) for additional
	// details and options.
	Model Model `json:"model" api:"required"`
	// The number of output tokens which were used.
	OutputTokens int64 `json:"output_tokens" api:"required"`
	// Usage for the fallback-model attempt that served the response
	Type constant.FallbackMessage `json:"type" default:"fallback_message"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CacheCreation            respjson.Field
		CacheCreationInputTokens respjson.Field
		CacheReadInputTokens     respjson.Field
		InputTokens              respjson.Field
		Model                    respjson.Field
		OutputTokens             respjson.Field
		Type                     respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// One entry in the `fallbacks` chain on a `/v1/messages` request.
//
// `model` is required. The override fields (`max_tokens`, `thinking`,
// `output_config`, and `speed`) set the corresponding parameter for this attempt
// only and are validated as if the request were made to `model`. Any other key is
// rejected at parse time.
//
// The property Model is required.
type BetaFallbackParam struct {
	// The model that will complete your prompt.
	//
	// See [models](https://docs.anthropic.com/en/docs/models-overview) for additional
	// details and options.
	Model Model `json:"model,omitzero" api:"required"`
	// The `max_tokens` for the fallback attempt that uses this `fallbacks` entry's
	// `model`, in place of the request's `max_tokens`. If you leave it out or set it
	// to `null`, the attempt uses the request's `max_tokens`.
	//
	// See the
	// [refusals and fallback guide](https://platform.claude.com/docs/en/build-with-claude/refusals-and-fallback#naming-your-own-fallback-models)
	// to learn more about fallback entries.
	MaxTokens param.Opt[int64] `json:"max_tokens,omitzero"`
	// The inference speed mode for the fallback attempt that uses this `fallbacks`
	// entry's `model`. If you leave it out, the attempt runs at `fast` speed only when
	// the request sets `speed` to `fast` and your organization can use fast mode on
	// `model`.
	//
	// Otherwise, or when you set this field to `null`, the attempt runs at `standard`
	// speed.
	//
	// These rules apply with the `server-side-fallback-2026-07-01` beta header.
	//
	// Any of "standard", "fast".
	Speed BetaFallbackParamSpeed `json:"speed,omitzero"`
	// The thinking configuration for the fallback attempt that uses this `fallbacks`
	// entry's `model`. If you leave it out, the attempt uses the request's `thinking`
	// when `model` supports that thinking `type`.
	//
	// If you leave it out and the request's thinking `type` is `between_tools` but
	// `model` doesn't support `between_tools`, the attempt uses `disabled` if `model`
	// supports it. Otherwise, if `model` doesn't support the request's thinking
	// `type`, if the request doesn't set `thinking`, or if you set this field to
	// `null`, the attempt uses the thinking `type` that `model` uses when a request
	// leaves out `thinking`. The request's `thinking.display` still applies where
	// `model` allows it.
	//
	// These rules apply with the `server-side-fallback-2026-07-01` beta header.
	Thinking BetaFallbackParamThinkingUnion `json:"thinking,omitzero"`
	// Output parameters for the fallback attempt that uses this `fallbacks` entry's
	// `model`, combined with the request's `output_config` one field at a time.
	//
	//   - `format`: If you leave it out, the attempt uses the request's `format`. If you
	//     set it to `null`, the attempt runs without a format.
	//   - `effort`: If you leave it out, the attempt uses the request's `effort` when
	//     `model` supports that level with the attempt's `thinking`. If the request
	//     doesn't set `effort`, if `model` doesn't support the level, or if you set
	//     `effort` to `null`, the attempt runs at the default effort of `model`.
	//   - `task_budget`: If you leave it out, the attempt uses the request's
	//     `task_budget` when `model` accepts a task budget of that size. If the request
	//     doesn't set `task_budget`, if `model` doesn't accept it, or if you set
	//     `task_budget` to `null`, the attempt runs without a task budget.
	//
	// Set `output_config` to `null` to run the attempt without a format or a task
	// budget, at the default effort of `model`.
	//
	// These rules apply with the `server-side-fallback-2026-07-01` beta header.
	OutputConfig BetaOutputConfigParam `json:"output_config,omitzero"`
	ExtraFields  map[string]any        `json:"-" api:"extrafields"`
	paramObj
}

// The inference speed mode for the fallback attempt that uses this `fallbacks`
// entry's `model`. If you leave it out, the attempt runs at `fast` speed only when
// the request sets `speed` to `fast` and your organization can use fast mode on
// `model`.
//
// Otherwise, or when you set this field to `null`, the attempt runs at `standard`
// speed.
//
// These rules apply with the `server-side-fallback-2026-07-01` beta header.
type BetaFallbackParamSpeed string

const (
	BetaFallbackParamSpeedStandard BetaFallbackParamSpeed = "standard"
	BetaFallbackParamSpeedFast     BetaFallbackParamSpeed = "fast"
)

// The thinking configuration for the fallback attempt that uses this `fallbacks`
// entry's `model`. If you leave it out, the attempt uses the request's `thinking`
// when `model` supports that thinking `type`.
//
// If you leave it out and the request's thinking `type` is `between_tools` but
// `model` doesn't support `between_tools`, the attempt uses `disabled` if `model`
// supports it. Otherwise, if `model` doesn't support the request's thinking
// `type`, if the request doesn't set `thinking`, or if you set this field to
// `null`, the attempt uses the thinking `type` that `model` uses when a request
// leaves out `thinking`. The request's `thinking.display` still applies where
// `model` allows it.
//
// These rules apply with the `server-side-fallback-2026-07-01` beta header.
//
// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaFallbackParamThinkingUnion struct {
	OfEnabled      *BetaThinkingConfigEnabledParam      `json:",omitzero,inline" variant:"enabled"`
	OfDisabled     *BetaThinkingConfigDisabledParam     `json:",omitzero,inline" variant:"disabled"`
	OfBetweenTools *BetaThinkingConfigBetweenToolsParam `json:",omitzero,inline" variant:"between_tools"`
	OfAdaptive     *BetaThinkingConfigAdaptiveParam     `json:",omitzero,inline" variant:"adaptive"`
	paramUnion     `discriminator:"type"`
}

// The `from` model declined for policy reasons.
type BetaFallbackRefusalTrigger struct {
	// The policy category that triggered the `from` model's refusal at this hop.
	// `null` when the refusal doesn't map to a named category. Same vocabulary as
	// `stop_details.category`.
	//
	// Any of "cyber", "bio", "frontier_llm", "reasoning_extraction", "general_harms",
	// "cryptanalysis".
	Category BetaFallbackRefusalTriggerCategory `json:"category" api:"required"`
	Type     constant.Refusal                   `json:"type" default:"refusal"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Category    respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The policy category that triggered the `from` model's refusal at this hop.
// `null` when the refusal doesn't map to a named category. Same vocabulary as
// `stop_details.category`.
type BetaFallbackRefusalTriggerCategory string

const (
	// The request could enable cyber harm, such as malware or exploit development.
	// Benign cybersecurity work can also trigger this category.
	BetaFallbackRefusalTriggerCategoryCyber BetaFallbackRefusalTriggerCategory = "cyber"
	// The request could enable biological harm, such as dangerous lab methods.
	// Beneficial life sciences work can also trigger this category.
	BetaFallbackRefusalTriggerCategoryBio BetaFallbackRefusalTriggerCategory = "bio"
	// The request may involve work that could speed up frontier AI development.
	// Adjacent AI research work can also trigger this category.
	BetaFallbackRefusalTriggerCategoryFrontierLLM BetaFallbackRefusalTriggerCategory = "frontier_llm"
	// The request asks the model to reproduce its internal reasoning in the response
	// text. To get reasoning in a structured form instead, use
	// [adaptive thinking](https://platform.claude.com/docs/en/build-with-claude/adaptive-thinking).
	BetaFallbackRefusalTriggerCategoryReasoningExtraction BetaFallbackRefusalTriggerCategory = "reasoning_extraction"
	// The request could be related to an area that was determined as harmful. Benign
	// work might sometimes trigger this category.
	BetaFallbackRefusalTriggerCategoryGeneralHarms BetaFallbackRefusalTriggerCategory = "general_harms"
	// The request could help with research aimed at breaking widely used cryptography
	// deployed in real-world systems, including legacy or deprecated schemes, or at
	// solving the math problems that this cryptography relies on. Benign math and
	// cybersecurity work can also trigger this category.
	BetaFallbackRefusalTriggerCategoryCryptanalysis BetaFallbackRefusalTriggerCategory = "cryptanalysis"
)

func BetaFallbacksParamOfDefault() BetaFallbacksParamUnion {
	return BetaFallbacksParamUnion{OfDefault: constant.ValueOf[constant.Default]()}
}

// Opt-in server-side retry on one or more substitute models when the requested
// model declines for policy reasons. Tried in order: if the first entry also
// declines, the second is tried, and so on. Some models don't support fallbacks;
// on those models, a list of fallback models returns a 400 error. See
// [Server-side fallback](https://platform.claude.com/docs/en/build-with-claude/refusals-and-fallback#server-side-fallback).
// The string "default" requests the requested model's server-defined default
// fallback configuration. On a model that doesn't support fallbacks, the request
// runs on the requested model alone, so a declined request stays declined.
//
// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaFallbacksParamUnion struct {
	OfBetaFallbackArray []BetaFallbackParam `json:",omitzero,inline"`
	// Construct this variant with constant.ValueOf[constant.Default]()
	OfDefault constant.Default `json:",omitzero,inline"`
	paramUnion
}

// The properties FileID, Type are required.
type BetaFileDocumentSourceParam struct {
	FileID string `json:"file_id" api:"required"`
	// This field can be elided, and will marshal its zero value as "file".
	Type constant.File `json:"type" default:"file"`
	paramObj
}

// The properties FileID, Type are required.
type BetaFileImageSourceParam struct {
	FileID string `json:"file_id" api:"required"`
	// This field can be elided, and will marshal its zero value as "file".
	Type constant.File `json:"type" default:"file"`
	paramObj
}

// The properties Source, Type are required.
type BetaImageBlockParam struct {
	Source BetaImageBlockParamSourceUnion `json:"source,omitzero" api:"required"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// Configures the transformations the server applies to this image before the model
	// observes it. Each key names a condition the server transforms images for; its
	// value selects the transformation applied. Omitted keys keep their default
	// behavior, and an empty object is equivalent to omitting the field.
	Transformations BetaImageTransformationsParam `json:"transformations,omitzero"`
	// This field can be elided, and will marshal its zero value as "image".
	Type constant.Image `json:"type" default:"image"`
	paramObj
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaImageBlockParamSourceUnion struct {
	OfBase64   *BetaBase64ImageSourceParam `json:",omitzero,inline" variant:"base64"`
	OfURL      *BetaURLImageSourceParam    `json:",omitzero,inline" variant:"url"`
	OfFile     *BetaFileImageSourceParam   `json:",omitzero,inline" variant:"file"`
	paramUnion `discriminator:"type"`
}

// Configures the transformations the server applies to this image before the model
// observes it. Each key names a condition the server transforms images for; its
// value selects the transformation applied. Omitted keys keep their default
// behavior, and an empty object is equivalent to omitting the field.
type BetaImageTransformationsParam struct {
	// What the server does when this image exceeds the model's maximum image size.
	// `"downsize"` (the default) scales the image down to fit, which changes the
	// dimensions the model observes without telling you. `"error"` instead rejects the
	// request with a 400 error naming the image's dimensions and the largest
	// dimensions that fit, so you can scale the image deliberately — your image is
	// never silently scaled down.
	//
	// Any of "downsize", "error".
	OversizedImage BetaImageTransformationsParamOversizedImage `json:"oversized_image,omitzero"`
	paramObj
}

// What the server does when this image exceeds the model's maximum image size.
// `"downsize"` (the default) scales the image down to fit, which changes the
// dimensions the model observes without telling you. `"error"` instead rejects the
// request with a 400 error naming the image's dimensions and the largest
// dimensions that fit, so you can scale the image deliberately — your image is
// never silently scaled down.
type BetaImageTransformationsParamOversizedImage string

const (
	BetaImageTransformationsParamOversizedImageDownsize BetaImageTransformationsParamOversizedImage = "downsize"
	BetaImageTransformationsParamOversizedImageError    BetaImageTransformationsParamOversizedImage = "error"
)

// BetaIncompleteContentBlockUnion contains all possible properties and values from
// [BetaIncompleteTextBlock], [BetaIncompleteThinkingBlock],
// [BetaIncompleteToolUseBlock], [BetaIncompleteServerToolUseBlock],
// [BetaIncompleteMCPToolUseBlock].
//
// Use the [BetaIncompleteContentBlockUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaIncompleteContentBlockUnion struct {
	// This field is from variant [BetaIncompleteTextBlock].
	Citations []BetaTextCitationUnion `json:"citations"`
	// This field is from variant [BetaIncompleteTextBlock].
	Text string `json:"text"`
	// Any of "incomplete_text", "incomplete_thinking", "incomplete_tool_use",
	// "incomplete_server_tool_use", "incomplete_mcp_tool_use".
	Type string `json:"type"`
	// This field is from variant [BetaIncompleteThinkingBlock].
	Thinking    string `json:"thinking"`
	Name        string `json:"name"`
	PartialJSON string `json:"partial_json"`
	ToolUseID   string `json:"tool_use_id"`
	// This field is from variant [BetaIncompleteToolUseBlock].
	ToolsetName string `json:"toolset_name"`
	// This field is from variant [BetaIncompleteToolUseBlock].
	Caller BetaToolUseCallerUnion `json:"caller"`
	// This field is from variant [BetaIncompleteMCPToolUseBlock].
	ServerName string `json:"server_name"`
	JSON       struct {
		Citations   respjson.Field
		Text        respjson.Field
		Type        respjson.Field
		Thinking    respjson.Field
		Name        respjson.Field
		PartialJSON respjson.Field
		ToolUseID   respjson.Field
		ToolsetName respjson.Field
		Caller      respjson.Field
		ServerName  respjson.Field
		raw         string
	} `json:"-"`
}

type BetaIncompleteMCPToolUseBlock struct {
	Name string `json:"name" api:"required"`
	// The input so far. It can be empty, and it can be invalid JSON.
	PartialJSON string                        `json:"partial_json" api:"required"`
	ServerName  string                        `json:"server_name" api:"required"`
	ToolUseID   string                        `json:"tool_use_id" api:"required"`
	Type        constant.IncompleteMCPToolUse `json:"type" default:"incomplete_mcp_tool_use"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		PartialJSON respjson.Field
		ServerName  respjson.Field
		ToolUseID   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaIncompleteServerToolUseBlock struct {
	Name string `json:"name" api:"required"`
	// The input so far. It can be empty, and it can be invalid JSON.
	PartialJSON string                           `json:"partial_json" api:"required"`
	ToolUseID   string                           `json:"tool_use_id" api:"required"`
	Type        constant.IncompleteServerToolUse `json:"type" default:"incomplete_server_tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		PartialJSON respjson.Field
		ToolUseID   respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaIncompleteTextBlock struct {
	Citations []BetaTextCitationUnion `json:"citations" api:"required"`
	Text      string                  `json:"text" api:"required"`
	Type      constant.IncompleteText `json:"type" default:"incomplete_text"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Citations   respjson.Field
		Text        respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaIncompleteThinkingBlock struct {
	Thinking string                      `json:"thinking" api:"required"`
	Type     constant.IncompleteThinking `json:"type" default:"incomplete_thinking"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Thinking    respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaIncompleteToolUseBlock struct {
	Name string `json:"name" api:"required"`
	// The input so far. It can be empty, and it can be invalid JSON.
	PartialJSON string                     `json:"partial_json" api:"required"`
	ToolUseID   string                     `json:"tool_use_id" api:"required"`
	ToolsetName string                     `json:"toolset_name" api:"required"`
	Type        constant.IncompleteToolUse `json:"type" default:"incomplete_tool_use"`
	// Which party invoked the tool call: the model directly, or a server tool on its
	// behalf.
	Caller BetaToolUseCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		PartialJSON respjson.Field
		ToolUseID   respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaInputJSONDelta struct {
	PartialJSON string                  `json:"partial_json" api:"required"`
	Type        constant.InputJSONDelta `json:"type" default:"input_json_delta"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PartialJSON respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The properties Type, Value are required.
type BetaInputTokensClearAtLeastParam struct {
	Value int64 `json:"value" api:"required"`
	// This field can be elided, and will marshal its zero value as "input_tokens".
	Type constant.InputTokens `json:"type" default:"input_tokens"`
	paramObj
}

// The properties Type, Value are required.
type BetaInputTokensTriggerParam struct {
	Value int64 `json:"value" api:"required"`
	// This field can be elided, and will marshal its zero value as "input_tokens".
	Type constant.InputTokens `json:"type" default:"input_tokens"`
	paramObj
}

// One entry of `input_transformations`: either a change the API made to the
// request's input before showing it to the model, or a block that failed a binding
// check and was still shown to the model unchanged. The `type` field says which.
//
// BetaInputTransformationUnion contains all possible properties and values from
// [BetaThinkingDroppedInputTransformation],
// [BetaThinkingMismatchAllowedInputTransformation].
//
// Use the [BetaInputTransformationUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaInputTransformationUnion struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
	// Any of "thinking_dropped", "thinking_mismatch_allowed".
	Type string `json:"type"`
	JSON struct {
		Path   respjson.Field
		Reason respjson.Field
		Type   respjson.Field
		raw    string
	} `json:"-"`
}

type BetaIterationsUsage []BetaIterationsUsageItemUnion

// BetaIterationsUsageItemUnion contains all possible properties and values from
// [BetaMessageIterationUsage], [BetaCompactionIterationUsage],
// [BetaAdvisorMessageIterationUsage], [BetaFallbackMessageIterationUsage].
//
// Use the [BetaIterationsUsageItemUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaIterationsUsageItemUnion struct {
	// This field is from variant [BetaMessageIterationUsage].
	CacheCreation            BetaCacheCreation `json:"cache_creation"`
	CacheCreationInputTokens int64             `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     int64             `json:"cache_read_input_tokens"`
	InputTokens              int64             `json:"input_tokens"`
	// This field is from variant [BetaMessageIterationUsage].
	Model        Model `json:"model"`
	OutputTokens int64 `json:"output_tokens"`
	// Any of "message", "compaction", "advisor_message", "fallback_message".
	Type string `json:"type"`
	JSON struct {
		CacheCreation            respjson.Field
		CacheCreationInputTokens respjson.Field
		CacheReadInputTokens     respjson.Field
		InputTokens              respjson.Field
		Model                    respjson.Field
		OutputTokens             respjson.Field
		Type                     respjson.Field
		raw                      string
	} `json:"-"`
}

// BetaJSONOutputFormatParam configures JSON structured output for a message request.
// The preferred usage is to pass a pointer to a Go struct as Schema. The SDK will
// auto-generate the JSON schema on the wire and auto-parse the response back into
// the struct after the request completes:
//
//	var result MyStruct
//	msg, _ := client.Beta.Messages.New(ctx, anthropic.BetaMessageNewParams{
//	    OutputConfig: anthropic.BetaOutputConfigParam{
//	        Format: anthropic.BetaJSONOutputFormatParam{Schema: &result},
//	    },
//	    ...
//	})
//
// For streaming, call ParseOutput after accumulating the message:
//
//	msg.ParseOutput(&result)
//
// The properties Schema, Type are required.
type BetaJSONOutputFormatParam struct {
	// The JSON schema of the format.
	//
	// This can be a map[string]any, json.RawMessage, or a pointer to a Go struct.
	// When a struct pointer is provided, the SDK automatically generates the JSON
	// schema on the wire and can auto-parse the response back into the struct.
	// A struct pointer is preferred over map[string]any because it provides
	// auto-parsing and type safety. If you already have a JSON schema as bytes,
	// use json.RawMessage to avoid unnecessary marshaling overhead.
	//
	// Set the schema on either BetaMessageNewParams.OutputConfig.Format or the
	// deprecated BetaMessageNewParams.OutputFormat, not both. If both carry a struct
	// pointer, OutputConfig.Format wins for auto-parse.
	Schema any `json:"schema,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "json_schema".
	Type constant.JSONSchema `json:"type" default:"json_schema"`
	paramObj
}

// The response reached `max_tokens`.
type BetaMaxTokensStopDetails struct {
	// Whether this stop has a token.
	Resumption BetaStopDetailsResumptionUnion `json:"resumption" api:"required"`
	Type       constant.MaxTokens             `json:"type" default:"max_tokens"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Resumption  respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// A tool as an MCP server lists it: its name on that server, its description, and
// its input schema.
type BetaMCPTool struct {
	InputSchema map[string]any `json:"input_schema" api:"required"`
	Name        string         `json:"name" api:"required"`
	Description string         `json:"description"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InputSchema respjson.Field
		Name        respjson.Field
		Description respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Configuration for a specific tool in an MCP toolset.
type BetaMCPToolConfig struct {
	DeferLoading bool `json:"defer_loading"`
	Enabled      bool `json:"enabled"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Configuration for a specific tool in an MCP toolset.
type BetaMCPToolConfigParam struct {
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	Enabled      param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// Default configuration for tools in an MCP toolset.
type BetaMCPToolDefaultConfig struct {
	DeferLoading bool `json:"defer_loading"`
	Enabled      bool `json:"enabled"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Default configuration for tools in an MCP toolset.
type BetaMCPToolDefaultConfigParam struct {
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	Enabled      param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

// The tool listing the server fetched from an MCP server while producing this
// response. Send the assistant message back unchanged, this block included, so
// later requests use this listing instead of asking the MCP server again.
type BetaMCPToolListingBlock struct {
	MCPServerName string                  `json:"mcp_server_name" api:"required"`
	Tools         []BetaMCPTool           `json:"tools" api:"required"`
	Type          constant.MCPToolListing `json:"type" default:"mcp_tool_listing"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MCPServerName respjson.Field
		Tools         respjson.Field
		Type          respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// The tool listing an MCP server returned while an earlier response was produced,
// as that response carried it. Send the assistant message back unchanged, this
// block included, and the server uses this listing for the matching `mcp_toolset`
// instead of asking the MCP server again.
//
// The properties MCPServerName, Tools, Type are required.
type BetaMCPToolListingBlockParam struct {
	// The name of the MCP server this listing came from, as `mcp_servers` declares it.
	MCPServerName string `json:"mcp_server_name" api:"required"`
	// The server's tools, exactly as the response listed them.
	Tools []BetaMCPToolParam `json:"tools,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "mcp_tool_listing".
	Type constant.MCPToolListing `json:"type" default:"mcp_tool_listing"`
	paramObj
}

// A tool as an MCP server lists it: its name on that server, its description, and
// its input schema.
type BetaMCPToolParamResp struct {
	// The tool's input schema as the MCP server lists it, verbatim.
	InputSchema map[string]any `json:"input_schema" api:"required"`
	// The tool's name as the MCP server lists it (not prefixed with the server name).
	Name string `json:"name" api:"required"`
	// The tool's description as the MCP server lists it.
	Description string `json:"description" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InputSchema respjson.Field
		Name        respjson.Field
		Description respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// A tool as an MCP server lists it: its name on that server, its description, and
// its input schema.
//
// The properties InputSchema, Name are required.
type BetaMCPToolParam struct {
	// The tool's input schema as the MCP server lists it, verbatim.
	InputSchema map[string]any `json:"input_schema,omitzero" api:"required"`
	// The tool's name as the MCP server lists it (not prefixed with the server name).
	Name string `json:"name" api:"required"`
	// The tool's description as the MCP server lists it.
	Description param.Opt[string] `json:"description,omitzero"`
	paramObj
}

type BetaMCPToolResultBlock struct {
	Content   BetaMCPToolResultBlockContentUnion `json:"content" api:"required"`
	IsError   bool                               `json:"is_error" api:"required"`
	ToolUseID string                             `json:"tool_use_id" api:"required"`
	Type      constant.MCPToolResult             `json:"type" default:"mcp_tool_result"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content     respjson.Field
		IsError     respjson.Field
		ToolUseID   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// BetaMCPToolResultBlockContentUnion contains all possible properties and values
// from [string], [[]BetaMCPToolResultContentUnion].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfBetaMCPToolResultBlockContent]
type BetaMCPToolResultBlockContentUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [[]BetaMCPToolResultContentUnion]
	// instead of an object.
	OfBetaMCPToolResultBlockContent []BetaMCPToolResultContentUnion `json:",inline"`
	JSON                            struct {
		OfString                        respjson.Field
		OfBetaMCPToolResultBlockContent respjson.Field
		raw                             string
	} `json:"-"`
}

// BetaMCPToolResultContentUnion contains all possible properties and values from
// [BetaTextBlock], [BetaMCPToolResultImageBlock].
//
// Use the [BetaMCPToolResultContentUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaMCPToolResultContentUnion struct {
	// This field is from variant [BetaTextBlock].
	Citations []BetaTextCitationUnion `json:"citations"`
	// This field is from variant [BetaTextBlock].
	Text string `json:"text"`
	// Any of "text", "image".
	Type string `json:"type"`
	// This field is from variant [BetaMCPToolResultImageBlock].
	Source BetaMCPToolResultImageBlockSourceUnion `json:"source"`
	JSON   struct {
		Citations respjson.Field
		Text      respjson.Field
		Type      respjson.Field
		Source    respjson.Field
		raw       string
	} `json:"-"`
}

func BetaMCPToolResultContentParamOfText(text string) BetaMCPToolResultContentParamUnion {
	var variant BetaTextBlockParam
	variant.Text = text
	return BetaMCPToolResultContentParamUnion{OfText: &variant}
}

func BetaMCPToolResultContentParamOfImage(source BetaMCPToolResultImageBlockParamSourceUnion) BetaMCPToolResultContentParamUnion {
	var image BetaMCPToolResultImageBlockParam
	image.Source = source
	return BetaMCPToolResultContentParamUnion{OfImage: &image}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaMCPToolResultContentParamUnion struct {
	OfText     *BetaTextBlockParam               `json:",omitzero,inline" variant:"text"`
	OfImage    *BetaMCPToolResultImageBlockParam `json:",omitzero,inline" variant:"image"`
	paramUnion `discriminator:"type"`
}

// An image that an MCP tool returned. A `text` block takes the place of an image
// that is left out.
type BetaMCPToolResultImageBlock struct {
	// The image's media type and base64 data.
	Source BetaMCPToolResultImageBlockSourceUnion `json:"source" api:"required"`
	Type   constant.Image                         `json:"type" default:"image"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Source      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The image's media type and base64 data.
//
// BetaMCPToolResultImageBlockSourceUnion contains all possible properties and
// values from [BetaBase64ImageSource].
//
// Use the [BetaMCPToolResultImageBlockSourceUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaMCPToolResultImageBlockSourceUnion struct {
	// This field is from variant [BetaBase64ImageSource].
	Data string `json:"data"`
	// This field is from variant [BetaBase64ImageSource].
	MediaType BetaBase64ImageSourceMediaType `json:"media_type"`
	// Any of "base64".
	Type string `json:"type"`
	JSON struct {
		Data      respjson.Field
		MediaType respjson.Field
		Type      respjson.Field
		raw       string
	} `json:"-"`
}

// An image from an MCP tool's result, sent back from an earlier response.
//
// The properties Source, Type are required.
type BetaMCPToolResultImageBlockParam struct {
	// The image's media type and base64 data.
	Source BetaMCPToolResultImageBlockParamSourceUnion `json:"source,omitzero" api:"required"`
	// Configures the transformations the server applies to this image before the model
	// observes it.
	Transformations BetaImageTransformationsParam `json:"transformations,omitzero"`
	// This field can be elided, and will marshal its zero value as "image".
	Type constant.Image `json:"type" default:"image"`
	paramObj
}

// The image's media type and base64 data.
//
// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaMCPToolResultImageBlockParamSourceUnion struct {
	OfBase64   *BetaBase64ImageSourceParam `json:",omitzero,inline" variant:"base64"`
	paramUnion `discriminator:"type"`
}

type BetaMCPToolUseBlock struct {
	ID    string `json:"id" api:"required"`
	Input any    `json:"input" api:"required"`
	// The name of the MCP tool
	Name string `json:"name" api:"required"`
	// The name of the MCP server
	ServerName string              `json:"server_name" api:"required"`
	Type       constant.MCPToolUse `json:"type" default:"mcp_tool_use"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ServerName  respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The properties ID, Input, Name, ServerName, Type are required.
type BetaMCPToolUseBlockParam struct {
	ID    string `json:"id" api:"required"`
	Input any    `json:"input,omitzero" api:"required"`
	Name  string `json:"name" api:"required"`
	// The name of the MCP server
	ServerName string `json:"server_name" api:"required"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// This field can be elided, and will marshal its zero value as "mcp_tool_use".
	Type constant.MCPToolUse `json:"type" default:"mcp_tool_use"`
	paramObj
}

// Configuration for a group of tools from an MCP server.
//
// Allows configuring enabled status and defer_loading for all tools from an MCP
// server, with optional per-tool overrides.
type BetaMCPToolset struct {
	// Name of the MCP server to configure tools for
	MCPServerName string              `json:"mcp_server_name" api:"required"`
	Type          constant.MCPToolset `json:"type" default:"mcp_toolset"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// Configuration overrides for specific tools, keyed by tool name
	Configs map[string]BetaMCPToolConfig `json:"configs" api:"nullable"`
	// Default configuration applied to all tools from this server
	DefaultConfig BetaMCPToolDefaultConfig `json:"default_config"`
	// The server's tool listing, pinned: when present, the server is not asked for its
	// tools before sampling and exactly these entries, with `default_config` and
	// `configs` applied, are the toolset's tools. Copy it from the `mcp_tool_listing`
	// block of an earlier response.
	Tools []BetaMCPToolParamResp `json:"tools" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MCPServerName respjson.Field
		Type          respjson.Field
		CacheControl  respjson.Field
		Configs       respjson.Field
		DefaultConfig respjson.Field
		Tools         respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Configuration for a group of tools from an MCP server.
//
// Allows configuring enabled status and defer_loading for all tools from an MCP
// server, with optional per-tool overrides.
//
// The properties MCPServerName, Type are required.
type BetaMCPToolsetParam struct {
	// Name of the MCP server to configure tools for
	MCPServerName string `json:"mcp_server_name" api:"required"`
	// Configuration overrides for specific tools, keyed by tool name
	Configs map[string]BetaMCPToolConfigParam `json:"configs,omitzero"`
	// The server's tool listing, pinned: when present, the server is not asked for its
	// tools before sampling and exactly these entries, with `default_config` and
	// `configs` applied, are the toolset's tools. Copy it from the `mcp_tool_listing`
	// block of an earlier response.
	Tools []BetaMCPToolParam `json:"tools,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// Default configuration applied to all tools from this server
	DefaultConfig BetaMCPToolDefaultConfigParam `json:"default_config,omitzero"`
	// This field can be elided, and will marshal its zero value as "mcp_toolset".
	Type constant.MCPToolset `json:"type" default:"mcp_toolset"`
	paramObj
}

type BetaMemoryTool20250818 struct {
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.Memory         `json:"name" default:"memory"`
	Type constant.Memory20250818 `json:"type" default:"memory_20250818"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading  bool             `json:"defer_loading"`
	InputExamples []map[string]any `json:"input_examples"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name           respjson.Field
		Type           respjson.Field
		AllowedCallers respjson.Field
		CacheControl   respjson.Field
		DeferLoading   respjson.Field
		InputExamples  respjson.Field
		Strict         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// The properties Name, Type are required.
type BetaMemoryTool20250818Param struct {
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl  BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	InputExamples []map[string]any               `json:"input_examples,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as "memory".
	Name constant.Memory `json:"name" default:"memory"`
	// This field can be elided, and will marshal its zero value as "memory_20250818".
	Type constant.Memory20250818 `json:"type" default:"memory_20250818"`
	paramObj
}

// BetaMemoryTool20250818CommandUnion contains all possible properties and values
// from [BetaMemoryTool20250818ViewCommand], [BetaMemoryTool20250818CreateCommand],
// [BetaMemoryTool20250818StrReplaceCommand],
// [BetaMemoryTool20250818InsertCommand], [BetaMemoryTool20250818DeleteCommand],
// [BetaMemoryTool20250818RenameCommand].
//
// Use the [BetaMemoryTool20250818CommandUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaMemoryTool20250818CommandUnion struct {
	// Any of "view", "create", "str_replace", "insert", "delete", "rename".
	Command string `json:"command"`
	Path    string `json:"path"`
	// This field is from variant [BetaMemoryTool20250818ViewCommand].
	ViewRange []int64 `json:"view_range"`
	// This field is from variant [BetaMemoryTool20250818CreateCommand].
	FileText string `json:"file_text"`
	// This field is from variant [BetaMemoryTool20250818StrReplaceCommand].
	NewStr string `json:"new_str"`
	// This field is from variant [BetaMemoryTool20250818StrReplaceCommand].
	OldStr string `json:"old_str"`
	// This field is from variant [BetaMemoryTool20250818InsertCommand].
	InsertLine int64 `json:"insert_line"`
	// This field is from variant [BetaMemoryTool20250818InsertCommand].
	InsertText string `json:"insert_text"`
	// This field is from variant [BetaMemoryTool20250818RenameCommand].
	NewPath string `json:"new_path"`
	// This field is from variant [BetaMemoryTool20250818RenameCommand].
	OldPath string `json:"old_path"`
	JSON    struct {
		Command    respjson.Field
		Path       respjson.Field
		ViewRange  respjson.Field
		FileText   respjson.Field
		NewStr     respjson.Field
		OldStr     respjson.Field
		InsertLine respjson.Field
		InsertText respjson.Field
		NewPath    respjson.Field
		OldPath    respjson.Field
		raw        string
	} `json:"-"`
}

type BetaMemoryTool20250818CreateCommand struct {
	// Command type identifier
	Command constant.Create `json:"command" default:"create"`
	// Content to write to the file
	FileText string `json:"file_text" api:"required"`
	// Path where the file should be created
	Path string `json:"path" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Command     respjson.Field
		FileText    respjson.Field
		Path        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaMemoryTool20250818DeleteCommand struct {
	// Command type identifier
	Command constant.Delete `json:"command" default:"delete"`
	// Path to the file or directory to delete
	Path string `json:"path" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Command     respjson.Field
		Path        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaMemoryTool20250818InsertCommand struct {
	// Command type identifier
	Command constant.Insert `json:"command" default:"insert"`
	// Line number where text should be inserted
	InsertLine int64 `json:"insert_line" api:"required"`
	// Text to insert at the specified line
	InsertText string `json:"insert_text" api:"required"`
	// Path to the file where text should be inserted
	Path string `json:"path" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Command     respjson.Field
		InsertLine  respjson.Field
		InsertText  respjson.Field
		Path        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaMemoryTool20250818RenameCommand struct {
	// Command type identifier
	Command constant.Rename `json:"command" default:"rename"`
	// New path for the file or directory
	NewPath string `json:"new_path" api:"required"`
	// Current path of the file or directory
	OldPath string `json:"old_path" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Command     respjson.Field
		NewPath     respjson.Field
		OldPath     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaMemoryTool20250818StrReplaceCommand struct {
	// Command type identifier
	Command constant.StrReplace `json:"command" default:"str_replace"`
	// Text to replace with
	NewStr string `json:"new_str" api:"required"`
	// Text to search for and replace
	OldStr string `json:"old_str" api:"required"`
	// Path to the file where text should be replaced
	Path string `json:"path" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Command     respjson.Field
		NewStr      respjson.Field
		OldStr      respjson.Field
		Path        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaMemoryTool20250818ViewCommand struct {
	// Command type identifier
	Command constant.View `json:"command" default:"view"`
	// Path to directory or file to view
	Path string `json:"path" api:"required"`
	// Optional line range for viewing specific lines
	ViewRange []int64 `json:"view_range"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Command     respjson.Field
		Path        respjson.Field
		ViewRange   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaMessage struct {
	// Unique object identifier.
	//
	// The format and length of IDs may change over time.
	ID string `json:"id" api:"required"`
	// Information about the container used in this request.
	//
	// This will be non-null if a container tool (e.g. code execution) was used.
	Container BetaContainer `json:"container" api:"required"`
	// Content generated by the model.
	//
	// This is an array of content blocks, each of which has a `type` that determines
	// its shape.
	//
	// Example:
	//
	// ```json
	// [{ "type": "text", "text": "Hi, I'm Claude." }]
	// ```
	//
	// If the request input `messages` ended with an `assistant` turn, then the
	// response `content` will continue directly from that last turn. You can use this
	// to constrain the model's output.
	//
	// For example, if the input `messages` were:
	//
	// ```json
	// [
	//   {
	//     "role": "user",
	//     "content": "What's the Greek name for Sun? (A) Sol (B) Helios (C) Sun"
	//   },
	//   { "role": "assistant", "content": "The best answer is (" }
	// ]
	// ```
	//
	// Then the response `content` might be:
	//
	// ```json
	// [{ "type": "text", "text": "B)" }]
	// ```
	Content []BetaContentBlockUnion `json:"content" api:"required"`
	// Context management response.
	//
	// Information about context management strategies applied during the request.
	ContextManagement BetaContextManagementResponse `json:"context_management" api:"required"`
	// Request-level diagnostics. `null` when the request did not supply `diagnostics`,
	// or when it did and no prompt-cache divergence was detected.
	Diagnostics BetaDiagnostics `json:"diagnostics" api:"required"`
	// The model that will complete your prompt.
	//
	// See [models](https://docs.anthropic.com/en/docs/models-overview) for additional
	// details and options.
	Model Model `json:"model" api:"required"`
	// Conversational role of the generated message.
	//
	// This will always be `"assistant"`.
	Role constant.Assistant `json:"role" default:"assistant"`
	// Structured information about why model output stopped.
	//
	// This is `null` when the `stop_reason` has no additional detail to report.
	StopDetails BetaStopDetailsUnion `json:"stop_details" api:"required"`
	// The reason the response stopped.
	//
	// Possible values:
	//
	//   - `"end_turn"`: The model reached a natural stopping point.
	//   - `"max_tokens"`: The response reached your `max_tokens` limit or the model's
	//     maximum.
	//   - `"stop_sequence"`: The model generated one of your `stop_sequences`.
	//   - `"tool_use"`: The model called one or more tools.
	//   - `"pause_turn"`: The API paused a long-running turn. To continue, send the
	//     response back as-is in another request.
	//   - `"refusal"`: Streaming classifiers intervened to handle a possible policy
	//     violation.
	//   - `"model_context_window_exceeded"`: The model reached its context window limit.
	//   - `"schema_enforcement_failed"`: The model's output didn't match the schema of
	//     your output format or strict tool. Discard the response, and don't run its
	//     tool calls.
	//
	// This value is null only in the `message_start` event of a streaming response.
	//
	// Any of "end_turn", "max_tokens", "stop_sequence", "tool_use", "pause_turn",
	// "server_timeout", "compaction", "refusal", "model_context_window_exceeded",
	// "schema_enforcement_failed".
	StopReason BetaStopReason `json:"stop_reason" api:"required"`
	// Which custom stop sequence was generated, if any.
	//
	// This value will be a non-null string if one of your custom stop sequences was
	// generated.
	StopSequence string `json:"stop_sequence" api:"required"`
	// Object type.
	//
	// For Messages, this is always `"message"`.
	Type constant.Message `json:"type" default:"message"`
	// Billing and rate-limit usage.
	//
	// Anthropic's API bills and rate-limits by token counts, as tokens represent the
	// underlying cost to our systems.
	//
	// Under the hood, the API transforms requests into a format suitable for the
	// model. The model's output then goes through a parsing stage before becoming an
	// API response. As a result, the token counts in `usage` will not match one-to-one
	// with the exact visible content of an API request or response.
	//
	// For example, `output_tokens` will be non-zero, even for an empty string response
	// from Claude.
	//
	// Total input tokens in a request is the summation of `input_tokens`,
	// `cache_creation_input_tokens`, and `cache_read_input_tokens`.
	Usage BetaUsage `json:"usage" api:"required"`
	// The block that was left out of `content` because the response stopped before the
	// block finished. `[]` when no block was left out or the block is not shown, and
	// in `message_start`: a streaming client builds the list from the block that
	// closes with `incomplete: true`. Do not send an item back in a request.
	IncompleteContent []BetaIncompleteContentBlockUnion `json:"incomplete_content"`
	// Changes the API made to the request's input before showing it to the model, and
	// blocks that failed a binding check but were left unchanged: one entry per block,
	// in request order. Two entry types today. `thinking_dropped` — a `thinking`,
	// `redacted_thinking` or `connector_text` block from the request's `messages` that
	// was removed from the prompt instead of being shown to the model because it
	// failed a binding check. `thinking_mismatch_allowed` — a `thinking` or
	// `redacted_thinking` block that failed the conversation check (the conversation
	// before it differs from the one it was created in, or it carries no record of one
	// on a model that requires it) and was shown to the model all the same, because
	// that check is not enforced for this request. More entry types may be added over
	// time; ignore types you do not recognize.
	//
	// Requires `anthropic-beta: thinking-binding-controls-2026-08-01`. Present on
	// every such response from a model that supports extended thinking, as `[]` when
	// there is no entry to report; without the beta, blocks are removed or left in
	// place all the same but nothing is reported. Removed blocks contribute nothing to
	// `usage.input_tokens`; blocks left in place count as sent. When streaming, the
	// array is final in `message_start`; the final `message_delta` event carries it
	// only when a server-side model fallback happened mid-stream, in which case it
	// holds the serving model's entries and replaces the one in `message_start`.
	InputTransformations []BetaInputTransformationUnion `json:"input_transformations" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                   respjson.Field
		Container            respjson.Field
		Content              respjson.Field
		ContextManagement    respjson.Field
		Diagnostics          respjson.Field
		Model                respjson.Field
		Role                 respjson.Field
		StopDetails          respjson.Field
		StopReason           respjson.Field
		StopSequence         respjson.Field
		Type                 respjson.Field
		Usage                respjson.Field
		IncompleteContent    respjson.Field
		InputTransformations respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
	// deltas has the streamed text behind the fields of Content. It is no part of the wire JSON.
	deltas deltaBuffers
}

type BetaMessageDeltaUsage struct {
	// The cumulative number of input tokens used to create the cache entry.
	CacheCreationInputTokens int64 `json:"cache_creation_input_tokens" api:"required"`
	// The cumulative number of input tokens read from the cache.
	CacheReadInputTokens int64 `json:"cache_read_input_tokens" api:"required"`
	// Outcome of the `fallback_credit_token` presented on this request.
	//
	// Present on every response to a non-batch request that carried a
	// `fallback_credit_token`, in either redemption mode; absent otherwise (batch
	// items accept and ignore the token and carry no outcome object).
	FallbackCredit BetaFallbackCreditUsage `json:"fallback_credit" api:"required"`
	// The cumulative number of input tokens which were used.
	InputTokens int64 `json:"input_tokens" api:"required"`
	// Per-iteration token usage breakdown.
	//
	// Each entry represents one sampling iteration, with its own input/output token
	// counts and cache statistics, discriminated by `type`. For `message` entries
	// (model sampling iterations, such as the turns of a server-side tool use loop),
	// this allows you to:
	//
	//   - Calculate the context window size from the last `message` entry
	//   - Understand token accumulation across server-side tool use loops
	//
	// A `compaction` entry reports the token usage of the compaction operation itself
	// — the server-side request that summarizes the context being closed — NOT the
	// size of the context that was compacted away, and its token counts can be much
	// smaller than that closed context (for example, a compaction that closes a
	// ~200k-token context can report only a few thousand tokens). Do not derive the
	// context window size from a `compaction` entry, even when it is the last entry. A
	// `compaction` entry's tokens are not included in the top-level `usage` fields.
	// When an input-token trigger is in effect (the default — 150,000 tokens unless
	// configured otherwise), each `compaction` entry closes a context that had reached
	// at least that threshold, though the context can exceed it by the final
	// iteration's output and tool results.
	Iterations BetaIterationsUsage `json:"iterations" api:"required"`
	// The cumulative number of output tokens which were used.
	OutputTokens int64 `json:"output_tokens" api:"required"`
	// Breakdown of output tokens by category.
	//
	// `output_tokens` remains the inclusive, authoritative total used for billing.
	// This object provides a read-only decomposition for observability — for example,
	// how many of the billed output tokens were spent on internal reasoning that may
	// have been summarized before being returned to you.
	OutputTokensDetails BetaOutputTokensDetails `json:"output_tokens_details" api:"required"`
	// The number of server tool requests.
	ServerToolUse BetaServerToolUsage `json:"server_tool_use" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CacheCreationInputTokens respjson.Field
		CacheReadInputTokens     respjson.Field
		FallbackCredit           respjson.Field
		InputTokens              respjson.Field
		Iterations               respjson.Field
		OutputTokens             respjson.Field
		OutputTokensDetails      respjson.Field
		ServerToolUse            respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Token usage for a sampling iteration.
type BetaMessageIterationUsage struct {
	// Breakdown of cached tokens by TTL
	CacheCreation BetaCacheCreation `json:"cache_creation" api:"required"`
	// The number of input tokens used to create the cache entry.
	CacheCreationInputTokens int64 `json:"cache_creation_input_tokens" api:"required"`
	// The number of input tokens read from the cache.
	CacheReadInputTokens int64 `json:"cache_read_input_tokens" api:"required"`
	// The number of input tokens which were used.
	InputTokens int64 `json:"input_tokens" api:"required"`
	// The model that will complete your prompt.
	//
	// See [models](https://docs.anthropic.com/en/docs/models-overview) for additional
	// details and options.
	Model Model `json:"model" api:"required"`
	// The number of output tokens which were used.
	OutputTokens int64 `json:"output_tokens" api:"required"`
	// Usage for a sampling iteration
	Type constant.Message `json:"type" default:"message"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CacheCreation            respjson.Field
		CacheCreationInputTokens respjson.Field
		CacheReadInputTokens     respjson.Field
		InputTokens              respjson.Field
		Model                    respjson.Field
		OutputTokens             respjson.Field
		Type                     respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaMessageParam struct {
	OfUser      *BetaUserMessageParam      `json:",omitzero,inline" variant:"user"`
	OfAssistant *BetaAssistantMessageParam `json:",omitzero,inline" variant:"assistant"`
	OfSystem    *BetaSystemMessageParam    `json:",omitzero,inline" variant:"system"`
	paramUnion  `discriminator:"role"`
}

func NewBetaUserMessage(blocks ...BetaContentBlockParamUnion) BetaMessageParam {
	return BetaMessageParam{OfUser: &BetaUserMessageParam{
		Content: blocks,
	}}
}

// NewBetaSystemMessage builds a role:"system" message carrying a per-message
// output config. With no blocks, `content` is sent as an empty array.
func NewBetaSystemMessage(outputConfig BetaSystemMessageOutputConfigParam, blocks ...BetaSystemMessageParamContentUnion) BetaMessageParam {
	if blocks == nil {
		blocks = []BetaSystemMessageParamContentUnion{}
	}
	return BetaMessageParam{OfSystem: &BetaSystemMessageParam{
		Content:      blocks,
		OutputConfig: outputConfig,
	}}
}

func BetaMessageThreadParamOfContinue(previousMessageID string) BetaMessageThreadParamUnion {
	var continue_ BetaThreadContinueParams
	continue_.PreviousMessageID = previousMessageID
	return BetaMessageThreadParamUnion{OfContinue: &continue_}
}

// Server-held conversation state (a Thread). `{"type": "create"}` asks the server
// to hold this conversation's state under the response's `id`;
// `{"type": "continue", "previous_message_id": ...}` resumes from a previous
// response so only the new turn's messages are sent. The response shape is
// unchanged.
//
// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaMessageThreadParamUnion struct {
	OfCreate   *BetaThreadCreateParams   `json:",omitzero,inline" variant:"create"`
	OfContinue *BetaThreadContinueParams `json:",omitzero,inline" variant:"continue"`
	paramUnion `discriminator:"type"`
}

type BetaMessageTokensCount struct {
	// Information about context management applied to the message.
	ContextManagement BetaCountTokensContextManagementResponse `json:"context_management" api:"required"`
	// The total number of tokens across the provided list of messages, system prompt,
	// and tools.
	InputTokens int64 `json:"input_tokens" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ContextManagement respjson.Field
		InputTokens       respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

type BetaMetadataParam struct {
	// An external identifier for the user who is associated with the request.
	//
	// This should be a uuid, hash value, or other opaque identifier. Anthropic may use
	// this id to help detect abuse. Do not include any identifying information such as
	// name, email address, or phone number.
	UserID param.Opt[string] `json:"user_id,omitzero"`
	paramObj
}

// The turn filled the model's context window.
type BetaModelContextWindowExceededStopDetails struct {
	Type constant.ModelContextWindowExceeded `json:"type" default:"model_context_window_exceeded"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaOutputConfigParam struct {
	// How much effort the model should put into its response. Higher effort levels may
	// result in more thorough analysis but take longer.
	//
	// Valid values are `low`, `medium`, `high`, `xhigh`, or `max`.
	//
	// Any of "low", "medium", "high", "xhigh", "max".
	Effort BetaOutputConfigEffort `json:"effort,omitzero"`
	// A schema to specify Claude's output format in responses. See
	// [structured outputs](https://platform.claude.com/docs/en/build-with-claude/structured-outputs)
	Format BetaJSONOutputFormatParam `json:"format,omitzero"`
	// Configuration for token budget tracking across contexts.
	TaskBudget BetaTokenTaskBudgetParam `json:"task_budget,omitzero"`
	paramObj
}

// How much effort the model should put into its response. Higher effort levels may
// result in more thorough analysis but take longer.
//
// Valid values are `low`, `medium`, `high`, `xhigh`, or `max`.
type BetaOutputConfigEffort string

const (
	BetaOutputConfigEffortLow    BetaOutputConfigEffort = "low"
	BetaOutputConfigEffortMedium BetaOutputConfigEffort = "medium"
	BetaOutputConfigEffortHigh   BetaOutputConfigEffort = "high"
	BetaOutputConfigEffortXhigh  BetaOutputConfigEffort = "xhigh"
	BetaOutputConfigEffortMax    BetaOutputConfigEffort = "max"
)

type BetaOutputTokensDetails struct {
	// Number of output tokens the model generated as internal reasoning, including the
	// thinking-block delimiter tokens.
	//
	// Reflects the raw reasoning the model produced, not the (possibly shorter)
	// summarized thinking text returned in the response body. It may differ from the
	// model's exact generation count by a small number of tokens. Always ≤
	// `output_tokens`; `output_tokens - thinking_tokens` approximates the
	// non-reasoning output.
	ThinkingTokens int64 `json:"thinking_tokens" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ThinkingTokens respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// The server paused the turn. The caller continues it by sending the request again
// with the response's content at the end of `messages` in an `assistant` message.
// That request also sends the token, or disables `resumption`.
type BetaPauseStopDetails struct {
	// Whether this stop has a token.
	Resumption BetaStopDetailsResumptionUnion `json:"resumption" api:"required"`
	Type       constant.PauseTurn             `json:"type" default:"pause_turn"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Resumption  respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaPlainTextSource struct {
	Data      string             `json:"data" api:"required"`
	MediaType constant.TextPlain `json:"media_type" default:"text/plain"`
	Type      constant.Text      `json:"type" default:"text"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		MediaType   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The properties Data, MediaType, Type are required.
type BetaPlainTextSourceParam struct {
	Data string `json:"data" api:"required"`
	// This field can be elided, and will marshal its zero value as "text/plain".
	MediaType constant.TextPlain `json:"media_type" default:"text/plain"`
	// This field can be elided, and will marshal its zero value as "text".
	Type constant.Text `json:"type" default:"text"`
	paramObj
}

// BetaRawContentBlockDeltaUnion contains all possible properties and values from
// [BetaTextDelta], [BetaInputJSONDelta], [BetaCitationsDelta],
// [BetaThinkingDelta], [BetaSignatureDelta], [BetaCompactionContentBlockDelta].
//
// Use the [BetaRawContentBlockDeltaUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaRawContentBlockDeltaUnion struct {
	// This field is from variant [BetaTextDelta].
	Text string `json:"text"`
	// Any of "text_delta", "input_json_delta", "citations_delta", "thinking_delta",
	// "signature_delta", "compaction_delta".
	Type string `json:"type"`
	// This field is from variant [BetaInputJSONDelta].
	PartialJSON string `json:"partial_json"`
	// This field is from variant [BetaCitationsDelta].
	Citation BetaCitationsDeltaCitationUnion `json:"citation"`
	// This field is from variant [BetaThinkingDelta].
	EstimatedTokens int64 `json:"estimated_tokens"`
	// This field is from variant [BetaThinkingDelta].
	Thinking string `json:"thinking"`
	// This field is from variant [BetaSignatureDelta].
	Signature string `json:"signature"`
	// This field is from variant [BetaCompactionContentBlockDelta].
	Content string `json:"content"`
	// This field is from variant [BetaCompactionContentBlockDelta].
	EncryptedContent string `json:"encrypted_content"`
	JSON             struct {
		Text             respjson.Field
		Type             respjson.Field
		PartialJSON      respjson.Field
		Citation         respjson.Field
		EstimatedTokens  respjson.Field
		Thinking         respjson.Field
		Signature        respjson.Field
		Content          respjson.Field
		EncryptedContent respjson.Field
		raw              string
	} `json:"-"`
}

type BetaRawContentBlockDeltaEvent struct {
	Delta BetaRawContentBlockDeltaUnion `json:"delta" api:"required"`
	Index int64                         `json:"index" api:"required"`
	Type  constant.ContentBlockDelta    `json:"type" default:"content_block_delta"`
	// `true` when the response that returned the token already showed this output.
	Replayed bool `json:"replayed"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Delta       respjson.Field
		Index       respjson.Field
		Type        respjson.Field
		Replayed    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaRawContentBlockStartEvent struct {
	ContentBlock BetaRawContentBlockStartEventContentBlockUnion `json:"content_block" api:"required"`
	Index        int64                                          `json:"index" api:"required"`
	Type         constant.ContentBlockStart                     `json:"type" default:"content_block_start"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ContentBlock respjson.Field
		Index        respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// BetaRawContentBlockStartEventContentBlockUnion contains all possible properties
// and values from [BetaTextBlock], [BetaThinkingBlock],
// [BetaRedactedThinkingBlock], [BetaToolUseBlock], [BetaServerToolUseBlock],
// [BetaWebSearchToolResultBlock], [BetaWebFetchToolResultBlock],
// [BetaAdvisorToolResultBlock], [BetaCodeExecutionToolResultBlock],
// [BetaBashCodeExecutionToolResultBlock],
// [BetaTextEditorCodeExecutionToolResultBlock], [BetaToolSearchToolResultBlock],
// [BetaMCPToolUseBlock], [BetaMCPToolResultBlock], [BetaContainerUploadBlock],
// [BetaCompactionBlock], [BetaFallbackBlock], [BetaMCPToolListingBlock].
//
// Use the [BetaRawContentBlockStartEventContentBlockUnion.AsAny] method to switch
// on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaRawContentBlockStartEventContentBlockUnion struct {
	// This field is from variant [BetaTextBlock].
	Citations []BetaTextCitationUnion `json:"citations"`
	// This field is from variant [BetaTextBlock].
	Text string `json:"text"`
	// Any of "text", "thinking", "redacted_thinking", "tool_use", "server_tool_use",
	// "web_search_tool_result", "web_fetch_tool_result", "advisor_tool_result",
	// "code_execution_tool_result", "bash_code_execution_tool_result",
	// "text_editor_code_execution_tool_result", "tool_search_tool_result",
	// "mcp_tool_use", "mcp_tool_result", "container_upload", "compaction", "fallback",
	// "mcp_tool_listing".
	Type      string `json:"type"`
	Signature string `json:"signature"`
	// This field is from variant [BetaThinkingBlock].
	Thinking string `json:"thinking"`
	// This field is from variant [BetaRedactedThinkingBlock].
	Data  string `json:"data"`
	ID    string `json:"id"`
	Input any    `json:"input"`
	Name  string `json:"name"`
	// This field is a union of [BetaToolUseBlockCallerUnion],
	// [BetaServerToolUseBlockCallerUnion], [BetaWebSearchToolResultBlockCallerUnion],
	// [BetaWebFetchToolResultBlockCallerUnion]
	Caller BetaRawContentBlockStartEventContentBlockUnionCaller `json:"caller"`
	// This field is from variant [BetaToolUseBlock].
	ToolsetName string `json:"toolset_name"`
	// This field is a union of [BetaWebSearchToolResultBlockContentUnion],
	// [BetaWebFetchToolResultBlockContentUnion],
	// [BetaAdvisorToolResultBlockContentUnion],
	// [BetaCodeExecutionToolResultBlockContentUnion],
	// [BetaBashCodeExecutionToolResultBlockContentUnion],
	// [BetaTextEditorCodeExecutionToolResultBlockContentUnion],
	// [BetaToolSearchToolResultBlockContentUnion],
	// [BetaMCPToolResultBlockContentUnion], [string]
	Content   BetaRawContentBlockStartEventContentBlockUnionContent `json:"content"`
	ToolUseID string                                                `json:"tool_use_id"`
	// This field is from variant [BetaMCPToolUseBlock].
	ServerName string `json:"server_name"`
	// This field is from variant [BetaMCPToolResultBlock].
	IsError bool `json:"is_error"`
	// This field is from variant [BetaContainerUploadBlock].
	FileID string `json:"file_id"`
	// This field is from variant [BetaCompactionBlock].
	EncryptedContent string `json:"encrypted_content"`
	// This field is from variant [BetaCompactionBlock].
	ToolChanges []BetaCompactionBlockToolChangeUnion `json:"tool_changes"`
	// This field is from variant [BetaFallbackBlock].
	From BetaFallbackInfo `json:"from"`
	// This field is from variant [BetaFallbackBlock].
	To BetaFallbackInfo `json:"to"`
	// This field is from variant [BetaFallbackBlock].
	Trigger BetaFallbackRefusalTrigger `json:"trigger"`
	// This field is from variant [BetaMCPToolListingBlock].
	MCPServerName string `json:"mcp_server_name"`
	// This field is from variant [BetaMCPToolListingBlock].
	Tools []BetaMCPTool `json:"tools"`
	JSON  struct {
		Citations        respjson.Field
		Text             respjson.Field
		Type             respjson.Field
		Signature        respjson.Field
		Thinking         respjson.Field
		Data             respjson.Field
		ID               respjson.Field
		Input            respjson.Field
		Name             respjson.Field
		Caller           respjson.Field
		ToolsetName      respjson.Field
		Content          respjson.Field
		ToolUseID        respjson.Field
		ServerName       respjson.Field
		IsError          respjson.Field
		FileID           respjson.Field
		EncryptedContent respjson.Field
		ToolChanges      respjson.Field
		From             respjson.Field
		To               respjson.Field
		Trigger          respjson.Field
		MCPServerName    respjson.Field
		Tools            respjson.Field
		raw              string
	} `json:"-"`
}

// BetaRawContentBlockStartEventContentBlockUnionCaller is an implicit subunion of
// [BetaRawContentBlockStartEventContentBlockUnion].
// BetaRawContentBlockStartEventContentBlockUnionCaller provides convenient access
// to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaRawContentBlockStartEventContentBlockUnion].
type BetaRawContentBlockStartEventContentBlockUnionCaller struct {
	Type   string `json:"type"`
	ToolID string `json:"tool_id"`
	JSON   struct {
		Type   respjson.Field
		ToolID respjson.Field
		raw    string
	} `json:"-"`
}

// BetaRawContentBlockStartEventContentBlockUnionContent is an implicit subunion of
// [BetaRawContentBlockStartEventContentBlockUnion].
// BetaRawContentBlockStartEventContentBlockUnionContent provides convenient access
// to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaRawContentBlockStartEventContentBlockUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfBetaWebSearchResultBlockArray OfString
// OfBetaMCPToolResultBlockContent]
type BetaRawContentBlockStartEventContentBlockUnionContent struct {
	// This field will be present if the value is a [[]BetaWebSearchResultBlock]
	// instead of an object.
	OfBetaWebSearchResultBlockArray []BetaWebSearchResultBlock `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [[]BetaMCPToolResultContentUnion]
	// instead of an object.
	OfBetaMCPToolResultBlockContent []BetaMCPToolResultContentUnion `json:",inline"`
	ErrorCode                       string                          `json:"error_code"`
	Type                            string                          `json:"type"`
	// This field is a union of [BetaDocumentBlock], [[]BetaCodeExecutionOutputBlock],
	// [[]BetaCodeExecutionOutputBlock], [[]BetaBashCodeExecutionOutputBlock], [string]
	Content BetaRawContentBlockStartEventContentBlockUnionContentContent `json:"content"`
	// This field is from variant [BetaWebFetchToolResultBlockContentUnion].
	RetrievedAt string `json:"retrieved_at"`
	// This field is from variant [BetaWebFetchToolResultBlockContentUnion].
	URL        string `json:"url"`
	StopReason string `json:"stop_reason"`
	// This field is from variant [BetaAdvisorToolResultBlockContentUnion].
	Text string `json:"text"`
	// This field is from variant [BetaAdvisorToolResultBlockContentUnion].
	EncryptedContent string `json:"encrypted_content"`
	ReturnCode       int64  `json:"return_code"`
	Stderr           string `json:"stderr"`
	Stdout           string `json:"stdout"`
	// This field is from variant [BetaCodeExecutionToolResultBlockContentUnion].
	EncryptedStdout string `json:"encrypted_stdout"`
	ErrorMessage    string `json:"error_message"`
	// This field is from variant
	// [BetaTextEditorCodeExecutionToolResultBlockContentUnion].
	FileType BetaTextEditorCodeExecutionViewResultBlockFileType `json:"file_type"`
	// This field is from variant
	// [BetaTextEditorCodeExecutionToolResultBlockContentUnion].
	NumLines int64 `json:"num_lines"`
	// This field is from variant
	// [BetaTextEditorCodeExecutionToolResultBlockContentUnion].
	StartLine int64 `json:"start_line"`
	// This field is from variant
	// [BetaTextEditorCodeExecutionToolResultBlockContentUnion].
	TotalLines int64 `json:"total_lines"`
	// This field is from variant
	// [BetaTextEditorCodeExecutionToolResultBlockContentUnion].
	IsFileUpdate bool `json:"is_file_update"`
	// This field is from variant
	// [BetaTextEditorCodeExecutionToolResultBlockContentUnion].
	Lines []string `json:"lines"`
	// This field is from variant
	// [BetaTextEditorCodeExecutionToolResultBlockContentUnion].
	NewLines int64 `json:"new_lines"`
	// This field is from variant
	// [BetaTextEditorCodeExecutionToolResultBlockContentUnion].
	NewStart int64 `json:"new_start"`
	// This field is from variant
	// [BetaTextEditorCodeExecutionToolResultBlockContentUnion].
	OldLines int64 `json:"old_lines"`
	// This field is from variant
	// [BetaTextEditorCodeExecutionToolResultBlockContentUnion].
	OldStart int64 `json:"old_start"`
	// This field is from variant [BetaToolSearchToolResultBlockContentUnion].
	ToolReferences []BetaToolReferenceBlock `json:"tool_references"`
	JSON           struct {
		OfBetaWebSearchResultBlockArray respjson.Field
		OfString                        respjson.Field
		OfBetaMCPToolResultBlockContent respjson.Field
		ErrorCode                       respjson.Field
		Type                            respjson.Field
		Content                         respjson.Field
		RetrievedAt                     respjson.Field
		URL                             respjson.Field
		StopReason                      respjson.Field
		Text                            respjson.Field
		EncryptedContent                respjson.Field
		ReturnCode                      respjson.Field
		Stderr                          respjson.Field
		Stdout                          respjson.Field
		EncryptedStdout                 respjson.Field
		ErrorMessage                    respjson.Field
		FileType                        respjson.Field
		NumLines                        respjson.Field
		StartLine                       respjson.Field
		TotalLines                      respjson.Field
		IsFileUpdate                    respjson.Field
		Lines                           respjson.Field
		NewLines                        respjson.Field
		NewStart                        respjson.Field
		OldLines                        respjson.Field
		OldStart                        respjson.Field
		ToolReferences                  respjson.Field
		raw                             string
	} `json:"-"`
}

// BetaRawContentBlockStartEventContentBlockUnionContentContent is an implicit
// subunion of [BetaRawContentBlockStartEventContentBlockUnion].
// BetaRawContentBlockStartEventContentBlockUnionContentContent provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaRawContentBlockStartEventContentBlockUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfContent OfString]
type BetaRawContentBlockStartEventContentBlockUnionContentContent struct {
	// This field will be present if the value is a [[]BetaCodeExecutionOutputBlock]
	// instead of an object.
	OfContent []BetaCodeExecutionOutputBlock `json:",inline"`
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field is from variant [BetaDocumentBlock].
	Citations BetaCitationConfig `json:"citations"`
	// This field is from variant [BetaDocumentBlock].
	Source BetaDocumentBlockSourceUnion `json:"source"`
	// This field is from variant [BetaDocumentBlock].
	Title string `json:"title"`
	// This field is from variant [BetaDocumentBlock].
	Type constant.Document `json:"type"`
	JSON struct {
		OfContent respjson.Field
		OfString  respjson.Field
		Citations respjson.Field
		Source    respjson.Field
		Title     respjson.Field
		Type      respjson.Field
		raw       string
	} `json:"-"`
}

type BetaRawContentBlockStopEvent struct {
	Index int64                     `json:"index" api:"required"`
	Type  constant.ContentBlockStop `json:"type" default:"content_block_stop"`
	// `true` when the block is left out of `content`, because the response stopped or
	// a fallback model took over before the block was complete. A `fallback` block
	// that follows has the same `index`. Do not run an incomplete `tool_use` block, or
	// parse the input of an incomplete `tool_use`, `server_tool_use` or `mcp_tool_use`
	// block. `false` when the block is in `content`.
	Incomplete bool `json:"incomplete"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Index       respjson.Field
		Type        respjson.Field
		Incomplete  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaRawMessageDeltaEvent struct {
	// Information about context management strategies applied during the request
	ContextManagement BetaContextManagementResponse `json:"context_management" api:"required"`
	Delta             BetaRawMessageDeltaEventDelta `json:"delta" api:"required"`
	Type              constant.MessageDelta         `json:"type" default:"message_delta"`
	// Billing and rate-limit usage.
	//
	// Anthropic's API bills and rate-limits by token counts, as tokens represent the
	// underlying cost to our systems.
	//
	// Under the hood, the API transforms requests into a format suitable for the
	// model. The model's output then goes through a parsing stage before becoming an
	// API response. As a result, the token counts in `usage` will not match one-to-one
	// with the exact visible content of an API request or response.
	//
	// For example, `output_tokens` will be non-zero, even for an empty string response
	// from Claude.
	//
	// Total input tokens in a request is the summation of `input_tokens`,
	// `cache_creation_input_tokens`, and `cache_read_input_tokens`.
	Usage BetaMessageDeltaUsage `json:"usage" api:"required"`
	// Changes the API made to the request's input before showing it to the model, and
	// blocks that failed a binding check but were left unchanged: one entry per block,
	// in request order. Two entry types today. `thinking_dropped` — a `thinking`,
	// `redacted_thinking` or `connector_text` block from the request's `messages` that
	// was removed from the prompt instead of being shown to the model because it
	// failed a binding check. `thinking_mismatch_allowed` — a `thinking` or
	// `redacted_thinking` block that failed the conversation check (the conversation
	// before it differs from the one it was created in, or it carries no record of one
	// on a model that requires it) and was shown to the model all the same, because
	// that check is not enforced for this request. More entry types may be added over
	// time; ignore types you do not recognize.
	//
	// Requires `anthropic-beta: thinking-binding-controls-2026-08-01`. Present on
	// every such response from a model that supports extended thinking, as `[]` when
	// there is no entry to report; without the beta, blocks are removed or left in
	// place all the same but nothing is reported. Removed blocks contribute nothing to
	// `usage.input_tokens`; blocks left in place count as sent. When streaming, the
	// array is final in `message_start`; the final `message_delta` event carries it
	// only when a server-side model fallback happened mid-stream, in which case it
	// holds the serving model's entries and replaces the one in `message_start`.
	InputTransformations []BetaInputTransformationUnion `json:"input_transformations" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ContextManagement    respjson.Field
		Delta                respjson.Field
		Type                 respjson.Field
		Usage                respjson.Field
		InputTransformations respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

type BetaRawMessageDeltaEventDelta struct {
	// Information about the container used in this request.
	//
	// This will be non-null if a container tool (e.g. code execution) was used.
	Container BetaContainer `json:"container" api:"required"`
	// Structured information about why model output stopped.
	//
	// This is `null` when the `stop_reason` has no additional detail to report.
	StopDetails BetaStopDetailsUnion `json:"stop_details" api:"required"`
	// Any of "end_turn", "max_tokens", "stop_sequence", "tool_use", "pause_turn",
	// "server_timeout", "compaction", "refusal", "model_context_window_exceeded",
	// "schema_enforcement_failed".
	StopReason   BetaStopReason `json:"stop_reason" api:"required"`
	StopSequence string         `json:"stop_sequence" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Container    respjson.Field
		StopDetails  respjson.Field
		StopReason   respjson.Field
		StopSequence respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

type BetaRawMessageStartEvent struct {
	Message BetaMessage           `json:"message" api:"required"`
	Type    constant.MessageStart `json:"type" default:"message_start"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Message     respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaRawMessageStopEvent struct {
	Type constant.MessageStop `json:"type" default:"message_stop"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// BetaRawMessageStreamEventUnion contains all possible properties and values from
// [BetaRawMessageStartEvent], [BetaRawMessageDeltaEvent],
// [BetaRawMessageStopEvent], [BetaRawContentBlockStartEvent],
// [BetaRawContentBlockDeltaEvent], [BetaRawContentBlockStopEvent].
//
// Use the [BetaRawMessageStreamEventUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaRawMessageStreamEventUnion struct {
	// This field is from variant [BetaRawMessageStartEvent].
	Message BetaMessage `json:"message"`
	// Any of "message_start", "message_delta", "message_stop", "content_block_start",
	// "content_block_delta", "content_block_stop".
	Type string `json:"type"`
	// This field is from variant [BetaRawMessageDeltaEvent].
	ContextManagement BetaContextManagementResponse `json:"context_management"`
	// This field is a union of [BetaRawMessageDeltaEventDelta],
	// [BetaRawContentBlockDeltaUnion]
	Delta BetaRawMessageStreamEventUnionDelta `json:"delta"`
	// This field is from variant [BetaRawMessageDeltaEvent].
	Usage BetaMessageDeltaUsage `json:"usage"`
	// This field is from variant [BetaRawMessageDeltaEvent].
	InputTransformations []BetaInputTransformationUnion `json:"input_transformations"`
	// This field is from variant [BetaRawContentBlockStartEvent].
	ContentBlock BetaRawContentBlockStartEventContentBlockUnion `json:"content_block"`
	Index        int64                                          `json:"index"`
	// This field is from variant [BetaRawContentBlockDeltaEvent].
	Replayed bool `json:"replayed"`
	// This field is from variant [BetaRawContentBlockStopEvent].
	Incomplete bool `json:"incomplete"`
	JSON       struct {
		Message              respjson.Field
		Type                 respjson.Field
		ContextManagement    respjson.Field
		Delta                respjson.Field
		Usage                respjson.Field
		InputTransformations respjson.Field
		ContentBlock         respjson.Field
		Index                respjson.Field
		Replayed             respjson.Field
		Incomplete           respjson.Field
		raw                  string
	} `json:"-"`
}

// BetaRawMessageStreamEventUnionDelta is an implicit subunion of
// [BetaRawMessageStreamEventUnion]. BetaRawMessageStreamEventUnionDelta provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaRawMessageStreamEventUnion].
type BetaRawMessageStreamEventUnionDelta struct {
	// This field is from variant [BetaRawMessageDeltaEventDelta].
	Container BetaContainer `json:"container"`
	// This field is from variant [BetaRawMessageDeltaEventDelta].
	StopDetails BetaStopDetailsUnion `json:"stop_details"`
	// This field is from variant [BetaRawMessageDeltaEventDelta].
	StopReason BetaStopReason `json:"stop_reason"`
	// This field is from variant [BetaRawMessageDeltaEventDelta].
	StopSequence string `json:"stop_sequence"`
	// This field is from variant [BetaRawContentBlockDeltaUnion].
	Text string `json:"text"`
	Type string `json:"type"`
	// This field is from variant [BetaRawContentBlockDeltaUnion].
	PartialJSON string `json:"partial_json"`
	// This field is from variant [BetaRawContentBlockDeltaUnion].
	Citation BetaCitationsDeltaCitationUnion `json:"citation"`
	// This field is from variant [BetaRawContentBlockDeltaUnion].
	EstimatedTokens int64 `json:"estimated_tokens"`
	// This field is from variant [BetaRawContentBlockDeltaUnion].
	Thinking string `json:"thinking"`
	// This field is from variant [BetaRawContentBlockDeltaUnion].
	Signature string `json:"signature"`
	// This field is from variant [BetaRawContentBlockDeltaUnion].
	Content string `json:"content"`
	// This field is from variant [BetaRawContentBlockDeltaUnion].
	EncryptedContent string `json:"encrypted_content"`
	JSON             struct {
		Container        respjson.Field
		StopDetails      respjson.Field
		StopReason       respjson.Field
		StopSequence     respjson.Field
		Text             respjson.Field
		Type             respjson.Field
		PartialJSON      respjson.Field
		Citation         respjson.Field
		EstimatedTokens  respjson.Field
		Thinking         respjson.Field
		Signature        respjson.Field
		Content          respjson.Field
		EncryptedContent respjson.Field
		raw              string
	} `json:"-"`
}

type BetaRedactedThinkingBlock struct {
	// The contents of this redacted thinking block, returned when portions of the
	// model's thinking were safety-redacted. This field is opaque and encrypted, with
	// no readable content.
	//
	// Pass `redacted_thinking` blocks back to the API unchanged when continuing a
	// multi-turn conversation.
	//
	// See
	// [extended thinking](https://platform.claude.com/docs/en/build-with-claude/extended-thinking#redacted-thinking-blocks)
	// for details.
	Data string                    `json:"data" api:"required"`
	Type constant.RedactedThinking `json:"type" default:"redacted_thinking"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The properties Data, Type are required.
type BetaRedactedThinkingBlockParam struct {
	// The `data` value of this redacted thinking block, exactly as returned by the API
	// in a previous response. Opaque and encrypted; pass it back unchanged.
	Data string `json:"data" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "redacted_thinking".
	Type constant.RedactedThinking `json:"type" default:"redacted_thinking"`
	paramObj
}

// Structured information about a refusal.
type BetaRefusalStopDetails struct {
	// The policy category that triggered the refusal.
	//
	// `null` when the refusal doesn't map to a named category.
	//
	// Any of "cyber", "bio", "frontier_llm", "reasoning_extraction", "general_harms",
	// "cryptanalysis".
	Category BetaRefusalStopDetailsCategory `json:"category" api:"required"`
	// Human-readable explanation of the refusal.
	//
	// This text is not guaranteed to be stable. `null` when no explanation is
	// available for the category.
	Explanation string `json:"explanation" api:"required"`
	// Opaque code that refunds the cache-miss cost when retrying this refused request
	// on the fallback model. Pass it as `fallback_credit_token` on the retry request.
	// Expires 5 minutes after the refusal.
	//
	// The retry is sent either with the same request body (`system`, `messages`,
	// `tools`, and other render-shaping fields), or with the same body plus one
	// appended `assistant` message whose content is the partial text (with any
	// trailing whitespace stripped from the final text block) and paired server-tool
	// blocks from this refusal — which also authorizes that appended turn as an
	// assistant-prefill continuation on models that otherwise disallow prefill. A
	// token minted mid-server-tool-loop whose partial content was continuable may only
	// be redeemed the second way — if a same-body retry is rejected with a 400 saying
	// the token must be redeemed by continuing the partial response, retry the second
	// way instead. Either way: same workspace, same platform; a mismatch is a 400.
	// Resending a token for an already-warm prefix is permitted but yields no
	// additional credit.
	//
	// `null` when the refused model isn't eligible for a fallback credit.
	FallbackCreditToken string `json:"fallback_credit_token" api:"required"`
	// Whether the accompanying `fallback_credit_token` may be redeemed with the
	// appended-assistant retry form. Only set when `fallback_credit_token` is present.
	//
	// `true`: retry by resending the same request body plus one appended `assistant`
	// message whose content is this response's `content` with any trailing whitespace
	// stripped from the final text block and unpaired `tool_use` blocks omitted (the
	// same appended-turn shape described on `fallback_credit_token`), with the token
	// attached. `false`: retry by resending the original request body unchanged, with
	// the token attached — the appended-assistant form is not available for this
	// refusal (no continuable partial content, or the request uses `output_format` or
	// a `tool_choice` that forces tool use). One exception: when the request used
	// `output_format` or a forced `tool_choice` and the refusal arrived after server
	// tools (including MCP connector tools) had already executed, the token may not be
	// redeemable by either retry form; if the exact-body retry is then rejected with a
	// 400 saying the token must be redeemed by continuing the partial response,
	// discard the token and retry without it.
	//
	// Advisory: if an appended-assistant retry is rejected with a 400 despite `true`,
	// fall back to resending the original request body with the token.
	FallbackHasPrefillClaim bool `json:"fallback_has_prefill_claim" api:"required"`
	// The server's suggested retry target for this refusal. Populated when a fallback
	// attempt could not be made (the fallback model's rate limit was exhausted, or it
	// was overloaded); names the fallback model the caller can retry directly. Null
	// otherwise.
	RecommendedModel string `json:"recommended_model" api:"required"`
	// Whether another model can take over the turn with a token. `null` when the
	// request does not enable `resumption`. When it is set, `fallback_credit_token`
	// and `fallback_has_prefill_claim` are `null`.
	Resumption BetaRefusalStopDetailsResumptionUnion `json:"resumption" api:"required"`
	Type       constant.Refusal                      `json:"type" default:"refusal"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Category                respjson.Field
		Explanation             respjson.Field
		FallbackCreditToken     respjson.Field
		FallbackHasPrefillClaim respjson.Field
		RecommendedModel        respjson.Field
		Resumption              respjson.Field
		Type                    respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// The policy category that triggered the refusal.
//
// `null` when the refusal doesn't map to a named category.
type BetaRefusalStopDetailsCategory string

const (
	// The request could enable cyber harm, such as malware or exploit development.
	// Benign cybersecurity work can also trigger this category.
	BetaRefusalStopDetailsCategoryCyber BetaRefusalStopDetailsCategory = "cyber"
	// The request could enable biological harm, such as dangerous lab methods.
	// Beneficial life sciences work can also trigger this category.
	BetaRefusalStopDetailsCategoryBio BetaRefusalStopDetailsCategory = "bio"
	// The request may involve work that could speed up frontier AI development.
	// Adjacent AI research work can also trigger this category.
	BetaRefusalStopDetailsCategoryFrontierLLM BetaRefusalStopDetailsCategory = "frontier_llm"
	// The request asks the model to reproduce its internal reasoning in the response
	// text. To get reasoning in a structured form instead, use
	// [adaptive thinking](https://platform.claude.com/docs/en/build-with-claude/adaptive-thinking).
	BetaRefusalStopDetailsCategoryReasoningExtraction BetaRefusalStopDetailsCategory = "reasoning_extraction"
	// The request could be related to an area that was determined as harmful. Benign
	// work might sometimes trigger this category.
	BetaRefusalStopDetailsCategoryGeneralHarms BetaRefusalStopDetailsCategory = "general_harms"
	// The request could help with research aimed at breaking widely used cryptography
	// deployed in real-world systems, including legacy or deprecated schemes, or at
	// solving the math problems that this cryptography relies on. Benign math and
	// cybersecurity work can also trigger this category.
	BetaRefusalStopDetailsCategoryCryptanalysis BetaRefusalStopDetailsCategory = "cryptanalysis"
)

// BetaRefusalStopDetailsResumptionUnion contains all possible properties and
// values from [BetaResumptionAvailableOnOtherModel], [BetaResumptionUnavailable].
//
// Use the [BetaRefusalStopDetailsResumptionUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaRefusalStopDetailsResumptionUnion struct {
	// This field is from variant [BetaResumptionAvailableOnOtherModel].
	Token string `json:"token"`
	// Any of "available_on_other_model", "unavailable".
	Type string `json:"type"`
	JSON struct {
		Token respjson.Field
		Type  respjson.Field
		raw   string
	} `json:"-"`
}

// The properties Source, Type are required.
type BetaRequestDocumentBlockParam struct {
	Source  BetaRequestDocumentBlockSourceUnionParam `json:"source,omitzero" api:"required"`
	Context param.Opt[string]                        `json:"context,omitzero"`
	Title   param.Opt[string]                        `json:"title,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	Citations    BetaCitationsConfigParam       `json:"citations,omitzero"`
	// This field can be elided, and will marshal its zero value as "document".
	Type constant.Document `json:"type" default:"document"`
	paramObj
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaRequestDocumentBlockSourceUnionParam struct {
	OfBase64   *BetaBase64PDFSourceParam    `json:",omitzero,inline" variant:"base64"`
	OfText     *BetaPlainTextSourceParam    `json:",omitzero,inline" variant:"text"`
	OfContent  *BetaContentBlockSourceParam `json:",omitzero,inline" variant:"content"`
	OfURL      *BetaURLPDFSourceParam       `json:",omitzero,inline" variant:"url"`
	OfFile     *BetaFileDocumentSourceParam `json:",omitzero,inline" variant:"file"`
	paramUnion `discriminator:"type"`
}

type BetaRequestMCPServerToolConfigurationParam struct {
	Enabled      param.Opt[bool] `json:"enabled,omitzero"`
	AllowedTools []string        `json:"allowed_tools,omitzero"`
	paramObj
}

// The properties Name, Type, URL are required.
type BetaRequestMCPServerURLDefinitionParam struct {
	Name               string                                     `json:"name" api:"required"`
	URL                string                                     `json:"url" api:"required"`
	AuthorizationToken param.Opt[string]                          `json:"authorization_token,omitzero"`
	ToolConfiguration  BetaRequestMCPServerToolConfigurationParam `json:"tool_configuration,omitzero"`
	// This field can be elided, and will marshal its zero value as "url".
	Type constant.URL `json:"type" default:"url"`
	paramObj
}

// The properties ToolUseID, Type are required.
type BetaRequestMCPToolResultBlockParam struct {
	ToolUseID string          `json:"tool_use_id" api:"required"`
	IsError   param.Opt[bool] `json:"is_error,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam                 `json:"cache_control,omitzero"`
	Content      BetaRequestMCPToolResultBlockParamContentUnion `json:"content,omitzero"`
	// This field can be elided, and will marshal its zero value as "mcp_tool_result".
	Type constant.MCPToolResult `json:"type" default:"mcp_tool_result"`
	paramObj
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaRequestMCPToolResultBlockParamContentUnion struct {
	OfString                        param.Opt[string]                    `json:",omitzero,inline"`
	OfBetaMCPToolResultBlockContent []BetaMCPToolResultContentParamUnion `json:",omitzero,inline"`
	paramUnion
}

// Mid-conversation directive to make a tool available.
//
// `tool` is a reference to a tool (or MCP toolset) declared in the request's
// `tools`. Under the `inline-tools-2026-09-15` beta it may instead be a reference
// to a tool defined earlier in `messages`, or a `tool_definition` object that
// carries an inline tool definition in `definition` (the same object a `tools`
// entry holds). An `mcp_toolset` definition also requires `mcp-client-2026-09-15`
// or a later MCP beta. The tool is offered to the model from this point in the
// conversation onward.
//
// The properties Tool, Type are required.
type BetaRequestToolAdditionBlockParam struct {
	Tool BetaRequestToolAdditionBlockToolUnionParam `json:"tool,omitzero" api:"required"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// This field can be elided, and will marshal its zero value as "tool_addition".
	Type constant.ToolAddition `json:"type" default:"tool_addition"`
	paramObj
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaRequestToolAdditionBlockToolUnionParam struct {
	OfToolReference       *BetaToolChangeToolReferenceParam       `json:",omitzero,inline" variant:"tool_reference"`
	OfMCPToolReference    *BetaToolChangeMCPToolReferenceParam    `json:",omitzero,inline" variant:"mcp_tool_reference"`
	OfMCPToolsetReference *BetaToolChangeMCPToolsetReferenceParam `json:",omitzero,inline" variant:"mcp_toolset_reference"`
	OfToolDefinition      *BetaToolChangeToolDefinitionParam      `json:",omitzero,inline" variant:"tool_definition"`
	paramUnion            `discriminator:"type"`
}

// Mid-conversation directive to withdraw a tool.
//
// `tool` references a tool (or MCP toolset) by name: one declared in the request's
// `tools` or defined earlier in `messages`. It is no longer offered to the model
// from this point in the conversation onward.
//
// The properties Tool, Type are required.
type BetaRequestToolRemovalBlockParam struct {
	Tool BetaRequestToolRemovalBlockToolUnionParam `json:"tool,omitzero" api:"required"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// This field can be elided, and will marshal its zero value as "tool_removal".
	Type constant.ToolRemoval `json:"type" default:"tool_removal"`
	paramObj
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaRequestToolRemovalBlockToolUnionParam struct {
	OfToolReference       *BetaToolChangeToolReferenceParam       `json:",omitzero,inline" variant:"tool_reference"`
	OfMCPToolReference    *BetaToolChangeMCPToolReferenceParam    `json:",omitzero,inline" variant:"mcp_tool_reference"`
	OfMCPToolsetReference *BetaToolChangeMCPToolsetReferenceParam `json:",omitzero,inline" variant:"mcp_toolset_reference"`
	paramUnion            `discriminator:"type"`
}

// A custom tool definition, as sent.
type BetaResponseTool struct {
	// [JSON schema](https://json-schema.org/draft/2020-12) for this tool's input.
	//
	// This defines the shape of the `input` that your tool accepts and that the model
	// will produce.
	InputSchema BetaResponseToolInputSchema `json:"input_schema" api:"required"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name string `json:"name" api:"required"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading bool `json:"defer_loading"`
	// Description of what this tool does.
	//
	// Tool descriptions should be as detailed as possible. The more information that
	// the model has about what the tool is and how to use it, the better it will
	// perform. You can use natural language descriptions to reinforce important
	// aspects of the tool input JSON schema.
	Description string `json:"description"`
	// Enable eager input streaming for this tool. When true, tool input parameters
	// will be streamed incrementally as they are generated, and types will be inferred
	// on-the-fly rather than buffering the full JSON output. When false, streaming is
	// disabled for this tool even if the fine-grained-tool-streaming beta is active.
	// When null (default), uses the default behavior based on beta headers.
	EagerInputStreaming bool             `json:"eager_input_streaming" api:"nullable"`
	InputExamples       []map[string]any `json:"input_examples"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// Any of "custom".
	Type BetaResponseToolType `json:"type" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InputSchema         respjson.Field
		Name                respjson.Field
		AllowedCallers      respjson.Field
		DeferLoading        respjson.Field
		Description         respjson.Field
		EagerInputStreaming respjson.Field
		InputExamples       respjson.Field
		Strict              respjson.Field
		Type                respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

type BetaResponseToolType string

const (
	BetaResponseToolTypeCustom BetaResponseToolType = "custom"
)

// An entry of a `compaction` block's `tool_changes`: a tool the compacted range
// made available, as a reference to a `tools` entry or MCP toolset, or as the tool
// definition in effect at the end of the range, by value. Send it back unchanged.
type BetaResponseToolAdditionBlock struct {
	// The tool made available: a reference to a `tools` entry or MCP toolset, or a
	// `tool_definition` carrying the definition by value.
	Tool BetaResponseToolAdditionBlockToolUnion `json:"tool" api:"required"`
	Type constant.ToolAddition                  `json:"type" default:"tool_addition"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Tool        respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The tool made available: a reference to a `tools` entry or MCP toolset, or a
// `tool_definition` carrying the definition by value.
//
// BetaResponseToolAdditionBlockToolUnion contains all possible properties and
// values from [BetaResponseToolChangeToolReference],
// [BetaResponseToolChangeMCPToolReference],
// [BetaResponseToolChangeMCPToolsetReference], [BetaToolChangeToolDefinition].
//
// Use the [BetaResponseToolAdditionBlockToolUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaResponseToolAdditionBlockToolUnion struct {
	Name string `json:"name"`
	// Any of "tool_reference", "mcp_tool_reference", "mcp_toolset_reference",
	// "tool_definition".
	Type       string `json:"type"`
	ServerName string `json:"server_name"`
	// This field is from variant [BetaToolChangeToolDefinition].
	Definition BetaResponseToolUnion `json:"definition"`
	JSON       struct {
		Name       respjson.Field
		Type       respjson.Field
		ServerName respjson.Field
		Definition respjson.Field
		raw        string
	} `json:"-"`
}

// Reference to a single MCP tool, by its server and its name on that server, as a
// `compaction` block's `tool_changes` entry reports it. Send it back unchanged
// with the block.
type BetaResponseToolChangeMCPToolReference struct {
	Name       string                    `json:"name" api:"required"`
	ServerName string                    `json:"server_name" api:"required"`
	Type       constant.MCPToolReference `json:"type" default:"mcp_tool_reference"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		ServerName  respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Reference to every tool in the named MCP server's toolset, as a `compaction`
// block's `tool_changes` entry reports it. Send it back unchanged with the block.
type BetaResponseToolChangeMCPToolsetReference struct {
	ServerName string                       `json:"server_name" api:"required"`
	Type       constant.MCPToolsetReference `json:"type" default:"mcp_toolset_reference"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ServerName  respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Reference to a single tool, by the name the model uses to call it, as a
// `compaction` block's `tool_changes` entry reports it: a tool declared in `tools`
// or defined by an earlier `tool_addition` block. Send it back unchanged with the
// block.
type BetaResponseToolChangeToolReference struct {
	Name string                 `json:"name" api:"required"`
	Type constant.ToolReference `json:"type" default:"tool_reference"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// [JSON schema](https://json-schema.org/draft/2020-12) for this tool's input.
//
// This defines the shape of the `input` that your tool accepts and that the model
// will produce.
type BetaResponseToolInputSchema struct {
	Type        constant.Object `json:"type" default:"object"`
	Properties  map[string]any  `json:"properties" api:"nullable"`
	Required    []string        `json:"required" api:"nullable"`
	ExtraFields map[string]any  `json:"" api:"extrafields"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		Properties  respjson.Field
		Required    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// An entry of a `compaction` block's `tool_changes`: a tool of the request's
// `tools` (or an MCP tool or toolset) that the compacted range withdrew. Send it
// back unchanged.
type BetaResponseToolRemovalBlock struct {
	// A reference to the withdrawn `tools` entry, MCP tool or MCP toolset.
	Tool BetaResponseToolRemovalBlockToolUnion `json:"tool" api:"required"`
	Type constant.ToolRemoval                  `json:"type" default:"tool_removal"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Tool        respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// A reference to the withdrawn `tools` entry, MCP tool or MCP toolset.
//
// BetaResponseToolRemovalBlockToolUnion contains all possible properties and
// values from [BetaResponseToolChangeToolReference],
// [BetaResponseToolChangeMCPToolReference],
// [BetaResponseToolChangeMCPToolsetReference].
//
// Use the [BetaResponseToolRemovalBlockToolUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaResponseToolRemovalBlockToolUnion struct {
	Name string `json:"name"`
	// Any of "tool_reference", "mcp_tool_reference", "mcp_toolset_reference".
	Type       string `json:"type"`
	ServerName string `json:"server_name"`
	JSON       struct {
		Name       respjson.Field
		Type       respjson.Field
		ServerName respjson.Field
		raw        string
	} `json:"-"`
}

// BetaResponseToolUnion contains all possible properties and values from
// [BetaResponseTool], [BetaToolBash20241022], [BetaToolBash20250124],
// [BetaCodeExecutionTool20250522], [BetaCodeExecutionTool20250825],
// [BetaCodeExecutionTool20260120], [BetaCodeExecutionTool20260521],
// [BetaBrowserToolset20260801], [BetaToolComputerUse20241022],
// [BetaMemoryTool20250818], [BetaToolComputerUse20250124],
// [BetaToolTextEditor20241022], [BetaToolComputerUse20251124],
// [BetaComputerToolset20260801], [BetaToolTextEditor20250124],
// [BetaToolTextEditor20250429], [BetaToolTextEditor20250728],
// [BetaWebSearchTool20250305], [BetaWebFetchTool20250910],
// [BetaWebSearchTool20260209], [BetaWebFetchTool20260209],
// [BetaWebFetchTool20260309], [BetaWebSearchTool20260318],
// [BetaWebFetchTool20260318], [BetaAdvisorTool20260301],
// [BetaToolSearchToolBm25_20251119], [BetaToolSearchToolRegex20251119],
// [BetaMCPToolset], [BetaWaitTool20261101].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaResponseToolUnion struct {
	// This field is from variant [BetaResponseTool].
	InputSchema    BetaResponseToolInputSchema `json:"input_schema"`
	Name           string                      `json:"name"`
	AllowedCallers []string                    `json:"allowed_callers"`
	DeferLoading   bool                        `json:"defer_loading"`
	// This field is from variant [BetaResponseTool].
	Description string `json:"description"`
	// This field is from variant [BetaResponseTool].
	EagerInputStreaming bool             `json:"eager_input_streaming"`
	InputExamples       []map[string]any `json:"input_examples"`
	Strict              bool             `json:"strict"`
	Type                string           `json:"type"`
	// This field is from variant [BetaToolBash20241022].
	CacheControl BetaCacheControlEphemeral `json:"cache_control"`
	// This field is a union of [BetaBrowserToolsetConfigs],
	// [BetaComputerToolsetConfigs], [map[string]BetaMCPToolConfig]
	Configs         BetaResponseToolUnionConfigs `json:"configs"`
	DisplayHeightPx int64                        `json:"display_height_px"`
	DisplayWidthPx  int64                        `json:"display_width_px"`
	DisplayNumber   int64                        `json:"display_number"`
	// This field is from variant [BetaToolComputerUse20251124].
	EnableZoom bool `json:"enable_zoom"`
	// This field is from variant [BetaToolTextEditor20250728].
	MaxCharacters  int64    `json:"max_characters"`
	AllowedDomains []string `json:"allowed_domains"`
	BlockedDomains []string `json:"blocked_domains"`
	MaxUses        int64    `json:"max_uses"`
	// This field is from variant [BetaWebSearchTool20250305].
	UserLocation BetaUserLocation `json:"user_location"`
	// This field is from variant [BetaWebFetchTool20250910].
	Citations        BetaCitationsConfigParamResp `json:"citations"`
	MaxContentTokens int64                        `json:"max_content_tokens"`
	// This field is from variant [BetaWebFetchTool20250910].
	URLSources        BetaWebFetchURLSources `json:"url_sources"`
	UseCache          bool                   `json:"use_cache"`
	ResponseInclusion string                 `json:"response_inclusion"`
	// This field is from variant [BetaAdvisorTool20260301].
	Model Model `json:"model"`
	// This field is from variant [BetaAdvisorTool20260301].
	Caching BetaCacheControlEphemeral `json:"caching"`
	// This field is from variant [BetaAdvisorTool20260301].
	MaxTokens int64 `json:"max_tokens"`
	// This field is from variant [BetaMCPToolset].
	MCPServerName string `json:"mcp_server_name"`
	// This field is from variant [BetaMCPToolset].
	DefaultConfig BetaMCPToolDefaultConfig `json:"default_config"`
	// This field is from variant [BetaMCPToolset].
	Tools []BetaMCPToolParamResp `json:"tools"`
	// This field is from variant [BetaWaitTool20261101].
	MaxWaitSeconds int64 `json:"max_wait_seconds"`
	JSON           struct {
		InputSchema         respjson.Field
		Name                respjson.Field
		AllowedCallers      respjson.Field
		DeferLoading        respjson.Field
		Description         respjson.Field
		EagerInputStreaming respjson.Field
		InputExamples       respjson.Field
		Strict              respjson.Field
		Type                respjson.Field
		CacheControl        respjson.Field
		Configs             respjson.Field
		DisplayHeightPx     respjson.Field
		DisplayWidthPx      respjson.Field
		DisplayNumber       respjson.Field
		EnableZoom          respjson.Field
		MaxCharacters       respjson.Field
		AllowedDomains      respjson.Field
		BlockedDomains      respjson.Field
		MaxUses             respjson.Field
		UserLocation        respjson.Field
		Citations           respjson.Field
		MaxContentTokens    respjson.Field
		URLSources          respjson.Field
		UseCache            respjson.Field
		ResponseInclusion   respjson.Field
		Model               respjson.Field
		Caching             respjson.Field
		MaxTokens           respjson.Field
		MCPServerName       respjson.Field
		DefaultConfig       respjson.Field
		Tools               respjson.Field
		MaxWaitSeconds      respjson.Field
		raw                 string
	} `json:"-"`
}

// BetaResponseToolUnionConfigs is an implicit subunion of [BetaResponseToolUnion].
// BetaResponseToolUnionConfigs provides convenient access to the sub-properties of
// the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaResponseToolUnion].
type BetaResponseToolUnionConfigs struct {
	// This field is from variant [BetaBrowserToolsetConfigs].
	CloseTab BetaBrowserCloseTabConfig `json:"close_tab"`
	// This field is a union of [BetaBrowserDoubleClickConfig],
	// [BetaComputerDoubleClickConfig]
	DoubleClick BetaResponseToolUnionConfigsDoubleClick `json:"double_click"`
	// This field is from variant [BetaBrowserToolsetConfigs].
	FileUpload BetaBrowserFileUploadConfig `json:"file_upload"`
	// This field is from variant [BetaBrowserToolsetConfigs].
	Find BetaBrowserFindConfig `json:"find"`
	// This field is from variant [BetaBrowserToolsetConfigs].
	FormInput BetaBrowserFormInputConfig `json:"form_input"`
	// This field is from variant [BetaBrowserToolsetConfigs].
	GetPageText BetaBrowserGetPageTextConfig `json:"get_page_text"`
	// This field is a union of [BetaBrowserHoldKeyConfig], [BetaComputerHoldKeyConfig]
	HoldKey BetaResponseToolUnionConfigsHoldKey `json:"hold_key"`
	// This field is from variant [BetaBrowserToolsetConfigs].
	Hover BetaBrowserHoverConfig `json:"hover"`
	// This field is from variant [BetaBrowserToolsetConfigs].
	JavascriptExec BetaBrowserJavascriptExecConfig `json:"javascript_exec"`
	// This field is a union of [BetaBrowserKeyConfig], [BetaComputerKeyConfig]
	Key BetaResponseToolUnionConfigsKey `json:"key"`
	// This field is a union of [BetaBrowserLeftClickConfig],
	// [BetaComputerLeftClickConfig]
	LeftClick BetaResponseToolUnionConfigsLeftClick `json:"left_click"`
	// This field is a union of [BetaBrowserLeftClickDragConfig],
	// [BetaComputerLeftClickDragConfig]
	LeftClickDrag BetaResponseToolUnionConfigsLeftClickDrag `json:"left_click_drag"`
	// This field is a union of [BetaBrowserLeftMouseDownConfig],
	// [BetaComputerLeftMouseDownConfig]
	LeftMouseDown BetaResponseToolUnionConfigsLeftMouseDown `json:"left_mouse_down"`
	// This field is a union of [BetaBrowserLeftMouseUpConfig],
	// [BetaComputerLeftMouseUpConfig]
	LeftMouseUp BetaResponseToolUnionConfigsLeftMouseUp `json:"left_mouse_up"`
	// This field is from variant [BetaBrowserToolsetConfigs].
	ListTabs BetaBrowserListTabsConfig `json:"list_tabs"`
	// This field is a union of [BetaBrowserMiddleClickConfig],
	// [BetaComputerMiddleClickConfig]
	MiddleClick BetaResponseToolUnionConfigsMiddleClick `json:"middle_click"`
	// This field is a union of [BetaBrowserMouseMoveConfig],
	// [BetaComputerMouseMoveConfig]
	MouseMove BetaResponseToolUnionConfigsMouseMove `json:"mouse_move"`
	// This field is from variant [BetaBrowserToolsetConfigs].
	Navigate BetaBrowserNavigateConfig `json:"navigate"`
	// This field is from variant [BetaBrowserToolsetConfigs].
	NewTab BetaBrowserNewTabConfig `json:"new_tab"`
	// This field is from variant [BetaBrowserToolsetConfigs].
	ReadConsole BetaBrowserReadConsoleConfig `json:"read_console"`
	// This field is from variant [BetaBrowserToolsetConfigs].
	ReadNetwork BetaBrowserReadNetworkConfig `json:"read_network"`
	// This field is from variant [BetaBrowserToolsetConfigs].
	ReadPage BetaBrowserReadPageConfig `json:"read_page"`
	// This field is a union of [BetaBrowserRightClickConfig],
	// [BetaComputerRightClickConfig]
	RightClick BetaResponseToolUnionConfigsRightClick `json:"right_click"`
	// This field is a union of [BetaBrowserScreenshotConfig],
	// [BetaComputerScreenshotConfig]
	Screenshot BetaResponseToolUnionConfigsScreenshot `json:"screenshot"`
	// This field is a union of [BetaBrowserScrollConfig], [BetaComputerScrollConfig]
	Scroll BetaResponseToolUnionConfigsScroll `json:"scroll"`
	// This field is from variant [BetaBrowserToolsetConfigs].
	ScrollTo BetaBrowserScrollToConfig `json:"scroll_to"`
	// This field is from variant [BetaBrowserToolsetConfigs].
	SwitchTab BetaBrowserSwitchTabConfig `json:"switch_tab"`
	// This field is a union of [BetaBrowserTripleClickConfig],
	// [BetaComputerTripleClickConfig]
	TripleClick BetaResponseToolUnionConfigsTripleClick `json:"triple_click"`
	// This field is a union of [BetaBrowserTypeConfig], [BetaComputerTypeConfig]
	Type BetaResponseToolUnionConfigsType `json:"type"`
	// This field is a union of [BetaBrowserWaitConfig], [BetaComputerWaitConfig]
	Wait BetaResponseToolUnionConfigsWait `json:"wait"`
	// This field is a union of [BetaBrowserZoomConfig], [BetaComputerZoomConfig]
	Zoom BetaResponseToolUnionConfigsZoom `json:"zoom"`
	// This field is from variant [BetaComputerToolsetConfigs].
	CursorPosition BetaComputerCursorPositionConfig `json:"cursor_position"`
	// This field is from variant [map[string]BetaMCPToolConfig].
	DeferLoading bool `json:"defer_loading"`
	// This field is from variant [map[string]BetaMCPToolConfig].
	Enabled bool `json:"enabled"`
	JSON    struct {
		CloseTab       respjson.Field
		DoubleClick    respjson.Field
		FileUpload     respjson.Field
		Find           respjson.Field
		FormInput      respjson.Field
		GetPageText    respjson.Field
		HoldKey        respjson.Field
		Hover          respjson.Field
		JavascriptExec respjson.Field
		Key            respjson.Field
		LeftClick      respjson.Field
		LeftClickDrag  respjson.Field
		LeftMouseDown  respjson.Field
		LeftMouseUp    respjson.Field
		ListTabs       respjson.Field
		MiddleClick    respjson.Field
		MouseMove      respjson.Field
		Navigate       respjson.Field
		NewTab         respjson.Field
		ReadConsole    respjson.Field
		ReadNetwork    respjson.Field
		ReadPage       respjson.Field
		RightClick     respjson.Field
		Screenshot     respjson.Field
		Scroll         respjson.Field
		ScrollTo       respjson.Field
		SwitchTab      respjson.Field
		TripleClick    respjson.Field
		Type           respjson.Field
		Wait           respjson.Field
		Zoom           respjson.Field
		CursorPosition respjson.Field
		DeferLoading   respjson.Field
		Enabled        respjson.Field
		raw            string
	} `json:"-"`
}

// BetaResponseToolUnionConfigsDoubleClick is an implicit subunion of
// [BetaResponseToolUnion]. BetaResponseToolUnionConfigsDoubleClick provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaResponseToolUnion].
type BetaResponseToolUnionConfigsDoubleClick struct {
	DeferLoading bool `json:"defer_loading"`
	Enabled      bool `json:"enabled"`
	JSON         struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		raw          string
	} `json:"-"`
}

// BetaResponseToolUnionConfigsHoldKey is an implicit subunion of
// [BetaResponseToolUnion]. BetaResponseToolUnionConfigsHoldKey provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaResponseToolUnion].
type BetaResponseToolUnionConfigsHoldKey struct {
	DeferLoading bool `json:"defer_loading"`
	Enabled      bool `json:"enabled"`
	JSON         struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		raw          string
	} `json:"-"`
}

// BetaResponseToolUnionConfigsKey is an implicit subunion of
// [BetaResponseToolUnion]. BetaResponseToolUnionConfigsKey provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaResponseToolUnion].
type BetaResponseToolUnionConfigsKey struct {
	DeferLoading bool `json:"defer_loading"`
	Enabled      bool `json:"enabled"`
	JSON         struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		raw          string
	} `json:"-"`
}

// BetaResponseToolUnionConfigsLeftClick is an implicit subunion of
// [BetaResponseToolUnion]. BetaResponseToolUnionConfigsLeftClick provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaResponseToolUnion].
type BetaResponseToolUnionConfigsLeftClick struct {
	DeferLoading bool `json:"defer_loading"`
	Enabled      bool `json:"enabled"`
	JSON         struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		raw          string
	} `json:"-"`
}

// BetaResponseToolUnionConfigsLeftClickDrag is an implicit subunion of
// [BetaResponseToolUnion]. BetaResponseToolUnionConfigsLeftClickDrag provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaResponseToolUnion].
type BetaResponseToolUnionConfigsLeftClickDrag struct {
	DeferLoading bool `json:"defer_loading"`
	Enabled      bool `json:"enabled"`
	JSON         struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		raw          string
	} `json:"-"`
}

// BetaResponseToolUnionConfigsLeftMouseDown is an implicit subunion of
// [BetaResponseToolUnion]. BetaResponseToolUnionConfigsLeftMouseDown provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaResponseToolUnion].
type BetaResponseToolUnionConfigsLeftMouseDown struct {
	DeferLoading bool `json:"defer_loading"`
	Enabled      bool `json:"enabled"`
	JSON         struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		raw          string
	} `json:"-"`
}

// BetaResponseToolUnionConfigsLeftMouseUp is an implicit subunion of
// [BetaResponseToolUnion]. BetaResponseToolUnionConfigsLeftMouseUp provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaResponseToolUnion].
type BetaResponseToolUnionConfigsLeftMouseUp struct {
	DeferLoading bool `json:"defer_loading"`
	Enabled      bool `json:"enabled"`
	JSON         struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		raw          string
	} `json:"-"`
}

// BetaResponseToolUnionConfigsMiddleClick is an implicit subunion of
// [BetaResponseToolUnion]. BetaResponseToolUnionConfigsMiddleClick provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaResponseToolUnion].
type BetaResponseToolUnionConfigsMiddleClick struct {
	DeferLoading bool `json:"defer_loading"`
	Enabled      bool `json:"enabled"`
	JSON         struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		raw          string
	} `json:"-"`
}

// BetaResponseToolUnionConfigsMouseMove is an implicit subunion of
// [BetaResponseToolUnion]. BetaResponseToolUnionConfigsMouseMove provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaResponseToolUnion].
type BetaResponseToolUnionConfigsMouseMove struct {
	DeferLoading bool `json:"defer_loading"`
	Enabled      bool `json:"enabled"`
	JSON         struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		raw          string
	} `json:"-"`
}

// BetaResponseToolUnionConfigsRightClick is an implicit subunion of
// [BetaResponseToolUnion]. BetaResponseToolUnionConfigsRightClick provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaResponseToolUnion].
type BetaResponseToolUnionConfigsRightClick struct {
	DeferLoading bool `json:"defer_loading"`
	Enabled      bool `json:"enabled"`
	JSON         struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		raw          string
	} `json:"-"`
}

// BetaResponseToolUnionConfigsScreenshot is an implicit subunion of
// [BetaResponseToolUnion]. BetaResponseToolUnionConfigsScreenshot provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaResponseToolUnion].
type BetaResponseToolUnionConfigsScreenshot struct {
	DeferLoading bool `json:"defer_loading"`
	Enabled      bool `json:"enabled"`
	JSON         struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		raw          string
	} `json:"-"`
}

// BetaResponseToolUnionConfigsScroll is an implicit subunion of
// [BetaResponseToolUnion]. BetaResponseToolUnionConfigsScroll provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaResponseToolUnion].
type BetaResponseToolUnionConfigsScroll struct {
	DeferLoading bool `json:"defer_loading"`
	Enabled      bool `json:"enabled"`
	JSON         struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		raw          string
	} `json:"-"`
}

// BetaResponseToolUnionConfigsTripleClick is an implicit subunion of
// [BetaResponseToolUnion]. BetaResponseToolUnionConfigsTripleClick provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaResponseToolUnion].
type BetaResponseToolUnionConfigsTripleClick struct {
	DeferLoading bool `json:"defer_loading"`
	Enabled      bool `json:"enabled"`
	JSON         struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		raw          string
	} `json:"-"`
}

// BetaResponseToolUnionConfigsType is an implicit subunion of
// [BetaResponseToolUnion]. BetaResponseToolUnionConfigsType provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaResponseToolUnion].
type BetaResponseToolUnionConfigsType struct {
	DeferLoading bool `json:"defer_loading"`
	Enabled      bool `json:"enabled"`
	JSON         struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		raw          string
	} `json:"-"`
}

// BetaResponseToolUnionConfigsWait is an implicit subunion of
// [BetaResponseToolUnion]. BetaResponseToolUnionConfigsWait provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaResponseToolUnion].
type BetaResponseToolUnionConfigsWait struct {
	DeferLoading bool `json:"defer_loading"`
	Enabled      bool `json:"enabled"`
	JSON         struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		raw          string
	} `json:"-"`
}

// BetaResponseToolUnionConfigsZoom is an implicit subunion of
// [BetaResponseToolUnion]. BetaResponseToolUnionConfigsZoom provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaResponseToolUnion].
type BetaResponseToolUnionConfigsZoom struct {
	DeferLoading bool `json:"defer_loading"`
	Enabled      bool `json:"enabled"`
	JSON         struct {
		DeferLoading respjson.Field
		Enabled      respjson.Field
		raw          string
	} `json:"-"`
}

// This stop has a token.
type BetaResumptionAvailable struct {
	// Opaque token that continues the turn. Send the request again with the response's
	// content at the end of `messages` in an `assistant` message, and `resumption` set
	// to `{"type": "enabled", "token": "..."}`, using this value as the token.
	//
	// Store the token and send it back unchanged, within 24 hours. It can be far
	// larger than the rest of the response, and its size and encoding can change.
	Token string             `json:"token" api:"required"`
	Type  constant.Available `json:"type" default:"available"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Token       respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// This refusal has a token for another model.
type BetaResumptionAvailableOnOtherModel struct {
	// Opaque token that lets another model take over the turn. Send the request again
	// with `model` set to a permitted fallback target of the model that refused,
	// without `fallbacks`, and with `resumption` set to
	// `{"type": "enabled", "token": "..."}`, using this value as the token. To
	// continue the turn, end `messages` in all of the complete blocks of the turn. To
	// start again, send none of them. The token expires 5 minutes after the refusal.
	Token string                         `json:"token" api:"required"`
	Type  constant.AvailableOnOtherModel `json:"type" default:"available_on_other_model"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Token       respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

func NewBetaResumptionDisabledParam() BetaResumptionDisabledParam {
	return BetaResumptionDisabledParam{
		Type: "disabled",
	}
}

// End the response at a limit.
//
// This struct has a constant value, construct it with
// [NewBetaResumptionDisabledParam].
type BetaResumptionDisabledParam struct {
	Type constant.Disabled `json:"type" default:"disabled"`
	paramObj
}

// Pause the turn at a limit.
//
// The property Type is required.
type BetaResumptionEnabledParam struct {
	// The token in `stop_details.resumption` of the response that this request
	// continues.
	Token param.Opt[string] `json:"token,omitzero"`
	// This field can be elided, and will marshal its zero value as "enabled".
	Type constant.Enabled `json:"type" default:"enabled"`
	paramObj
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaResumptionParamUnion struct {
	OfEnabled  *BetaResumptionEnabledParam  `json:",omitzero,inline" variant:"enabled"`
	OfDisabled *BetaResumptionDisabledParam `json:",omitzero,inline" variant:"disabled"`
	paramUnion `discriminator:"type"`
}

// This stop has no token.
type BetaResumptionUnavailable struct {
	Type constant.Unavailable `json:"type" default:"unavailable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The model's output didn't match your schema.
type BetaSchemaEnforcementFailedStopDetails struct {
	Type constant.SchemaEnforcementFailed `json:"type" default:"schema_enforcement_failed"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The properties Content, Source, Title, Type are required.
type BetaSearchResultBlockParam struct {
	Content []BetaTextBlockParam `json:"content,omitzero" api:"required"`
	Source  string               `json:"source" api:"required"`
	Title   string               `json:"title" api:"required"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	Citations    BetaCitationsConfigParam       `json:"citations,omitzero"`
	// This field can be elided, and will marshal its zero value as "search_result".
	Type constant.SearchResult `json:"type" default:"search_result"`
	paramObj
}

// The response reached the server timeout.
type BetaServerTimeoutStopDetails struct {
	// Whether this stop has a token.
	Resumption BetaStopDetailsResumptionUnion `json:"resumption" api:"required"`
	Type       constant.ServerTimeout         `json:"type" default:"server_timeout"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Resumption  respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Tool invocation generated by a server-side tool.
type BetaServerToolCaller struct {
	ToolID string                         `json:"tool_id" api:"required"`
	Type   constant.CodeExecution20250825 `json:"type" default:"code_execution_20250825"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ToolID      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Tool invocation generated by a server-side tool.
//
// The properties ToolID, Type are required.
type BetaServerToolCallerParam struct {
	ToolID string `json:"tool_id" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "code_execution_20250825".
	Type constant.CodeExecution20250825 `json:"type" default:"code_execution_20250825"`
	paramObj
}

type BetaServerToolCaller20260120 struct {
	ToolID string                         `json:"tool_id" api:"required"`
	Type   constant.CodeExecution20260120 `json:"type" default:"code_execution_20260120"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ToolID      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The properties ToolID, Type are required.
type BetaServerToolCaller20260120Param struct {
	ToolID string `json:"tool_id" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "code_execution_20260120".
	Type constant.CodeExecution20260120 `json:"type" default:"code_execution_20260120"`
	paramObj
}

type BetaServerToolUsage struct {
	// The number of web fetch tool requests.
	WebFetchRequests int64 `json:"web_fetch_requests" api:"required"`
	// The number of web search tool requests.
	WebSearchRequests int64 `json:"web_search_requests" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		WebFetchRequests  respjson.Field
		WebSearchRequests respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

type BetaServerToolUseBlock struct {
	ID    string `json:"id" api:"required"`
	Input any    `json:"input" api:"required"`
	// Any of "advisor", "web_search", "web_fetch", "code_execution",
	// "bash_code_execution", "text_editor_code_execution", "tool_search_tool_regex",
	// "tool_search_tool_bm25".
	Name   BetaServerToolUseBlockName        `json:"name" api:"required"`
	Type   constant.ServerToolUse            `json:"type" default:"server_tool_use"`
	Caller BetaServerToolUseBlockCallerUnion `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaServerToolUseBlockName string

const (
	BetaServerToolUseBlockNameAdvisor                 BetaServerToolUseBlockName = "advisor"
	BetaServerToolUseBlockNameWebSearch               BetaServerToolUseBlockName = "web_search"
	BetaServerToolUseBlockNameWebFetch                BetaServerToolUseBlockName = "web_fetch"
	BetaServerToolUseBlockNameCodeExecution           BetaServerToolUseBlockName = "code_execution"
	BetaServerToolUseBlockNameBashCodeExecution       BetaServerToolUseBlockName = "bash_code_execution"
	BetaServerToolUseBlockNameTextEditorCodeExecution BetaServerToolUseBlockName = "text_editor_code_execution"
	BetaServerToolUseBlockNameToolSearchToolRegex     BetaServerToolUseBlockName = "tool_search_tool_regex"
	BetaServerToolUseBlockNameToolSearchToolBm25      BetaServerToolUseBlockName = "tool_search_tool_bm25"
)

// BetaServerToolUseBlockCallerUnion contains all possible properties and values
// from [BetaDirectCaller], [BetaServerToolCaller], [BetaServerToolCaller20260120].
//
// Use the [BetaServerToolUseBlockCallerUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaServerToolUseBlockCallerUnion struct {
	// Any of "direct", "code_execution_20250825", "code_execution_20260120".
	Type   string `json:"type"`
	ToolID string `json:"tool_id"`
	JSON   struct {
		Type   respjson.Field
		ToolID respjson.Field
		raw    string
	} `json:"-"`
}

// The properties ID, Input, Name, Type are required.
type BetaServerToolUseBlockParam struct {
	ID    string `json:"id" api:"required"`
	Input any    `json:"input,omitzero" api:"required"`
	// Any of "advisor", "web_search", "web_fetch", "code_execution",
	// "bash_code_execution", "text_editor_code_execution", "tool_search_tool_regex",
	// "tool_search_tool_bm25".
	Name BetaServerToolUseBlockParamName `json:"name,omitzero" api:"required"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam         `json:"cache_control,omitzero"`
	Caller       BetaServerToolUseBlockParamCallerUnion `json:"caller,omitzero"`
	// This field can be elided, and will marshal its zero value as "server_tool_use".
	Type constant.ServerToolUse `json:"type" default:"server_tool_use"`
	paramObj
}

type BetaServerToolUseBlockParamName string

const (
	BetaServerToolUseBlockParamNameAdvisor                 BetaServerToolUseBlockParamName = "advisor"
	BetaServerToolUseBlockParamNameWebSearch               BetaServerToolUseBlockParamName = "web_search"
	BetaServerToolUseBlockParamNameWebFetch                BetaServerToolUseBlockParamName = "web_fetch"
	BetaServerToolUseBlockParamNameCodeExecution           BetaServerToolUseBlockParamName = "code_execution"
	BetaServerToolUseBlockParamNameBashCodeExecution       BetaServerToolUseBlockParamName = "bash_code_execution"
	BetaServerToolUseBlockParamNameTextEditorCodeExecution BetaServerToolUseBlockParamName = "text_editor_code_execution"
	BetaServerToolUseBlockParamNameToolSearchToolRegex     BetaServerToolUseBlockParamName = "tool_search_tool_regex"
	BetaServerToolUseBlockParamNameToolSearchToolBm25      BetaServerToolUseBlockParamName = "tool_search_tool_bm25"
)

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaServerToolUseBlockParamCallerUnion struct {
	OfDirect                *BetaDirectCallerParam             `json:",omitzero,inline" variant:"direct"`
	OfCodeExecution20250825 *BetaServerToolCallerParam         `json:",omitzero,inline" variant:"code_execution_20250825"`
	OfCodeExecution20260120 *BetaServerToolCaller20260120Param `json:",omitzero,inline" variant:"code_execution_20260120"`
	paramUnion              `discriminator:"type"`
}

type BetaSignatureDelta struct {
	// The `signature` for this thinking block: an opaque value used to verify that the
	// block was generated by Claude when it is passed back to the API. Delivered in a
	// `signature_delta` event just before the block's `content_block_stop` event.
	Signature string                  `json:"signature" api:"required"`
	Type      constant.SignatureDelta `json:"type" default:"signature_delta"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Signature   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Specification for a skill to be loaded in a container.
//
// The properties SkillID, Type are required.
type BetaSkillParams struct {
	// Skill ID
	SkillID string `json:"skill_id" api:"required"`
	// Type of skill - either 'anthropic' (built-in) or 'custom' (user-defined)
	//
	// Any of "anthropic", "custom".
	Type BetaSkillParamsType `json:"type,omitzero" api:"required"`
	// Skill version or 'latest' for most recent version
	Version param.Opt[string] `json:"version,omitzero"`
	paramObj
}

// Type of skill - either 'anthropic' (built-in) or 'custom' (user-defined)
type BetaSkillParamsType string

const (
	BetaSkillParamsTypeAnthropic BetaSkillParamsType = "anthropic"
	BetaSkillParamsTypeCustom    BetaSkillParamsType = "custom"
)

// BetaStopDetailsUnion contains all possible properties and values from
// [BetaRefusalStopDetails], [BetaPauseStopDetails], [BetaMaxTokensStopDetails],
// [BetaServerTimeoutStopDetails], [BetaEndTurnStopDetails],
// [BetaToolUseStopDetails], [BetaStopSequenceStopDetails],
// [BetaCompactionStopDetails], [BetaModelContextWindowExceededStopDetails],
// [BetaSchemaEnforcementFailedStopDetails].
//
// Use the [BetaStopDetailsUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaStopDetailsUnion struct {
	// This field is from variant [BetaRefusalStopDetails].
	Category BetaRefusalStopDetailsCategory `json:"category"`
	// This field is from variant [BetaRefusalStopDetails].
	Explanation string `json:"explanation"`
	// This field is from variant [BetaRefusalStopDetails].
	FallbackCreditToken string `json:"fallback_credit_token"`
	// This field is from variant [BetaRefusalStopDetails].
	FallbackHasPrefillClaim bool `json:"fallback_has_prefill_claim"`
	// This field is from variant [BetaRefusalStopDetails].
	RecommendedModel string `json:"recommended_model"`
	// This field is a union of [BetaRefusalStopDetailsResumptionUnion],
	// [BetaStopDetailsResumptionUnion]
	Resumption BetaStopDetailsUnionResumption `json:"resumption"`
	// Any of "refusal", "pause_turn", "max_tokens", "server_timeout", "end_turn",
	// "tool_use", "stop_sequence", "compaction", "model_context_window_exceeded",
	// "schema_enforcement_failed".
	Type string `json:"type"`
	JSON struct {
		Category                respjson.Field
		Explanation             respjson.Field
		FallbackCreditToken     respjson.Field
		FallbackHasPrefillClaim respjson.Field
		RecommendedModel        respjson.Field
		Resumption              respjson.Field
		Type                    respjson.Field
		raw                     string
	} `json:"-"`
}

// BetaStopDetailsUnionResumption is an implicit subunion of
// [BetaStopDetailsUnion]. BetaStopDetailsUnionResumption provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaStopDetailsUnion].
type BetaStopDetailsUnionResumption struct {
	Token string `json:"token"`
	Type  string `json:"type"`
	JSON  struct {
		Token respjson.Field
		Type  respjson.Field
		raw   string
	} `json:"-"`
}

// BetaStopDetailsResumptionUnion contains all possible properties and values from
// [BetaResumptionAvailable], [BetaResumptionUnavailable].
//
// Use the [BetaStopDetailsResumptionUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaStopDetailsResumptionUnion struct {
	// This field is from variant [BetaResumptionAvailable].
	Token string `json:"token"`
	// Any of "available", "unavailable".
	Type string `json:"type"`
	JSON struct {
		Token respjson.Field
		Type  respjson.Field
		raw   string
	} `json:"-"`
}

type BetaStopReason string

const (
	BetaStopReasonEndTurn                    BetaStopReason = "end_turn"
	BetaStopReasonMaxTokens                  BetaStopReason = "max_tokens"
	BetaStopReasonStopSequence               BetaStopReason = "stop_sequence"
	BetaStopReasonToolUse                    BetaStopReason = "tool_use"
	BetaStopReasonPauseTurn                  BetaStopReason = "pause_turn"
	BetaStopReasonServerTimeout              BetaStopReason = "server_timeout"
	BetaStopReasonCompaction                 BetaStopReason = "compaction"
	BetaStopReasonRefusal                    BetaStopReason = "refusal"
	BetaStopReasonModelContextWindowExceeded BetaStopReason = "model_context_window_exceeded"
	BetaStopReasonSchemaEnforcementFailed    BetaStopReason = "schema_enforcement_failed"
)

// The model wrote a stop sequence.
type BetaStopSequenceStopDetails struct {
	Type constant.StopSequence `json:"type" default:"stop_sequence"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Compact the whole conversation and return a signed `compaction` block, alone,
// that a later request sends back first in `messages`, in place of the messages it
// summarizes. There is no trigger and no pause flag: sending the parameter
// compacts, and nothing is sampled after the block.
//
// The summarization prompt is the server's own unless `instructions` are given,
// which then replace it for this request; a value that is empty or only whitespace
// counts as absent.
//
// The property Type is required.
type BetaSummarizeCompactionParam struct {
	// Replaces the server's default summarization prompt for this request. An empty or
	// whitespace-only value counts as absent.
	Instructions param.Opt[string] `json:"instructions,omitzero"`
	// This field can be elided, and will marshal its zero value as "summarize".
	Type constant.Summarize `json:"type" default:"summarize"`
	paramObj
}

func (r BetaSummarizeCompactionParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaSummarizeCompactionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Per-message output configuration on a role:"system" input message.
//
// Fields here apply per-turn; `format` remains top-level only. An empty `{}` is
// accepted on a message that carries content; a message with neither content nor
// output_config fields is rejected.
type BetaSystemMessageOutputConfigParam struct {
	// How much effort the model should put into its response. Higher effort levels may
	// result in more thorough analysis but take longer.
	//
	// Valid values are `low`, `medium`, `high`, `xhigh`, or `max`.
	//
	// Any of "low", "medium", "high", "xhigh", "max".
	Effort BetaSystemMessageOutputConfigEffort `json:"effort,omitzero"`
	paramObj
}

// How much effort the model should put into its response. Higher effort levels may
// result in more thorough analysis but take longer.
//
// Valid values are `low`, `medium`, `high`, `xhigh`, or `max`.
type BetaSystemMessageOutputConfigEffort string

const (
	BetaSystemMessageOutputConfigEffortLow    BetaSystemMessageOutputConfigEffort = "low"
	BetaSystemMessageOutputConfigEffortMedium BetaSystemMessageOutputConfigEffort = "medium"
	BetaSystemMessageOutputConfigEffortHigh   BetaSystemMessageOutputConfigEffort = "high"
	BetaSystemMessageOutputConfigEffortXhigh  BetaSystemMessageOutputConfigEffort = "xhigh"
	BetaSystemMessageOutputConfigEffortMax    BetaSystemMessageOutputConfigEffort = "max"
)

// The property Role is required.
type BetaSystemMessageParam struct {
	// How long this system message's text stays in front of the model. `"never"` (the
	// default) renders it on every request that includes it. `"next_user_message"`
	// renders it only for the user turn it follows: once a later `role: "user"`
	// message exists in `messages` the message stays in the array (send it unchanged)
	// but is no longer shown to the model. Only permitted on `role: "system"`
	// messages.
	//
	// Any of "next_user_message", "never".
	ClearAt BetaSystemMessageParamClearAt        `json:"clear_at,omitzero"`
	Content []BetaSystemMessageParamContentUnion `json:"content,omitzero"`
	// Per-message output configuration on a role:"system" input message.
	//
	// Fields here apply per-turn; `format` remains top-level only. An empty `{}` is
	// accepted on a message that carries content; a message with neither content nor
	// output_config fields is rejected.
	OutputConfig BetaSystemMessageOutputConfigParam `json:"output_config,omitzero"`
	// This field can be elided, and will marshal its zero value as "system".
	Role constant.System `json:"role" default:"system"`
	paramObj
}

// How long this system message's text stays in front of the model. `"never"` (the
// default) renders it on every request that includes it. `"next_user_message"`
// renders it only for the user turn it follows: once a later `role: "user"`
// message exists in `messages` the message stays in the array (send it unchanged)
// but is no longer shown to the model. Only permitted on `role: "system"`
// messages.
type BetaSystemMessageParamClearAt string

const (
	BetaSystemMessageParamClearAtNextUserMessage BetaSystemMessageParamClearAt = "next_user_message"
	BetaSystemMessageParamClearAtNever           BetaSystemMessageParamClearAt = "never"
)

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaSystemMessageParamContentUnion struct {
	OfText         *BetaTextBlockParam                `json:",omitzero,inline" variant:"text"`
	OfToolAddition *BetaRequestToolAdditionBlockParam `json:",omitzero,inline" variant:"tool_addition"`
	OfToolRemoval  *BetaRequestToolRemovalBlockParam  `json:",omitzero,inline" variant:"tool_removal"`
	paramUnion     `discriminator:"type"`
}

type BetaTextBlock struct {
	// Citations supporting the text block.
	//
	// The type of citation returned will depend on the type of document being cited.
	// Citing a PDF results in `page_location`, plain text results in `char_location`,
	// and content document results in `content_block_location`.
	Citations []BetaTextCitationUnion `json:"citations" api:"required"`
	Text      string                  `json:"text" api:"required"`
	Type      constant.Text           `json:"type" default:"text"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Citations   respjson.Field
		Text        respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The properties Text, Type are required.
type BetaTextBlockParam struct {
	Text      string                       `json:"text" api:"required"`
	Citations []BetaTextCitationParamUnion `json:"citations,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// This field can be elided, and will marshal its zero value as "text".
	Type constant.Text `json:"type" default:"text"`
	paramObj
}

// BetaTextCitationUnion contains all possible properties and values from
// [BetaCitationCharLocation], [BetaCitationPageLocation],
// [BetaCitationContentBlockLocation], [BetaCitationsWebSearchResultLocation],
// [BetaCitationSearchResultLocation].
//
// Use the [BetaTextCitationUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaTextCitationUnion struct {
	CitedText     string `json:"cited_text"`
	DocumentIndex int64  `json:"document_index"`
	DocumentTitle string `json:"document_title"`
	// This field is from variant [BetaCitationCharLocation].
	EndCharIndex int64  `json:"end_char_index"`
	FileID       string `json:"file_id"`
	// This field is from variant [BetaCitationCharLocation].
	StartCharIndex int64 `json:"start_char_index"`
	// Any of "char_location", "page_location", "content_block_location",
	// "web_search_result_location", "search_result_location".
	Type string `json:"type"`
	// This field is from variant [BetaCitationPageLocation].
	EndPageNumber int64 `json:"end_page_number"`
	// This field is from variant [BetaCitationPageLocation].
	StartPageNumber int64 `json:"start_page_number"`
	EndBlockIndex   int64 `json:"end_block_index"`
	StartBlockIndex int64 `json:"start_block_index"`
	// This field is from variant [BetaCitationsWebSearchResultLocation].
	EncryptedIndex string `json:"encrypted_index"`
	Title          string `json:"title"`
	// This field is from variant [BetaCitationsWebSearchResultLocation].
	URL string `json:"url"`
	// This field is from variant [BetaCitationSearchResultLocation].
	SearchResultIndex int64 `json:"search_result_index"`
	// This field is from variant [BetaCitationSearchResultLocation].
	Source string `json:"source"`
	JSON   struct {
		CitedText         respjson.Field
		DocumentIndex     respjson.Field
		DocumentTitle     respjson.Field
		EndCharIndex      respjson.Field
		FileID            respjson.Field
		StartCharIndex    respjson.Field
		Type              respjson.Field
		EndPageNumber     respjson.Field
		StartPageNumber   respjson.Field
		EndBlockIndex     respjson.Field
		StartBlockIndex   respjson.Field
		EncryptedIndex    respjson.Field
		Title             respjson.Field
		URL               respjson.Field
		SearchResultIndex respjson.Field
		Source            respjson.Field
		raw               string
	} `json:"-"`
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaTextCitationParamUnion struct {
	OfCharLocation            *BetaCitationCharLocationParam            `json:",omitzero,inline" variant:"char_location"`
	OfPageLocation            *BetaCitationPageLocationParam            `json:",omitzero,inline" variant:"page_location"`
	OfContentBlockLocation    *BetaCitationContentBlockLocationParam    `json:",omitzero,inline" variant:"content_block_location"`
	OfWebSearchResultLocation *BetaCitationWebSearchResultLocationParam `json:",omitzero,inline" variant:"web_search_result_location"`
	OfSearchResultLocation    *BetaCitationSearchResultLocationParam    `json:",omitzero,inline" variant:"search_result_location"`
	paramUnion                `discriminator:"type"`
}

type BetaTextDelta struct {
	Text string             `json:"text" api:"required"`
	Type constant.TextDelta `json:"type" default:"text_delta"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Text        respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaTextEditorCodeExecutionCreateResultBlock struct {
	IsFileUpdate bool                                         `json:"is_file_update" api:"required"`
	Type         constant.TextEditorCodeExecutionCreateResult `json:"type" default:"text_editor_code_execution_create_result"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IsFileUpdate respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// The properties IsFileUpdate, Type are required.
type BetaTextEditorCodeExecutionCreateResultBlockParam struct {
	IsFileUpdate bool `json:"is_file_update" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "text_editor_code_execution_create_result".
	Type constant.TextEditorCodeExecutionCreateResult `json:"type" default:"text_editor_code_execution_create_result"`
	paramObj
}

type BetaTextEditorCodeExecutionStrReplaceResultBlock struct {
	Lines    []string                                         `json:"lines" api:"required"`
	NewLines int64                                            `json:"new_lines" api:"required"`
	NewStart int64                                            `json:"new_start" api:"required"`
	OldLines int64                                            `json:"old_lines" api:"required"`
	OldStart int64                                            `json:"old_start" api:"required"`
	Type     constant.TextEditorCodeExecutionStrReplaceResult `json:"type" default:"text_editor_code_execution_str_replace_result"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Lines       respjson.Field
		NewLines    respjson.Field
		NewStart    respjson.Field
		OldLines    respjson.Field
		OldStart    respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The property Type is required.
type BetaTextEditorCodeExecutionStrReplaceResultBlockParam struct {
	NewLines param.Opt[int64] `json:"new_lines,omitzero"`
	NewStart param.Opt[int64] `json:"new_start,omitzero"`
	OldLines param.Opt[int64] `json:"old_lines,omitzero"`
	OldStart param.Opt[int64] `json:"old_start,omitzero"`
	Lines    []string         `json:"lines,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "text_editor_code_execution_str_replace_result".
	Type constant.TextEditorCodeExecutionStrReplaceResult `json:"type" default:"text_editor_code_execution_str_replace_result"`
	paramObj
}

type BetaTextEditorCodeExecutionToolResultBlock struct {
	Content   BetaTextEditorCodeExecutionToolResultBlockContentUnion `json:"content" api:"required"`
	ToolUseID string                                                 `json:"tool_use_id" api:"required"`
	Type      constant.TextEditorCodeExecutionToolResult             `json:"type" default:"text_editor_code_execution_tool_result"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content     respjson.Field
		ToolUseID   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// BetaTextEditorCodeExecutionToolResultBlockContentUnion contains all possible
// properties and values from [BetaTextEditorCodeExecutionToolResultErrorObject],
// [BetaTextEditorCodeExecutionViewResultBlock],
// [BetaTextEditorCodeExecutionCreateResultBlock],
// [BetaTextEditorCodeExecutionStrReplaceResultBlock].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaTextEditorCodeExecutionToolResultBlockContentUnion struct {
	// This field is from variant [BetaTextEditorCodeExecutionToolResultErrorObject].
	ErrorCode BetaTextEditorCodeExecutionToolResultErrorObjectErrorCode `json:"error_code"`
	// This field is from variant [BetaTextEditorCodeExecutionToolResultErrorObject].
	ErrorMessage string `json:"error_message"`
	Type         string `json:"type"`
	// This field is from variant [BetaTextEditorCodeExecutionViewResultBlock].
	Content string `json:"content"`
	// This field is from variant [BetaTextEditorCodeExecutionViewResultBlock].
	FileType BetaTextEditorCodeExecutionViewResultBlockFileType `json:"file_type"`
	// This field is from variant [BetaTextEditorCodeExecutionViewResultBlock].
	NumLines int64 `json:"num_lines"`
	// This field is from variant [BetaTextEditorCodeExecutionViewResultBlock].
	StartLine int64 `json:"start_line"`
	// This field is from variant [BetaTextEditorCodeExecutionViewResultBlock].
	TotalLines int64 `json:"total_lines"`
	// This field is from variant [BetaTextEditorCodeExecutionCreateResultBlock].
	IsFileUpdate bool `json:"is_file_update"`
	// This field is from variant [BetaTextEditorCodeExecutionStrReplaceResultBlock].
	Lines []string `json:"lines"`
	// This field is from variant [BetaTextEditorCodeExecutionStrReplaceResultBlock].
	NewLines int64 `json:"new_lines"`
	// This field is from variant [BetaTextEditorCodeExecutionStrReplaceResultBlock].
	NewStart int64 `json:"new_start"`
	// This field is from variant [BetaTextEditorCodeExecutionStrReplaceResultBlock].
	OldLines int64 `json:"old_lines"`
	// This field is from variant [BetaTextEditorCodeExecutionStrReplaceResultBlock].
	OldStart int64 `json:"old_start"`
	JSON     struct {
		ErrorCode    respjson.Field
		ErrorMessage respjson.Field
		Type         respjson.Field
		Content      respjson.Field
		FileType     respjson.Field
		NumLines     respjson.Field
		StartLine    respjson.Field
		TotalLines   respjson.Field
		IsFileUpdate respjson.Field
		Lines        respjson.Field
		NewLines     respjson.Field
		NewStart     respjson.Field
		OldLines     respjson.Field
		OldStart     respjson.Field
		raw          string
	} `json:"-"`
}

// The properties Content, ToolUseID, Type are required.
type BetaTextEditorCodeExecutionToolResultBlockParam struct {
	Content   BetaTextEditorCodeExecutionToolResultBlockParamContentUnion `json:"content,omitzero" api:"required"`
	ToolUseID string                                                      `json:"tool_use_id" api:"required"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "text_editor_code_execution_tool_result".
	Type constant.TextEditorCodeExecutionToolResult `json:"type" default:"text_editor_code_execution_tool_result"`
	paramObj
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaTextEditorCodeExecutionToolResultBlockParamContentUnion struct {
	OfRequestTextEditorCodeExecutionToolResultError       *BetaTextEditorCodeExecutionToolResultErrorParam       `json:",omitzero,inline"`
	OfRequestTextEditorCodeExecutionViewResultBlock       *BetaTextEditorCodeExecutionViewResultBlockParam       `json:",omitzero,inline"`
	OfRequestTextEditorCodeExecutionCreateResultBlock     *BetaTextEditorCodeExecutionCreateResultBlockParam     `json:",omitzero,inline"`
	OfRequestTextEditorCodeExecutionStrReplaceResultBlock *BetaTextEditorCodeExecutionStrReplaceResultBlockParam `json:",omitzero,inline"`
	paramUnion
}

type BetaTextEditorCodeExecutionToolResultErrorObject struct {
	// Any of "invalid_tool_input", "unavailable", "too_many_requests",
	// "execution_time_exceeded", "file_not_found".
	ErrorCode    BetaTextEditorCodeExecutionToolResultErrorObjectErrorCode `json:"error_code" api:"required"`
	ErrorMessage string                                                    `json:"error_message" api:"required"`
	Type         constant.TextEditorCodeExecutionToolResultError           `json:"type" default:"text_editor_code_execution_tool_result_error"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ErrorCode    respjson.Field
		ErrorMessage respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

type BetaTextEditorCodeExecutionToolResultErrorObjectErrorCode string

const (
	BetaTextEditorCodeExecutionToolResultErrorObjectErrorCodeInvalidToolInput      BetaTextEditorCodeExecutionToolResultErrorObjectErrorCode = "invalid_tool_input"
	BetaTextEditorCodeExecutionToolResultErrorObjectErrorCodeUnavailable           BetaTextEditorCodeExecutionToolResultErrorObjectErrorCode = "unavailable"
	BetaTextEditorCodeExecutionToolResultErrorObjectErrorCodeTooManyRequests       BetaTextEditorCodeExecutionToolResultErrorObjectErrorCode = "too_many_requests"
	BetaTextEditorCodeExecutionToolResultErrorObjectErrorCodeExecutionTimeExceeded BetaTextEditorCodeExecutionToolResultErrorObjectErrorCode = "execution_time_exceeded"
	BetaTextEditorCodeExecutionToolResultErrorObjectErrorCodeFileNotFound          BetaTextEditorCodeExecutionToolResultErrorObjectErrorCode = "file_not_found"
)

// The properties ErrorCode, Type are required.
type BetaTextEditorCodeExecutionToolResultErrorParam struct {
	// Any of "invalid_tool_input", "unavailable", "too_many_requests",
	// "execution_time_exceeded", "file_not_found".
	ErrorCode    BetaTextEditorCodeExecutionToolResultErrorParamErrorCode `json:"error_code,omitzero" api:"required"`
	ErrorMessage param.Opt[string]                                        `json:"error_message,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "text_editor_code_execution_tool_result_error".
	Type constant.TextEditorCodeExecutionToolResultError `json:"type" default:"text_editor_code_execution_tool_result_error"`
	paramObj
}

type BetaTextEditorCodeExecutionToolResultErrorParamErrorCode string

const (
	BetaTextEditorCodeExecutionToolResultErrorParamErrorCodeInvalidToolInput      BetaTextEditorCodeExecutionToolResultErrorParamErrorCode = "invalid_tool_input"
	BetaTextEditorCodeExecutionToolResultErrorParamErrorCodeUnavailable           BetaTextEditorCodeExecutionToolResultErrorParamErrorCode = "unavailable"
	BetaTextEditorCodeExecutionToolResultErrorParamErrorCodeTooManyRequests       BetaTextEditorCodeExecutionToolResultErrorParamErrorCode = "too_many_requests"
	BetaTextEditorCodeExecutionToolResultErrorParamErrorCodeExecutionTimeExceeded BetaTextEditorCodeExecutionToolResultErrorParamErrorCode = "execution_time_exceeded"
	BetaTextEditorCodeExecutionToolResultErrorParamErrorCodeFileNotFound          BetaTextEditorCodeExecutionToolResultErrorParamErrorCode = "file_not_found"
)

type BetaTextEditorCodeExecutionViewResultBlock struct {
	Content string `json:"content" api:"required"`
	// Any of "text", "image", "pdf".
	FileType   BetaTextEditorCodeExecutionViewResultBlockFileType `json:"file_type" api:"required"`
	NumLines   int64                                              `json:"num_lines" api:"required"`
	StartLine  int64                                              `json:"start_line" api:"required"`
	TotalLines int64                                              `json:"total_lines" api:"required"`
	Type       constant.TextEditorCodeExecutionViewResult         `json:"type" default:"text_editor_code_execution_view_result"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content     respjson.Field
		FileType    respjson.Field
		NumLines    respjson.Field
		StartLine   respjson.Field
		TotalLines  respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaTextEditorCodeExecutionViewResultBlockFileType string

const (
	BetaTextEditorCodeExecutionViewResultBlockFileTypeText  BetaTextEditorCodeExecutionViewResultBlockFileType = "text"
	BetaTextEditorCodeExecutionViewResultBlockFileTypeImage BetaTextEditorCodeExecutionViewResultBlockFileType = "image"
	BetaTextEditorCodeExecutionViewResultBlockFileTypePDF   BetaTextEditorCodeExecutionViewResultBlockFileType = "pdf"
)

// The properties Content, FileType, Type are required.
type BetaTextEditorCodeExecutionViewResultBlockParam struct {
	Content string `json:"content" api:"required"`
	// Any of "text", "image", "pdf".
	FileType   BetaTextEditorCodeExecutionViewResultBlockParamFileType `json:"file_type,omitzero" api:"required"`
	NumLines   param.Opt[int64]                                        `json:"num_lines,omitzero"`
	StartLine  param.Opt[int64]                                        `json:"start_line,omitzero"`
	TotalLines param.Opt[int64]                                        `json:"total_lines,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "text_editor_code_execution_view_result".
	Type constant.TextEditorCodeExecutionViewResult `json:"type" default:"text_editor_code_execution_view_result"`
	paramObj
}

type BetaTextEditorCodeExecutionViewResultBlockParamFileType string

const (
	BetaTextEditorCodeExecutionViewResultBlockParamFileTypeText  BetaTextEditorCodeExecutionViewResultBlockParamFileType = "text"
	BetaTextEditorCodeExecutionViewResultBlockParamFileTypeImage BetaTextEditorCodeExecutionViewResultBlockParamFileType = "image"
	BetaTextEditorCodeExecutionViewResultBlockParamFileTypePDF   BetaTextEditorCodeExecutionViewResultBlockParamFileType = "pdf"
)

type BetaThinkingBlock struct {
	// A value used to verify that this thinking block was generated by Claude when it
	// is passed back to the API.
	//
	// This is an opaque field and should not be interpreted or parsed. When passing
	// thinking blocks back to the API (required when using tools with extended
	// thinking), pass them back exactly as received, with this field intact.
	//
	// See
	// [extended thinking](https://platform.claude.com/docs/en/build-with-claude/extended-thinking)
	// for details.
	Signature string `json:"signature" api:"required"`
	// The text of Claude's thinking process for this block.
	Thinking string            `json:"thinking" api:"required"`
	Type     constant.Thinking `json:"type" default:"thinking"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Signature   respjson.Field
		Thinking    respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Controls for block binding: what happens when a thinking block this request
// sends back fails the conversation check. Every field is optional; an empty
// object means every default.
type BetaThinkingBlockBindingParam struct {
	// "error" (default) | "drop_block". What happens when a thinking block in
	// `messages` fails the conversation check (it was created in a different
	// conversation, or the messages before it have changed since). "error" fails the
	// request with a 400 error. "drop_block" removes the failing blocks and the
	// request proceeds; each removal is reported in `input_transformations`.
	//
	// Any of "error", "drop_block".
	PrefixMismatchBehavior BetaThinkingPrefixMismatchBehavior `json:"prefix_mismatch_behavior,omitzero"`
	paramObj
}

// The properties Signature, Thinking, Type are required.
type BetaThinkingBlockParam struct {
	// The `signature` value of this thinking block, exactly as returned by the API in
	// a previous response. Used to verify that the block was generated by Claude.
	//
	// Thinking blocks must be passed back unmodified and in their original order; a
	// modified block results in a 400 `invalid_request_error`.
	Signature string `json:"signature" api:"required"`
	// The `thinking` text of this block as returned by the API.
	Thinking string `json:"thinking" api:"required"`
	// This field can be elided, and will marshal its zero value as "thinking".
	Type constant.Thinking `json:"type" default:"thinking"`
	paramObj
}

// The property Type is required.
type BetaThinkingConfigAdaptiveParam struct {
	// Controls how thinking content appears in the response. When set to `summarized`,
	// thinking is returned normally. When set to `omitted`, thinking content is
	// redacted but a signature is returned for multi-turn continuity. The default
	// depends on the model; see
	// [Controlling thinking display](https://platform.claude.com/docs/en/build-with-claude/thinking#controlling-thinking-display).
	//
	// Any of "summarized", "omitted", "updates", "titles".
	Display BetaThinkingConfigAdaptiveDisplay `json:"display,omitzero"`
	// Controls for block binding: what happens when a thinking block this request
	// sends back fails the conversation check. `null`, absent or an empty object means
	// every default.
	BlockBinding BetaThinkingBlockBindingParam `json:"block_binding,omitzero"`
	// This field can be elided, and will marshal its zero value as "adaptive".
	Type constant.Adaptive `json:"type" default:"adaptive"`
	paramObj
}

// Controls how thinking content appears in the response. When set to `summarized`,
// thinking is returned normally. When set to `omitted`, thinking content is
// redacted but a signature is returned for multi-turn continuity. The default
// depends on the model; see
// [Controlling thinking display](https://platform.claude.com/docs/en/build-with-claude/thinking#controlling-thinking-display).
type BetaThinkingConfigAdaptiveDisplay string

const (
	BetaThinkingConfigAdaptiveDisplaySummarized BetaThinkingConfigAdaptiveDisplay = "summarized"
	BetaThinkingConfigAdaptiveDisplayOmitted    BetaThinkingConfigAdaptiveDisplay = "omitted"
	BetaThinkingConfigAdaptiveDisplayUpdates    BetaThinkingConfigAdaptiveDisplay = "updates"
	BetaThinkingConfigAdaptiveDisplayTitles     BetaThinkingConfigAdaptiveDisplay = "titles"
)

func NewBetaThinkingConfigBetweenToolsParam() BetaThinkingConfigBetweenToolsParam {
	return BetaThinkingConfigBetweenToolsParam{
		Type: "between_tools",
	}
}

// This struct has a constant value, construct it with
// [NewBetaThinkingConfigBetweenToolsParam].
type BetaThinkingConfigBetweenToolsParam struct {
	Type constant.BetweenTools `json:"type" default:"between_tools"`
	paramObj
}

func NewBetaThinkingConfigDisabledParam() BetaThinkingConfigDisabledParam {
	return BetaThinkingConfigDisabledParam{
		Type: "disabled",
	}
}

// This struct has a constant value, construct it with
// [NewBetaThinkingConfigDisabledParam].
type BetaThinkingConfigDisabledParam struct {
	Type constant.Disabled `json:"type" default:"disabled"`
	paramObj
}

// The properties BudgetTokens, Type are required.
type BetaThinkingConfigEnabledParam struct {
	// Determines how many tokens Claude can use for its internal reasoning process.
	// Larger budgets can enable more thorough analysis for complex problems, improving
	// response quality.
	//
	// Must be ≥1024 and less than `max_tokens`.
	//
	// See
	// [extended thinking](https://platform.claude.com/docs/en/build-with-claude/extended-thinking)
	// for details.
	BudgetTokens int64 `json:"budget_tokens" api:"required"`
	// Controls how thinking content appears in the response. When set to `summarized`,
	// thinking is returned normally. When set to `omitted`, thinking content is
	// redacted but a signature is returned for multi-turn continuity. The default
	// depends on the model; see
	// [Controlling thinking display](https://platform.claude.com/docs/en/build-with-claude/thinking#controlling-thinking-display).
	//
	// Any of "summarized", "omitted", "updates", "titles".
	Display BetaThinkingConfigEnabledDisplay `json:"display,omitzero"`
	// Controls for block binding: what happens when a thinking block this request
	// sends back fails the conversation check. `null`, absent or an empty object means
	// every default.
	BlockBinding BetaThinkingBlockBindingParam `json:"block_binding,omitzero"`
	// This field can be elided, and will marshal its zero value as "enabled".
	Type constant.Enabled `json:"type" default:"enabled"`
	paramObj
}

// Controls how thinking content appears in the response. When set to `summarized`,
// thinking is returned normally. When set to `omitted`, thinking content is
// redacted but a signature is returned for multi-turn continuity. The default
// depends on the model; see
// [Controlling thinking display](https://platform.claude.com/docs/en/build-with-claude/thinking#controlling-thinking-display).
type BetaThinkingConfigEnabledDisplay string

const (
	BetaThinkingConfigEnabledDisplaySummarized BetaThinkingConfigEnabledDisplay = "summarized"
	BetaThinkingConfigEnabledDisplayOmitted    BetaThinkingConfigEnabledDisplay = "omitted"
	BetaThinkingConfigEnabledDisplayUpdates    BetaThinkingConfigEnabledDisplay = "updates"
	BetaThinkingConfigEnabledDisplayTitles     BetaThinkingConfigEnabledDisplay = "titles"
)

func BetaThinkingConfigParamOfEnabled(budgetTokens int64) BetaThinkingConfigParamUnion {
	var enabled BetaThinkingConfigEnabledParam
	enabled.BudgetTokens = budgetTokens
	return BetaThinkingConfigParamUnion{OfEnabled: &enabled}
}

// Configuration for Claude's thinking.
//
// With `{"type": "adaptive"}`, Claude decides when and how much to think. With
// `{"type": "enabled"}` (manual extended thinking), you set a `budget_tokens` of
// at least 1,024. Thinking tokens count toward your `max_tokens` limit.
//
// Which `type` values are accepted, and what happens when you omit `thinking`,
// depend on the model. See
// [thinking](https://platform.claude.com/docs/en/build-with-claude/thinking#configuring-thinking)
// for each model's behavior.
//
// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaThinkingConfigParamUnion struct {
	OfEnabled      *BetaThinkingConfigEnabledParam      `json:",omitzero,inline" variant:"enabled"`
	OfDisabled     *BetaThinkingConfigDisabledParam     `json:",omitzero,inline" variant:"disabled"`
	OfBetweenTools *BetaThinkingConfigBetweenToolsParam `json:",omitzero,inline" variant:"between_tools"`
	OfAdaptive     *BetaThinkingConfigAdaptiveParam     `json:",omitzero,inline" variant:"adaptive"`
	paramUnion     `discriminator:"type"`
}

type BetaThinkingDelta struct {
	// Estimated number of thinking tokens generated since the previous count in this
	// response. Sum the values across the response's `thinking_delta` events for a
	// progress indicator. Present whenever the `thinking-token-count-2026-05-13` beta
	// is set; `null` unless thinking text is being withheld (for example, when
	// `thinking.display` is `"omitted"`) and a count is due. Each count is a
	// non-negative multiple of a fixed quantum and the cadence is rate-limited, so
	// this is a deliberately lossy display hint, not a billable count;
	// `usage.output_tokens` remains authoritative.
	EstimatedTokens int64 `json:"estimated_tokens" api:"required"`
	// The incremental `thinking` text for this content block. Concatenate the
	// `thinking` values of successive `thinking_delta` events to assemble the block's
	// full `thinking` value.
	Thinking string                 `json:"thinking" api:"required"`
	Type     constant.ThinkingDelta `json:"type" default:"thinking_delta"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EstimatedTokens respjson.Field
		Thinking        respjson.Field
		Type            respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

type BetaThinkingDroppedInputTransformation struct {
	// Where the removed block was in your request, as `messages.{i}.content.{j}`: `i`
	// indexes the `messages` array you sent and `j` that message's `content` array —
	// the same form error messages use.
	Path string `json:"path" api:"required"`
	// Which binding check removed the block: `model_binding_mismatch` — it was created
	// by a model whose reasoning the requested model may not read;
	// `prefix_binding_mismatch` — the conversation before it differs from the
	// conversation it was created in (the rest of that turn's consecutive thinking
	// blocks are removed with it, each with this reason);
	// `organization_binding_mismatch` — it was created under a different organization
	// (an Anthropic organization, AWS account or Google Cloud project) and this
	// organization is not one of its additional organizations;
	// `end_user_binding_mismatch` — it was created for a different end user, or was
	// removed by the consumer-organization binding. A block that would fail several
	// checks reports one reason, in this order of precedence:
	// `organization_binding_mismatch`, `end_user_binding_mismatch`,
	// `model_binding_mismatch`, `prefix_binding_mismatch`.
	//
	// Any of "model_binding_mismatch", "prefix_binding_mismatch",
	// "organization_binding_mismatch", "end_user_binding_mismatch".
	Reason BetaThinkingDroppedInputTransformationReason `json:"reason" api:"required"`
	// Always `thinking_dropped` for this entry type.
	Type constant.ThinkingDropped `json:"type" default:"thinking_dropped"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Path        respjson.Field
		Reason      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Which binding check removed the block: `model_binding_mismatch` — it was created
// by a model whose reasoning the requested model may not read;
// `prefix_binding_mismatch` — the conversation before it differs from the
// conversation it was created in (the rest of that turn's consecutive thinking
// blocks are removed with it, each with this reason);
// `organization_binding_mismatch` — it was created under a different organization
// (an Anthropic organization, AWS account or Google Cloud project) and this
// organization is not one of its additional organizations;
// `end_user_binding_mismatch` — it was created for a different end user, or was
// removed by the consumer-organization binding. A block that would fail several
// checks reports one reason, in this order of precedence:
// `organization_binding_mismatch`, `end_user_binding_mismatch`,
// `model_binding_mismatch`, `prefix_binding_mismatch`.
type BetaThinkingDroppedInputTransformationReason string

const (
	BetaThinkingDroppedInputTransformationReasonModelBindingMismatch        BetaThinkingDroppedInputTransformationReason = "model_binding_mismatch"
	BetaThinkingDroppedInputTransformationReasonPrefixBindingMismatch       BetaThinkingDroppedInputTransformationReason = "prefix_binding_mismatch"
	BetaThinkingDroppedInputTransformationReasonOrganizationBindingMismatch BetaThinkingDroppedInputTransformationReason = "organization_binding_mismatch"
	BetaThinkingDroppedInputTransformationReasonEndUserBindingMismatch      BetaThinkingDroppedInputTransformationReason = "end_user_binding_mismatch"
)

type BetaThinkingMismatchAllowedInputTransformation struct {
	// Where the block is in your request, as `messages.{i}.content.{j}`: `i` indexes
	// the `messages` array you sent and `j` that message's `content` array — the same
	// form error messages use.
	Path string `json:"path" api:"required"`
	// Which binding check the block failed; the block was shown to the model all the
	// same. Always `prefix_binding_mismatch` today — the conversation before the block
	// differs from the conversation it was created in, or the block carries no record
	// of one on a model that requires it. Were the check enforced for this request,
	// the block would have been removed or the request rejected
	// (`thinking.block_binding.prefix_mismatch_behavior`). A removal also takes the
	// rest of that turn's consecutive thinking blocks, whereas here each block is
	// checked on its own, so `thinking_mismatch_allowed` entries are a lower bound on
	// what enforcement would remove.
	//
	// Any of "model_binding_mismatch", "prefix_binding_mismatch",
	// "organization_binding_mismatch", "end_user_binding_mismatch".
	Reason BetaThinkingMismatchAllowedInputTransformationReason `json:"reason" api:"required"`
	// Always `thinking_mismatch_allowed` for this entry type.
	Type constant.ThinkingMismatchAllowed `json:"type" default:"thinking_mismatch_allowed"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Path        respjson.Field
		Reason      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Which binding check the block failed; the block was shown to the model all the
// same. Always `prefix_binding_mismatch` today — the conversation before the block
// differs from the conversation it was created in, or the block carries no record
// of one on a model that requires it. Were the check enforced for this request,
// the block would have been removed or the request rejected
// (`thinking.block_binding.prefix_mismatch_behavior`). A removal also takes the
// rest of that turn's consecutive thinking blocks, whereas here each block is
// checked on its own, so `thinking_mismatch_allowed` entries are a lower bound on
// what enforcement would remove.
type BetaThinkingMismatchAllowedInputTransformationReason string

const (
	BetaThinkingMismatchAllowedInputTransformationReasonModelBindingMismatch        BetaThinkingMismatchAllowedInputTransformationReason = "model_binding_mismatch"
	BetaThinkingMismatchAllowedInputTransformationReasonPrefixBindingMismatch       BetaThinkingMismatchAllowedInputTransformationReason = "prefix_binding_mismatch"
	BetaThinkingMismatchAllowedInputTransformationReasonOrganizationBindingMismatch BetaThinkingMismatchAllowedInputTransformationReason = "organization_binding_mismatch"
	BetaThinkingMismatchAllowedInputTransformationReasonEndUserBindingMismatch      BetaThinkingMismatchAllowedInputTransformationReason = "end_user_binding_mismatch"
)

// What happens when a thinking block in `messages` fails the conversation check:
// it was created in a different conversation, or the messages before it have
// changed since. `"error"` (the default) fails the request with a 400 error.
// `"drop_block"` removes the failing blocks and the request proceeds; the model no
// longer sees the dropped reasoning.
type BetaThinkingPrefixMismatchBehavior string

const (
	BetaThinkingPrefixMismatchBehaviorError     BetaThinkingPrefixMismatchBehavior = "error"
	BetaThinkingPrefixMismatchBehaviorDropBlock BetaThinkingPrefixMismatchBehavior = "drop_block"
)

// The properties Type, Value are required.
type BetaThinkingTurnsParam struct {
	Value int64 `json:"value" api:"required"`
	// This field can be elided, and will marshal its zero value as "thinking_turns".
	Type constant.ThinkingTurns `json:"type" default:"thinking_turns"`
	paramObj
}

// Resume from the response named by `previous_message_id`.
//
// The properties PreviousMessageID, Type are required.
type BetaThreadContinueParams struct {
	// The `id` of the previous response in this Thread.
	PreviousMessageID string `json:"previous_message_id" api:"required"`
	// This field can be elided, and will marshal its zero value as "continue".
	Type constant.Continue `json:"type" default:"continue"`
	paramObj
}

func NewBetaThreadCreateParams() BetaThreadCreateParams {
	return BetaThreadCreateParams{
		Type: "create",
	}
}

// Start holding conversation state under this response's `id`.
//
// This struct has a constant value, construct it with [NewBetaThreadCreateParams].
type BetaThreadCreateParams struct {
	Type constant.Create `json:"type" default:"create"`
	paramObj
}

// User-configurable total token budget across contexts.
//
// The properties Total, Type are required.
type BetaTokenTaskBudgetParam struct {
	// Total token budget across all contexts in the session.
	Total int64 `json:"total" api:"required"`
	// Remaining tokens in the budget. Use this to track usage across contexts when
	// implementing compaction client-side. Defaults to total if not provided.
	Remaining param.Opt[int64] `json:"remaining,omitzero"`
	// The budget type. Currently only 'tokens' is supported.
	//
	// This field can be elided, and will marshal its zero value as "tokens".
	Type constant.Tokens `json:"type" default:"tokens"`
	paramObj
}

// The properties InputSchema, Name are required.
type BetaToolParam struct {
	// [JSON schema](https://json-schema.org/draft/2020-12) for this tool's input.
	//
	// This defines the shape of the `input` that your tool accepts and that the model
	// will produce.
	InputSchema BetaToolInputSchemaParam `json:"input_schema,omitzero" api:"required"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name string `json:"name" api:"required"`
	// Enable eager input streaming for this tool. When true, tool input parameters
	// will be streamed incrementally as they are generated, and types will be inferred
	// on-the-fly rather than buffering the full JSON output. When false, streaming is
	// disabled for this tool even if the fine-grained-tool-streaming beta is active.
	// When null (default), uses the default behavior based on beta headers.
	EagerInputStreaming param.Opt[bool] `json:"eager_input_streaming,omitzero"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Description of what this tool does.
	//
	// Tool descriptions should be as detailed as possible. The more information that
	// the model has about what the tool is and how to use it, the better it will
	// perform. You can use natural language descriptions to reinforce important
	// aspects of the tool input JSON schema.
	Description param.Opt[string] `json:"description,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// Any of "custom".
	Type BetaToolType `json:"type,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl  BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	InputExamples []map[string]any               `json:"input_examples,omitzero"`
	paramObj
}

// [JSON schema](https://json-schema.org/draft/2020-12) for this tool's input.
//
// This defines the shape of the `input` that your tool accepts and that the model
// will produce.
//
// The property Type is required.
type BetaToolInputSchemaParam struct {
	Properties any      `json:"properties,omitzero"`
	Required   []string `json:"required,omitzero"`
	// This field can be elided, and will marshal its zero value as "object".
	Type        constant.Object `json:"type" default:"object"`
	ExtraFields map[string]any  `json:"-" api:"extrafields"`
	paramObj
}

type BetaToolType string

const (
	BetaToolTypeCustom BetaToolType = "custom"
)

type BetaToolBash20241022 struct {
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.Bash         `json:"name" default:"bash"`
	Type constant.Bash20241022 `json:"type" default:"bash_20241022"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading  bool             `json:"defer_loading"`
	InputExamples []map[string]any `json:"input_examples"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name           respjson.Field
		Type           respjson.Field
		AllowedCallers respjson.Field
		CacheControl   respjson.Field
		DeferLoading   respjson.Field
		InputExamples  respjson.Field
		Strict         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// The properties Name, Type are required.
type BetaToolBash20241022Param struct {
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl  BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	InputExamples []map[string]any               `json:"input_examples,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as "bash".
	Name constant.Bash `json:"name" default:"bash"`
	// This field can be elided, and will marshal its zero value as "bash_20241022".
	Type constant.Bash20241022 `json:"type" default:"bash_20241022"`
	paramObj
}

type BetaToolBash20250124 struct {
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.Bash         `json:"name" default:"bash"`
	Type constant.Bash20250124 `json:"type" default:"bash_20250124"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading  bool             `json:"defer_loading"`
	InputExamples []map[string]any `json:"input_examples"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name           respjson.Field
		Type           respjson.Field
		AllowedCallers respjson.Field
		CacheControl   respjson.Field
		DeferLoading   respjson.Field
		InputExamples  respjson.Field
		Strict         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// The properties Name, Type are required.
type BetaToolBash20250124Param struct {
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl  BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	InputExamples []map[string]any               `json:"input_examples,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as "bash".
	Name constant.Bash `json:"name" default:"bash"`
	// This field can be elided, and will marshal its zero value as "bash_20250124".
	Type constant.Bash20250124 `json:"type" default:"bash_20250124"`
	paramObj
}

// Reference to a single MCP tool by its server and remote name; the same
// `server_name`/`name` pair `mcp_tool_use` carries.
//
// The properties Name, ServerName, Type are required.
type BetaToolChangeMCPToolReferenceParam struct {
	Name       string `json:"name" api:"required"`
	ServerName string `json:"server_name" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "mcp_tool_reference".
	Type constant.MCPToolReference `json:"type" default:"mcp_tool_reference"`
	paramObj
}

// Reference to every tool in the named MCP server's toolset.
//
// The properties ServerName, Type are required.
type BetaToolChangeMCPToolsetReferenceParam struct {
	ServerName string `json:"server_name" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "mcp_toolset_reference".
	Type constant.MCPToolsetReference `json:"type" default:"mcp_toolset_reference"`
	paramObj
}

// A tool defined by value, as a `compaction` block's `tool_changes` entry reports
// it: `definition` is the tool's definition as it was sent, in the form of a
// `tools` entry, without `cache_control`. Send it back unchanged with the block.
type BetaToolChangeToolDefinition struct {
	Definition BetaResponseToolUnion   `json:"definition" api:"required"`
	Type       constant.ToolDefinition `json:"type" default:"tool_definition"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Definition  respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// A tool defined by value: `definition` is a `tools` entry (any kind `tools`
// accepts, an MCP toolset included). An `mcp_toolset` given here also requires
// `mcp-client-2026-09-15` or a later MCP beta.
//
// The properties Definition, Type are required.
type BetaToolChangeToolDefinitionParam struct {
	Definition BetaToolUnionParam `json:"definition,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "tool_definition".
	Type constant.ToolDefinition `json:"type" default:"tool_definition"`
	paramObj
}

// Reference to a single tool, by the name the model uses to call it: a tool
// declared in `tools` or defined by an earlier `tool_addition` block. Does not
// accept the composed `{server}_{name}` form the server assigns to MCP-resolved
// tools; use `mcp_tool_reference` or `mcp_toolset_reference` for those.
//
// The properties Name, Type are required.
type BetaToolChangeToolReferenceParam struct {
	Name string `json:"name" api:"required"`
	// This field can be elided, and will marshal its zero value as "tool_reference".
	Type constant.ToolReference `json:"type" default:"tool_reference"`
	paramObj
}

func BetaToolChoiceParamOfTool(name string) BetaToolChoiceUnionParam {
	var tool BetaToolChoiceToolParam
	tool.Name = name
	return BetaToolChoiceUnionParam{OfTool: &tool}
}

// How the model should use the provided tools. The model can use a specific tool,
// any available tool, decide by itself, or not use tools at all.
//
// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaToolChoiceUnionParam struct {
	OfAuto     *BetaToolChoiceAutoParam `json:",omitzero,inline" variant:"auto"`
	OfAny      *BetaToolChoiceAnyParam  `json:",omitzero,inline" variant:"any"`
	OfTool     *BetaToolChoiceToolParam `json:",omitzero,inline" variant:"tool"`
	OfNone     *BetaToolChoiceNoneParam `json:",omitzero,inline" variant:"none"`
	paramUnion `discriminator:"type"`
}

// The model will use any available tools.
//
// The property Type is required.
type BetaToolChoiceAnyParam struct {
	// Whether to disable parallel tool use.
	//
	// Defaults to `false`. If set to `true`, the model will output exactly one tool
	// use.
	DisableParallelToolUse param.Opt[bool] `json:"disable_parallel_tool_use,omitzero"`
	// This field can be elided, and will marshal its zero value as "any".
	Type constant.Any `json:"type" default:"any"`
	paramObj
}

// The model will automatically decide whether to use tools.
//
// The property Type is required.
type BetaToolChoiceAutoParam struct {
	// Whether to disable parallel tool use.
	//
	// Defaults to `false`. If set to `true`, the model will output at most one tool
	// use.
	DisableParallelToolUse param.Opt[bool] `json:"disable_parallel_tool_use,omitzero"`
	// This field can be elided, and will marshal its zero value as "auto".
	Type constant.Auto `json:"type" default:"auto"`
	paramObj
}

func NewBetaToolChoiceNoneParam() BetaToolChoiceNoneParam {
	return BetaToolChoiceNoneParam{
		Type: "none",
	}
}

// The model will not be allowed to use tools.
//
// This struct has a constant value, construct it with
// [NewBetaToolChoiceNoneParam].
type BetaToolChoiceNoneParam struct {
	Type constant.None `json:"type" default:"none"`
	paramObj
}

// The model will use the specified tool with `tool_choice.name`.
//
// The properties Name, Type are required.
type BetaToolChoiceToolParam struct {
	// The name of the tool to use.
	Name string `json:"name" api:"required"`
	// Whether to disable parallel tool use.
	//
	// Defaults to `false`. If set to `true`, the model will output exactly one tool
	// use.
	DisableParallelToolUse param.Opt[bool] `json:"disable_parallel_tool_use,omitzero"`
	// This field can be elided, and will marshal its zero value as "tool".
	Type constant.Tool `json:"type" default:"tool"`
	paramObj
}

type BetaToolComputerUse20241022 struct {
	// The height of the display in pixels.
	DisplayHeightPx int64 `json:"display_height_px" api:"required"`
	// The width of the display in pixels.
	DisplayWidthPx int64 `json:"display_width_px" api:"required"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.Computer         `json:"name" default:"computer"`
	Type constant.Computer20241022 `json:"type" default:"computer_20241022"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading bool `json:"defer_loading"`
	// The X11 display number (e.g. 0, 1) for the display.
	DisplayNumber int64            `json:"display_number" api:"nullable"`
	InputExamples []map[string]any `json:"input_examples"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DisplayHeightPx respjson.Field
		DisplayWidthPx  respjson.Field
		Name            respjson.Field
		Type            respjson.Field
		AllowedCallers  respjson.Field
		CacheControl    respjson.Field
		DeferLoading    respjson.Field
		DisplayNumber   respjson.Field
		InputExamples   respjson.Field
		Strict          respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// The properties DisplayHeightPx, DisplayWidthPx, Name, Type are required.
type BetaToolComputerUse20241022Param struct {
	// The height of the display in pixels.
	DisplayHeightPx int64 `json:"display_height_px" api:"required"`
	// The width of the display in pixels.
	DisplayWidthPx int64 `json:"display_width_px" api:"required"`
	// The X11 display number (e.g. 0, 1) for the display.
	DisplayNumber param.Opt[int64] `json:"display_number,omitzero"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl  BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	InputExamples []map[string]any               `json:"input_examples,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as "computer".
	Name constant.Computer `json:"name" default:"computer"`
	// This field can be elided, and will marshal its zero value as
	// "computer_20241022".
	Type constant.Computer20241022 `json:"type" default:"computer_20241022"`
	paramObj
}

type BetaToolComputerUse20250124 struct {
	// The height of the display in pixels.
	DisplayHeightPx int64 `json:"display_height_px" api:"required"`
	// The width of the display in pixels.
	DisplayWidthPx int64 `json:"display_width_px" api:"required"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.Computer         `json:"name" default:"computer"`
	Type constant.Computer20250124 `json:"type" default:"computer_20250124"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading bool `json:"defer_loading"`
	// The X11 display number (e.g. 0, 1) for the display.
	DisplayNumber int64            `json:"display_number" api:"nullable"`
	InputExamples []map[string]any `json:"input_examples"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DisplayHeightPx respjson.Field
		DisplayWidthPx  respjson.Field
		Name            respjson.Field
		Type            respjson.Field
		AllowedCallers  respjson.Field
		CacheControl    respjson.Field
		DeferLoading    respjson.Field
		DisplayNumber   respjson.Field
		InputExamples   respjson.Field
		Strict          respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// The properties DisplayHeightPx, DisplayWidthPx, Name, Type are required.
type BetaToolComputerUse20250124Param struct {
	// The height of the display in pixels.
	DisplayHeightPx int64 `json:"display_height_px" api:"required"`
	// The width of the display in pixels.
	DisplayWidthPx int64 `json:"display_width_px" api:"required"`
	// The X11 display number (e.g. 0, 1) for the display.
	DisplayNumber param.Opt[int64] `json:"display_number,omitzero"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl  BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	InputExamples []map[string]any               `json:"input_examples,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as "computer".
	Name constant.Computer `json:"name" default:"computer"`
	// This field can be elided, and will marshal its zero value as
	// "computer_20250124".
	Type constant.Computer20250124 `json:"type" default:"computer_20250124"`
	paramObj
}

type BetaToolComputerUse20251124 struct {
	// The height of the display in pixels.
	DisplayHeightPx int64 `json:"display_height_px" api:"required"`
	// The width of the display in pixels.
	DisplayWidthPx int64 `json:"display_width_px" api:"required"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.Computer         `json:"name" default:"computer"`
	Type constant.Computer20251124 `json:"type" default:"computer_20251124"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading bool `json:"defer_loading"`
	// The X11 display number (e.g. 0, 1) for the display.
	DisplayNumber int64 `json:"display_number" api:"nullable"`
	// Whether to enable an action to take a zoomed-in screenshot of the screen.
	EnableZoom    bool             `json:"enable_zoom"`
	InputExamples []map[string]any `json:"input_examples"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DisplayHeightPx respjson.Field
		DisplayWidthPx  respjson.Field
		Name            respjson.Field
		Type            respjson.Field
		AllowedCallers  respjson.Field
		CacheControl    respjson.Field
		DeferLoading    respjson.Field
		DisplayNumber   respjson.Field
		EnableZoom      respjson.Field
		InputExamples   respjson.Field
		Strict          respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// The properties DisplayHeightPx, DisplayWidthPx, Name, Type are required.
type BetaToolComputerUse20251124Param struct {
	// The height of the display in pixels.
	DisplayHeightPx int64 `json:"display_height_px" api:"required"`
	// The width of the display in pixels.
	DisplayWidthPx int64 `json:"display_width_px" api:"required"`
	// The X11 display number (e.g. 0, 1) for the display.
	DisplayNumber param.Opt[int64] `json:"display_number,omitzero"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// Whether to enable an action to take a zoomed-in screenshot of the screen.
	EnableZoom param.Opt[bool] `json:"enable_zoom,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl  BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	InputExamples []map[string]any               `json:"input_examples,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as "computer".
	Name constant.Computer `json:"name" default:"computer"`
	// This field can be elided, and will marshal its zero value as
	// "computer_20251124".
	Type constant.Computer20251124 `json:"type" default:"computer_20251124"`
	paramObj
}

type BetaToolReferenceBlock struct {
	ToolName string                 `json:"tool_name" api:"required"`
	Type     constant.ToolReference `json:"type" default:"tool_reference"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ToolName    respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Tool reference block that can be included in tool_result content.
//
// The properties ToolName, Type are required.
type BetaToolReferenceBlockParam struct {
	ToolName string `json:"tool_name" api:"required"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// This field can be elided, and will marshal its zero value as "tool_reference".
	Type constant.ToolReference `json:"type" default:"tool_reference"`
	paramObj
}

// The properties ToolUseID, Type are required.
type BetaToolResultBlockParam struct {
	ToolUseID string `json:"tool_use_id" api:"required"`
	// For a toolset member tool_result, the toolset family of the paired tool_use.
	ToolsetName param.Opt[string] `json:"toolset_name,omitzero"`
	IsError     param.Opt[bool]   `json:"is_error,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam         `json:"cache_control,omitzero"`
	Content      []BetaToolResultBlockParamContentUnion `json:"content,omitzero"`
	// The state of the tool call after this result. `running` keeps the call open, so
	// that later `user` messages can send more results for it. `running` works only
	// for a call to a custom tool that the request defines, and only when the model
	// made that call directly, not from code execution. The request must then declare
	// the `wait_20261101` tool. `completed` and `failed` end the call, and `failed`
	// means the same as `is_error: true`. `status` and `is_error` cannot be sent
	// together. Without `status`, the call ends as `failed` if `is_error` is true, and
	// as `completed` otherwise.
	//
	// Any of "running", "completed", "failed".
	Status BetaToolResultBlockParamStatus `json:"status,omitzero"`
	// This field can be elided, and will marshal its zero value as "tool_result".
	Type constant.ToolResult `json:"type" default:"tool_result"`
	paramObj
}

func NewBetaToolResultTextBlockParam(toolUseID string, text string, isError bool) BetaToolResultBlockParam {
	var p BetaToolResultBlockParam
	p.ToolUseID = toolUseID
	p.IsError = param.Opt[bool]{Value: isError}
	p.Content = []BetaToolResultBlockParamContentUnion{
		{OfText: &BetaTextBlockParam{Text: text}},
	}
	return p
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaToolResultBlockParamContentUnion struct {
	OfText          *BetaTextBlockParam            `json:",omitzero,inline" variant:"text"`
	OfImage         *BetaImageBlockParam           `json:",omitzero,inline" variant:"image"`
	OfSearchResult  *BetaSearchResultBlockParam    `json:",omitzero,inline" variant:"search_result"`
	OfDocument      *BetaRequestDocumentBlockParam `json:",omitzero,inline" variant:"document"`
	OfToolReference *BetaToolReferenceBlockParam   `json:",omitzero,inline" variant:"tool_reference"`
	OfBrowserState  *BetaBrowserStateBlockParam    `json:",omitzero,inline" variant:"browser_state"`
	paramUnion      `discriminator:"type"`
}

// The state of the tool call after this result. `running` keeps the call open, so
// that later `user` messages can send more results for it. `running` works only
// for a call to a custom tool that the request defines, and only when the model
// made that call directly, not from code execution. The request must then declare
// the `wait_20261101` tool. `completed` and `failed` end the call, and `failed`
// means the same as `is_error: true`. `status` and `is_error` cannot be sent
// together. Without `status`, the call ends as `failed` if `is_error` is true, and
// as `completed` otherwise.
type BetaToolResultBlockParamStatus string

const (
	BetaToolResultBlockParamStatusRunning   BetaToolResultBlockParamStatus = "running"
	BetaToolResultBlockParamStatusCompleted BetaToolResultBlockParamStatus = "completed"
	BetaToolResultBlockParamStatusFailed    BetaToolResultBlockParamStatus = "failed"
)

type BetaToolSearchToolBm25_20251119 struct {
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.ToolSearchToolBm25 `json:"name" default:"tool_search_tool_bm25"`
	// Any of "tool_search_tool_bm25_20251119", "tool_search_tool_bm25".
	Type BetaToolSearchToolBm25_20251119Type `json:"type" api:"required"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading bool `json:"defer_loading"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name           respjson.Field
		Type           respjson.Field
		AllowedCallers respjson.Field
		CacheControl   respjson.Field
		DeferLoading   respjson.Field
		Strict         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

type BetaToolSearchToolBm25_20251119Type string

const (
	BetaToolSearchToolBm25_20251119TypeToolSearchToolBm25_20251119 BetaToolSearchToolBm25_20251119Type = "tool_search_tool_bm25_20251119"
	BetaToolSearchToolBm25_20251119TypeToolSearchToolBm25          BetaToolSearchToolBm25_20251119Type = "tool_search_tool_bm25"
)

// The properties Name, Type are required.
type BetaToolSearchToolBm25_20251119Param struct {
	// Any of "tool_search_tool_bm25_20251119", "tool_search_tool_bm25".
	Type BetaToolSearchToolBm25_20251119Type `json:"type,omitzero" api:"required"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl  BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	InputExamples []map[string]any               `json:"input_examples,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as
	// "tool_search_tool_bm25".
	Name constant.ToolSearchToolBm25 `json:"name" default:"tool_search_tool_bm25"`
	paramObj
}

type BetaToolSearchToolRegex20251119 struct {
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.ToolSearchToolRegex `json:"name" default:"tool_search_tool_regex"`
	// Any of "tool_search_tool_regex_20251119", "tool_search_tool_regex".
	Type BetaToolSearchToolRegex20251119Type `json:"type" api:"required"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading bool `json:"defer_loading"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name           respjson.Field
		Type           respjson.Field
		AllowedCallers respjson.Field
		CacheControl   respjson.Field
		DeferLoading   respjson.Field
		Strict         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

type BetaToolSearchToolRegex20251119Type string

const (
	BetaToolSearchToolRegex20251119TypeToolSearchToolRegex20251119 BetaToolSearchToolRegex20251119Type = "tool_search_tool_regex_20251119"
	BetaToolSearchToolRegex20251119TypeToolSearchToolRegex         BetaToolSearchToolRegex20251119Type = "tool_search_tool_regex"
)

// The properties Name, Type are required.
type BetaToolSearchToolRegex20251119Param struct {
	// Any of "tool_search_tool_regex_20251119", "tool_search_tool_regex".
	Type BetaToolSearchToolRegex20251119Type `json:"type,omitzero" api:"required"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as
	// "tool_search_tool_regex".
	Name constant.ToolSearchToolRegex `json:"name" default:"tool_search_tool_regex"`
	paramObj
}

type BetaToolSearchToolResultBlock struct {
	Content   BetaToolSearchToolResultBlockContentUnion `json:"content" api:"required"`
	ToolUseID string                                    `json:"tool_use_id" api:"required"`
	Type      constant.ToolSearchToolResult             `json:"type" default:"tool_search_tool_result"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content     respjson.Field
		ToolUseID   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// BetaToolSearchToolResultBlockContentUnion contains all possible properties and
// values from [BetaToolSearchToolResultErrorObject],
// [BetaToolSearchToolSearchResultBlock].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaToolSearchToolResultBlockContentUnion struct {
	// This field is from variant [BetaToolSearchToolResultErrorObject].
	ErrorCode BetaToolSearchToolResultErrorObjectErrorCode `json:"error_code"`
	// This field is from variant [BetaToolSearchToolResultErrorObject].
	ErrorMessage string `json:"error_message"`
	Type         string `json:"type"`
	// This field is from variant [BetaToolSearchToolSearchResultBlock].
	ToolReferences []BetaToolReferenceBlock `json:"tool_references"`
	JSON           struct {
		ErrorCode      respjson.Field
		ErrorMessage   respjson.Field
		Type           respjson.Field
		ToolReferences respjson.Field
		raw            string
	} `json:"-"`
}

// The properties Content, ToolUseID, Type are required.
type BetaToolSearchToolResultBlockParam struct {
	Content   BetaToolSearchToolResultBlockParamContentUnion `json:"content,omitzero" api:"required"`
	ToolUseID string                                         `json:"tool_use_id" api:"required"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "tool_search_tool_result".
	Type constant.ToolSearchToolResult `json:"type" default:"tool_search_tool_result"`
	paramObj
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaToolSearchToolResultBlockParamContentUnion struct {
	OfRequestToolSearchToolResultError       *BetaToolSearchToolResultErrorParam       `json:",omitzero,inline"`
	OfRequestToolSearchToolSearchResultBlock *BetaToolSearchToolSearchResultBlockParam `json:",omitzero,inline"`
	paramUnion
}

type BetaToolSearchToolResultErrorObject struct {
	// Any of "invalid_tool_input", "unavailable", "too_many_requests",
	// "execution_time_exceeded".
	ErrorCode    BetaToolSearchToolResultErrorObjectErrorCode `json:"error_code" api:"required"`
	ErrorMessage string                                       `json:"error_message" api:"required"`
	Type         constant.ToolSearchToolResultError           `json:"type" default:"tool_search_tool_result_error"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ErrorCode    respjson.Field
		ErrorMessage respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

type BetaToolSearchToolResultErrorObjectErrorCode string

const (
	BetaToolSearchToolResultErrorObjectErrorCodeInvalidToolInput      BetaToolSearchToolResultErrorObjectErrorCode = "invalid_tool_input"
	BetaToolSearchToolResultErrorObjectErrorCodeUnavailable           BetaToolSearchToolResultErrorObjectErrorCode = "unavailable"
	BetaToolSearchToolResultErrorObjectErrorCodeTooManyRequests       BetaToolSearchToolResultErrorObjectErrorCode = "too_many_requests"
	BetaToolSearchToolResultErrorObjectErrorCodeExecutionTimeExceeded BetaToolSearchToolResultErrorObjectErrorCode = "execution_time_exceeded"
)

// The properties ErrorCode, Type are required.
type BetaToolSearchToolResultErrorParam struct {
	// Any of "invalid_tool_input", "unavailable", "too_many_requests",
	// "execution_time_exceeded".
	ErrorCode    BetaToolSearchToolResultErrorParamErrorCode `json:"error_code,omitzero" api:"required"`
	ErrorMessage param.Opt[string]                           `json:"error_message,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "tool_search_tool_result_error".
	Type constant.ToolSearchToolResultError `json:"type" default:"tool_search_tool_result_error"`
	paramObj
}

type BetaToolSearchToolResultErrorParamErrorCode string

const (
	BetaToolSearchToolResultErrorParamErrorCodeInvalidToolInput      BetaToolSearchToolResultErrorParamErrorCode = "invalid_tool_input"
	BetaToolSearchToolResultErrorParamErrorCodeUnavailable           BetaToolSearchToolResultErrorParamErrorCode = "unavailable"
	BetaToolSearchToolResultErrorParamErrorCodeTooManyRequests       BetaToolSearchToolResultErrorParamErrorCode = "too_many_requests"
	BetaToolSearchToolResultErrorParamErrorCodeExecutionTimeExceeded BetaToolSearchToolResultErrorParamErrorCode = "execution_time_exceeded"
)

type BetaToolSearchToolSearchResultBlock struct {
	ToolReferences []BetaToolReferenceBlock            `json:"tool_references" api:"required"`
	Type           constant.ToolSearchToolSearchResult `json:"type" default:"tool_search_tool_search_result"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ToolReferences respjson.Field
		Type           respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// The properties ToolReferences, Type are required.
type BetaToolSearchToolSearchResultBlockParam struct {
	ToolReferences []BetaToolReferenceBlockParam `json:"tool_references,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "tool_search_tool_search_result".
	Type constant.ToolSearchToolSearchResult `json:"type" default:"tool_search_tool_search_result"`
	paramObj
}

type BetaToolTextEditor20241022 struct {
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.StrReplaceEditor   `json:"name" default:"str_replace_editor"`
	Type constant.TextEditor20241022 `json:"type" default:"text_editor_20241022"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading  bool             `json:"defer_loading"`
	InputExamples []map[string]any `json:"input_examples"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name           respjson.Field
		Type           respjson.Field
		AllowedCallers respjson.Field
		CacheControl   respjson.Field
		DeferLoading   respjson.Field
		InputExamples  respjson.Field
		Strict         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// The properties Name, Type are required.
type BetaToolTextEditor20241022Param struct {
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl  BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	InputExamples []map[string]any               `json:"input_examples,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as
	// "str_replace_editor".
	Name constant.StrReplaceEditor `json:"name" default:"str_replace_editor"`
	// This field can be elided, and will marshal its zero value as
	// "text_editor_20241022".
	Type constant.TextEditor20241022 `json:"type" default:"text_editor_20241022"`
	paramObj
}

type BetaToolTextEditor20250124 struct {
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.StrReplaceEditor   `json:"name" default:"str_replace_editor"`
	Type constant.TextEditor20250124 `json:"type" default:"text_editor_20250124"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading  bool             `json:"defer_loading"`
	InputExamples []map[string]any `json:"input_examples"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name           respjson.Field
		Type           respjson.Field
		AllowedCallers respjson.Field
		CacheControl   respjson.Field
		DeferLoading   respjson.Field
		InputExamples  respjson.Field
		Strict         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// The properties Name, Type are required.
type BetaToolTextEditor20250124Param struct {
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl  BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	InputExamples []map[string]any               `json:"input_examples,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as
	// "str_replace_editor".
	Name constant.StrReplaceEditor `json:"name" default:"str_replace_editor"`
	// This field can be elided, and will marshal its zero value as
	// "text_editor_20250124".
	Type constant.TextEditor20250124 `json:"type" default:"text_editor_20250124"`
	paramObj
}

type BetaToolTextEditor20250429 struct {
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.StrReplaceBasedEditTool `json:"name" default:"str_replace_based_edit_tool"`
	Type constant.TextEditor20250429      `json:"type" default:"text_editor_20250429"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading  bool             `json:"defer_loading"`
	InputExamples []map[string]any `json:"input_examples"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name           respjson.Field
		Type           respjson.Field
		AllowedCallers respjson.Field
		CacheControl   respjson.Field
		DeferLoading   respjson.Field
		InputExamples  respjson.Field
		Strict         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// The properties Name, Type are required.
type BetaToolTextEditor20250429Param struct {
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl  BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	InputExamples []map[string]any               `json:"input_examples,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as
	// "str_replace_based_edit_tool".
	Name constant.StrReplaceBasedEditTool `json:"name" default:"str_replace_based_edit_tool"`
	// This field can be elided, and will marshal its zero value as
	// "text_editor_20250429".
	Type constant.TextEditor20250429 `json:"type" default:"text_editor_20250429"`
	paramObj
}

type BetaToolTextEditor20250728 struct {
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.StrReplaceBasedEditTool `json:"name" default:"str_replace_based_edit_tool"`
	Type constant.TextEditor20250728      `json:"type" default:"text_editor_20250728"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading  bool             `json:"defer_loading"`
	InputExamples []map[string]any `json:"input_examples"`
	// Maximum number of characters to display when viewing a file. If not specified,
	// defaults to displaying the full file.
	MaxCharacters int64 `json:"max_characters" api:"nullable"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name           respjson.Field
		Type           respjson.Field
		AllowedCallers respjson.Field
		CacheControl   respjson.Field
		DeferLoading   respjson.Field
		InputExamples  respjson.Field
		MaxCharacters  respjson.Field
		Strict         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// The properties Name, Type are required.
type BetaToolTextEditor20250728Param struct {
	// Maximum number of characters to display when viewing a file. If not specified,
	// defaults to displaying the full file.
	MaxCharacters param.Opt[int64] `json:"max_characters,omitzero"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl  BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	InputExamples []map[string]any               `json:"input_examples,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as
	// "str_replace_based_edit_tool".
	Name constant.StrReplaceBasedEditTool `json:"name" default:"str_replace_based_edit_tool"`
	// This field can be elided, and will marshal its zero value as
	// "text_editor_20250728".
	Type constant.TextEditor20250728 `json:"type" default:"text_editor_20250728"`
	paramObj
}

func BetaToolUnionParamOfTool(inputSchema BetaToolInputSchemaParam, name string) BetaToolUnionParam {
	var variant BetaToolParam
	variant.InputSchema = inputSchema
	variant.Name = name
	return BetaToolUnionParam{OfTool: &variant}
}

func BetaToolUnionParamOfComputerUseTool20241022(displayHeightPx int64, displayWidthPx int64) BetaToolUnionParam {
	var variant BetaToolComputerUse20241022Param
	variant.DisplayHeightPx = displayHeightPx
	variant.DisplayWidthPx = displayWidthPx
	return BetaToolUnionParam{OfComputerUseTool20241022: &variant}
}

func BetaToolUnionParamOfComputerUseTool20250124(displayHeightPx int64, displayWidthPx int64) BetaToolUnionParam {
	var variant BetaToolComputerUse20250124Param
	variant.DisplayHeightPx = displayHeightPx
	variant.DisplayWidthPx = displayWidthPx
	return BetaToolUnionParam{OfComputerUseTool20250124: &variant}
}

func BetaToolUnionParamOfComputerUseTool20251124(displayHeightPx int64, displayWidthPx int64) BetaToolUnionParam {
	var variant BetaToolComputerUse20251124Param
	variant.DisplayHeightPx = displayHeightPx
	variant.DisplayWidthPx = displayWidthPx
	return BetaToolUnionParam{OfComputerUseTool20251124: &variant}
}

func BetaToolUnionParamOfAdvisorTool20260301(model Model) BetaToolUnionParam {
	var variant BetaAdvisorTool20260301Param
	variant.Model = model
	return BetaToolUnionParam{OfAdvisorTool20260301: &variant}
}

func BetaToolUnionParamOfToolSearchToolBm25_20251119(type_ BetaToolSearchToolBm25_20251119Type) BetaToolUnionParam {
	var variant BetaToolSearchToolBm25_20251119Param
	variant.Type = type_
	return BetaToolUnionParam{OfToolSearchToolBm25_20251119: &variant}
}

func BetaToolUnionParamOfToolSearchToolRegex20251119(type_ BetaToolSearchToolRegex20251119Type) BetaToolUnionParam {
	var variant BetaToolSearchToolRegex20251119Param
	variant.Type = type_
	return BetaToolUnionParam{OfToolSearchToolRegex20251119: &variant}
}

func BetaToolUnionParamOfMCPToolset(mcpServerName string) BetaToolUnionParam {
	var variant BetaMCPToolsetParam
	variant.MCPServerName = mcpServerName
	return BetaToolUnionParam{OfMCPToolset: &variant}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaToolUnionParam struct {
	OfTool                        *BetaToolParam                        `json:",omitzero,inline"`
	OfBashTool20241022            *BetaToolBash20241022Param            `json:",omitzero,inline"`
	OfBashTool20250124            *BetaToolBash20250124Param            `json:",omitzero,inline"`
	OfCodeExecutionTool20250522   *BetaCodeExecutionTool20250522Param   `json:",omitzero,inline"`
	OfCodeExecutionTool20250825   *BetaCodeExecutionTool20250825Param   `json:",omitzero,inline"`
	OfCodeExecutionTool20260120   *BetaCodeExecutionTool20260120Param   `json:",omitzero,inline"`
	OfCodeExecutionTool20260521   *BetaCodeExecutionTool20260521Param   `json:",omitzero,inline"`
	OfBrowserToolset20260801      *BetaBrowserToolset20260801Param      `json:",omitzero,inline"`
	OfComputerUseTool20241022     *BetaToolComputerUse20241022Param     `json:",omitzero,inline"`
	OfMemoryTool20250818          *BetaMemoryTool20250818Param          `json:",omitzero,inline"`
	OfComputerUseTool20250124     *BetaToolComputerUse20250124Param     `json:",omitzero,inline"`
	OfTextEditor20241022          *BetaToolTextEditor20241022Param      `json:",omitzero,inline"`
	OfComputerUseTool20251124     *BetaToolComputerUse20251124Param     `json:",omitzero,inline"`
	OfComputerToolset20260801     *BetaComputerToolset20260801Param     `json:",omitzero,inline"`
	OfTextEditor20250124          *BetaToolTextEditor20250124Param      `json:",omitzero,inline"`
	OfTextEditor20250429          *BetaToolTextEditor20250429Param      `json:",omitzero,inline"`
	OfTextEditor20250728          *BetaToolTextEditor20250728Param      `json:",omitzero,inline"`
	OfWebSearchTool20250305       *BetaWebSearchTool20250305Param       `json:",omitzero,inline"`
	OfWebFetchTool20250910        *BetaWebFetchTool20250910Param        `json:",omitzero,inline"`
	OfWebSearchTool20260209       *BetaWebSearchTool20260209Param       `json:",omitzero,inline"`
	OfWebFetchTool20260209        *BetaWebFetchTool20260209Param        `json:",omitzero,inline"`
	OfWebFetchTool20260309        *BetaWebFetchTool20260309Param        `json:",omitzero,inline"`
	OfWebSearchTool20260318       *BetaWebSearchTool20260318Param       `json:",omitzero,inline"`
	OfWebFetchTool20260318        *BetaWebFetchTool20260318Param        `json:",omitzero,inline"`
	OfAdvisorTool20260301         *BetaAdvisorTool20260301Param         `json:",omitzero,inline"`
	OfToolSearchToolBm25_20251119 *BetaToolSearchToolBm25_20251119Param `json:",omitzero,inline"`
	OfToolSearchToolRegex20251119 *BetaToolSearchToolRegex20251119Param `json:",omitzero,inline"`
	OfMCPToolset                  *BetaMCPToolsetParam                  `json:",omitzero,inline"`
	OfWaitTool20261101            *BetaWaitTool20261101Param            `json:",omitzero,inline"`
	paramUnion
}

type BetaToolUseBlock struct {
	ID     string                      `json:"id" api:"required"`
	Input  any                         `json:"input" api:"required"`
	Name   string                      `json:"name" api:"required"`
	Type   constant.ToolUse            `json:"type" default:"tool_use"`
	Caller BetaToolUseBlockCallerUnion `json:"caller"`
	// For a toolset member tool_use, the toolset family.
	ToolsetName string `json:"toolset_name" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ToolsetName respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// BetaToolUseBlockCallerUnion contains all possible properties and values from
// [BetaDirectCaller], [BetaServerToolCaller], [BetaServerToolCaller20260120].
//
// Use the [BetaToolUseBlockCallerUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaToolUseBlockCallerUnion struct {
	// Any of "direct", "code_execution_20250825", "code_execution_20260120".
	Type   string `json:"type"`
	ToolID string `json:"tool_id"`
	JSON   struct {
		Type   respjson.Field
		ToolID respjson.Field
		raw    string
	} `json:"-"`
}

// The properties ID, Input, Name, Type are required.
type BetaToolUseBlockParam struct {
	ID    string `json:"id" api:"required"`
	Input any    `json:"input,omitzero" api:"required"`
	Name  string `json:"name" api:"required"`
	// For a toolset member tool_use, the toolset family this member belongs to.
	ToolsetName param.Opt[string] `json:"toolset_name,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam   `json:"cache_control,omitzero"`
	Caller       BetaToolUseBlockParamCallerUnion `json:"caller,omitzero"`
	// This field can be elided, and will marshal its zero value as "tool_use".
	Type constant.ToolUse `json:"type" default:"tool_use"`
	paramObj
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaToolUseBlockParamCallerUnion struct {
	OfDirect                *BetaDirectCallerParam             `json:",omitzero,inline" variant:"direct"`
	OfCodeExecution20250825 *BetaServerToolCallerParam         `json:",omitzero,inline" variant:"code_execution_20250825"`
	OfCodeExecution20260120 *BetaServerToolCaller20260120Param `json:",omitzero,inline" variant:"code_execution_20260120"`
	paramUnion              `discriminator:"type"`
}

// Which party invoked the tool call: the model directly, or a server tool on its
// behalf.
//
// BetaToolUseCallerUnion contains all possible properties and values from
// [BetaDirectCaller], [BetaServerToolCaller], [BetaServerToolCaller20260120].
//
// Use the [BetaToolUseCallerUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaToolUseCallerUnion struct {
	// Any of "direct", "code_execution_20250825", "code_execution_20260120".
	Type   string `json:"type"`
	ToolID string `json:"tool_id"`
	JSON   struct {
		Type   respjson.Field
		ToolID respjson.Field
		raw    string
	} `json:"-"`
}

// The model called one or more tools.
type BetaToolUseStopDetails struct {
	Type constant.ToolUse `json:"type" default:"tool_use"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The properties Type, Value are required.
type BetaToolUsesKeepParam struct {
	Value int64 `json:"value" api:"required"`
	// This field can be elided, and will marshal its zero value as "tool_uses".
	Type constant.ToolUses `json:"type" default:"tool_uses"`
	paramObj
}

// The properties Type, Value are required.
type BetaToolUsesTriggerParam struct {
	Value int64 `json:"value" api:"required"`
	// This field can be elided, and will marshal its zero value as "tool_uses".
	Type constant.ToolUses `json:"type" default:"tool_uses"`
	paramObj
}

// BetaToolsetToolUseBlockUnion contains all possible properties and values from
// [BetaBrowserToolUseBlockUnion], [BetaComputerToolUseBlockUnion],
// [BetaToolUseBlock].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaToolsetToolUseBlockUnion struct {
	ID string `json:"id"`
	// This field is a union of [BetaBrowserNavigateInput], [BetaBrowserListTabsInput],
	// [BetaBrowserNewTabInput], [BetaBrowserSwitchTabInput],
	// [BetaBrowserCloseTabInput], [BetaBrowserReadPageInput],
	// [BetaBrowserGetPageTextInput], [BetaBrowserReadConsoleInput],
	// [BetaBrowserReadNetworkInput], [BetaBrowserFindInput],
	// [BetaBrowserFormInputInput], [BetaBrowserFileUploadInput],
	// [BetaBrowserScrollToInput], [BetaBrowserScreenshotInput],
	// [BetaBrowserZoomInput], [BetaBrowserLeftClickInput],
	// [BetaBrowserRightClickInput], [BetaBrowserMiddleClickInput],
	// [BetaBrowserDoubleClickInput], [BetaBrowserTripleClickInput],
	// [BetaBrowserHoverInput], [BetaBrowserLeftClickDragInput],
	// [BetaBrowserLeftMouseDownInput], [BetaBrowserLeftMouseUpInput],
	// [BetaBrowserMouseMoveInput], [BetaBrowserScrollInput], [BetaBrowserTypeInput],
	// [BetaBrowserKeyInput], [BetaBrowserHoldKeyInput], [BetaBrowserWaitInput],
	// [BetaBrowserJavascriptExecInput], [BetaComputerKeyInput],
	// [BetaComputerHoldKeyInput], [BetaComputerTypeInput],
	// [BetaComputerCursorPositionInput], [BetaComputerMouseMoveInput],
	// [BetaComputerLeftMouseDownInput], [BetaComputerLeftMouseUpInput],
	// [BetaComputerLeftClickInput], [BetaComputerLeftClickDragInput],
	// [BetaComputerRightClickInput], [BetaComputerMiddleClickInput],
	// [BetaComputerDoubleClickInput], [BetaComputerTripleClickInput],
	// [BetaComputerScrollInput], [BetaComputerWaitInput],
	// [BetaComputerScreenshotInput], [BetaComputerZoomInput], [map[string]any]
	Input       BetaToolsetToolUseBlockUnionInput `json:"input"`
	Name        string                            `json:"name"`
	ToolsetName string                            `json:"toolset_name"`
	// This field is from variant [BetaBrowserToolUseBlockUnion].
	Type constant.ToolUse `json:"type"`
	// This field is a union of [BetaToolUseCallerUnion], [BetaToolUseBlockCallerUnion]
	Caller BetaToolsetToolUseBlockUnionCaller `json:"caller"`
	JSON   struct {
		ID          respjson.Field
		Input       respjson.Field
		Name        respjson.Field
		ToolsetName respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		raw         string
	} `json:"-"`
}

// BetaToolsetToolUseBlockUnionInput is an implicit subunion of
// [BetaToolsetToolUseBlockUnion]. BetaToolsetToolUseBlockUnionInput provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaToolsetToolUseBlockUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfBetaToolUseBlockInput]
type BetaToolsetToolUseBlockUnionInput struct {
	// This field will be present if the value is a [any] instead of an object.
	OfBetaToolUseBlockInput any `json:",inline"`
	// This field is from variant [BetaBrowserNavigateInput].
	URL   string `json:"url"`
	TabID string `json:"tab_id"`
	// This field is from variant [BetaBrowserReadPageInput].
	Depth int64 `json:"depth"`
	// This field is from variant [BetaBrowserReadPageInput].
	Filter BetaBrowserReadPageFilter `json:"filter"`
	// This field is from variant [BetaBrowserReadPageInput].
	Ref string `json:"ref"`
	// This field is from variant [BetaBrowserFindInput].
	Query string `json:"query"`
	// This field is a union of [BetaBrowserRefTarget], [BetaBrowserClickTargetUnion],
	// [BetaBrowserCoordinateTarget]
	Target BetaToolsetToolUseBlockUnionInputTarget `json:"target"`
	// This field is from variant [BetaBrowserFormInputInput].
	Value BetaBrowserFormInputValueUnion `json:"value"`
	// This field is from variant [BetaBrowserFileUploadInput].
	DocumentIDs []string `json:"document_ids"`
	// This field is from variant [BetaBrowserFileUploadInput].
	Paths     []string `json:"paths"`
	Region    []int64  `json:"region"`
	Modifiers string   `json:"modifiers"`
	// This field is from variant [BetaBrowserLeftClickDragInput].
	From            BetaBrowserCoordinateTarget `json:"from"`
	ScrollDirection string                      `json:"scroll_direction"`
	ScrollAmount    int64                       `json:"scroll_amount"`
	Text            string                      `json:"text"`
	Repeat          int64                       `json:"repeat"`
	// This field is a union of [float64], [float64], [int64], [int64]
	Duration   BetaToolsetToolUseBlockUnionInputDuration `json:"duration"`
	Coordinate []int64                                   `json:"coordinate"`
	// This field is from variant [BetaComputerLeftClickDragInput].
	StartCoordinate []int64 `json:"start_coordinate"`
	JSON            struct {
		OfBetaToolUseBlockInput respjson.Field
		URL                     respjson.Field
		TabID                   respjson.Field
		Depth                   respjson.Field
		Filter                  respjson.Field
		Ref                     respjson.Field
		Query                   respjson.Field
		Target                  respjson.Field
		Value                   respjson.Field
		DocumentIDs             respjson.Field
		Paths                   respjson.Field
		Region                  respjson.Field
		Modifiers               respjson.Field
		From                    respjson.Field
		ScrollDirection         respjson.Field
		ScrollAmount            respjson.Field
		Text                    respjson.Field
		Repeat                  respjson.Field
		Duration                respjson.Field
		Coordinate              respjson.Field
		StartCoordinate         respjson.Field
		raw                     string
	} `json:"-"`
}

// BetaToolsetToolUseBlockUnionInputTarget is an implicit subunion of
// [BetaToolsetToolUseBlockUnion]. BetaToolsetToolUseBlockUnionInputTarget provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaToolsetToolUseBlockUnion].
type BetaToolsetToolUseBlockUnionInputTarget struct {
	// This field is from variant [BetaBrowserRefTarget],
	// [BetaBrowserClickTargetUnion].
	Ref  string `json:"ref"`
	Type string `json:"type"`
	// This field is from variant [BetaBrowserClickTargetUnion],
	// [BetaBrowserCoordinateTarget].
	X int64 `json:"x"`
	// This field is from variant [BetaBrowserClickTargetUnion],
	// [BetaBrowserCoordinateTarget].
	Y    int64 `json:"y"`
	JSON struct {
		Ref  respjson.Field
		Type respjson.Field
		X    respjson.Field
		Y    respjson.Field
		raw  string
	} `json:"-"`
}

// BetaToolsetToolUseBlockUnionInputDuration is an implicit subunion of
// [BetaToolsetToolUseBlockUnion]. BetaToolsetToolUseBlockUnionInputDuration
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaToolsetToolUseBlockUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfFloat OfInt]
type BetaToolsetToolUseBlockUnionInputDuration struct {
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [int64] instead of an object.
	OfInt int64 `json:",inline"`
	JSON  struct {
		OfFloat respjson.Field
		OfInt   respjson.Field
		raw     string
	} `json:"-"`
}

// BetaToolsetToolUseBlockUnionCaller is an implicit subunion of
// [BetaToolsetToolUseBlockUnion]. BetaToolsetToolUseBlockUnionCaller provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BetaToolsetToolUseBlockUnion].
type BetaToolsetToolUseBlockUnionCaller struct {
	Type   string `json:"type"`
	ToolID string `json:"tool_id"`
	JSON   struct {
		Type   respjson.Field
		ToolID respjson.Field
		raw    string
	} `json:"-"`
}

// The properties Type, URL are required.
type BetaURLImageSourceParam struct {
	URL string `json:"url" api:"required"`
	// This field can be elided, and will marshal its zero value as "url".
	Type constant.URL `json:"type" default:"url"`
	paramObj
}

// The properties Type, URL are required.
type BetaURLPDFSourceParam struct {
	URL string `json:"url" api:"required"`
	// This field can be elided, and will marshal its zero value as "url".
	Type constant.URL `json:"type" default:"url"`
	paramObj
}

type BetaUsage struct {
	// Breakdown of cached tokens by TTL
	CacheCreation BetaCacheCreation `json:"cache_creation" api:"required"`
	// The number of input tokens used to create the cache entry.
	CacheCreationInputTokens int64 `json:"cache_creation_input_tokens" api:"required"`
	// The number of input tokens read from the cache.
	CacheReadInputTokens int64 `json:"cache_read_input_tokens" api:"required"`
	// Outcome of the `fallback_credit_token` presented on this request.
	//
	// Present on every response to a non-batch request that carried a
	// `fallback_credit_token`, in either redemption mode; absent otherwise (batch
	// items accept and ignore the token and carry no outcome object).
	FallbackCredit BetaFallbackCreditUsage `json:"fallback_credit" api:"required"`
	// The geographic region where inference was performed for this request.
	InferenceGeo string `json:"inference_geo" api:"required"`
	// The number of input tokens which were used.
	InputTokens int64 `json:"input_tokens" api:"required"`
	// Per-iteration token usage breakdown.
	//
	// Each entry represents one sampling iteration, with its own input/output token
	// counts and cache statistics, discriminated by `type`. For `message` entries
	// (model sampling iterations, such as the turns of a server-side tool use loop),
	// this allows you to:
	//
	//   - Calculate the context window size from the last `message` entry
	//   - Understand token accumulation across server-side tool use loops
	//
	// A `compaction` entry reports the token usage of the compaction operation itself
	// — the server-side request that summarizes the context being closed — NOT the
	// size of the context that was compacted away, and its token counts can be much
	// smaller than that closed context (for example, a compaction that closes a
	// ~200k-token context can report only a few thousand tokens). Do not derive the
	// context window size from a `compaction` entry, even when it is the last entry. A
	// `compaction` entry's tokens are not included in the top-level `usage` fields.
	// When an input-token trigger is in effect (the default — 150,000 tokens unless
	// configured otherwise), each `compaction` entry closes a context that had reached
	// at least that threshold, though the context can exceed it by the final
	// iteration's output and tool results.
	Iterations BetaIterationsUsage `json:"iterations" api:"required"`
	// The number of output tokens which were used.
	OutputTokens int64 `json:"output_tokens" api:"required"`
	// Breakdown of output tokens by category.
	//
	// `output_tokens` remains the inclusive, authoritative total used for billing.
	// This object provides a read-only decomposition for observability — for example,
	// how many of the billed output tokens were spent on internal reasoning that may
	// have been summarized before being returned to you.
	OutputTokensDetails BetaOutputTokensDetails `json:"output_tokens_details" api:"required"`
	// The number of server tool requests.
	ServerToolUse BetaServerToolUsage `json:"server_tool_use" api:"required"`
	// If the request used the priority, standard, or batch tier.
	//
	// Any of "standard", "priority", "batch".
	ServiceTier BetaUsageServiceTier `json:"service_tier" api:"required"`
	// The inference speed mode used for this request.
	//
	// Any of "standard", "fast".
	Speed BetaUsageSpeed `json:"speed" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CacheCreation            respjson.Field
		CacheCreationInputTokens respjson.Field
		CacheReadInputTokens     respjson.Field
		FallbackCredit           respjson.Field
		InferenceGeo             respjson.Field
		InputTokens              respjson.Field
		Iterations               respjson.Field
		OutputTokens             respjson.Field
		OutputTokensDetails      respjson.Field
		ServerToolUse            respjson.Field
		ServiceTier              respjson.Field
		Speed                    respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// If the request used the priority, standard, or batch tier.
type BetaUsageServiceTier string

const (
	BetaUsageServiceTierStandard BetaUsageServiceTier = "standard"
	BetaUsageServiceTierPriority BetaUsageServiceTier = "priority"
	BetaUsageServiceTierBatch    BetaUsageServiceTier = "batch"
)

// The inference speed mode used for this request.
type BetaUsageSpeed string

const (
	BetaUsageSpeedStandard BetaUsageSpeed = "standard"
	BetaUsageSpeedFast     BetaUsageSpeed = "fast"
)

type BetaUserLocation struct {
	Type constant.Approximate `json:"type" default:"approximate"`
	// The city of the user.
	City string `json:"city" api:"nullable"`
	// The two letter
	// [ISO country code](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2) of the
	// user.
	Country string `json:"country" api:"nullable"`
	// The region of the user.
	Region string `json:"region" api:"nullable"`
	// The [IANA timezone](https://nodatime.org/TimeZones) of the user.
	Timezone string `json:"timezone" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		City        respjson.Field
		Country     respjson.Field
		Region      respjson.Field
		Timezone    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The property Type is required.
type BetaUserLocationParam struct {
	// The city of the user.
	City param.Opt[string] `json:"city,omitzero"`
	// The two letter
	// [ISO country code](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2) of the
	// user.
	Country param.Opt[string] `json:"country,omitzero"`
	// The region of the user.
	Region param.Opt[string] `json:"region,omitzero"`
	// The [IANA timezone](https://nodatime.org/TimeZones) of the user.
	Timezone param.Opt[string] `json:"timezone,omitzero"`
	// This field can be elided, and will marshal its zero value as "approximate".
	Type constant.Approximate `json:"type" default:"approximate"`
	paramObj
}

// The properties Content, Role are required.
type BetaUserMessageParam struct {
	Content []BetaContentBlockParamUnion `json:"content,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "user".
	Role constant.User `json:"role" default:"user"`
	paramObj
}

// The tool that the model calls when it has nothing to do until a running tool
// call has a result.
//
// Declare it from the first request of a conversation, so that `tools` does not
// change midway. A request must declare it once `messages` holds a `tool_result`
// whose `status` is `running`, or a later result for the same call.
//
// The API does not wait. After a `wait` call, send your next request when a result
// is ready, or when any `timeout_seconds` in the `wait` call's input or your
// `max_wait_seconds` has passed. In that request, answer the `wait` call with a
// `tool_result` of its own, and send each ready result as a `tool_result` with the
// `tool_use_id` of the call that it belongs to.
type BetaWaitTool20261101 struct {
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.Wait         `json:"name" default:"wait"`
	Type constant.Wait20261101 `json:"type" default:"wait_20261101"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// The longest that one wait may last, in seconds. The model is told this limit.
	// The API does not enforce it, so your code must end the wait.
	MaxWaitSeconds int64 `json:"max_wait_seconds"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name           respjson.Field
		Type           respjson.Field
		CacheControl   respjson.Field
		MaxWaitSeconds respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// The tool that the model calls when it has nothing to do until a running tool
// call has a result.
//
// Declare it from the first request of a conversation, so that `tools` does not
// change midway. A request must declare it once `messages` holds a `tool_result`
// whose `status` is `running`, or a later result for the same call.
//
// The API does not wait. After a `wait` call, send your next request when a result
// is ready, or when any `timeout_seconds` in the `wait` call's input or your
// `max_wait_seconds` has passed. In that request, answer the `wait` call with a
// `tool_result` of its own, and send each ready result as a `tool_result` with the
// `tool_use_id` of the call that it belongs to.
//
// The properties Name, Type are required.
type BetaWaitTool20261101Param struct {
	// The longest that one wait may last, in seconds. The model is told this limit.
	// The API does not enforce it, so your code must end the wait.
	MaxWaitSeconds param.Opt[int64] `json:"max_wait_seconds,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as "wait".
	Name constant.Wait `json:"name" default:"wait"`
	// This field can be elided, and will marshal its zero value as "wait_20261101".
	Type constant.Wait20261101 `json:"type" default:"wait_20261101"`
	paramObj
}

type BetaWebFetchBlock struct {
	Content BetaDocumentBlock `json:"content" api:"required"`
	// ISO 8601 timestamp when the content was retrieved
	RetrievedAt string                  `json:"retrieved_at" api:"required"`
	Type        constant.WebFetchResult `json:"type" default:"web_fetch_result"`
	// Fetched content URL
	URL string `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content     respjson.Field
		RetrievedAt respjson.Field
		Type        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The properties Content, Type, URL are required.
type BetaWebFetchBlockParam struct {
	Content BetaRequestDocumentBlockParam `json:"content,omitzero" api:"required"`
	// Fetched content URL
	URL string `json:"url" api:"required"`
	// ISO 8601 timestamp when the content was retrieved
	RetrievedAt param.Opt[string] `json:"retrieved_at,omitzero"`
	// This field can be elided, and will marshal its zero value as "web_fetch_result".
	Type constant.WebFetchResult `json:"type" default:"web_fetch_result"`
	paramObj
}

type BetaWebFetchTool20250910 struct {
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.WebFetch         `json:"name" default:"web_fetch"`
	Type constant.WebFetch20250910 `json:"type" default:"web_fetch_20250910"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// List of domains to allow fetching from
	AllowedDomains []string `json:"allowed_domains" api:"nullable"`
	// List of domains to block fetching from
	BlockedDomains []string `json:"blocked_domains" api:"nullable"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// Citations configuration for fetched documents. Citations are disabled by
	// default.
	Citations BetaCitationsConfigParamResp `json:"citations" api:"nullable"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading bool `json:"defer_loading"`
	// Maximum number of tokens used by including web page text content in the context.
	// The limit is approximate and does not apply to binary content such as PDFs.
	MaxContentTokens int64 `json:"max_content_tokens" api:"nullable"`
	// Maximum number of times the tool can be used in the API request.
	MaxUses int64 `json:"max_uses" api:"nullable"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// Which sources contribute to the set of URLs the tool may fetch. Omitted means
	// every source.
	URLSources BetaWebFetchURLSources `json:"url_sources" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name             respjson.Field
		Type             respjson.Field
		AllowedCallers   respjson.Field
		AllowedDomains   respjson.Field
		BlockedDomains   respjson.Field
		CacheControl     respjson.Field
		Citations        respjson.Field
		DeferLoading     respjson.Field
		MaxContentTokens respjson.Field
		MaxUses          respjson.Field
		Strict           respjson.Field
		URLSources       respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// The properties Name, Type are required.
type BetaWebFetchTool20250910Param struct {
	// Maximum number of tokens used by including web page text content in the context.
	// The limit is approximate and does not apply to binary content such as PDFs.
	MaxContentTokens param.Opt[int64] `json:"max_content_tokens,omitzero"`
	// Maximum number of times the tool can be used in the API request.
	MaxUses param.Opt[int64] `json:"max_uses,omitzero"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// List of domains to allow fetching from
	AllowedDomains []string `json:"allowed_domains,omitzero"`
	// List of domains to block fetching from
	BlockedDomains []string `json:"blocked_domains,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// Citations configuration for fetched documents. Citations are disabled by
	// default.
	Citations BetaCitationsConfigParam `json:"citations,omitzero"`
	// Which sources contribute to the set of URLs the tool may fetch. Omitted means
	// every source.
	URLSources BetaWebFetchURLSourcesParam `json:"url_sources,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as "web_fetch".
	Name constant.WebFetch `json:"name" default:"web_fetch"`
	// This field can be elided, and will marshal its zero value as
	// "web_fetch_20250910".
	Type constant.WebFetch20250910 `json:"type" default:"web_fetch_20250910"`
	paramObj
}

type BetaWebFetchTool20260209 struct {
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.WebFetch         `json:"name" default:"web_fetch"`
	Type constant.WebFetch20260209 `json:"type" default:"web_fetch_20260209"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// List of domains to allow fetching from
	AllowedDomains []string `json:"allowed_domains" api:"nullable"`
	// List of domains to block fetching from
	BlockedDomains []string `json:"blocked_domains" api:"nullable"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// Citations configuration for fetched documents. Citations are disabled by
	// default.
	Citations BetaCitationsConfigParamResp `json:"citations" api:"nullable"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading bool `json:"defer_loading"`
	// Maximum number of tokens used by including web page text content in the context.
	// The limit is approximate and does not apply to binary content such as PDFs.
	MaxContentTokens int64 `json:"max_content_tokens" api:"nullable"`
	// Maximum number of times the tool can be used in the API request.
	MaxUses int64 `json:"max_uses" api:"nullable"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// Which sources contribute to the set of URLs the tool may fetch. Omitted means
	// every source.
	URLSources BetaWebFetchURLSources `json:"url_sources" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name             respjson.Field
		Type             respjson.Field
		AllowedCallers   respjson.Field
		AllowedDomains   respjson.Field
		BlockedDomains   respjson.Field
		CacheControl     respjson.Field
		Citations        respjson.Field
		DeferLoading     respjson.Field
		MaxContentTokens respjson.Field
		MaxUses          respjson.Field
		Strict           respjson.Field
		URLSources       respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// The properties Name, Type are required.
type BetaWebFetchTool20260209Param struct {
	// Maximum number of tokens used by including web page text content in the context.
	// The limit is approximate and does not apply to binary content such as PDFs.
	MaxContentTokens param.Opt[int64] `json:"max_content_tokens,omitzero"`
	// Maximum number of times the tool can be used in the API request.
	MaxUses param.Opt[int64] `json:"max_uses,omitzero"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// List of domains to allow fetching from
	AllowedDomains []string `json:"allowed_domains,omitzero"`
	// List of domains to block fetching from
	BlockedDomains []string `json:"blocked_domains,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// Citations configuration for fetched documents. Citations are disabled by
	// default.
	Citations BetaCitationsConfigParam `json:"citations,omitzero"`
	// Which sources contribute to the set of URLs the tool may fetch. Omitted means
	// every source.
	URLSources BetaWebFetchURLSourcesParam `json:"url_sources,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as "web_fetch".
	Name constant.WebFetch `json:"name" default:"web_fetch"`
	// This field can be elided, and will marshal its zero value as
	// "web_fetch_20260209".
	Type constant.WebFetch20260209 `json:"type" default:"web_fetch_20260209"`
	paramObj
}

// Web fetch tool with use_cache parameter for bypassing cached content.
type BetaWebFetchTool20260309 struct {
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.WebFetch         `json:"name" default:"web_fetch"`
	Type constant.WebFetch20260309 `json:"type" default:"web_fetch_20260309"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// List of domains to allow fetching from
	AllowedDomains []string `json:"allowed_domains" api:"nullable"`
	// List of domains to block fetching from
	BlockedDomains []string `json:"blocked_domains" api:"nullable"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// Citations configuration for fetched documents. Citations are disabled by
	// default.
	Citations BetaCitationsConfigParamResp `json:"citations" api:"nullable"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading bool `json:"defer_loading"`
	// Maximum number of tokens used by including web page text content in the context.
	// The limit is approximate and does not apply to binary content such as PDFs.
	MaxContentTokens int64 `json:"max_content_tokens" api:"nullable"`
	// Maximum number of times the tool can be used in the API request.
	MaxUses int64 `json:"max_uses" api:"nullable"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// Which sources contribute to the set of URLs the tool may fetch. Omitted means
	// every source.
	URLSources BetaWebFetchURLSources `json:"url_sources" api:"nullable"`
	// Whether to use cached content. Set to false to bypass the cache and fetch fresh
	// content. Only set to false when the user explicitly requests fresh content or
	// when fetching rapidly-changing sources.
	UseCache bool `json:"use_cache"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name             respjson.Field
		Type             respjson.Field
		AllowedCallers   respjson.Field
		AllowedDomains   respjson.Field
		BlockedDomains   respjson.Field
		CacheControl     respjson.Field
		Citations        respjson.Field
		DeferLoading     respjson.Field
		MaxContentTokens respjson.Field
		MaxUses          respjson.Field
		Strict           respjson.Field
		URLSources       respjson.Field
		UseCache         respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Web fetch tool with use_cache parameter for bypassing cached content.
//
// The properties Name, Type are required.
type BetaWebFetchTool20260309Param struct {
	// Maximum number of tokens used by including web page text content in the context.
	// The limit is approximate and does not apply to binary content such as PDFs.
	MaxContentTokens param.Opt[int64] `json:"max_content_tokens,omitzero"`
	// Maximum number of times the tool can be used in the API request.
	MaxUses param.Opt[int64] `json:"max_uses,omitzero"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// Whether to use cached content. Set to false to bypass the cache and fetch fresh
	// content. Only set to false when the user explicitly requests fresh content or
	// when fetching rapidly-changing sources.
	UseCache param.Opt[bool] `json:"use_cache,omitzero"`
	// List of domains to allow fetching from
	AllowedDomains []string `json:"allowed_domains,omitzero"`
	// List of domains to block fetching from
	BlockedDomains []string `json:"blocked_domains,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// Citations configuration for fetched documents. Citations are disabled by
	// default.
	Citations BetaCitationsConfigParam `json:"citations,omitzero"`
	// Which sources contribute to the set of URLs the tool may fetch. Omitted means
	// every source.
	URLSources BetaWebFetchURLSourcesParam `json:"url_sources,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as "web_fetch".
	Name constant.WebFetch `json:"name" default:"web_fetch"`
	// This field can be elided, and will marshal its zero value as
	// "web_fetch_20260309".
	Type constant.WebFetch20260309 `json:"type" default:"web_fetch_20260309"`
	paramObj
}

type BetaWebFetchTool20260318 struct {
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.WebFetch         `json:"name" default:"web_fetch"`
	Type constant.WebFetch20260318 `json:"type" default:"web_fetch_20260318"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// List of domains to allow fetching from
	AllowedDomains []string `json:"allowed_domains" api:"nullable"`
	// List of domains to block fetching from
	BlockedDomains []string `json:"blocked_domains" api:"nullable"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// Citations configuration for fetched documents. Citations are disabled by
	// default.
	Citations BetaCitationsConfigParamResp `json:"citations" api:"nullable"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading bool `json:"defer_loading"`
	// Maximum number of tokens used by including web page text content in the context.
	// The limit is approximate and does not apply to binary content such as PDFs.
	MaxContentTokens int64 `json:"max_content_tokens" api:"nullable"`
	// Maximum number of times the tool can be used in the API request.
	MaxUses int64 `json:"max_uses" api:"nullable"`
	// How this tool's result blocks appear in the API response when the result was
	// consumed by a completed code_execution call in the same turn. 'full' returns the
	// complete content (default). 'excluded' drops the nested server_tool_use and
	// result block pair entirely. Results from direct calls, or from code_execution
	// calls that paused before completing, are always returned in full so they can be
	// sent back on the next turn.
	//
	// Any of "full", "excluded".
	ResponseInclusion BetaWebFetchTool20260318ResponseInclusion `json:"response_inclusion"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// Which sources contribute to the set of URLs the tool may fetch. Omitted means
	// every source.
	URLSources BetaWebFetchURLSources `json:"url_sources" api:"nullable"`
	// Whether to use cached content. Set to false to bypass the cache and fetch fresh
	// content. Only set to false when the user explicitly requests fresh content or
	// when fetching rapidly-changing sources.
	UseCache bool `json:"use_cache"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name              respjson.Field
		Type              respjson.Field
		AllowedCallers    respjson.Field
		AllowedDomains    respjson.Field
		BlockedDomains    respjson.Field
		CacheControl      respjson.Field
		Citations         respjson.Field
		DeferLoading      respjson.Field
		MaxContentTokens  respjson.Field
		MaxUses           respjson.Field
		ResponseInclusion respjson.Field
		Strict            respjson.Field
		URLSources        respjson.Field
		UseCache          respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// How this tool's result blocks appear in the API response when the result was
// consumed by a completed code_execution call in the same turn. 'full' returns the
// complete content (default). 'excluded' drops the nested server_tool_use and
// result block pair entirely. Results from direct calls, or from code_execution
// calls that paused before completing, are always returned in full so they can be
// sent back on the next turn.
type BetaWebFetchTool20260318ResponseInclusion string

const (
	BetaWebFetchTool20260318ResponseInclusionFull     BetaWebFetchTool20260318ResponseInclusion = "full"
	BetaWebFetchTool20260318ResponseInclusionExcluded BetaWebFetchTool20260318ResponseInclusion = "excluded"
)

// The properties Name, Type are required.
type BetaWebFetchTool20260318Param struct {
	// Maximum number of tokens used by including web page text content in the context.
	// The limit is approximate and does not apply to binary content such as PDFs.
	MaxContentTokens param.Opt[int64] `json:"max_content_tokens,omitzero"`
	// Maximum number of times the tool can be used in the API request.
	MaxUses param.Opt[int64] `json:"max_uses,omitzero"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// Whether to use cached content. Set to false to bypass the cache and fetch fresh
	// content. Only set to false when the user explicitly requests fresh content or
	// when fetching rapidly-changing sources.
	UseCache param.Opt[bool] `json:"use_cache,omitzero"`
	// List of domains to allow fetching from
	AllowedDomains []string `json:"allowed_domains,omitzero"`
	// List of domains to block fetching from
	BlockedDomains []string `json:"blocked_domains,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// Citations configuration for fetched documents. Citations are disabled by
	// default.
	Citations BetaCitationsConfigParam `json:"citations,omitzero"`
	// How this tool's result blocks appear in the API response when the result was
	// consumed by a completed code_execution call in the same turn. 'full' returns the
	// complete content (default). 'excluded' drops the nested server_tool_use and
	// result block pair entirely. Results from direct calls, or from code_execution
	// calls that paused before completing, are always returned in full so they can be
	// sent back on the next turn.
	//
	// Any of "full", "excluded".
	ResponseInclusion BetaWebFetchTool20260318ResponseInclusion `json:"response_inclusion,omitzero"`
	// Which sources contribute to the set of URLs the tool may fetch. Omitted means
	// every source.
	URLSources BetaWebFetchURLSourcesParam `json:"url_sources,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as "web_fetch".
	Name constant.WebFetch `json:"name" default:"web_fetch"`
	// This field can be elided, and will marshal its zero value as
	// "web_fetch_20260318".
	Type constant.WebFetch20260318 `json:"type" default:"web_fetch_20260318"`
	paramObj
}

type BetaWebFetchToolResultBlock struct {
	Content   BetaWebFetchToolResultBlockContentUnion `json:"content" api:"required"`
	ToolUseID string                                  `json:"tool_use_id" api:"required"`
	Type      constant.WebFetchToolResult             `json:"type" default:"web_fetch_tool_result"`
	Caller    BetaWebFetchToolResultBlockCallerUnion  `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content     respjson.Field
		ToolUseID   respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// BetaWebFetchToolResultBlockContentUnion contains all possible properties and
// values from [BetaWebFetchToolResultErrorBlock], [BetaWebFetchBlock].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaWebFetchToolResultBlockContentUnion struct {
	// This field is from variant [BetaWebFetchToolResultErrorBlock].
	ErrorCode BetaWebFetchToolResultErrorCode `json:"error_code"`
	Type      string                          `json:"type"`
	// This field is from variant [BetaWebFetchBlock].
	Content BetaDocumentBlock `json:"content"`
	// This field is from variant [BetaWebFetchBlock].
	RetrievedAt string `json:"retrieved_at"`
	// This field is from variant [BetaWebFetchBlock].
	URL  string `json:"url"`
	JSON struct {
		ErrorCode   respjson.Field
		Type        respjson.Field
		Content     respjson.Field
		RetrievedAt respjson.Field
		URL         respjson.Field
		raw         string
	} `json:"-"`
}

// BetaWebFetchToolResultBlockCallerUnion contains all possible properties and
// values from [BetaDirectCaller], [BetaServerToolCaller],
// [BetaServerToolCaller20260120].
//
// Use the [BetaWebFetchToolResultBlockCallerUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaWebFetchToolResultBlockCallerUnion struct {
	// Any of "direct", "code_execution_20250825", "code_execution_20260120".
	Type   string `json:"type"`
	ToolID string `json:"tool_id"`
	JSON   struct {
		Type   respjson.Field
		ToolID respjson.Field
		raw    string
	} `json:"-"`
}

// The properties Content, ToolUseID, Type are required.
type BetaWebFetchToolResultBlockParam struct {
	Content   BetaWebFetchToolResultBlockParamContentUnion `json:"content,omitzero" api:"required"`
	ToolUseID string                                       `json:"tool_use_id" api:"required"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam              `json:"cache_control,omitzero"`
	Caller       BetaWebFetchToolResultBlockParamCallerUnion `json:"caller,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "web_fetch_tool_result".
	Type constant.WebFetchToolResult `json:"type" default:"web_fetch_tool_result"`
	paramObj
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaWebFetchToolResultBlockParamContentUnion struct {
	OfRequestWebFetchToolResultError *BetaWebFetchToolResultErrorBlockParam `json:",omitzero,inline"`
	OfRequestWebFetchResultBlock     *BetaWebFetchBlockParam                `json:",omitzero,inline"`
	paramUnion
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaWebFetchToolResultBlockParamCallerUnion struct {
	OfDirect                *BetaDirectCallerParam             `json:",omitzero,inline" variant:"direct"`
	OfCodeExecution20250825 *BetaServerToolCallerParam         `json:",omitzero,inline" variant:"code_execution_20250825"`
	OfCodeExecution20260120 *BetaServerToolCaller20260120Param `json:",omitzero,inline" variant:"code_execution_20260120"`
	paramUnion              `discriminator:"type"`
}

type BetaWebFetchToolResultErrorBlock struct {
	// Any of "invalid_tool_input", "url_too_long", "url_not_allowed",
	// "url_not_in_prior_context", "url_not_accessible", "unsupported_content_type",
	// "too_many_requests", "max_uses_exceeded", "unavailable", "content_too_large".
	ErrorCode BetaWebFetchToolResultErrorCode  `json:"error_code" api:"required"`
	Type      constant.WebFetchToolResultError `json:"type" default:"web_fetch_tool_result_error"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ErrorCode   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The properties ErrorCode, Type are required.
type BetaWebFetchToolResultErrorBlockParam struct {
	// Any of "invalid_tool_input", "url_too_long", "url_not_allowed",
	// "url_not_in_prior_context", "url_not_accessible", "unsupported_content_type",
	// "too_many_requests", "max_uses_exceeded", "unavailable", "content_too_large".
	ErrorCode BetaWebFetchToolResultErrorCode `json:"error_code,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "web_fetch_tool_result_error".
	Type constant.WebFetchToolResultError `json:"type" default:"web_fetch_tool_result_error"`
	paramObj
}

type BetaWebFetchToolResultErrorCode string

const (
	BetaWebFetchToolResultErrorCodeInvalidToolInput       BetaWebFetchToolResultErrorCode = "invalid_tool_input"
	BetaWebFetchToolResultErrorCodeURLTooLong             BetaWebFetchToolResultErrorCode = "url_too_long"
	BetaWebFetchToolResultErrorCodeURLNotAllowed          BetaWebFetchToolResultErrorCode = "url_not_allowed"
	BetaWebFetchToolResultErrorCodeURLNotInPriorContext   BetaWebFetchToolResultErrorCode = "url_not_in_prior_context"
	BetaWebFetchToolResultErrorCodeURLNotAccessible       BetaWebFetchToolResultErrorCode = "url_not_accessible"
	BetaWebFetchToolResultErrorCodeUnsupportedContentType BetaWebFetchToolResultErrorCode = "unsupported_content_type"
	BetaWebFetchToolResultErrorCodeTooManyRequests        BetaWebFetchToolResultErrorCode = "too_many_requests"
	BetaWebFetchToolResultErrorCodeMaxUsesExceeded        BetaWebFetchToolResultErrorCode = "max_uses_exceeded"
	BetaWebFetchToolResultErrorCodeUnavailable            BetaWebFetchToolResultErrorCode = "unavailable"
	BetaWebFetchToolResultErrorCodeContentTooLarge        BetaWebFetchToolResultErrorCode = "content_too_large"
)

// The `url_sources` variant under which a source contributes in full: every result
// of the tool filter's source, or all user input.
type BetaWebFetchURLSourceAll struct {
	Type constant.All `json:"type" default:"all"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

func NewBetaWebFetchURLSourceAllParam() BetaWebFetchURLSourceAllParam {
	return BetaWebFetchURLSourceAllParam{
		Type: "all",
	}
}

// The `url_sources` variant under which a source contributes in full: every result
// of the tool filter's source, or all user input.
//
// This struct has a constant value, construct it with
// [NewBetaWebFetchURLSourceAllParam].
type BetaWebFetchURLSourceAllParam struct {
	Type constant.All `json:"type" default:"all"`
	paramObj
}

// The tool filter variant under which every result but the named tools'
// contributes.
type BetaWebFetchURLSourceExcept struct {
	Tools []BetaWebFetchURLSourceToolReference `json:"tools" api:"required"`
	Type  constant.Except                      `json:"type" default:"except"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Tools       respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The tool filter variant under which every result but the named tools'
// contributes.
//
// The properties Tools, Type are required.
type BetaWebFetchURLSourceExceptParam struct {
	Tools []BetaWebFetchURLSourceToolReferenceParam `json:"tools,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "except".
	Type constant.Except `json:"type" default:"except"`
	paramObj
}

// The `url_sources` variant under which a source contributes nothing: no result of
// the tool filter's source, or no user input.
type BetaWebFetchURLSourceNone struct {
	Type constant.None `json:"type" default:"none"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

func NewBetaWebFetchURLSourceNoneParam() BetaWebFetchURLSourceNoneParam {
	return BetaWebFetchURLSourceNoneParam{
		Type: "none",
	}
}

// The `url_sources` variant under which a source contributes nothing: no result of
// the tool filter's source, or no user input.
//
// This struct has a constant value, construct it with
// [NewBetaWebFetchURLSourceNoneParam].
type BetaWebFetchURLSourceNoneParam struct {
	Type constant.None `json:"type" default:"none"`
	paramObj
}

// The tool filter variant under which only the named tools' results contribute.
type BetaWebFetchURLSourceOnly struct {
	Tools []BetaWebFetchURLSourceToolReference `json:"tools" api:"required"`
	Type  constant.Only                        `json:"type" default:"only"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Tools       respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The tool filter variant under which only the named tools' results contribute.
//
// The properties Tools, Type are required.
type BetaWebFetchURLSourceOnlyParam struct {
	Tools []BetaWebFetchURLSourceToolReferenceParam `json:"tools,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "only".
	Type constant.Only `json:"type" default:"only"`
	paramObj
}

// One entry of a tool filter's `tools`: it must name a tool declared in this
// request's `tools[]`.
type BetaWebFetchURLSourceToolReference struct {
	Name string                 `json:"name" api:"required"`
	Type constant.ToolReference `json:"type" default:"tool_reference"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// One entry of a tool filter's `tools`: it must name a tool declared in this
// request's `tools[]`.
//
// The properties Name, Type are required.
type BetaWebFetchURLSourceToolReferenceParam struct {
	Name string `json:"name" api:"required"`
	// This field can be elided, and will marshal its zero value as "tool_reference".
	Type constant.ToolReference `json:"type" default:"tool_reference"`
	paramObj
}

// Which sources contribute to the set of URLs web fetch may fetch.
//
// Each key is a tagged variant: `user_input` is `all` or `none`; the two tool
// filters are `all`, `none`, `only` (only the named tools' results) or `except`
// (every result but the named tools'). A named tool must be declared in this
// request's `tools[]`.
type BetaWebFetchURLSources struct {
	// Which client tools' results contribute fetchable URLs: "all", "none", or an only
	// or except list of client tool names from tools[].
	ClientToolResults BetaWebFetchURLSourcesClientToolResultsUnion `json:"client_tool_results"`
	// Which server tools' results contribute fetchable URLs: "all", "none", or an only
	// or except list of server tool names from tools[]; only web_search and web_fetch
	// results ever contribute.
	ServerToolResults BetaWebFetchURLSourcesServerToolResultsUnion `json:"server_tool_results"`
	// Whether URLs in user messages are fetchable: "all" or "none".
	UserInput BetaWebFetchURLSourcesUserInputUnion `json:"user_input"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ClientToolResults respjson.Field
		ServerToolResults respjson.Field
		UserInput         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Which client tools' results contribute fetchable URLs: "all", "none", or an only
// or except list of client tool names from tools[].
//
// BetaWebFetchURLSourcesClientToolResultsUnion contains all possible properties
// and values from [BetaWebFetchURLSourceAll], [BetaWebFetchURLSourceNone],
// [BetaWebFetchURLSourceOnly], [BetaWebFetchURLSourceExcept].
//
// Use the [BetaWebFetchURLSourcesClientToolResultsUnion.AsAny] method to switch on
// the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaWebFetchURLSourcesClientToolResultsUnion struct {
	// Any of "all", "none", "only", "except".
	Type  string                               `json:"type"`
	Tools []BetaWebFetchURLSourceToolReference `json:"tools"`
	JSON  struct {
		Type  respjson.Field
		Tools respjson.Field
		raw   string
	} `json:"-"`
}

// Which server tools' results contribute fetchable URLs: "all", "none", or an only
// or except list of server tool names from tools[]; only web_search and web_fetch
// results ever contribute.
//
// BetaWebFetchURLSourcesServerToolResultsUnion contains all possible properties
// and values from [BetaWebFetchURLSourceAll], [BetaWebFetchURLSourceNone],
// [BetaWebFetchURLSourceOnly], [BetaWebFetchURLSourceExcept].
//
// Use the [BetaWebFetchURLSourcesServerToolResultsUnion.AsAny] method to switch on
// the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaWebFetchURLSourcesServerToolResultsUnion struct {
	// Any of "all", "none", "only", "except".
	Type  string                               `json:"type"`
	Tools []BetaWebFetchURLSourceToolReference `json:"tools"`
	JSON  struct {
		Type  respjson.Field
		Tools respjson.Field
		raw   string
	} `json:"-"`
}

// Whether URLs in user messages are fetchable: "all" or "none".
//
// BetaWebFetchURLSourcesUserInputUnion contains all possible properties and values
// from [BetaWebFetchURLSourceAll], [BetaWebFetchURLSourceNone].
//
// Use the [BetaWebFetchURLSourcesUserInputUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaWebFetchURLSourcesUserInputUnion struct {
	// Any of "all", "none".
	Type string `json:"type"`
	JSON struct {
		Type respjson.Field
		raw  string
	} `json:"-"`
}

// Which sources contribute to the set of URLs web fetch may fetch.
//
// Each key is a tagged variant: `user_input` is `all` or `none`; the two tool
// filters are `all`, `none`, `only` (only the named tools' results) or `except`
// (every result but the named tools'). A named tool must be declared in this
// request's `tools[]`.
type BetaWebFetchURLSourcesParam struct {
	// Which client tools' results contribute fetchable URLs: "all", "none", or an only
	// or except list of client tool names from tools[].
	ClientToolResults BetaWebFetchURLSourcesClientToolResultsUnionParam `json:"client_tool_results,omitzero"`
	// Which server tools' results contribute fetchable URLs: "all", "none", or an only
	// or except list of server tool names from tools[]; only web_search and web_fetch
	// results ever contribute.
	ServerToolResults BetaWebFetchURLSourcesServerToolResultsUnionParam `json:"server_tool_results,omitzero"`
	// Whether URLs in user messages are fetchable: "all" or "none".
	UserInput BetaWebFetchURLSourcesUserInputUnionParam `json:"user_input,omitzero"`
	paramObj
}

// Which client tools' results contribute fetchable URLs: "all", "none", or an only
// or except list of client tool names from tools[].
//
// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaWebFetchURLSourcesClientToolResultsUnionParam struct {
	OfAll      *BetaWebFetchURLSourceAllParam    `json:",omitzero,inline" variant:"all"`
	OfNone     *BetaWebFetchURLSourceNoneParam   `json:",omitzero,inline" variant:"none"`
	OfOnly     *BetaWebFetchURLSourceOnlyParam   `json:",omitzero,inline" variant:"only"`
	OfExcept   *BetaWebFetchURLSourceExceptParam `json:",omitzero,inline" variant:"except"`
	paramUnion `discriminator:"type"`
}

// Which server tools' results contribute fetchable URLs: "all", "none", or an only
// or except list of server tool names from tools[]; only web_search and web_fetch
// results ever contribute.
//
// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaWebFetchURLSourcesServerToolResultsUnionParam struct {
	OfAll      *BetaWebFetchURLSourceAllParam    `json:",omitzero,inline" variant:"all"`
	OfNone     *BetaWebFetchURLSourceNoneParam   `json:",omitzero,inline" variant:"none"`
	OfOnly     *BetaWebFetchURLSourceOnlyParam   `json:",omitzero,inline" variant:"only"`
	OfExcept   *BetaWebFetchURLSourceExceptParam `json:",omitzero,inline" variant:"except"`
	paramUnion `discriminator:"type"`
}

// Whether URLs in user messages are fetchable: "all" or "none".
//
// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaWebFetchURLSourcesUserInputUnionParam struct {
	OfAll      *BetaWebFetchURLSourceAllParam  `json:",omitzero,inline" variant:"all"`
	OfNone     *BetaWebFetchURLSourceNoneParam `json:",omitzero,inline" variant:"none"`
	paramUnion `discriminator:"type"`
}

type BetaWebSearchResultBlock struct {
	EncryptedContent string                   `json:"encrypted_content" api:"required"`
	PageAge          string                   `json:"page_age" api:"required"`
	Title            string                   `json:"title" api:"required"`
	Type             constant.WebSearchResult `json:"type" default:"web_search_result"`
	URL              string                   `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EncryptedContent respjson.Field
		PageAge          respjson.Field
		Title            respjson.Field
		Type             respjson.Field
		URL              respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// The properties EncryptedContent, Title, Type, URL are required.
type BetaWebSearchResultBlockParam struct {
	EncryptedContent string            `json:"encrypted_content" api:"required"`
	Title            string            `json:"title" api:"required"`
	URL              string            `json:"url" api:"required"`
	PageAge          param.Opt[string] `json:"page_age,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "web_search_result".
	Type constant.WebSearchResult `json:"type" default:"web_search_result"`
	paramObj
}

type BetaWebSearchTool20250305 struct {
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.WebSearch         `json:"name" default:"web_search"`
	Type constant.WebSearch20250305 `json:"type" default:"web_search_20250305"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// If provided, only these domains will be included in results. Cannot be used
	// alongside `blocked_domains`.
	AllowedDomains []string `json:"allowed_domains" api:"nullable"`
	// If provided, these domains will never appear in results. Cannot be used
	// alongside `allowed_domains`.
	BlockedDomains []string `json:"blocked_domains" api:"nullable"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading bool `json:"defer_loading"`
	// Maximum number of times the tool can be used in the API request.
	MaxUses int64 `json:"max_uses" api:"nullable"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// Parameters for the user's location. Used to provide more relevant search
	// results.
	UserLocation BetaUserLocation `json:"user_location" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name           respjson.Field
		Type           respjson.Field
		AllowedCallers respjson.Field
		AllowedDomains respjson.Field
		BlockedDomains respjson.Field
		CacheControl   respjson.Field
		DeferLoading   respjson.Field
		MaxUses        respjson.Field
		Strict         respjson.Field
		UserLocation   respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// The properties Name, Type are required.
type BetaWebSearchTool20250305Param struct {
	// Maximum number of times the tool can be used in the API request.
	MaxUses param.Opt[int64] `json:"max_uses,omitzero"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// If provided, only these domains will be included in results. Cannot be used
	// alongside `blocked_domains`.
	AllowedDomains []string `json:"allowed_domains,omitzero"`
	// If provided, these domains will never appear in results. Cannot be used
	// alongside `allowed_domains`.
	BlockedDomains []string `json:"blocked_domains,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// Parameters for the user's location. Used to provide more relevant search
	// results.
	UserLocation BetaUserLocationParam `json:"user_location,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as "web_search".
	Name constant.WebSearch `json:"name" default:"web_search"`
	// This field can be elided, and will marshal its zero value as
	// "web_search_20250305".
	Type constant.WebSearch20250305 `json:"type" default:"web_search_20250305"`
	paramObj
}

type BetaWebSearchTool20260209 struct {
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.WebSearch         `json:"name" default:"web_search"`
	Type constant.WebSearch20260209 `json:"type" default:"web_search_20260209"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// If provided, only these domains will be included in results. Cannot be used
	// alongside `blocked_domains`.
	AllowedDomains []string `json:"allowed_domains" api:"nullable"`
	// If provided, these domains will never appear in results. Cannot be used
	// alongside `allowed_domains`.
	BlockedDomains []string `json:"blocked_domains" api:"nullable"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading bool `json:"defer_loading"`
	// Maximum number of times the tool can be used in the API request.
	MaxUses int64 `json:"max_uses" api:"nullable"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// Parameters for the user's location. Used to provide more relevant search
	// results.
	UserLocation BetaUserLocation `json:"user_location" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name           respjson.Field
		Type           respjson.Field
		AllowedCallers respjson.Field
		AllowedDomains respjson.Field
		BlockedDomains respjson.Field
		CacheControl   respjson.Field
		DeferLoading   respjson.Field
		MaxUses        respjson.Field
		Strict         respjson.Field
		UserLocation   respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// The properties Name, Type are required.
type BetaWebSearchTool20260209Param struct {
	// Maximum number of times the tool can be used in the API request.
	MaxUses param.Opt[int64] `json:"max_uses,omitzero"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// If provided, only these domains will be included in results. Cannot be used
	// alongside `blocked_domains`.
	AllowedDomains []string `json:"allowed_domains,omitzero"`
	// If provided, these domains will never appear in results. Cannot be used
	// alongside `allowed_domains`.
	BlockedDomains []string `json:"blocked_domains,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// Parameters for the user's location. Used to provide more relevant search
	// results.
	UserLocation BetaUserLocationParam `json:"user_location,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as "web_search".
	Name constant.WebSearch `json:"name" default:"web_search"`
	// This field can be elided, and will marshal its zero value as
	// "web_search_20260209".
	Type constant.WebSearch20260209 `json:"type" default:"web_search_20260209"`
	paramObj
}

type BetaWebSearchTool20260318 struct {
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	Name constant.WebSearch         `json:"name" default:"web_search"`
	Type constant.WebSearch20260318 `json:"type" default:"web_search_20260318"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers"`
	// If provided, only these domains will be included in results. Cannot be used
	// alongside `blocked_domains`.
	AllowedDomains []string `json:"allowed_domains" api:"nullable"`
	// If provided, these domains will never appear in results. Cannot be used
	// alongside `allowed_domains`.
	BlockedDomains []string `json:"blocked_domains" api:"nullable"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeral `json:"cache_control" api:"nullable"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading bool `json:"defer_loading"`
	// Maximum number of times the tool can be used in the API request.
	MaxUses int64 `json:"max_uses" api:"nullable"`
	// How this tool's result blocks appear in the API response when the result was
	// consumed by a completed code_execution call in the same turn. 'full' returns the
	// complete content (default). 'excluded' drops the nested server_tool_use and
	// result block pair entirely. Results from direct calls, or from code_execution
	// calls that paused before completing, are always returned in full so they can be
	// sent back on the next turn.
	//
	// Any of "full", "excluded".
	ResponseInclusion BetaWebSearchTool20260318ResponseInclusion `json:"response_inclusion"`
	// When true, guarantees schema validation on tool names and inputs
	Strict bool `json:"strict"`
	// Parameters for the user's location. Used to provide more relevant search
	// results.
	UserLocation BetaUserLocation `json:"user_location" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name              respjson.Field
		Type              respjson.Field
		AllowedCallers    respjson.Field
		AllowedDomains    respjson.Field
		BlockedDomains    respjson.Field
		CacheControl      respjson.Field
		DeferLoading      respjson.Field
		MaxUses           respjson.Field
		ResponseInclusion respjson.Field
		Strict            respjson.Field
		UserLocation      respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// How this tool's result blocks appear in the API response when the result was
// consumed by a completed code_execution call in the same turn. 'full' returns the
// complete content (default). 'excluded' drops the nested server_tool_use and
// result block pair entirely. Results from direct calls, or from code_execution
// calls that paused before completing, are always returned in full so they can be
// sent back on the next turn.
type BetaWebSearchTool20260318ResponseInclusion string

const (
	BetaWebSearchTool20260318ResponseInclusionFull     BetaWebSearchTool20260318ResponseInclusion = "full"
	BetaWebSearchTool20260318ResponseInclusionExcluded BetaWebSearchTool20260318ResponseInclusion = "excluded"
)

// The properties Name, Type are required.
type BetaWebSearchTool20260318Param struct {
	// Maximum number of times the tool can be used in the API request.
	MaxUses param.Opt[int64] `json:"max_uses,omitzero"`
	// If true, tool will not be included in initial system prompt. Only loaded when
	// returned via tool_reference from tool search.
	DeferLoading param.Opt[bool] `json:"defer_loading,omitzero"`
	// When true, guarantees schema validation on tool names and inputs
	Strict param.Opt[bool] `json:"strict,omitzero"`
	// If provided, only these domains will be included in results. Cannot be used
	// alongside `blocked_domains`.
	AllowedDomains []string `json:"allowed_domains,omitzero"`
	// If provided, these domains will never appear in results. Cannot be used
	// alongside `allowed_domains`.
	BlockedDomains []string `json:"blocked_domains,omitzero"`
	// Any of "direct", "code_execution_20250825", "code_execution_20260120",
	// "code_execution_20260521".
	AllowedCallers []string `json:"allowed_callers,omitzero"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// How this tool's result blocks appear in the API response when the result was
	// consumed by a completed code_execution call in the same turn. 'full' returns the
	// complete content (default). 'excluded' drops the nested server_tool_use and
	// result block pair entirely. Results from direct calls, or from code_execution
	// calls that paused before completing, are always returned in full so they can be
	// sent back on the next turn.
	//
	// Any of "full", "excluded".
	ResponseInclusion BetaWebSearchTool20260318ResponseInclusion `json:"response_inclusion,omitzero"`
	// Parameters for the user's location. Used to provide more relevant search
	// results.
	UserLocation BetaUserLocationParam `json:"user_location,omitzero"`
	// Name of the tool.
	//
	// This is how the tool will be called by the model and in `tool_use` blocks.
	//
	// This field can be elided, and will marshal its zero value as "web_search".
	Name constant.WebSearch `json:"name" default:"web_search"`
	// This field can be elided, and will marshal its zero value as
	// "web_search_20260318".
	Type constant.WebSearch20260318 `json:"type" default:"web_search_20260318"`
	paramObj
}

// The properties ErrorCode, Type are required.
type BetaWebSearchToolRequestErrorObjectParam struct {
	// Any of "invalid_tool_input", "unavailable", "max_uses_exceeded",
	// "too_many_requests", "query_too_long", "request_too_large".
	ErrorCode BetaWebSearchToolResultErrorCode `json:"error_code,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "web_search_tool_result_error".
	Type constant.WebSearchToolResultError `json:"type" default:"web_search_tool_result_error"`
	paramObj
}

type BetaWebSearchToolResultBlock struct {
	Content   BetaWebSearchToolResultBlockContentUnion `json:"content" api:"required"`
	ToolUseID string                                   `json:"tool_use_id" api:"required"`
	Type      constant.WebSearchToolResult             `json:"type" default:"web_search_tool_result"`
	Caller    BetaWebSearchToolResultBlockCallerUnion  `json:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content     respjson.Field
		ToolUseID   respjson.Field
		Type        respjson.Field
		Caller      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// BetaWebSearchToolResultBlockCallerUnion contains all possible properties and
// values from [BetaDirectCaller], [BetaServerToolCaller],
// [BetaServerToolCaller20260120].
//
// Use the [BetaWebSearchToolResultBlockCallerUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaWebSearchToolResultBlockCallerUnion struct {
	// Any of "direct", "code_execution_20250825", "code_execution_20260120".
	Type   string `json:"type"`
	ToolID string `json:"tool_id"`
	JSON   struct {
		Type   respjson.Field
		ToolID respjson.Field
		raw    string
	} `json:"-"`
}

// BetaWebSearchToolResultBlockContentUnion contains all possible properties and
// values from [BetaWebSearchToolResultErrorObject], [[]BetaWebSearchResultBlock].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfBetaWebSearchResultBlockArray]
type BetaWebSearchToolResultBlockContentUnion struct {
	// This field will be present if the value is a [[]BetaWebSearchResultBlock]
	// instead of an object.
	OfBetaWebSearchResultBlockArray []BetaWebSearchResultBlock `json:",inline"`
	// This field is from variant [BetaWebSearchToolResultErrorObject].
	ErrorCode BetaWebSearchToolResultErrorCode `json:"error_code"`
	// This field is from variant [BetaWebSearchToolResultErrorObject].
	Type constant.WebSearchToolResultError `json:"type"`
	JSON struct {
		OfBetaWebSearchResultBlockArray respjson.Field
		ErrorCode                       respjson.Field
		Type                            respjson.Field
		raw                             string
	} `json:"-"`
}

// The properties Content, ToolUseID, Type are required.
type BetaWebSearchToolResultBlockParam struct {
	Content   BetaWebSearchToolResultBlockParamContentUnion `json:"content,omitzero" api:"required"`
	ToolUseID string                                        `json:"tool_use_id" api:"required"`
	// Create a cache control breakpoint at this content block.
	CacheControl BetaCacheControlEphemeralParam               `json:"cache_control,omitzero"`
	Caller       BetaWebSearchToolResultBlockParamCallerUnion `json:"caller,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "web_search_tool_result".
	Type constant.WebSearchToolResult `json:"type" default:"web_search_tool_result"`
	paramObj
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaWebSearchToolResultBlockParamCallerUnion struct {
	OfDirect                *BetaDirectCallerParam             `json:",omitzero,inline" variant:"direct"`
	OfCodeExecution20250825 *BetaServerToolCallerParam         `json:",omitzero,inline" variant:"code_execution_20250825"`
	OfCodeExecution20260120 *BetaServerToolCaller20260120Param `json:",omitzero,inline" variant:"code_execution_20260120"`
	paramUnion              `discriminator:"type"`
}

func BetaNewWebSearchToolRequestError(errorCode BetaWebSearchToolResultErrorCode) BetaWebSearchToolResultBlockParamContentUnion {
	var variant BetaWebSearchToolRequestErrorObjectParam
	variant.ErrorCode = errorCode
	return BetaWebSearchToolResultBlockParamContentUnion{OfError: &variant}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaWebSearchToolResultBlockParamContentUnion struct {
	OfResultBlock []BetaWebSearchResultBlockParam           `json:",omitzero,inline"`
	OfError       *BetaWebSearchToolRequestErrorObjectParam `json:",omitzero,inline"`
	paramUnion
}

type BetaWebSearchToolResultErrorCode string

const (
	BetaWebSearchToolResultErrorCodeInvalidToolInput BetaWebSearchToolResultErrorCode = "invalid_tool_input"
	BetaWebSearchToolResultErrorCodeUnavailable      BetaWebSearchToolResultErrorCode = "unavailable"
	BetaWebSearchToolResultErrorCodeMaxUsesExceeded  BetaWebSearchToolResultErrorCode = "max_uses_exceeded"
	BetaWebSearchToolResultErrorCodeTooManyRequests  BetaWebSearchToolResultErrorCode = "too_many_requests"
	BetaWebSearchToolResultErrorCodeQueryTooLong     BetaWebSearchToolResultErrorCode = "query_too_long"
	BetaWebSearchToolResultErrorCodeRequestTooLarge  BetaWebSearchToolResultErrorCode = "request_too_large"
)

type BetaWebSearchToolResultErrorObject struct {
	// Any of "invalid_tool_input", "unavailable", "max_uses_exceeded",
	// "too_many_requests", "query_too_long", "request_too_large".
	ErrorCode BetaWebSearchToolResultErrorCode  `json:"error_code" api:"required"`
	Type      constant.WebSearchToolResultError `json:"type" default:"web_search_tool_result_error"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ErrorCode   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Deprecated: BetaWebSearchToolResultError has been renamed to
// BetaWebSearchToolResultErrorObject
type BetaWebSearchToolResultError = BetaWebSearchToolResultErrorObject

// Deprecated: BetaWebSearchToolRequestErrorParam has been renamed to
// BetaWebSearchToolRequestErrorObjectParam
type BetaWebSearchToolRequestErrorParam = BetaWebSearchToolRequestErrorObjectParam

// Deprecated: BetaCodeExecutionToolResultError has been renamed to
// BetaCodeExecutionToolResultErrorObject
type BetaCodeExecutionToolResultError = BetaCodeExecutionToolResultErrorObject

// Deprecated: BetaBashCodeExecutionToolResultError has been renamed to
// BetaBashCodeExecutionToolResultErrorObject
type BetaBashCodeExecutionToolResultError = BetaBashCodeExecutionToolResultErrorObject

// Deprecated: BetaBashCodeExecutionToolResultErrorErrorCode has been renamed to
// BetaBashCodeExecutionToolResultErrorObjectErrorCode
type BetaBashCodeExecutionToolResultErrorErrorCode = BetaBashCodeExecutionToolResultErrorObjectErrorCode

// Deprecated: BetaBashCodeExecutionToolResultErrorErrorCodeInvalidToolInput has
// been renamed to
// BetaBashCodeExecutionToolResultErrorObjectErrorCodeInvalidToolInput
const BetaBashCodeExecutionToolResultErrorErrorCodeInvalidToolInput = BetaBashCodeExecutionToolResultErrorObjectErrorCodeInvalidToolInput

// Deprecated: BetaBashCodeExecutionToolResultErrorErrorCodeUnavailable has been
// renamed to BetaBashCodeExecutionToolResultErrorObjectErrorCodeUnavailable
const BetaBashCodeExecutionToolResultErrorErrorCodeUnavailable = BetaBashCodeExecutionToolResultErrorObjectErrorCodeUnavailable

// Deprecated: BetaBashCodeExecutionToolResultErrorErrorCodeTooManyRequests has
// been renamed to
// BetaBashCodeExecutionToolResultErrorObjectErrorCodeTooManyRequests
const BetaBashCodeExecutionToolResultErrorErrorCodeTooManyRequests = BetaBashCodeExecutionToolResultErrorObjectErrorCodeTooManyRequests

// Deprecated: BetaBashCodeExecutionToolResultErrorErrorCodeExecutionTimeExceeded
// has been renamed to
// BetaBashCodeExecutionToolResultErrorObjectErrorCodeExecutionTimeExceeded
const BetaBashCodeExecutionToolResultErrorErrorCodeExecutionTimeExceeded = BetaBashCodeExecutionToolResultErrorObjectErrorCodeExecutionTimeExceeded

// Deprecated: BetaBashCodeExecutionToolResultErrorErrorCodeOutputFileTooLarge has
// been renamed to
// BetaBashCodeExecutionToolResultErrorObjectErrorCodeOutputFileTooLarge
const BetaBashCodeExecutionToolResultErrorErrorCodeOutputFileTooLarge = BetaBashCodeExecutionToolResultErrorObjectErrorCodeOutputFileTooLarge

// Deprecated: BetaTextEditorCodeExecutionToolResultError has been renamed to
// BetaTextEditorCodeExecutionToolResultErrorObject
type BetaTextEditorCodeExecutionToolResultError = BetaTextEditorCodeExecutionToolResultErrorObject

// Deprecated: BetaTextEditorCodeExecutionToolResultErrorErrorCode has been renamed
// to BetaTextEditorCodeExecutionToolResultErrorObjectErrorCode
type BetaTextEditorCodeExecutionToolResultErrorErrorCode = BetaTextEditorCodeExecutionToolResultErrorObjectErrorCode

// Deprecated: BetaTextEditorCodeExecutionToolResultErrorErrorCodeInvalidToolInput
// has been renamed to
// BetaTextEditorCodeExecutionToolResultErrorObjectErrorCodeInvalidToolInput
const BetaTextEditorCodeExecutionToolResultErrorErrorCodeInvalidToolInput = BetaTextEditorCodeExecutionToolResultErrorObjectErrorCodeInvalidToolInput

// Deprecated: BetaTextEditorCodeExecutionToolResultErrorErrorCodeUnavailable has
// been renamed to
// BetaTextEditorCodeExecutionToolResultErrorObjectErrorCodeUnavailable
const BetaTextEditorCodeExecutionToolResultErrorErrorCodeUnavailable = BetaTextEditorCodeExecutionToolResultErrorObjectErrorCodeUnavailable

// Deprecated: BetaTextEditorCodeExecutionToolResultErrorErrorCodeTooManyRequests
// has been renamed to
// BetaTextEditorCodeExecutionToolResultErrorObjectErrorCodeTooManyRequests
const BetaTextEditorCodeExecutionToolResultErrorErrorCodeTooManyRequests = BetaTextEditorCodeExecutionToolResultErrorObjectErrorCodeTooManyRequests

// Deprecated:
// BetaTextEditorCodeExecutionToolResultErrorErrorCodeExecutionTimeExceeded has
// been renamed to
// BetaTextEditorCodeExecutionToolResultErrorObjectErrorCodeExecutionTimeExceeded
const BetaTextEditorCodeExecutionToolResultErrorErrorCodeExecutionTimeExceeded = BetaTextEditorCodeExecutionToolResultErrorObjectErrorCodeExecutionTimeExceeded

// Deprecated: BetaTextEditorCodeExecutionToolResultErrorErrorCodeFileNotFound has
// been renamed to
// BetaTextEditorCodeExecutionToolResultErrorObjectErrorCodeFileNotFound
const BetaTextEditorCodeExecutionToolResultErrorErrorCodeFileNotFound = BetaTextEditorCodeExecutionToolResultErrorObjectErrorCodeFileNotFound

// Deprecated: BetaToolSearchToolResultError has been renamed to
// BetaToolSearchToolResultErrorObject
type BetaToolSearchToolResultError = BetaToolSearchToolResultErrorObject

// Deprecated: BetaToolSearchToolResultErrorErrorCode has been renamed to
// BetaToolSearchToolResultErrorObjectErrorCode
type BetaToolSearchToolResultErrorErrorCode = BetaToolSearchToolResultErrorObjectErrorCode

// Deprecated: BetaToolSearchToolResultErrorErrorCodeInvalidToolInput has been
// renamed to BetaToolSearchToolResultErrorObjectErrorCodeInvalidToolInput
const BetaToolSearchToolResultErrorErrorCodeInvalidToolInput = BetaToolSearchToolResultErrorObjectErrorCodeInvalidToolInput

// Deprecated: BetaToolSearchToolResultErrorErrorCodeUnavailable has been renamed
// to BetaToolSearchToolResultErrorObjectErrorCodeUnavailable
const BetaToolSearchToolResultErrorErrorCodeUnavailable = BetaToolSearchToolResultErrorObjectErrorCodeUnavailable

// Deprecated: BetaToolSearchToolResultErrorErrorCodeTooManyRequests has been
// renamed to BetaToolSearchToolResultErrorObjectErrorCodeTooManyRequests
const BetaToolSearchToolResultErrorErrorCodeTooManyRequests = BetaToolSearchToolResultErrorObjectErrorCodeTooManyRequests

// Deprecated: BetaToolSearchToolResultErrorErrorCodeExecutionTimeExceeded has been
// renamed to BetaToolSearchToolResultErrorObjectErrorCodeExecutionTimeExceeded
const BetaToolSearchToolResultErrorErrorCodeExecutionTimeExceeded = BetaToolSearchToolResultErrorObjectErrorCodeExecutionTimeExceeded

// Deprecated: BetaAdvisorToolResultError has been renamed to
// BetaAdvisorToolResultErrorObject
type BetaAdvisorToolResultError = BetaAdvisorToolResultErrorObject

// Deprecated: BetaAdvisorToolResultErrorErrorCode has been renamed to
// BetaAdvisorToolResultErrorObjectErrorCode
type BetaAdvisorToolResultErrorErrorCode = BetaAdvisorToolResultErrorObjectErrorCode

// Deprecated: BetaAdvisorToolResultErrorErrorCodeMaxUsesExceeded has been renamed
// to BetaAdvisorToolResultErrorObjectErrorCodeMaxUsesExceeded
const BetaAdvisorToolResultErrorErrorCodeMaxUsesExceeded = BetaAdvisorToolResultErrorObjectErrorCodeMaxUsesExceeded

// Deprecated: BetaAdvisorToolResultErrorErrorCodePromptTooLong has been renamed to
// BetaAdvisorToolResultErrorObjectErrorCodePromptTooLong
const BetaAdvisorToolResultErrorErrorCodePromptTooLong = BetaAdvisorToolResultErrorObjectErrorCodePromptTooLong

// Deprecated: BetaAdvisorToolResultErrorErrorCodeTooManyRequests has been renamed
// to BetaAdvisorToolResultErrorObjectErrorCodeTooManyRequests
const BetaAdvisorToolResultErrorErrorCodeTooManyRequests = BetaAdvisorToolResultErrorObjectErrorCodeTooManyRequests

// Deprecated: BetaAdvisorToolResultErrorErrorCodeOverloaded has been renamed to
// BetaAdvisorToolResultErrorObjectErrorCodeOverloaded
const BetaAdvisorToolResultErrorErrorCodeOverloaded = BetaAdvisorToolResultErrorObjectErrorCodeOverloaded

// Deprecated: BetaAdvisorToolResultErrorErrorCodeUnavailable has been renamed to
// BetaAdvisorToolResultErrorObjectErrorCodeUnavailable
const BetaAdvisorToolResultErrorErrorCodeUnavailable = BetaAdvisorToolResultErrorObjectErrorCodeUnavailable

// Deprecated: BetaAdvisorToolResultErrorErrorCodeExecutionTimeExceeded has been
// renamed to BetaAdvisorToolResultErrorObjectErrorCodeExecutionTimeExceeded
const BetaAdvisorToolResultErrorErrorCodeExecutionTimeExceeded = BetaAdvisorToolResultErrorObjectErrorCodeExecutionTimeExceeded

// Deprecated: BetaAdvisorToolResultErrorErrorCodeModelNotFound has been renamed to
// BetaAdvisorToolResultErrorObjectErrorCodeModelNotFound
const BetaAdvisorToolResultErrorErrorCodeModelNotFound = BetaAdvisorToolResultErrorObjectErrorCodeModelNotFound

type BetaMessageNewParams struct {
	// The maximum number of tokens to generate before stopping.
	//
	// Note that our models may stop *before* reaching this maximum. The limit applies
	// to each call to the requested model. A request that uses server tools can call
	// the model more than once, so `usage.output_tokens` can exceed `max_tokens`.
	//
	// Set to `0` to populate the
	// [prompt cache](https://platform.claude.com/docs/en/build-with-claude/prompt-caching#pre-warming-the-cache)
	// without generating a response.
	//
	// Different models have different maximum values for this parameter. See
	// [models](https://platform.claude.com/docs/en/about-claude/models/overview) for
	// details.
	MaxTokens int64 `json:"max_tokens" api:"required"`
	// Input messages.
	//
	// Our models are trained to operate on alternating `user` and `assistant`
	// conversational turns. When creating a new `Message`, you specify the prior
	// conversational turns with the `messages` parameter, and the model then generates
	// the next `Message` in the conversation. Consecutive `user` or `assistant` turns
	// in your request will be combined into a single turn.
	//
	// Each input message must be an object with a `role` and `content`. You can
	// specify a single `user`-role message, or you can include multiple `user` and
	// `assistant` messages.
	//
	// If the final message uses the `assistant` role, the response content will
	// continue immediately from the content in that message. This can be used to
	// constrain part of the model's response. This is called prefill. On models that
	// don't support prefill, creating a message that ends with a partial `assistant`
	// response returns a 400 error. See
	// [Prefill not supported](https://platform.claude.com/docs/en/api/errors#prefill-not-supported).
	//
	// Example with a single `user` message:
	//
	// ```json
	// [{ "role": "user", "content": "Hello, Claude" }]
	// ```
	//
	// Example with multiple conversational turns:
	//
	// ```json
	// [
	//   { "role": "user", "content": "Hello there." },
	//   { "role": "assistant", "content": "Hi, I'm Claude. How can I help you?" },
	//   { "role": "user", "content": "Can you explain LLMs in plain English?" }
	// ]
	// ```
	//
	// Example with a partially-filled response from Claude, for models that support
	// prefill:
	//
	// ```json
	// [
	//   {
	//     "role": "user",
	//     "content": "What's the Greek name for Sun? (A) Sol (B) Helios (C) Sun"
	//   },
	//   { "role": "assistant", "content": "The best answer is (" }
	// ]
	// ```
	//
	// Each input message `content` may be either a single `string` or an array of
	// content blocks, where each block has a specific `type`. Using a `string` for
	// `content` is shorthand for an array of one content block of type `"text"`. The
	// following input messages are equivalent:
	//
	// ```json
	// { "role": "user", "content": "Hello, Claude" }
	// ```
	//
	// ```json
	// { "role": "user", "content": [{ "type": "text", "text": "Hello, Claude" }] }
	// ```
	//
	// See
	// [input examples](https://platform.claude.com/docs/en/build-with-claude/working-with-messages).
	//
	// Note that if you want to include a
	// [system prompt](https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/claude-prompting-best-practices#give-claude-a-role),
	// you can use the top-level `system` parameter.
	//
	// There is a limit of 100,000 messages in a single request.
	Messages []BetaMessageParam `json:"messages,omitzero" api:"required"`
	// The model that will complete your prompt.
	//
	// See [models](https://docs.anthropic.com/en/docs/models-overview) for additional
	// details and options.
	Model Model `json:"model,omitzero" api:"required"`
	// Specifies the geographic region for inference processing. If not specified, the
	// workspace's `default_inference_geo` is used.
	InferenceGeo param.Opt[string] `json:"inference_geo,omitzero"`
	// How many minutes the server works on the request: an integer from 15 to 60. The
	// default is 60. The value is an upper bound and is not precise. A request that is
	// still running at the timeout ends in a `timeout_error`. With `resumption`
	// enabled, it ends with `stop_reason: "server_timeout"` instead, unless it has no
	// new output or the server cannot stop it cleanly. A client that enables
	// `resumption` can set its own timeout to the same value.
	ServerTimeoutMinutes param.Opt[int64] `json:"server_timeout_minutes,omitzero"`
	// The user profile ID to attribute this request to. Use when acting on behalf of a
	// party other than your organization.
	UserProfileID param.Opt[string] `header:"anthropic-user-profile-id,omitzero" json:"-"`
	// Optional header to select the Workspace for this request. The value is a
	// Workspace ID (for example, `wrkspc_011CZkZaBF1tNoB5wlCeusgy`).
	//
	// Only needed for credentials that can act on more than one Workspace. A
	// credential that belongs to a specific Workspace may omit it; if sent, it must
	// match that Workspace.
	WorkspaceID param.Opt[string] `header:"anthropic-workspace-id,omitzero" json:"-"`
	// Container identifier for reuse across requests.
	Container BetaMessageNewParamsContainerUnion `json:"container,omitzero"`
	// The `fallback_credit_token` from a prior refusal's `stop_details`.
	//
	// When a preceding request was refused and returned a `fallback_credit_token`,
	// pass that code here on the retry to have the retry's cache-creation tokens for
	// the prefix that was warm on the refused model billed at the cache-read rate.
	// Must be redeemed by the same organization and workspace, with the same request
	// body (optionally extended by one appended `assistant` message whose content is
	// the partial text — with any trailing whitespace stripped from the final text
	// block — and paired server-tool blocks streamed before the refusal; the
	// appended-assistant form is not available for requests with `output_format` set
	// or forced `tool_choice`), on an eligible fallback model, on the same platform,
	// and within 5 minutes of the refusal; a mismatch is a 400. A token minted
	// mid-server-tool-loop whose partial content was continuable may only be redeemed
	// with the appended-assistant form — if an exact-body retry is rejected with a 400
	// saying the token must be redeemed by continuing the partial response, retry with
	// the appended-assistant form instead.
	//
	// When the appended-assistant form is used on a model that otherwise disallows
	// assistant-turn prefill, this token also authorizes that one prefill.
	FallbackCreditToken BetaMessageNewParamsFallbackCreditTokenUnion `json:"fallback_credit_token,omitzero"`
	// Opt-in server-side retry on one or more substitute models when the requested
	// model declines for policy reasons. Tried in order: if the first entry also
	// declines, the second is tried, and so on. Some models don't support fallbacks;
	// on those models, a list of fallback models returns a 400 error. See
	// [Server-side fallback](https://platform.claude.com/docs/en/build-with-claude/refusals-and-fallback#server-side-fallback).
	// The string "default" requests the requested model's server-defined default
	// fallback configuration. On a model that doesn't support fallbacks, the request
	// runs on the requested model alone, so a declined request stays declined.
	Fallbacks BetaFallbacksParamUnion `json:"fallbacks,omitzero"`
	// The inference speed mode for this request. `"fast"` enables high
	// output-tokens-per-second inference.
	//
	// Some models require the `fast-mode-2026-02-01` beta header when `speed` is
	// `"fast"`. See
	// [fast mode](https://platform.claude.com/docs/en/build-with-claude/fast-mode) for
	// which models.
	//
	// Any of "standard", "fast".
	Speed BetaMessageNewParamsSpeed `json:"speed,omitzero"`
	// Server-held conversation state (a Thread). `{"type": "create"}` asks the server
	// to hold this conversation's state under the response's `id`;
	// `{"type": "continue", "previous_message_id": ...}` resumes from a previous
	// response so only the new turn's messages are sent. The response shape is
	// unchanged.
	Thread BetaMessageThreadParamUnion `json:"thread,omitzero"`
	// Declares which organization is billed for this request.
	// `{"type": "billing_policy", "bill_to": "user_profile"}` bills the customer
	// behind the user profile named in the `anthropic-user-profile-id` header, instead
	// of your organization. If that customer has not linked an Anthropic organization
	// to the profile, or has not allowed your organization to bill it, the request is
	// rejected rather than billed to you. Omit the field, or send `"bill_to": "self"`
	// (the default), to be billed as usual.
	//
	// Message Batches does not currently support billing the customer behind a user
	// profile. In a batch, omit the field or send `"bill_to": "self"`. A request in a
	// batch that sets `"bill_to": "user_profile"` gets an `errored` result with an
	// `invalid_request_error`, nobody is billed for it, and the batch's other requests
	// run as usual.
	BillingPolicy BetaBillingPolicyParam `json:"billing_policy,omitzero"`
	// Top-level cache control automatically applies a cache_control marker to the last
	// cacheable block in the request.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// Compaction configuration.
	//
	// When set on `POST /v1/messages`, the request is a compaction request: the
	// conversation in `messages` is summarized and the response holds only the
	// resulting `compaction` block (`stop_reason` `"compaction"`), which later
	// requests send first in `messages` in place of the messages it summarizes.
	// `POST /v1/messages/count_tokens` accepts this parameter and ignores it: the
	// count it returns is for the conversation in `messages` as sent. Cannot be
	// combined with `context_management`.
	Compaction BetaCompactionConfigUnionParam `json:"compaction,omitzero"`
	// Context management configuration.
	//
	// This allows you to control how Claude manages context across multiple requests,
	// such as whether to clear function results or not.
	ContextManagement BetaContextManagementConfigParam `json:"context_management,omitzero"`
	// Request-level diagnostics. Supply `previous_message_id` to have the response
	// include `diagnostics.cache_miss_reason` explaining any prompt-cache divergence
	// from that prior request.
	Diagnostics BetaDiagnosticsParam `json:"diagnostics,omitzero"`
	// MCP servers to be utilized in this request
	MCPServers []BetaRequestMCPServerURLDefinitionParam `json:"mcp_servers,omitzero"`
	// An object describing metadata about the request.
	Metadata BetaMetadataParam `json:"metadata,omitzero"`
	// Configuration options for the model's output, such as the output format.
	OutputConfig BetaOutputConfigParam `json:"output_config,omitzero"`
	// A schema to specify Claude's output format in responses. `output_config.format`
	// replaces this parameter. See
	// [structured outputs](https://platform.claude.com/docs/en/build-with-claude/structured-outputs)
	OutputFormat BetaJSONOutputFormatParam `json:"output_format,omitzero"`
	// With `{"type": "enabled"}`, a response that stops at `max_tokens`, the server
	// timeout, `pause_turn` or a refusal leaves any incomplete block out of `content`,
	// and `stop_details.resumption` says whether a token continues the turn. After a
	// refusal, the token is for another model. `{"type": "disabled"}`, the default,
	// returns no token.
	Resumption BetaResumptionParamUnion `json:"resumption,omitzero"`
	// Determines whether to use priority capacity (if available) or standard capacity
	// for this request.
	//
	// Anthropic offers different levels of service for your API requests. See
	// [service-tiers](https://platform.claude.com/docs/en/api/service-tiers) for
	// details.
	//
	// Any of "auto", "standard_only".
	ServiceTier BetaMessageNewParamsServiceTier `json:"service_tier,omitzero"`
	// Custom text sequences that will cause the model to stop generating.
	//
	// Our models will normally stop when they have naturally completed their turn,
	// which will result in a response `stop_reason` of `"end_turn"`.
	//
	// If you want the model to stop generating when it encounters custom strings of
	// text, you can use the `stop_sequences` parameter. If the model encounters one of
	// the custom sequences, the response `stop_reason` value will be `"stop_sequence"`
	// and the response `stop_sequence` value will contain the matched stop sequence.
	StopSequences []string `json:"stop_sequences,omitzero"`
	// System prompt.
	//
	// A system prompt is a way of providing context and instructions to Claude, such
	// as specifying a particular goal or role. See our
	// [guide to system prompts](https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/claude-prompting-best-practices#give-claude-a-role).
	System []BetaTextBlockParam `json:"system,omitzero"`
	// Configuration for Claude's thinking.
	//
	// With `{"type": "adaptive"}`, Claude decides when and how much to think. With
	// `{"type": "enabled"}` (manual extended thinking), you set a `budget_tokens` of
	// at least 1,024. Thinking tokens count toward your `max_tokens` limit.
	//
	// Which `type` values are accepted, and what happens when you omit `thinking`,
	// depend on the model. See
	// [thinking](https://platform.claude.com/docs/en/build-with-claude/thinking#configuring-thinking)
	// for each model's behavior.
	Thinking BetaThinkingConfigParamUnion `json:"thinking,omitzero"`
	// How the model should use the provided tools. The model can use a specific tool,
	// any available tool, decide by itself, or not use tools at all.
	ToolChoice BetaToolChoiceUnionParam `json:"tool_choice,omitzero"`
	// Definitions of tools that the model may use.
	//
	// If you include `tools` in your API request, the model may return `tool_use`
	// content blocks that represent the model's use of those tools. You can then run
	// those tools using the tool input generated by the model and then optionally
	// return results back to the model using `tool_result` content blocks.
	//
	// There are two types of tools: **client tools** and **server tools**. The
	// behavior described below applies to client tools. For
	// [server tools](https://platform.claude.com/docs/en/agents-and-tools/tool-use/server-tools),
	// see their individual documentation as each has its own behavior (e.g., the
	// [web search tool](https://platform.claude.com/docs/en/agents-and-tools/tool-use/web-search-tool)).
	//
	// Each tool definition includes:
	//
	//   - `name`: Name of the tool.
	//   - `description`: Optional, but strongly-recommended description of the tool.
	//   - `input_schema`: [JSON schema](https://json-schema.org/draft/2020-12) for the
	//     tool `input` shape that the model will produce in `tool_use` output content
	//     blocks.
	//
	// For example, if you defined `tools` as:
	//
	// ```json
	// [
	//   {
	//     "name": "get_stock_price",
	//     "description": "Get the current stock price for a given ticker symbol.",
	//     "input_schema": {
	//       "type": "object",
	//       "properties": {
	//         "ticker": {
	//           "type": "string",
	//           "description": "The stock ticker symbol, e.g. AAPL for Apple Inc."
	//         }
	//       },
	//       "required": ["ticker"]
	//     }
	//   }
	// ]
	// ```
	//
	// And then asked the model "What's the S&P 500 at today?", the model might produce
	// `tool_use` content blocks in the response like this:
	//
	// ```json
	// [
	//   {
	//     "type": "tool_use",
	//     "id": "toolu_01D7FLrfh4GYq7yT1ULFeyMV",
	//     "name": "get_stock_price",
	//     "input": { "ticker": "^GSPC" }
	//   }
	// ]
	// ```
	//
	// You might then run your `get_stock_price` tool with `{"ticker": "^GSPC"}` as an
	// input, and return the following back to the model in a subsequent `user`
	// message:
	//
	// ```json
	// [
	//   {
	//     "type": "tool_result",
	//     "tool_use_id": "toolu_01D7FLrfh4GYq7yT1ULFeyMV",
	//     "content": "259.75 USD"
	//   }
	// ]
	// ```
	//
	// Tools can be used for workflows that include running client-side tools and
	// functions, or more generally whenever you want the model to produce a particular
	// JSON structure of output.
	//
	// See our
	// [guide](https://platform.claude.com/docs/en/agents-and-tools/tool-use/overview)
	// for more details.
	Tools []BetaToolUnionParam `json:"tools,omitzero"`
	// Optional header to specify the beta version(s) you want to use.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

// Container identifier for reuse across requests.
//
// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaMessageNewParamsContainerUnion struct {
	OfContainer *BetaContainerParams `json:",omitzero,inline"`
	OfString    param.Opt[string]    `json:",omitzero,inline"`
	paramUnion
}

// The `fallback_credit_token` from a prior refusal's `stop_details`.
//
// When a preceding request was refused and returned a `fallback_credit_token`,
// pass that code here on the retry to have the retry's cache-creation tokens for
// the prefix that was warm on the refused model billed at the cache-read rate.
// Must be redeemed by the same organization and workspace, with the same request
// body (optionally extended by one appended `assistant` message whose content is
// the partial text — with any trailing whitespace stripped from the final text
// block — and paired server-tool blocks streamed before the refusal; the
// appended-assistant form is not available for requests with `output_format` set
// or forced `tool_choice`), on an eligible fallback model, on the same platform,
// and within 5 minutes of the refusal; a mismatch is a 400. A token minted
// mid-server-tool-loop whose partial content was continuable may only be redeemed
// with the appended-assistant form — if an exact-body retry is rejected with a 400
// saying the token must be redeemed by continuing the partial response, retry with
// the appended-assistant form instead.
//
// When the appended-assistant form is used on a model that otherwise disallows
// assistant-turn prefill, this token also authorizes that one prefill.
//
// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaMessageNewParamsFallbackCreditTokenUnion struct {
	OfString              param.Opt[string]             `json:",omitzero,inline"`
	OfFallbackCreditToken *BetaFallbackCreditTokenParam `json:",omitzero,inline"`
	paramUnion
}

// Determines whether to use priority capacity (if available) or standard capacity
// for this request.
//
// Anthropic offers different levels of service for your API requests. See
// [service-tiers](https://platform.claude.com/docs/en/api/service-tiers) for
// details.
type BetaMessageNewParamsServiceTier string

const (
	BetaMessageNewParamsServiceTierAuto         BetaMessageNewParamsServiceTier = "auto"
	BetaMessageNewParamsServiceTierStandardOnly BetaMessageNewParamsServiceTier = "standard_only"
)

// The inference speed mode for this request. `"fast"` enables high
// output-tokens-per-second inference.
//
// Some models require the `fast-mode-2026-02-01` beta header when `speed` is
// `"fast"`. See
// [fast mode](https://platform.claude.com/docs/en/build-with-claude/fast-mode) for
// which models.
type BetaMessageNewParamsSpeed string

const (
	BetaMessageNewParamsSpeedStandard BetaMessageNewParamsSpeed = "standard"
	BetaMessageNewParamsSpeedFast     BetaMessageNewParamsSpeed = "fast"
)

type BetaMessageCountTokensParams struct {
	// Input messages.
	//
	// Our models are trained to operate on alternating `user` and `assistant`
	// conversational turns. When creating a new `Message`, you specify the prior
	// conversational turns with the `messages` parameter, and the model then generates
	// the next `Message` in the conversation. Consecutive `user` or `assistant` turns
	// in your request will be combined into a single turn.
	//
	// Each input message must be an object with a `role` and `content`. You can
	// specify a single `user`-role message, or you can include multiple `user` and
	// `assistant` messages.
	//
	// If the final message uses the `assistant` role, the response content will
	// continue immediately from the content in that message. This can be used to
	// constrain part of the model's response. This is called prefill. On models that
	// don't support prefill, creating a message that ends with a partial `assistant`
	// response returns a 400 error. See
	// [Prefill not supported](https://platform.claude.com/docs/en/api/errors#prefill-not-supported).
	//
	// Example with a single `user` message:
	//
	// ```json
	// [{ "role": "user", "content": "Hello, Claude" }]
	// ```
	//
	// Example with multiple conversational turns:
	//
	// ```json
	// [
	//   { "role": "user", "content": "Hello there." },
	//   { "role": "assistant", "content": "Hi, I'm Claude. How can I help you?" },
	//   { "role": "user", "content": "Can you explain LLMs in plain English?" }
	// ]
	// ```
	//
	// Example with a partially-filled response from Claude, for models that support
	// prefill:
	//
	// ```json
	// [
	//   {
	//     "role": "user",
	//     "content": "What's the Greek name for Sun? (A) Sol (B) Helios (C) Sun"
	//   },
	//   { "role": "assistant", "content": "The best answer is (" }
	// ]
	// ```
	//
	// Each input message `content` may be either a single `string` or an array of
	// content blocks, where each block has a specific `type`. Using a `string` for
	// `content` is shorthand for an array of one content block of type `"text"`. The
	// following input messages are equivalent:
	//
	// ```json
	// { "role": "user", "content": "Hello, Claude" }
	// ```
	//
	// ```json
	// { "role": "user", "content": [{ "type": "text", "text": "Hello, Claude" }] }
	// ```
	//
	// See
	// [input examples](https://platform.claude.com/docs/en/build-with-claude/working-with-messages).
	//
	// Note that if you want to include a
	// [system prompt](https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/claude-prompting-best-practices#give-claude-a-role),
	// you can use the top-level `system` parameter.
	//
	// There is a limit of 100,000 messages in a single request.
	Messages []BetaMessageParam `json:"messages,omitzero" api:"required"`
	// The model that will complete your prompt.
	//
	// See [models](https://docs.anthropic.com/en/docs/models-overview) for additional
	// details and options.
	Model Model `json:"model,omitzero" api:"required"`
	// The user profile ID to attribute this request to. Use when acting on behalf of a
	// party other than your organization.
	UserProfileID param.Opt[string] `header:"anthropic-user-profile-id,omitzero" json:"-"`
	// Optional header to select the Workspace for this request. The value is a
	// Workspace ID (for example, `wrkspc_011CZkZaBF1tNoB5wlCeusgy`).
	//
	// Only needed for credentials that can act on more than one Workspace. A
	// credential that belongs to a specific Workspace may omit it; if sent, it must
	// match that Workspace.
	WorkspaceID param.Opt[string] `header:"anthropic-workspace-id,omitzero" json:"-"`
	// The inference speed mode for this request. `"fast"` enables high
	// output-tokens-per-second inference.
	//
	// Some models require the `fast-mode-2026-02-01` beta header when `speed` is
	// `"fast"`. See
	// [fast mode](https://platform.claude.com/docs/en/build-with-claude/fast-mode) for
	// which models.
	//
	// Any of "standard", "fast".
	Speed BetaMessageCountTokensParamsSpeed `json:"speed,omitzero"`
	// Declares which organization is billed when this body is sent to `/v1/messages`.
	// Accepted here so that you can count the tokens of the exact body you will send,
	// and otherwise ignored: counting tokens bills nobody, so no user profile is
	// required.
	BillingPolicy BetaBillingPolicyParam `json:"billing_policy,omitzero"`
	// Top-level cache control automatically applies a cache_control marker to the last
	// cacheable block in the request.
	CacheControl BetaCacheControlEphemeralParam `json:"cache_control,omitzero"`
	// Compaction configuration.
	//
	// When set on `POST /v1/messages`, the request is a compaction request: the
	// conversation in `messages` is summarized and the response holds only the
	// resulting `compaction` block (`stop_reason` `"compaction"`), which later
	// requests send first in `messages` in place of the messages it summarizes.
	// `POST /v1/messages/count_tokens` accepts this parameter and ignores it: the
	// count it returns is for the conversation in `messages` as sent. Cannot be
	// combined with `context_management`.
	Compaction BetaCompactionConfigUnionParam `json:"compaction,omitzero"`
	// Context management configuration.
	//
	// This allows you to control how Claude manages context across multiple requests,
	// such as whether to clear function results or not.
	ContextManagement BetaContextManagementConfigParam `json:"context_management,omitzero"`
	// MCP servers to be utilized in this request
	MCPServers []BetaRequestMCPServerURLDefinitionParam `json:"mcp_servers,omitzero"`
	// Configuration options for the model's output, such as the output format.
	OutputConfig BetaOutputConfigParam `json:"output_config,omitzero"`
	// A schema to specify Claude's output format in responses. `output_config.format`
	// replaces this parameter. See
	// [structured outputs](https://platform.claude.com/docs/en/build-with-claude/structured-outputs)
	OutputFormat BetaJSONOutputFormatParam `json:"output_format,omitzero"`
	// Accepted here so that you can count the request that continues a paused turn.
	// The request must match the paused request in the fields that this endpoint
	// accepts. The block that the token stands for is counted. Counting does not use
	// the token up.
	Resumption BetaResumptionParamUnion `json:"resumption,omitzero"`
	// System prompt.
	//
	// A system prompt is a way of providing context and instructions to Claude, such
	// as specifying a particular goal or role. See our
	// [guide to system prompts](https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/claude-prompting-best-practices#give-claude-a-role).
	System BetaMessageCountTokensParamsSystemUnion `json:"system,omitzero"`
	// Configuration for Claude's thinking.
	//
	// With `{"type": "adaptive"}`, Claude decides when and how much to think. With
	// `{"type": "enabled"}` (manual extended thinking), you set a `budget_tokens` of
	// at least 1,024. Thinking tokens count toward your `max_tokens` limit.
	//
	// Which `type` values are accepted, and what happens when you omit `thinking`,
	// depend on the model. See
	// [thinking](https://platform.claude.com/docs/en/build-with-claude/thinking#configuring-thinking)
	// for each model's behavior.
	Thinking BetaThinkingConfigParamUnion `json:"thinking,omitzero"`
	// How the model should use the provided tools. The model can use a specific tool,
	// any available tool, decide by itself, or not use tools at all.
	ToolChoice BetaToolChoiceUnionParam `json:"tool_choice,omitzero"`
	// Definitions of tools that the model may use.
	//
	// If you include `tools` in your API request, the model may return `tool_use`
	// content blocks that represent the model's use of those tools. You can then run
	// those tools using the tool input generated by the model and then optionally
	// return results back to the model using `tool_result` content blocks.
	//
	// There are two types of tools: **client tools** and **server tools**. The
	// behavior described below applies to client tools. For
	// [server tools](https://platform.claude.com/docs/en/agents-and-tools/tool-use/server-tools),
	// see their individual documentation as each has its own behavior (e.g., the
	// [web search tool](https://platform.claude.com/docs/en/agents-and-tools/tool-use/web-search-tool)).
	//
	// Each tool definition includes:
	//
	//   - `name`: Name of the tool.
	//   - `description`: Optional, but strongly-recommended description of the tool.
	//   - `input_schema`: [JSON schema](https://json-schema.org/draft/2020-12) for the
	//     tool `input` shape that the model will produce in `tool_use` output content
	//     blocks.
	//
	// For example, if you defined `tools` as:
	//
	// ```json
	// [
	//   {
	//     "name": "get_stock_price",
	//     "description": "Get the current stock price for a given ticker symbol.",
	//     "input_schema": {
	//       "type": "object",
	//       "properties": {
	//         "ticker": {
	//           "type": "string",
	//           "description": "The stock ticker symbol, e.g. AAPL for Apple Inc."
	//         }
	//       },
	//       "required": ["ticker"]
	//     }
	//   }
	// ]
	// ```
	//
	// And then asked the model "What's the S&P 500 at today?", the model might produce
	// `tool_use` content blocks in the response like this:
	//
	// ```json
	// [
	//   {
	//     "type": "tool_use",
	//     "id": "toolu_01D7FLrfh4GYq7yT1ULFeyMV",
	//     "name": "get_stock_price",
	//     "input": { "ticker": "^GSPC" }
	//   }
	// ]
	// ```
	//
	// You might then run your `get_stock_price` tool with `{"ticker": "^GSPC"}` as an
	// input, and return the following back to the model in a subsequent `user`
	// message:
	//
	// ```json
	// [
	//   {
	//     "type": "tool_result",
	//     "tool_use_id": "toolu_01D7FLrfh4GYq7yT1ULFeyMV",
	//     "content": "259.75 USD"
	//   }
	// ]
	// ```
	//
	// Tools can be used for workflows that include running client-side tools and
	// functions, or more generally whenever you want the model to produce a particular
	// JSON structure of output.
	//
	// See our
	// [guide](https://platform.claude.com/docs/en/agents-and-tools/tool-use/overview)
	// for more details.
	Tools []BetaMessageCountTokensParamsToolUnion `json:"tools,omitzero"`
	// Optional header to specify the beta version(s) you want to use.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

// The inference speed mode for this request. `"fast"` enables high
// output-tokens-per-second inference.
//
// Some models require the `fast-mode-2026-02-01` beta header when `speed` is
// `"fast"`. See
// [fast mode](https://platform.claude.com/docs/en/build-with-claude/fast-mode) for
// which models.
type BetaMessageCountTokensParamsSpeed string

const (
	BetaMessageCountTokensParamsSpeedStandard BetaMessageCountTokensParamsSpeed = "standard"
	BetaMessageCountTokensParamsSpeedFast     BetaMessageCountTokensParamsSpeed = "fast"
)

// System prompt.
//
// A system prompt is a way of providing context and instructions to Claude, such
// as specifying a particular goal or role. See our
// [guide to system prompts](https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/claude-prompting-best-practices#give-claude-a-role).
//
// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaMessageCountTokensParamsSystemUnion struct {
	OfString             param.Opt[string]    `json:",omitzero,inline"`
	OfBetaTextBlockArray []BetaTextBlockParam `json:",omitzero,inline"`
	paramUnion
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaMessageCountTokensParamsToolUnion struct {
	OfTool                        *BetaToolParam                        `json:",omitzero,inline"`
	OfBashTool20241022            *BetaToolBash20241022Param            `json:",omitzero,inline"`
	OfBashTool20250124            *BetaToolBash20250124Param            `json:",omitzero,inline"`
	OfCodeExecutionTool20250522   *BetaCodeExecutionTool20250522Param   `json:",omitzero,inline"`
	OfCodeExecutionTool20250825   *BetaCodeExecutionTool20250825Param   `json:",omitzero,inline"`
	OfCodeExecutionTool20260120   *BetaCodeExecutionTool20260120Param   `json:",omitzero,inline"`
	OfCodeExecutionTool20260521   *BetaCodeExecutionTool20260521Param   `json:",omitzero,inline"`
	OfBrowserToolset20260801      *BetaBrowserToolset20260801Param      `json:",omitzero,inline"`
	OfComputerUseTool20241022     *BetaToolComputerUse20241022Param     `json:",omitzero,inline"`
	OfMemoryTool20250818          *BetaMemoryTool20250818Param          `json:",omitzero,inline"`
	OfComputerUseTool20250124     *BetaToolComputerUse20250124Param     `json:",omitzero,inline"`
	OfTextEditor20241022          *BetaToolTextEditor20241022Param      `json:",omitzero,inline"`
	OfComputerUseTool20251124     *BetaToolComputerUse20251124Param     `json:",omitzero,inline"`
	OfComputerToolset20260801     *BetaComputerToolset20260801Param     `json:",omitzero,inline"`
	OfTextEditor20250124          *BetaToolTextEditor20250124Param      `json:",omitzero,inline"`
	OfTextEditor20250429          *BetaToolTextEditor20250429Param      `json:",omitzero,inline"`
	OfTextEditor20250728          *BetaToolTextEditor20250728Param      `json:",omitzero,inline"`
	OfWebSearchTool20250305       *BetaWebSearchTool20250305Param       `json:",omitzero,inline"`
	OfWebFetchTool20250910        *BetaWebFetchTool20250910Param        `json:",omitzero,inline"`
	OfWebSearchTool20260209       *BetaWebSearchTool20260209Param       `json:",omitzero,inline"`
	OfWebFetchTool20260209        *BetaWebFetchTool20260209Param        `json:",omitzero,inline"`
	OfWebFetchTool20260309        *BetaWebFetchTool20260309Param        `json:",omitzero,inline"`
	OfWebSearchTool20260318       *BetaWebSearchTool20260318Param       `json:",omitzero,inline"`
	OfWebFetchTool20260318        *BetaWebFetchTool20260318Param        `json:",omitzero,inline"`
	OfAdvisorTool20260301         *BetaAdvisorTool20260301Param         `json:",omitzero,inline"`
	OfToolSearchToolBm25_20251119 *BetaToolSearchToolBm25_20251119Param `json:",omitzero,inline"`
	OfToolSearchToolRegex20251119 *BetaToolSearchToolRegex20251119Param `json:",omitzero,inline"`
	OfMCPToolset                  *BetaMCPToolsetParam                  `json:",omitzero,inline"`
	OfWaitTool20261101            *BetaWaitTool20261101Param            `json:",omitzero,inline"`
	paramUnion
}
