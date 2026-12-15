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

// BetaOrganizationConnectorRequestService contains methods and other services that
// help with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaOrganizationConnectorRequestService] method instead.
type BetaOrganizationConnectorRequestService struct {
	Options    []option.RequestOption
	Requesters BetaOrganizationConnectorRequestRequesterService
}

// NewBetaOrganizationConnectorRequestService generates a new service that applies
// the given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewBetaOrganizationConnectorRequestService(opts ...option.RequestOption) (r BetaOrganizationConnectorRequestService) {
	r = BetaOrganizationConnectorRequestService{}
	r.Options = opts
	r.Requesters = NewBetaOrganizationConnectorRequestRequesterService(opts...)
	return
}

// Retrieve the organization's Connector Request for one directory connector.
//
// Returns `404` when no current member of the organization has asked for the
// connector.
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
//   - [ErrorCodeBetaTooManyConnectorRequests] (HTTP 400)
func (r *BetaOrganizationConnectorRequestService) Get(ctx context.Context, directoryConnectorID string, params BetaOrganizationConnectorRequestGetParams, opts ...option.RequestOption) (res *BetaConnectorRequest, err error) {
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
	if directoryConnectorID == "" {
		err = errors.New("missing required directory_connector_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/connector_requests/%s", requestconfig.EscapePathSegment(directoryConnectorID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.connector_requests.retrieve", "/v1/organizations/connector_requests/{directory_connector_id}", "organization_id"), requestconfig.WithSpanAttribute("anthropic.organization.connector_request.id", directoryConnectorID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// List the organization's Connector Requests, the most recently requested first.
//
// A Connector Request gathers the requests that the organization's members make,
// in claude.ai's connector directory, for one connector. There is one per
// directory connector that a current member has asked for, identified by
// `directory_connector.id`, with no ID of its own. Its `status` is `pending` while
// any member is waiting for a decision, and otherwise reports the most recent
// decision, made through this API or by an owner in claude.ai. When a member asks
// again after a decision, the same Connector Request returns to `pending`. Only
// current members' requests count: when a member leaves, their requests stop
// counting, and a Connector Request with no requester left is no longer returned.
//
// Filters combine, and apply again on every page, so a Connector Request decided
// while you page through `status[]=pending` drops out of later pages, and one
// asked for again while you page can appear twice or be skipped. A recent decision
// or block change, made through this API or in claude.ai, may not show in reads
// right away.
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
//   - [ErrorCodeBetaTooManyConnectorRequests] (HTTP 400)
func (r *BetaOrganizationConnectorRequestService) List(ctx context.Context, params BetaOrganizationConnectorRequestListParams, opts ...option.RequestOption) (res *pagination.PageCursor[BetaConnectorRequest], err error) {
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
	path := "v1/organizations/connector_requests"
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.connector_requests.list", "/v1/organizations/connector_requests", "actor_ids", "directory_connector_ids", "limit", "organization_id", "page", "status"))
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

// List the organization's Connector Requests, the most recently requested first.
//
// A Connector Request gathers the requests that the organization's members make,
// in claude.ai's connector directory, for one connector. There is one per
// directory connector that a current member has asked for, identified by
// `directory_connector.id`, with no ID of its own. Its `status` is `pending` while
// any member is waiting for a decision, and otherwise reports the most recent
// decision, made through this API or by an owner in claude.ai. When a member asks
// again after a decision, the same Connector Request returns to `pending`. Only
// current members' requests count: when a member leaves, their requests stop
// counting, and a Connector Request with no requester left is no longer returned.
//
// Filters combine, and apply again on every page, so a Connector Request decided
// while you page through `status[]=pending` drops out of later pages, and one
// asked for again while you page can appear twice or be skipped. A recent decision
// or block change, made through this API or in claude.ai, may not show in reads
// right away.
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
//   - [ErrorCodeBetaTooManyConnectorRequests] (HTTP 400)
func (r *BetaOrganizationConnectorRequestService) ListAutoPaging(ctx context.Context, params BetaOrganizationConnectorRequestListParams, opts ...option.RequestOption) *pagination.PageCursorAutoPager[BetaConnectorRequest] {
	return pagination.NewPageCursorAutoPager(r.List(ctx, params, opts...))
}

// Approve the organization's Connector Request for one directory connector: enable
// the connector for the organization and approve every member waiting on it.
//
// The connector is enabled exactly as when an owner enables it in claude.ai with
// no options: under the listing's name and URL, without managed sign-in, and with
// no RBAC Role assignment, so members whose role grants all connectors can use it
// at once. Every waiting member is approved, with this key as `resolved_by` and
// one new `resolution_id`, any Connector Request Block on the connector is
// removed, and the returned Connector Request's `connector_id` is the enabled
// Connector's ID. If the organization already has a Connector for the listing,
// nothing is created and the members are approved against it.
//
// The call is accepted while the Connector Request is `pending` or `approved`.
// While it is `approved` and the organization still has the Connector, the call
// enables nothing and only removes any block. While it is `denied`, the call
// returns a `400` with error code `connector_request_denied`, because enabling a
// connector with nobody waiting would leave the status `denied`. Enable the
// connector in claude.ai's settings instead, or remove any Connector Request Block
// and approve after a member asks again.
//
// Some connectors cannot be enabled through this API while the organization has no
// Connector for the listing, and return a `400`: one that needs input at enable
// time that only claude.ai's settings can take (`connector_requires_setup`, whose
// `details.setup` says which input), one the organization enabled earlier and has
// since removed (`connector_previously_removed`), any connector while the
// organization must accept legal terms each time it enables one
// (`legal_attestation_required`), and one that cannot be enabled in claude.ai
// either (`connector_unavailable`). In the first three cases an owner can enable
// the connector in claude.ai, which approves this request; in the last, deny the
// request so that the members waiting on it are answered. Approvals that enable a
// connector are also rate limited for each organization, beyond the Admin API's
// request limits, and a `429` means nothing changed.
//
// Approving is done in steps that each take effect on their own. A `503` means the
// call may have stopped part of the way: a Connector it enabled stays enabled,
// members it approved stay approved, and repeating the call finishes it. A `503`
// with error code `block_not_removed` means that everything but removing the block
// was done. Repeat the call, or delete the Connector Request Block, to finish.
//
// **Accepted credentials:** an Admin API key with the `write:connector_requests`
// scope.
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
//   - [ErrorCodeCMEKKeyDisabled] (HTTP 400)
//   - [ErrorCodeBetaConnectorPreviouslyRemoved] (HTTP 400)
//   - [ErrorCodeBetaConnectorRequestDenied] (HTTP 400)
//   - [ErrorCodeBetaConnectorRequiresSetup] (HTTP 400)
//   - [ErrorCodeBetaConnectorUnavailable] (HTTP 400)
//   - [ErrorCodeBetaLegalAttestationRequired] (HTTP 400)
//   - [ErrorCodeBetaTooManyConnectorRequests] (HTTP 400)
//   - [ErrorCodeSandboxEgressRestricted] (HTTP 403)
//   - [ErrorCodeBetaBlockNotRemoved] (HTTP 503)
func (r *BetaOrganizationConnectorRequestService) Approve(ctx context.Context, directoryConnectorID string, body BetaOrganizationConnectorRequestApproveParams, opts ...option.RequestOption) (res *BetaConnectorRequest, err error) {
	opts = slices.Clip(opts)
	if len(body.Betas) > 0 {
		headerValues := make([]string, len(body.Betas))
		for i, v := range body.Betas {
			headerValues[i] = fmt.Sprintf("%v", v)
		}
		opts = append(opts, requestconfig.RequestOptionFunc(func(cfg *requestconfig.RequestConfig) error {
			cfg.Request.Header.Set("anthropic-beta", strings.Join(append(headerValues, cfg.Request.Header.Values("anthropic-beta")...), ","))
			return nil
		}))
	}
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("anthropic-beta", "ce-connectors-2026-09-16")}, opts...)
	if directoryConnectorID == "" {
		err = errors.New("missing required directory_connector_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/connector_requests/%s/approve", requestconfig.EscapePathSegment(directoryConnectorID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.connector_requests.approve", "/v1/organizations/connector_requests/{directory_connector_id}/approve"), requestconfig.WithSpanAttribute("anthropic.organization.connector_request.id", directoryConnectorID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Deny the organization's Connector Request for one directory connector: every
// member waiting on it is denied, and with `block` the connector is also blocked,
// so that members can no longer ask for it.
//
// The denial uses this key as `resolved_by` and one new `resolution_id`. Members
// are not emailed, and claude.ai shows them the outcome. The call is also accepted
// as a retry while the Connector Request is `denied`, and then sets the block if
// `block` is true and no block is set yet. While the Connector Request is
// `approved`, the call returns a `400` with error code
// `connector_request_approved`. Set a Connector Request Block instead if members
// should not be able to ask for the connector again.
//
// Denying is done in steps that each take effect on their own. A `503` means the
// call may have stopped part of the way: members it denied stay denied, and
// repeating the call finishes it. A `503` with error code `block_not_recorded`
// means that the members were denied but the block was not recorded. Repeat the
// call to finish.
//
// **Accepted credentials:** an Admin API key with the `write:connector_requests`
// scope.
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
//   - [ErrorCodeBetaConnectorRequestApproved] (HTTP 400)
//   - [ErrorCodeBetaTooManyConnectorRequests] (HTTP 400)
//   - [ErrorCodeSandboxEgressRestricted] (HTTP 403)
//   - [ErrorCodeBetaBlockNotRecorded] (HTTP 503)
func (r *BetaOrganizationConnectorRequestService) Deny(ctx context.Context, directoryConnectorID string, params BetaOrganizationConnectorRequestDenyParams, opts ...option.RequestOption) (res *BetaConnectorRequest, err error) {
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
	if directoryConnectorID == "" {
		err = errors.New("missing required directory_connector_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/connector_requests/%s/deny", requestconfig.EscapePathSegment(directoryConnectorID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.connector_requests.deny", "/v1/organizations/connector_requests/{directory_connector_id}/deny"), requestconfig.WithSpanAttribute("anthropic.organization.connector_request.id", directoryConnectorID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// The requests the organization's current members made for one directory
// connector, gathered into one object. It has no ID of its own and is addressed by
// `directory_connector.id`.
type BetaConnectorRequest struct {
	// Whether a Connector Request Block is set on the connector, so that members
	// cannot ask for it.
	Blocked bool `json:"blocked" api:"required"`
	// ID of the organization's Connector for this listing (prefixed `mcpsrv_`),
	// however it was added. null while the organization has none, including after it
	// removed one.
	ConnectorID string `json:"connector_id" api:"required"`
	// RFC 3339 datetime string: when the earliest of its current requesters asked.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The directory connector the members asked for.
	DirectoryConnector BetaDirectoryConnector `json:"directory_connector" api:"required"`
	// RFC 3339 datetime string: when a member most recently asked.
	LatestRequestedAt time.Time `json:"latest_requested_at" api:"required" format:"date-time"`
	// Identifies the decision that `status` reports (prefixed `rsln_`); the same on
	// every requester that decision answered. null while `pending`, or when that
	// decision was made before decisions had identifiers.
	ResolutionID string `json:"resolution_id" api:"required"`
	// RFC 3339 datetime string: when the decision that `status` reports was made; null
	// while `pending`.
	ResolvedAt time.Time `json:"resolved_at" api:"required" format:"date-time"`
	// Who made the decision that `status` reports: an `api_actor` for an Admin API
	// key, named even after the key is deleted, or a `user_actor` for an owner in
	// claude.ai. null while `pending`, when the deciding owner has left the
	// organization or deleted their account, or when Anthropic enabled the connector.
	ResolvedBy BetaConnectorRequestResolvedByUnion `json:"resolved_by" api:"required"`
	// `pending` while any member is waiting for a decision; otherwise the most recent
	// decision, `approved` or `denied`, whether made through this API or in claude.ai.
	// It reports the requests, not whether the connector is enabled now.
	//
	// Any of "approved", "denied", "pending".
	Status BetaConnectorRequestStatus `json:"status" api:"required"`
	// Object type. Always `connector_request`.
	Type constant.ConnectorRequest `json:"type" default:"connector_request"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Blocked            respjson.Field
		ConnectorID        respjson.Field
		CreatedAt          respjson.Field
		DirectoryConnector respjson.Field
		LatestRequestedAt  respjson.Field
		ResolutionID       respjson.Field
		ResolvedAt         respjson.Field
		ResolvedBy         respjson.Field
		Status             respjson.Field
		Type               respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaConnectorRequest) RawJSON() string { return r.JSON.raw }
func (r *BetaConnectorRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// BetaConnectorRequestResolvedByUnion contains all possible properties and values
// from [BetaConnectorUserActor], [BetaConnectorAPIActor].
//
// Use the [BetaConnectorRequestResolvedByUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaConnectorRequestResolvedByUnion struct {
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

// anyBetaConnectorRequestResolvedBy is implemented by each variant of
// [BetaConnectorRequestResolvedByUnion] to add type safety for the return type of
// [BetaConnectorRequestResolvedByUnion.AsAny]
type anyBetaConnectorRequestResolvedBy interface {
	implBetaConnectorRequestResolvedByUnion()
}

func (BetaConnectorUserActor) implBetaConnectorRequestResolvedByUnion() {}
func (BetaConnectorAPIActor) implBetaConnectorRequestResolvedByUnion()  {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaConnectorRequestResolvedByUnion.AsAny().(type) {
//	case anthropic.BetaConnectorUserActor:
//	case anthropic.BetaConnectorAPIActor:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaConnectorRequestResolvedByUnion) AsAny() anyBetaConnectorRequestResolvedBy {
	switch u.Type {
	case "user_actor":
		return u.AsUserActor()
	case "api_actor":
		return u.AsAPIActor()
	}
	return nil
}

func (u BetaConnectorRequestResolvedByUnion) AsUserActor() (v BetaConnectorUserActor) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaConnectorRequestResolvedByUnion) AsAPIActor() (v BetaConnectorAPIActor) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaConnectorRequestResolvedByUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaConnectorRequestResolvedByUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaConnectorRequestStatus string

const (
	BetaConnectorRequestStatusApproved BetaConnectorRequestStatus = "approved"
	BetaConnectorRequestStatusDenied   BetaConnectorRequestStatus = "denied"
	BetaConnectorRequestStatusPending  BetaConnectorRequestStatus = "pending"
)

type BetaOrganizationConnectorRequestGetParams struct {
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

// URLQuery serializes [BetaOrganizationConnectorRequestGetParams]'s query
// parameters as `url.Values`.
func (r BetaOrganizationConnectorRequestGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type BetaOrganizationConnectorRequestListParams struct {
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
	// Only the Connector Requests these members asked for (user IDs, prefixed
	// `user_`); at most 100.
	ActorIDs []string `query:"actor_ids,omitzero" json:"-"`
	// Only the Connector Requests for these directory connectors (prefixed `mcpd_`);
	// at most 100.
	DirectoryConnectorIDs []string `query:"directory_connector_ids,omitzero" json:"-"`
	// Only Connector Requests with these statuses. Omit for all.
	Status []BetaConnectorRequestStatus `query:"status,omitzero" json:"-"`
	// This endpoint is in beta: requests must send `ce-connectors-2026-09-16` in this
	// header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BetaOrganizationConnectorRequestListParams]'s query
// parameters as `url.Values`.
func (r BetaOrganizationConnectorRequestListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type BetaOrganizationConnectorRequestApproveParams struct {
	// This endpoint is in beta: requests must send `ce-connectors-2026-09-16` in this
	// header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

type BetaOrganizationConnectorRequestDenyParams struct {
	// Also set a Connector Request Block on the connector, so that members can no
	// longer ask for it. Defaults to `false`.
	Block param.Opt[bool] `json:"block,omitzero"`
	// This endpoint is in beta: requests must send `ce-connectors-2026-09-16` in this
	// header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

func (r BetaOrganizationConnectorRequestDenyParams) MarshalJSON() (data []byte, err error) {
	type shadow BetaOrganizationConnectorRequestDenyParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BetaOrganizationConnectorRequestDenyParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
