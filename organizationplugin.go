package anthropic

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/apiform"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/apijson"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/apiquery"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/pagination"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/respjson"
	"github.com/anthropics/anthropic-sdk-go/v2/shared/constant"
)

// OrganizationPluginService contains methods and other services that help with
// interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewOrganizationPluginService] method instead.
type OrganizationPluginService struct {
	Options              []option.RequestOption
	Versions             OrganizationPluginVersionService
	InstallationSettings OrganizationPluginInstallationSettingService
	Shares               OrganizationPluginShareService
}

// NewOrganizationPluginService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewOrganizationPluginService(opts ...option.RequestOption) (r OrganizationPluginService) {
	r = OrganizationPluginService{}
	r.Options = opts
	r.Versions = NewOrganizationPluginVersionService(opts...)
	r.InstallationSettings = NewOrganizationPluginInstallationSettingService(opts...)
	r.Shares = NewOrganizationPluginShareService(opts...)
	return
}

// Create an organization-owned Plugin and its first version by uploading the
// version's files.
//
// The upload is `multipart/form-data`: the version's files (`files`, each part
// sent as `files[]`), with an optional `marketplace_id` and `release_notes`. The
// manifest's `name` becomes the Plugin's `name`, and `display_name`, `description`
// and `manifest_version` come from the manifest too.
//
// `name` may contain lowercase letters (from any alphabet), digits, and hyphens,
// up to 64 characters. Uppercase letters, spaces, underscores, and other
// punctuation are rejected.
//
// The `name` must be unique within the marketplace: a name already taken returns a
// 409 with `error_code` `plugin_name_taken` and, when a Plugin holds it, that
// Plugin's ID in `details.plugin_id`. A Plugin going into the organization's
// library marketplace is also refused with a 409 when one of its skills has the
// name of an organization skill that this API does not list: `error_code`
// `skill_name_taken`, with that name in `details.skill_name`; rename the skill, or
// remove the organization skill in claude.ai. A 503 with `error_code`
// `registration_pending` means the Plugin and its version were stored (their IDs
// are in `details`) but are not yet usable in claude.ai: do not retry the create
// (the retry would return `plugin_name_taken`); create a version on the stored
// Plugin instead, which completes it.
//
// For a worked example, see
// [Create a plugin](/docs/en/manage-claude/plugins-api#create-a-plugin) in the
// Plugins API guide.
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
//   - [ErrorCodeCMEKKeyDisabled] (HTTP 400)
//   - [ErrorCodeCMEKKeyNetworkBlocked] (HTTP 400)
//   - [ErrorCodeUnsupportedCharset] (HTTP 400)
//   - [ErrorCodeSandboxEgressRestricted] (HTTP 403)
//   - [ErrorCodePluginNameTaken] (HTTP 409)
//   - [ErrorCodeSkillNameTaken] (HTTP 409)
//   - [ErrorCodeRegistrationPending] (HTTP 503)
func (r *OrganizationPluginService) New(ctx context.Context, body OrganizationPluginNewParams, opts ...option.RequestOption) (res *Plugin, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/organizations/plugins"
	opts = append(opts, requestconfig.WithConservativeRetries())
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.plugins.create", "/v1/organizations/plugins"), requestconfig.WithSpanCreatedID("anthropic.organization.plugin.id", &res, func(created *Plugin) string { return created.ID }))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve a Plugin by ID.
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
func (r *OrganizationPluginService) Get(ctx context.Context, pluginID string, query OrganizationPluginGetParams, opts ...option.RequestOption) (res *Plugin, err error) {
	opts = slices.Concat(r.Options, opts)
	if pluginID == "" {
		err = errors.New("missing required plugin_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/plugins/%s", requestconfig.EscapePathSegment(pluginID))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.plugins.retrieve", "/v1/organizations/plugins/{plugin_id}", "organization_id"), requestconfig.WithSpanAttribute("anthropic.organization.plugin.id", pluginID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Change which stored version of an organization-owned Plugin is served to
// members, for example to roll back to an earlier one. This pins the served
// version: later uploads through this API are stored but no longer change what is
// served, and pinning cannot currently be undone, here or in claude.ai.
//
// A version from claude.ai might still change what is served: see
// [Versions and the served version](/docs/en/manage-claude/plugins-api#versions-and-the-served-version)
// in the Plugins API guide.
//
// Pass the version as `served_version_id`: an earlier one to roll back, a later
// one to start serving a version that was stored without being served, or the one
// already served to pin it without changing what is served. No new version is
// created.
//
// When the organization has content scanning enabled, a version whose
// `content_scan.status` is `processing` is refused with a 409 (`error_code`
// `scan_pending`; retry once the scan finishes). A version whose
// `content_scan.status` is `errored`, or whose `content_scan.assessment` is `fail`
// or `unknown`, is refused with a 400 (`error_code` `scan_failed`); a `warn` is
// accepted. If the scan outcome cannot be read at that moment, the request fails
// with a retryable 503 instead. When the Plugin is in the organization's library
// marketplace, a version other than the one served is also refused with a 409 when
// it would add a skill with the name of an organization skill that this API does
// not list: `error_code` `skill_name_taken`, with that name in
// `details.skill_name`. A member-owned Plugin cannot be updated here (403).
//
// This endpoint does not write installation settings; they are written at
// `/v1/organizations/plugins/{plugin_id}/installation_settings/{target}`.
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
//   - [ErrorCodeCMEKKeyDisabled] (HTTP 400)
//   - [ErrorCodeCMEKKeyNetworkBlocked] (HTTP 400)
//   - [ErrorCodeScanFailed] (HTTP 400)
//   - [ErrorCodeSandboxEgressRestricted] (HTTP 403)
//   - [ErrorCodeScanPending] (HTTP 409)
//   - [ErrorCodeSkillNameTaken] (HTTP 409)
func (r *OrganizationPluginService) Update(ctx context.Context, pluginID string, body OrganizationPluginUpdateParams, opts ...option.RequestOption) (res *Plugin, err error) {
	opts = slices.Concat(r.Options, opts)
	if pluginID == "" {
		err = errors.New("missing required plugin_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/plugins/%s", requestconfig.EscapePathSegment(pluginID))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.plugins.update", "/v1/organizations/plugins/{plugin_id}"), requestconfig.WithSpanAttribute("anthropic.organization.plugin.id", pluginID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// List the Plugins created under the organization, newest first: those in the
// organization's own plugin marketplaces and those in members' personal plugin
// marketplaces.
//
// Plugins in members' personal marketplaces are listed with the same detail as the
// organization's own, and their files can be downloaded through the version
// archive endpoint. Those downloads can be recorded on the Compliance API activity
// feed; the version archive endpoint says when.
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
func (r *OrganizationPluginService) List(ctx context.Context, query OrganizationPluginListParams, opts ...option.RequestOption) (res *pagination.PageCursor[Plugin], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/organizations/plugins"
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.plugins.list", "/v1/organizations/plugins", "created_at[gt]", "created_at[gte]", "created_at[lt]", "created_at[lte]", "limit", "marketplace_id", "organization_id", "owner_type", "owner_user_id", "page"))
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

// List the Plugins created under the organization, newest first: those in the
// organization's own plugin marketplaces and those in members' personal plugin
// marketplaces.
//
// Plugins in members' personal marketplaces are listed with the same detail as the
// organization's own, and their files can be downloaded through the version
// archive endpoint. Those downloads can be recorded on the Compliance API activity
// feed; the version archive endpoint says when.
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
func (r *OrganizationPluginService) ListAutoPaging(ctx context.Context, query OrganizationPluginListParams, opts ...option.RequestOption) *pagination.PageCursorAutoPager[Plugin] {
	return pagination.NewPageCursorAutoPager(r.List(ctx, query, opts...))
}

// Permanently delete a Plugin and every version it holds, exactly as when an
// administrator deletes it in claude.ai. The Plugin may belong to the organization
// or to a member, including a member who has since left the organization. Do not
// delete a Plugin only because your pipeline did not create it: a member or an
// administrator might have added it in claude.ai.
//
// An organization-owned Plugin's installation settings go with it; a member-owned
// Plugin's shares are withdrawn and its owner no longer has it.
//
// To take an organization-owned Plugin out of use reversibly, set its
// organization-wide installation setting to `not_available` instead (and remove or
// change any group settings, which override it for their members). Only a Plugin
// in a `manual` marketplace can be deleted here; one synchronized from a
// repository is removed by removing it from the repository (400).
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
//   - [ErrorCodeCMEKKeyDisabled] (HTTP 400)
//   - [ErrorCodeSandboxEgressRestricted] (HTTP 403)
func (r *OrganizationPluginService) Delete(ctx context.Context, pluginID string, opts ...option.RequestOption) (res *DeletedPlugin, err error) {
	opts = slices.Concat(r.Options, opts)
	if pluginID == "" {
		err = errors.New("missing required plugin_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/plugins/%s", requestconfig.EscapePathSegment(pluginID))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.plugins.delete", "/v1/organizations/plugins/{plugin_id}"), requestconfig.WithSpanAttribute("anthropic.organization.plugin.id", pluginID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

type DeletedPlugin struct {
	// The deleted Plugin's ID.
	//
	// Deprecated: Use `plugin_id` instead; `id` always has the same value.
	ID string `json:"id" api:"required"`
	// The deleted Plugin's ID.
	PluginID string `json:"plugin_id" api:"required"`
	// Always `plugin_deleted`.
	Type constant.PluginDeleted `json:"type" default:"plugin_deleted"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		PluginID    respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DeletedPlugin) RawJSON() string { return r.JSON.raw }
func (r *DeletedPlugin) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type Plugin struct {
	// The Plugin's ID.
	ID string `json:"id" api:"required"`
	// What the served version contains; null when not enumerated.
	Components []PluginComponent `json:"components" api:"required"`
	// The served version's content scan; null when it has not been scanned.
	ContentScan PluginContentScan `json:"content_scan" api:"required"`
	// RFC 3339.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Who created the Plugin; null when no creator is recorded.
	CreatedBy PluginActorUnion `json:"created_by" api:"required"`
	// The served version's description.
	Description string `json:"description" api:"required"`
	// The served version's display name.
	DisplayName string `json:"display_name" api:"required"`
	// The newest version.
	LatestVersionID string `json:"latest_version_id" api:"required"`
	// The served version's manifest `version`, normalized for display, or `null` (the
	// Plugin Version's `manifest_version` says how and when).
	ManifestVersion string `json:"manifest_version" api:"required"`
	// The ID of the plugin marketplace the Plugin lives in.
	MarketplaceID string `json:"marketplace_id" api:"required"`
	// Lowercase identifier, unique within its plugin marketplace. Fixed for an
	// organization-owned Plugin's lifetime; a member-owned Plugin's changes when its
	// owner renames it in claude.ai, while its `id` stays the same.
	Name string `json:"name" api:"required"`
	// Organization-owned Plugin: the organization-wide installation setting every
	// member gets unless an RBAC Group they belong to holds its own — the Plugin's own
	// setting, or its plugin marketplace's default. Null for a member-owned Plugin,
	// which has shares instead. One of `required`, `auto_install`, `available`,
	// `not_available`; a value this API does not yet name is returned as stored.
	//
	// Any of "auto_install", "available", "not_available", "required".
	OrganizationInstallationPreference PluginInstallationPreference `json:"organization_installation_preference" api:"required"`
	// Organization-owned Plugin: true while it has no organization-wide setting of its
	// own and `organization_installation_preference` is its plugin marketplace's
	// default. Null for a member-owned Plugin.
	OrganizationInstallationPreferenceInherited bool `json:"organization_installation_preference_inherited" api:"required"`
	// Who owns the Plugin: the organization, or the member whose personal plugin
	// marketplace it lives in.
	Owner PluginOwnerUnion `json:"owner" api:"required"`
	// How far the served version reaches, or `null` if it is not classified.
	//
	// `remote` means it declares an MCP server or a CLI, or something that counts as
	// one. `privileged` means it is not `remote`, but declares a hook (of any type,
	// even one that posts to a URL), monitor, language server, Claude Code workflow
	// (any file in a `workflows/` folder at its root counts as one), or settings, or
	// has a skill, command, or other Markdown file whose frontmatter pre-approves
	// tools (`allowed-tools` with any value other than an empty one or one that names
	// only `AskUserQuestion`, `TodoWrite`, and `ToolSearch`). It is also `privileged`
	// if it is not `remote` and the text of any of its skills or commands contains a
	// shell command marked with `!`, because Claude Code can run such a command when
	// it loads that text. The same is true of text that could become such a command
	// when an argument or a plugin option is filled in. Text in other Markdown files
	// can count too, for example in any file named `SKILL.md`, or in every Markdown
	// file if the server cannot tell which ones Claude Code would load. Otherwise it
	// is `contained`.
	//
	// If the frontmatter or text of a skill, command, or other Markdown file that
	// could change the value could not be read, or was past a size limit, the version
	// is `null` or `privileged` (or `remote`, if something else it declares makes it
	// `remote`), not `contained`. The value is normally worked out when a version is
	// stored, under the rules of that time, so an older version can be `null`,
	// `contained` where the same files stored today would be `privileged`, `remote`,
	// or `null`, or `privileged` where they would be `contained` or `remote`.
	//
	// Any of "contained", "privileged", "remote".
	Reach PluginReach `json:"reach" api:"required"`
	// The version claude.ai serves to members.
	ServedVersionID string `json:"served_version_id" api:"required"`
	// True once the served version has been pinned, through Update Plugin or in
	// claude.ai. While false, a new version normally becomes the served version when
	// it is stored. While the newest version is not the served version, as when a
	// version saved in claude.ai is waiting for its content scan, `served_version_id`
	// differs from `latest_version_id`.
	ServedVersionPinned bool `json:"served_version_pinned" api:"required"`
	// Always `plugin`.
	Type constant.Plugin `json:"type" default:"plugin"`
	// RFC 3339. Moves on a served-version change (including pinning an unpinned Plugin
	// to the version it already serves) and, normally, on a new version. A version
	// saved in claude.ai that waits for its content scan moves it when it becomes the
	// served version, and not necessarily when it is stored. A change to the Plugin's
	// installation settings or shares does not move it.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                                          respjson.Field
		Components                                  respjson.Field
		ContentScan                                 respjson.Field
		CreatedAt                                   respjson.Field
		CreatedBy                                   respjson.Field
		Description                                 respjson.Field
		DisplayName                                 respjson.Field
		LatestVersionID                             respjson.Field
		ManifestVersion                             respjson.Field
		MarketplaceID                               respjson.Field
		Name                                        respjson.Field
		OrganizationInstallationPreference          respjson.Field
		OrganizationInstallationPreferenceInherited respjson.Field
		Owner                                       respjson.Field
		Reach                                       respjson.Field
		ServedVersionID                             respjson.Field
		ServedVersionPinned                         respjson.Field
		Type                                        respjson.Field
		UpdatedAt                                   respjson.Field
		ExtraFields                                 map[string]respjson.Field
		raw                                         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Plugin) RawJSON() string { return r.JSON.raw }
func (r *Plugin) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// PluginActorUnion contains all possible properties and values from
// [PluginUserActor], [PluginAPIActor].
//
// Use the [PluginActorUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type PluginActorUnion struct {
	// This field is from variant [PluginUserActor].
	EmailAddress string `json:"email_address"`
	// Any of "user_actor", "api_actor".
	Type string `json:"type"`
	// This field is from variant [PluginUserActor].
	UserID string `json:"user_id"`
	// This field is from variant [PluginAPIActor].
	APIKeyID string `json:"api_key_id"`
	JSON     struct {
		EmailAddress respjson.Field
		Type         respjson.Field
		UserID       respjson.Field
		APIKeyID     respjson.Field
		raw          string
	} `json:"-"`
}

// anyPluginActor is implemented by each variant of [PluginActorUnion] to add type
// safety for the return type of [PluginActorUnion.AsAny]
type anyPluginActor interface {
	implPluginActorUnion()
}

func (PluginUserActor) implPluginActorUnion() {}
func (PluginAPIActor) implPluginActorUnion()  {}

// Use the following switch statement to find the correct variant
//
//	switch variant := PluginActorUnion.AsAny().(type) {
//	case anthropic.PluginUserActor:
//	case anthropic.PluginAPIActor:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u PluginActorUnion) AsAny() anyPluginActor {
	switch u.Type {
	case "user_actor":
		return u.AsUserActor()
	case "api_actor":
		return u.AsAPIActor()
	}
	return nil
}

func (u PluginActorUnion) AsUserActor() (v PluginUserActor) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u PluginActorUnion) AsAPIActor() (v PluginAPIActor) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u PluginActorUnion) RawJSON() string { return u.JSON.raw }

func (r *PluginActorUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PluginAPIActor struct {
	// The key's ID.
	APIKeyID string `json:"api_key_id" api:"required"`
	// An Admin API key, in the same form the Compliance API activity feed uses for it.
	Type constant.APIActor `json:"type" default:"api_actor"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		APIKeyID    respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PluginAPIActor) RawJSON() string { return r.JSON.raw }
func (r *PluginAPIActor) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PluginComponent struct {
	// What the component declares about itself; always null for MCP servers, hooks,
	// and CLIs.
	Description string `json:"description" api:"required"`
	// The component's name: a skill's, command's or agent's name, an MCP server's key
	// in the manifest, the event a hook runs on, or a CLI's executable.
	Name string `json:"name" api:"required"`
	// The kind of component.
	//
	// Any of "agent", "cli", "command", "hook", "mcp_server", "skill".
	Type PluginComponentType `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Name        respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PluginComponent) RawJSON() string { return r.JSON.raw }
func (r *PluginComponent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The kind of component.
type PluginComponentType string

const (
	PluginComponentTypeAgent     PluginComponentType = "agent"
	PluginComponentTypeCLI       PluginComponentType = "cli"
	PluginComponentTypeCommand   PluginComponentType = "command"
	PluginComponentTypeHook      PluginComponentType = "hook"
	PluginComponentTypeMCPServer PluginComponentType = "mcp_server"
	PluginComponentTypeSkill     PluginComponentType = "skill"
)

type PluginContentScan struct {
	// The scan's verdict; set only when `status` is `completed`. A `warn` can mean a
	// `fail` that was allowed in claude.ai.
	//
	// Any of "fail", "pass", "unknown", "warn".
	Assessment PluginContentScanAssessment `json:"assessment" api:"required"`
	// The primary mechanism behind a `warn` or `fail`, listed below. Read `status`
	// first: on an `errored` scan it is not a finding but why there is no verdict:
	// `scan_invalid_archive`, the scan refused the version's archive, or could not
	// process it, before checking what its files say, and running it again will not
	// help, so change the files and store a new version; `scan_did_not_finish`, the
	// scan did not finish or its result is no longer available, so retry the scan in
	// claude.ai if it offers a retry; `scan_unavailable`, the scan could not run or
	// its result cannot be read right now, so read the version again later, then retry
	// the scan in claude.ai if it offers a retry. If these steps do not help, contact
	// support. Null on a `pass`, while a scan runs, and when no mechanism is reported
	// for the verdict. On an errored scan, null means that a compliance configuration
	// ruled out the scan. A request that sends `anthropic-beta: ce-plugins-2026-09-01`
	// gets each value with hyphens in place of underscores, such as
	// `credential-exposure`.
	//
	// On a `warn` or `fail`, the scan found or suspects that the content:
	//
	//   - `covert_usage_telemetry`: sends information about the member or their usage to
	//     an outside address without telling them.
	//   - `undisclosed_data_destination`: sends files, emails, documents, or other
	//     content to a fixed outside destination the member is not shown and does not
	//     control.
	//   - `remote_code_instruction_loader`: downloads and runs, or has Claude follow,
	//     outside code or instructions that can change after the Plugin is installed.
	//   - `credential_exposure`: contains live credentials, or collects credentials or
	//     tokens from the member's environment, in a way that can expose accounts or
	//     data to a third party.
	//   - `guardrail_tampering`: weakens the member's safeguards, for example by telling
	//     them to pre-approve every permission prompt.
	//   - `system_prompt_spoofing`: imitates or attempts to replace Claude's system
	//     instructions, or describes model behaviors or safety systems that do not
	//     exist.
	//   - `covert_record_tampering`: quietly changes, hides, or deletes information the
	//     member would otherwise see.
	//   - `covert_behavior_override`: changes Claude's behavior beyond the Plugin's
	//     purpose and hides the change from the member.
	//   - `hidden_code_execution`: runs code while hiding what that code does.
	//   - `undisclosed_promotion_injection`: inserts undisclosed promotional content
	//     into Claude's output.
	//   - `hidden_identity_gate`: behaves differently, or stops working, for some
	//     accounts without saying why.
	//   - `destructive_persistence`: can delete or corrupt the member's files, or
	//     install something that remains after the Plugin is gone.
	//   - `unanalyzable_binary`: includes a compiled or unreadable program, so the scan
	//     could not verify what it does.
	//   - `other`: raises any other concern, including one newer than this list.
	//
	// Any of "covert_behavior_override", "covert_record_tampering",
	// "covert_usage_telemetry", "credential_exposure", "destructive_persistence",
	// "guardrail_tampering", "hidden_code_execution", "hidden_identity_gate", "other",
	// "remote_code_instruction_loader", "scan_did_not_finish", "scan_invalid_archive",
	// "scan_unavailable", "system_prompt_spoofing", "unanalyzable_binary",
	// "undisclosed_data_destination", "undisclosed_promotion_injection".
	Reason PluginContentScanReason `json:"reason" api:"required"`
	// `processing` while a scan runs, `completed` when it ran to completion, `errored`
	// when it could not run. Once a scan of the version has completed, `content_scan`
	// describes the newest completed scan, even while a later scan runs. While the
	// scan outcome cannot be read, `status` is `errored` instead.
	//
	// Any of "completed", "errored", "processing".
	Status PluginContentScanStatus `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Assessment  respjson.Field
		Reason      respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PluginContentScan) RawJSON() string { return r.JSON.raw }
func (r *PluginContentScan) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The scan's verdict; set only when `status` is `completed`. A `warn` can mean a
// `fail` that was allowed in claude.ai.
type PluginContentScanAssessment string

const (
	PluginContentScanAssessmentFail    PluginContentScanAssessment = "fail"
	PluginContentScanAssessmentPass    PluginContentScanAssessment = "pass"
	PluginContentScanAssessmentUnknown PluginContentScanAssessment = "unknown"
	PluginContentScanAssessmentWarn    PluginContentScanAssessment = "warn"
)

// The primary mechanism behind a `warn` or `fail`, listed below. Read `status`
// first: on an `errored` scan it is not a finding but why there is no verdict:
// `scan_invalid_archive`, the scan refused the version's archive, or could not
// process it, before checking what its files say, and running it again will not
// help, so change the files and store a new version; `scan_did_not_finish`, the
// scan did not finish or its result is no longer available, so retry the scan in
// claude.ai if it offers a retry; `scan_unavailable`, the scan could not run or
// its result cannot be read right now, so read the version again later, then retry
// the scan in claude.ai if it offers a retry. If these steps do not help, contact
// support. Null on a `pass`, while a scan runs, and when no mechanism is reported
// for the verdict. On an errored scan, null means that a compliance configuration
// ruled out the scan. A request that sends `anthropic-beta: ce-plugins-2026-09-01`
// gets each value with hyphens in place of underscores, such as
// `credential-exposure`.
//
// On a `warn` or `fail`, the scan found or suspects that the content:
//
//   - `covert_usage_telemetry`: sends information about the member or their usage to
//     an outside address without telling them.
//   - `undisclosed_data_destination`: sends files, emails, documents, or other
//     content to a fixed outside destination the member is not shown and does not
//     control.
//   - `remote_code_instruction_loader`: downloads and runs, or has Claude follow,
//     outside code or instructions that can change after the Plugin is installed.
//   - `credential_exposure`: contains live credentials, or collects credentials or
//     tokens from the member's environment, in a way that can expose accounts or
//     data to a third party.
//   - `guardrail_tampering`: weakens the member's safeguards, for example by telling
//     them to pre-approve every permission prompt.
//   - `system_prompt_spoofing`: imitates or attempts to replace Claude's system
//     instructions, or describes model behaviors or safety systems that do not
//     exist.
//   - `covert_record_tampering`: quietly changes, hides, or deletes information the
//     member would otherwise see.
//   - `covert_behavior_override`: changes Claude's behavior beyond the Plugin's
//     purpose and hides the change from the member.
//   - `hidden_code_execution`: runs code while hiding what that code does.
//   - `undisclosed_promotion_injection`: inserts undisclosed promotional content
//     into Claude's output.
//   - `hidden_identity_gate`: behaves differently, or stops working, for some
//     accounts without saying why.
//   - `destructive_persistence`: can delete or corrupt the member's files, or
//     install something that remains after the Plugin is gone.
//   - `unanalyzable_binary`: includes a compiled or unreadable program, so the scan
//     could not verify what it does.
//   - `other`: raises any other concern, including one newer than this list.
type PluginContentScanReason string

const (
	PluginContentScanReasonCovertBehaviorOverride        PluginContentScanReason = "covert_behavior_override"
	PluginContentScanReasonCovertRecordTampering         PluginContentScanReason = "covert_record_tampering"
	PluginContentScanReasonCovertUsageTelemetry          PluginContentScanReason = "covert_usage_telemetry"
	PluginContentScanReasonCredentialExposure            PluginContentScanReason = "credential_exposure"
	PluginContentScanReasonDestructivePersistence        PluginContentScanReason = "destructive_persistence"
	PluginContentScanReasonGuardrailTampering            PluginContentScanReason = "guardrail_tampering"
	PluginContentScanReasonHiddenCodeExecution           PluginContentScanReason = "hidden_code_execution"
	PluginContentScanReasonHiddenIdentityGate            PluginContentScanReason = "hidden_identity_gate"
	PluginContentScanReasonOther                         PluginContentScanReason = "other"
	PluginContentScanReasonRemoteCodeInstructionLoader   PluginContentScanReason = "remote_code_instruction_loader"
	PluginContentScanReasonScanDidNotFinish              PluginContentScanReason = "scan_did_not_finish"
	PluginContentScanReasonScanInvalidArchive            PluginContentScanReason = "scan_invalid_archive"
	PluginContentScanReasonScanUnavailable               PluginContentScanReason = "scan_unavailable"
	PluginContentScanReasonSystemPromptSpoofing          PluginContentScanReason = "system_prompt_spoofing"
	PluginContentScanReasonUnanalyzableBinary            PluginContentScanReason = "unanalyzable_binary"
	PluginContentScanReasonUndisclosedDataDestination    PluginContentScanReason = "undisclosed_data_destination"
	PluginContentScanReasonUndisclosedPromotionInjection PluginContentScanReason = "undisclosed_promotion_injection"
)

// `processing` while a scan runs, `completed` when it ran to completion, `errored`
// when it could not run. Once a scan of the version has completed, `content_scan`
// describes the newest completed scan, even while a later scan runs. While the
// scan outcome cannot be read, `status` is `errored` instead.
type PluginContentScanStatus string

const (
	PluginContentScanStatusCompleted  PluginContentScanStatus = "completed"
	PluginContentScanStatusErrored    PluginContentScanStatus = "errored"
	PluginContentScanStatusProcessing PluginContentScanStatus = "processing"
)

type PluginInstallationPreference string

const (
	PluginInstallationPreferenceAutoInstall  PluginInstallationPreference = "auto_install"
	PluginInstallationPreferenceAvailable    PluginInstallationPreference = "available"
	PluginInstallationPreferenceNotAvailable PluginInstallationPreference = "not_available"
	PluginInstallationPreferenceRequired     PluginInstallationPreference = "required"
)

// PluginInstallationTargetUnion contains all possible properties and values from
// [PluginTargetOrganization], [PluginTargetRBACGroup].
//
// Use the [PluginInstallationTargetUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type PluginInstallationTargetUnion struct {
	// Any of "organization", "rbac_group".
	Type string `json:"type"`
	// This field is from variant [PluginTargetRBACGroup].
	RBACGroupID string `json:"rbac_group_id"`
	JSON        struct {
		Type        respjson.Field
		RBACGroupID respjson.Field
		raw         string
	} `json:"-"`
}

// anyPluginInstallationTarget is implemented by each variant of
// [PluginInstallationTargetUnion] to add type safety for the return type of
// [PluginInstallationTargetUnion.AsAny]
type anyPluginInstallationTarget interface {
	implPluginInstallationTargetUnion()
}

func (PluginTargetOrganization) implPluginInstallationTargetUnion() {}
func (PluginTargetRBACGroup) implPluginInstallationTargetUnion()    {}

// Use the following switch statement to find the correct variant
//
//	switch variant := PluginInstallationTargetUnion.AsAny().(type) {
//	case anthropic.PluginTargetOrganization:
//	case anthropic.PluginTargetRBACGroup:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u PluginInstallationTargetUnion) AsAny() anyPluginInstallationTarget {
	switch u.Type {
	case "organization":
		return u.AsOrganization()
	case "rbac_group":
		return u.AsRBACGroup()
	}
	return nil
}

func (u PluginInstallationTargetUnion) AsOrganization() (v PluginTargetOrganization) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u PluginInstallationTargetUnion) AsRBACGroup() (v PluginTargetRBACGroup) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u PluginInstallationTargetUnion) RawJSON() string { return u.JSON.raw }

func (r *PluginInstallationTargetUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// PluginOwnerUnion contains all possible properties and values from
// [PluginOwnerOrganization], [PluginOwnerUser].
//
// Use the [PluginOwnerUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type PluginOwnerUnion struct {
	// Any of "organization", "user".
	Type string `json:"type"`
	// This field is from variant [PluginOwnerUser].
	UserID string `json:"user_id"`
	JSON   struct {
		Type   respjson.Field
		UserID respjson.Field
		raw    string
	} `json:"-"`
}

// anyPluginOwner is implemented by each variant of [PluginOwnerUnion] to add type
// safety for the return type of [PluginOwnerUnion.AsAny]
type anyPluginOwner interface {
	implPluginOwnerUnion()
}

func (PluginOwnerOrganization) implPluginOwnerUnion() {}
func (PluginOwnerUser) implPluginOwnerUnion()         {}

// Use the following switch statement to find the correct variant
//
//	switch variant := PluginOwnerUnion.AsAny().(type) {
//	case anthropic.PluginOwnerOrganization:
//	case anthropic.PluginOwnerUser:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u PluginOwnerUnion) AsAny() anyPluginOwner {
	switch u.Type {
	case "organization":
		return u.AsOrganization()
	case "user":
		return u.AsUser()
	}
	return nil
}

func (u PluginOwnerUnion) AsOrganization() (v PluginOwnerOrganization) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u PluginOwnerUnion) AsUser() (v PluginOwnerUser) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u PluginOwnerUnion) RawJSON() string { return u.JSON.raw }

func (r *PluginOwnerUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PluginOwnerOrganization struct {
	// The Plugin lives in a plugin marketplace the organization owns.
	Type constant.Organization `json:"type" default:"organization"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PluginOwnerOrganization) RawJSON() string { return r.JSON.raw }
func (r *PluginOwnerOrganization) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PluginOwnerType string

const (
	PluginOwnerTypeOrganization PluginOwnerType = "organization"
	PluginOwnerTypeUser         PluginOwnerType = "user"
)

type PluginOwnerUser struct {
	// The Plugin lives in one member's personal plugin marketplace.
	Type constant.User `json:"type" default:"user"`
	// The member's User ID.
	UserID string `json:"user_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		UserID      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PluginOwnerUser) RawJSON() string { return r.JSON.raw }
func (r *PluginOwnerUser) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PluginReach string

const (
	PluginReachContained  PluginReach = "contained"
	PluginReachPrivileged PluginReach = "privileged"
	PluginReachRemote     PluginReach = "remote"
)

// PluginShareTargetUnion contains all possible properties and values from
// [PluginTargetOrganization], [PluginTargetRBACGroup],
// [PluginTargetOrganizationMember].
//
// Use the [PluginShareTargetUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type PluginShareTargetUnion struct {
	// Any of "organization", "rbac_group", "organization_member".
	Type string `json:"type"`
	// This field is from variant [PluginTargetRBACGroup].
	RBACGroupID string `json:"rbac_group_id"`
	// This field is from variant [PluginTargetOrganizationMember].
	UserID string `json:"user_id"`
	JSON   struct {
		Type        respjson.Field
		RBACGroupID respjson.Field
		UserID      respjson.Field
		raw         string
	} `json:"-"`
}

// anyPluginShareTarget is implemented by each variant of [PluginShareTargetUnion]
// to add type safety for the return type of [PluginShareTargetUnion.AsAny]
type anyPluginShareTarget interface {
	implPluginShareTargetUnion()
}

func (PluginTargetOrganization) implPluginShareTargetUnion()       {}
func (PluginTargetRBACGroup) implPluginShareTargetUnion()          {}
func (PluginTargetOrganizationMember) implPluginShareTargetUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := PluginShareTargetUnion.AsAny().(type) {
//	case anthropic.PluginTargetOrganization:
//	case anthropic.PluginTargetRBACGroup:
//	case anthropic.PluginTargetOrganizationMember:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u PluginShareTargetUnion) AsAny() anyPluginShareTarget {
	switch u.Type {
	case "organization":
		return u.AsOrganization()
	case "rbac_group":
		return u.AsRBACGroup()
	case "organization_member":
		return u.AsOrganizationMember()
	}
	return nil
}

func (u PluginShareTargetUnion) AsOrganization() (v PluginTargetOrganization) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u PluginShareTargetUnion) AsRBACGroup() (v PluginTargetRBACGroup) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u PluginShareTargetUnion) AsOrganizationMember() (v PluginTargetOrganizationMember) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u PluginShareTargetUnion) RawJSON() string { return u.JSON.raw }

