package anthropic

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/respjson"
	"github.com/anthropics/anthropic-sdk-go/v2/shared/constant"
)

// BetaOrganizationComplianceSettingService contains methods and other services
// that help with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaOrganizationComplianceSettingService] method instead.
type BetaOrganizationComplianceSettingService struct {
	Options []option.RequestOption
}

// NewBetaOrganizationComplianceSettingService generates a new service that applies
// the given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewBetaOrganizationComplianceSettingService(opts ...option.RequestOption) (r BetaOrganizationComplianceSettingService) {
	r = BetaOrganizationComplianceSettingService{}
	r.Options = opts
	return
}

// Retrieve your organization's Compliance Settings.
//
// Compliance Settings is a singleton resource: there is exactly one per
// organization, addressed without an identifier. The `state` field reflects
// whether the Compliance API is enabled. An organization with a parent
// organization reads the state inherited from the parent's configuration.
func (r *BetaOrganizationComplianceSettingService) Get(ctx context.Context, query BetaOrganizationComplianceSettingGetParams, opts ...option.RequestOption) (res *BetaComplianceSettings, err error) {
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
	path := "v1/organizations/compliance_settings"
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.compliance_settings.retrieve", "/v1/organizations/compliance_settings"))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Update your organization's Compliance Settings.
//
// Setting `state` to `enabled` turns on the Compliance API and begins capturing
// organization activity events. Setting it to `disabled` turns both off. Access
// Transparency events are an exception: they are still captured while the
// Compliance API is disabled, and the Compliance API activity feed returns them
// once it is enabled again. `state` reflects whether the Compliance API is
// enabled.
//
// A request that sets `state` to its current value succeeds and leaves the
// resource unchanged. Automated provisioning never disables compliance settings.
//
// A `disabled` request that would turn the Compliance API off can be refused with
// a 400 error (`error_code` `compliance_api_in_use`) if the organization has a
// feature that requires it. The error message says which feature.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeComplianceAPIInUse] (HTTP 400)
//   - [ErrorCodeSandboxEgressRestricted] (HTTP 403)
func (r *BetaOrganizationComplianceSettingService) Update(ctx context.Context, params BetaOrganizationComplianceSettingUpdateParams, opts ...option.RequestOption) (res *BetaComplianceSettings, err error) {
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
	path := "v1/organizations/compliance_settings"
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.compliance_settings.update", "/v1/organizations/compliance_settings"))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Whether Access Transparency is on. Read-only.
type BetaAccessTransparency struct {
	// Any of "disabled", "enabled".
	Type BetaAccessTransparencyType `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type BetaAccessTransparencyType string

const (
	BetaAccessTransparencyTypeDisabled BetaAccessTransparencyType = "disabled"
	BetaAccessTransparencyTypeEnabled  BetaAccessTransparencyType = "enabled"
)

type BetaComplianceSettings struct {
	// Whether the Compliance API is enabled for this organization.
	State BetaComplianceSettingsStateUnion `json:"state" api:"required"`
	Type  constant.ComplianceSettings      `json:"type" default:"compliance_settings"`
	// Read-only. Whether Access Transparency is on for the organization. Returned only
	// when the request sends the `anthropic-beta: efs-2026-10-01` header and Access
	// Transparency is available to the organization; otherwise omitted. If the status
	// can't be read, getting Compliance Settings returns an error; an update still
	// saves, but then reports `disabled` whatever the real status, so get the settings
	// again to check it.
	AccessTransparency BetaAccessTransparency `json:"access_transparency"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		State              respjson.Field
		Type               respjson.Field
		AccessTransparency respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// BetaComplianceSettingsStateUnion contains all possible properties and values
// from [BetaComplianceSettingsStateEnabled],
// [BetaComplianceSettingsStateDisabled].
//
// Use the [BetaComplianceSettingsStateUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaComplianceSettingsStateUnion struct {
	// Any of "enabled", "disabled".
	Type string `json:"type"`
	JSON struct {
		Type respjson.Field
		raw  string
	} `json:"-"`
}

type BetaComplianceSettingsStateDisabled struct {
	Type constant.Disabled `json:"type" default:"disabled"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

func NewBetaComplianceSettingsStateDisabledParam() BetaComplianceSettingsStateDisabledParam {
	return BetaComplianceSettingsStateDisabledParam{
		Type: "disabled",
	}
}

// This struct has a constant value, construct it with
// [NewBetaComplianceSettingsStateDisabledParam].
type BetaComplianceSettingsStateDisabledParam struct {
	Type constant.Disabled `json:"type" default:"disabled"`
	paramObj
}

type BetaComplianceSettingsStateEnabled struct {
	Type constant.Enabled `json:"type" default:"enabled"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

func NewBetaComplianceSettingsStateEnabledParam() BetaComplianceSettingsStateEnabledParam {
	return BetaComplianceSettingsStateEnabledParam{
		Type: "enabled",
	}
}

// This struct has a constant value, construct it with
// [NewBetaComplianceSettingsStateEnabledParam].
type BetaComplianceSettingsStateEnabledParam struct {
	Type constant.Enabled `json:"type" default:"enabled"`
	paramObj
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaComplianceSettingsStateParamUnion struct {
	OfEnabled  *BetaComplianceSettingsStateEnabledParam  `json:",omitzero,inline" variant:"enabled"`
	OfDisabled *BetaComplianceSettingsStateDisabledParam `json:",omitzero,inline" variant:"disabled"`
	paramUnion `discriminator:"type"`
}

type BetaOrganizationComplianceSettingGetParams struct {
	// Optional. Send `efs-2026-10-01` in this header to use this endpoint's beta
	// features: additional parameters, accepted values and response fields.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

type BetaOrganizationComplianceSettingUpdateParams struct {
	// Desired state. Accepts the string shorthand "enabled" or "disabled" in place of
	// the object form; the response always returns the canonical object form.
	State BetaComplianceSettingsStateParamUnion `json:"state,omitzero" api:"required"`
	// Optional. Send `efs-2026-10-01` in this header to use this endpoint's beta
	// features: additional parameters, accepted values and response fields.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}
