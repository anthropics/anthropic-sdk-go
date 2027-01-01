package anthropic

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/pagination"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/respjson"
	"github.com/anthropics/anthropic-sdk-go/v2/shared/constant"
)

// BetaOrganizationClaudeTagBundleService contains methods and other services that
// help with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaOrganizationClaudeTagBundleService] method instead.
type BetaOrganizationClaudeTagBundleService struct {
	Options      []option.RequestOption
	Plugins      BetaOrganizationClaudeTagBundlePluginService
	Repositories BetaOrganizationClaudeTagBundleRepositoryService
	Credentials  BetaOrganizationClaudeTagBundleCredentialService
	Domains      BetaOrganizationClaudeTagBundleDomainService
	Targets      BetaOrganizationClaudeTagBundleTargetService
}

// NewBetaOrganizationClaudeTagBundleService generates a new service that applies
// the given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewBetaOrganizationClaudeTagBundleService(opts ...option.RequestOption) (r BetaOrganizationClaudeTagBundleService) {
	r = BetaOrganizationClaudeTagBundleService{}
	r.Options = opts
	r.Plugins = NewBetaOrganizationClaudeTagBundlePluginService(opts...)
	r.Repositories = NewBetaOrganizationClaudeTagBundleRepositoryService(opts...)
	r.Credentials = NewBetaOrganizationClaudeTagBundleCredentialService(opts...)
	r.Domains = NewBetaOrganizationClaudeTagBundleDomainService(opts...)
	r.Targets = NewBetaOrganizationClaudeTagBundleTargetService(opts...)
	return
}

