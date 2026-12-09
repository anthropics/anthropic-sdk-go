package anthropic

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/apijson"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/respjson"
	"github.com/anthropics/anthropic-sdk-go/v2/shared/constant"
)

// BetaOrganizationIPAllowlistService contains methods and other services that help
// with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaOrganizationIPAllowlistService] method instead.
type BetaOrganizationIPAllowlistService struct {
	Options []option.RequestOption
}

// NewBetaOrganizationIPAllowlistService generates a new service that applies the
// given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewBetaOrganizationIPAllowlistService(opts ...option.RequestOption) (r BetaOrganizationIPAllowlistService) {
	r = BetaOrganizationIPAllowlistService{}
	r.Options = opts
	return
}

// Retrieve the organization's IP allowlist and whether it is enforced.
//
// **Accepted credentials:** in a Claude Enterprise organization, an
// organization-level Admin API key with the `read:ip_allowlist`,
// `write:ip_allowlist` or `read:org_audit` scope. In a Claude Console
// organization, an Admin API key, an OAuth access token with the `org:admin`
// scope, or a personal key or service account key that isn't scoped to a workspace
// and whose linked account has the admin role.
//
// While the list is enforced and holds a range, a request from an address outside
// it returns `403`.
//
// Every request must include the beta header
// `anthropic-beta: admin-ip-allowlist-2026-10-22`. A request without it, or from
// an organization not enabled for this beta, returns `404`. The IP Allowlist API
// is in beta and is available to Claude Enterprise and Claude Console
// organizations. It is not available to organizations managed through a cloud
// provider.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeOrganizationTypeNotSupported] (HTTP 400)
//   - [ErrorCodeBetaIPNotInAllowedRange] (HTTP 403)
//   - [ErrorCodeSandboxEgressRestricted] (HTTP 403)
func (r *BetaOrganizationIPAllowlistService) Get(ctx context.Context, query BetaOrganizationIPAllowlistGetParams, opts ...option.RequestOption) (res *BetaIPAllowlist, err error) {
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
	opts = append([]option.RequestOption{option.WithHeader("anthropic-beta", "admin-ip-allowlist-2026-10-22")}, opts...)
	path := "v1/organizations/ip_allowlist"
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.ip_allowlist.retrieve", "/v1/organizations/ip_allowlist"))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Replace the organization's IP allowlist with a new list, in one atomic write.
// Ranges the request leaves out are removed. This does not turn enforcement on or
// off.
//
// Send the `ip_ranges_version` from the read the change is based on. If the list
// has changed since then and the request would change it, the request returns
// `409` with the error code `ip_allowlist_version_mismatch`: read the list again,
// reapply your change to it, and send the new version.
//
// While the list is enforced, it cannot be empty and must include the address the
// request comes from. Only that address is checked, so a replace can shut out your
// other systems. A change normally applies within about 15 minutes and can take
// longer. Until then, a removed range can still be accepted and an added one
// refused, so wait before you move traffic to a new range.
//
// A request cannot grow the list past 1,000 ranges, and a new range can be no
// broader than `/8` in IPv4 or `/32` in IPv6. One request can add and remove up to
// 450 ranges in total, so make a larger change over several requests.
//
// An SDK can retry a request by itself, so an error can follow an attempt that
// applied. Wait a few seconds and read the list before you retry.
//
// **Accepted credentials:** in a Claude Enterprise organization, an
// organization-level Admin API key with the `write:ip_allowlist` scope. In a
// Claude Console organization, an Admin API key, an OAuth access token with the
// `org:admin` scope, or a personal key or service account key that isn't scoped to
// a workspace and whose linked account has the admin role.
//
// While the list is enforced and holds a range, a request from an address outside
// it returns `403`.
//
// Every request must include the beta header
// `anthropic-beta: admin-ip-allowlist-2026-10-22`. A request without it, or from
// an organization not enabled for this beta, returns `404`. The IP Allowlist API
// is in beta and is available to Claude Enterprise and Claude Console
// organizations. It is not available to organizations managed through a cloud
// provider.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaIPAllowlistCannotRemoveLastRange] (HTTP 400)
//   - [ErrorCodeBetaIPAllowlistDuplicateRange] (HTTP 400)
//   - [ErrorCodeBetaIPAllowlistRangeTooBroad] (HTTP 400)
//   - [ErrorCodeBetaIPAllowlistTooManyChanges] (HTTP 400)
//   - [ErrorCodeBetaIPAllowlistTooManyRanges] (HTTP 400)
//   - [ErrorCodeBetaIPAllowlistWouldLockOut] (HTTP 400)
//   - [ErrorCodeOrganizationTypeNotSupported] (HTTP 400)
//   - [ErrorCodeBetaIPAllowlistChangesDisabled] (HTTP 403)
//   - [ErrorCodeBetaIPNotInAllowedRange] (HTTP 403)
//   - [ErrorCodeSandboxEgressRestricted] (HTTP 403)
//   - [ErrorCodeBetaIPAllowlistBusy] (HTTP 409)
//   - [ErrorCodeBetaIPAllowlistVersionMismatch] (HTTP 409)
func (r *BetaOrganizationIPAllowlistService) Update(ctx context.Context, params BetaOrganizationIPAllowlistUpdateParams, opts ...option.RequestOption) (res *BetaIPAllowlist, err error) {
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
	opts = append([]option.RequestOption{option.WithHeader("anthropic-beta", "admin-ip-allowlist-2026-10-22")}, opts...)
	path := "v1/organizations/ip_allowlist"
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.ip_allowlist.update", "/v1/organizations/ip_allowlist"))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// The organization's IP allowlist.
type BetaIPAllowlist struct {
	// Whether the list is enforced. Read-only: turn enforcement on or off in the
	// organization's settings.
	Enforcement BetaIPAllowlistEnforcementUnion `json:"enforcement" api:"required"`
	// The allowed ranges in CIDR notation, sorted by their text.
	IPRanges []string `json:"ip_ranges" api:"required"`
	// An opaque version of `ip_ranges`. Send it with a replace, so that the replace
	// cannot overwrite a change made since this read.
	IPRangesVersion string               `json:"ip_ranges_version" api:"required"`
	Type            constant.IPAllowlist `json:"type" default:"ip_allowlist"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Enforcement     respjson.Field
		IPRanges        respjson.Field
		IPRangesVersion respjson.Field
		Type            respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaIPAllowlist) RawJSON() string { return r.JSON.raw }
func (r *BetaIPAllowlist) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// BetaIPAllowlistAdminAccessUnion contains all possible properties and values from
// [BetaIPAllowlistAdminAccessAnyAddress],
// [BetaIPAllowlistAdminAccessListedAddressesOnly].
//
// Use the [BetaIPAllowlistAdminAccessUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaIPAllowlistAdminAccessUnion struct {
	// Any of "any_address", "listed_addresses_only".
	Type string `json:"type"`
	JSON struct {
		Type respjson.Field
		raw  string
	} `json:"-"`
}

// anyBetaIPAllowlistAdminAccess is implemented by each variant of
// [BetaIPAllowlistAdminAccessUnion] to add type safety for the return type of
// [BetaIPAllowlistAdminAccessUnion.AsAny]
type anyBetaIPAllowlistAdminAccess interface {
	implBetaIPAllowlistAdminAccessUnion()
}

func (BetaIPAllowlistAdminAccessAnyAddress) implBetaIPAllowlistAdminAccessUnion()          {}
func (BetaIPAllowlistAdminAccessListedAddressesOnly) implBetaIPAllowlistAdminAccessUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaIPAllowlistAdminAccessUnion.AsAny().(type) {
//	case anthropic.BetaIPAllowlistAdminAccessAnyAddress:
//	case anthropic.BetaIPAllowlistAdminAccessListedAddressesOnly:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaIPAllowlistAdminAccessUnion) AsAny() anyBetaIPAllowlistAdminAccess {
	switch u.Type {
	case "any_address":
		return u.AsAnyAddress()
	case "listed_addresses_only":
		return u.AsListedAddressesOnly()
	}
	return nil
}

func (u BetaIPAllowlistAdminAccessUnion) AsAnyAddress() (v BetaIPAllowlistAdminAccessAnyAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaIPAllowlistAdminAccessUnion) AsListedAddressesOnly() (v BetaIPAllowlistAdminAccessListedAddressesOnly) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaIPAllowlistAdminAccessUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaIPAllowlistAdminAccessUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// People who manage the list may open its settings page from any address.
type BetaIPAllowlistAdminAccessAnyAddress struct {
	Type constant.AnyAddress `json:"type" default:"any_address"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaIPAllowlistAdminAccessAnyAddress) RawJSON() string { return r.JSON.raw }
func (r *BetaIPAllowlistAdminAccessAnyAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// People who manage the list must open its settings page from a listed address.
type BetaIPAllowlistAdminAccessListedAddressesOnly struct {
	Type constant.ListedAddressesOnly `json:"type" default:"listed_addresses_only"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaIPAllowlistAdminAccessListedAddressesOnly) RawJSON() string { return r.JSON.raw }
func (r *BetaIPAllowlistAdminAccessListedAddressesOnly) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// BetaIPAllowlistEnforcementUnion contains all possible properties and values from
// [BetaIPAllowlistEnforcementEnabled], [BetaIPAllowlistEnforcementDisabled].
//
// Use the [BetaIPAllowlistEnforcementUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaIPAllowlistEnforcementUnion struct {
	// This field is from variant [BetaIPAllowlistEnforcementEnabled].
	AdminAccess BetaIPAllowlistAdminAccessUnion `json:"admin_access"`
	// Any of "enabled", "disabled".
	Type string `json:"type"`
	JSON struct {
		AdminAccess respjson.Field
		Type        respjson.Field
		raw         string
	} `json:"-"`
}

// anyBetaIPAllowlistEnforcement is implemented by each variant of
// [BetaIPAllowlistEnforcementUnion] to add type safety for the return type of
// [BetaIPAllowlistEnforcementUnion.AsAny]
type anyBetaIPAllowlistEnforcement interface {
	implBetaIPAllowlistEnforcementUnion()
}

func (BetaIPAllowlistEnforcementEnabled) implBetaIPAllowlistEnforcementUnion()  {}
func (BetaIPAllowlistEnforcementDisabled) implBetaIPAllowlistEnforcementUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaIPAllowlistEnforcementUnion.AsAny().(type) {
//	case anthropic.BetaIPAllowlistEnforcementEnabled:
//	case anthropic.BetaIPAllowlistEnforcementDisabled:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaIPAllowlistEnforcementUnion) AsAny() anyBetaIPAllowlistEnforcement {
	switch u.Type {
	case "enabled":
		return u.AsEnabled()
	case "disabled":
		return u.AsDisabled()
	}
	return nil
}

func (u BetaIPAllowlistEnforcementUnion) AsEnabled() (v BetaIPAllowlistEnforcementEnabled) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaIPAllowlistEnforcementUnion) AsDisabled() (v BetaIPAllowlistEnforcementDisabled) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaIPAllowlistEnforcementUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaIPAllowlistEnforcementUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The organization's allowlist is not enforced.
type BetaIPAllowlistEnforcementDisabled struct {
	Type constant.Disabled `json:"type" default:"disabled"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaIPAllowlistEnforcementDisabled) RawJSON() string { return r.JSON.raw }
func (r *BetaIPAllowlistEnforcementDisabled) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The organization's allowlist is enforced.
type BetaIPAllowlistEnforcementEnabled struct {
	// Whether people who manage the list may open its settings page from an address
	// outside it, where that page is available. This does not exempt API keys.
	AdminAccess BetaIPAllowlistAdminAccessUnion `json:"admin_access" api:"required"`
	Type        constant.Enabled                `json:"type" default:"enabled"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AdminAccess respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaIPAllowlistEnforcementEnabled) RawJSON() string { return r.JSON.raw }
func (r *BetaIPAllowlistEnforcementEnabled) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaOrganizationIPAllowlistGetParams struct {
	// This endpoint is in beta: requests must send `admin-ip-allowlist-2026-10-22` in
	// this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

type BetaOrganizationIPAllowlistUpdateParams struct {
	// Every range the list should hold, each an IPv4 or IPv6 range in CIDR notation or
	// a single address. The response returns each range in a normalized form, so
	// `10.0.0.5/24` becomes `10.0.0.0/24`.
	IPRanges []string `json:"ip_ranges,omitzero" api:"required"`
	// The `ip_ranges_version` from the read or replace this change is based on.
	IPRangesVersion string `json:"ip_ranges_version" api:"required"`
	// This endpoint is in beta: requests must send `admin-ip-allowlist-2026-10-22` in
	// this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

func (r BetaOrganizationIPAllowlistUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow BetaOrganizationIPAllowlistUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BetaOrganizationIPAllowlistUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
