package anthropic

import (
	"context"
	"errors"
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

// BetaOrganizationAppProjectTagService contains methods and other services that
// help with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaOrganizationAppProjectTagService] method instead.
type BetaOrganizationAppProjectTagService struct {
	Options []option.RequestOption
}

// NewBetaOrganizationAppProjectTagService generates a new service that applies the
// given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewBetaOrganizationAppProjectTagService(opts ...option.RequestOption) (r BetaOrganizationAppProjectTagService) {
	r = BetaOrganizationAppProjectTagService{}
	r.Options = opts
	return
}

// Retrieve a project's tags.
//
// Not every project can have tags. See
// [Which projects can have tags](/docs/en/manage-claude/project-tags#which-projects-can-have-tags).
//
// **Accepted credentials:** an organization-level Admin API key with the
// `read:project_tags` scope.
//
// Every request must include the beta header
// `anthropic-beta: ce-project-tags-2026-10-09`. The SDKs and the `ant` CLI send it
// for you. A request without it, or from an organization that doesn't have access
// to project tags, returns `404`. The Admin API for project tags is in beta for
// eligible Claude Enterprise organizations. See
// [Before you begin](/docs/en/manage-claude/project-tags#before-you-begin).
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeSandboxEgressRestricted] (HTTP 403)
func (r *BetaOrganizationAppProjectTagService) Get(ctx context.Context, claudeProjectID string, query BetaOrganizationAppProjectTagGetParams, opts ...option.RequestOption) (res *BetaProjectTags, err error) {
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
	opts = append([]option.RequestOption{option.WithHeader("anthropic-beta", "ce-project-tags-2026-10-09")}, opts...)
	if claudeProjectID == "" {
		err = errors.New("missing required claude_project_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/apps/projects/%s/tags", requestconfig.EscapePathSegment(claudeProjectID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.apps.projects.tags.retrieve", "/v1/organizations/apps/projects/{claude_project_id}/tags"), requestconfig.WithSpanAttribute("anthropic.organization.app.project.id", claudeProjectID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Set or remove a project's tags, merging the changes into the tags it has. Values
// for keys you don't name are kept.
//
// Not every project can have tags. See
// [Which projects can have tags](/docs/en/manage-claude/project-tags#which-projects-can-have-tags).
//
// A tag set with an upgraded project's classic ID stays on the classic project and
// doesn't reach the upgraded project.
//
// On the project that the request names, all of the changes apply, or none do. A
// project can have values for at most 16 tag keys, archived keys included. The
// limit applies to the result, so one request can remove a tag and add another.
//
// **Accepted credentials:** an organization-level Admin API key with the
// `write:project_tags` scope.
//
// Every request must include the beta header
// `anthropic-beta: ce-project-tags-2026-10-09`. The SDKs and the `ant` CLI send it
// for you. A request without it, or from an organization that doesn't have access
// to project tags, returns `404`. The Admin API for project tags is in beta for
// eligible Claude Enterprise organizations. See
// [Before you begin](/docs/en/manage-claude/project-tags#before-you-begin).
//
// A write that returns `503` may have applied. Retrying it is safe.
//
// When the returned error is an [*apierror.Error], compare the
// [apierror.Error.ErrorCode] against these values.
//
//   - [ErrorCodeBetaInvalidTagValue] (HTTP 400)
//   - [ErrorCodeBetaTagKeyArchived] (HTTP 400)
//   - [ErrorCodeBetaTagValueArchived] (HTTP 400)
//   - [ErrorCodeBetaTagValueNotOnList] (HTTP 400)
//   - [ErrorCodeBetaTooManyUnlistedTagValues] (HTTP 400)
//   - [ErrorCodeBetaUnknownTagKey] (HTTP 400)
//   - [ErrorCodeSandboxEgressRestricted] (HTTP 403)
func (r *BetaOrganizationAppProjectTagService) Update(ctx context.Context, claudeProjectID string, params BetaOrganizationAppProjectTagUpdateParams, opts ...option.RequestOption) (res *BetaProjectTags, err error) {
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
	opts = append([]option.RequestOption{option.WithHeader("anthropic-beta", "ce-project-tags-2026-10-09")}, opts...)
	if claudeProjectID == "" {
		err = errors.New("missing required claude_project_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/apps/projects/%s/tags", requestconfig.EscapePathSegment(claudeProjectID))
	opts = append(opts, requestconfig.WithQualifiers(map[string]string{"beta": "true"}))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.apps.projects.tags.update", "/v1/organizations/apps/projects/{claude_project_id}/tags"), requestconfig.WithSpanAttribute("anthropic.organization.app.project.id", claudeProjectID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// A project's tags.
type BetaProjectTags struct {
	// The project's ID. Treat it as an opaque string.
	ClaudeProjectID string `json:"claude_project_id" api:"required"`
	// The project's tags. Each name is a tag key's `key`, and each value is the
	// project's value for that key. Archived keys are included. A key with no value is
	// absent, and the object is empty when the project has no tags.
	Tags map[string]string `json:"tags" api:"required"`
	// Object type. Always `project_tags`.
	Type constant.ProjectTags `json:"type" default:"project_tags"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ClaudeProjectID respjson.Field
		Tags            respjson.Field
		Type            respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaProjectTags) RawJSON() string { return r.JSON.raw }
func (r *BetaProjectTags) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaOrganizationAppProjectTagGetParams struct {
	// This endpoint is in beta: requests must send `ce-project-tags-2026-10-09` in
	// this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

type BetaOrganizationAppProjectTagUpdateParams struct {
	// Changes to merge into the project's tags, at most 64 tag keys. Each name must
	// match a tag key's `key` exactly, including letter case. A string of 1 to 256
	// characters sets or replaces the tag key's value, and `null` removes it. Tag keys
	// that you don't name keep their values, and `{}` changes nothing.
	//
	// A value in `Tags` cannot be null. To remove a key's value, build the params with
	// `param.Override`. It replaces the whole request body, so the map you pass it
	// must hold every change for the call, including any values you set. For a key
	// named `team`:
	// `param.Override[anthropic.BetaOrganizationAppProjectTagUpdateParams](map[string]any{"tags": map[string]any{"team": nil}})`.
	Tags map[string]string `json:"tags,omitzero" api:"required"`
	// This endpoint is in beta: requests must send `ce-project-tags-2026-10-09` in
	// this header.
	Betas []AnthropicBeta `header:"anthropic-beta,omitzero" json:"-"`
	paramObj
}

func (r BetaOrganizationAppProjectTagUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow BetaOrganizationAppProjectTagUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BetaOrganizationAppProjectTagUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
