package anthropic

import (
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/respjson"
	"github.com/anthropics/anthropic-sdk-go/v2/shared/constant"
)

// OrganizationSpendLimitService contains methods and other services that help with
// interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewOrganizationSpendLimitService] method instead.
type OrganizationSpendLimitService struct {
	Options          []option.RequestOption
	Effective        OrganizationSpendLimitEffectiveService
	IncreaseRequests OrganizationSpendLimitIncreaseRequestService
}

// NewOrganizationSpendLimitService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewOrganizationSpendLimitService(opts ...option.RequestOption) (r OrganizationSpendLimitService) {
	r = OrganizationSpendLimitService{}
	r.Options = opts
	r.Effective = NewOrganizationSpendLimitEffectiveService(opts...)
	r.IncreaseRequests = NewOrganizationSpendLimitIncreaseRequestService(opts...)
	return
}

// A configured spend limit: a cap on metered spend for one scope and period.
type SpendLimit struct {
	// Unique tagged ID of the spend limit (`spl_...`).
	ID string `json:"id" api:"required"`
	// Limit amount as a non-negative integer decimal string in the minor unit of
	// `currency` (cents for USD): "50000" is $500.00. `null` means no numeric cap is
	// configured at this scope — see the effective report for whether a limit applies.
	Amount string `json:"amount" api:"required"`
	// Read-only. The automatic raise on this limit, or `null` if it has none. Only a
	// Claude Enterprise member's per-user limit can have one. The raise is set when
	// the member's spend-limit increase request is approved automatically, and
	// Anthropic reverts the limit some time after the raise's `expires_at`. Setting
	// the limit to a different amount before the revert, through this API or in
	// claude.ai, ends the raise for good: this field becomes `null` and the limit is
	// not reverted, even if a later write sets the raised amount again. Setting the
	// same amount leaves the raise in place, and the limit still reverts. A later
	// period's automatic approval can start a new raise on the same limit.
	AutoRaise SpendLimitAutoRaise `json:"auto_raise" api:"required"`
	// RFC 3339 datetime at which the spend limit was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// ISO 4217 code of the organization's billing currency; the unit for `amount`.
	Currency string `json:"currency" api:"required"`
	// Read-only. `false` when extra usage is switched off for this organization
	// (`organization` limit); `amount` is kept and applies again when it's switched
	// back on. Always `true` for other limits.
	IsEnabled bool `json:"is_enabled" api:"required"`
	// Length of the window the limit resets over. `amount` caps spend within each
	// period.
	//
	// Any of "daily", "monthly", "weekly".
	Period SpendLimitPeriod `json:"period" api:"required"`
	// What the limit applies to. A tagged union on `type`; each variant carries the
	// identifier for its scope.
	Scope SpendLimitScopeUnion `json:"scope" api:"required"`
	// Object type. Always `spend_limit`.
	Type constant.SpendLimit `json:"type" default:"spend_limit"`
	// RFC 3339 datetime at which the spend limit was last modified.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Amount      respjson.Field
		AutoRaise   respjson.Field
		CreatedAt   respjson.Field
		Currency    respjson.Field
		IsEnabled   respjson.Field
		Period      respjson.Field
		Scope       respjson.Field
		Type        respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// What the limit applies to. A tagged union on `type`; each variant carries the
// identifier for its scope.
//
// SpendLimitScopeUnion contains all possible properties and values from
// [SpendLimitUserScope], [SpendLimitSeatTierScope], [SpendLimitRBACGroupScope],
// [SpendLimitOrganizationServiceScope], [SpendLimitOrganizationScope],
// [SpendLimitWorkspaceScope], [SpendLimitUsageTierScope].
//
// Use the [SpendLimitScopeUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SpendLimitScopeUnion struct {
	// Any of "user", "seat_tier", "rbac_group", "organization_service",
	// "organization", "workspace", "usage_tier".
	Type string `json:"type"`
	// This field is from variant [SpendLimitUserScope].
	UserID string `json:"user_id"`
	// This field is from variant [SpendLimitSeatTierScope].
	SeatTier string `json:"seat_tier"`
	// This field is from variant [SpendLimitRBACGroupScope].
	RBACGroupID string `json:"rbac_group_id"`
	// This field is from variant [SpendLimitOrganizationServiceScope].
	Service string `json:"service"`
	// This field is from variant [SpendLimitWorkspaceScope].
	WorkspaceID string `json:"workspace_id"`
	JSON        struct {
		Type        respjson.Field
		UserID      respjson.Field
		SeatTier    respjson.Field
		RBACGroupID respjson.Field
		Service     respjson.Field
		WorkspaceID respjson.Field
		raw         string
	} `json:"-"`
}

