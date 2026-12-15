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

// BetaOrganizationConnectorRequestRequesterService contains methods and other
// services that help with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaOrganizationConnectorRequestRequesterService] method instead.
type BetaOrganizationConnectorRequestRequesterService struct {
	Options []option.RequestOption
}

// NewBetaOrganizationConnectorRequestRequesterService generates a new service that
// applies the given options to each request. These options are applied after the
// parent client's options (if there is one), and before any request-specific
// options.
func NewBetaOrganizationConnectorRequestRequesterService(opts ...option.RequestOption) (r BetaOrganizationConnectorRequestRequesterService) {
	r = BetaOrganizationConnectorRequestRequesterService{}
	r.Options = opts
	return
}

// List the members who asked for one directory connector, one entry per request,
// newest first.
//
// A member who asked again after a decision has one entry per request, and only
// current members' requests are listed. The entries that one decision answered
// share its `resolution_id`, so filter by `resolution_ids[]` to list the members
// one decision answered. Returns `404` when no current member of the organization
// has asked for the connector.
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
func (r *BetaOrganizationConnectorRequestRequesterService) List(ctx context.Context, directoryConnectorID string, params BetaOrganizationConnectorRequestRequesterListParams, opts ...option.RequestOption) (res *pagination.PageCursor[BetaConnectorRequestRequester], err error) {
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
	if directoryConnectorID == "" {
		err = errors.New("missing required directory_connector_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/connector_requests/%s/requesters", requestconfig.EscapePathSegment(directoryConnectorID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.connector_requests.requesters.list", "/v1/organizations/connector_requests/{directory_connector_id}/requesters", "actor_ids", "limit", "organization_id", "page", "resolution_ids", "status"), requestconfig.WithSpanAttribute("anthropic.organization.connector_request.id", directoryConnectorID))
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

// List the members who asked for one directory connector, one entry per request,
// newest first.
//
// A member who asked again after a decision has one entry per request, and only
// current members' requests are listed. The entries that one decision answered
// share its `resolution_id`, so filter by `resolution_ids[]` to list the members
// one decision answered. Returns `404` when no current member of the organization
// has asked for the connector.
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
func (r *BetaOrganizationConnectorRequestRequesterService) ListAutoPaging(ctx context.Context, directoryConnectorID string, params BetaOrganizationConnectorRequestRequesterListParams, opts ...option.RequestOption) *pagination.PageCursorAutoPager[BetaConnectorRequestRequester] {
	return pagination.NewPageCursorAutoPager(r.List(ctx, directoryConnectorID, params, opts...))
}

// One member's request for the connector, listed under its Connector Request. A
// member who asked again after a decision appears once per request. It has no ID.
type BetaConnectorRequestRequester struct {
	// The member who asked, as a `user_actor`.
	Actor BetaConnectorRequestRequesterActorUnion `json:"actor" api:"required"`
	// RFC 3339 datetime string: when the member asked.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The Connector Request this entry belongs to: the directory connector's ID
	// (prefixed `mcpd_`).
	DirectoryConnectorID string `json:"directory_connector_id" api:"required"`
	// Identifies the decision that answered this request (prefixed `rsln_`), as on a
	// Connector Request's `resolution_id`, and null in the same cases.
	ResolutionID string `json:"resolution_id" api:"required"`
	// RFC 3339 datetime string: when this request was decided; null while `pending`.
	ResolvedAt time.Time `json:"resolved_at" api:"required" format:"date-time"`
	// Who decided this request, as on a Connector Request's `resolved_by`, and null in
	// the same cases.
	ResolvedBy BetaConnectorRequestResolvedByUnion `json:"resolved_by" api:"required"`
	// `pending` until this request is decided, then `approved` or `denied`.
	//
	// Any of "approved", "denied", "pending".
	Status BetaConnectorRequestStatus `json:"status" api:"required"`
	// Object type. Always `connector_request_requester`.
	Type constant.ConnectorRequestRequester `json:"type" default:"connector_request_requester"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Actor                respjson.Field
		CreatedAt            respjson.Field
		DirectoryConnectorID respjson.Field
		ResolutionID         respjson.Field
		ResolvedAt           respjson.Field
		ResolvedBy           respjson.Field
		Status               respjson.Field
		Type                 respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaConnectorRequestRequester) RawJSON() string { return r.JSON.raw }
func (r *BetaConnectorRequestRequester) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The member who asked, as a `user_actor`.
//
// BetaConnectorRequestRequesterActorUnion contains all possible properties and
// values from [BetaConnectorUserActor], [BetaConnectorAPIActor].
//
// Use the [BetaConnectorRequestRequesterActorUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaConnectorRequestRequesterActorUnion struct {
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

// anyBetaConnectorRequestRequesterActor is implemented by each variant of
// [BetaConnectorRequestRequesterActorUnion] to add type safety for the return type
// of [BetaConnectorRequestRequesterActorUnion.AsAny]
type anyBetaConnectorRequestRequesterActor interface {
	implBetaConnectorRequestRequesterActorUnion()
}

func (BetaConnectorUserActor) implBetaConnectorRequestRequesterActorUnion() {}
func (BetaConnectorAPIActor) implBetaConnectorRequestRequesterActorUnion()  {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaConnectorRequestRequesterActorUnion.AsAny().(type) {
//	case anthropic.BetaConnectorUserActor:
//	case anthropic.BetaConnectorAPIActor:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaConnectorRequestRequesterActorUnion) AsAny() anyBetaConnectorRequestRequesterActor {
	switch u.Type {
	case "user_actor":
		return u.AsUserActor()
	case "api_actor":
		return u.AsAPIActor()
	}
	return nil
}

func (u BetaConnectorRequestRequesterActorUnion) AsUserActor() (v BetaConnectorUserActor) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaConnectorRequestRequesterActorUnion) AsAPIActor() (v BetaConnectorAPIActor) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaConnectorRequestRequesterActorUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaConnectorRequestRequesterActorUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaOrganizationConnectorRequestRequesterListParams struct {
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
	// Only these members' requests (user IDs, prefixed `user_`); at most 100.
	ActorIDs []string `query:"actor_ids,omitzero" json:"-"`
	// Only the requests these decisions answered (`resolution_id` values, prefixed
	// `rsln_`); at most 100.
	ResolutionIDs []string `query:"resolution_ids,omitzero" json:"-"`
	// Only requests with these statuses. Omit for all.
	Status []BetaConnectorRequestStatus `query:"status,omitzero" json:"-"`
	// This endpoint is in beta: requests must send `ce-connectors-2026-09-16` in this
	// header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BetaOrganizationConnectorRequestRequesterListParams]'s
// query parameters as `url.Values`.
func (r BetaOrganizationConnectorRequestRequesterListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
