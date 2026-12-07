package anthropic

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/apijson"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/apiquery"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/pagination"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/respjson"
	"github.com/anthropics/anthropic-sdk-go/v2/shared/constant"
)

// BetaUserProfileEligibilityListService contains methods and other services that
// help with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaUserProfileEligibilityListService] method instead.
type BetaUserProfileEligibilityListService struct {
	Options []option.RequestOption
}

// NewBetaUserProfileEligibilityListService generates a new service that applies
// the given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewBetaUserProfileEligibilityListService(opts ...option.RequestOption) (r BetaUserProfileEligibilityListService) {
	r = BetaUserProfileEligibilityListService{}
	r.Options = opts
	return
}

// Read one version of an eligibility list. Only platforms that Anthropic has
// approved for this can call it.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaEligibilityListNotFound] (HTTP 404)
//   - [ErrorCodeBetaAuthorizationCheckUnavailable] (HTTP 503)
func (r *BetaUserProfileEligibilityListService) Get(ctx context.Context, eligibilityListID string, query BetaUserProfileEligibilityListGetParams, opts ...option.RequestOption) (res *BetaEligibilityList, err error) {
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
	if !param.IsOmitted(query.WorkspaceID) {
		opts = append(opts, option.WithHeader("anthropic-workspace-id", fmt.Sprintf("%v", query.WorkspaceID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("anthropic-beta", "platform-efs-attestation-2026-11-05")}, opts...)
	if eligibilityListID == "" {
		err = errors.New("missing required eligibility_list_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/user_profiles/eligibility_lists/%s", requestconfig.EscapePathSegment(eligibilityListID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.user_profiles.eligibility_lists.retrieve", "/v1/user_profiles/eligibility_lists/{eligibility_list_id}"), requestconfig.WithSpanAttribute("anthropic.user_profile.eligibility_list.id", eligibilityListID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List the versions of the eligibility list that `policy` names, newest first. To
// learn whether the newest version has changed from the one you hold, send
// `limit=1` and compare the `id`. Only platforms that Anthropic has approved for
// this can call it.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaAuthorizationCheckUnavailable] (HTTP 503)
func (r *BetaUserProfileEligibilityListService) List(ctx context.Context, params BetaUserProfileEligibilityListListParams, opts ...option.RequestOption) (res *pagination.PageCursor[BetaEligibilityList], err error) {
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
	if !param.IsOmitted(params.WorkspaceID) {
		opts = append(opts, option.WithHeader("anthropic-workspace-id", fmt.Sprintf("%v", params.WorkspaceID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("anthropic-beta", "platform-efs-attestation-2026-11-05"), option.WithResponseInto(&raw)}, opts...)
	path := "v1/user_profiles/eligibility_lists"
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.user_profiles.eligibility_lists.list", "/v1/user_profiles/eligibility_lists", "limit", "page", "policy"))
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

// List the versions of the eligibility list that `policy` names, newest first. To
// learn whether the newest version has changed from the one you hold, send
// `limit=1` and compare the `id`. Only platforms that Anthropic has approved for
// this can call it.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaAuthorizationCheckUnavailable] (HTTP 503)
func (r *BetaUserProfileEligibilityListService) ListAutoPaging(ctx context.Context, params BetaUserProfileEligibilityListListParams, opts ...option.RequestOption) *pagination.PageCursorAutoPager[BetaEligibilityList] {
	return pagination.NewPageCursorAutoPager(r.List(ctx, params, opts...))
}

// Download the file of one version of an eligibility list. Compare the copy's
// length and SHA-256 with the version's `file.size_bytes` and `file.sha256`, and
// download again if either differs. Only platforms that Anthropic has approved for
// this can call it.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaEligibilityListFileRetired] (HTTP 404)
//   - [ErrorCodeBetaEligibilityListNotFound] (HTTP 404)
//   - [ErrorCodeBetaAuthorizationCheckUnavailable] (HTTP 503)
func (r *BetaUserProfileEligibilityListService) Download(ctx context.Context, eligibilityListID string, query BetaUserProfileEligibilityListDownloadParams, opts ...option.RequestOption) (res *http.Response, err error) {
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
	if !param.IsOmitted(query.WorkspaceID) {
		opts = append(opts, option.WithHeader("anthropic-workspace-id", fmt.Sprintf("%v", query.WorkspaceID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("anthropic-beta", "platform-efs-attestation-2026-11-05"), option.WithHeader("Accept", "application/binary")}, opts...)
	if eligibilityListID == "" {
		err = errors.New("missing required eligibility_list_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/user_profiles/eligibility_lists/%s/content", requestconfig.EscapePathSegment(eligibilityListID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.user_profiles.eligibility_lists.download", "/v1/user_profiles/eligibility_lists/{eligibility_list_id}/content"), requestconfig.WithSpanAttribute("anthropic.user_profile.eligibility_list.id", eligibilityListID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// One version of an eligibility list: the organizations that Anthropic has
// determined meet the definition in one of its policies. Each version is complete,
// is one file, and never changes.
type BetaEligibilityList struct {
	// Unique identifier for this version, prefixed `elst_`. Each version of a list has
	// a new one.
	ID string `json:"id" api:"required"`
	// When Anthropic published this version, in RFC 3339 format.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The length and hash of this version's file, for checking a downloaded copy.
	File BetaEligibilityListFile `json:"file" api:"required"`
	// The policy attestation key that names this version's list.
	Policy string `json:"policy" api:"required"`
	// Object type. Always `eligibility_list`.
	Type constant.EligibilityList `json:"type" default:"eligibility_list"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		File        respjson.Field
		Policy      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaEligibilityList) RawJSON() string { return r.JSON.raw }
func (r *BetaEligibilityList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The length and hash of a version's file: of the file itself, not of a compressed
// transfer.
type BetaEligibilityListFile struct {
	// The SHA-256 of the file's bytes, as 64 lowercase hexadecimal characters.
	Sha256 string `json:"sha256" api:"required"`
	// The file's length in bytes.
	SizeBytes int64 `json:"size_bytes" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Sha256      respjson.Field
		SizeBytes   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaEligibilityListFile) RawJSON() string { return r.JSON.raw }
func (r *BetaEligibilityListFile) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaUserProfileEligibilityListGetParams struct {
	// Optional header to select the Workspace for this request. The value is a
	// Workspace ID (for example, `wrkspc_011CZkZaBF1tNoB5wlCeusgy`).
	//
	// Only needed for credentials that can act on more than one Workspace. A
	// credential that belongs to a specific Workspace may omit it; if sent, it must
	// match that Workspace.
	WorkspaceID param.Opt[string] `header:"anthropic-workspace-id,omitzero" json:"-"`
	// This endpoint is in beta: requests must send
	// `platform-efs-attestation-2026-11-05` in this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

type BetaUserProfileEligibilityListListParams struct {
	// The policy attestation key that names the list. A value that names no list
	// returns no versions.
	Policy string `query:"policy" api:"required" json:"-"`
	// The maximum number of versions to return, from 1 to 1000. Defaults to 20.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// The cursor for the page to return, taken from `next_page` in a previous
	// response.
	//
	// Leave it out to get the first page.
	Page param.Opt[string] `query:"page,omitzero" json:"-"`
	// Optional header to select the Workspace for this request. The value is a
	// Workspace ID (for example, `wrkspc_011CZkZaBF1tNoB5wlCeusgy`).
	//
	// Only needed for credentials that can act on more than one Workspace. A
	// credential that belongs to a specific Workspace may omit it; if sent, it must
	// match that Workspace.
	WorkspaceID param.Opt[string] `header:"anthropic-workspace-id,omitzero" json:"-"`
	// This endpoint is in beta: requests must send
	// `platform-efs-attestation-2026-11-05` in this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BetaUserProfileEligibilityListListParams]'s query
// parameters as `url.Values`.
func (r BetaUserProfileEligibilityListListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type BetaUserProfileEligibilityListDownloadParams struct {
	// Optional header to select the Workspace for this request. The value is a
	// Workspace ID (for example, `wrkspc_011CZkZaBF1tNoB5wlCeusgy`).
	//
	// Only needed for credentials that can act on more than one Workspace. A
	// credential that belongs to a specific Workspace may omit it; if sent, it must
	// match that Workspace.
	WorkspaceID param.Opt[string] `header:"anthropic-workspace-id,omitzero" json:"-"`
	// This endpoint is in beta: requests must send
	// `platform-efs-attestation-2026-11-05` in this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}