// An automatic raise on a per-user limit, set when a member's spend-limit increase
// request was approved automatically. Anthropic reverts the limit some time after
// `expires_at`, unless it is set to a different amount first.
type SpendLimitAutoRaise struct {
	// RFC 3339 datetime at which the raise expires: the start of the limit's next
	// period. The limit keeps the raised amount until Anthropic reverts it some time
	// later, so this can be in the past.
	ExpiresAt time.Time `json:"expires_at" api:"required" format:"date-time"`
	// What the revert does: restore the member's earlier per-user amount, or remove
	// this limit so an inherited one applies again.
	RevertsTo SpendLimitAutoRaiseRevertsToUnion `json:"reverts_to" api:"required"`
	// Tagged ID (`slir_...`) of the spend-limit increase request whose automatic
	// approval set this limit.
	SpendLimitIncreaseRequestID string `json:"spend_limit_increase_request_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExpiresAt                   respjson.Field
		RevertsTo                   respjson.Field
		SpendLimitIncreaseRequestID respjson.Field
		ExtraFields                 map[string]respjson.Field
		raw                         string
	} `json:"-"`
}

// What the revert does: restore the member's earlier per-user amount, or remove
// this limit so an inherited one applies again.
//
// SpendLimitAutoRaiseRevertsToUnion contains all possible properties and values
// from [SpendLimitAutoRaiseRevertsToAmount],
// [SpendLimitAutoRaiseRevertsToInherited].
//
// Use the [SpendLimitAutoRaiseRevertsToUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SpendLimitAutoRaiseRevertsToUnion struct {
	// This field is from variant [SpendLimitAutoRaiseRevertsToAmount].
	Amount string `json:"amount"`
	// Any of "amount", "inherited".
	Type string `json:"type"`
	JSON struct {
		Amount respjson.Field
		Type   respjson.Field
		raw    string
	} `json:"-"`
}

// The member had a per-user limit before the raise. The revert restores this
// amount.
type SpendLimitAutoRaiseRevertsToAmount struct {
	// The per-user limit the member had before the raise, as a non-negative integer
	// decimal string in the minor unit of the limit's `currency`.
	Amount string `json:"amount" api:"required"`
	// Always `amount` for this variant.
	Type constant.Amount `json:"type" default:"amount"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The member had no per-user limit for this period before the raise. The revert
// removes this limit, and any inherited limit applies again.
type SpendLimitAutoRaiseRevertsToInherited struct {
	// Always `inherited` for this variant.
	Type constant.Inherited `json:"type" default:"inherited"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type SpendLimitOrganizationScope struct {
	Type constant.Organization `json:"type" default:"organization"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type SpendLimitOrganizationServiceScope struct {
	Service string                       `json:"service" api:"required"`
	Type    constant.OrganizationService `json:"type" default:"organization_service"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Service     respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type SpendLimitPeriod string

const (
	SpendLimitPeriodDaily   SpendLimitPeriod = "daily"
	SpendLimitPeriodMonthly SpendLimitPeriod = "monthly"
	SpendLimitPeriodWeekly  SpendLimitPeriod = "weekly"
)

type SpendLimitRBACGroupScope struct {
	RBACGroupID string             `json:"rbac_group_id" api:"required"`
	Type        constant.RBACGroup `json:"type" default:"rbac_group"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		RBACGroupID respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// A scoped Admin API key acting on behalf of the organization.
type SpendLimitScopedAPIKeyActor struct {
	ScopedAPIKeyID string                     `json:"scoped_api_key_id" api:"required"`
	Type           constant.ScopedAPIKeyActor `json:"type" default:"scoped_api_key_actor"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ScopedAPIKeyID respjson.Field
		Type           respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

type SpendLimitSeatTierScope struct {
	SeatTier string            `json:"seat_tier" api:"required"`
	Type     constant.SeatTier `json:"type" default:"seat_tier"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SeatTier    respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Scope of the monthly spend cap Anthropic sets for a Claude Console organization
// from its usage tier, or a higher cap Anthropic granted the organization.
// Read-only; its `created_at` and `updated_at` are the organization's creation
// time, so `amount` can change while `updated_at` stays the same.
type SpendLimitUsageTierScope struct {
	// Scope type. Always `usage_tier` for this scope.
	Type constant.UsageTier `json:"type" default:"usage_tier"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// A user within the organization. `name` and `email_address` are null when the
// underlying account is unavailable or has been deleted; `deleted` is true only
// for deleted accounts.
type SpendLimitUserActor struct {
	// True only when the underlying account has been deleted.
	Deleted bool `json:"deleted" api:"required"`
	// The user's email address. Null when the account is unavailable or has been
	// deleted.
	EmailAddress string `json:"email_address" api:"required"`
	// The user's current display name. Null when the account is unavailable, has been
	// deleted, or has no name set.
	Name string `json:"name" api:"required"`
	// Actor type. Always `user_actor`.
	Type constant.UserActor `json:"type" default:"user_actor"`
	// Tagged ID of the user.
	UserID string `json:"user_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Deleted      respjson.Field
		EmailAddress respjson.Field
		Name         respjson.Field
		Type         respjson.Field
		UserID       respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Scope selecting a single member of the organization.
type SpendLimitUserScope struct {
	// Scope type. Always `user` for this scope.
	Type constant.User `json:"type" default:"user"`
	// Tagged ID of the member the spend limit applies to.
	UserID string `json:"user_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		UserID      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Scope selecting one workspace of a Claude Console organization.
type SpendLimitWorkspaceScope struct {
	// Scope type. Always `workspace` for this scope.
	Type constant.Workspace `json:"type" default:"workspace"`
	// Tagged ID of the workspace the spend limit applies to.
	WorkspaceID string `json:"workspace_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		WorkspaceID respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Per-member effective-limit report row (`GET /spend_limits/effective`).
type SpendSummary struct {
	Actor SpendSummaryActorUnion `json:"actor" api:"required"`
	// Effective limit amount as a non-negative integer decimal string in the minor
	// unit of `currency` (cents for USD). `null` means no limit applies for this row's
	// `period` — each period resolves independently, so another period may still cap
	// this member.
	Amount string `json:"amount" api:"required"`
	// The `auto_raise` of the limit that `spend_limit_id` identifies: `null` unless
	// `source` is the member's own per-user limit (type `user`) and that limit has an
	// automatic raise.
	AutoRaise SpendLimitAutoRaise `json:"auto_raise" api:"required"`
	// ISO 4217 code of the organization's billing currency; the unit for `amount` and
	// `period_to_date_spend`.
	Currency string `json:"currency" api:"required"`
	// Period this row's effective limit and spend are reported for.
	//
	// Any of "daily", "monthly", "weekly".
	Period SpendLimitPeriod `json:"period" api:"required"`
	// The member's spend so far in the current period, as a non-negative decimal
	// string in the minor unit of `currency` (cents for USD). May carry fractional
	// minor units up to three decimal places (e.g. `"12050.5"`) — metered usage is not
	// rounded to whole cents. Reads as `"0"` when the spend reading is temporarily
	// unavailable.
	PeriodToDateSpend string                  `json:"period_to_date_spend" api:"required"`
	Scope             SpendSummaryScopeUnion  `json:"scope" api:"required"`
	Source            SpendSummarySourceUnion `json:"source" api:"required"`
	SpendLimitID      string                  `json:"spend_limit_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Actor             respjson.Field
		Amount            respjson.Field
		AutoRaise         respjson.Field
		Currency          respjson.Field
		Period            respjson.Field
		PeriodToDateSpend respjson.Field
		Scope             respjson.Field
		Source            respjson.Field
		SpendLimitID      respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// SpendSummaryActorUnion contains all possible properties and values from
// [SpendLimitUserActor], [SpendLimitScopedAPIKeyActor].
//
// Use the [SpendSummaryActorUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SpendSummaryActorUnion struct {
	// This field is from variant [SpendLimitUserActor].
	Deleted bool `json:"deleted"`
	// This field is from variant [SpendLimitUserActor].
	EmailAddress string `json:"email_address"`
	// This field is from variant [SpendLimitUserActor].
	Name string `json:"name"`
	// Any of "user_actor", "scoped_api_key_actor".
	Type string `json:"type"`
	// This field is from variant [SpendLimitUserActor].
	UserID string `json:"user_id"`
	// This field is from variant [SpendLimitScopedAPIKeyActor].
	ScopedAPIKeyID string `json:"scoped_api_key_id"`
	JSON           struct {
		Deleted        respjson.Field
		EmailAddress   respjson.Field
		Name           respjson.Field
		Type           respjson.Field
		UserID         respjson.Field
		ScopedAPIKeyID respjson.Field
		raw            string
	} `json:"-"`
}

// SpendSummaryScopeUnion contains all possible properties and values from
// [SpendLimitUserScope], [SpendLimitSeatTierScope], [SpendLimitRBACGroupScope],
// [SpendLimitOrganizationServiceScope], [SpendLimitOrganizationScope],
// [SpendLimitWorkspaceScope], [SpendLimitUsageTierScope].
//
// Use the [SpendSummaryScopeUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SpendSummaryScopeUnion struct {
	// Any of "user", "seat_tier", "rbac_group", "organization_service",
	// "organization", "workspace", "usage_tier".
	Type string `json:"type"`
	// This field is from variant [SpendLimitUserScope].
	UserID string `json:"user_id"`
	// This field is from variant [SpendLimitSeatTierScope].
	SeatTier string `json:"seat_tier"`
	// This field is from variant [SpendLimitRBACGroupScope].
	RBACGroupID string `json:"rbac_group_id"`
	// This field is from variant [SpendLimitOrganizationServiceScope].
	Service string `json:"service"`
	// This field is from variant [SpendLimitWorkspaceScope].
	WorkspaceID string `json:"workspace_id"`
	JSON        struct {
		Type        respjson.Field
		UserID      respjson.Field
		SeatTier    respjson.Field
		RBACGroupID respjson.Field
		Service     respjson.Field
		WorkspaceID respjson.Field
		raw         string
	} `json:"-"`
}

// SpendSummarySourceUnion contains all possible properties and values from
// [SpendLimitUserScope], [SpendLimitSeatTierScope], [SpendLimitRBACGroupScope],
// [SpendLimitOrganizationServiceScope], [SpendLimitOrganizationScope],
// [SpendLimitWorkspaceScope], [SpendLimitUsageTierScope].
//
// Use the [SpendSummarySourceUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SpendSummarySourceUnion struct {
	// Any of "user", "seat_tier", "rbac_group", "organization_service",
	// "organization", "workspace", "usage_tier".
	Type string `json:"type"`
	// This field is from variant [SpendLimitUserScope].
	UserID string `json:"user_id"`
	// This field is from variant [SpendLimitSeatTierScope].
	SeatTier string `json:"seat_tier"`
	// This field is from variant [SpendLimitRBACGroupScope].
	RBACGroupID string `json:"rbac_group_id"`
	// This field is from variant [SpendLimitOrganizationServiceScope].
	Service string `json:"service"`
	// This field is from variant [SpendLimitWorkspaceScope].
	WorkspaceID string `json:"workspace_id"`
	JSON        struct {
		Type        respjson.Field
		UserID      respjson.Field
		SeatTier    respjson.Field
		RBACGroupID respjson.Field
		Service     respjson.Field
		WorkspaceID respjson.Field
		raw         string
	} `json:"-"`
}
