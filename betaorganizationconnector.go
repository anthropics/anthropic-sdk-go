package anthropic

import (
	"context"
	"encoding/json"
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

// BetaOrganizationConnectorService contains methods and other services that help
// with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaOrganizationConnectorService] method instead.
type BetaOrganizationConnectorService struct {
	Options   []option.RequestOption
	RBACRoles BetaOrganizationConnectorRBACRoleService
}

// NewBetaOrganizationConnectorService generates a new service that applies the
// given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewBetaOrganizationConnectorService(opts ...option.RequestOption) (r BetaOrganizationConnectorService) {
	r = BetaOrganizationConnectorService{}
	r.Options = opts
	r.RBACRoles = NewBetaOrganizationConnectorRBACRoleService(opts...)
	return
}

// Retrieve one of the organization's Connectors by ID.
//
// A connector the organization has removed returns `404`.
//
// **Accepted credentials:** an Admin API key with the `read:connectors` or
// `read:org_audit` scope, or a Compliance Access Key with the
// `read:compliance_org_data` scope. That scope is accepted only while the
// Compliance API is enabled.
//
// Every request must include the beta header
// `anthropic-beta: ce-connectors-2026-09-16`. A request without it returns `404`,
// exactly as if the endpoint did not exist. The Connectors API is in beta and is
// available to Claude Enterprise organizations only. It is not available to Claude
// Platform (Claude Console) organizations, or to organizations with HIPAA
// readiness enabled.
func (r *BetaOrganizationConnectorService) Get(ctx context.Context, connectorID string, params BetaOrganizationConnectorGetParams, opts ...option.RequestOption) (res *BetaConnector, err error) {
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
	opts = append([]option.RequestOption{option.WithHeader("anthropic-beta", "ce-connectors-2026-09-16")}, opts...)
	if connectorID == "" {
		err = errors.New("missing required connector_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/connectors/%s", requestconfig.EscapePathSegment(connectorID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.connectors.retrieve", "/v1/organizations/connectors/{connector_id}", "organization_id"), requestconfig.WithSpanAttribute("anthropic.organization.connector.id", connectorID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// List the organization's Connectors, the most recently added first.
//
// A Connector is a remote MCP server the organization has added for its members:
// from the connector directory in claude.ai, as a custom connector by URL, by
// approving a Connector Request, or added by Anthropic (see `created_by`). A
// removed connector is not listed. `enabled` is the owner's on/off switch, and
// `tool_policies` are the most the owner lets members allow for each tool, with
// `*` as the connector-wide default. What each RBAC Role grants for a connector is
// on the List Connector RBAC Roles endpoint.
//
// **Accepted credentials:** an Admin API key with the `read:connectors` or
// `read:org_audit` scope, or a Compliance Access Key with the
// `read:compliance_org_data` scope. That scope is accepted only while the
// Compliance API is enabled.
//
// Every request must include the beta header
// `anthropic-beta: ce-connectors-2026-09-16`. A request without it returns `404`,
// exactly as if the endpoint did not exist. The Connectors API is in beta and is
// available to Claude Enterprise organizations only. It is not available to Claude
// Platform (Claude Console) organizations, or to organizations with HIPAA
// readiness enabled.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaTooManyConnectors] (HTTP 400)
func (r *BetaOrganizationConnectorService) List(ctx context.Context, params BetaOrganizationConnectorListParams, opts ...option.RequestOption) (res *pagination.PageCursor[BetaConnector], err error) {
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
	opts = append([]option.RequestOption{option.WithHeader("anthropic-beta", "ce-connectors-2026-09-16"), option.WithResponseInto(&raw)}, opts...)
	path := "v1/organizations/connectors"
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.connectors.list", "/v1/organizations/connectors", "created_at[gt]", "created_at[gte]", "created_at[lt]", "created_at[lte]", "directory_connector_ids", "enabled", "installation_source", "limit", "organization_id", "page"))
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

// List the organization's Connectors, the most recently added first.
//
// A Connector is a remote MCP server the organization has added for its members:
// from the connector directory in claude.ai, as a custom connector by URL, by
// approving a Connector Request, or added by Anthropic (see `created_by`). A
// removed connector is not listed. `enabled` is the owner's on/off switch, and
// `tool_policies` are the most the owner lets members allow for each tool, with
// `*` as the connector-wide default. What each RBAC Role grants for a connector is
// on the List Connector RBAC Roles endpoint.
//
// **Accepted credentials:** an Admin API key with the `read:connectors` or
// `read:org_audit` scope, or a Compliance Access Key with the
// `read:compliance_org_data` scope. That scope is accepted only while the
// Compliance API is enabled.
//
// Every request must include the beta header
// `anthropic-beta: ce-connectors-2026-09-16`. A request without it returns `404`,
// exactly as if the endpoint did not exist. The Connectors API is in beta and is
// available to Claude Enterprise organizations only. It is not available to Claude
// Platform (Claude Console) organizations, or to organizations with HIPAA
// readiness enabled.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaTooManyConnectors] (HTTP 400)
func (r *BetaOrganizationConnectorService) ListAutoPaging(ctx context.Context, params BetaOrganizationConnectorListParams, opts ...option.RequestOption) *pagination.PageCursorAutoPager[BetaConnector] {
	return pagination.NewPageCursorAutoPager(r.List(ctx, params, opts...))
}

// A remote MCP server the organization has added. `enabled` is false exactly when
// `tool_policies` has a `*` entry of `blocked`, and `installation_source` is
// `directory` exactly when `directory_connector` is set.
type BetaConnector struct {
	// Tagged ID of the connector (`mcpsrv_` prefix).
	ID string `json:"id" api:"required"`
	// RFC 3339 datetime string: when the organization added the connector.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Who added the connector: a `user_actor` for a member, an `api_actor` for an
	// Admin API key, or a `system_actor` for an automated Anthropic process (see its
	// `service`). null when this is not known: a connector at the URL of one of the
	// default connectors Anthropic adds to organizations, added before 2026-07-01 UTC,
	// when either Anthropic or a member may have added it; or, rarely, one added by an
	// account that no longer exists. A `user_actor`'s `name` and `email_address` are
	// null once the person has left the organization or deleted their account.
	CreatedBy BetaConnectorCreatedByUnion `json:"created_by" api:"required"`
	// The directory listing the connector was added from; null for a custom connector.
	DirectoryConnector BetaDirectoryConnector `json:"directory_connector" api:"required"`
	// The owner's on/off switch: false exactly when `tool_policies` has a `*` entry of
	// `blocked`.
	Enabled bool `json:"enabled" api:"required"`
	// `directory` when added from a directory listing, otherwise `custom`.
	//
	// Any of "custom", "directory".
	InstallationSource BetaConnectorInstallationSource `json:"installation_source" api:"required"`
	// Whether managed sign-in through the organization's identity provider is on.
	ManagedAuth bool `json:"managed_auth" api:"required"`
	// Display name; null when it cannot currently be read.
	Name string `json:"name" api:"required"`
	// The most the owner lets members allow for each tool. A tool without an entry is
	// unrestricted; `*` comes first, then entries by `tool_name`, each name once.
	ToolPolicies []BetaConnectorToolPolicy `json:"tool_policies" api:"required"`
	// Object type. Always `connector`.
	Type constant.Connector `json:"type" default:"connector"`
	// RFC 3339 datetime string: when the connector's name, URL or other settings last
	// changed. Setting a tool restriction alone does not change it.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// Who last changed the connector's own settings; null until someone has, or when
	// the last change was Anthropic's. A `user_actor`'s `name` and `email_address`
	// follow the same rule as on `created_by`.
	UpdatedBy BetaConnectorUpdatedByUnion `json:"updated_by" api:"required"`
	// The origin (scheme://host[:port]) of the connector's URL, never its path or
	// query; null when the stored URL has no publishable origin.
	URL string `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                 respjson.Field
		CreatedAt          respjson.Field
		CreatedBy          respjson.Field
		DirectoryConnector respjson.Field
		Enabled            respjson.Field
		InstallationSource respjson.Field
		ManagedAuth        respjson.Field
		Name               respjson.Field
		ToolPolicies       respjson.Field
		Type               respjson.Field
		UpdatedAt          respjson.Field
		UpdatedBy          respjson.Field
		URL                respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaConnector) RawJSON() string { return r.JSON.raw }
func (r *BetaConnector) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who added the connector: a `user_actor` for a member, an `api_actor` for an
// Admin API key, or a `system_actor` for an automated Anthropic process (see its
// `service`). null when this is not known: a connector at the URL of one of the
// default connectors Anthropic adds to organizations, added before 2026-07-01 UTC,
// when either Anthropic or a member may have added it; or, rarely, one added by an
// account that no longer exists. A `user_actor`'s `name` and `email_address` are
// null once the person has left the organization or deleted their account.
//
// BetaConnectorCreatedByUnion contains all possible properties and values from
// [BetaConnectorUserActor], [BetaConnectorAPIActor], [BetaConnectorSystemActor].
//
// Use the [BetaConnectorCreatedByUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaConnectorCreatedByUnion struct {
	// This field is from variant [BetaConnectorUserActor].
	EmailAddress string `json:"email_address"`
	// This field is from variant [BetaConnectorUserActor].
	Name string `json:"name"`
	// Any of "user_actor", "api_actor", "system_actor".
	Type string `json:"type"`
	// This field is from variant [BetaConnectorUserActor].
	UserID string `json:"user_id"`
	// This field is from variant [BetaConnectorAPIActor].
	APIKeyID string `json:"api_key_id"`
	// This field is from variant [BetaConnectorSystemActor].
	Service string `json:"service"`
	JSON    struct {
		EmailAddress respjson.Field
		Name         respjson.Field
		Type         respjson.Field
		UserID       respjson.Field
		APIKeyID     respjson.Field
		Service      respjson.Field
		raw          string
	} `json:"-"`
}

// anyBetaConnectorCreatedBy is implemented by each variant of
// [BetaConnectorCreatedByUnion] to add type safety for the return type of
// [BetaConnectorCreatedByUnion.AsAny]
type anyBetaConnectorCreatedBy interface {
	implBetaConnectorCreatedByUnion()
}

func (BetaConnectorUserActor) implBetaConnectorCreatedByUnion()   {}
func (BetaConnectorAPIActor) implBetaConnectorCreatedByUnion()    {}
func (BetaConnectorSystemActor) implBetaConnectorCreatedByUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaConnectorCreatedByUnion.AsAny().(type) {
//	case anthropic.BetaConnectorUserActor:
//	case anthropic.BetaConnectorAPIActor:
//	case anthropic.BetaConnectorSystemActor:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaConnectorCreatedByUnion) AsAny() anyBetaConnectorCreatedBy {
	switch u.Type {
	case "user_actor":
		return u.AsUserActor()
	case "api_actor":
		return u.AsAPIActor()
	case "system_actor":
		return u.AsSystemActor()
	}
	return nil
}

func (u BetaConnectorCreatedByUnion) AsUserActor() (v BetaConnectorUserActor) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaConnectorCreatedByUnion) AsAPIActor() (v BetaConnectorAPIActor) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaConnectorCreatedByUnion) AsSystemActor() (v BetaConnectorSystemActor) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaConnectorCreatedByUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaConnectorCreatedByUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `directory` when added from a directory listing, otherwise `custom`.
type BetaConnectorInstallationSource string

const (
	BetaConnectorInstallationSourceCustom    BetaConnectorInstallationSource = "custom"
	BetaConnectorInstallationSourceDirectory BetaConnectorInstallationSource = "directory"
)

// Who last changed the connector's own settings; null until someone has, or when
// the last change was Anthropic's. A `user_actor`'s `name` and `email_address`
// follow the same rule as on `created_by`.
//
// BetaConnectorUpdatedByUnion contains all possible properties and values from
// [BetaConnectorUserActor], [BetaConnectorAPIActor].
//
// Use the [BetaConnectorUpdatedByUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaConnectorUpdatedByUnion struct {
	// This field is from variant [BetaConnectorUserActor].
	EmailAddress string `json:"email_address"`
	// This field is from variant [BetaConnectorUserActor].
	Name string `json:"name"`
	// Any of "user_actor", "api_actor".
	Type string `json:"type"`
	// This field is from variant [BetaConnectorUserActor].
	UserID string `json:"user_id"`
	// This field is from variant [BetaConnectorAPIActor].
	APIKeyID string `json:"api_key_id"`
	JSON     struct {
		EmailAddress respjson.Field
		Name         respjson.Field
		Type         respjson.Field
		UserID       respjson.Field
		APIKeyID     respjson.Field
		raw          string
	} `json:"-"`
}

// anyBetaConnectorUpdatedBy is implemented by each variant of
// [BetaConnectorUpdatedByUnion] to add type safety for the return type of
// [BetaConnectorUpdatedByUnion.AsAny]
type anyBetaConnectorUpdatedBy interface {
	implBetaConnectorUpdatedByUnion()
}

func (BetaConnectorUserActor) implBetaConnectorUpdatedByUnion() {}
func (BetaConnectorAPIActor) implBetaConnectorUpdatedByUnion()  {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaConnectorUpdatedByUnion.AsAny().(type) {
//	case anthropic.BetaConnectorUserActor:
//	case anthropic.BetaConnectorAPIActor:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaConnectorUpdatedByUnion) AsAny() anyBetaConnectorUpdatedBy {
	switch u.Type {
	case "user_actor":
		return u.AsUserActor()
	case "api_actor":
		return u.AsAPIActor()
	}
	return nil
}

func (u BetaConnectorUpdatedByUnion) AsUserActor() (v BetaConnectorUserActor) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaConnectorUpdatedByUnion) AsAPIActor() (v BetaConnectorAPIActor) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaConnectorUpdatedByUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaConnectorUpdatedByUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Admin API key that acted, identified by its ID.
type BetaConnectorAPIActor struct {
	// Tagged ID of the API key (`apikey_` prefix).
	APIKeyID string `json:"api_key_id" api:"required"`
	// Actor type. Always `api_actor`.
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
func (r BetaConnectorAPIActor) RawJSON() string { return r.JSON.raw }
func (r *BetaConnectorAPIActor) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An automated Anthropic process, acting without a member or an API key.
type BetaConnectorSystemActor struct {
	// Which Anthropic process acted: `default-connectors`, which adds an
	// organization's default connectors, or `connector-migration`, which turned the
	// organization's earlier Google integrations (Gmail, Google Calendar, Google
	// Drive) into connectors. Always set on a Connector.
	Service string `json:"service" api:"required"`
	// Actor type. Always `system_actor`.
	Type constant.SystemActor `json:"type" default:"system_actor"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Service     respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaConnectorSystemActor) RawJSON() string { return r.JSON.raw }
func (r *BetaConnectorSystemActor) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The most that members may allow for one tool, set by an owner. The `*` entry
// applies to tools without their own entry.
type BetaConnectorToolPolicy struct {
	// The most a member may choose for the tool: `allow` (Claude calls it without
	// asking), `ask` (the member approves each call) or `blocked` (the tool cannot be
	// used).
	//
	// Any of "allow", "ask", "blocked".
	MaxPermission BetaConnectorToolPolicyMaxPermission `json:"max_permission" api:"required"`
	// The tool's name, or `*` for the connector-wide default.
	ToolName string `json:"tool_name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MaxPermission respjson.Field
		ToolName      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaConnectorToolPolicy) RawJSON() string { return r.JSON.raw }
func (r *BetaConnectorToolPolicy) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The most a member may choose for the tool: `allow` (Claude calls it without
// asking), `ask` (the member approves each call) or `blocked` (the tool cannot be
// used).
type BetaConnectorToolPolicyMaxPermission string

const (
	BetaConnectorToolPolicyMaxPermissionAllow   BetaConnectorToolPolicyMaxPermission = "allow"
	BetaConnectorToolPolicyMaxPermissionAsk     BetaConnectorToolPolicyMaxPermission = "ask"
	BetaConnectorToolPolicyMaxPermissionBlocked BetaConnectorToolPolicyMaxPermission = "blocked"
)

// A member of the organization, by identity only: their user ID, name and email
// address.
type BetaConnectorUserActor struct {
	// The member's email address; null if the account was deleted.
	EmailAddress string `json:"email_address" api:"required"`
	// The member's full name; null if not set or the account was deleted.
	Name string `json:"name" api:"required"`
	// Actor type. Always `user_actor`.
	Type constant.UserActor `json:"type" default:"user_actor"`
	// Tagged ID of the user (`user_` prefix).
	UserID string `json:"user_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EmailAddress respjson.Field
		Name         respjson.Field
		Type         respjson.Field
		UserID       respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaConnectorUserActor) RawJSON() string { return r.JSON.raw }
func (r *BetaConnectorUserActor) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A connector's listing in the connector directory, embedded to identify a
// Connector Request, a Connector Request Block or the listing a Connector was
// added from. Not a resource of this API.
type BetaDirectoryConnector struct {
	// Tagged ID of the directory listing (`mcpd_` prefix). The same for every
	// organization; distinct from the `mcpsrv_` ID an organization's enabled connector
	// has.
	ID string `json:"id" api:"required"`
	// The listing's one-line description; null when the listing gives none, or once
	// delisted.
	Description string `json:"description" api:"required"`
	// The listing's page in the connector directory on claude.ai; null when the
	// listing has no page yet, or once delisted.
	DirectoryURL string `json:"directory_url" api:"required"`
	// The listing's display name as members see it; when the directory no longer lists
	// the connector, the name it last gave it, or null.
	Name string `json:"name" api:"required"`
	// Object type. Always `directory_connector`.
	Type constant.DirectoryConnector `json:"type" default:"directory_connector"`
	// The origin (scheme://host[:port]) of the server's URL, never its path or query;
	// null when the listing has no fixed URL (none, or one chosen at enable time), or
	// once delisted.
	URL string `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		Description  respjson.Field
		DirectoryURL respjson.Field
		Name         respjson.Field
		Type         respjson.Field
		URL          respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaDirectoryConnector) RawJSON() string { return r.JSON.raw }
func (r *BetaDirectoryConnector) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaOrganizationConnectorGetParams struct {
	// For a `read:compliance_org_data` or `read:org_audit` key created for all of a
	// parent organization's linked organizations: a child organization of that parent
	// to read instead of the organization the key was created in, given as the
	// organization's UUID or its `org_`-prefixed ID. A value that is neither returns a
	// 400; an organization that is not a child of the key's parent, or where the
	// Connectors API is not available, returns a 404. Any other key may pass only its
	// own organization's ID here; another organization returns a 404. A key with no
	// organization of its own must always pass `organization_id`.
	OrganizationID param.Opt[string] `query:"organization_id,omitzero" json:"-"`
	// This endpoint is in beta: requests must send `ce-connectors-2026-09-16` in this
	// header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BetaOrganizationConnectorGetParams]'s query parameters as
// `url.Values`.
func (r BetaOrganizationConnectorGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type BetaOrganizationConnectorListParams struct {
	// RFC 3339 timestamp bound; combine [gte], [gt], [lte], [lt].
	CreatedAtGt param.Opt[time.Time] `query:"created_at[gt],omitzero" format:"date-time" json:"-"`
	// RFC 3339 timestamp bound; combine [gte], [gt], [lte], [lt].
	CreatedAtGte param.Opt[time.Time] `query:"created_at[gte],omitzero" format:"date-time" json:"-"`
	// RFC 3339 timestamp bound; combine [gte], [gt], [lte], [lt].
	CreatedAtLt param.Opt[time.Time] `query:"created_at[lt],omitzero" format:"date-time" json:"-"`
	// RFC 3339 timestamp bound; combine [gte], [gt], [lte], [lt].
	CreatedAtLte param.Opt[time.Time] `query:"created_at[lte],omitzero" format:"date-time" json:"-"`
	// Only connectors whose `enabled` switch has this value.
	Enabled param.Opt[bool] `query:"enabled,omitzero" json:"-"`
	// For a `read:compliance_org_data` or `read:org_audit` key created for all of a
	// parent organization's linked organizations: a child organization of that parent
	// to read instead of the organization the key was created in, given as the
	// organization's UUID or its `org_`-prefixed ID. A value that is neither returns a
	// 400; an organization that is not a child of the key's parent, or where the
	// Connectors API is not available, returns a 404. Any other key may pass only its
	// own organization's ID here; another organization returns a 404. A key with no
	// organization of its own must always pass `organization_id`.
	OrganizationID param.Opt[string] `query:"organization_id,omitzero" json:"-"`
	// Opaque cursor from a previous response's `next_page`.
	Page param.Opt[string] `query:"page,omitzero" json:"-"`
	// Page size; default 20, max 100.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Only connectors added from these directory listings (prefixed `mcpd_`); at
	// most 100.
	DirectoryConnectorIDs []string `query:"directory_connector_ids,omitzero" json:"-"`
	// Only connectors added this way: `directory` or `custom`.
	//
	// Any of "custom", "directory".
	InstallationSource BetaOrganizationConnectorListParamsInstallationSource `query:"installation_source,omitzero" json:"-"`
	// This endpoint is in beta: requests must send `ce-connectors-2026-09-16` in this
	// header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BetaOrganizationConnectorListParams]'s query parameters as
// `url.Values`.
func (r BetaOrganizationConnectorListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only connectors added this way: `directory` or `custom`.
type BetaOrganizationConnectorListParamsInstallationSource string

const (
	BetaOrganizationConnectorListParamsInstallationSourceCustom    BetaOrganizationConnectorListParamsInstallationSource = "custom"
	BetaOrganizationConnectorListParamsInstallationSourceDirectory BetaOrganizationConnectorListParamsInstallationSource = "directory"
)
