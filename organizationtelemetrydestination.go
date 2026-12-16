package anthropic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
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

// OrganizationTelemetryDestinationService contains methods and other services that
// help with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewOrganizationTelemetryDestinationService] method instead.
type OrganizationTelemetryDestinationService struct {
	Options    []option.RequestOption
	Workspaces OrganizationTelemetryDestinationWorkspaceService
}

// NewOrganizationTelemetryDestinationService generates a new service that applies
// the given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewOrganizationTelemetryDestinationService(opts ...option.RequestOption) (r OrganizationTelemetryDestinationService) {
	r = OrganizationTelemetryDestinationService{}
	r.Options = opts
	r.Workspaces = NewOrganizationTelemetryDestinationWorkspaceService(opts...)
	return
}

// Register an OpenTelemetry destination for the organization.
//
// The destination starts in state `enabled`. An organization can have at most 10
// destinations, including disabled ones.
//
// See the
// [OpenTelemetry export guide](https://platform.claude.com/docs/en/manage-claude/opentelemetry/api#add-a-destination)
// to learn more about adding a destination.
func (r *OrganizationTelemetryDestinationService) New(ctx context.Context, body OrganizationTelemetryDestinationNewParams, opts ...option.RequestOption) (res *TelemetryDestination, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/organizations/telemetry_destinations"
	opts = append(opts, requestconfig.WithConservativeRetries())
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.telemetry_destinations.create", "/v1/organizations/telemetry_destinations"), requestconfig.WithSpanCreatedID("anthropic.organization.telemetry_destination.id", &res, func(created *TelemetryDestination) string { return created.ID }))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Read a destination's configuration, state, and most recent delivery results.
//
// See the
// [OpenTelemetry export guide](https://platform.claude.com/docs/en/manage-claude/opentelemetry/api#delivery-and-health)
// to learn how the API delivers spans and when it disables a destination.
func (r *OrganizationTelemetryDestinationService) Get(ctx context.Context, destinationID string, opts ...option.RequestOption) (res *TelemetryDestination, err error) {
	opts = slices.Concat(r.Options, opts)
	if destinationID == "" {
		err = errors.New("missing required destination_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/telemetry_destinations/%s", requestconfig.EscapePathSegment(destinationID))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.telemetry_destinations.retrieve", "/v1/organizations/telemetry_destinations/{destination_id}"), requestconfig.WithSpanAttribute("anthropic.organization.telemetry_destination.id", destinationID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Change a telemetry destination's settings, its state, or which workspaces it
// covers.
//
// Send at least one field. Omitted fields keep their stored values, except the
// registered headers, which a change of the endpoint's hostname or port removes.
// Only `display_name`, `traces`, `traces.endpoint_url`, `traces.content_mode`,
// `traces.max_content_bytes`, and individual `headers` values accept `null`.
//
// If another request changes the destination while the update runs, the API
// returns a 409 `conflict_error`. Read the destination again, then retry the
// update.
//
// See the
// [OpenTelemetry export guide](https://platform.claude.com/docs/en/manage-claude/opentelemetry/api#delivery-and-health)
// to learn more about changing a destination.
func (r *OrganizationTelemetryDestinationService) Update(ctx context.Context, destinationID string, body OrganizationTelemetryDestinationUpdateParams, opts ...option.RequestOption) (res *TelemetryDestination, err error) {
	opts = slices.Concat(r.Options, opts)
	if destinationID == "" {
		err = errors.New("missing required destination_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/telemetry_destinations/%s", requestconfig.EscapePathSegment(destinationID))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.telemetry_destinations.update", "/v1/organizations/telemetry_destinations/{destination_id}"), requestconfig.WithSpanAttribute("anthropic.organization.telemetry_destination.id", destinationID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// List the organization's destinations, newest first, optionally only those that
// cover given workspaces.
//
// See the
// [OpenTelemetry export guide](https://platform.claude.com/docs/en/manage-claude/opentelemetry/api)
// to learn more about destinations.
func (r *OrganizationTelemetryDestinationService) List(ctx context.Context, query OrganizationTelemetryDestinationListParams, opts ...option.RequestOption) (res *pagination.PageCursor[TelemetryDestination], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/organizations/telemetry_destinations"
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.telemetry_destinations.list", "/v1/organizations/telemetry_destinations", "limit", "page", "workspace_ids"))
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

// List the organization's destinations, newest first, optionally only those that
// cover given workspaces.
//
// See the
// [OpenTelemetry export guide](https://platform.claude.com/docs/en/manage-claude/opentelemetry/api)
// to learn more about destinations.
func (r *OrganizationTelemetryDestinationService) ListAutoPaging(ctx context.Context, query OrganizationTelemetryDestinationListParams, opts ...option.RequestOption) *pagination.PageCursorAutoPager[TelemetryDestination] {
	return pagination.NewPageCursorAutoPager(r.List(ctx, query, opts...))
}

// Delete a destination and its workspace list.
//
// The API stops sending spans to the destination. The spans of the workspaces it
// covered still go to the other destinations that cover them. A deleted
// destination can't be read, listed, or restored.
//
// See the
// [OpenTelemetry export guide](https://platform.claude.com/docs/en/manage-claude/opentelemetry/api#delivery-and-health)
// to learn more about managing a destination.
func (r *OrganizationTelemetryDestinationService) Delete(ctx context.Context, destinationID string, opts ...option.RequestOption) (res *DeletedTelemetryDestination, err error) {
	opts = slices.Concat(r.Options, opts)
	if destinationID == "" {
		err = errors.New("missing required destination_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/telemetry_destinations/%s", requestconfig.EscapePathSegment(destinationID))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.telemetry_destinations.delete", "/v1/organizations/telemetry_destinations/{destination_id}"), requestconfig.WithSpanAttribute("anthropic.organization.telemetry_destination.id", destinationID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Send one test span, named `anthropic.test`, to the destination with its
// registered headers, once and without retries, and report the destination's
// answer. The response is 200 whether or not the destination answered with a 2xx
// status: its `result` has the type `success`, or the type `failure` and the
// reason in `error`. The destination's configuration, `state` and
// `delivery_health` do not change. A disabled destination can be tested too. Wait
// 10 seconds between tests of one destination; a request that comes sooner may be
// answered with status 429.
func (r *OrganizationTelemetryDestinationService) Test(ctx context.Context, destinationID string, opts ...option.RequestOption) (res *TelemetryDestinationTestResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if destinationID == "" {
		err = errors.New("missing required destination_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/telemetry_destinations/%s/test", requestconfig.EscapePathSegment(destinationID))
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.telemetry_destinations.test", "/v1/organizations/telemetry_destinations/{destination_id}/test"), requestconfig.WithSpanAttribute("anthropic.organization.telemetry_destination.id", destinationID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Confirmation that a destination was deleted.
type DeletedTelemetryDestination struct {
	// ID of the deleted destination (`tdst_...`).
	TelemetryDestinationID string                               `json:"telemetry_destination_id" api:"required"`
	Type                   constant.TelemetryDestinationDeleted `json:"type" default:"telemetry_destination_deleted"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		TelemetryDestinationID respjson.Field
		Type                   respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DeletedTelemetryDestination) RawJSON() string { return r.JSON.raw }
func (r *DeletedTelemetryDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An OpenTelemetry destination: an OTLP/HTTP endpoint, the request headers sent
// with every delivery to it, what the exported spans contain, and which workspaces
// it covers. A destination belongs to an organization. A workspace's spans go to
// every enabled destination that covers it.
type TelemetryDestination struct {
	// The unique ID of the destination (`tdst_...`).
	ID string `json:"id" api:"required"`
	// Time the destination was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The most recent delivery results for this destination.
	DeliveryHealth TelemetryDestinationDeliveryHealth `json:"delivery_health" api:"required"`
	// Human-readable name for the destination. Null when none was set.
	DisplayName string `json:"display_name" api:"required"`
	// The base URL of the destination's OTLP/HTTP endpoint, exactly as registered.
	//
	// The API appends the per-signal path, such as `/v1/traces`, on delivery, unless
	// `traces.endpoint_url` is set.
	EndpointURL string `json:"endpoint_url" api:"required"`
	// Names of the registered request headers. Header values are write-only and are
	// never returned.
	HeaderNames []string `json:"header_names" api:"required"`
	// Whether the destination receives deliveries.
	State TelemetryDestinationStateUnion `json:"state" api:"required"`
	// The destination's settings for the traces it receives.
	Traces TelemetryDestinationTraces    `json:"traces" api:"required"`
	Type   constant.TelemetryDestination `json:"type" default:"telemetry_destination"`
	// Time of the last change to the destination's configuration or state. Changes to
	// `delivery_health` don't change it.
	//
	// An update that sets a header value always changes it, even when the value is the
	// same as before. Adding or removing a single workspace on the destination's list
	// doesn't change it. An update that changes the list does.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// Which of the organization's workspaces the destination covers.
	Workspaces TelemetryDestinationWorkspacesUnion `json:"workspaces" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		CreatedAt      respjson.Field
		DeliveryHealth respjson.Field
		DisplayName    respjson.Field
		EndpointURL    respjson.Field
		HeaderNames    respjson.Field
		State          respjson.Field
		Traces         respjson.Field
		Type           respjson.Field
		UpdatedAt      respjson.Field
		Workspaces     respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TelemetryDestination) RawJSON() string { return r.JSON.raw }
func (r *TelemetryDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// What the spans that the API exports to a telemetry destination contain.
//
// See the
// [OpenTelemetry export guide](https://platform.claude.com/docs/en/manage-claude/opentelemetry#choose-a-content-mode)
// to learn what the spans contain in each content mode.
type TelemetryDestinationContentMode string

const (
	// The spans contain identifiers, timing, status, token counts, and similar
	// metadata. They don't contain prompt text, completion text, or tool inputs and
	// outputs.
	TelemetryDestinationContentModeMetadataOnly TelemetryDestinationContentMode = "metadata_only"
	// The spans contain the same metadata as `metadata_only`, plus message and tool
	// content.
	//
	// An organization with a data-handling restriction, such as under HIPAA, can't
	// choose this mode. The API exports only metadata for such an organization, even
	// to a destination that already has `content`.
	TelemetryDestinationContentModeContent TelemetryDestinationContentMode = "content"
)

// The most recent delivery results that the API records for a telemetry
// destination.
//
// Changes to the destination's configuration or state don't reset these fields.
// Changes to these fields don't change `updated_at`. The values can lag behind the
// latest deliveries.
//
// See the
// [OpenTelemetry export guide](https://platform.claude.com/docs/en/manage-claude/opentelemetry/api#delivery-and-health)
// to learn how the API delivers spans and when it disables a destination.
type TelemetryDestinationDeliveryHealth struct {
	// The most recent results of the deliveries of spans to this destination.
	Traces TelemetryDestinationSignalDeliveryHealth `json:"traces" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Traces      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TelemetryDestinationDeliveryHealth) RawJSON() string { return r.JSON.raw }
func (r *TelemetryDestinationDeliveryHealth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Why the destination is disabled: `caller` when a caller disabled it, or the
// reason the API disabled it automatically (`sustained_failure`,
// `invalid_address`, or `redirect`). Every automatic disable is reversible with an
// update that sets `state` to `enabled`. An update that sets `disabled` on a
// destination that is already disabled keeps its reason.
//
// TelemetryDestinationDisabledReasonUnion contains all possible properties and
// values from [TelemetryDestinationDisabledReasonCaller],
// [TelemetryDestinationDisabledReasonSustainedFailure],
// [TelemetryDestinationDisabledReasonInvalidAddress],
// [TelemetryDestinationDisabledReasonRedirect].
//
// Use the [TelemetryDestinationDisabledReasonUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type TelemetryDestinationDisabledReasonUnion struct {
	// Any of "caller", "sustained_failure", "invalid_address", "redirect".
	Type string `json:"type"`
	JSON struct {
		Type respjson.Field
		raw  string
	} `json:"-"`
}

// anyTelemetryDestinationDisabledReason is implemented by each variant of
// [TelemetryDestinationDisabledReasonUnion] to add type safety for the return type
// of [TelemetryDestinationDisabledReasonUnion.AsAny]
type anyTelemetryDestinationDisabledReason interface {
	implTelemetryDestinationDisabledReasonUnion()
}

func (TelemetryDestinationDisabledReasonCaller) implTelemetryDestinationDisabledReasonUnion() {}
func (TelemetryDestinationDisabledReasonSustainedFailure) implTelemetryDestinationDisabledReasonUnion() {
}
func (TelemetryDestinationDisabledReasonInvalidAddress) implTelemetryDestinationDisabledReasonUnion() {
}
func (TelemetryDestinationDisabledReasonRedirect) implTelemetryDestinationDisabledReasonUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := TelemetryDestinationDisabledReasonUnion.AsAny().(type) {
//	case anthropic.TelemetryDestinationDisabledReasonCaller:
//	case anthropic.TelemetryDestinationDisabledReasonSustainedFailure:
//	case anthropic.TelemetryDestinationDisabledReasonInvalidAddress:
//	case anthropic.TelemetryDestinationDisabledReasonRedirect:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u TelemetryDestinationDisabledReasonUnion) AsAny() anyTelemetryDestinationDisabledReason {
	switch u.Type {
	case "caller":
		return u.AsCaller()
	case "sustained_failure":
		return u.AsSustainedFailure()
	case "invalid_address":
		return u.AsInvalidAddress()
	case "redirect":
		return u.AsRedirect()
	}
	return nil
}

func (u TelemetryDestinationDisabledReasonUnion) AsCaller() (v TelemetryDestinationDisabledReasonCaller) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TelemetryDestinationDisabledReasonUnion) AsSustainedFailure() (v TelemetryDestinationDisabledReasonSustainedFailure) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TelemetryDestinationDisabledReasonUnion) AsInvalidAddress() (v TelemetryDestinationDisabledReasonInvalidAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TelemetryDestinationDisabledReasonUnion) AsRedirect() (v TelemetryDestinationDisabledReasonRedirect) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TelemetryDestinationDisabledReasonUnion) RawJSON() string { return u.JSON.raw }

func (r *TelemetryDestinationDisabledReasonUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A caller disabled the destination with an update that set `state` to `disabled`.
type TelemetryDestinationDisabledReasonCaller struct {
	Type constant.Caller `json:"type" default:"caller"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TelemetryDestinationDisabledReasonCaller) RawJSON() string { return r.JSON.raw }
func (r *TelemetryDestinationDisabledReasonCaller) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The API disabled the destination because deliveries to it failed for longer than
// the same threshold as for `sustained_failure`, and the most recent failed
// delivery failed with an invalid address: the DNS answer says that the endpoint's
// hostname doesn't exist or doesn't have an address, or the address that the API
// would connect to isn't publicly routable or is reserved, for example a loopback,
// link-local, private-network, or cloud-metadata address. The API doesn't connect
// to such an address, and retries the delivery a bounded number of times as it
// does after a timeout. A timeout or a server failure of the DNS lookup is a
// temporary DNS failure instead, not an invalid address.
type TelemetryDestinationDisabledReasonInvalidAddress struct {
	Type constant.InvalidAddress `json:"type" default:"invalid_address"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TelemetryDestinationDisabledReasonInvalidAddress) RawJSON() string { return r.JSON.raw }
func (r *TelemetryDestinationDisabledReasonInvalidAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The API disabled the destination because the endpoint answered a delivery with a
// 3xx status. Redirects are never followed, and one such answer disables the
// destination at once.
type TelemetryDestinationDisabledReasonRedirect struct {
	Type constant.Redirect `json:"type" default:"redirect"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TelemetryDestinationDisabledReasonRedirect) RawJSON() string { return r.JSON.raw }
func (r *TelemetryDestinationDisabledReasonRedirect) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The API disabled the destination because deliveries to it failed, with no
// successful delivery in between, for longer than a threshold that Anthropic
// configures and that is not part of this contract. The reason is
// `invalid_address` instead when the most recent failed delivery failed with an
// invalid address.
type TelemetryDestinationDisabledReasonSustainedFailure struct {
	Type constant.SustainedFailure `json:"type" default:"sustained_failure"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TelemetryDestinationDisabledReasonSustainedFailure) RawJSON() string { return r.JSON.raw }
func (r *TelemetryDestinationDisabledReasonSustainedFailure) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The most recent delivery results that the API records for one signal of a
// telemetry destination.
//
// Changes to the destination's configuration or state don't reset these fields.
// Changes to these fields don't change `updated_at`. The values can lag behind the
// latest deliveries.
//
// See the
// [OpenTelemetry export guide](https://platform.claude.com/docs/en/manage-claude/opentelemetry/api#delivery-and-health)
// to learn how the API delivers data and when it disables a destination.
type TelemetryDestinationSignalDeliveryHealth struct {
	// A message that describes the most recent failed delivery to the destination, or
	// `null` if no delivery has failed yet.
	//
	// Examples are `temporary DNS failure`, `TLS failure`, `timeout`,
	// `connection failure`, `invalid address`, `HTTP error (status 503)`, and
	// `redirect (status 301)`. The message is `invalid address` both for a hostname
	// that doesn't exist and for an address that isn't publicly routable. It never
	// contains the endpoint's response body, a header value, a network address, or TLS
	// details.
	//
	// `last_error` and `last_error_at` always change together. A later successful
	// delivery doesn't clear them. If `last_success_at` is later than `last_error_at`,
	// a delivery has succeeded since this failure.
	//
	// See the
	// [OpenTelemetry export guide](https://platform.claude.com/docs/en/manage-claude/opentelemetry/api#delivery-errors)
	// to learn the likely cause of each error.
	LastError string `json:"last_error" api:"required"`
	// Time of the failure that `last_error` describes. Changes together with
	// `last_error`. Null until a delivery first fails.
	LastErrorAt time.Time `json:"last_error_at" api:"required" format:"date-time"`
	// Time of the most recent successful delivery to the destination, or `null` if no
	// delivery has succeeded yet.
	LastSuccessAt time.Time `json:"last_success_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		LastError     respjson.Field
		LastErrorAt   respjson.Field
		LastSuccessAt respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TelemetryDestinationSignalDeliveryHealth) RawJSON() string { return r.JSON.raw }
func (r *TelemetryDestinationSignalDeliveryHealth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether a telemetry destination receives deliveries.
//
// A caller can set either state. The API also disables an enabled destination on
// its own in some cases. The `reason` of the disabled state says whether a caller
// or the API disabled the destination and, when the API did, why.
//
// See the
// [OpenTelemetry export guide](https://platform.claude.com/docs/en/manage-claude/opentelemetry/api#delivery-and-health)
// to learn when the API disables a destination.
//
// TelemetryDestinationStateUnion contains all possible properties and values from
// [TelemetryDestinationStateEnabled], [TelemetryDestinationStateDisabled].
//
// Use the [TelemetryDestinationStateUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type TelemetryDestinationStateUnion struct {
	// Any of "enabled", "disabled".
	Type string `json:"type"`
	// This field is from variant [TelemetryDestinationStateDisabled].
	Reason TelemetryDestinationDisabledReasonUnion `json:"reason"`
	JSON   struct {
		Type   respjson.Field
		Reason respjson.Field
		raw    string
	} `json:"-"`
}

// anyTelemetryDestinationState is implemented by each variant of
// [TelemetryDestinationStateUnion] to add type safety for the return type of
// [TelemetryDestinationStateUnion.AsAny]
type anyTelemetryDestinationState interface {
	implTelemetryDestinationStateUnion()
}

func (TelemetryDestinationStateEnabled) implTelemetryDestinationStateUnion()  {}
func (TelemetryDestinationStateDisabled) implTelemetryDestinationStateUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := TelemetryDestinationStateUnion.AsAny().(type) {
//	case anthropic.TelemetryDestinationStateEnabled:
//	case anthropic.TelemetryDestinationStateDisabled:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u TelemetryDestinationStateUnion) AsAny() anyTelemetryDestinationState {
	switch u.Type {
	case "enabled":
		return u.AsEnabled()
	case "disabled":
		return u.AsDisabled()
	}
	return nil
}

func (u TelemetryDestinationStateUnion) AsEnabled() (v TelemetryDestinationStateEnabled) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TelemetryDestinationStateUnion) AsDisabled() (v TelemetryDestinationStateDisabled) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TelemetryDestinationStateUnion) RawJSON() string { return u.JSON.raw }

func (r *TelemetryDestinationStateUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The API doesn't deliver anything to the telemetry destination.
//
// Spans produced while it is disabled aren't delivered later.
type TelemetryDestinationStateDisabled struct {
	// Whether a caller or the API disabled the destination and, when the API did, why.
	// Read-only.
	Reason TelemetryDestinationDisabledReasonUnion `json:"reason" api:"required"`
	Type   constant.Disabled                       `json:"type" default:"disabled"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Reason      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TelemetryDestinationStateDisabled) RawJSON() string { return r.JSON.raw }
func (r *TelemetryDestinationStateDisabled) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func NewTelemetryDestinationStateDisabledParams() TelemetryDestinationStateDisabledParams {
	return TelemetryDestinationStateDisabledParams{
		Type: "disabled",
	}
}

// Stop deliveries to the telemetry destination.
//
// Spans produced while it is disabled aren't delivered later. A destination that
// is already disabled keeps its `reason`.
//
// This struct has a constant value, construct it with
// [NewTelemetryDestinationStateDisabledParams].
type TelemetryDestinationStateDisabledParams struct {
	Type constant.Disabled `json:"type" default:"disabled"`
	paramObj
}

func (r TelemetryDestinationStateDisabledParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *TelemetryDestinationStateDisabledParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The telemetry destination receives the spans of the workspaces that it covers.
type TelemetryDestinationStateEnabled struct {
	Type constant.Enabled `json:"type" default:"enabled"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TelemetryDestinationStateEnabled) RawJSON() string { return r.JSON.raw }
func (r *TelemetryDestinationStateEnabled) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func NewTelemetryDestinationStateEnabledParams() TelemetryDestinationStateEnabledParams {
	return TelemetryDestinationStateEnabledParams{
		Type: "enabled",
	}
}

// Start deliveries to the telemetry destination again.
//
// This doesn't reset `delivery_health`.
//
// This struct has a constant value, construct it with
// [NewTelemetryDestinationStateEnabledParams].
type TelemetryDestinationStateEnabledParams struct {
	Type constant.Enabled `json:"type" default:"enabled"`
	paramObj
}

func (r TelemetryDestinationStateEnabledParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *TelemetryDestinationStateEnabledParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The state to set on a telemetry destination, by `type` alone.
//
// A caller can't set the `reason` of a disabled state. Only the API sets it.
//
// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TelemetryDestinationStateParamsUnion struct {
	OfEnabled  *TelemetryDestinationStateEnabledParams  `json:",omitzero,inline" variant:"enabled"`
	OfDisabled *TelemetryDestinationStateDisabledParams `json:",omitzero,inline" variant:"disabled"`
	paramUnion `discriminator:"type"`
}

func (u TelemetryDestinationStateParamsUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfEnabled, u.OfDisabled)
}
func (u *TelemetryDestinationStateParamsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *TelemetryDestinationStateParamsUnion) asAny() any {
	if !param.IsOmitted(u.OfEnabled) {
		return u.OfEnabled
	} else if !param.IsOmitted(u.OfDisabled) {
		return u.OfDisabled
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u TelemetryDestinationStateParamsUnion) GetType() *string {
	if vt := u.OfEnabled; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfDisabled; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// The test span was not delivered.
type TelemetryDestinationTestFailure struct {
	// A message that describes why the test span was not delivered, including the HTTP
	// status code when the destination returned one. Examples:
	// `HTTP error (status 403)`, `timeout`, `TLS failure`. It has the same form as the
	// destination's `delivery_health.last_error` and never contains the destination's
	// response body, any header value, a network address, or TLS details.
	Error string           `json:"error" api:"required"`
	Type  constant.Failure `json:"type" default:"failure"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Error       respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TelemetryDestinationTestFailure) RawJSON() string { return r.JSON.raw }
func (r *TelemetryDestinationTestFailure) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The result of one test span sent to a destination.
type TelemetryDestinationTestResponse struct {
	// How the test went: `success` when the destination answered with a 2xx status,
	// else `failure` with the reason.
	Result TelemetryDestinationTestResultUnion `json:"result" api:"required"`
	Type   constant.TelemetryDestinationTest   `json:"type" default:"telemetry_destination_test"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Result      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TelemetryDestinationTestResponse) RawJSON() string { return r.JSON.raw }
func (r *TelemetryDestinationTestResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The outcome of a test: `success`, or `failure` with the reason.
//
// TelemetryDestinationTestResultUnion contains all possible properties and values
// from [TelemetryDestinationTestSuccess], [TelemetryDestinationTestFailure].
//
// Use the [TelemetryDestinationTestResultUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type TelemetryDestinationTestResultUnion struct {
	// Any of "success", "failure".
	Type string `json:"type"`
	// This field is from variant [TelemetryDestinationTestFailure].
	Error string `json:"error"`
	JSON  struct {
		Type  respjson.Field
		Error respjson.Field
		raw   string
	} `json:"-"`
}

// anyTelemetryDestinationTestResult is implemented by each variant of
// [TelemetryDestinationTestResultUnion] to add type safety for the return type of
// [TelemetryDestinationTestResultUnion.AsAny]
type anyTelemetryDestinationTestResult interface {
	implTelemetryDestinationTestResultUnion()
}

func (TelemetryDestinationTestSuccess) implTelemetryDestinationTestResultUnion() {}
func (TelemetryDestinationTestFailure) implTelemetryDestinationTestResultUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := TelemetryDestinationTestResultUnion.AsAny().(type) {
//	case anthropic.TelemetryDestinationTestSuccess:
//	case anthropic.TelemetryDestinationTestFailure:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u TelemetryDestinationTestResultUnion) AsAny() anyTelemetryDestinationTestResult {
	switch u.Type {
	case "success":
		return u.AsSuccess()
	case "failure":
		return u.AsFailure()
	}
	return nil
}

func (u TelemetryDestinationTestResultUnion) AsSuccess() (v TelemetryDestinationTestSuccess) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TelemetryDestinationTestResultUnion) AsFailure() (v TelemetryDestinationTestFailure) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TelemetryDestinationTestResultUnion) RawJSON() string { return u.JSON.raw }

func (r *TelemetryDestinationTestResultUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The destination answered the test span with a 2xx status.
type TelemetryDestinationTestSuccess struct {
	Type constant.Success `json:"type" default:"success"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TelemetryDestinationTestSuccess) RawJSON() string { return r.JSON.raw }
func (r *TelemetryDestinationTestSuccess) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A telemetry destination's settings for the traces it receives.
type TelemetryDestinationTraces struct {
	// What the exported spans contain.
	//
	// Any of "metadata_only", "content".
	ContentMode TelemetryDestinationContentMode `json:"content_mode" api:"required"`
	// Whether the destination receives traces. A destination whose `enabled` is false
	// keeps its other settings.
	Enabled bool `json:"enabled" api:"required"`
	// The full URL that the API posts traces to, exactly as registered, or `null` if
	// the destination doesn't have one.
	//
	// When it is `null`, the API posts traces to the destination's `endpoint_url` with
	// `/v1/traces` appended.
	EndpointURL string `json:"endpoint_url" api:"required"`
	// The most bytes of content that one exported span can contain, or `null` if only
	// the API's maximum applies.
	//
	// Content means model prompts and responses, and tool inputs and outputs. The API
	// shortens longer content to this size before it delivers the span. A destination
	// whose `content_mode` is `metadata_only` keeps this value. It applies once
	// `content_mode` is `content`.
	MaxContentBytes int64 `json:"max_content_bytes" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ContentMode     respjson.Field
		Enabled         respjson.Field
		EndpointURL     respjson.Field
		MaxContentBytes respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TelemetryDestinationTraces) RawJSON() string { return r.JSON.raw }
func (r *TelemetryDestinationTraces) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The settings for the traces that a telemetry destination receives, as a create
// or update request sets them. An omitted field takes its default on create and
// keeps its stored value on update.
type TelemetryDestinationTracesParams struct {
	// The full URL of your collector's traces endpoint, for a collector that takes
	// traces on a path other than `/v1/traces`. The API posts traces to it exactly as
	// given and appends nothing.
	//
	// The same rules as for the destination's `endpoint_url` apply, except that any
	// path is allowed. It must have the same scheme, host, and port as the
	// destination's `endpoint_url`. At most 2,048 characters.
	//
	// On create, `null` is the same as leaving it out. On update, `null` removes it.
	// The API then posts traces to the destination's `endpoint_url` with `/v1/traces`
	// appended. A change of this URL alone keeps the registered headers.
	EndpointURL param.Opt[string] `json:"endpoint_url,omitzero"`
	// The most bytes of content that one exported span can contain, from 1 up to the
	// API's maximum. `null` sets no bound, so only the API's maximum applies.
	//
	// On create, leaving it out is the same as `null`. The error for a value above the
	// maximum states the maximum.
	MaxContentBytes param.Opt[int64] `json:"max_content_bytes,omitzero"`
	// Whether the destination receives traces. Defaults to true on create. It cannot
	// be null.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	// What the exported spans contain. Defaults to `metadata_only` on create.
	//
	// On update, `null` sets `metadata_only`.
	//
	// Any of "metadata_only", "content".
	ContentMode TelemetryDestinationContentMode `json:"content_mode,omitzero"`
	paramObj
}

func (r TelemetryDestinationTracesParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *TelemetryDestinationTracesParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Which of the organization's workspaces a telemetry destination covers.
//
// Several destinations can cover the same workspace. Each of them receives the
// workspace's spans while it is enabled.
//
// The workspace list of an `include` or `exclude` destination isn't part of the
// destination object. List the destination's workspaces to read it. Add or remove
// one workspace at a time, or replace the whole list with an update. A list holds
// at most 1,000 workspaces.
//
// TelemetryDestinationWorkspacesUnion contains all possible properties and values
// from [TelemetryDestinationWorkspacesAll],
// [TelemetryDestinationWorkspacesInclude],
// [TelemetryDestinationWorkspacesExclude].
//
// Use the [TelemetryDestinationWorkspacesUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type TelemetryDestinationWorkspacesUnion struct {
	// Any of "all", "include", "exclude".
	Type string `json:"type"`
	JSON struct {
		Type respjson.Field
		raw  string
	} `json:"-"`
}

// anyTelemetryDestinationWorkspaces is implemented by each variant of
// [TelemetryDestinationWorkspacesUnion] to add type safety for the return type of
// [TelemetryDestinationWorkspacesUnion.AsAny]
type anyTelemetryDestinationWorkspaces interface {
	implTelemetryDestinationWorkspacesUnion()
}

func (TelemetryDestinationWorkspacesAll) implTelemetryDestinationWorkspacesUnion()     {}
func (TelemetryDestinationWorkspacesInclude) implTelemetryDestinationWorkspacesUnion() {}
func (TelemetryDestinationWorkspacesExclude) implTelemetryDestinationWorkspacesUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := TelemetryDestinationWorkspacesUnion.AsAny().(type) {
//	case anthropic.TelemetryDestinationWorkspacesAll:
//	case anthropic.TelemetryDestinationWorkspacesInclude:
//	case anthropic.TelemetryDestinationWorkspacesExclude:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u TelemetryDestinationWorkspacesUnion) AsAny() anyTelemetryDestinationWorkspaces {
	switch u.Type {
	case "all":
		return u.AsAll()
	case "include":
		return u.AsInclude()
	case "exclude":
		return u.AsExclude()
	}
	return nil
}

func (u TelemetryDestinationWorkspacesUnion) AsAll() (v TelemetryDestinationWorkspacesAll) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TelemetryDestinationWorkspacesUnion) AsInclude() (v TelemetryDestinationWorkspacesInclude) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TelemetryDestinationWorkspacesUnion) AsExclude() (v TelemetryDestinationWorkspacesExclude) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TelemetryDestinationWorkspacesUnion) RawJSON() string { return u.JSON.raw }

func (r *TelemetryDestinationWorkspacesUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The destination covers every workspace of the organization, including the
// default workspace, archived workspaces, and workspaces created later. It doesn't
// have a list.
type TelemetryDestinationWorkspacesAll struct {
	Type constant.All `json:"type" default:"all"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TelemetryDestinationWorkspacesAll) RawJSON() string { return r.JSON.raw }
func (r *TelemetryDestinationWorkspacesAll) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func NewTelemetryDestinationWorkspacesAllParams() TelemetryDestinationWorkspacesAllParams {
	return TelemetryDestinationWorkspacesAllParams{
		Type: "all",
	}
}

// Cover every workspace of the organization. Doesn't take `workspace_ids`.
//
// An update that sets `all` empties the destination's workspace list.
//
// This struct has a constant value, construct it with
// [NewTelemetryDestinationWorkspacesAllParams].
type TelemetryDestinationWorkspacesAllParams struct {
	Type constant.All `json:"type" default:"all"`
	paramObj
}

func (r TelemetryDestinationWorkspacesAllParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *TelemetryDestinationWorkspacesAllParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The destination covers every workspace of the organization except the workspaces
// on its list. A workspace created later is covered until it is added to the list.
type TelemetryDestinationWorkspacesExclude struct {
	Type constant.Exclude `json:"type" default:"exclude"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TelemetryDestinationWorkspacesExclude) RawJSON() string { return r.JSON.raw }
func (r *TelemetryDestinationWorkspacesExclude) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cover every workspace of the organization except the workspaces on the list.
//
// The property Type is required.
type TelemetryDestinationWorkspacesExcludeParams struct {
	// The IDs of the workspaces on the destination's list (`wrkspc_...`). At most 100
	// per request.
	//
	// On create, these workspaces become the destination's list. If you leave
	// `workspace_ids` out, the list starts empty. If the API refuses one of the IDs,
	// it doesn't create the destination.
	//
	// On update, `workspace_ids` replaces the whole list. A workspace that stays on
	// the list keeps its entry and its `created_at`. An empty array empties the list.
	// If you leave `workspace_ids` out and the type stays the same, the list doesn't
	// change. If you leave it out and the type changes, the new list starts empty.
	// After a change to `include` without `workspace_ids`, the destination doesn't
	// cover any workspace until one is added. After a change to `exclude` without
	// `workspace_ids`, it covers every workspace.
	//
	// An ID sent more than once is added once. An archived workspace can't be added to
	// a list. An update can keep an archived workspace that is already on the list.
	WorkspaceIDs []string `json:"workspace_ids,omitzero"`
	// This field can be elided, and will marshal its zero value as "exclude".
	Type constant.Exclude `json:"type" default:"exclude"`
	paramObj
}

func (r TelemetryDestinationWorkspacesExcludeParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *TelemetryDestinationWorkspacesExcludeParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The destination covers the workspaces on its list, and no others.
type TelemetryDestinationWorkspacesInclude struct {
	Type constant.Include `json:"type" default:"include"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TelemetryDestinationWorkspacesInclude) RawJSON() string { return r.JSON.raw }
func (r *TelemetryDestinationWorkspacesInclude) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cover only the workspaces on the list.
//
// The property Type is required.
type TelemetryDestinationWorkspacesIncludeParams struct {
	// The IDs of the workspaces on the destination's list (`wrkspc_...`). At most 100
	// per request.
	//
	// On create, these workspaces become the destination's list. If you leave
	// `workspace_ids` out, the list starts empty. If the API refuses one of the IDs,
	// it doesn't create the destination.
	//
	// On update, `workspace_ids` replaces the whole list. A workspace that stays on
	// the list keeps its entry and its `created_at`. An empty array empties the list.
	// If you leave `workspace_ids` out and the type stays the same, the list doesn't
	// change. If you leave it out and the type changes, the new list starts empty.
	// After a change to `include` without `workspace_ids`, the destination doesn't
	// cover any workspace until one is added. After a change to `exclude` without
	// `workspace_ids`, it covers every workspace.
	//
	// An ID sent more than once is added once. An archived workspace can't be added to
	// a list. An update can keep an archived workspace that is already on the list.
	WorkspaceIDs []string `json:"workspace_ids,omitzero"`
	// This field can be elided, and will marshal its zero value as "include".
	Type constant.Include `json:"type" default:"include"`
	paramObj
}

func (r TelemetryDestinationWorkspacesIncludeParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *TelemetryDestinationWorkspacesIncludeParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Which of the organization's workspaces a telemetry destination covers, as a
// create or update request sets it.
//
// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TelemetryDestinationWorkspacesParamsUnion struct {
	OfAll      *TelemetryDestinationWorkspacesAllParams     `json:",omitzero,inline" variant:"all"`
	OfInclude  *TelemetryDestinationWorkspacesIncludeParams `json:",omitzero,inline" variant:"include"`
	OfExclude  *TelemetryDestinationWorkspacesExcludeParams `json:",omitzero,inline" variant:"exclude"`
	paramUnion `discriminator:"type"`
}

func (u TelemetryDestinationWorkspacesParamsUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfAll, u.OfInclude, u.OfExclude)
}
func (u *TelemetryDestinationWorkspacesParamsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *TelemetryDestinationWorkspacesParamsUnion) asAny() any {
	if !param.IsOmitted(u.OfAll) {
		return u.OfAll
	} else if !param.IsOmitted(u.OfInclude) {
		return u.OfInclude
	} else if !param.IsOmitted(u.OfExclude) {
		return u.OfExclude
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u TelemetryDestinationWorkspacesParamsUnion) GetType() *string {
	if vt := u.OfAll; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfInclude; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfExclude; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's WorkspaceIDs property, if present.
func (u TelemetryDestinationWorkspacesParamsUnion) GetWorkspaceIDs() []string {
	if vt := u.OfInclude; vt != nil {
		return vt.WorkspaceIDs
	} else if vt := u.OfExclude; vt != nil {
		return vt.WorkspaceIDs
	}
	return nil
}

type OrganizationTelemetryDestinationNewParams struct {
	// The base URL of your collector's OTLP/HTTP endpoint, for example
	// `https://gateway.example.com`.
	//
	// The URL must use `https` and a hostname, not an IP address. The port, if given,
	// must be 443. The URL must not contain a query string, a fragment, or a username
	// and password. At most 2,048 characters.
	//
	// A path prefix, such as `/otlp`, is allowed. Don't include the per-signal path
	// (`/v1/traces`), because the API appends it on delivery. If your collector takes
	// traces on another path, also set `traces.endpoint_url`.
	EndpointURL string `json:"endpoint_url" api:"required"`
	// Which of the organization's workspaces the destination covers.
	Workspaces TelemetryDestinationWorkspacesParamsUnion `json:"workspaces,omitzero" api:"required"`
	// Human-readable name for the destination. Optional. 1 to 255 characters.
	DisplayName param.Opt[string] `json:"display_name,omitzero"`
	// Request headers that the API sends with every delivery, typically your
	// collector's authentication header (for example `authorization`).
	//
	// The API never returns the values. Reads show only `header_names`.
	//
	// At most 20 headers. Names are at most 128 characters. Two names can't differ
	// only in case. Values are printable ASCII, at most 4,096 characters, and can't
	// begin or end with a space. Names and values together are at most 16,384 bytes.
	//
	// Reserved names are rejected, for example `host`, `cookie`, `user-agent`, and
	// names that start with `content-`, `proxy-`, `x-forwarded-`, or `anthropic-`. For
	// this check, `_` in a name counts as `-`.
	Headers map[string]string `json:"headers,omitzero"`
	// The settings for the traces that the destination receives. If you leave it out,
	// every setting takes its default.
	Traces TelemetryDestinationTracesParams `json:"traces,omitzero"`
	paramObj
}

func (r OrganizationTelemetryDestinationNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *OrganizationTelemetryDestinationNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OrganizationTelemetryDestinationUpdateParams struct {
	// New human-readable name, 1 to 255 characters. Null clears it.
	DisplayName param.Opt[string] `json:"display_name,omitzero"`
	// The new base URL of the destination's OTLP/HTTP endpoint. The same rules as on
	// create apply.
	//
	// A change of hostname or port first removes every registered header, so send the
	// headers for the new endpoint in the same request. When the destination has a
	// `traces.endpoint_url`, such a change must also set `traces.endpoint_url` to a
	// URL with the new hostname and port, or to `null`. A change of the path alone
	// keeps the headers.
	EndpointURL param.Opt[string] `json:"endpoint_url,omitzero"`
	// Headers to set or remove. The API merges them into the destination's headers by
	// name.
	//
	// Names compare case-insensitively. A string value sets or replaces that header. A
	// `null` value removes it. Headers that you omit don't change. The field itself
	// can't be `null`.
	//
	// A request that sets a header value must also include `endpoint_url`. The current
	// URL is accepted.
	//
	// The resulting set must stay within the same limits as on create. When the
	// request sets a value, each stored value that it doesn't set counts as 4,096
	// bytes toward the 16,384-byte limit, because you can't read its real length. So
	// to change one header of a destination that has four or more other headers, send
	// the values of the others again in the same request.
	Headers map[string]string `json:"headers,omitzero"`
	// Whether the destination receives deliveries after the update. The field can't be
	// `null`.
	State TelemetryDestinationStateParamsUnion `json:"state,omitzero"`
	// The traces settings to change. Omitted settings keep their stored values.
	//
	// `null` sets every traces setting to its create default.
	Traces TelemetryDestinationTracesParams `json:"traces,omitzero"`
	// The new workspace scope, in the same form as on create. The field can't be
	// `null`.
	//
	// The API refuses an update that changes the type or sends `workspace_ids` while
	// the destination's list has more than 750 workspaces.
	Workspaces TelemetryDestinationWorkspacesParamsUnion `json:"workspaces,omitzero"`
	paramObj
}

func (r OrganizationTelemetryDestinationUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *OrganizationTelemetryDestinationUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OrganizationTelemetryDestinationListParams struct {
	// Number of destinations to return per page, between 1 and 1,000. Defaults to 20.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Opaque cursor from a previous response's `next_page`. Leave it out to get the
	// first page.
	Page param.Opt[string] `query:"page,omitzero" json:"-"`
	// Return only the destinations that cover at least one of these workspaces
	// (`wrkspc_...`).
	//
	// Send at most 100 IDs, as `workspace_ids[]`. A destination covers a workspace
	// when its `workspaces.type` is `all`, when its `include` list has the workspace,
	// or when its `exclude` list doesn't have it. Destinations in either state can
	// match. An ID that isn't the ID of one of the organization's workspaces doesn't
	// match any destination, not even one whose type is `all`.
	WorkspaceIDs []string `query:"workspace_ids,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [OrganizationTelemetryDestinationListParams]'s query
// parameters as `url.Values`.
func (r OrganizationTelemetryDestinationListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
