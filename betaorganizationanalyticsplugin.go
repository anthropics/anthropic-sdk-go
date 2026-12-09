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

// BetaOrganizationAnalyticsPluginService contains methods and other services that
// help with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaOrganizationAnalyticsPluginService] method instead.
type BetaOrganizationAnalyticsPluginService struct {
	Options []option.RequestOption
}

// NewBetaOrganizationAnalyticsPluginService generates a new service that applies
// the given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewBetaOrganizationAnalyticsPluginService(opts ...option.RequestOption) (r BetaOrganizationAnalyticsPluginService) {
	r = BetaOrganizationAnalyticsPluginService{}
	r.Options = opts
	return
}

// Get per-plugin install + invocation usage for a given day, with pagination.
//
// Returns plugin usage metrics for the organization across Claude Code, Cowork,
// and Chat and Cowork unified (Cowork's features inside claude.ai chat), sorted by
// plugin name. The `plugin_name` value `third-party` is an aggregate bucket, not a
// plugin: it collects plugin activity, from any surface, for which the reporting
// client did not provide a plugin name — so an organization's own plugins can
// contribute both to their own named rows and to this bucket.
//
// The `plugin_name` value `anthropic-skills` is usually not a plugin that members
// installed. It collects use of skills that the Claude desktop app adds to some of
// the Cowork and Claude Code sessions it runs, such as Anthropic's built-in skills
// and skills enabled on a member's account. Skills used in chat or in cloud
// sessions almost never add to this row. So it can fall even when skill use does
// not, for example when work moves to chat or cloud sessions after Chat and Cowork
// unified is turned on.
//
// Skill use recorded without any plugin is in no `/plugins` row. `third-party`
// does not collect it, because that row is for plugins whose name was not
// provided. Outside those desktop sessions, this can include skills enabled on a
// member's account. Use `/skills` to track skill use.
//
// Use `group_by[]` to break usage out per member, per RBAC group, or per product
// surface, and `filter[]` to scope results; the parameter descriptions list the
// supported dimensions. Requires an API key with the `read:analytics` scope.
// `starting_date` / `ending_date` select range-rollup mode like `/skills`.
func (r *BetaOrganizationAnalyticsPluginService) List(ctx context.Context, query BetaOrganizationAnalyticsPluginListParams, opts ...option.RequestOption) (res *pagination.PageCursor[BetaAnalyticsPluginActivity], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/organizations/analytics/plugins"
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.analytics.plugins.list", "/v1/organizations/analytics/plugins", "date", "ending_date", "filter", "group_by", "limit", "order", "order_by", "page", "starting_date"))
	opts = append(opts, requestconfig.WithSpanContentQuery("filter"))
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

// Get per-plugin install + invocation usage for a given day, with pagination.
//
// Returns plugin usage metrics for the organization across Claude Code, Cowork,
// and Chat and Cowork unified (Cowork's features inside claude.ai chat), sorted by
// plugin name. The `plugin_name` value `third-party` is an aggregate bucket, not a
// plugin: it collects plugin activity, from any surface, for which the reporting
// client did not provide a plugin name — so an organization's own plugins can
// contribute both to their own named rows and to this bucket.
//
// The `plugin_name` value `anthropic-skills` is usually not a plugin that members
// installed. It collects use of skills that the Claude desktop app adds to some of
// the Cowork and Claude Code sessions it runs, such as Anthropic's built-in skills
// and skills enabled on a member's account. Skills used in chat or in cloud
// sessions almost never add to this row. So it can fall even when skill use does
// not, for example when work moves to chat or cloud sessions after Chat and Cowork
// unified is turned on.
//
// Skill use recorded without any plugin is in no `/plugins` row. `third-party`
// does not collect it, because that row is for plugins whose name was not
// provided. Outside those desktop sessions, this can include skills enabled on a
// member's account. Use `/skills` to track skill use.
//
// Use `group_by[]` to break usage out per member, per RBAC group, or per product
// surface, and `filter[]` to scope results; the parameter descriptions list the
// supported dimensions. Requires an API key with the `read:analytics` scope.
// `starting_date` / `ending_date` select range-rollup mode like `/skills`.
func (r *BetaOrganizationAnalyticsPluginService) ListAutoPaging(ctx context.Context, query BetaOrganizationAnalyticsPluginListParams, opts ...option.RequestOption) *pagination.PageCursorAutoPager[BetaAnalyticsPluginActivity] {
	return pagination.NewPageCursorAutoPager(r.List(ctx, query, opts...))
}

type BetaOrganizationAnalyticsPluginListParams struct {
	// UTC date in YYYY-MM-DD format. The day to get plugin usage for. Data is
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
	// Sort field. Supported on this endpoint: `plugin_name`, `distinct_user_count`,
	// `install_count`, `invocation_count`. An unsupported value returns 400. The
	// default is `plugin_name`. Sending it, or `order` without `order_by`, returns 400
	// if the request also has `group_by[]` or a filter on `product`, `rbac_group_id`,
	// or `user_id`.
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
	// dimensions on this endpoint: `plugin_name`, `product`, `rbac_group_id`,
	// `user_id`. Value forms: `plugin_name` matches case-insensitively; `product` is
	// `chat_cowork_unified`, `claude_code`, or `cowork` (the only surfaces with plugin
	// attribution); `rbac_group_id` takes the tagged id (`rbac_group_...`, as emitted
	// in responses and by the spend-limits API) or a bare group UUID, and matches
	// users who held the group at any point during each covered UTC day (time-of-usage
	// attribution); `user_id` takes a tagged user id (`user_...`), as emitted in
	// responses. An unsupported dimension returns 400. At most 100 entries.
	// `chat_cowork_unified` is accepted as a `product` value only where Chat and
	// Cowork unified is available.
	Filter []string `query:"filter,omitzero" json:"-"`
	// Dimensions to break results out by (e.g. `group_by[]=user_id`). Supported on
	// this endpoint: `product`, `rbac_group_id`, `user_id`. On this endpoint `product`
	// takes the values `chat_cowork_unified`, `claude_code`, or `cowork` only (the
	// surfaces with plugin attribution). Grouped rows carry the requested dimension
	// values as additional fields and paginate like ungrouped responses via
	// `next_page`; an unsupported dimension returns 400. `rbac_group_id` attributes a
	// user to every group they held at any point during each covered UTC day, so
	// grouped rows are not an exclusive partition and can sum above org-level totals.
	// At most 100 entries.
	GroupBy []BetaAnalyticsPluginGroupBy `query:"group_by,omitzero" json:"-"`
	// Sort direction: `asc` or `desc`. Defaults to `asc` for the endpoint's sort
	// column and to `desc` when `order_by` names a metric (a top-N ranking). Applies
	// to `order_by`, or to the endpoint's default sort field when `order_by` is
	// omitted.
	//
	// Any of "asc", "desc".
	Order BetaAnalyticsOrder `query:"order,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BetaOrganizationAnalyticsPluginListParams]'s query
// parameters as `url.Values`.
func (r BetaOrganizationAnalyticsPluginListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
