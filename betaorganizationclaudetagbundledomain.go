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

// BetaOrganizationClaudeTagBundleDomainService contains methods and other services
// that help with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaOrganizationClaudeTagBundleDomainService] method instead.
type BetaOrganizationClaudeTagBundleDomainService struct {
	Options []option.RequestOption
}

// NewBetaOrganizationClaudeTagBundleDomainService generates a new service that
// applies the given options to each request. These options are applied after the
// parent client's options (if there is one), and before any request-specific
// options.
func NewBetaOrganizationClaudeTagBundleDomainService(opts ...option.RequestOption) (r BetaOrganizationClaudeTagBundleDomainService) {
	r = BetaOrganizationClaudeTagBundleDomainService{}
	r.Options = opts
	return
}

// Allow or block requests in the sessions that can use a Bundle. In an
// Anthropic-hosted environment, this does not apply to Claude's fetch tool or to
// API requests and Git operations on GitHub. A Bundle attached closer to the
// channel can override a block. Allowing a named host covers only `GET`, `HEAD`,
// and `OPTIONS` by default and stops other methods that only the environment
// allowed. The request can be sent again after a timeout or a 5xx: it returns 409
// if the Bundle Domain was stored.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaBundleAttachmentNotSupported] (HTTP 400)
//   - [ErrorCodeBetaBundleOnCall] (HTTP 400)
//   - [ErrorCodeBetaCMEKNotRuledOut] (HTTP 400)
//   - [ErrorCodeBetaCMEKOperationUnsupported] (HTTP 400)
//   - [ErrorCodeBetaCredentialHostRestricted] (HTTP 400)
//   - [ErrorCodeBetaDomainLimitExceeded] (HTTP 400)
//   - [ErrorCodeBetaAPIKeyScopeMissing] (HTTP 403)
//   - [ErrorCodeBetaClaudeTagWritesNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaComplianceConfigurationRestricted] (HTTP 403)
//   - [ErrorCodeBetaOrganizationLevelScopedAPIKeyRequired] (HTTP 403)
//   - [ErrorCodeBetaRemoteSessionsNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaDomainAlreadyExists] (HTTP 409)
func (r *BetaOrganizationClaudeTagBundleDomainService) New(ctx context.Context, bundleID string, params BetaOrganizationClaudeTagBundleDomainNewParams, opts ...option.RequestOption) (res *BetaClaudeTagBundleDomain, err error) {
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
	path := fmt.Sprintf("v1/organizations/claude_tag/bundles/%s/domains", requestconfig.EscapePathSegment(bundleID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.claude_tag.bundles.domains.create", "/v1/organizations/claude_tag/bundles/{bundle_id}/domains"), requestconfig.WithSpanAttribute("anthropic.organization.claude_tag.bundle.id", bundleID), requestconfig.WithSpanCreatedID("anthropic.organization.claude_tag.bundle.domain.id", &res, func(created *BetaClaudeTagBundleDomain) string { return created.ID }))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Get one Bundle Domain.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaAPIKeyScopeMissing] (HTTP 403)
//   - [ErrorCodeBetaClaudeTagWritesNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaComplianceConfigurationRestricted] (HTTP 403)
//   - [ErrorCodeBetaOrganizationLevelScopedAPIKeyRequired] (HTTP 403)
func (r *BetaOrganizationClaudeTagBundleDomainService) Get(ctx context.Context, domainID string, params BetaOrganizationClaudeTagBundleDomainGetParams, opts ...option.RequestOption) (res *BetaClaudeTagBundleDomain, err error) {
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
	if params.BundleID == "" {
		err = errors.New("missing required bundle_id parameter")
		return nil, err
	}
	if domainID == "" {
		err = errors.New("missing required domain_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/claude_tag/bundles/%s/domains/%s", requestconfig.EscapePathSegment(params.BundleID), requestconfig.EscapePathSegment(domainID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.claude_tag.bundles.domains.retrieve", "/v1/organizations/claude_tag/bundles/{bundle_id}/domains/{domain_id}"), requestconfig.WithSpanAttribute("anthropic.organization.claude_tag.bundle.id", params.BundleID), requestconfig.WithSpanAttribute("anthropic.organization.claude_tag.bundle.domain.id", domainID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Change a Bundle Domain. It keeps its identifier. A field left out is unchanged,
// also inside `match`. A change of `action` must also send `ports`, `methods`, and
// `path_patterns`.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaBundleAttachmentNotSupported] (HTTP 400)
//   - [ErrorCodeBetaBundleOnCall] (HTTP 400)
//   - [ErrorCodeBetaCMEKNotRuledOut] (HTTP 400)
//   - [ErrorCodeBetaCMEKOperationUnsupported] (HTTP 400)
//   - [ErrorCodeBetaCredentialHostRestricted] (HTTP 400)
//   - [ErrorCodeBetaDomainLimitExceeded] (HTTP 400)
//   - [ErrorCodeBetaDomainReadOnly] (HTTP 400)
//   - [ErrorCodeBetaAPIKeyScopeMissing] (HTTP 403)
//   - [ErrorCodeBetaClaudeTagWritesNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaComplianceConfigurationRestricted] (HTTP 403)
//   - [ErrorCodeBetaOrganizationLevelScopedAPIKeyRequired] (HTTP 403)
//   - [ErrorCodeBetaRemoteSessionsNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaDomainAlreadyExists] (HTTP 409)
//   - [ErrorCodeBetaSlackChannelSetUpSettingsConflict] (HTTP 409)
func (r *BetaOrganizationClaudeTagBundleDomainService) Update(ctx context.Context, domainID string, params BetaOrganizationClaudeTagBundleDomainUpdateParams, opts ...option.RequestOption) (res *BetaClaudeTagBundleDomain, err error) {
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
	if params.BundleID == "" {
		err = errors.New("missing required bundle_id parameter")
		return nil, err
	}
	if domainID == "" {
		err = errors.New("missing required domain_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/claude_tag/bundles/%s/domains/%s", requestconfig.EscapePathSegment(params.BundleID), requestconfig.EscapePathSegment(domainID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.claude_tag.bundles.domains.update", "/v1/organizations/claude_tag/bundles/{bundle_id}/domains/{domain_id}"), requestconfig.WithSpanAttribute("anthropic.organization.claude_tag.bundle.id", params.BundleID), requestconfig.WithSpanAttribute("anthropic.organization.claude_tag.bundle.domain.id", domainID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// List the hosts that a Bundle allows or blocks, newest first by `created_at`.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaAPIKeyScopeMissing] (HTTP 403)
//   - [ErrorCodeBetaClaudeTagWritesNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaComplianceConfigurationRestricted] (HTTP 403)
//   - [ErrorCodeBetaOrganizationLevelScopedAPIKeyRequired] (HTTP 403)
func (r *BetaOrganizationClaudeTagBundleDomainService) List(ctx context.Context, bundleID string, params BetaOrganizationClaudeTagBundleDomainListParams, opts ...option.RequestOption) (res *pagination.PageCursor[BetaClaudeTagBundleDomain], err error) {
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
	if bundleID == "" {
		err = errors.New("missing required bundle_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/claude_tag/bundles/%s/domains", requestconfig.EscapePathSegment(bundleID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.claude_tag.bundles.domains.list", "/v1/organizations/claude_tag/bundles/{bundle_id}/domains", "limit", "page"), requestconfig.WithSpanAttribute("anthropic.organization.claude_tag.bundle.id", bundleID))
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

// List the hosts that a Bundle allows or blocks, newest first by `created_at`.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaAPIKeyScopeMissing] (HTTP 403)
//   - [ErrorCodeBetaClaudeTagWritesNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaComplianceConfigurationRestricted] (HTTP 403)
//   - [ErrorCodeBetaOrganizationLevelScopedAPIKeyRequired] (HTTP 403)
func (r *BetaOrganizationClaudeTagBundleDomainService) ListAutoPaging(ctx context.Context, bundleID string, params BetaOrganizationClaudeTagBundleDomainListParams, opts ...option.RequestOption) *pagination.PageCursorAutoPager[BetaClaudeTagBundleDomain] {
	return pagination.NewPageCursorAutoPager(r.List(ctx, bundleID, params, opts...))
}

// Delete a Bundle Domain. Requests that it allowed or blocked are then decided by
// what else covers them.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaBundleAttachmentNotSupported] (HTTP 400)
//   - [ErrorCodeBetaBundleOnCall] (HTTP 400)
//   - [ErrorCodeBetaDomainReadOnly] (HTTP 400)
//   - [ErrorCodeBetaAPIKeyScopeMissing] (HTTP 403)
//   - [ErrorCodeBetaClaudeTagWritesNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaComplianceConfigurationRestricted] (HTTP 403)
//   - [ErrorCodeBetaOrganizationLevelScopedAPIKeyRequired] (HTTP 403)
//   - [ErrorCodeBetaSlackChannelSetUpSettingsConflict] (HTTP 409)
func (r *BetaOrganizationClaudeTagBundleDomainService) Delete(ctx context.Context, domainID string, params BetaOrganizationClaudeTagBundleDomainDeleteParams, opts ...option.RequestOption) (res *BetaClaudeTagDeletedBundleDomain, err error) {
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
	if params.BundleID == "" {
		err = errors.New("missing required bundle_id parameter")
		return nil, err
	}
	if domainID == "" {
		err = errors.New("missing required domain_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/claude_tag/bundles/%s/domains/%s", requestconfig.EscapePathSegment(params.BundleID), requestconfig.EscapePathSegment(domainID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.claude_tag.bundles.domains.delete", "/v1/organizations/claude_tag/bundles/{bundle_id}/domains/{domain_id}"), requestconfig.WithSpanAttribute("anthropic.organization.claude_tag.bundle.id", params.BundleID), requestconfig.WithSpanAttribute("anthropic.organization.claude_tag.bundle.domain.id", domainID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// A network rule of a Bundle. It allows or blocks requests in the sessions that
// can use the Bundle.
type BetaClaudeTagBundleDomain struct {
	// The Bundle Domain's identifier. Starts with `apr_`.
	ID string `json:"id" api:"required"`
	// What happens to those requests.
	Action BetaClaudeTagBundleDomainActionUnion `json:"action" api:"required"`
	// The Bundle's identifier. Starts with `capp_`.
	BundleID string `json:"bundle_id" api:"required"`
	// Time the Bundle Domain was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The requests it covers.
	Match BetaClaudeTagBundleDomainMatch `json:"match" api:"required"`
	// True when this API cannot update or delete the Bundle Domain.
	ReadOnly bool                  `json:"read_only" api:"required"`
	Type     constant.BundleDomain `json:"type" default:"bundle_domain"`
	// Time of the last change to the Bundle Domain.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Action      respjson.Field
		BundleID    respjson.Field
		CreatedAt   respjson.Field
		Match       respjson.Field
		ReadOnly    respjson.Field
		Type        respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// What happens to the requests. More types can be added.
//
// BetaClaudeTagBundleDomainActionUnion contains all possible properties and values
// from [BetaClaudeTagBundleDomainAllow], [BetaClaudeTagBundleDomainBlock].
//
// Use the [BetaClaudeTagBundleDomainActionUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaClaudeTagBundleDomainActionUnion struct {
	// Any of "allow", "block".
	Type string `json:"type"`
	JSON struct {
		Type respjson.Field
		raw  string
	} `json:"-"`
}

// What happens to the requests. More types can be added.
//
// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaClaudeTagBundleDomainActionUnionParam struct {
	OfAllow    *BetaClaudeTagBundleDomainAllowParam `json:",omitzero,inline" variant:"allow"`
	OfBlock    *BetaClaudeTagBundleDomainBlockParam `json:",omitzero,inline" variant:"block"`
	paramUnion `discriminator:"type"`
}

// Let the requests through.
type BetaClaudeTagBundleDomainAllow struct {
	Type constant.Allow `json:"type" default:"allow"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

func NewBetaClaudeTagBundleDomainAllowParam() BetaClaudeTagBundleDomainAllowParam {
	return BetaClaudeTagBundleDomainAllowParam{
		Type: "allow",
	}
}

// Let the requests through.
//
// This struct has a constant value, construct it with
// [NewBetaClaudeTagBundleDomainAllowParam].
type BetaClaudeTagBundleDomainAllowParam struct {
	Type constant.Allow `json:"type" default:"allow"`
	paramObj
}

// Refuse the requests.
type BetaClaudeTagBundleDomainBlock struct {
	Type constant.Block `json:"type" default:"block"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

func NewBetaClaudeTagBundleDomainBlockParam() BetaClaudeTagBundleDomainBlockParam {
	return BetaClaudeTagBundleDomainBlockParam{
		Type: "block",
	}
}

// Refuse the requests.
//
// This struct has a constant value, construct it with
// [NewBetaClaudeTagBundleDomainBlockParam].
type BetaClaudeTagBundleDomainBlockParam struct {
	Type constant.Block `json:"type" default:"block"`
	paramObj
}

// The requests that a Bundle Domain covers: those that fit every field.
type BetaClaudeTagBundleDomainMatch struct {
	// A CEL expression that the requests also fit. Null when there is none. This API
	// cannot set it.
	Condition string `json:"condition" api:"required"`
	// The hosts. An entry is a hostname, or `*.` followed by a domain, which covers
	// the hosts under that domain and not the domain itself. `["*"]` covers every
	// host. Never empty.
	Hosts []string `json:"hosts" api:"required"`
	// The HTTP methods. Null for every method.
	Methods []BetaClaudeTagBundleDomainMethod `json:"methods" api:"required"`
	// RE2 regular expressions for the paths. Null for every path.
	PathPatterns []string `json:"path_patterns" api:"required"`
	// The ports. Null for every port.
	Ports []int64 `json:"ports" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Condition    respjson.Field
		Hosts        respjson.Field
		Methods      respjson.Field
		PathPatterns respjson.Field
		Ports        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// The requests to cover.
//
// The property Hosts is required.
type BetaClaudeTagBundleDomainMatchParam struct {
	// The hosts. An entry is a hostname, or `*.` followed by a domain. `*.example.com`
	// does not cover `example.com` itself. To allow every host, send `["*"]`. You
	// cannot use `*` in a block or with other hosts.
	Hosts []string `json:"hosts,omitzero" api:"required"`
	// The HTTP methods. Null covers every method, including `POST` and `DELETE`.
	// Defaults to `GET`, `HEAD`, and `OPTIONS` for an allow and to every method for a
	// block.
	Methods []BetaClaudeTagBundleDomainMethod `json:"methods,omitzero"`
	// RE2 regular expressions for the paths. A pattern can match anywhere in the path.
	// Null, the default, covers every path.
	PathPatterns []string `json:"path_patterns,omitzero"`
	// The port numbers. Defaults to `[443]` for an allow, and to null, which covers
	// every port, for a block. It cannot be null for an allow.
	Ports []int64 `json:"ports,omitzero"`
	paramObj
}

// The requests to cover. A field left out is unchanged.
type BetaClaudeTagBundleDomainMatchUpdateParam struct {
	// The HTTP methods, as the whole list. Null covers every method, including `POST`
	// and `DELETE`.
	Methods []BetaClaudeTagBundleDomainMethod `json:"methods,omitzero"`
	// RE2 regular expressions for the paths, as the whole list. A pattern can match
	// anywhere in the path. Null covers every path.
	PathPatterns []string `json:"path_patterns,omitzero"`
	// The port numbers, as the whole list. Null covers every port. It cannot be null
	// for an allow.
	Ports []int64 `json:"ports,omitzero"`
	// The hosts, as the whole list. An entry is a hostname, or `*.` followed by a
	// domain. `*.example.com` does not cover `example.com` itself. To allow every
	// host, send `["*"]`. You cannot use `*` in a block or with other hosts.
	Hosts []string `json:"hosts,omitzero"`
	paramObj
}

// An HTTP method.
type BetaClaudeTagBundleDomainMethod string

const (
	BetaClaudeTagBundleDomainMethodGet     BetaClaudeTagBundleDomainMethod = "GET"
	BetaClaudeTagBundleDomainMethodHead    BetaClaudeTagBundleDomainMethod = "HEAD"
	BetaClaudeTagBundleDomainMethodPost    BetaClaudeTagBundleDomainMethod = "POST"
	BetaClaudeTagBundleDomainMethodPut     BetaClaudeTagBundleDomainMethod = "PUT"
	BetaClaudeTagBundleDomainMethodPatch   BetaClaudeTagBundleDomainMethod = "PATCH"
	BetaClaudeTagBundleDomainMethodDelete  BetaClaudeTagBundleDomainMethod = "DELETE"
	BetaClaudeTagBundleDomainMethodOptions BetaClaudeTagBundleDomainMethod = "OPTIONS"
)

// Confirms that a Bundle Domain was deleted.
type BetaClaudeTagDeletedBundleDomain struct {
	// The identifier the Bundle Domain had.
	BundleDomainID string                       `json:"bundle_domain_id" api:"required"`
	Type           constant.BundleDomainDeleted `json:"type" default:"bundle_domain_deleted"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BundleDomainID respjson.Field
		Type           respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

type BetaOrganizationClaudeTagBundleDomainNewParams struct {
	// What happens to those requests.
	Action BetaClaudeTagBundleDomainActionUnionParam `json:"action,omitzero" api:"required"`
	// The requests to cover.
	Match BetaClaudeTagBundleDomainMatchParam `json:"match,omitzero" api:"required"`
	// This endpoint is in beta: requests must send
	// `experimental-claude-tag-2026-10-21` in this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

type BetaOrganizationClaudeTagBundleDomainGetParams struct {
	// The Bundle's identifier, starting with `capp_`.
	BundleID string `path:"bundle_id" api:"required" json:"-"`
	// This endpoint is in beta: requests must send
	// `experimental-claude-tag-2026-10-21` in this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

type BetaOrganizationClaudeTagBundleDomainUpdateParams struct {
	// The Bundle's identifier, starting with `capp_`.
	BundleID string `path:"bundle_id" api:"required" json:"-"`
	// What happens to those requests.
	Action BetaClaudeTagBundleDomainActionUnionParam `json:"action,omitzero"`
	// The requests to cover.
	Match BetaClaudeTagBundleDomainMatchUpdateParam `json:"match,omitzero"`
	// This endpoint is in beta: requests must send
	// `experimental-claude-tag-2026-10-21` in this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

type BetaOrganizationClaudeTagBundleDomainListParams struct {
	// Number of items to return per page, between 1 and 100. Defaults to 20.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Opaque cursor from a previous response's `next_page`.
	Page param.Opt[string] `query:"page,omitzero" json:"-"`
	// This endpoint is in beta: requests must send
	// `experimental-claude-tag-2026-10-21` in this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

type BetaOrganizationClaudeTagBundleDomainDeleteParams struct {
	// The Bundle's identifier, starting with `capp_`.
	BundleID string `path:"bundle_id" api:"required" json:"-"`
	// This endpoint is in beta: requests must send
	// `experimental-claude-tag-2026-10-21` in this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}
