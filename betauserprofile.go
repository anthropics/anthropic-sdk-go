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
	"github.com/anthropics/anthropic-sdk-go/v2/internal/paramutil"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/pagination"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/respjson"
	"github.com/anthropics/anthropic-sdk-go/v2/shared/constant"
)

// Register the end customers that your platform serves, so each request can name
// who it's for. To get started, see the
// [User profiles guide](https://platform.claude.com/docs/en/manage-claude/user-profiles).
//
// BetaUserProfileService contains methods and other services that help with
// interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaUserProfileService] method instead.
type BetaUserProfileService struct {
	Options          []option.RequestOption
	ActionURLs       BetaUserProfileActionURLService
	EligibilityLists BetaUserProfileEligibilityListService
	Providers        BetaUserProfileProviderService
}

// NewBetaUserProfileService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewBetaUserProfileService(opts ...option.RequestOption) (r BetaUserProfileService) {
	r = BetaUserProfileService{}
	r.Options = opts
	r.ActionURLs = NewBetaUserProfileActionURLService(opts...)
	r.EligibilityLists = NewBetaUserProfileEligibilityListService(opts...)
	r.Providers = NewBetaUserProfileProviderService(opts...)
	return
}

// Register one of your end customers and get the ID to send on the requests you
// make for them.
//
// See the
// [User profiles guide](https://platform.claude.com/docs/en/manage-claude/user-profiles#create-a-profile-for-each-end-customer)
// for what to send.
func (r *BetaUserProfileService) New(ctx context.Context, params BetaUserProfileNewParams, opts ...option.RequestOption) (res *BetaUserProfile, err error) {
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
	if !param.IsOmitted(params.WorkspaceID) {
		opts = append(opts, option.WithHeader("anthropic-workspace-id", fmt.Sprintf("%v", params.WorkspaceID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "v1/user_profiles"
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.user_profiles.create", "/v1/user_profiles"), requestconfig.WithSpanCreatedID("anthropic.user_profile.id", &res, func(created *BetaUserProfile) string { return created.ID }))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Get a user profile by ID to check the details stored for it.
//
// See the
// [User profiles guide](https://platform.claude.com/docs/en/manage-claude/user-profiles)
// for how to set up and manage profiles.
func (r *BetaUserProfileService) Get(ctx context.Context, userProfileID string, query BetaUserProfileGetParams, opts ...option.RequestOption) (res *BetaUserProfile, err error) {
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
	if !param.IsOmitted(query.WorkspaceID) {
		opts = append(opts, option.WithHeader("anthropic-workspace-id", fmt.Sprintf("%v", query.WorkspaceID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if userProfileID == "" {
		err = errors.New("missing required user_profile_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/user_profiles/%s", requestconfig.EscapePathSegment(userProfileID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.user_profiles.retrieve", "/v1/user_profiles/{user_profile_id}"), requestconfig.WithSpanAttribute("anthropic.user_profile.id", userProfileID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Change the details of a user profile, leaving the fields that you don't send as
// they are.
//
// See the
// [User profiles guide](https://platform.claude.com/docs/en/manage-claude/user-profiles#update-a-profile)
// for how each field is updated.
func (r *BetaUserProfileService) Update(ctx context.Context, userProfileID string, params BetaUserProfileUpdateParams, opts ...option.RequestOption) (res *BetaUserProfile, err error) {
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
	if !param.IsOmitted(params.WorkspaceID) {
		opts = append(opts, option.WithHeader("anthropic-workspace-id", fmt.Sprintf("%v", params.WorkspaceID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if userProfileID == "" {
		err = errors.New("missing required user_profile_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/user_profiles/%s", requestconfig.EscapePathSegment(userProfileID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.user_profiles.update", "/v1/user_profiles/{user_profile_id}"), requestconfig.WithSpanAttribute("anthropic.user_profile.id", userProfileID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// List the user profiles in your organization, newest first by default.
//
// See the
// [User profiles guide](https://platform.claude.com/docs/en/manage-claude/user-profiles)
// for how to set up and manage profiles.
func (r *BetaUserProfileService) List(ctx context.Context, params BetaUserProfileListParams, opts ...option.RequestOption) (res *pagination.PageCursor[BetaUserProfile], err error) {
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
	if !param.IsOmitted(params.WorkspaceID) {
		opts = append(opts, option.WithHeader("anthropic-workspace-id", fmt.Sprintf("%v", params.WorkspaceID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/user_profiles"
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.user_profiles.list", "/v1/user_profiles", "enforcement_status", "limit", "order", "order_by", "page"))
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

// List the user profiles in your organization, newest first by default.
//
// See the
// [User profiles guide](https://platform.claude.com/docs/en/manage-claude/user-profiles)
// for how to set up and manage profiles.
func (r *BetaUserProfileService) ListAutoPaging(ctx context.Context, params BetaUserProfileListParams, opts ...option.RequestOption) *pagination.PageCursorAutoPager[BetaUserProfile] {
	return pagination.NewPageCursorAutoPager(r.List(ctx, params, opts...))
}

// Delete a user profile, for example when the end customer closes their account.
//
// Stop sending the profile's ID first. See the
// [User profiles guide](https://platform.claude.com/docs/en/manage-claude/user-profiles#delete-a-profile)
// for what happens after a delete.
func (r *BetaUserProfileService) Delete(ctx context.Context, userProfileID string, body BetaUserProfileDeleteParams, opts ...option.RequestOption) (res *BetaDeletedUserProfile, err error) {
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
	if !param.IsOmitted(body.WorkspaceID) {
		opts = append(opts, option.WithHeader("anthropic-workspace-id", fmt.Sprintf("%v", body.WorkspaceID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if userProfileID == "" {
		err = errors.New("missing required user_profile_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/user_profiles/%s", requestconfig.EscapePathSegment(userProfileID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.user_profiles.delete", "/v1/user_profiles/{user_profile_id}"), requestconfig.WithSpanAttribute("anthropic.user_profile.id", userProfileID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Create a link that sends the profile's end customer to the Verification Portal
// from Claude Platform on AWS.
//
// On the Claude API, create an action URL instead. See
// [Send an end customer a link to the Verification Portal](https://platform.claude.com/docs/en/manage-claude/user-profiles-verification-portal)
// for when to create the link and what the end customer sees.
func (r *BetaUserProfileService) NewEnrollmentURL(ctx context.Context, userProfileID string, body BetaUserProfileNewEnrollmentURLParams, opts ...option.RequestOption) (res *BetaUserProfileEnrollmentURL, err error) {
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
	if !param.IsOmitted(body.WorkspaceID) {
		opts = append(opts, option.WithHeader("anthropic-workspace-id", fmt.Sprintf("%v", body.WorkspaceID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if userProfileID == "" {
		err = errors.New("missing required user_profile_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/user_profiles/%s/enrollment_url", requestconfig.EscapePathSegment(userProfileID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.user_profiles.create_enrollment_url", "/v1/user_profiles/{user_profile_id}/enrollment_url"), requestconfig.WithSpanAttribute("anthropic.user_profile.id", userProfileID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

type BetaDeletedUserProfile struct {
	// Identifier of the deleted user profile, prefixed `uprof_`.
	ID string `json:"id" api:"required"`
	// Object type. Always `user_profile_deleted`.
	Type constant.UserProfileDeleted `json:"type" default:"user_profile_deleted"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaDeletedUserProfile) RawJSON() string { return r.JSON.raw }
func (r *BetaDeletedUserProfile) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A record of an entity that the platform serves through the API, such as an
// end-user of the platform's product or a company that the platform resells Claude
// access to.
//
// A Messages, Message Batches or token counting request can send a profile's `id`
// in the `anthropic-user-profile-id` header to attribute the request to that
// entity.
type BetaUserProfile struct {
	// Unique identifier for this user profile, prefixed `uprof_`.
	ID string `json:"id" api:"required"`
	// How the platform uses the API for this entity: `application` (default) or
	// `passthrough`. Absent under the legacy `user-profiles-2026-03-24` beta header.
	//
	// Any of "application", "passthrough".
	AccessType BetaUserProfileAccessType `json:"access_type" api:"required"`
	// When this user profile was created, in RFC 3339 format.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The enforcement actions open on this profile; empty when none is open. Absent
	// under the `user-profiles-2026-09-04` and earlier beta headers.
	EnforcementActions []BetaUserProfileEnforcementActionUnion `json:"enforcement_actions" api:"required"`
	// Anthropic's enforcement status of this profile, from its open enforcement
	// actions and any identity check under review, by the first rule that applies:
	// `banned` while any open action is a `ban`; `pending` while a restriction that an
	// identity check can clear is open, the end user has submitted that check,
	// Anthropic's review of it has not ended, and no open action's `reason` is
	// `account_compromise`; `restricted` while any action is open; `unrestricted`
	// while none is. Absent under the `user-profiles-2026-09-04` and earlier beta
	// headers.
	//
	// Any of "unrestricted", "pending", "restricted", "banned".
	EnforcementStatus BetaUserProfileEnforcementStatus `json:"enforcement_status" api:"required"`
	// Details about the entity this profile represents, as the platform states them;
	// not verified by Anthropic. Every field is present, `null` until the platform
	// supplies a value. Absent under the legacy `user-profiles-2026-03-24` and
	// `user-profiles-2026-08-18` beta headers, which serve `reference_id` as the
	// top-level `external_id` and, under `user-profiles-2026-08-18`, `onboarded_at` as
	// `external_user_onboarded_at`.
	ExternalUserDetails BetaUserProfileExternalUserDetails `json:"external_user_details" api:"required"`
	// Arbitrary key-value metadata. Maximum 16 pairs, keys up to 64 chars, values up
	// to 512 chars.
	Metadata map[string]string `json:"metadata" api:"required"`
	// Real-world name of the entity this profile represents (company or individual).
	// For a company the platform resells Claude access to (`access_type`
	// `passthrough`) this is that company's name. `null` until the platform supplies
	// one.
	Name string `json:"name" api:"required"`
	// Policy attestations recorded on this profile, keyed by attestation key (for
	// example `efs_edc_20261119`). Each value says how the platform established the
	// attestation. Send the `platform-efs-attestation-2026-11-05` beta header to read
	// these; without that header this can be `{}` whatever the profile holds.
	PolicyAttestations map[string]BetaUserProfilePolicyAttestationUnion `json:"policy_attestations" api:"required"`
	// The profile's standing in each Anthropic program, such as the Cyber Verification
	// Program. Present when the request sends no user-profiles beta header; absent
	// under the `user-profiles-2026-09-04` and earlier beta headers, which serve
	// `trust_grants` instead.
	Programs BetaUserProfilePrograms `json:"programs" api:"required"`
	// Object type. Always `user_profile`.
	Type constant.UserProfile `json:"type" default:"user_profile"`
	// When this user profile was last modified, in RFC 3339 format. It normally also
	// updates shortly after Anthropic gives the profile an approval or withdraws one.
	// Other changes to the statuses that Anthropic reports do not always update it, so
	// read the status itself rather than watching this timestamp.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		AccessType          respjson.Field
		CreatedAt           respjson.Field
		EnforcementActions  respjson.Field
		EnforcementStatus   respjson.Field
		ExternalUserDetails respjson.Field
		Metadata            respjson.Field
		Name                respjson.Field
		PolicyAttestations  respjson.Field
		Programs            respjson.Field
		Type                respjson.Field
		UpdatedAt           respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaUserProfile) RawJSON() string { return r.JSON.raw }
func (r *BetaUserProfile) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the platform uses the API for this entity: `application` (default) or
// `passthrough`. Absent under the legacy `user-profiles-2026-03-24` beta header.
type BetaUserProfileAccessType string

const (
	// The user profile represents an individual end-user of a product that the
	// platform builds on the API. New profiles get this value by default.
	BetaUserProfileAccessTypeApplication BetaUserProfileAccessType = "application"
	// The user profile represents a company that the platform resells Claude access
	// to.
	BetaUserProfileAccessTypePassthrough BetaUserProfileAccessType = "passthrough"
)

// A user profile's standing in the Cyber Verification Program, which relaxes cyber
// safeguards for requests that name the profile.
type BetaUserProfileCyberProgram struct {
	// What a request that names the profile must allow to get the relaxed safeguards
	// of every `active` tier. `null` when no tier is `active`, and wherever `tiers` is
	// `{}`.
	Requirements BetaUserProfileCyberRequirements `json:"requirements" api:"required"`
	// `active` when at least one tier is `active`, or when the profile has the
	// program's access to earlier models. That access is not a tier: a profile that
	// has it alone reads `active` with every tier `inactive`, or with `tiers` `{}` on
	// a response that does not report tiers. When nothing is `active`, `pending` means
	// that an application or enrollment is under review, or that what Anthropic
	// approved does not yet apply to this profile, and `rejected` means that the
	// application or enrollment was declined.
	//
	// Any of "active", "pending", "rejected".
	Status BetaUserProfileProgramStatus `json:"status" api:"required"`
	// The program's tiers, keyed by tier: `a` (Specialized Access), `b` (Red Team
	// Access) and `c` (Defense Access). A response reports either every tier or none.
	// When it reports them, as retrieving the profile normally does, every tier has a
	// key, whether or not it applies to the profile. When it does not, as in the list
	// of user profiles, `tiers` is `{}`, which does not mean that the tiers are
	// inactive. No tier implies another, so read the tier you need. Anthropic may add
	// tiers; ignore a key you do not recognize.
	Tiers map[string]BetaUserProfileCyberTier `json:"tiers" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Requirements respjson.Field
		Status       respjson.Field
		Tiers        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaUserProfileCyberProgram) RawJSON() string { return r.JSON.raw }
func (r *BetaUserProfileCyberProgram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// What a request that names the profile must allow to get the relaxed safeguards
// of the profile's `active` tiers. A field reads `true` when at least one of those
// tiers has the requirement and Anthropic has not waived it on that tier for the
// profile. A request that does not meet a requirement is still served, without the
// relaxed safeguards of the tiers that have it. The values differ between profiles
// and can change, so read them rather than assuming them.
type BetaUserProfileCyberRequirements struct {
	// Whether Anthropic must be able to retain the request's inference data.
	DataRetention bool `json:"data_retention" api:"required"`
	// Whether Anthropic personnel must be allowed to review the data retained from the
	// request.
	HumanReview bool `json:"human_review" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DataRetention respjson.Field
		HumanReview   respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaUserProfileCyberRequirements) RawJSON() string { return r.JSON.raw }
func (r *BetaUserProfileCyberRequirements) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One tier of the Cyber Verification Program.
type BetaUserProfileCyberTier struct {
	// `active` when the tier applies to the profile, otherwise `inactive`. The
	// response does not say why a tier is `inactive`: it can be in review, declined,
	// withdrawn, never applied for, or approved but not applied to this profile.
	//
	// Any of "active", "inactive".
	Status BetaUserProfileCyberTierStatus `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaUserProfileCyberTier) RawJSON() string { return r.JSON.raw }
func (r *BetaUserProfileCyberTier) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `active` when the tier applies to the profile, otherwise `inactive`. The
// response does not say why a tier is `inactive`: it can be in review, declined,
// withdrawn, never applied for, or approved but not applied to this profile.
type BetaUserProfileCyberTierStatus string

const (
	BetaUserProfileCyberTierStatusActive   BetaUserProfileCyberTierStatus = "active"
	BetaUserProfileCyberTierStatusInactive BetaUserProfileCyberTierStatus = "inactive"
)

// One feature of Enterprise Frontier Safeguards.
type BetaUserProfileEfsFeature struct {
	// `active` when Anthropic has approved the entity the profile represents to use
	// the feature, otherwise `inactive`. `active` does not mean that the feature is
	// set up or switched on, which is a separate step.
	//
	// Any of "active", "inactive".
	Status BetaUserProfileEfsFeatureStatus `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaUserProfileEfsFeature) RawJSON() string { return r.JSON.raw }
func (r *BetaUserProfileEfsFeature) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `active` when Anthropic has approved the entity the profile represents to use
// the feature, otherwise `inactive`. `active` does not mean that the feature is
// set up or switched on, which is a separate step.
type BetaUserProfileEfsFeatureStatus string

const (
	BetaUserProfileEfsFeatureStatusActive   BetaUserProfileEfsFeatureStatus = "active"
	BetaUserProfileEfsFeatureStatusInactive BetaUserProfileEfsFeatureStatus = "inactive"
)

// A user profile's standing in Enterprise Frontier Safeguards, a program under
// which Anthropic approves the entity the profile represents and may approve any
// of the program's features.
type BetaUserProfileEfsProgram struct {
	// The program's features, keyed by feature: `data_retention_exemption` (use of
	// models that normally require data retention, without the data being retained),
	// `cmek` (customer-managed encryption keys) and `storage` (customer-owned
	// storage). Every feature that the caller's organization may read has a key,
	// whether or not it is approved; a missing key does not mean that the feature is
	// inactive. Anthropic may add features; ignore a key you do not recognize.
	Features map[string]BetaUserProfileEfsFeature `json:"features" api:"required"`
	// Anthropic's decision on the entity the profile represents: `pending` while it is
	// awaited, `active` once Anthropic has approved the entity for the program, or
	// `rejected` once Anthropic has declined or has removed the entity from the
	// program. `active` does not mean that any one feature is approved: read the
	// feature you need in `features`.
	//
	// Any of "active", "pending", "rejected".
	Status BetaUserProfileProgramStatus `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Features    respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaUserProfileEfsProgram) RawJSON() string { return r.JSON.raw }
func (r *BetaUserProfileEfsProgram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A limit Anthropic has placed on the entity this profile represents and not yet
// resolved, discriminated by `type`: `restriction` or `ban`. More types may be
// added; read a `type` you do not recognize as `restriction`.
//
// BetaUserProfileEnforcementActionUnion contains all possible properties and
// values from [BetaUserProfileEnforcementActionRestriction],
// [BetaUserProfileEnforcementActionBan].
//
// Use the [BetaUserProfileEnforcementActionUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaUserProfileEnforcementActionUnion struct {
	ID string `json:"id"`
	// This field is from variant [BetaUserProfileEnforcementActionRestriction].
	Action    BetaUserProfileEnforcementActionNextStep `json:"action"`
	ExpiresAt time.Time                                `json:"expires_at"`
	OpenedAt  time.Time                                `json:"opened_at"`
	// This field is from variant [BetaUserProfileEnforcementActionRestriction].
	Reason BetaUserProfileEnforcementActionReason `json:"reason"`
	// Any of "restriction", "ban".
	Type string `json:"type"`
	JSON struct {
		ID        respjson.Field
		Action    respjson.Field
		ExpiresAt respjson.Field
		OpenedAt  respjson.Field
		Reason    respjson.Field
		Type      respjson.Field
		raw       string
	} `json:"-"`
}

// anyBetaUserProfileEnforcementAction is implemented by each variant of
// [BetaUserProfileEnforcementActionUnion] to add type safety for the return type
// of [BetaUserProfileEnforcementActionUnion.AsAny]
type anyBetaUserProfileEnforcementAction interface {
	implBetaUserProfileEnforcementActionUnion()
}

func (BetaUserProfileEnforcementActionRestriction) implBetaUserProfileEnforcementActionUnion() {}
func (BetaUserProfileEnforcementActionBan) implBetaUserProfileEnforcementActionUnion()         {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaUserProfileEnforcementActionUnion.AsAny().(type) {
//	case anthropic.BetaUserProfileEnforcementActionRestriction:
//	case anthropic.BetaUserProfileEnforcementActionBan:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaUserProfileEnforcementActionUnion) AsAny() anyBetaUserProfileEnforcementAction {
	switch u.Type {
	case "restriction":
		return u.AsRestriction()
	case "ban":
		return u.AsBan()
	}
	return nil
}

func (u BetaUserProfileEnforcementActionUnion) AsRestriction() (v BetaUserProfileEnforcementActionRestriction) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaUserProfileEnforcementActionUnion) AsBan() (v BetaUserProfileEnforcementActionBan) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaUserProfileEnforcementActionUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaUserProfileEnforcementActionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Anthropic has stopped serving the end user where the ban applies and does not
// plan to serve them there again.
type BetaUserProfileEnforcementActionBan struct {
	// The action's ID (`enac_...`), stable while the action is open.
	ID string `json:"id" api:"required"`
	// Always `null`: the end user cannot clear a ban.
	//
	// Any of "verify".
	Action BetaUserProfileEnforcementActionNextStep `json:"action" api:"required"`
	// Always `null`: a ban has no end date.
	ExpiresAt time.Time `json:"expires_at" api:"required" format:"date-time"`
	// When Anthropic opened the action, in RFC 3339 format.
	OpenedAt time.Time `json:"opened_at" api:"required" format:"date-time"`
	// Why Anthropic placed the limit: `unsupported_region`, `fraud_or_abuse`,
	// `high_harm`, `usage_policy_violation`, `account_compromise` or `unspecified`.
	//
	// Any of "unsupported_region", "fraud_or_abuse", "high_harm",
	// "usage_policy_violation", "account_compromise", "unspecified".
	Reason BetaUserProfileEnforcementActionReason `json:"reason" api:"required"`
	Type   constant.Ban                           `json:"type" default:"ban"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Action      respjson.Field
		ExpiresAt   respjson.Field
		OpenedAt    respjson.Field
		Reason      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaUserProfileEnforcementActionBan) RawJSON() string { return r.JSON.raw }
func (r *BetaUserProfileEnforcementActionBan) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The next step on this enforcement action: `verify` means the end user can clear
// the action by passing an identity check. More values may be added; read a value
// you do not recognize as `null`.
type BetaUserProfileEnforcementActionNextStep string

const (
	BetaUserProfileEnforcementActionNextStepVerify BetaUserProfileEnforcementActionNextStep = "verify"
)

// Why Anthropic placed this enforcement action: `unsupported_region`,
// `fraud_or_abuse`, `high_harm`, `usage_policy_violation`, `account_compromise` or
// `unspecified`. More values may be added; read a value you do not recognize as
// `unspecified`.
type BetaUserProfileEnforcementActionReason string

const (
	BetaUserProfileEnforcementActionReasonUnsupportedRegion    BetaUserProfileEnforcementActionReason = "unsupported_region"
	BetaUserProfileEnforcementActionReasonFraudOrAbuse         BetaUserProfileEnforcementActionReason = "fraud_or_abuse"
	BetaUserProfileEnforcementActionReasonHighHarm             BetaUserProfileEnforcementActionReason = "high_harm"
	BetaUserProfileEnforcementActionReasonUsagePolicyViolation BetaUserProfileEnforcementActionReason = "usage_policy_violation"
	BetaUserProfileEnforcementActionReasonAccountCompromise    BetaUserProfileEnforcementActionReason = "account_compromise"
	BetaUserProfileEnforcementActionReasonUnspecified          BetaUserProfileEnforcementActionReason = "unspecified"
)

// Anthropic has limited how it serves the end user until the action is resolved.
// The end user may still be served in part.
type BetaUserProfileEnforcementActionRestriction struct {
	// The action's ID (`enac_...`), stable while the action is open.
	ID string `json:"id" api:"required"`
	// The next step on the action: `verify` or `null`. `verify`: the end user can
	// clear it now by passing an identity check. `null`: there is nothing the end user
	// can do now to clear it, including while Anthropic reviews an identity check the
	// end user submitted.
	//
	// Any of "verify".
	Action BetaUserProfileEnforcementActionNextStep `json:"action" api:"required"`
	// When the action ends on its own, in RFC 3339 format; it stops showing once this
	// time has passed. `null` when it has no end date, and always `null` when `reason`
	// is `account_compromise`.
	ExpiresAt time.Time `json:"expires_at" api:"required" format:"date-time"`
	// When Anthropic opened the action, in RFC 3339 format.
	OpenedAt time.Time `json:"opened_at" api:"required" format:"date-time"`
	// Why Anthropic placed the limit: `unsupported_region`, `fraud_or_abuse`,
	// `high_harm`, `usage_policy_violation`, `account_compromise` or `unspecified`.
	//
	// Any of "unsupported_region", "fraud_or_abuse", "high_harm",
	// "usage_policy_violation", "account_compromise", "unspecified".
	Reason BetaUserProfileEnforcementActionReason `json:"reason" api:"required"`
	Type   constant.Restriction                   `json:"type" default:"restriction"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Action      respjson.Field
		ExpiresAt   respjson.Field
		OpenedAt    respjson.Field
		Reason      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaUserProfileEnforcementActionRestriction) RawJSON() string { return r.JSON.raw }
func (r *BetaUserProfileEnforcementActionRestriction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Anthropic's enforcement status of this profile: `unrestricted`, `pending`,
// `restricted` or `banned`. More values may be added; read a value you do not
// recognize as `restricted`.
type BetaUserProfileEnforcementStatus string

const (
	BetaUserProfileEnforcementStatusUnrestricted BetaUserProfileEnforcementStatus = "unrestricted"
	BetaUserProfileEnforcementStatusPending      BetaUserProfileEnforcementStatus = "pending"
	BetaUserProfileEnforcementStatusRestricted   BetaUserProfileEnforcementStatus = "restricted"
	BetaUserProfileEnforcementStatusBanned       BetaUserProfileEnforcementStatus = "banned"
)

// A URL to give to the entity that a user profile represents, so that the entity
// can enroll in a program.
type BetaUserProfileEnrollmentURL struct {
	// When this enrollment URL expires, in RFC 3339 format.
	ExpiresAt time.Time `json:"expires_at" api:"required" format:"date-time"`
	// Object type. Always `enrollment_url`.
	Type constant.EnrollmentURL `json:"type" default:"enrollment_url"`
	// Enrollment URL to send to the end user. Valid until `expires_at`.
	URL string `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		redacted
		ExpiresAt   respjson.Field
		Type        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaUserProfileEnrollmentURL) RawJSON() string { return r.JSON.raw }
func (r *BetaUserProfileEnrollmentURL) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Details about the entity this profile represents, as the platform states them.
// Anthropic does not verify them. Every field is present, `null` until the
// platform supplies a value.
type BetaUserProfileExternalUserDetails struct {
	// The status of the entity's account on the platform: `active`, `suspended` or
	// `blocked`. `null` until the platform supplies one.
	//
	// Any of "active", "suspended", "blocked".
	AccountStatus BetaUserProfileExternalUserDetailsAccountStatus `json:"account_status" api:"required"`
	// The country the platform associates with the entity, as an ISO 3166-1 alpha-2
	// code. `null` until the platform supplies one.
	Country string `json:"country" api:"required"`
	// The platform-computed hash of the entity's email address. `null` until the
	// platform supplies one.
	EmailHash string `json:"email_hash" api:"required"`
	// What kind of entity the profile represents: `individual`, `business`,
	// `non_profit` or `government`. `null` until the platform supplies one.
	//
	// Any of "individual", "business", "non_profit", "government".
	EntityType BetaUserProfileExternalUserDetailsEntityType `json:"entity_type" api:"required"`
	// The platform-computed hash of the entity's name. `null` until the platform
	// supplies one.
	NameHash string `json:"name_hash" api:"required"`
	// When the entity opened its account with the platform, as stated by the platform,
	// in RFC 3339 format (UTC). `null` until the platform supplies one.
	OnboardedAt time.Time `json:"onboarded_at" api:"required" format:"date-time"`
	// The platform's own reference for the entity. `null` until the platform supplies
	// one.
	ReferenceID string `json:"reference_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AccountStatus respjson.Field
		Country       respjson.Field
		EmailHash     respjson.Field
		EntityType    respjson.Field
		NameHash      respjson.Field
		OnboardedAt   respjson.Field
		ReferenceID   respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaUserProfileExternalUserDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaUserProfileExternalUserDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The status of the entity's account on the platform: `active`, `suspended` or
// `blocked`. `null` until the platform supplies one.
type BetaUserProfileExternalUserDetailsAccountStatus string

const (
	// The platform has neither restricted nor barred the account of the entity that
	// the user profile represents.
	BetaUserProfileExternalUserDetailsAccountStatusActive BetaUserProfileExternalUserDetailsAccountStatus = "active"
	// The platform has restricted the account of the entity that the user profile
	// represents and may restore it.
	BetaUserProfileExternalUserDetailsAccountStatusSuspended BetaUserProfileExternalUserDetailsAccountStatus = "suspended"
	// The platform has barred the account of the entity that the user profile
	// represents.
	BetaUserProfileExternalUserDetailsAccountStatusBlocked BetaUserProfileExternalUserDetailsAccountStatus = "blocked"
)

// What kind of entity the profile represents: `individual`, `business`,
// `non_profit` or `government`. `null` until the platform supplies one.
type BetaUserProfileExternalUserDetailsEntityType string

const (
	BetaUserProfileExternalUserDetailsEntityTypeIndividual BetaUserProfileExternalUserDetailsEntityType = "individual"
	BetaUserProfileExternalUserDetailsEntityTypeBusiness   BetaUserProfileExternalUserDetailsEntityType = "business"
	BetaUserProfileExternalUserDetailsEntityTypeNonProfit  BetaUserProfileExternalUserDetailsEntityType = "non_profit"
	BetaUserProfileExternalUserDetailsEntityTypeGovernment BetaUserProfileExternalUserDetailsEntityType = "government"
)

type BetaUserProfileExternalUserDetailsParams struct {
	// The country of the entity (not of the platform), as the platform determines it:
	// an ISO 3166-1 alpha-2 code in upper case, for example `US`. Only the form, two
	// uppercase ASCII letters, is checked.
	Country param.Opt[string] `json:"country,omitzero"`
	// A hash of the entity's email address, computed by the platform. Anthropic treats
	// it as an opaque string and does not prescribe the hash function. 1 to 255
	// characters.
	EmailHash param.Opt[string] `json:"email_hash,omitzero"`
	// A hash of the entity's name, computed by the platform. Anthropic treats it as an
	// opaque string and does not prescribe the hash function. 1 to 255 characters.
	NameHash param.Opt[string] `json:"name_hash,omitzero"`
	// The platform's own reference for the entity, for example the key of the
	// end-user's row in the platform's database. Not interpreted by Anthropic and not
	// enforced unique. 1 to 255 characters.
	ReferenceID param.Opt[string] `json:"reference_id,omitzero"`
	// When the entity opened its account with the platform, in RFC 3339 format: for an
	// `application` profile, when the end-user signed up; for a `passthrough` profile,
	// when the company became the platform's customer. Must be a complete timestamp no
	// more than 1 minute in the future.
	OnboardedAt param.Opt[time.Time] `json:"onboarded_at,omitzero" format:"date-time"`
	// The status of the entity's account on the platform: `active`, `suspended` or
	// `blocked`.
	//
	// Any of "active", "suspended", "blocked".
	AccountStatus BetaUserProfileExternalUserDetailsParamsAccountStatus `json:"account_status,omitzero"`
	// What kind of entity the profile represents: `individual`, `business`,
	// `non_profit` or `government`.
	//
	// Any of "individual", "business", "non_profit", "government".
	EntityType BetaUserProfileExternalUserDetailsParamsEntityType `json:"entity_type,omitzero"`
	paramObj
}

func (r BetaUserProfileExternalUserDetailsParams) MarshalJSON() (data []byte, err error) {
	type shadow BetaUserProfileExternalUserDetailsParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BetaUserProfileExternalUserDetailsParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The status of the entity's account on the platform: `active`, `suspended` or
// `blocked`.
type BetaUserProfileExternalUserDetailsParamsAccountStatus string

const (
	// The platform has neither restricted nor barred the account of the entity that
	// the user profile represents.
	BetaUserProfileExternalUserDetailsParamsAccountStatusActive BetaUserProfileExternalUserDetailsParamsAccountStatus = "active"
	// The platform has restricted the account of the entity that the user profile
	// represents and may restore it.
	BetaUserProfileExternalUserDetailsParamsAccountStatusSuspended BetaUserProfileExternalUserDetailsParamsAccountStatus = "suspended"
	// The platform has barred the account of the entity that the user profile
	// represents.
	BetaUserProfileExternalUserDetailsParamsAccountStatusBlocked BetaUserProfileExternalUserDetailsParamsAccountStatus = "blocked"
)

// What kind of entity the profile represents: `individual`, `business`,
// `non_profit` or `government`.
type BetaUserProfileExternalUserDetailsParamsEntityType string

const (
	BetaUserProfileExternalUserDetailsParamsEntityTypeIndividual BetaUserProfileExternalUserDetailsParamsEntityType = "individual"
	BetaUserProfileExternalUserDetailsParamsEntityTypeBusiness   BetaUserProfileExternalUserDetailsParamsEntityType = "business"
	BetaUserProfileExternalUserDetailsParamsEntityTypeNonProfit  BetaUserProfileExternalUserDetailsParamsEntityType = "non_profit"
	BetaUserProfileExternalUserDetailsParamsEntityTypeGovernment BetaUserProfileExternalUserDetailsParamsEntityType = "government"
)

// A recorded policy attestation and how the platform established it, discriminated
// by `type`: `list`, `policy` or `unspecified`. Treat a `type` you do not
// recognize as `unspecified`; more may be added.
//
// BetaUserProfilePolicyAttestationUnion contains all possible properties and
// values from [BetaUserProfilePolicyAttestationListMatch],
// [BetaUserProfilePolicyAttestationDefinition],
// [BetaUserProfilePolicyAttestationUnspecified].
//
// Use the [BetaUserProfilePolicyAttestationUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaUserProfilePolicyAttestationUnion struct {
	// This field is from variant [BetaUserProfilePolicyAttestationListMatch].
	EligibilityListID string `json:"eligibility_list_id"`
	// Any of "list", "policy", "unspecified".
	Type string `json:"type"`
	JSON struct {
		EligibilityListID respjson.Field
		Type              respjson.Field
		raw               string
	} `json:"-"`
}

// anyBetaUserProfilePolicyAttestation is implemented by each variant of
// [BetaUserProfilePolicyAttestationUnion] to add type safety for the return type
// of [BetaUserProfilePolicyAttestationUnion.AsAny]
type anyBetaUserProfilePolicyAttestation interface {
	implBetaUserProfilePolicyAttestationUnion()
}

func (BetaUserProfilePolicyAttestationListMatch) implBetaUserProfilePolicyAttestationUnion()   {}
func (BetaUserProfilePolicyAttestationDefinition) implBetaUserProfilePolicyAttestationUnion()  {}
func (BetaUserProfilePolicyAttestationUnspecified) implBetaUserProfilePolicyAttestationUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaUserProfilePolicyAttestationUnion.AsAny().(type) {
//	case anthropic.BetaUserProfilePolicyAttestationListMatch:
//	case anthropic.BetaUserProfilePolicyAttestationDefinition:
//	case anthropic.BetaUserProfilePolicyAttestationUnspecified:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaUserProfilePolicyAttestationUnion) AsAny() anyBetaUserProfilePolicyAttestation {
	switch u.Type {
	case "list":
		return u.AsList()
	case "policy":
		return u.AsPolicy()
	case "unspecified":
		return u.AsUnspecified()
	}
	return nil
}

func (u BetaUserProfilePolicyAttestationUnion) AsList() (v BetaUserProfilePolicyAttestationListMatch) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaUserProfilePolicyAttestationUnion) AsPolicy() (v BetaUserProfilePolicyAttestationDefinition) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaUserProfilePolicyAttestationUnion) AsUnspecified() (v BetaUserProfilePolicyAttestationUnspecified) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaUserProfilePolicyAttestationUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaUserProfilePolicyAttestationUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The platform itself applied the definition in the attestation key's policy. Only
// platforms that Anthropic has approved to apply the definition themselves may use
// this type. Others use `list`.
type BetaUserProfilePolicyAttestationDefinition struct {
	Type constant.Policy `json:"type" default:"policy"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaUserProfilePolicyAttestationDefinition) RawJSON() string { return r.JSON.raw }
func (r *BetaUserProfilePolicyAttestationDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaUserProfilePolicyAttestationDefinition to a
// BetaUserProfilePolicyAttestationDefinitionParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaUserProfilePolicyAttestationDefinitionParam.Overrides()
func (r BetaUserProfilePolicyAttestationDefinition) ToParam() BetaUserProfilePolicyAttestationDefinitionParam {
	return param.Override[BetaUserProfilePolicyAttestationDefinitionParam](json.RawMessage(r.RawJSON()))
}

func NewBetaUserProfilePolicyAttestationDefinitionParam() BetaUserProfilePolicyAttestationDefinitionParam {
	return BetaUserProfilePolicyAttestationDefinitionParam{
		Type: "policy",
	}
}

// The platform itself applied the definition in the attestation key's policy. Only
// platforms that Anthropic has approved to apply the definition themselves may use
// this type. Others use `list`.
//
// This struct has a constant value, construct it with
// [NewBetaUserProfilePolicyAttestationDefinitionParam].
type BetaUserProfilePolicyAttestationDefinitionParam struct {
	Type constant.Policy `json:"type" default:"policy"`
	paramObj
}

func (r BetaUserProfilePolicyAttestationDefinitionParam) MarshalJSON() (data []byte, err error) {
	type shadow BetaUserProfilePolicyAttestationDefinitionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BetaUserProfilePolicyAttestationDefinitionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The platform found the end customer in a version of the attestation key's
// eligibility list.
type BetaUserProfilePolicyAttestationListMatch struct {
	// ID of the version of the attestation key's eligibility list in which the
	// platform found the end customer, prefixed `elst_`.
	EligibilityListID string        `json:"eligibility_list_id" api:"required"`
	Type              constant.List `json:"type" default:"list"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EligibilityListID respjson.Field
		Type              respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaUserProfilePolicyAttestationListMatch) RawJSON() string { return r.JSON.raw }
func (r *BetaUserProfilePolicyAttestationListMatch) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaUserProfilePolicyAttestationListMatch to a
// BetaUserProfilePolicyAttestationListMatchParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaUserProfilePolicyAttestationListMatchParam.Overrides()
func (r BetaUserProfilePolicyAttestationListMatch) ToParam() BetaUserProfilePolicyAttestationListMatchParam {
	return param.Override[BetaUserProfilePolicyAttestationListMatchParam](json.RawMessage(r.RawJSON()))
}

// The platform found the end customer in a version of the attestation key's
// eligibility list.
//
// The properties EligibilityListID, Type are required.
type BetaUserProfilePolicyAttestationListMatchParam struct {
	// ID of the version of the attestation key's eligibility list in which the
	// platform found the end customer, prefixed `elst_`.
	EligibilityListID string `json:"eligibility_list_id" api:"required"`
	// This field can be elided, and will marshal its zero value as "list".
	Type constant.List `json:"type" default:"list"`
	paramObj
}

func (r BetaUserProfilePolicyAttestationListMatchParam) MarshalJSON() (data []byte, err error) {
	type shadow BetaUserProfilePolicyAttestationListMatchParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BetaUserProfilePolicyAttestationListMatchParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func BetaUserProfilePolicyAttestationParamsOfList(eligibilityListID string) BetaUserProfilePolicyAttestationParamsUnion {
	var list BetaUserProfilePolicyAttestationListMatchParam
	list.EligibilityListID = eligibilityListID
	return BetaUserProfilePolicyAttestationParamsUnion{OfList: &list}
}

// A policy attestation to record and how the platform established it,
// discriminated by `type`: `list` or `policy`.
//
// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaUserProfilePolicyAttestationParamsUnion struct {
	OfList   *BetaUserProfilePolicyAttestationListMatchParam  `json:",omitzero,inline"`
	OfPolicy *BetaUserProfilePolicyAttestationDefinitionParam `json:",omitzero,inline"`
	paramUnion
}

func (u BetaUserProfilePolicyAttestationParamsUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfList, u.OfPolicy)
}
func (u *BetaUserProfilePolicyAttestationParamsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaUserProfilePolicyAttestationParamsUnion) asAny() any {
	if !param.IsOmitted(u.OfList) {
		return u.OfList
	} else if !param.IsOmitted(u.OfPolicy) {
		return u.OfPolicy
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaUserProfilePolicyAttestationParamsUnion) GetEligibilityListID() *string {
	if vt := u.OfList; vt != nil {
		return &vt.EligibilityListID
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaUserProfilePolicyAttestationParamsUnion) GetType() *string {
	if vt := u.OfList; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfPolicy; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

func init() {
	apijson.RegisterUnion[BetaUserProfilePolicyAttestationParamsUnion](
		"type",
		apijson.Discriminator[BetaUserProfilePolicyAttestationListMatchParam]("list"),
		apijson.Discriminator[BetaUserProfilePolicyAttestationDefinitionParam]("policy"),
	)
}

// The attestation was recorded without saying how it was established.
type BetaUserProfilePolicyAttestationUnspecified struct {
	Type constant.Unspecified `json:"type" default:"unspecified"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaUserProfilePolicyAttestationUnspecified) RawJSON() string { return r.JSON.raw }
func (r *BetaUserProfilePolicyAttestationUnspecified) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A user profile's status in a program. Each program's `status` field says what
// the values mean there.
type BetaUserProfileProgramStatus string

const (
	// The profile is in the program.
	BetaUserProfileProgramStatusActive BetaUserProfileProgramStatus = "active"
	// The profile is not in the program yet, and something is still awaited.
	BetaUserProfileProgramStatusPending BetaUserProfileProgramStatus = "pending"
	// The profile is not in the program and nothing is awaited: Anthropic has
	// declined, or has withdrawn an earlier approval.
	BetaUserProfileProgramStatusRejected BetaUserProfileProgramStatus = "rejected"
)

// A user profile's standing in each program. A program is a set of capabilities or
// exemptions that Anthropic approves for the entity the profile represents. A
// program reads `null` when the profile has no status in it, when the caller's
// organization is not entitled to read programs, or when the response does not
// report that program. Retrieving the profile reports every program. Anthropic may
// add programs; ignore a key you do not recognize.
type BetaUserProfilePrograms struct {
	// The profile's standing in the Cyber Verification Program. `null` when the
	// profile has no status in it. Only retrieving the profile gives the full answer:
	// a list or update response can show `null`, or a status other than `active`, for
	// a profile that reads `active` when retrieved.
	Cyber BetaUserProfileCyberProgram `json:"cyber" api:"required"`
	// The profile's standing in Enterprise Frontier Safeguards. `null` unless the
	// platform's attestation for the program is in place on this profile, or the
	// entity it represents has applied to the program. A list of user profiles does
	// not report this program: there it reads `null` for every profile, so retrieve
	// the profile to read it.
	Efs BetaUserProfileEfsProgram `json:"efs" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cyber       respjson.Field
		Efs         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaUserProfilePrograms) RawJSON() string { return r.JSON.raw }
func (r *BetaUserProfilePrograms) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaUserProfileNewParams struct {
	// Optional for all profiles. Real-world name of the entity this profile represents
	// (company or individual); for a company the platform resells Claude access to
	// (`access_type` `passthrough`), that company's name where known. Maximum 255
	// characters.
	Name param.Opt[string] `json:"name,omitzero"`
	// Optional header to select the Workspace for this request. The value is a
	// Workspace ID (for example, `wrkspc_011CZkZaBF1tNoB5wlCeusgy`).
	//
	// Only needed for credentials that can act on more than one Workspace. A
	// credential that belongs to a specific Workspace may omit it; if sent, it must
	// match that Workspace.
	WorkspaceID param.Opt[string] `header:"anthropic-workspace-id,omitzero" json:"-"`
	// How the platform uses the API for this entity. `application` (default): the
	// profile represents an individual end-user of the platform's product.
	// `passthrough`: the profile identifies a company the platform resells Claude
	// access to.
	//
	// Any of "application", "passthrough".
	AccessType BetaUserProfileNewParamsAccessType `json:"access_type,omitzero"`
	// Details about the entity this profile represents, as the platform states them.
	// Every field is optional. Not accepted under the legacy
	// `user-profiles-2026-03-24` and `user-profiles-2026-08-18` beta headers, which
	// take the top-level `external_id` (and, under `user-profiles-2026-08-18`,
	// `external_user_onboarded_at`) instead.
	ExternalUserDetails BetaUserProfileExternalUserDetailsParams `json:"external_user_details,omitzero"`
	// Free-form key-value data to attach to this user profile. Maximum 16 keys, with
	// keys up to 64 characters and values up to 512 characters. Values must be
	// non-empty strings.
	Metadata map[string]string `json:"metadata,omitzero"`
	// Policy attestations to record on the new profile, keyed by attestation key (for
	// example `efs_edc_20261119`). Each value says how the platform established the
	// attestation. A key sent with `null` records nothing. Keys must be attestation
	// keys that Anthropic has published; any other key is rejected. Needs the
	// `platform-efs-attestation-2026-11-05` beta header, and only platforms that
	// Anthropic has approved for this can send it.
	PolicyAttestations map[string]BetaUserProfilePolicyAttestationParamsUnion `json:"policy_attestations,omitzero"`
	// Optional header to specify the beta version(s) you want to use.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

func (r BetaUserProfileNewParams) MarshalJSON() (data []byte, err error) {
	type shadow BetaUserProfileNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BetaUserProfileNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the platform uses the API for this entity. `application` (default): the
// profile represents an individual end-user of the platform's product.
// `passthrough`: the profile identifies a company the platform resells Claude
// access to.
type BetaUserProfileNewParamsAccessType string

const (
	// The user profile represents an individual end-user of a product that the
	// platform builds on the API. New profiles get this value by default.
	BetaUserProfileNewParamsAccessTypeApplication BetaUserProfileNewParamsAccessType = "application"
	// The user profile represents a company that the platform resells Claude access
	// to.
	BetaUserProfileNewParamsAccessTypePassthrough BetaUserProfileNewParamsAccessType = "passthrough"
)

type BetaUserProfileGetParams struct {
	// Optional header to select the Workspace for this request. The value is a
	// Workspace ID (for example, `wrkspc_011CZkZaBF1tNoB5wlCeusgy`).
	//
	// Only needed for credentials that can act on more than one Workspace. A
	// credential that belongs to a specific Workspace may omit it; if sent, it must
	// match that Workspace.
	WorkspaceID param.Opt[string] `header:"anthropic-workspace-id,omitzero" json:"-"`
	// Optional header to specify the beta version(s) you want to use.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

type BetaUserProfileUpdateParams struct {
	// If present, replaces the stored name. Omit to leave unchanged. Maximum 255
	// characters.
	Name param.Opt[string] `json:"name,omitzero"`
	// Optional header to select the Workspace for this request. The value is a
	// Workspace ID (for example, `wrkspc_011CZkZaBF1tNoB5wlCeusgy`).
	//
	// Only needed for credentials that can act on more than one Workspace. A
	// credential that belongs to a specific Workspace may omit it; if sent, it must
	// match that Workspace.
	WorkspaceID param.Opt[string] `header:"anthropic-workspace-id,omitzero" json:"-"`
	// If present, replaces the stored access type. Omit to leave unchanged.
	//
	// Any of "application", "passthrough".
	AccessType BetaUserProfileUpdateParamsAccessType `json:"access_type,omitzero"`
	// Details about the entity this profile represents, as the platform states them.
	// Each field sent replaces the stored value; omit a field to leave it unchanged.
	// Once set, a value cannot be cleared and `null` is rejected. Not accepted under
	// the legacy `user-profiles-2026-03-24` and `user-profiles-2026-08-18` beta
	// headers.
	ExternalUserDetails BetaUserProfileExternalUserDetailsParams `json:"external_user_details,omitzero"`
	// Key-value pairs to merge into the stored metadata. Keys provided overwrite
	// existing values. To remove a key, set its value to an empty string. Keys not
	// provided are left unchanged. Maximum 16 keys, with keys up to 64 characters and
	// values up to 512 characters.
	Metadata map[string]string `json:"metadata,omitzero"`
	// Policy attestations to merge into the stored set, keyed by attestation key (for
	// example `efs_edc_20261119`). Each value says how the platform established the
	// attestation, and replaces the stored value whole. A key sent with `null` is
	// withdrawn. Keys not provided are left unchanged. Keys must be attestation keys
	// that Anthropic has published; any other key is rejected. Needs the
	// `platform-efs-attestation-2026-11-05` beta header, and only platforms that
	// Anthropic has approved for this can send it.
	PolicyAttestations map[string]BetaUserProfilePolicyAttestationParamsUnion `json:"policy_attestations,omitzero"`
	// Optional header to specify the beta version(s) you want to use.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

func (r BetaUserProfileUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow BetaUserProfileUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BetaUserProfileUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// If present, replaces the stored access type. Omit to leave unchanged.
type BetaUserProfileUpdateParamsAccessType string

const (
	// The user profile represents an individual end-user of a product that the
	// platform builds on the API. New profiles get this value by default.
	BetaUserProfileUpdateParamsAccessTypeApplication BetaUserProfileUpdateParamsAccessType = "application"
	// The user profile represents a company that the platform resells Claude access
	// to.
	BetaUserProfileUpdateParamsAccessTypePassthrough BetaUserProfileUpdateParamsAccessType = "passthrough"
)

type BetaUserProfileListParams struct {
	// The maximum number of user profiles to return, from 1 to 100. Defaults to 20.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// The cursor for the page to return, taken from `next_page` in a previous
	// response.
	//
	// Leave it out to get the first page.
	Page param.Opt[string] `query:"page,omitzero" json:"-"`
	// Optional header to select the Workspace for this request. The value is a
	// Workspace ID (for example, `wrkspc_011CZkZaBF1tNoB5wlCeusgy`).
	//
	// Only needed for credentials that can act on more than one Workspace. A
	// credential that belongs to a specific Workspace may omit it; if sent, it must
	// match that Workspace.
	WorkspaceID param.Opt[string] `header:"anthropic-workspace-id,omitzero" json:"-"`
	// Return only the user profiles whose `enforcement_status` is one of these values:
	// `unrestricted`, `pending`, `restricted` or `banned`. Repeat the parameter to
	// match any of several. With it set, a page may hold fewer than `limit` profiles,
	// or none, and still carry a `next_page`: the service examines a bounded number of
	// profiles per request, and only a null `next_page` means the listing is complete.
	// Rejected with `invalid_request_error` under the `user-profiles-2026-09-04` and
	// earlier beta headers. Fails with `overloaded_error` when a profile's enforcement
	// actions cannot be read for the moment.
	EnforcementStatus []BetaUserProfileEnforcementStatus `query:"enforcement_status,omitzero" json:"-"`
	// The sort direction, applied to the field that `order_by` selects. Defaults to
	// `desc`.
	//
	// Any of "asc", "desc".
	Order BetaUserProfileListParamsOrder `query:"order,omitzero" json:"-"`
	// The field to sort user profiles by, in the direction that `order` sets. Defaults
	// to `created_at`.
	//
	// Any of "created_at", "name".
	OrderBy BetaUserProfileListParamsOrderBy `query:"order_by,omitzero" json:"-"`
	// Optional header to specify the beta version(s) you want to use.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BetaUserProfileListParams]'s query parameters as
// `url.Values`.
func (r BetaUserProfileListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// The sort direction, applied to the field that `order_by` selects. Defaults to
// `desc`.
type BetaUserProfileListParamsOrder string

const (
	// Oldest first when `order_by` is `created_at`, or names in ascending order when
	// `order_by` is `name`.
	BetaUserProfileListParamsOrderAsc BetaUserProfileListParamsOrder = "asc"
	// Newest first when `order_by` is `created_at`, or names in descending order when
	// `order_by` is `name`. This is the default.
	BetaUserProfileListParamsOrderDesc BetaUserProfileListParamsOrder = "desc"
)

// The field to sort user profiles by, in the direction that `order` sets. Defaults
// to `created_at`.
type BetaUserProfileListParamsOrderBy string

const (
	// Sort by when each user profile was created. This is the default.
	BetaUserProfileListParamsOrderByCreatedAt BetaUserProfileListParamsOrderBy = "created_at"
	// Sort by `name`, ignoring the case of ASCII letters. Profiles without a name come
	// last in either direction.
	BetaUserProfileListParamsOrderByName BetaUserProfileListParamsOrderBy = "name"
)

type BetaUserProfileDeleteParams struct {
	// Optional header to select the Workspace for this request. The value is a
	// Workspace ID (for example, `wrkspc_011CZkZaBF1tNoB5wlCeusgy`).
	//
	// Only needed for credentials that can act on more than one Workspace. A
	// credential that belongs to a specific Workspace may omit it; if sent, it must
	// match that Workspace.
	WorkspaceID param.Opt[string] `header:"anthropic-workspace-id,omitzero" json:"-"`
	// Optional header to specify the beta version(s) you want to use.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

type BetaUserProfileNewEnrollmentURLParams struct {
	// Optional header to select the Workspace for this request. The value is a
	// Workspace ID (for example, `wrkspc_011CZkZaBF1tNoB5wlCeusgy`).
	//
	// Only needed for credentials that can act on more than one Workspace. A
	// credential that belongs to a specific Workspace may omit it; if sent, it must
	// match that Workspace.
	WorkspaceID param.Opt[string] `header:"anthropic-workspace-id,omitzero" json:"-"`
	// Optional header to specify the beta version(s) you want to use.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}
