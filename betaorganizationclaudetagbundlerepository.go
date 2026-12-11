package anthropic

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/apijson"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/respjson"
	"github.com/anthropics/anthropic-sdk-go/v2/shared/constant"
)

// BetaOrganizationClaudeTagBundleRepositoryService contains methods and other
// services that help with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaOrganizationClaudeTagBundleRepositoryService] method instead.
type BetaOrganizationClaudeTagBundleRepositoryService struct {
	Options []option.RequestOption
}

// NewBetaOrganizationClaudeTagBundleRepositoryService generates a new service that
// applies the given options to each request. These options are applied after the
// parent client's options (if there is one), and before any request-specific
// options.
func NewBetaOrganizationClaudeTagBundleRepositoryService(opts ...option.RequestOption) (r BetaOrganizationClaudeTagBundleRepositoryService) {
	r = BetaOrganizationClaudeTagBundleRepositoryService{}
	r.Options = opts
	return
}

// Get the GitHub repositories a Bundle grants Claude write access or read-only
// access to, by their current names. Access to a personal account's repositories
// and access that Claude's GitHub App cannot use now are not returned.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaAPIKeyScopeMissing] (HTTP 403)
//   - [ErrorCodeBetaClaudeTagWritesNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaComplianceConfigurationRestricted] (HTTP 403)
//   - [ErrorCodeBetaOrganizationLevelScopedAPIKeyRequired] (HTTP 403)
func (r *BetaOrganizationClaudeTagBundleRepositoryService) Get(ctx context.Context, bundleID string, query BetaOrganizationClaudeTagBundleRepositoryGetParams, opts ...option.RequestOption) (res *BetaClaudeTagBundleRepositories, err error) {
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
	path := fmt.Sprintf("v1/organizations/claude_tag/bundles/%s/repositories", requestconfig.EscapePathSegment(bundleID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.claude_tag.bundles.repositories.retrieve", "/v1/organizations/claude_tag/bundles/{bundle_id}/repositories"), requestconfig.WithSpanAttribute("anthropic.organization.claude_tag.bundle.id", bundleID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Replace the GitHub repositories a Bundle grants Claude write access or read-only
// access to. A list left out is unchanged, and null or an empty list clears it. To
// move a repository from one list to the other, send both lists. An entry the list
// does not hold must be available to the organization. Access that a read does not
// return is left as it is, except that adding `owner/*` removes access to a
// repository that Claude's GitHub App no longer reaches in that GitHub
// organization. The later of two updates wins. Some Bundles are managed in
// claude.ai, and an update of one returns 400.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaBundleAttachmentNotSupported] (HTTP 400)
//   - [ErrorCodeBetaBundleOnCall] (HTTP 400)
//   - [ErrorCodeBetaCMEKNotRuledOut] (HTTP 400)
//   - [ErrorCodeBetaCMEKOperationUnsupported] (HTTP 400)
//   - [ErrorCodeBetaRepositoryLimitExceeded] (HTTP 400)
//   - [ErrorCodeBetaRepositoryNotAvailable] (HTTP 400)
//   - [ErrorCodeBetaRepositoryReadOnly] (HTTP 400)
//   - [ErrorCodeBetaRepositoryRenamed] (HTTP 400)
//   - [ErrorCodeBetaRepositoryWritable] (HTTP 400)
//   - [ErrorCodeBetaAPIKeyScopeMissing] (HTTP 403)
//   - [ErrorCodeBetaClaudeTagWritesNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaComplianceConfigurationRestricted] (HTTP 403)
//   - [ErrorCodeBetaOrganizationLevelScopedAPIKeyRequired] (HTTP 403)
//   - [ErrorCodeBetaRemoteSessionsNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaSlackChannelSetUpSettingsConflict] (HTTP 409)
func (r *BetaOrganizationClaudeTagBundleRepositoryService) Update(ctx context.Context, bundleID string, params BetaOrganizationClaudeTagBundleRepositoryUpdateParams, opts ...option.RequestOption) (res *BetaClaudeTagBundleRepositories, err error) {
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
	path := fmt.Sprintf("v1/organizations/claude_tag/bundles/%s/repositories", requestconfig.EscapePathSegment(bundleID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.claude_tag.bundles.repositories.update", "/v1/organizations/claude_tag/bundles/{bundle_id}/repositories"), requestconfig.WithSpanAttribute("anthropic.organization.claude_tag.bundle.id", bundleID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// The GitHub repositories a Bundle grants Claude write access or read-only access
// to.
type BetaClaudeTagBundleRepositories struct {
	// The Bundle's identifier, starting with `capp_`.
	BundleID string `json:"bundle_id" api:"required"`
	// The repositories with read-only access, spelled and sorted like `repositories`.
	// A repository with write access is only in `repositories`.
	ReadOnlyRepositories []string `json:"read_only_repositories" api:"required"`
	// The repositories with write access. Entries of the form `owner/repo`, or
	// `owner/*` for every repository Claude's GitHub App reaches in that GitHub
	// organization, with `host/` in front on a GitHub Enterprise host. Each is spelled
	// as GitHub spells it now, and the list is sorted by code point after lowercasing.
	Repositories []string                    `json:"repositories" api:"required"`
	Type         constant.BundleRepositories `json:"type" default:"bundle_repositories"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BundleID             respjson.Field
		ReadOnlyRepositories respjson.Field
		Repositories         respjson.Field
		Type                 respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaClaudeTagBundleRepositories) RawJSON() string { return r.JSON.raw }
func (r *BetaClaudeTagBundleRepositories) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaOrganizationClaudeTagBundleRepositoryGetParams struct {
	// This endpoint is in beta: requests must send
	// `experimental-claude-tag-2026-10-21` in this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

type BetaOrganizationClaudeTagBundleRepositoryUpdateParams struct {
	// The whole list of repositories with read-only access. Each entry the update adds
	// has the form `owner/repo`. Order and letter case are ignored. At most 1,000
	// distinct entries when the update adds one. Null or an empty list clears it.
	ReadOnlyRepositories []string `json:"read_only_repositories,omitzero"`
	// The whole list, in the forms a read returns. Order and letter case are ignored.
	// At most 1,000 distinct entries when the update adds one. Null or an empty list
	// clears it.
	Repositories []string `json:"repositories,omitzero"`
	// This endpoint is in beta: requests must send
	// `experimental-claude-tag-2026-10-21` in this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

func (r BetaOrganizationClaudeTagBundleRepositoryUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow BetaOrganizationClaudeTagBundleRepositoryUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BetaOrganizationClaudeTagBundleRepositoryUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
