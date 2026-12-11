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

// BetaOrganizationAppProjectTagKeyService contains methods and other services that
// help with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaOrganizationAppProjectTagKeyService] method instead.
type BetaOrganizationAppProjectTagKeyService struct {
	Options []option.RequestOption
	Values  BetaOrganizationAppProjectTagKeyValueService
}

// NewBetaOrganizationAppProjectTagKeyService generates a new service that applies
// the given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewBetaOrganizationAppProjectTagKeyService(opts ...option.RequestOption) (r BetaOrganizationAppProjectTagKeyService) {
	r = BetaOrganizationAppProjectTagKeyService{}
	r.Options = opts
	r.Values = NewBetaOrganizationAppProjectTagKeyValueService(opts...)
	return
}

// Retrieve a tag key, archived or not.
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
//   - [ErrorCodeSandboxEgressRestricted] (HTTP 403)
func (r *BetaOrganizationAppProjectTagKeyService) Get(ctx context.Context, projectTagKeyID string, query BetaOrganizationAppProjectTagKeyGetParams, opts ...option.RequestOption) (res *BetaProjectTagKey, err error) {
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
	opts = append([]option.RequestOption{option.WithHeader("anthropic-beta", "ce-project-tags-2026-10-09")}, opts...)
	if projectTagKeyID == "" {
		err = errors.New("missing required project_tag_key_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/apps/project_tag_keys/%s", requestconfig.EscapePathSegment(projectTagKeyID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.apps.project_tag_keys.retrieve", "/v1/organizations/apps/project_tag_keys/{project_tag_key_id}"), requestconfig.WithSpanAttribute("anthropic.organization.app.project_tag_key.id", projectTagKeyID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List the organization's tag keys, newest first.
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
//   - [ErrorCodeSandboxEgressRestricted] (HTTP 403)
func (r *BetaOrganizationAppProjectTagKeyService) List(ctx context.Context, params BetaOrganizationAppProjectTagKeyListParams, opts ...option.RequestOption) (res *pagination.PageCursor[BetaProjectTagKey], err error) {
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
	path := "v1/organizations/apps/project_tag_keys"
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.apps.project_tag_keys.list", "/v1/organizations/apps/project_tag_keys", "include_archived", "limit", "page"))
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

// List the organization's tag keys, newest first.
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
//   - [ErrorCodeSandboxEgressRestricted] (HTTP 403)
func (r *BetaOrganizationAppProjectTagKeyService) ListAutoPaging(ctx context.Context, params BetaOrganizationAppProjectTagKeyListParams, opts ...option.RequestOption) *pagination.PageCursorAutoPager[BetaProjectTagKey] {
	return pagination.NewPageCursorAutoPager(r.List(ctx, params, opts...))
}

// One tag key the organization defined in claude.ai.
type BetaProjectTagKey struct {
	// ID of the tag key (prefixed `tkey_`).
	ID string `json:"id" api:"required"`
	// Whether a project can be given a value that is not on the key's list. If `true`,
	// it can be given any valid value except the key's archived listed values. If
	// `false`, it can be given only the key's active listed values.
	AllowAnyValue bool `json:"allow_any_value" api:"required"`
	// Whether the tag key is also allowed on chats and sessions. Always `false` while
	// the key is archived.
	AllowOnChatsAndSessions bool `json:"allow_on_chats_and_sessions" api:"required"`
	// RFC 3339 datetime at which the tag key was archived, or `null` while it is
	// active.
	ArchivedAt time.Time `json:"archived_at" api:"required" format:"date-time"`
	// RFC 3339 datetime at which the tag key was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The key's name, as it appears in a project's `tags`.
	Key string `json:"key" api:"required"`
	// Object type. Always `project_tag_key`.
	Type constant.ProjectTagKey `json:"type" default:"project_tag_key"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                      respjson.Field
		AllowAnyValue           respjson.Field
		AllowOnChatsAndSessions respjson.Field
		ArchivedAt              respjson.Field
		CreatedAt               respjson.Field
		Key                     respjson.Field
		Type                    respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaProjectTagKey) RawJSON() string { return r.JSON.raw }
func (r *BetaProjectTagKey) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaOrganizationAppProjectTagKeyGetParams struct {
	// This endpoint is in beta: requests must send `ce-project-tags-2026-10-09` in
	// this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

type BetaOrganizationAppProjectTagKeyListParams struct {
	// Cursor from the previous response's `next_page`. Send it with the same
	// `include_archived` as that request. Otherwise, the request returns `400`.
	Page param.Opt[string] `query:"page,omitzero" json:"-"`
	// Whether to include archived tag keys. Defaults to `false`.
	IncludeArchived param.Opt[bool] `query:"include_archived,omitzero" json:"-"`
	// Number of items to return per page.
	//
	// Defaults to `20`. Ranges from `1` to `1000`.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// This endpoint is in beta: requests must send `ce-project-tags-2026-10-09` in
	// this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BetaOrganizationAppProjectTagKeyListParams]'s query
// parameters as `url.Values`.
func (r BetaOrganizationAppProjectTagKeyListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