// Create a Bundle. The new Bundle grants nothing and is not attached to anything.
// Two Bundles can have the same `display_name`, so sending the request again
// creates a second Bundle. After a timeout or a 5xx error, wait briefly, then list
// the Bundles before you send the request again. The request returns 400 if the
// organization already has 400 or more Bundles.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaBundleLimitExceeded] (HTTP 400)
//   - [ErrorCodeBetaCMEKNotRuledOut] (HTTP 400)
//   - [ErrorCodeBetaCMEKOperationUnsupported] (HTTP 400)
//   - [ErrorCodeBetaAPIKeyScopeMissing] (HTTP 403)
//   - [ErrorCodeBetaClaudeTagWritesNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaComplianceConfigurationRestricted] (HTTP 403)
//   - [ErrorCodeBetaOrganizationLevelScopedAPIKeyRequired] (HTTP 403)
//   - [ErrorCodeBetaRemoteSessionsNotEnabled] (HTTP 403)
func (r *BetaOrganizationClaudeTagBundleService) New(ctx context.Context, params BetaOrganizationClaudeTagBundleNewParams, opts ...option.RequestOption) (res *BetaClaudeTagBundle, err error) {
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
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("anthropic-beta", "experimental-claude-tag-2026-10-21")}, opts...)
	path := "v1/organizations/claude_tag/bundles"
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithConservativeRetries())
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.claude_tag.bundles.create", "/v1/organizations/claude_tag/bundles"), requestconfig.WithSpanCreatedID("anthropic.organization.claude_tag.bundle.id", &res, func(created *BetaClaudeTagBundle) string { return created.ID }))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Get one Bundle. What the Bundle grants is not returned. Get Bundle Plugins, Get
// Bundle Repositories, List Bundle Credentials, and List Bundle Domains return its
// Plugins, repositories, credentials (without any secret), and domains.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaAPIKeyScopeMissing] (HTTP 403)
//   - [ErrorCodeBetaClaudeTagWritesNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaComplianceConfigurationRestricted] (HTTP 403)
//   - [ErrorCodeBetaOrganizationLevelScopedAPIKeyRequired] (HTTP 403)
func (r *BetaOrganizationClaudeTagBundleService) Get(ctx context.Context, bundleID string, query BetaOrganizationClaudeTagBundleGetParams, opts ...option.RequestOption) (res *BetaClaudeTagBundle, err error) {
	opts = slices.Clip(opts)
	if len(query.Betas) > 0 {
		headerValues := make([]string, len(query.Betas))
		for i, v := range query.Betas {
			headerValues[i] = fmt.Sprintf("%v", v)
		}
		opts = append(opts, requestconfig.RequestOptionFunc(func(cfg *requestconfig.RequestConfig) error {
			cfg.Request.Header.Set("anthropic-beta", strings.Join(append(headerValues, cfg.Request.Header.Values("anthropic-beta")...), ","))
			return nil
		}))
	}
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("anthropic-beta", "experimental-claude-tag-2026-10-21")}, opts...)
	if bundleID == "" {
		err = errors.New("missing required bundle_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/claude_tag/bundles/%s", requestconfig.EscapePathSegment(bundleID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.claude_tag.bundles.retrieve", "/v1/organizations/claude_tag/bundles/{bundle_id}"), requestconfig.WithSpanAttribute("anthropic.organization.claude_tag.bundle.id", bundleID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Change a Bundle's name, description, or instructions. The update is partial: a
// field left out is unchanged. To clear `description` or `instructions`, send null
// or an empty string. The later of two updates wins. Sessions that start after the
// change use the new instructions; sessions already running keep the ones they
// started with. Some Bundles are managed in claude.ai, and an update of one
// returns 400.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaBundleAttachmentNotSupported] (HTTP 400)
//   - [ErrorCodeBetaBundleOnCall] (HTTP 400)
//   - [ErrorCodeBetaCMEKNotRuledOut] (HTTP 400)
//   - [ErrorCodeBetaCMEKOperationUnsupported] (HTTP 400)
//   - [ErrorCodeBetaAPIKeyScopeMissing] (HTTP 403)
//   - [ErrorCodeBetaClaudeTagWritesNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaComplianceConfigurationRestricted] (HTTP 403)
//   - [ErrorCodeBetaOrganizationLevelScopedAPIKeyRequired] (HTTP 403)
//   - [ErrorCodeBetaRemoteSessionsNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaSlackChannelSetUpSettingsConflict] (HTTP 409)
func (r *BetaOrganizationClaudeTagBundleService) Update(ctx context.Context, bundleID string, params BetaOrganizationClaudeTagBundleUpdateParams, opts ...option.RequestOption) (res *BetaClaudeTagBundle, err error) {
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
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("anthropic-beta", "experimental-claude-tag-2026-10-21")}, opts...)
	if bundleID == "" {
		err = errors.New("missing required bundle_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/claude_tag/bundles/%s", requestconfig.EscapePathSegment(bundleID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.claude_tag.bundles.update", "/v1/organizations/claude_tag/bundles/{bundle_id}"), requestconfig.WithSpanAttribute("anthropic.organization.claude_tag.bundle.id", bundleID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// List the organization's Bundles, newest first by `created_at`. A Bundle that
// Claude Tag manages for itself is not listed.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaAPIKeyScopeMissing] (HTTP 403)
//   - [ErrorCodeBetaClaudeTagWritesNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaComplianceConfigurationRestricted] (HTTP 403)
//   - [ErrorCodeBetaOrganizationLevelScopedAPIKeyRequired] (HTTP 403)
func (r *BetaOrganizationClaudeTagBundleService) List(ctx context.Context, params BetaOrganizationClaudeTagBundleListParams, opts ...option.RequestOption) (res *pagination.PageCursor[BetaClaudeTagBundle], err error) {
	var raw *http.Response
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
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("anthropic-beta", "experimental-claude-tag-2026-10-21"), option.WithResponseInto(&raw)}, opts...)
	path := "v1/organizations/claude_tag/bundles"
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.claude_tag.bundles.list", "/v1/organizations/claude_tag/bundles", "limit", "page"))
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, params, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// List the organization's Bundles, newest first by `created_at`. A Bundle that
// Claude Tag manages for itself is not listed.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaAPIKeyScopeMissing] (HTTP 403)
//   - [ErrorCodeBetaClaudeTagWritesNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaComplianceConfigurationRestricted] (HTTP 403)
//   - [ErrorCodeBetaOrganizationLevelScopedAPIKeyRequired] (HTTP 403)
func (r *BetaOrganizationClaudeTagBundleService) ListAutoPaging(ctx context.Context, params BetaOrganizationClaudeTagBundleListParams, opts ...option.RequestOption) *pagination.PageCursorAutoPager[BetaClaudeTagBundle] {
	return pagination.NewPageCursorAutoPager(r.List(ctx, params, opts...))
}

// A named set of access that Claude can use in a Slack channel or a Slack
// workspace: connectors, Plugins, repositories, credentials, and domains. You can
// create and edit a Bundle in claude.ai or through this API. You can change its
// connectors or delete the Bundle only in claude.ai.
type BetaClaudeTagBundle struct {
	// The Bundle's identifier. Starts with `capp_`.
	ID string `json:"id" api:"required"`
	// Time the Bundle was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// What the Bundle is for. Null when it has none.
	Description string `json:"description" api:"required"`
	// The Bundle's name. Always set.
	DisplayName string `json:"display_name" api:"required"`
	// Instructions for Claude, added to the instructions of every session that can use
	// the Bundle. Null when it has none.
	Instructions string          `json:"instructions" api:"required"`
	Type         constant.Bundle `json:"type" default:"bundle"`
	// Time of the last change to the Bundle.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		CreatedAt    respjson.Field
		Description  respjson.Field
		DisplayName  respjson.Field
		Instructions respjson.Field
		Type         respjson.Field
		UpdatedAt    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

type BetaOrganizationClaudeTagBundleNewParams struct {
	// The Bundle's name: a single line of up to 200 bytes (UTF-8) that is not blank.
	// Another Bundle can have the same name.
	DisplayName string `json:"display_name" api:"required"`
	// What the Bundle is for, up to 2,000 bytes (UTF-8). Leading and trailing white
	// space is removed. If null or blank, the Bundle has no description.
	Description param.Opt[string] `json:"description,omitzero"`
	// Instructions for Claude, up to 10,000 bytes (UTF-8), added to the instructions
	// of every session that can use the Bundle. If null or empty, the Bundle has no
	// instructions.
	Instructions param.Opt[string] `json:"instructions,omitzero"`
	// This endpoint is in beta: requests must send
	// `experimental-claude-tag-2026-10-21` in this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

type BetaOrganizationClaudeTagBundleGetParams struct {
	// This endpoint is in beta: requests must send
	// `experimental-claude-tag-2026-10-21` in this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

type BetaOrganizationClaudeTagBundleUpdateParams struct {
	// What the Bundle is for, up to 2,000 bytes (UTF-8). Leading and trailing white
	// space is removed. Null or blank clears it.
	Description param.Opt[string] `json:"description,omitzero"`
	// Instructions for Claude, up to 10,000 bytes (UTF-8), added to the instructions
	// of every session that can use the Bundle. Null or an empty string clears them.
	Instructions param.Opt[string] `json:"instructions,omitzero"`
	// The Bundle's name: a single line of up to 200 bytes (UTF-8) that is not blank.
	// Another Bundle can have the same name.
	DisplayName param.Opt[string] `json:"display_name,omitzero"`
	// This endpoint is in beta: requests must send
	// `experimental-claude-tag-2026-10-21` in this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

type BetaOrganizationClaudeTagBundleListParams struct {
	// Number of items to return per page, between 1 and 100. Defaults to 20.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Opaque cursor from a previous response's `next_page`.
	Page param.Opt[string] `query:"page,omitzero" json:"-"`
	// This endpoint is in beta: requests must send
	// `experimental-claude-tag-2026-10-21` in this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}
