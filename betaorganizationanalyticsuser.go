package anthropic

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/apiquery"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/pagination"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
)

// BetaOrganizationAnalyticsUserService contains methods and other services that
// help with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaOrganizationAnalyticsUserService] method instead.
type BetaOrganizationAnalyticsUserService struct {
	Options []option.RequestOption
}

// NewBetaOrganizationAnalyticsUserService generates a new service that applies the
// given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewBetaOrganizationAnalyticsUserService(opts ...option.RequestOption) (r BetaOrganizationAnalyticsUserService) {
	r = BetaOrganizationAnalyticsUserService{}
	r.Options = opts
	return
}

// Get per-user activity for a given day, with cursor-based pagination.
//
// Returns activity metrics for each user in the organization, sorted by email
// address. Use `group_by[]` for per-RBAC-group aggregates, or `filter[]` to scope
// results to specific members, groups, or a chat project. Available to
// organizations on a Claude Enterprise plan. Requires an API key with the
// `read:analytics` scope.
func (r *BetaOrganizationAnalyticsUserService) List(ctx context.Context, query BetaOrganizationAnalyticsUserListParams, opts ...option.RequestOption) (res *pagination.PageCursor[BetaAnalyticsUserActivity], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/organizations/analytics/users"
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.analytics.users.list", "/v1/organizations/analytics/users", "date", "ending_date", "filter", "group_by", "limit", "order", "order_by", "page", "starting_date"))
	opts = append(opts, requestconfig.WithSpanContentQuery("page"))
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, query, &res, opts...)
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

// Get per-user activity for a given day, with cursor-based pagination.
//
// Returns activity metrics for each user in the organization, sorted by email
// address. Use `group_by[]` for per-RBAC-group aggregates, or `filter[]` to scope
// results to specific members, groups, or a chat project. Available to
// organizations on a Claude Enterprise plan. Requires an API key with the
// `read:analytics` scope.
func (r *BetaOrganizationAnalyticsUserService) ListAutoPaging(ctx context.Context, query BetaOrganizationAnalyticsUserListParams, opts ...option.RequestOption) *pagination.PageCursorAutoPager[BetaAnalyticsUserActivity] {
	return pagination.NewPageCursorAutoPager(r.List(ctx, query, opts...))
}

