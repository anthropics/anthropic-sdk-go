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

// BetaOrganizationAppProjectTagKeyValueService contains methods and other services
// that help with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaOrganizationAppProjectTagKeyValueService] method instead.
type BetaOrganizationAppProjectTagKeyValueService struct {
	Options []option.RequestOption
}

// NewBetaOrganizationAppProjectTagKeyValueService generates a new service that
// applies the given options to each request. These options are applied after the
// parent client's options (if there is one), and before any request-specific
// options.
func NewBetaOrganizationAppProjectTagKeyValueService(opts ...option.RequestOption) (r BetaOrganizationAppProjectTagKeyValueService) {
	r = BetaOrganizationAppProjectTagKeyValueService{}
	r.Options = opts
	return
}

// Add a value to a tag key's list. A value that's already on the list is returned
// unchanged. If it's archived, it stays archived, so check `archived_at` in the
// response.
//
// If the key's `allow_any_value` is `true`, the request returns a `400` with error
// code `tag_key_not_list`. If the key is archived, it returns a `400` with error
// code `tag_key_archived`.
//
// **Accepted credentials:** an organization-level Admin API key with the
// `write:project_tags` scope.
//
// Every request must include the beta header
// `anthropic-beta: ce-project-tags-2026-10-09`. The SDKs and the `ant` CLI send it
// for you. A request without it, or from an organization that doesn't have access
// to project tags, returns `404`. The Admin API for project tags is in beta for
// eligible Claude Enterprise organizations. See
// [Before you begin](/docs/en/manage-claude/project-tags#before-you-begin).
//
// A write that returns `503` may have applied. Retrying it is safe.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaInvalidTagValue] (HTTP 400)
//   - [ErrorCodeBetaTagKeyArchived] (HTTP 400)
//   - [ErrorCodeBetaTagKeyNotList] (HTTP 400)
//   - [ErrorCodeBetaTooManyListedTagValues] (HTTP 400)
//   - [ErrorCodeSandboxEgressRestricted] (HTTP 403)
func (r *BetaOrganizationAppProjectTagKeyValueService) New(ctx context.Context, projectTagKeyID string, params BetaOrganizationAppProjectTagKeyValueNewParams, opts ...option.RequestOption) (res *BetaProjectTagValue, err error) {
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
	opts = append([]option.RequestOption{option.WithHeader("anthropic-beta", "ce-project-tags-2026-10-09")}, opts...)
	if projectTagKeyID == "" {
		err = errors.New("missing required project_tag_key_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/apps/project_tag_keys/%s/values", requestconfig.EscapePathSegment(projectTagKeyID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.apps.project_tag_keys.values.create", "/v1/organizations/apps/project_tag_keys/{project_tag_key_id}/values"), requestconfig.WithSpanAttribute("anthropic.organization.app.project_tag_key.id", projectTagKeyID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// List the values on a tag key's list, ordered by their lower-case form.
//
// If the key's `allow_any_value` is `true`, the request returns a `400` with error
// code `tag_key_not_list`, even if the key still has a list from before it was
// switched to allow any value.
//
// **Accepted credentials:** an organization-level Admin API key with the
// `read:project_tags` scope.
//
// Every request must include the beta header
// `anthropic-beta: ce-project-tags-2026-10-09`. The SDKs and the `ant` CLI send it
// for you. A request without it, or from an organization that doesn't have access
// to project tags, returns `404`. The Admin API for project tags is in beta for
// eligible Claude Enterprise organizations. See
// [Before you begin](/docs/en/manage-claude/project-tags#before-you-begin).
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaTagKeyNotList] (HTTP 400)
//   - [ErrorCodeSandboxEgressRestricted] (HTTP 403)
func (r *BetaOrganizationAppProjectTagKeyValueService) List(ctx context.Context, projectTagKeyID string, params BetaOrganizationAppProjectTagKeyValueListParams, opts ...option.RequestOption) (res *pagination.PageCursor[BetaProjectTagValue], err error) {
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
	opts = append([]option.RequestOption{option.WithHeader("anthropic-beta", "ce-project-tags-2026-10-09"), option.WithResponseInto(&raw)}, opts...)
	if projectTagKeyID == "" {
		err = errors.New("missing required project_tag_key_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/apps/project_tag_keys/%s/values", requestconfig.EscapePathSegment(projectTagKeyID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.apps.project_tag_keys.values.list", "/v1/organizations/apps/project_tag_keys/{project_tag_key_id}/values", "include_archived", "limit", "page", "prefix"), requestconfig.WithSpanAttribute("anthropic.organization.app.project_tag_key.id", projectTagKeyID))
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

// List the values on a tag key's list, ordered by their lower-case form.
//
// If the key's `allow_any_value` is `true`, the request returns a `400` with error
// code `tag_key_not_list`, even if the key still has a list from before it was
// switched to allow any value.
//
// **Accepted credentials:** an organization-level Admin API key with the
// `read:project_tags` scope.
//
// Every request must include the beta header
// `anthropic-beta: ce-project-tags-2026-10-09`. The SDKs and the `ant` CLI send it
// for you. A request without it, or from an organization that doesn't have access
// to project tags, returns `404`. The Admin API for project tags is in beta for
// eligible Claude Enterprise organizations. See
// [Before you begin](/docs/en/manage-claude/project-tags#before-you-begin).
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaTagKeyNotList] (HTTP 400)
//   - [ErrorCodeSandboxEgressRestricted] (HTTP 403)
func (r *BetaOrganizationAppProjectTagKeyValueService) ListAutoPaging(ctx context.Context, projectTagKeyID string, params BetaOrganizationAppProjectTagKeyValueListParams, opts ...option.RequestOption) *pagination.PageCursorAutoPager[BetaProjectTagValue] {
	return pagination.NewPageCursorAutoPager(r.List(ctx, projectTagKeyID, params, opts...))
}

// One of a tag key's listed values.
type BetaProjectTagValue struct {
	// RFC 3339 datetime at which the value was archived, or `null` while it is active.
	ArchivedAt time.Time `json:"archived_at" api:"required" format:"date-time"`
	// RFC 3339 datetime at which the tag key first had this value, whether it was
	// added to the list or set on a project.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// ID of the tag key the value belongs to (prefixed `tkey_`).
	ProjectTagKeyID string `json:"project_tag_key_id" api:"required"`
	// Object type. Always `project_tag_value`.
	Type constant.ProjectTagValue `json:"type" default:"project_tag_value"`
	// The value's text. Unique within its tag key and matched exactly, including
	// letter case.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ArchivedAt      respjson.Field
		CreatedAt       respjson.Field
		ProjectTagKeyID respjson.Field
		Type            respjson.Field
		Value           respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaProjectTagValue) RawJSON() string { return r.JSON.raw }
func (r *BetaProjectTagValue) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaOrganizationAppProjectTagKeyValueNewParams struct {
	// The value to add, 1 to 256 characters. A value that's already on the list,
	// compared exactly and case-sensitively, is returned unchanged. If it's archived,
	// it stays archived, so check `archived_at` in the response.
	Value string `json:"value" api:"required"`
	// This endpoint is in beta: requests must send `ce-project-tags-2026-10-09` in
	// this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

func (r BetaOrganizationAppProjectTagKeyValueNewParams) MarshalJSON() (data []byte, err error) {
	type shadow BetaOrganizationAppProjectTagKeyValueNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BetaOrganizationAppProjectTagKeyValueNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaOrganizationAppProjectTagKeyValueListParams struct {
	// Cursor from the previous response's `next_page`. Send it with the same
	// `include_archived` and `prefix` as that request. Otherwise, the request returns
	// `400`.
	Page param.Opt[string] `query:"page,omitzero" json:"-"`
	// Only return values that begin with this text, ignoring letter case. Must be 1 to
	// 256 characters.
	Prefix param.Opt[string] `query:"prefix,omitzero" json:"-"`
	// Whether to include archived values. Defaults to `false`.
	IncludeArchived param.Opt[bool] `query:"include_archived,omitzero" json:"-"`
	// Number of items to return per page.
	//
	// Defaults to `20`. Ranges from `1` to `100`.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// This endpoint is in beta: requests must send `ce-project-tags-2026-10-09` in
	// this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BetaOrganizationAppProjectTagKeyValueListParams]'s query
// parameters as `url.Values`.
func (r BetaOrganizationAppProjectTagKeyValueListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