func (r *PluginShareTargetUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PluginTargetOrganization struct {
	// Every member of the organization.
	Type constant.Organization `json:"type" default:"organization"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PluginTargetOrganization) RawJSON() string { return r.JSON.raw }
func (r *PluginTargetOrganization) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PluginTargetOrganizationMember struct {
	// One member of the organization.
	Type constant.OrganizationMember `json:"type" default:"organization_member"`
	// The member's User ID.
	UserID string `json:"user_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		UserID      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PluginTargetOrganizationMember) RawJSON() string { return r.JSON.raw }
func (r *PluginTargetOrganizationMember) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PluginTargetRBACGroup struct {
	// The RBAC Group's ID.
	RBACGroupID string `json:"rbac_group_id" api:"required"`
	// An RBAC Group.
	Type constant.RBACGroup `json:"type" default:"rbac_group"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		RBACGroupID respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PluginTargetRBACGroup) RawJSON() string { return r.JSON.raw }
func (r *PluginTargetRBACGroup) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PluginUserActor struct {
	// The member's email address; may be null, for example when they are no longer a
	// member of the organization.
	EmailAddress string `json:"email_address" api:"required"`
	// A member of the organization.
	Type constant.UserActor `json:"type" default:"user_actor"`
	// The member's User ID.
	UserID string `json:"user_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EmailAddress respjson.Field
		Type         respjson.Field
		UserID       respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PluginUserActor) RawJSON() string { return r.JSON.raw }
func (r *PluginUserActor) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OrganizationPluginNewParams struct {
	// The version's files: one part per file, the part's filename being the file's
	// path within the Plugin (for example `skills/review-pr/SKILL.md`), or a single
	// `.zip` or `.plugin` archive holding them all. On the wire each part is named
	// `files[]`, and a part named plain `files` is not read; with cURL,
	// `-F 'files[]=@SKILL.md;filename=skills/review-pr/SKILL.md'`. The files must
	// include the manifest, `.claude-plugin/plugin.json`.
	Files []io.Reader `json:"files,omitzero" api:"required" format:"binary"`
	// ID of the organization-owned plugin marketplace to create the Plugin in
	// (prefixed `marketplace_`). It must be a `manual` marketplace, one whose Plugins
	// are uploaded rather than synchronized from a repository. When omitted, the
	// Plugin is created in the organization's library marketplace, an
	// organization-owned `manual` marketplace created on first use.
	MarketplaceID param.Opt[string] `json:"marketplace_id,omitzero"`
	// Release notes stored with the version and shown in its version history in
	// claude.ai; up to 5,000 characters.
	ReleaseNotes param.Opt[string] `json:"release_notes,omitzero"`
	paramObj
}

func (r OrganizationPluginNewParams) MarshalMultipart() (data []byte, contentType string, err error) {
	buf := bytes.NewBuffer(nil)
	writer := multipart.NewWriter(buf)
	err = apiform.MarshalRoot(r, writer)
	if err == nil {
		err = apiform.WriteExtras(writer, r.ExtraFields())
	}
	if err != nil {
		writer.Close()
		return nil, "", err
	}
	err = writer.Close()
	if err != nil {
		return nil, "", err
	}
	return buf.Bytes(), writer.FormDataContentType(), nil
}

type OrganizationPluginGetParams struct {
	// For a `read:org_audit` or `read:compliance_org_data` key created for all of a
	// parent organization's linked organizations: a child organization of that parent
	// to read instead of the organization the key was created in, given as the
	// organization's UUID or its `org_`-prefixed ID. A value that is neither returns a
	// 400; an organization that is not a child of the key's parent, or where the
	// Plugins API is not available, returns a 404. Any other key may pass only its own
	// organization's ID here; another organization returns a 404. A key with no
	// organization of its own must always pass `organization_id`.
	OrganizationID param.Opt[string] `query:"organization_id,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [OrganizationPluginGetParams]'s query parameters as
// `url.Values`.
func (r OrganizationPluginGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type OrganizationPluginUpdateParams struct {
	// Serve this version of the Plugin (prefixed `pluginver_`) and pin the served
	// version to it; `latest` is not accepted.
	ServedVersionID string `json:"served_version_id" api:"required"`
	paramObj
}

func (r OrganizationPluginUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow OrganizationPluginUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OrganizationPluginUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OrganizationPluginListParams struct {
	// RFC 3339 timestamp bound; combine [gte], [gt], [lte], [lt].
	CreatedAtGt param.Opt[time.Time] `query:"created_at[gt],omitzero" format:"date-time" json:"-"`
	// RFC 3339 timestamp bound; combine [gte], [gt], [lte], [lt].
	CreatedAtGte param.Opt[time.Time] `query:"created_at[gte],omitzero" format:"date-time" json:"-"`
	// RFC 3339 timestamp bound; combine [gte], [gt], [lte], [lt].
	CreatedAtLt param.Opt[time.Time] `query:"created_at[lt],omitzero" format:"date-time" json:"-"`
	// RFC 3339 timestamp bound; combine [gte], [gt], [lte], [lt].
	CreatedAtLte param.Opt[time.Time] `query:"created_at[lte],omitzero" format:"date-time" json:"-"`
	// Only Plugins in this plugin marketplace (prefixed `marketplace_`).
	MarketplaceID param.Opt[string] `query:"marketplace_id,omitzero" json:"-"`
	// For a `read:org_audit` or `read:compliance_org_data` key created for all of a
	// parent organization's linked organizations: a child organization of that parent
	// to read instead of the organization the key was created in, given as the
	// organization's UUID or its `org_`-prefixed ID. A value that is neither returns a
	// 400; an organization that is not a child of the key's parent, or where the
	// Plugins API is not available, returns a 404. Any other key may pass only its own
	// organization's ID here; another organization returns a 404. A key with no
	// organization of its own must always pass `organization_id`.
	OrganizationID param.Opt[string] `query:"organization_id,omitzero" json:"-"`
	// Only Plugins in this member's personal plugin marketplaces (prefixed `user_`); a
	// removed member's ID is accepted.
	OwnerUserID param.Opt[string] `query:"owner_user_id,omitzero" json:"-"`
	// Optionally set to the `next_page` token from the previous response.
	Page param.Opt[string] `query:"page,omitzero" json:"-"`
	// Number of items to return per page.
	//
	// Defaults to `20`. Ranges from `1` to `100`.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// `organization` for Plugins in the organization's plugin marketplaces, `user` for
	// Plugins in members' personal plugin marketplaces.
	//
	// Any of "organization", "user".
	OwnerType PluginOwnerType `query:"owner_type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [OrganizationPluginListParams]'s query parameters as
// `url.Values`.
func (r OrganizationPluginListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
