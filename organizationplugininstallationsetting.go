package anthropic

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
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

// OrganizationPluginInstallationSettingService contains methods and other services
// that help with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewOrganizationPluginInstallationSettingService] method instead.
type OrganizationPluginInstallationSettingService struct {
	Options []option.RequestOption
}

// NewOrganizationPluginInstallationSettingService generates a new service that
// applies the given options to each request. These options are applied after the
// parent client's options (if there is one), and before any request-specific
// options.
func NewOrganizationPluginInstallationSettingService(opts ...option.RequestOption) (r OrganizationPluginInstallationSettingService) {
	r = OrganizationPluginInstallationSettingService{}
	r.Options = opts
	return
}

// Set or change an organization-owned Plugin's installation setting for the whole
// organization or for one RBAC Group.
//
// Writing the value a target already holds of its own changes nothing.
//
// A member-owned Plugin has shares instead of installation settings, so this path
// returns 404 for one.
//
// Send a Plugin's installation-setting writes one at a time. If several writes for
// the same Plugin arrive at the same time, the server handles them one after
// another and can answer some of them with `503` instead of applying them. That
// `503` carries `x-should-retry: true`, and the write is safe to repeat: wait a
// second or two, then send it again.
//
// **Accepted credentials:** an Admin API key with the `write:plugins` scope.
//
// **Rate limit:** 60 requests per minute per organization, shared by all Plugins
// API requests that create, change, or delete something.
//
// The `anthropic-beta: ce-plugins-2026-09-01` header is accepted but not required.
// A request without it must send `anthropic-version`. The Plugins API is available
// to Claude Enterprise organizations only. It is not available to Claude Platform
// (Claude Console) organizations, or to organizations with HIPAA readiness
// enabled.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeSandboxEgressRestricted] (HTTP 403)
func (r *OrganizationPluginInstallationSettingService) Update(ctx context.Context, target string, params OrganizationPluginInstallationSettingUpdateParams, opts ...option.RequestOption) (res *PluginInstallationSetting, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.PluginID == "" {
		err = errors.New("missing required plugin_id parameter")
		return nil, err
	}
	if target == "" {
		err = errors.New("missing required target parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/plugins/%s/installation_settings/%s", requestconfig.EscapePathSegment(params.PluginID), requestconfig.EscapePathSegment(target))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.plugins.installation_settings.update", "/v1/organizations/plugins/{plugin_id}/installation_settings/{target}"), requestconfig.WithSpanAttribute("anthropic.organization.plugin.id", params.PluginID), requestconfig.WithSpanAttribute("anthropic.organization.plugin.installation_setting.id", target))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// List an organization-owned Plugin's installation settings, which say which
// members it is for, most recently created first.
//
// The list holds the Plugin's own organization-wide setting (absent while the
// Plugin inherits its marketplace's default) and each RBAC Group's own setting. A
// member-owned Plugin has shares instead, so this path returns 404 for one.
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
func (r *OrganizationPluginInstallationSettingService) List(ctx context.Context, pluginID string, query OrganizationPluginInstallationSettingListParams, opts ...option.RequestOption) (res *pagination.PageCursor[PluginInstallationSetting], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if pluginID == "" {
		err = errors.New("missing required plugin_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/plugins/%s/installation_settings", requestconfig.EscapePathSegment(pluginID))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.plugins.installation_settings.list", "/v1/organizations/plugins/{plugin_id}/installation_settings", "limit", "organization_id", "page", "target_type"), requestconfig.WithSpanAttribute("anthropic.organization.plugin.id", pluginID))
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, query, &res, opts...)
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

// List an organization-owned Plugin's installation settings, which say which
// members it is for, most recently created first.
//
// The list holds the Plugin's own organization-wide setting (absent while the
// Plugin inherits its marketplace's default) and each RBAC Group's own setting. A
// member-owned Plugin has shares instead, so this path returns 404 for one.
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
func (r *OrganizationPluginInstallationSettingService) ListAutoPaging(ctx context.Context, pluginID string, query OrganizationPluginInstallationSettingListParams, opts ...option.RequestOption) *pagination.PageCursorAutoPager[PluginInstallationSetting] {
	return pagination.NewPageCursorAutoPager(r.List(ctx, pluginID, query, opts...))
}

// Remove an organization-owned Plugin's own installation setting for the whole
// organization or for one RBAC Group.
//
// Removing the `organization` target returns the Plugin to its marketplace's
// default installation setting and leaves the groups' settings in place. Removing
// a group's setting makes the group's members fall back to the Plugin's
// organization-wide setting or to the settings of their other groups.
//
// A target that holds no setting of its own returns 404 (a Plugin that already
// inherits its marketplace's default holds no `organization` setting), and so does
// a member-owned Plugin.
//
// A removal counts as one of the Plugin's installation-setting writes: send all of
// those writes one at a time. If several arrive for the same Plugin at the same
// time, the server handles them one after another and can answer some of them with
// `503` and `x-should-retry: true` instead of applying them; wait a second or two
// and send the removal again. A `404` on the repeat means the setting is already
// gone.
//
// **Accepted credentials:** an Admin API key with the `write:plugins` scope.
//
// **Rate limit:** 60 requests per minute per organization, shared by all Plugins
// API requests that create, change, or delete something.
//
// The `anthropic-beta: ce-plugins-2026-09-01` header is accepted but not required.
// A request without it must send `anthropic-version`. The Plugins API is available
// to Claude Enterprise organizations only. It is not available to Claude Platform
// (Claude Console) organizations, or to organizations with HIPAA readiness
// enabled.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeSandboxEgressRestricted] (HTTP 403)
func (r *OrganizationPluginInstallationSettingService) Remove(ctx context.Context, target string, body OrganizationPluginInstallationSettingRemoveParams, opts ...option.RequestOption) (res *DeletedPluginInstallationSetting, err error) {
	opts = slices.Concat(r.Options, opts)
	if body.PluginID == "" {
		err = errors.New("missing required plugin_id parameter")
		return nil, err
	}
	if target == "" {
		err = errors.New("missing required target parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/plugins/%s/installation_settings/%s", requestconfig.EscapePathSegment(body.PluginID), requestconfig.EscapePathSegment(target))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.plugins.installation_settings.remove", "/v1/organizations/plugins/{plugin_id}/installation_settings/{target}"), requestconfig.WithSpanAttribute("anthropic.organization.plugin.id", body.PluginID), requestconfig.WithSpanAttribute("anthropic.organization.plugin.installation_setting.id", target))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Confirmation that one target's installation setting was removed, naming the
// Plugin and the target in place of an ID.
type DeletedPluginInstallationSetting struct {
	// The Plugin's ID.
	PluginID string `json:"plugin_id" api:"required"`
	// Whose setting was removed.
	Target PluginInstallationTargetUnion `json:"target" api:"required"`
	// Always `plugin_installation_setting_deleted`.
	Type constant.PluginInstallationSettingDeleted `json:"type" default:"plugin_installation_setting_deleted"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PluginID    respjson.Field
		Target      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DeletedPluginInstallationSetting) RawJSON() string { return r.JSON.raw }
func (r *DeletedPluginInstallationSetting) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The installation setting an organization-owned Plugin holds for one target. It
// has no ID of its own: it is addressed by the Plugin's ID and the target.
type PluginInstallationSetting struct {
	// When the target was first given a setting for this Plugin.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The setting the target holds for this Plugin. One of `required`, `auto_install`,
	// `available`, `not_available`; a value this API does not yet name is returned as
	// stored.
	//
	// Any of "auto_install", "available", "not_available", "required".
	InstallationPreference PluginInstallationPreference `json:"installation_preference" api:"required"`
	// The Plugin's ID.
	PluginID string `json:"plugin_id" api:"required"`
	// Whose setting this is: `organization` (the Plugin's own organization-wide
	// setting) or `rbac_group` (one RBAC Group's own setting).
	Target PluginInstallationTargetUnion `json:"target" api:"required"`
	// Always `plugin_installation_setting`.
	Type constant.PluginInstallationSetting `json:"type" default:"plugin_installation_setting"`
	// When its setting last changed.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreatedAt              respjson.Field
		InstallationPreference respjson.Field
		PluginID               respjson.Field
		Target                 respjson.Field
		Type                   respjson.Field
		UpdatedAt              respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PluginInstallationSetting) RawJSON() string { return r.JSON.raw }
func (r *PluginInstallationSetting) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OrganizationPluginInstallationSettingUpdateParams struct {
	// ID of the Plugin (prefixed `plugin_`).
	PluginID string `path:"plugin_id" api:"required" json:"-"`
	// The installation setting the target is to hold for this Plugin: one of
	// `required`, `auto_install`, `available`, `not_available`.
	//
	// Any of "auto_install", "available", "not_available", "required".
	InstallationPreference PluginInstallationPreference `json:"installation_preference,omitzero" api:"required"`
	paramObj
}

func (r OrganizationPluginInstallationSettingUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow OrganizationPluginInstallationSettingUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OrganizationPluginInstallationSettingUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OrganizationPluginInstallationSettingListParams struct {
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
	// Only settings for this kind of target: `organization` (the organization-wide
	// setting) or `rbac_group` (an RBAC Group's).
	//
	// Any of "organization", "rbac_group".
	TargetType OrganizationPluginInstallationSettingListParamsTargetType `query:"target_type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [OrganizationPluginInstallationSettingListParams]'s query
// parameters as `url.Values`.
func (r OrganizationPluginInstallationSettingListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only settings for this kind of target: `organization` (the organization-wide
// setting) or `rbac_group` (an RBAC Group's).
type OrganizationPluginInstallationSettingListParamsTargetType string

const (
	OrganizationPluginInstallationSettingListParamsTargetTypeOrganization OrganizationPluginInstallationSettingListParamsTargetType = "organization"
	OrganizationPluginInstallationSettingListParamsTargetTypeRBACGroup    OrganizationPluginInstallationSettingListParamsTargetType = "rbac_group"
)

type OrganizationPluginInstallationSettingRemoveParams struct {
	// ID of the Plugin (prefixed `plugin_`).
	PluginID string `path:"plugin_id" api:"required" json:"-"`
	paramObj
}
