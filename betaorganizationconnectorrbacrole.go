package anthropic

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/apijson"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/apiquery"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/pagination"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/respjson"
	"github.com/anthropics/anthropic-sdk-go/v2/shared/constant"
)

// BetaOrganizationConnectorRBACRoleService contains methods and other services
// that help with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaOrganizationConnectorRBACRoleService] method instead.
type BetaOrganizationConnectorRBACRoleService struct {
	Options []option.RequestOption
}

// NewBetaOrganizationConnectorRBACRoleService generates a new service that applies
// the given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewBetaOrganizationConnectorRBACRoleService(opts ...option.RequestOption) (r BetaOrganizationConnectorRBACRoleService) {
	r = BetaOrganizationConnectorRBACRoleService{}
	r.Options = opts
	return
}

// List what each of the organization's RBAC Roles grants for one Connector.
//
// There is one entry per RBAC Role the organization has, whether or not the role
// grants the connector, in the order the List RBAC Roles endpoint returns the
// roles. RBAC Roles limit only members whose organization role is `managed`. Such
// a member may use the connector when any RBAC Role they hold grants it, and the
// Connector's `enabled` switch and `tool_policies` still apply. An organization
// with no RBAC Roles gets an empty list. Read a role's `display_name` with the Get
// RBAC Role endpoint, which needs its own scopes.
//
// An entry's `permission` is `unknown` when this endpoint did not determine that
// role's access, because the role holds more permissions than this endpoint reads
// or was no longer found when its permissions were read. Do not read `unknown` as
// `blocked`. Read the page again, and if the value persists, list that role's
// permissions with the List RBAC Role Permissions endpoint, which needs one of its
// own scopes, such as `read:org_audit`.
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
func (r *BetaOrganizationConnectorRBACRoleService) List(ctx context.Context, connectorID string, params BetaOrganizationConnectorRBACRoleListParams, opts ...option.RequestOption) (res *pagination.PageCursor[BetaConnectorRBACRole], err error) {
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
	if connectorID == "" {
		err = errors.New("missing required connector_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/connectors/%s/rbac_roles", requestconfig.EscapePathSegment(connectorID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.connectors.rbac_roles.list", "/v1/organizations/connectors/{connector_id}/rbac_roles", "limit", "organization_id", "page"), requestconfig.WithSpanAttribute("anthropic.organization.connector.id", connectorID))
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

// List what each of the organization's RBAC Roles grants for one Connector.
//
// There is one entry per RBAC Role the organization has, whether or not the role
// grants the connector, in the order the List RBAC Roles endpoint returns the
// roles. RBAC Roles limit only members whose organization role is `managed`. Such
// a member may use the connector when any RBAC Role they hold grants it, and the
// Connector's `enabled` switch and `tool_policies` still apply. An organization
// with no RBAC Roles gets an empty list. Read a role's `display_name` with the Get
// RBAC Role endpoint, which needs its own scopes.
//
// An entry's `permission` is `unknown` when this endpoint did not determine that
// role's access, because the role holds more permissions than this endpoint reads
// or was no longer found when its permissions were read. Do not read `unknown` as
// `blocked`. Read the page again, and if the value persists, list that role's
// permissions with the List RBAC Role Permissions endpoint, which needs one of its
// own scopes, such as `read:org_audit`.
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
func (r *BetaOrganizationConnectorRBACRoleService) ListAutoPaging(ctx context.Context, connectorID string, params BetaOrganizationConnectorRBACRoleListParams, opts ...option.RequestOption) *pagination.PageCursorAutoPager[BetaConnectorRBACRole] {
	return pagination.NewPageCursorAutoPager(r.List(ctx, connectorID, params, opts...))
}

// One of the organization's RBAC Roles paired with what it grants for the
// connector. RBAC Roles limit only members whose organization role is `managed`,
// who can use the connector when any RBAC Role they hold grants it, and the
// connector's `enabled` switch and `tool_policies` still apply.
type BetaConnectorRBACRole struct {
	// Tagged ID of the connector (`mcpsrv_` prefix).
	ConnectorID string `json:"connector_id" api:"required"`
	// null when `permission` is `blocked` or `unknown`; otherwise `connector` when a
	// tool-access grant of the role is on this connector or one of its tools, and
	// `all_connectors` when only the role's grant on all connectors grants it. It says
	// where a grant exists, not which grant set the level.
	//
	// Any of "all_connectors", "connector".
	GrantedVia BetaConnectorRBACRoleGrantedVia `json:"granted_via" api:"required"`
	// `allow` (members need not approve each tool call), `ask` (members approve tool
	// calls), `blocked` (the role does not grant the connector), `custom` (the role
	// grants some of the connector's tools individually) or `unknown` (this endpoint
	// did not read the role's grants, because the role holds more permissions than
	// this endpoint reads or was no longer found when its grants were read; list them
	// with the List RBAC Role Permissions endpoint).
	//
	// Any of "allow", "ask", "blocked", "custom", "unknown".
	Permission BetaConnectorRBACRolePermission `json:"permission" api:"required"`
	// Tagged ID of the RBAC Role (`rbac_role_` prefix), as the RBAC Roles endpoints
	// list it.
	RBACRoleID string `json:"rbac_role_id" api:"required"`
	// Object type. Always `connector_rbac_role`.
	Type constant.ConnectorRBACRole `json:"type" default:"connector_rbac_role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConnectorID respjson.Field
		GrantedVia  respjson.Field
		Permission  respjson.Field
		RBACRoleID  respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaConnectorRBACRole) RawJSON() string { return r.JSON.raw }
func (r *BetaConnectorRBACRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// null when `permission` is `blocked` or `unknown`; otherwise `connector` when a
// tool-access grant of the role is on this connector or one of its tools, and
// `all_connectors` when only the role's grant on all connectors grants it. It says
// where a grant exists, not which grant set the level.
type BetaConnectorRBACRoleGrantedVia string

const (
	BetaConnectorRBACRoleGrantedViaAllConnectors BetaConnectorRBACRoleGrantedVia = "all_connectors"
	BetaConnectorRBACRoleGrantedViaConnector     BetaConnectorRBACRoleGrantedVia = "connector"
)

// `allow` (members need not approve each tool call), `ask` (members approve tool
// calls), `blocked` (the role does not grant the connector), `custom` (the role
// grants some of the connector's tools individually) or `unknown` (this endpoint
// did not read the role's grants, because the role holds more permissions than
// this endpoint reads or was no longer found when its grants were read; list them
// with the List RBAC Role Permissions endpoint).
type BetaConnectorRBACRolePermission string

const (
	BetaConnectorRBACRolePermissionAllow   BetaConnectorRBACRolePermission = "allow"
	BetaConnectorRBACRolePermissionAsk     BetaConnectorRBACRolePermission = "ask"
	BetaConnectorRBACRolePermissionBlocked BetaConnectorRBACRolePermission = "blocked"
	BetaConnectorRBACRolePermissionCustom  BetaConnectorRBACRolePermission = "custom"
	BetaConnectorRBACRolePermissionUnknown BetaConnectorRBACRolePermission = "unknown"
)

type BetaOrganizationConnectorRBACRoleListParams struct {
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
	// This endpoint is in beta: requests must send `ce-connectors-2026-09-16` in this
	// header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BetaOrganizationConnectorRBACRoleListParams]'s query
// parameters as `url.Values`.
func (r BetaOrganizationConnectorRBACRoleListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
