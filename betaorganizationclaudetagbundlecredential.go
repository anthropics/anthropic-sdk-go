package anthropic

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/pagination"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/respjson"
	"github.com/anthropics/anthropic-sdk-go/v2/shared/constant"
)

// BetaOrganizationClaudeTagBundleCredentialService contains methods and other
// services that help with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaOrganizationClaudeTagBundleCredentialService] method instead.
type BetaOrganizationClaudeTagBundleCredentialService struct {
	Options []option.RequestOption
}

// NewBetaOrganizationClaudeTagBundleCredentialService generates a new service that
// applies the given options to each request. These options are applied after the
// parent client's options (if there is one), and before any request-specific
// options.
func NewBetaOrganizationClaudeTagBundleCredentialService(opts ...option.RequestOption) (r BetaOrganizationClaudeTagBundleCredentialService) {
	r = BetaOrganizationClaudeTagBundleCredentialService{}
	r.Options = opts
	return
}

// Add a credential to a Bundle. Sessions that use the Bundle can then reach the
// credential's hosts and paths with any HTTP method. Claude Tag adds the
// credential to those requests. In an Anthropic-hosted environment, this does not
// apply to Claude's fetch tool or to API requests and Git operations on GitHub.
// The secret is not tried against the service, and no response returns it. The
// request can be sent again after a timeout or a 5xx: it returns 409 if the
// credential was stored.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaBundleAttachmentNotSupported] (HTTP 400)
//   - [ErrorCodeBetaBundleOnCall] (HTTP 400)
//   - [ErrorCodeBetaCMEKNotRuledOut] (HTTP 400)
//   - [ErrorCodeBetaCMEKOperationUnsupported] (HTTP 400)
//   - [ErrorCodeBetaCredentialAuthRequired] (HTTP 400)
//   - [ErrorCodeBetaCredentialHostNotAllowed] (HTTP 400)
//   - [ErrorCodeBetaCredentialHostRestricted] (HTTP 400)
//   - [ErrorCodeBetaCredentialLimitExceeded] (HTTP 400)
//   - [ErrorCodeBetaAPIKeyScopeMissing] (HTTP 403)
//   - [ErrorCodeBetaClaudeTagWritesNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaComplianceConfigurationRestricted] (HTTP 403)
//   - [ErrorCodeBetaOrganizationLevelScopedAPIKeyRequired] (HTTP 403)
//   - [ErrorCodeBetaRemoteSessionsNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaCredentialAlreadyExists] (HTTP 409)
//   - [ErrorCodeBetaCredentialHostInUse] (HTTP 409)
func (r *BetaOrganizationClaudeTagBundleCredentialService) New(ctx context.Context, bundleID string, params BetaOrganizationClaudeTagBundleCredentialNewParams, opts ...option.RequestOption) (res *BetaClaudeTagBundleCredential, err error) {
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
	opts = append([]option.RequestOption{option.WithHeader("anthropic-beta", "experimental-claude-tag-2026-10-21")}, opts...)
	if bundleID == "" {
		err = errors.New("missing required bundle_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/claude_tag/bundles/%s/credentials", requestconfig.EscapePathSegment(bundleID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.claude_tag.bundles.credentials.create", "/v1/organizations/claude_tag/bundles/{bundle_id}/credentials"), requestconfig.WithSpanAttribute("anthropic.organization.claude_tag.bundle.id", bundleID), requestconfig.WithSpanCreatedID("anthropic.organization.claude_tag.bundle.credential.id", &res, func(created *BetaClaudeTagBundleCredential) string { return created.ID }))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Get one credential of a Bundle. No secret is returned.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaAPIKeyScopeMissing] (HTTP 403)
//   - [ErrorCodeBetaClaudeTagWritesNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaComplianceConfigurationRestricted] (HTTP 403)
//   - [ErrorCodeBetaOrganizationLevelScopedAPIKeyRequired] (HTTP 403)
func (r *BetaOrganizationClaudeTagBundleCredentialService) Get(ctx context.Context, credentialID string, params BetaOrganizationClaudeTagBundleCredentialGetParams, opts ...option.RequestOption) (res *BetaClaudeTagBundleCredential, err error) {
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
	opts = append([]option.RequestOption{option.WithHeader("anthropic-beta", "experimental-claude-tag-2026-10-21")}, opts...)
	if params.BundleID == "" {
		err = errors.New("missing required bundle_id parameter")
		return nil, err
	}
	if credentialID == "" {
		err = errors.New("missing required credential_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/claude_tag/bundles/%s/credentials/%s", requestconfig.EscapePathSegment(params.BundleID), requestconfig.EscapePathSegment(credentialID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.claude_tag.bundles.credentials.retrieve", "/v1/organizations/claude_tag/bundles/{bundle_id}/credentials/{credential_id}"), requestconfig.WithSpanAttribute("anthropic.organization.claude_tag.bundle.id", params.BundleID), requestconfig.WithSpanAttribute("anthropic.organization.claude_tag.bundle.credential.id", credentialID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Change a credential of a Bundle. It keeps its identifier. If any field is
// refused, no field is stored. A field left out is unchanged. You must include the
// secret if the update lets the credential match requests that it did not match
// before or changes a setting in `auth`. A credential whose `read_only` is true is
// changed in claude.ai.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaBundleAttachmentNotSupported] (HTTP 400)
//   - [ErrorCodeBetaBundleOnCall] (HTTP 400)
//   - [ErrorCodeBetaCMEKNotRuledOut] (HTTP 400)
//   - [ErrorCodeBetaCMEKOperationUnsupported] (HTTP 400)
//   - [ErrorCodeBetaCredentialAuthRequired] (HTTP 400)
//   - [ErrorCodeBetaCredentialHostNotAllowed] (HTTP 400)
//   - [ErrorCodeBetaCredentialHostRestricted] (HTTP 400)
//   - [ErrorCodeBetaCredentialLimitExceeded] (HTTP 400)
//   - [ErrorCodeBetaCredentialReadOnly] (HTTP 400)
//   - [ErrorCodeBetaAPIKeyScopeMissing] (HTTP 403)
//   - [ErrorCodeBetaClaudeTagWritesNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaComplianceConfigurationRestricted] (HTTP 403)
//   - [ErrorCodeBetaOrganizationLevelScopedAPIKeyRequired] (HTTP 403)
//   - [ErrorCodeBetaRemoteSessionsNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaCredentialAlreadyExists] (HTTP 409)
//   - [ErrorCodeBetaCredentialHostInUse] (HTTP 409)
//   - [ErrorCodeBetaSlackChannelSetUpSettingsConflict] (HTTP 409)
func (r *BetaOrganizationClaudeTagBundleCredentialService) Update(ctx context.Context, credentialID string, params BetaOrganizationClaudeTagBundleCredentialUpdateParams, opts ...option.RequestOption) (res *BetaClaudeTagBundleCredential, err error) {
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
	opts = append([]option.RequestOption{option.WithHeader("anthropic-beta", "experimental-claude-tag-2026-10-21")}, opts...)
	if params.BundleID == "" {
		err = errors.New("missing required bundle_id parameter")
		return nil, err
	}
	if credentialID == "" {
		err = errors.New("missing required credential_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/claude_tag/bundles/%s/credentials/%s", requestconfig.EscapePathSegment(params.BundleID), requestconfig.EscapePathSegment(credentialID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.claude_tag.bundles.credentials.update", "/v1/organizations/claude_tag/bundles/{bundle_id}/credentials/{credential_id}"), requestconfig.WithSpanAttribute("anthropic.organization.claude_tag.bundle.id", params.BundleID), requestconfig.WithSpanAttribute("anthropic.organization.claude_tag.bundle.credential.id", credentialID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// List the credentials a Bundle holds, newest first by `created_at`. No secret is
// returned.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaAPIKeyScopeMissing] (HTTP 403)
//   - [ErrorCodeBetaClaudeTagWritesNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaComplianceConfigurationRestricted] (HTTP 403)
//   - [ErrorCodeBetaOrganizationLevelScopedAPIKeyRequired] (HTTP 403)
func (r *BetaOrganizationClaudeTagBundleCredentialService) List(ctx context.Context, bundleID string, params BetaOrganizationClaudeTagBundleCredentialListParams, opts ...option.RequestOption) (res *pagination.PageCursor[BetaClaudeTagBundleCredential], err error) {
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
	opts = append([]option.RequestOption{option.WithHeader("anthropic-beta", "experimental-claude-tag-2026-10-21"), option.WithResponseInto(&raw)}, opts...)
	if bundleID == "" {
		err = errors.New("missing required bundle_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/claude_tag/bundles/%s/credentials", requestconfig.EscapePathSegment(bundleID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.claude_tag.bundles.credentials.list", "/v1/organizations/claude_tag/bundles/{bundle_id}/credentials", "limit", "page"), requestconfig.WithSpanAttribute("anthropic.organization.claude_tag.bundle.id", bundleID))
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

// List the credentials a Bundle holds, newest first by `created_at`. No secret is
// returned.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaAPIKeyScopeMissing] (HTTP 403)
//   - [ErrorCodeBetaClaudeTagWritesNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaComplianceConfigurationRestricted] (HTTP 403)
//   - [ErrorCodeBetaOrganizationLevelScopedAPIKeyRequired] (HTTP 403)
func (r *BetaOrganizationClaudeTagBundleCredentialService) ListAutoPaging(ctx context.Context, bundleID string, params BetaOrganizationClaudeTagBundleCredentialListParams, opts ...option.RequestOption) *pagination.PageCursorAutoPager[BetaClaudeTagBundleCredential] {
	return pagination.NewPageCursorAutoPager(r.List(ctx, bundleID, params, opts...))
}

// Delete a credential and the access to hosts that it gave. Claude Tag stops
// sending it within about a minute. This does not revoke the secret at the
// service. You cannot undo a deletion.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaBundleAttachmentNotSupported] (HTTP 400)
//   - [ErrorCodeBetaBundleOnCall] (HTTP 400)
//   - [ErrorCodeBetaCredentialReadOnly] (HTTP 400)
//   - [ErrorCodeBetaAPIKeyScopeMissing] (HTTP 403)
//   - [ErrorCodeBetaClaudeTagCredentialsNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaClaudeTagWritesNotEnabled] (HTTP 403)
//   - [ErrorCodeBetaComplianceConfigurationRestricted] (HTTP 403)
//   - [ErrorCodeBetaOrganizationLevelScopedAPIKeyRequired] (HTTP 403)
//   - [ErrorCodeBetaSlackChannelSetUpSettingsConflict] (HTTP 409)
func (r *BetaOrganizationClaudeTagBundleCredentialService) Delete(ctx context.Context, credentialID string, params BetaOrganizationClaudeTagBundleCredentialDeleteParams, opts ...option.RequestOption) (res *BetaClaudeTagDeletedBundleCredential, err error) {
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
	opts = append([]option.RequestOption{option.WithHeader("anthropic-beta", "experimental-claude-tag-2026-10-21")}, opts...)
	if params.BundleID == "" {
		err = errors.New("missing required bundle_id parameter")
		return nil, err
	}
	if credentialID == "" {
		err = errors.New("missing required credential_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/claude_tag/bundles/%s/credentials/%s", requestconfig.EscapePathSegment(params.BundleID), requestconfig.EscapePathSegment(credentialID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.claude_tag.bundles.credentials.delete", "/v1/organizations/claude_tag/bundles/{bundle_id}/credentials/{credential_id}"), requestconfig.WithSpanAttribute("anthropic.organization.claude_tag.bundle.id", params.BundleID), requestconfig.WithSpanAttribute("anthropic.organization.claude_tag.bundle.credential.id", credentialID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// A secret a Bundle holds for an outside service. Claude Tag adds it to the
// requests that a session sends to that service, and does not give it to the
// session.
type BetaClaudeTagBundleCredential struct {
	// The credential's identifier. Starts with `apc_`.
	ID string `json:"id" api:"required"`
	// The hosts the credential is sent to. An entry is a hostname, or `*.` followed by
	// a domain, which covers the hosts under that domain and not the domain itself.
	// Never empty.
	AllowedHosts []string `json:"allowed_hosts" api:"required"`
	// How the credential authenticates.
	Auth BetaClaudeTagBundleCredentialAuthUnion `json:"auth" api:"required"`
	// The Bundle's identifier. Starts with `capp_`.
	BundleID string `json:"bundle_id" api:"required"`
	// Time the credential was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The credential's name. Always set.
	DisplayName string `json:"display_name" api:"required"`
	// Time the credential was last sent. Null when it never was. It can trail the last
	// use.
	LastUsedAt time.Time `json:"last_used_at" api:"required" format:"date-time"`
	// The starts of the paths the credential is sent to. Empty when every path is
	// allowed. Null when `read_only` is true.
	PathPrefixes []string `json:"path_prefixes" api:"required"`
	// True when this API cannot update or delete the credential. A person changes it
	// in claude.ai.
	ReadOnly bool                      `json:"read_only" api:"required"`
	Type     constant.BundleCredential `json:"type" default:"bundle_credential"`
	// Time of the last change to the credential.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		redacted
		ID           respjson.Field
		AllowedHosts respjson.Field
		Auth         respjson.Field
		BundleID     respjson.Field
		CreatedAt    respjson.Field
		DisplayName  respjson.Field
		LastUsedAt   respjson.Field
		PathPrefixes respjson.Field
		ReadOnly     respjson.Field
		Type         respjson.Field
		UpdatedAt    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// A credential of the type `anthropic_oidc`, which is managed in claude.ai.
type BetaClaudeTagBundleCredentialAnthropicOIDCAuth struct {
	Type constant.AnthropicOIDC `json:"type" default:"anthropic_oidc"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// How a credential authenticates. A response can have a type that is not listed
// here.
//
// BetaClaudeTagBundleCredentialAuthUnion contains all possible properties and
// values from [BetaClaudeTagBundleCredentialBearerAuth],
// [BetaClaudeTagBundleCredentialBasicAuth],
// [BetaClaudeTagBundleCredentialAnthropicOIDCAuth],
// [BetaClaudeTagBundleCredentialAWSSigV4Auth],
// [BetaClaudeTagBundleCredentialBodyParamAuthResp],
// [BetaClaudeTagBundleCredentialGCPServiceAccountKeyAuth],
// [BetaClaudeTagBundleCredentialMCPOAuthAuth],
// [BetaClaudeTagBundleCredentialOAuth2AuthorizationCodeAuth],
// [BetaClaudeTagBundleCredentialOAuth2ClientCredentialsAuth],
// [BetaClaudeTagBundleCredentialOAuth2JWTBearerAuth],
// [BetaClaudeTagBundleCredentialGCPIAPAuth].
//
// Use the [BetaClaudeTagBundleCredentialAuthUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaClaudeTagBundleCredentialAuthUnion struct {
	// This field is from variant [BetaClaudeTagBundleCredentialBearerAuth].
	Headers []BetaClaudeTagBundleCredentialHeader `json:"headers"`
	// Any of "bearer", "basic", "anthropic_oidc", "aws_sigv4", "body_param",
	// "gcp_service_account_key", "mcp_oauth", "oauth2_authorization_code",
	// "oauth2_client_credentials", "oauth2_jwt_bearer", "gcp_iap".
	Type    string `json:"type"`
	Scope   string `json:"scope"`
	Subject string `json:"subject"`
	// This field is from variant [BetaClaudeTagBundleCredentialOAuth2JWTBearerAuth].
	Audience string `json:"audience"`
	// This field is from variant [BetaClaudeTagBundleCredentialOAuth2JWTBearerAuth].
	Issuer string `json:"issuer"`
	// This field is from variant [BetaClaudeTagBundleCredentialOAuth2JWTBearerAuth].
	JWTLifetimeSeconds int64 `json:"jwt_lifetime_seconds"`
	// This field is from variant [BetaClaudeTagBundleCredentialOAuth2JWTBearerAuth].
	TokenEndpoint string `json:"token_endpoint"`
	JSON          struct {
		redacted
		Headers            respjson.Field
		Type               respjson.Field
		Scope              respjson.Field
		Subject            respjson.Field
		Audience           respjson.Field
		Issuer             respjson.Field
		JWTLifetimeSeconds respjson.Field
		TokenEndpoint      respjson.Field
		raw                string
	} `json:"-"`
}

func BetaClaudeTagBundleCredentialAuthParamOfBearer(headers []BetaClaudeTagBundleCredentialHeaderParam) BetaClaudeTagBundleCredentialAuthParamUnion {
	var bearer BetaClaudeTagBundleCredentialBearerAuthParam
	bearer.Headers = headers
	return BetaClaudeTagBundleCredentialAuthParamUnion{OfBearer: &bearer}
}

func BetaClaudeTagBundleCredentialAuthParamOfBasic(password string, username string) BetaClaudeTagBundleCredentialAuthParamUnion {
	var basic BetaClaudeTagBundleCredentialBasicAuthParam
	basic.Password = password
	basic.Username = username
	return BetaClaudeTagBundleCredentialAuthParamUnion{OfBasic: &basic}
}

func BetaClaudeTagBundleCredentialAuthParamOfGCPServiceAccountKey(key string, scope string) BetaClaudeTagBundleCredentialAuthParamUnion {
	var gcpServiceAccountKey BetaClaudeTagBundleCredentialGCPServiceAccountKeyAuthParam
	gcpServiceAccountKey.Key = key
	gcpServiceAccountKey.Scope = scope
	return BetaClaudeTagBundleCredentialAuthParamUnion{OfGCPServiceAccountKey: &gcpServiceAccountKey}
}

// How the credential authenticates, with its secret.
//
// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaClaudeTagBundleCredentialAuthParamUnion struct {
	OfBearer               *BetaClaudeTagBundleCredentialBearerAuthParam               `json:",omitzero,inline" variant:"bearer"`
	OfBasic                *BetaClaudeTagBundleCredentialBasicAuthParam                `json:",omitzero,inline" variant:"basic"`
	OfGCPServiceAccountKey *BetaClaudeTagBundleCredentialGCPServiceAccountKeyAuthParam `json:",omitzero,inline" variant:"gcp_service_account_key"`
	OfOAuth2JWTBearer      *BetaClaudeTagBundleCredentialOAuth2JWTBearerAuthParam      `json:",omitzero,inline" variant:"oauth2_jwt_bearer"`
	paramUnion             `discriminator:"type"`
}

func BetaClaudeTagBundleCredentialAuthUpdateParamOfBearer(headers []BetaClaudeTagBundleCredentialHeaderParam) BetaClaudeTagBundleCredentialAuthUpdateUnionParam {
	var bearer BetaClaudeTagBundleCredentialBearerAuthParam
	bearer.Headers = headers
	return BetaClaudeTagBundleCredentialAuthUpdateUnionParam{OfBearer: &bearer}
}

func BetaClaudeTagBundleCredentialAuthUpdateParamOfBasic(password string, username string) BetaClaudeTagBundleCredentialAuthUpdateUnionParam {
	var basic BetaClaudeTagBundleCredentialBasicAuthParam
	basic.Password = password
	basic.Username = username
	return BetaClaudeTagBundleCredentialAuthUpdateUnionParam{OfBasic: &basic}
}

// How the credential authenticates.
//
// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaClaudeTagBundleCredentialAuthUpdateUnionParam struct {
	OfBearer               *BetaClaudeTagBundleCredentialBearerAuthParam                     `json:",omitzero,inline" variant:"bearer"`
	OfBasic                *BetaClaudeTagBundleCredentialBasicAuthParam                      `json:",omitzero,inline" variant:"basic"`
	OfGCPServiceAccountKey *BetaClaudeTagBundleCredentialGCPServiceAccountKeyAuthUpdateParam `json:",omitzero,inline" variant:"gcp_service_account_key"`
	OfOAuth2JWTBearer      *BetaClaudeTagBundleCredentialOAuth2JWTBearerAuthUpdateParam      `json:",omitzero,inline" variant:"oauth2_jwt_bearer"`
	paramUnion             `discriminator:"type"`
}

// A credential of the type `aws_sigv4`, which is managed in claude.ai.
type BetaClaudeTagBundleCredentialAWSSigV4Auth struct {
	Type constant.AWSSigV4 `json:"type" default:"aws_sigv4"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The credential sends a username and password by HTTP Basic authentication.
// Neither is returned.
type BetaClaudeTagBundleCredentialBasicAuth struct {
	Type constant.Basic `json:"type" default:"basic"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Send a username and password by HTTP Basic authentication.
//
// The properties Password, Type, Username are required.
type BetaClaudeTagBundleCredentialBasicAuthParam struct {
	// The password, up to 8,192 bytes. It can be empty. Never returned.
	Password string `json:"password" api:"required"`
	// The username, 1 to 512 bytes. Never returned.
	Username string `json:"username" api:"required"`
	// This field can be elided, and will marshal its zero value as "basic".
	Type constant.Basic `json:"type" default:"basic"`
	paramObj
}

// The credential sends fixed headers.
type BetaClaudeTagBundleCredentialBearerAuth struct {
	// The headers it sends. Their values are never returned.
	Headers []BetaClaudeTagBundleCredentialHeader `json:"headers" api:"required"`
	Type    constant.Bearer                       `json:"type" default:"bearer"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Headers     respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Send fixed headers. Each replaces a header of the same name that the session
// sent.
//
// The properties Headers, Type are required.
type BetaClaudeTagBundleCredentialBearerAuthParam struct {
	// The headers to send, 1 to 16.
	Headers []BetaClaudeTagBundleCredentialHeaderParam `json:"headers,omitzero" api:"required"`
	// This field can be elided, and will marshal its zero value as "bearer".
	Type constant.Bearer `json:"type" default:"bearer"`
	paramObj
}

// A credential of the type `body_param`, which is managed in claude.ai.
type BetaClaudeTagBundleCredentialBodyParamAuthResp struct {
	Type constant.BodyParam `json:"type" default:"body_param"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// A credential of the type `gcp_iap`, which is managed in claude.ai.
type BetaClaudeTagBundleCredentialGCPIAPAuth struct {
	Type constant.GCPIAP `json:"type" default:"gcp_iap"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// An access token that Claude Tag gets with a Google Cloud service-account key.
type BetaClaudeTagBundleCredentialGCPServiceAccountKeyAuth struct {
	// The scope of its access tokens.
	Scope string `json:"scope" api:"required"`
	// The email address of the Google Workspace user it acts as. Null when it acts as
	// the service account.
	Subject string                        `json:"subject" api:"required"`
	Type    constant.GCPServiceAccountKey `json:"type" default:"gcp_service_account_key"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Scope       respjson.Field
		Subject     respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Send an access token that Claude Tag gets with a Google Cloud service-account
// key.
//
// The properties Key, Scope, Type are required.
type BetaClaudeTagBundleCredentialGCPServiceAccountKeyAuthParam struct {
	// The JSON key file of a Google Cloud service account. Never returned.
	Key string `json:"key" api:"required"`
	// One or more OAuth scopes, separated by spaces.
	Scope string `json:"scope" api:"required"`
	// The email address of the Google Workspace user to act as. Null acts as the
	// service account.
	Subject param.Opt[string] `json:"subject,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "gcp_service_account_key".
	Type constant.GCPServiceAccountKey `json:"type" default:"gcp_service_account_key"`
	paramObj
}

// Send an access token that Claude Tag gets with a Google Cloud service-account
// key. A field left out is unchanged.
//
// The property Type is required.
type BetaClaudeTagBundleCredentialGCPServiceAccountKeyAuthUpdateParam struct {
	// The email address of the Google Workspace user to act as. Null acts as the
	// service account.
	Subject param.Opt[string] `json:"subject,omitzero"`
	// The JSON key file of a Google Cloud service account. Required when the update
	// changes another field of `auth` or lets the credential match requests that it
	// did not match before. Never returned.
	Key param.Opt[string] `json:"key,omitzero"`
	// One or more OAuth scopes, separated by spaces.
	Scope param.Opt[string] `json:"scope,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "gcp_service_account_key".
	Type constant.GCPServiceAccountKey `json:"type" default:"gcp_service_account_key"`
	paramObj
}

// A header a credential sends.
type BetaClaudeTagBundleCredentialHeader struct {
	// The header's name.
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// A header for a credential to send.
//
// The properties Name, Value are required.
type BetaClaudeTagBundleCredentialHeaderParam struct {
	// An HTTP header name, up to 128 bytes.
	Name string `json:"name" api:"required"`
	// The header's whole value, with any scheme, as in `Bearer sk_...`. Up to 8,192
	// bytes. Never returned.
	Value string `json:"value" api:"required"`
	paramObj
}

// A credential of the type `mcp_oauth`, which is managed in claude.ai.
type BetaClaudeTagBundleCredentialMCPOAuthAuth struct {
	Type constant.MCPOAuth `json:"type" default:"mcp_oauth"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// A credential of the type `oauth2_authorization_code`, which is managed in
// claude.ai.
type BetaClaudeTagBundleCredentialOAuth2AuthorizationCodeAuth struct {
	Type constant.OAuth2AuthorizationCode `json:"type" default:"oauth2_authorization_code"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// A credential of the type `oauth2_client_credentials`, which is managed in
// claude.ai.
type BetaClaudeTagBundleCredentialOAuth2ClientCredentialsAuth struct {
	Type constant.OAuth2ClientCredentials `json:"type" default:"oauth2_client_credentials"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// An access token that Claude Tag gets with a signed JWT (RFC 7523).
type BetaClaudeTagBundleCredentialOAuth2JWTBearerAuth struct {
	// The JWT's `aud` claim.
	Audience string `json:"audience" api:"required"`
	// The JWT's `iss` claim.
	Issuer string `json:"issuer" api:"required"`
	// How many seconds each JWT is valid.
	JWTLifetimeSeconds int64 `json:"jwt_lifetime_seconds" api:"required"`
	// The JWT's `scope` claim. Null when it has none.
	Scope string `json:"scope" api:"required"`
	// The JWT's `sub` claim. Null when it has none.
	Subject string `json:"subject" api:"required"`
	// The URL that exchanges the JWT for an access token.
	TokenEndpoint string                   `json:"token_endpoint" api:"required"`
	Type          constant.OAuth2JWTBearer `json:"type" default:"oauth2_jwt_bearer"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		redacted
		Audience           respjson.Field
		Issuer             respjson.Field
		JWTLifetimeSeconds respjson.Field
		Scope              respjson.Field
		Subject            respjson.Field
		TokenEndpoint      respjson.Field
		Type               respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Send an access token that Claude Tag gets with a signed JWT (RFC 7523).
//
// The properties Audience, Issuer, PrivateKey, TokenEndpoint, Type are required.
type BetaClaudeTagBundleCredentialOAuth2JWTBearerAuthParam struct {
	// The JWT's `aud` claim.
	Audience string `json:"audience" api:"required"`
	// The JWT's `iss` claim.
	Issuer string `json:"issuer" api:"required"`
	// An unencrypted RSA private key in PEM format. Never returned.
	PrivateKey string `json:"private_key" api:"required"`
	// The HTTPS URL that exchanges the JWT for an access token.
	TokenEndpoint string `json:"token_endpoint" api:"required"`
	// How many seconds each JWT is valid, 1 to 3,600. Defaults to 300.
	JWTLifetimeSeconds param.Opt[int64] `json:"jwt_lifetime_seconds,omitzero"`
	// The JWT's `scope` claim. Null sends none.
	Scope param.Opt[string] `json:"scope,omitzero"`
	// The JWT's `sub` claim. Null sends none.
	Subject param.Opt[string] `json:"subject,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "oauth2_jwt_bearer".
	Type constant.OAuth2JWTBearer `json:"type" default:"oauth2_jwt_bearer"`
	paramObj
}

// Send an access token that Claude Tag gets with a signed JWT (RFC 7523). A field
// left out is unchanged.
//
// The property Type is required.
type BetaClaudeTagBundleCredentialOAuth2JWTBearerAuthUpdateParam struct {
	// How many seconds each JWT is valid, 1 to 3,600. Null resets it to 300.
	JWTLifetimeSeconds param.Opt[int64] `json:"jwt_lifetime_seconds,omitzero"`
	// The JWT's `scope` claim. Null sends none.
	Scope param.Opt[string] `json:"scope,omitzero"`
	// The JWT's `sub` claim. Null sends none.
	Subject param.Opt[string] `json:"subject,omitzero"`
	// The JWT's `aud` claim.
	Audience param.Opt[string] `json:"audience,omitzero"`
	// The JWT's `iss` claim.
	Issuer param.Opt[string] `json:"issuer,omitzero"`
	// An unencrypted RSA private key in PEM format. Required when the update changes
	// another field of `auth` or lets the credential match requests that it did not
	// match before. A new key sent alone keeps the current `token_endpoint`, so check
	// that URL first. Never returned.
	PrivateKey param.Opt[string] `json:"private_key,omitzero"`
	// The HTTPS URL that exchanges the JWT for an access token.
	TokenEndpoint param.Opt[string] `json:"token_endpoint,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "oauth2_jwt_bearer".
	Type constant.OAuth2JWTBearer `json:"type" default:"oauth2_jwt_bearer"`
	paramObj
}

// Confirms that a credential was deleted.
type BetaClaudeTagDeletedBundleCredential struct {
	// The identifier the credential had.
	BundleCredentialID string                           `json:"bundle_credential_id" api:"required"`
	Type               constant.BundleCredentialDeleted `json:"type" default:"bundle_credential_deleted"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BundleCredentialID respjson.Field
		Type               respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

type BetaOrganizationClaudeTagBundleCredentialNewParams struct {
	// The hosts to send the credential to. 1 to 100 entries. An entry is a hostname,
	// or `*.` followed by a domain.
	AllowedHosts []string `json:"allowed_hosts,omitzero" api:"required"`
	// How the credential authenticates.
	Auth BetaClaudeTagBundleCredentialAuthParamUnion `json:"auth,omitzero" api:"required"`
	// A single-line name, up to 255 characters.
	DisplayName string `json:"display_name" api:"required"`
	// The starts of the paths to send the credential to. Up to 8 entries of up to 128
	// bytes, each starting with `/`. Null or an empty list allows every path.
	PathPrefixes []string `json:"path_prefixes,omitzero"`
	// This endpoint is in beta: requests must send
	// `experimental-claude-tag-2026-10-21` in this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

type BetaOrganizationClaudeTagBundleCredentialGetParams struct {
	// The Bundle's identifier, starting with `capp_`.
	BundleID string `path:"bundle_id" api:"required" json:"-"`
	// This endpoint is in beta: requests must send
	// `experimental-claude-tag-2026-10-21` in this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

type BetaOrganizationClaudeTagBundleCredentialUpdateParams struct {
	// The Bundle's identifier, starting with `capp_`.
	BundleID string `path:"bundle_id" api:"required" json:"-"`
	// A single-line name, up to 255 characters.
	DisplayName param.Opt[string] `json:"display_name,omitzero"`
	// The starts of the paths to send the credential to, as the whole list. Up to 8
	// entries of up to 128 bytes, each starting with `/`. Null or an empty list allows
	// every path.
	PathPrefixes []string `json:"path_prefixes,omitzero"`
	// The hosts to send the credential to, as the whole list. 1 to 100 entries. An
	// entry is a hostname, or `*.` followed by a domain.
	AllowedHosts []string `json:"allowed_hosts,omitzero"`
	// How the credential authenticates. Its `type` must match the credential's. For
	// `bearer` and `basic`, it replaces the whole object. For
	// `gcp_service_account_key` and `oauth2_jwt_bearer`, a field left out is
	// unchanged.
	Auth BetaClaudeTagBundleCredentialAuthUpdateUnionParam `json:"auth,omitzero"`
	// This endpoint is in beta: requests must send
	// `experimental-claude-tag-2026-10-21` in this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

type BetaOrganizationClaudeTagBundleCredentialListParams struct {
	// Number of items to return per page, between 1 and 100. Defaults to 20.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Opaque cursor from a previous response's `next_page`.
	Page param.Opt[string] `query:"page,omitzero" json:"-"`
	// This endpoint is in beta: requests must send
	// `experimental-claude-tag-2026-10-21` in this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

type BetaOrganizationClaudeTagBundleCredentialDeleteParams struct {
	// The Bundle's identifier, starting with `capp_`.
	BundleID string `path:"bundle_id" api:"required" json:"-"`
	// This endpoint is in beta: requests must send
	// `experimental-claude-tag-2026-10-21` in this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}