type BetaOrganizationAnalyticsUserListParams struct {
	// UTC date in YYYY-MM-DD format. The day to get user activity for. Data is
	// typically available with a 1-day lag (varies by query; the error for a
	// too-recent date names the latest available day) and may be revised by a few
	// percent over the following days. No earlier than 2026-01-01.
	Date param.Opt[time.Time] `query:"date,omitzero" format:"date" json:"-"`
	// UTC date in YYYY-MM-DD format. End of the date range (exclusive); only valid
	// with `starting_date`. Data is typically available with a 1-day lag (varies by
	// query; the error for a too-recent date names the latest available day), so this
	// can be at most today — which is also the default when omitted, resolved once
	// when the first page is served and reused for the rest of the pagination
	// sequence. At most 366 days after `starting_date`.
	EndingDate param.Opt[time.Time] `query:"ending_date,omitzero" format:"date" json:"-"`
	// Number of results per page (1-1000, default 100).
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Sort field. Supported on this endpoint: `email_address`,
	// `chat_cowork_unified_metrics.chat.message_count`,
	// `chat_cowork_unified_metrics.sessions.action_count`,
	// `chat_cowork_unified_metrics.sessions.artifacts_created_count`,
	// `chat_cowork_unified_metrics.sessions.file_edit_count`,
	// `chat_cowork_unified_metrics.sessions.message_count`,
	// `chat_metrics.distinct_skills_used_count`, `chat_metrics.message_count`,
	// `claude_code_metrics.core_metrics.artifacts_created_count`,
	// `claude_code_metrics.core_metrics.commit_count`,
	// `claude_code_metrics.core_metrics.distinct_session_count`,
	// `claude_code_metrics.core_metrics.lines_of_code.added_count`,
	// `claude_code_metrics.core_metrics.lines_of_code.removed_count`,
	// `claude_code_metrics.core_metrics.pull_request_count`,
	// `cowork_metrics.action_count`, `cowork_metrics.artifacts_created_count`,
	// `cowork_metrics.distinct_connectors_used_count`,
	// `cowork_metrics.distinct_plugins_used_count`,
	// `cowork_metrics.distinct_session_count`, `cowork_metrics.file_edit_count`,
	// `cowork_metrics.message_count`, `design_metrics.distinct_projects_used_count`,
	// `design_metrics.distinct_session_count`, `design_metrics.message_count`,
	// `last_activity_date`, `office_metrics.excel.distinct_session_count`,
	// `office_metrics.excel.message_count`,
	// `office_metrics.outlook.distinct_session_count`,
	// `office_metrics.outlook.message_count`,
	// `office_metrics.powerpoint.distinct_session_count`,
	// `office_metrics.powerpoint.message_count`,
	// `office_metrics.word.distinct_session_count`,
	// `office_metrics.word.message_count`, `web_search_count`. An unsupported value
	// returns 400. The default is `email_address`. Sending it, or `order` without
	// `order_by`, returns 400 if the request also has `group_by[]`.
	// `last_activity_date` can be used only with `starting_date`. The
	// `chat_cowork_unified_metrics` values can be used only where Chat and Cowork
	// unified is available. With a `project_id` filter, the only metrics supported are
	// `chat_metrics.message_count`, `chat_cowork_unified_metrics.chat.message_count`,
	// and `last_activity_date`.
	OrderBy param.Opt[string] `query:"order_by,omitzero" json:"-"`
	// Opaque cursor from a previous response's `next_page` field.
	Page param.Opt[string] `query:"page,omitzero" json:"-"`
	// UTC date in YYYY-MM-DD format. Start of a date range (inclusive). Enables rollup
	// mode: one row per entity aggregated over the whole range — addable counters are
	// summed across days, and a distinct count is never summed where summing could
	// double-count (a field's range value is recomputed exactly over the window,
	// approximate via HLL with typical error under 2%, null, or — for the
	// creation-event counts, whose per-day values cannot overlap — a per-day sum that
	// is itself exact; each field's own description says which). Use either `date` or
	// `starting_date`, not both. Data is typically available with a 1-day lag (varies
	// by query; the error for a too-recent date names the latest available day) and
	// may be revised by a few percent over the following days. No earlier than
	// 2026-01-01.
	StartingDate param.Opt[time.Time] `query:"starting_date,omitzero" format:"date" json:"-"`
	// Filters as `dimension:value`, e.g. `filter[]=rbac_group_id:{id}`. Repeat the
	// param for OR within a dimension and across dimensions for AND. Supported
	// dimensions on this endpoint: `project_id`, `rbac_group_id`, `user_id`. Value
	// forms: `project_id` takes a tagged project id (`claude_proj_...`);
	// `rbac_group_id` takes the tagged id (`rbac_group_...`, as emitted in responses
	// and by the spend-limits API) or a bare group UUID, and matches users who held
	// the group at any point during each covered UTC day (time-of-usage attribution);
	// `user_id` takes a tagged user id (`user_...`), as emitted in responses. An
	// unsupported dimension returns 400. At most 100 entries. A `project_id` filter
	// limits each member's row to their claude.ai chat activity in that project and
	// cannot be combined with `group_by[]` or an `rbac_group_id` filter. On these
	// rows, every count in `chat_cowork_unified_metrics.sessions` is 0, because
	// sessions are not measured per project. On any day a member sent a chat message
	// in Chat and Cowork unified, all of that member's project activity for the day is
	// counted in `chat_cowork_unified_metrics.chat` instead of `chat_metrics`.
	Filter []string `query:"filter,omitzero" json:"-"`
	// Dimensions to break results out by (e.g. `group_by[]=rbac_group_id`). Supported
	// on this endpoint: `rbac_group_id`. Rows are already per-member, so the one
	// supported grouping aggregates them per RBAC group instead. Grouped rows carry
	// the requested dimension values as additional fields and paginate like ungrouped
	// responses via `next_page`; an unsupported dimension returns 400. `rbac_group_id`
	// attributes a user to every group they held at any point during each covered UTC
	// day, so grouped rows are not an exclusive partition and can sum above org-level
	// totals. At most 100 entries.
	GroupBy []BetaAnalyticsUserGroupBy `query:"group_by,omitzero" json:"-"`
	// Sort direction: `asc` or `desc`. Defaults to `asc` for the endpoint's sort
	// column and to `desc` when `order_by` names a metric (a top-N ranking). Applies
	// to `order_by`, or to the endpoint's default sort field when `order_by` is
	// omitted.
	//
	// Any of "asc", "desc".
	Order BetaAnalyticsOrder `query:"order,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BetaOrganizationAnalyticsUserListParams]'s query parameters
// as `url.Values`.
func (r BetaOrganizationAnalyticsUserListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
