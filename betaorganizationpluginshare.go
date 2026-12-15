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

// BetaOrganizationPluginShareService contains methods and other services that help
// with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaOrganizationPluginShareService] method instead.
type BetaOrganizationPluginShareService struct {
	Options []option.RequestOption
}

// NewBetaOrganizationPluginShareService generates a new service that applies the
// given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewBetaOrganizationPluginShareService(opts ...option.RequestOption) (r BetaOrganizationPluginShareService) {
	r = BetaOrganizationPluginShareService{}
	r.Options = opts
	return
}

// List the shares the owner of a member-owned Plugin has given — to every member
// of the organization, to an RBAC Group, or to one member — most recently granted
// first.
//
// Shares are read-only in this API: members give and withdraw them in claude.ai.
// The Plugin's `owner` gave each share listed. An organization-owned Plugin has
// installation settings instead of shares, so this path returns 404 for one.
//
// **Accepted credentials:** an Admin API key with the `read:plugins` or
// `read:org_audit` scope, or a Compliance Access Key with the
// `read:compliance_org_data` scope. That scope is accepted only while the
// Compliance API is enabled.
//
// **Rate limit:** 300 requests per minute for the organization the key was created
// in (the parent organization, if the key has no organization of its own), shared
// by all Plugins API `GET` and validation requests.
//
// The `anthropic-beta: ce-plugins-2026-09-01` header is accepted but not required.
// A request without it must send `anthropic-version`. The Plugins API is available
// to Claude Enterprise organizations only. It is not available to Claude Platform
// (Claude Console) organizations, or to organizations with HIPAA readiness
// enabled.
func (r *BetaOrganizationPluginShareService) List(ctx context.Context, pluginID string, params BetaOrganizationPluginShareListParams, opts ...option.RequestOption) (res *pagination.PageCursor[BetaPluginShare], err error) {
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
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if pluginID == "" {
		err = errors.New("missing required plugin_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/plugins/%s/shares", requestconfig.EscapePathSegment(pluginID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.plugins.shares.list", "/v1/organizations/plugins/{plugin_id}/shares", "limit", "organization_id", "page", "target_type"), requestconfig.WithSpanAttribute("anthropic.organization.plugin.id", pluginID))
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

// List the shares the owner of a member-owned Plugin has given — to every member
// of the organization, to an RBAC Group, or to one member — most recently granted
// first.
//
// Shares are read-only in this API: members give and withdraw them in claude.ai.
// The Plugin's `owner` gave each share listed. An organization-owned Plugin has
// installation settings instead of shares, so this path returns 404 for one.
//
// **Accepted credentials:** an Admin API key with the `read:plugins` or
// `read:org_audit` scope, or a Compliance Access Key with the
// `read:compliance_org_data` scope. That scope is accepted only while the
// Compliance API is enabled.
//
// **Rate limit:** 300 requests per minute for the organization the key was created
// in (the parent organization, if the key has no organization of its own), shared
// by all Plugins API `GET` and validation requests.
//
// The `anthropic-beta: ce-plugins-2026-09-01` header is accepted but not required.
// A request without it must send `anthropic-version`. The Plugins API is available
// to Claude Enterprise organizations only. It is not available to Claude Platform
// (Claude Console) organizations, or to organizations with HIPAA readiness
// enabled.
func (r *BetaOrganizationPluginShareService) ListAutoPaging(ctx context.Context, pluginID string, params BetaOrganizationPluginShareListParams, opts ...option.RequestOption) *pagination.PageCursorAutoPager[BetaPluginShare] {
	return pagination.NewPageCursorAutoPager(r.List(ctx, pluginID, params, opts...))
}

// One share the owner of a member-owned Plugin has given. Shares are read-only in
// this API and have no ID of their own. The Plugin's `owner` is the member who
// gave the share.
type BetaPluginShare struct {
	// When the share was given; a share whose role is later changed in claude.ai is
	// re-granted and carries the time of that change.
	GrantedAt time.Time `json:"granted_at" api:"required" format:"date-time"`
	// The Plugin's ID.
	PluginID string `json:"plugin_id" api:"required"`
	// Who the Plugin is shared with: `organization` (every member), `rbac_group` (one
	// RBAC Group), or `organization_member` (one member).
	Target BetaPluginShareTargetUnion `json:"target" api:"required"`
	// Always `plugin_share`.
	Type constant.PluginShare `json:"type" default:"plugin_share"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		GrantedAt   respjson.Field
		PluginID    respjson.Field
		Target      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaPluginShare) RawJSON() string { return r.JSON.raw }
func (r *BetaPluginShare) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaOrganizationPluginShareListParams struct {
	// For a `read:org_audit` or `read:compliance_org_data` key created for all of a
	// parent organization's linked organizations: a child organization of that parent
	// to read instead of the organization the key was created in, given as the
	// organization's UUID or its `org_`-prefixed ID. A value that is neither returns a
	// 400; an organization that is not a child of the key's parent, or where the
	// Plugins API is not available, returns a 404. Any other key may pass only its own
	// organization's ID here; another organization returns a 404. A key with no
	// organization of its own must always pass `organization_id`.
	OrganizationID param.Opt[string] `query:"organization_id,omitzero" json:"-"`
	// Optionally set to the `next_page` token from the previous response.
	Page param.Opt[string] `query:"page,omitzero" json:"-"`
	// Number of items to return per page.
	//
	// Defaults to `20`. Ranges from `1` to `100`.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Only shares with this kind of target: `organization` (every member),
	// `rbac_group` (one RBAC Group), or `organization_member` (one member).
	//
	// Any of "organization", "organization_member", "rbac_group".
	TargetType BetaOrganizationPluginShareListParamsTargetType `query:"target_type,omitzero" json:"-"`
	// Optional header to specify the beta version(s) you want to use.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BetaOrganizationPluginShareListParams]'s query parameters
// as `url.Values`.
func (r BetaOrganizationPluginShareListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only shares with this kind of target: `organization` (every member),
// `rbac_group` (one RBAC Group), or `organization_member` (one member).
type BetaOrganizationPluginShareListParamsTargetType string

const (
	BetaOrganizationPluginShareListParamsTargetTypeOrganization       BetaOrganizationPluginShareListParamsTargetType = "organization"
	BetaOrganizationPluginShareListParamsTargetTypeOrganizationMember BetaOrganizationPluginShareListParamsTargetType = "organization_member"
	BetaOrganizationPluginShareListParamsTargetTypeRBACGroup          BetaOrganizationPluginShareListParamsTargetType = "rbac_group"
)
