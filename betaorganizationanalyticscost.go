package anthropic

import (
	"context"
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
)

// BetaOrganizationAnalyticsCostService contains methods and other services that
// help with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaOrganizationAnalyticsCostService] method instead.
type BetaOrganizationAnalyticsCostService struct {
	Options []option.RequestOption
}

// NewBetaOrganizationAnalyticsCostService generates a new service that applies the
// given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewBetaOrganizationAnalyticsCostService(opts ...option.RequestOption) (r BetaOrganizationAnalyticsCostService) {
	r = BetaOrganizationAnalyticsCostService{}
	r.Options = opts
	return
}

// Get cost in USD across a date range, broken out by dimension.
//
// Returns one row per combination of the requested `group_by[]` dimensions (and
// time bucket, when `time_bucket_width` is set) that has cost in the range, ranked
// by spend or ordered by time bucket; every combination is returned across pages.
// With no `group_by[]` and no `time_bucket_width`, a single row aggregates the
// whole range. Includes all cost, whether or not it is attributable to a seat
// user. Requires an API key with the `read:analytics` scope, or an Admin API key.
// This endpoint is in beta and is not available to organizations with HIPAA
// readiness enabled: their API requests return a 400 error. A parent
// organization's report across its child organizations leaves out the child
// organizations that have HIPAA readiness enabled. If the parent has child
// organizations and all of them have HIPAA readiness enabled, the request returns
// a 400 error.
func (r *BetaOrganizationAnalyticsCostService) List(ctx context.Context, params BetaOrganizationAnalyticsCostListParams, opts ...option.RequestOption) (res *pagination.ReportPageCursor[BetaAnalyticsCostItem], err error) {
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
	opts = append([]option.RequestOption{option.WithHeader("anthropic-beta", "analytics-usage-cost-2026-08-24"), option.WithResponseInto(&raw)}, opts...)
	path := "v1/organizations/analytics/cost"
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.analytics.cost.list", "/v1/organizations/analytics/cost", "actor_ids", "actor_types", "agent_ids", "api_key_ids", "claude_project_ids", "claude_tag_categories", "claude_tag_user_ids", "context_windows", "deployment_ids", "ending_at", "environment_ids", "exclude_deleted_users", "group_by", "inference_geos", "limit", "models", "order", "order_by", "organization_ids", "page", "products", "rbac_group_ids", "service_tiers", "session_ids", "slack_channel_ids", "speeds", "starting_at", "tags", "time_bucket_width", "user_profile_ids", "workspace_ids"))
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

// Get cost in USD across a date range, broken out by dimension.
//
// Returns one row per combination of the requested `group_by[]` dimensions (and
// time bucket, when `time_bucket_width` is set) that has cost in the range, ranked
// by spend or ordered by time bucket; every combination is returned across pages.
// With no `group_by[]` and no `time_bucket_width`, a single row aggregates the
// whole range. Includes all cost, whether or not it is attributable to a seat
// user. Requires an API key with the `read:analytics` scope, or an Admin API key.
// This endpoint is in beta and is not available to organizations with HIPAA
// readiness enabled: their API requests return a 400 error. A parent
// organization's report across its child organizations leaves out the child
// organizations that have HIPAA readiness enabled. If the parent has child
// organizations and all of them have HIPAA readiness enabled, the request returns
// a 400 error.
func (r *BetaOrganizationAnalyticsCostService) ListAutoPaging(ctx context.Context, params BetaOrganizationAnalyticsCostListParams, opts ...option.RequestOption) *pagination.ReportPageCursorAutoPager[BetaAnalyticsCostItem] {
	return pagination.NewReportPageCursorAutoPager(r.List(ctx, params, opts...))
}

// The dimension values one cost row is broken out by, including `cost_type` and
// `token_type`.
type BetaAnalyticsCostGroup struct {
	// The identity the usage is attributed to: the user if one is attributed, else the
	// service account, else the federated (cloud-platform) identity, else the API key.
	// Populated only when `actor` is in `group_by[]`; null for usage with no
	// attributable identity, and for users' and federated identities' usage when the
	// reader is a member who can see only some workspaces. Distinct identities the
	// server cannot render also read null, each as its own row.
	Actor BetaAnalyticsActorUnion `json:"actor" api:"required"`
	// Kind of identity the usage is attributed to; matches `actor.type` when `actor`
	// is set. Populated only when `actor_type` is in `group_by[]`.
	//
	// Any of "api_actor", "federated_actor", "service_account_actor", "user_actor".
	ActorType BetaAnalyticsActorType `json:"actor_type" api:"required"`
	// Claude Managed Agents agent whose session incurred the usage. Populated only
	// when `agent_id` is in `group_by[]`; null for usage outside a managed session.
	AgentID string `json:"agent_id" api:"required"`
	// API key that authenticated the requests, as a tagged API key ID, whichever
	// identity `actor` resolves to. Populated only when `api_key_id` is in
	// `group_by[]`; null for usage not authenticated by an API key.
	APIKeyID string `json:"api_key_id" api:"required"`
	// claude.ai Project the usage ran in, as its Project ID (for example
	// `claude_proj_...` or `chan_...`), never the Project name. Claude Enterprise
	// organizations only: where the organization can't use this dimension, a request
	// that groups or filters by it gets a 400. Null unless `claude_project_id` is in
	// `group_by[]`; also null for usage outside a Project, for products that do not
	// record a Project, for most usage from before Project IDs were captured, and for
	// some usage that had no Project assigned when it ran. Grouping by it cannot be
	// combined with `group_by[]=rbac_group_id` or the `rbac_group_ids[]` filter.
	// Grouped only by it, by Project tags, or by both (on `/cost`, `cost_type` and
	// `token_type` don't count as other dimensions), the date range may span at most 3
	// days with `time_bucket_width` "1h" and at most 6 hours with "1m"; a parent
	// organization's API key can group by it only with daily buckets or none, and
	// can't group by a Project tag. Grouping by it or a Project tag with any other
	// dimension needs daily buckets or none, an `ending_at`, and a date range of at
	// most 3 days; a parent organization's API key can't group that way.
	ClaudeProjectID string `json:"claude_project_id" api:"required"`
	// Claude Tag (Claude in Slack) spend category: `engaged` (a person addressed
	// Claude in a channel or thread), `proactive` (Claude responded without being
	// addressed), `scheduled` (a scheduled routine ran), `monitoring` (Claude watching
	// a channel it was asked to monitor), or `dm` (direct messages with Claude).
	// Populated only when `claude_tag_category` is in `group_by[]`; null for usage
	// that is not Claude Tag. New categories may be added over time.
	//
	// Any of "dm", "engaged", "monitoring", "proactive", "scheduled".
	ClaudeTagCategory BetaAnalyticsClaudeTagCategory `json:"claude_tag_category" api:"required"`
	// Slack user ID (for example `U0123ABCDEF`) of the member the Claude Tag (Claude
	// in Slack) usage is attributed to, not a claude.ai user ID. Populated only when
	// `claude_tag_user_id` is in `group_by[]`; null for usage that is not Claude Tag
	// and for Claude Tag usage that is not attributed to a single user (for example
	// `monitoring`, and `proactive` usage Claude initiated), so per-user rows can sum
	// to less than the Claude Tag total. Cannot be combined with
	// `group_by[]=rbac_group_id` or the `rbac_group_ids[]` filter.
	ClaudeTagUserID string `json:"claude_tag_user_id" api:"required"`
	// Context-window pricing tier of the usage or cost. Null unless `context_window`
	// is in `group_by[]`; it can also be null on grouped rows with no context-window
	// tier, such as code execution.
	//
	// Any of "0-200k", "200k-1M".
	ContextWindow BetaAnalyticsContextWindow `json:"context_window" api:"required"`
	// Cost component breakdown; null when returning the combined total.
	//
	// Any of "code_execution", "session_usage", "tokens", "web_search".
	CostType BetaAnalyticsGroupedCostType `json:"cost_type" api:"required"`
	// Deployment that started the Claude Managed Agents session. Populated only when
	// `deployment_id` is in `group_by[]`; null for usage outside a managed session and
	// for sessions no deployment started.
	DeploymentID string `json:"deployment_id" api:"required"`
	// Claude Managed Agents environment the session ran in. Populated only when
	// `environment_id` is in `group_by[]`; null for usage outside a managed session.
	EnvironmentID string `json:"environment_id" api:"required"`
	// Inference region of the usage or cost. Null unless `inference_geo` is in
	// `group_by[]`; it can also be null on grouped rows where the region is not set
	// (the rows that `inference_geos[]=not_available` matches).
	//
	// Any of "global", "us".
	InferenceGeo BetaAnalyticsUsageCostInferenceGeo `json:"inference_geo" api:"required"`
	// Model that produced the usage or cost, as a model name in the form the
	// `models[]` filter accepts (for example, `claude-opus-5-5`). Null unless `model`
	// is in `group_by[]`; it can also be null on grouped rows whose usage or cost is
	// not attributed to a specific model, such as code execution or some flat fees.
	Model string `json:"model" api:"required"`
	// UUID of the child organization the usage belongs to, on a parent organization's
	// report across its children. Null unless `organization_id` is in `group_by[]`.
	OrganizationID string `json:"organization_id" api:"required"`
	// Product surface that produced the usage or cost. Null unless product is in
	// `group_by[]`; it can also be null on grouped rows whose usage cannot be
	// attributed to a known surface. Values include `chat`, `claude_code`, `cowork`,
	// `office_agent`, `claude_in_chrome`, `claude_design`, `claude_tag`,
	// `chat_cowork_unified`, and `claude_meetings`. `claude_tag` is Claude Tag, the
	// Claude product in Slack. `chat_cowork_unified` is Chat and Cowork unified,
	// Cowork's features inside claude.ai chat: chat and Cowork usage by a member who
	// has it turned on is reported under this value instead of `chat` or `cowork`. It
	// is accepted as a filter only where Chat and Cowork unified is available.
	// `claude_meetings` is work that Claude Meetings runs for the organization rather
	// than for a user account. Some of that work is reported under `claude_code`
	// instead, including work from before the organization's reports began to show
	// `claude_meetings`. Other Claude Meetings usage, such as Claude using a member's
	// connectors in a meeting, is reported as a member's own usage and not under
	// `claude_meetings`. `cc_security_autopatch` is work that Claude Security runs for
	// the organization. Some unattributed usage is reported as "other".
	Product string `json:"product" api:"required"`
	// RBAC group (team) the usage is attributed to, in the public tagged
	// `rbac_group_...` spelling — the same spelling the activity resources use for
	// this key, so the same team has one id across resources and it round-trips as an
	// `rbac_group_ids[]` filter value. Populated only when `rbac_group_id` is in
	// `group_by[]`. Any-membership semantics: a user in several groups contributes
	// their full usage to each of those groups' rows, so the named-group rows overlap
	// and their sum can exceed the org total. A null value is the single unassigned
	// row: users in no group on that (UTC) day. For the true org total, run the same
	// query without `group_by[]`.
	RBACGroupID string `json:"rbac_group_id" api:"required"`
	// Service tier the usage was served at. Populated only when `service_tier` is in
	// `group_by[]`; null for usage with no service tier (for example, code execution).
	//
	// Any of "batch", "flex", "flex_discount", "priority", "priority_on_demand",
	// "standard".
	ServiceTier BetaAnalyticsServiceTier `json:"service_tier" api:"required"`
	// Claude Managed Agents session that incurred the usage. Populated only when
	// `session_id` is in `group_by[]`; null for usage outside a managed session.
	SessionID string `json:"session_id" api:"required"`
	// Slack channel the usage originated from. Populated only when `slack_channel_id`
	// is in `group_by[]`; null for usage outside Slack, for some Claude Tag usage that
	// has no channel recorded, and for usage recorded before channel attribution was
	// enabled.
	SlackChannelID string `json:"slack_channel_id" api:"required"`
	// Inference speed mode of the usage or cost: `fast` or `standard`. Null unless
	// `speed` is in `group_by[]`.
	//
	// Any of "fast", "standard".
	Speed BetaAnalyticsSpeed `json:"speed" api:"required"`
	// The row's value for each tag in `group_by[]`, under its namespace, as in
	// `{"claude_project": {"cost_code": "CC4410"}}`. A value is null for usage with no
	// value for that key. Keys match ignoring case, so a row's key can differ in case
	// from the key you sent. Under `claude_apps`, a value that isn't one of the key's
	// values shows as `anthropic:unknown:<id>`, where `<id>` is the value's ID, or as
	// `anthropic:unknown` if it has no ID. You can filter on these labels. Null unless
	// a tag is in `group_by[]`.
	Tags map[string]map[string]string `json:"tags" api:"required"`
	// Token type when `cost_type` is `tokens`; null otherwise.
	//
	// Any of "cache_creation.ephemeral_1h_input_tokens",
	// "cache_creation.ephemeral_5m_input_tokens", "cache_read_input_tokens",
	// "output_tokens", "uncached_input_tokens".
	TokenType BetaAnalyticsTokenType `json:"token_type" api:"required"`
	// User profile the usage was attributed to, as a tagged `uprof_` ID. Populated
	// only when `user_profile_id` is in `group_by[]`; null for usage that named no
	// profile.
	UserProfileID string `json:"user_profile_id" api:"required"`
	// Workspace the usage occurred in, as a tagged workspace ID, including a Claude
	// Platform organization's default workspace. Populated only when `workspace_id` is
	// in `group_by[]`; null for usage in a Claude Enterprise organization's default
	// workspace, which is its only workspace.
	WorkspaceID string `json:"workspace_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Actor             respjson.Field
		ActorType         respjson.Field
		AgentID           respjson.Field
		APIKeyID          respjson.Field
		ClaudeProjectID   respjson.Field
		ClaudeTagCategory respjson.Field
		ClaudeTagUserID   respjson.Field
		ContextWindow     respjson.Field
		CostType          respjson.Field
		DeploymentID      respjson.Field
		EnvironmentID     respjson.Field
		InferenceGeo      respjson.Field
		Model             respjson.Field
		OrganizationID    respjson.Field
		Product           respjson.Field
		RBACGroupID       respjson.Field
		ServiceTier       respjson.Field
		SessionID         respjson.Field
		SlackChannelID    respjson.Field
		Speed             respjson.Field
		Tags              respjson.Field
		TokenType         respjson.Field
		UserProfileID     respjson.Field
		WorkspaceID       respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaAnalyticsCostGroup) RawJSON() string { return r.JSON.raw }
func (r *BetaAnalyticsCostGroup) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaAnalyticsCostGroupBy string

const (
	BetaAnalyticsCostGroupByActor             BetaAnalyticsCostGroupBy = "actor"
	BetaAnalyticsCostGroupByActorType         BetaAnalyticsCostGroupBy = "actor_type"
	BetaAnalyticsCostGroupByAgentID           BetaAnalyticsCostGroupBy = "agent_id"
	BetaAnalyticsCostGroupByAPIKeyID          BetaAnalyticsCostGroupBy = "api_key_id"
	BetaAnalyticsCostGroupByClaudeProjectID   BetaAnalyticsCostGroupBy = "claude_project_id"
	BetaAnalyticsCostGroupByClaudeTagCategory BetaAnalyticsCostGroupBy = "claude_tag_category"
	BetaAnalyticsCostGroupByClaudeTagUserID   BetaAnalyticsCostGroupBy = "claude_tag_user_id"
	BetaAnalyticsCostGroupByContextWindow     BetaAnalyticsCostGroupBy = "context_window"
	BetaAnalyticsCostGroupByCostType          BetaAnalyticsCostGroupBy = "cost_type"
	BetaAnalyticsCostGroupByDeploymentID      BetaAnalyticsCostGroupBy = "deployment_id"
	BetaAnalyticsCostGroupByEnvironmentID     BetaAnalyticsCostGroupBy = "environment_id"
	BetaAnalyticsCostGroupByInferenceGeo      BetaAnalyticsCostGroupBy = "inference_geo"
	BetaAnalyticsCostGroupByModel             BetaAnalyticsCostGroupBy = "model"
	BetaAnalyticsCostGroupByOrganizationID    BetaAnalyticsCostGroupBy = "organization_id"
	BetaAnalyticsCostGroupByProduct           BetaAnalyticsCostGroupBy = "product"
	BetaAnalyticsCostGroupByRBACGroupID       BetaAnalyticsCostGroupBy = "rbac_group_id"
	BetaAnalyticsCostGroupByServiceTier       BetaAnalyticsCostGroupBy = "service_tier"
	BetaAnalyticsCostGroupBySessionID         BetaAnalyticsCostGroupBy = "session_id"
	BetaAnalyticsCostGroupBySlackChannelID    BetaAnalyticsCostGroupBy = "slack_channel_id"
	BetaAnalyticsCostGroupBySpeed             BetaAnalyticsCostGroupBy = "speed"
	BetaAnalyticsCostGroupByTokenType         BetaAnalyticsCostGroupBy = "token_type"
	BetaAnalyticsCostGroupByUserProfileID     BetaAnalyticsCostGroupBy = "user_profile_id"
	BetaAnalyticsCostGroupByWorkspaceID       BetaAnalyticsCostGroupBy = "workspace_id"
)

type BetaAnalyticsCostItem struct {
	// Cost for this row.
	Cost BetaAnalyticsCostMetrics `json:"cost" api:"required"`
	// End of the period this row covers (exclusive), as an RFC 3339 UTC timestamp: the
	// end of the row's time bucket when a time-bucket width is set; otherwise the
	// requested `ending_at` (or, when omitted, the earlier of now and `starting_at`
	// plus 31 days) rounded down to the hour, because without a time bucket the report
	// covers whole hours.
	EndingAt time.Time `json:"ending_at" api:"required" format:"date-time"`
	// The dimension values this row's cost is broken out by.
	Group BetaAnalyticsCostGroup `json:"group" api:"required"`
	// Start of the period this row covers (inclusive), as an RFC 3339 UTC timestamp:
	// the start of the row's time bucket when a time-bucket width is set, otherwise
	// the requested `starting_at` rounded down to the hour.
	StartingAt time.Time `json:"starting_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cost        respjson.Field
		EndingAt    respjson.Field
		Group       respjson.Field
		StartingAt  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaAnalyticsCostItem) RawJSON() string { return r.JSON.raw }
func (r *BetaAnalyticsCostItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The cost of one row.
type BetaAnalyticsCostMetrics struct {
	// Amount (post-discount, pre-credit) in fractional cents (minor units).
	Amount string `json:"amount" api:"required"`
	// Currency code for the cost amount. Currently always `"USD"`.
	Currency string `json:"currency" api:"required"`
	// List-price amount (pre-discount) in fractional cents.
	ListAmount string `json:"list_amount" api:"required"`
	// Number of API requests in this row's scope. Null when `group_by` includes
	// `cost_type` or `token_type` (the count has no per-component attribution; read it
	// from the ungrouped response). For sandbox / code-execution events, this counts
	// execution spans rather than HTTP requests (these rows surface with
	// `product: null`).
	Requests int64 `json:"requests" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Currency    respjson.Field
		ListAmount  respjson.Field
		Requests    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaAnalyticsCostMetrics) RawJSON() string { return r.JSON.raw }
func (r *BetaAnalyticsCostMetrics) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaAnalyticsCostOrderBy string

const (
	BetaAnalyticsCostOrderByAmount     BetaAnalyticsCostOrderBy = "amount"
	BetaAnalyticsCostOrderByListAmount BetaAnalyticsCostOrderBy = "list_amount"
	BetaAnalyticsCostOrderByTime       BetaAnalyticsCostOrderBy = "time"
)

type BetaOrganizationAnalyticsCostListParams struct {
	// Start of range, inclusive. RFC 3339 tz-aware. Must be no earlier than
	// 2026-01-01T00:00:00Z and, on the first page, on a UTC day no more than 456 days
	// before the current UTC day.
	StartingAt time.Time `query:"starting_at" api:"required" format:"date-time" json:"-"`
	// End of range, exclusive. Required when `time_bucket_width` is set. Without
	// `time_bucket_width`, defaults to the earlier of now and `starting_at` + 31 days.
	// The range may span at most 31 days. With `claude_project_id` or a tag in
	// `group_by[]`, the limit can be lower and `ending_at` can be required: see the
	// `claude_project_id` row field and `group_by[]`.
	EndingAt param.Opt[time.Time] `query:"ending_at,omitzero" format:"date-time" json:"-"`
	// Opaque cursor from a previous response's `next_page` field.
	Page param.Opt[string] `query:"page,omitzero" json:"-"`
	// If true, omit rows whose `actor` is a `user_actor` with `deleted: true`.
	// Requires `group_by[]=actor`. Rows for other actor types, and rows whose `actor`
	// is null, are always kept. A page may contain fewer than `limit` rows; use
	// `has_more` and `next_page` to paginate as usual.
	ExcludeDeletedUsers param.Opt[bool] `query:"exclude_deleted_users,omitzero" json:"-"`
	// Number of rows per page (1-1000, default 20). `cost_type`/`token_type` fan-out
	// rows (cost endpoint only) do not count toward this limit, so `data` can exceed
	// it.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Filter to usage attributed to specific identities, by tagged ID: a `user_...`,
	// `svac_...` (service account), or `apikey_...` ID. An `apikey_` entry matches
	// only usage attributed to the key itself, not usage on that key attributed to a
	// user or service account (use `api_key_ids[]` for every request a key
	// authenticated). Federated identities have no tagged ID; select them with
	// `actor_types[]`. Use `group_by[]=actor` to break out per-identity values.
	ActorIDs []string `query:"actor_ids,omitzero" json:"-"`
	// Filter to usage attributed to specific kinds of identity. Use
	// `group_by[]=actor_type` to break out per-kind values.
	ActorTypes []BetaAnalyticsActorType `query:"actor_types,omitzero" json:"-"`
	// Filter to usage incurred by sessions of specific Claude Managed Agents agents.
	// Use `group_by[]=agent_id` to break out per-agent values.
	AgentIDs []string `query:"agent_ids,omitzero" json:"-"`
	// Filter to usage authenticated by specific API keys, by tagged API key ID
	// (`apikey_...`), whichever identity the usage is attributed to. Include an empty
	// entry (`api_key_ids[]=`) to also match usage that no API key authenticated. Use
	// `group_by[]=api_key_id` to break out per-key values; usage without a key has a
	// null `api_key_id`.
	APIKeyIDs []string `query:"api_key_ids,omitzero" json:"-"`
	// Filter to usage in specific claude.ai Projects, by Project ID (for example
	// `claude_proj_...` or `chan_...`), matched exactly. Usage outside a Project never
	// matches. Use `group_by[]=claude_project_id` to break out per-Project values.
	ClaudeProjectIDs []string `query:"claude_project_ids,omitzero" json:"-"`
	// Filter to Claude Tag (Claude in Slack) usage in specific spend categories. Usage
	// with no category never matches. Use `group_by[]=claude_tag_category` to break
	// out per-category values.
	ClaudeTagCategories []BetaAnalyticsClaudeTagCategory `query:"claude_tag_categories,omitzero" json:"-"`
	// Filter to Claude Tag (Claude in Slack) usage attributed to specific Slack users,
	// by Slack user ID (for example `U0123ABCDEF`), not claude.ai user ID. Usage that
	// is not Claude Tag, and Claude Tag usage not attributed to a single user, never
	// matches. Use `group_by[]=claude_tag_user_id` to break out per-user values.
	ClaudeTagUserIDs []string `query:"claude_tag_user_ids,omitzero" json:"-"`
	// Filter to specific context-window pricing tiers. Use `group_by[]=context_window`
	// to break out per-tier values.
	ContextWindows []BetaAnalyticsContextWindow `query:"context_windows,omitzero" json:"-"`
	// Filter to usage incurred by Claude Managed Agents sessions that specific
	// deployments started. Use `group_by[]=deployment_id` to break out per-deployment
	// values.
	DeploymentIDs []string `query:"deployment_ids,omitzero" json:"-"`
	// Filter to usage incurred by Claude Managed Agents sessions that ran in specific
	// environments. Use `group_by[]=environment_id` to break out per-environment
	// values.
	EnvironmentIDs []string `query:"environment_ids,omitzero" json:"-"`
	// Dimensions to break cost out by (at most 5, not counting `cost_type` and
	// `token_type`): one row per combination of their values with cost in the range
	// (and per time bucket, when `time_bucket_width` is set), every combination
	// returned across pages rather than a capped top set. `cost_type` and `token_type`
	// do not count toward `limit`: `cost_type` returns one row per cost component
	// (tokens, web search, code execution, and `session_usage`, Claude Managed Agents
	// session time); `token_type` returns one row per token type, each with
	// `cost_type: "tokens"`; combining both returns the per-token-type rows plus the
	// web-search, code-execution and session-usage rows. When omitted, a single row
	// aggregates the whole range. Also takes up to 5 claude.ai Project tags, as
	// `tags.claude_project[<key>]`, such as `tags.claude_project[cost_code]`; these
	// don't count toward the 5 dimensions. `tags.claude_apps[<key>]` tags work the
	// same way, and the two kinds share the limit of 5. A `tags.claude_apps[<key>]`
	// tag shows the chat or session's value for usage with no `claude_project_id`, and
	// otherwise the Project's value. If the Project has no value for the key, it's
	// null. A value set on a chat or session while it's in that Project may or may not
	// count. With `time_bucket_width` "1h" or "1m", `group_by[]` takes only 1 tag.
	// Grouping by a tag has the date-range limits given on the `claude_project_id` row
	// field, and cannot be combined with `group_by[]=rbac_group_id` or the
	// `rbac_group_ids[]` filter. For those date-range limits, one
	// `tags.claude_apps[<key>]` key counts as grouping by Project. Beside
	// `claude_project_id`, it needs daily buckets or none. Beside a Project tag or
	// another `tags.claude_apps[<key>]` key, it counts as another dimension for those
	// limits, though not toward the 5 dimensions. For a parent organization's API key,
	// or where the organization can't use these tags, a request that groups by one
	// gets a 400.
	GroupBy []BetaAnalyticsCostGroupBy `query:"group_by,omitzero" json:"-"`
	// Filter to specific inference regions. `not_available` matches rows where the
	// region is unset. Use `group_by[]=inference_geo` to break out per-region values.
	InferenceGeos []BetaAnalyticsInferenceGeoFilter `query:"inference_geos,omitzero" json:"-"`
	// Models to include. Defaults to all models. Use `group_by[]=model` to break out
	// per-model values.
	Models []string `query:"models,omitzero" json:"-"`
	// Filter a parent organization's report to specific child organizations, by
	// organization UUID or `org_` ID; an ID that is not one of its child organizations
	// matches nothing. The report leaves out child organizations with HIPAA readiness
	// enabled, and naming one returns a 400 error. Requires an API key created at the
	// parent organization level. Use `group_by[]=organization_id` to break out
	// per-organization values.
	OrganizationIDs []string `query:"organization_ids,omitzero" json:"-"`
	// Product surfaces to include. Defaults to all products.
	Products []BetaAnalyticsUsageCostProductFilter `query:"products,omitzero" json:"-"`
	// Filter to usage attributed to specific RBAC groups. Accepts tagged RBAC group
	// IDs (`rbac_group_...`) or bare group UUIDs. A row matches when the user belonged
	// to any of the listed groups on the (UTC) day the usage occurred; usage with no
	// group attribution never matches.
	RBACGroupIDs []string `query:"rbac_group_ids,omitzero" json:"-"`
	// Filter to specific service tiers. Use `group_by[]=service_tier` to break out
	// per-tier values.
	ServiceTiers []BetaAnalyticsServiceTier `query:"service_tiers,omitzero" json:"-"`
	// Filter to usage incurred by specific Claude Managed Agents sessions, by tagged
	// session ID (`sesn_...`). Use `group_by[]=session_id` to break out per-session
	// values.
	SessionIDs []string `query:"session_ids,omitzero" json:"-"`
	// Filter to usage originating from specific Slack channels. Use
	// `group_by[]=slack_channel_id` to break out per-channel values.
	SlackChannelIDs []string `query:"slack_channel_ids,omitzero" json:"-"`
	// Filter to fast or standard inference mode. Use `group_by[]=speed` to break out
	// per-mode values.
	Speeds []BetaAnalyticsSpeed `query:"speeds,omitzero" json:"-"`
	// Filter to usage attributed to specific user profiles, by tagged user profile ID
	// (`uprof_...`). Use `group_by[]=user_profile_id` to break out per-profile values.
	UserProfileIDs []string `query:"user_profile_ids,omitzero" json:"-"`
	// Filter to usage in specific workspaces, by tagged workspace ID (`wrkspc_...`).
	// Use `group_by[]=workspace_id` to break out per-workspace values.
	WorkspaceIDs []string `query:"workspace_ids,omitzero" json:"-"`
	// Sort direction of the `order_by` metric, or of the time buckets when `order_by`
	// is `time` and `time_bucket_width` is set. Defaults to `desc`.
	//
	// Any of "asc", "desc".
	Order BetaAnalyticsUsageCostSortOrder `query:"order,omitzero" json:"-"`
	// Row order. A metric ranks rows by that metric in the `order` direction. `time`
	// orders rows by time bucket in the `order` direction (newest first by default)
	// and, within a bucket, by `amount`, highest first. `time` takes effect only with
	// `time_bucket_width`; without it, `time` is the same as `amount`. Defaults to
	// `amount`.
	//
	// Any of "amount", "list_amount", "time".
	OrderBy BetaAnalyticsCostOrderBy `query:"order_by,omitzero" json:"-"`
	// Filters by tag value. `tags[claude_project][cost_code][]=CC4410` matches the
	// tags of the claude.ai Project the usage ran in.
	// `tags[claude_apps][cost_code][]=CC4410` matches the value that
	// `tags.claude_apps[cost_code]` shows in `group_by[]`. Values for one key combine
	// with OR, and different keys combine with AND. An empty value matches usage with
	// no value for that key. A request may hold at most 20 values across all keys. A
	// filter's keys and values are part of the URL, so they can appear in request
	// logs. For a parent organization's API key, or where the organization can't use
	// these tags, a request with this filter gets a 400.
	Tags BetaOrganizationAnalyticsCostListParamsTags `query:"tags,omitzero" json:"-"`
	// Time-bucket granularity. When set, rows are returned per time bucket (one per
	// bucket and dimension combination with usage) and each row's `starting_at` and
	// `ending_at` are that bucket's bounds; the time bucket counts toward `limit`.
	// `ending_at` is required when `time_bucket_width` is set, and with
	// `time_bucket_width="1m"` the range may span at most 24 hours, or 6 hours when
	// `group_by[]` has `claude_project_id` or a tag. When omitted, each row aggregates
	// the requested range with `starting_at` and `ending_at` each rounded down to the
	// hour.
	//
	// Any of "1d", "1h", "1m".
	TimeBucketWidth BetaAnalyticsTimeBucketWidth `query:"time_bucket_width,omitzero" json:"-"`
	// This endpoint is in beta: requests must send `analytics-usage-cost-2026-08-24`
	// in this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BetaOrganizationAnalyticsCostListParams]'s query parameters
// as `url.Values`.
func (r BetaOrganizationAnalyticsCostListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Filters by tag value. `tags[claude_project][cost_code][]=CC4410` matches the
// tags of the claude.ai Project the usage ran in.
// `tags[claude_apps][cost_code][]=CC4410` matches the value that
// `tags.claude_apps[cost_code]` shows in `group_by[]`. Values for one key combine
// with OR, and different keys combine with AND. An empty value matches usage with
// no value for that key. A request may hold at most 20 values across all keys. A
// filter's keys and values are part of the URL, so they can appear in request
// logs. For a parent organization's API key, or where the organization can't use
// these tags, a request with this filter gets a 400.
type BetaOrganizationAnalyticsCostListParamsTags struct {
	ClaudeApps    map[string][]string `query:"claude_apps,omitzero" json:"-"`
	ClaudeProject map[string][]string `query:"claude_project,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BetaOrganizationAnalyticsCostListParamsTags]'s query
// parameters as `url.Values`.
func (r BetaOrganizationAnalyticsCostListParamsTags) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
