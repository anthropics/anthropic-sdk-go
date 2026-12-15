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

// BetaOrganizationConnectorRequestBlockService contains methods and other services
// that help with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaOrganizationConnectorRequestBlockService] method instead.
type BetaOrganizationConnectorRequestBlockService struct {
	Options []option.RequestOption
}

// NewBetaOrganizationConnectorRequestBlockService generates a new service that
// applies the given options to each request. These options are applied after the
// parent client's options (if there is one), and before any request-specific
// options.
func NewBetaOrganizationConnectorRequestBlockService(opts ...option.RequestOption) (r BetaOrganizationConnectorRequestBlockService) {
	r = BetaOrganizationConnectorRequestBlockService{}
	r.Options = opts
	return
}

// Retrieve the organization's Connector Request Block for one directory connector.
//
// Returns `404` when the connector is not blocked.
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
func (r *BetaOrganizationConnectorRequestBlockService) Get(ctx context.Context, directoryConnectorID string, params BetaOrganizationConnectorRequestBlockGetParams, opts ...option.RequestOption) (res *BetaConnectorRequestBlock, err error) {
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
	path := fmt.Sprintf("v1/organizations/connector_request_blocks/%s", requestconfig.EscapePathSegment(directoryConnectorID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.connector_request_blocks.retrieve", "/v1/organizations/connector_request_blocks/{directory_connector_id}", "organization_id"), requestconfig.WithSpanAttribute("anthropic.organization.connector_request_block.id", directoryConnectorID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// List the organization's Connector Request Blocks, the most recently set first.
//
// A Connector Request Block stops the organization's members from asking for one
// directory connector in claude.ai. It is identified by `directory_connector.id`
// and has no ID of its own. A block is set with the Set Connector Request Block
// endpoint, by denying a Connector Request with `block`, or by an owner who
// declines the connector with a block in claude.ai, and it does not expire. It is
// removed with the Delete Connector Request Block endpoint, by approving the
// connector's Connector Request, or when an owner enables the connector in
// claude.ai. A block can exist for a connector that nobody asked for, and is
// independent of a Connector Request's `status`.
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
func (r *BetaOrganizationConnectorRequestBlockService) List(ctx context.Context, params BetaOrganizationConnectorRequestBlockListParams, opts ...option.RequestOption) (res *pagination.PageCursor[BetaConnectorRequestBlock], err error) {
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
	path := "v1/organizations/connector_request_blocks"
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.connector_request_blocks.list", "/v1/organizations/connector_request_blocks", "limit", "organization_id", "page"))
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

// List the organization's Connector Request Blocks, the most recently set first.
//
// A Connector Request Block stops the organization's members from asking for one
// directory connector in claude.ai. It is identified by `directory_connector.id`
// and has no ID of its own. A block is set with the Set Connector Request Block
// endpoint, by denying a Connector Request with `block`, or by an owner who
// declines the connector with a block in claude.ai, and it does not expire. It is
// removed with the Delete Connector Request Block endpoint, by approving the
// connector's Connector Request, or when an owner enables the connector in
// claude.ai. A block can exist for a connector that nobody asked for, and is
// independent of a Connector Request's `status`.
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
func (r *BetaOrganizationConnectorRequestBlockService) ListAutoPaging(ctx context.Context, params BetaOrganizationConnectorRequestBlockListParams, opts ...option.RequestOption) *pagination.PageCursorAutoPager[BetaConnectorRequestBlock] {
	return pagination.NewPageCursorAutoPager(r.List(ctx, params, opts...))
}

// Remove the organization's Connector Request Block for one directory connector,
// so that members can ask for the connector again.
//
// Nothing else changes: members waiting on the connector keep waiting, and the
// connector is not enabled. Returns `404` when the connector is not blocked,
// including when its block was already removed.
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
//   - [ErrorCodeSandboxEgressRestricted] (HTTP 403)
func (r *BetaOrganizationConnectorRequestBlockService) Delete(ctx context.Context, directoryConnectorID string, body BetaOrganizationConnectorRequestBlockDeleteParams, opts ...option.RequestOption) (res *BetaDeletedConnectorRequestBlock, err error) {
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
	path := fmt.Sprintf("v1/organizations/connector_request_blocks/%s", requestconfig.EscapePathSegment(directoryConnectorID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.connector_request_blocks.delete", "/v1/organizations/connector_request_blocks/{directory_connector_id}"), requestconfig.WithSpanAttribute("anthropic.organization.connector_request_block.id", directoryConnectorID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Block one directory connector for the organization, whether or not any member
// asked for it.
//
// Members can no longer ask for the connector, and every member waiting on it is
// denied, as the Deny Connector Request endpoint does. The block is set whatever
// the Connector Request's `status`. A block that is already present is left as it
// is and returned. Only a connector that the connector directory lists and shows
// to the organization can be blocked with this endpoint, and any other returns
// `404`. To block one that it no longer shows, deny its Connector Request with
// `block`. A block on a connector that the organization has enabled takes effect
// once the connector is removed.
//
// Setting a block is done in steps that each take effect on their own. A `503`
// means the call may have stopped part of the way: members it denied stay denied,
// no block was recorded, and repeating the call finishes it. A `503` with error
// code `block_not_recorded` means that every waiting member was denied but the
// block was not recorded. Repeat the call to finish. If the directory has stopped
// showing the connector meanwhile, the repeat returns `404`, and denying its
// Connector Request with `block` sets the block instead.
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
//   - [ErrorCodeSandboxEgressRestricted] (HTTP 403)
//   - [ErrorCodeBetaBlockNotRecorded] (HTTP 503)
func (r *BetaOrganizationConnectorRequestBlockService) Set(ctx context.Context, directoryConnectorID string, body BetaOrganizationConnectorRequestBlockSetParams, opts ...option.RequestOption) (res *BetaConnectorRequestBlock, err error) {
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
	path := fmt.Sprintf("v1/organizations/connector_request_blocks/%s", requestconfig.EscapePathSegment(directoryConnectorID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.connector_request_blocks.set", "/v1/organizations/connector_request_blocks/{directory_connector_id}"), requestconfig.WithSpanAttribute("anthropic.organization.connector_request_block.id", directoryConnectorID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Stops the organization's members from asking for one directory connector. It has
// no ID of its own and is addressed by `directory_connector.id`.
type BetaConnectorRequestBlock struct {
	// RFC 3339 datetime string: when the block was last set. Setting a block through
	// this API when one is already present does not change it, and an owner who
	// declines the connector with a block again in claude.ai moves it.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The blocked directory connector. When the connector directory does not show the
	// listing to the organization, only `id` is set.
	DirectoryConnector BetaDirectoryConnector `json:"directory_connector" api:"required"`
	// Object type. Always `connector_request_block`.
	Type constant.ConnectorRequestBlock `json:"type" default:"connector_request_block"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreatedAt          respjson.Field
		DirectoryConnector respjson.Field
		Type               respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaConnectorRequestBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaConnectorRequestBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaDeletedConnectorRequestBlock struct {
	// The directory connector whose block was removed (prefixed `mcpd_`).
	DirectoryConnectorID string `json:"directory_connector_id" api:"required"`
	// Object type. Always `connector_request_block_deleted`.
	Type constant.ConnectorRequestBlockDeleted `json:"type" default:"connector_request_block_deleted"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DirectoryConnectorID respjson.Field
		Type                 respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaDeletedConnectorRequestBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaDeletedConnectorRequestBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaOrganizationConnectorRequestBlockGetParams struct {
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

// URLQuery serializes [BetaOrganizationConnectorRequestBlockGetParams]'s query
// parameters as `url.Values`.
func (r BetaOrganizationConnectorRequestBlockGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type BetaOrganizationConnectorRequestBlockListParams struct {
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
	// Page size; default 20, max 1000.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// This endpoint is in beta: requests must send `ce-connectors-2026-09-16` in this
	// header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BetaOrganizationConnectorRequestBlockListParams]'s query
// parameters as `url.Values`.
func (r BetaOrganizationConnectorRequestBlockListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type BetaOrganizationConnectorRequestBlockDeleteParams struct {
	// This endpoint is in beta: requests must send `ce-connectors-2026-09-16` in this
	// header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

type BetaOrganizationConnectorRequestBlockSetParams struct {
	// This endpoint is in beta: requests must send `ce-connectors-2026-09-16` in this
	// header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}
