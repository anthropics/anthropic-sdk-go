package anthropic

import (
	"context"
	"net/http"
	"slices"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/pagination"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/respjson"
	"github.com/anthropics/anthropic-sdk-go/v2/shared/constant"
)

// OrganizationAcademyEnrollmentService contains methods and other services that
// help with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewOrganizationAcademyEnrollmentService] method instead.
type OrganizationAcademyEnrollmentService struct {
	Options []option.RequestOption
}

// NewOrganizationAcademyEnrollmentService generates a new service that applies the
// given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewOrganizationAcademyEnrollmentService(opts ...option.RequestOption) (r OrganizationAcademyEnrollmentService) {
	r = OrganizationAcademyEnrollmentService{}
	r.Options = opts
	return
}

// List the Academy Enrollments of the organization's members. Each one shows a
// member's progress in one Claude Academy course.
//
// The list includes only current members' enrollments that count toward the
// organization. An enrollment usually counts toward the organization that the
// member was signed in to when they enrolled. An enrollment can leave the list
// without notice, such as when a member leaves the organization or deletes their
// Claude Academy data.
//
// **Accepted credentials:** an Admin API key with the `read:academy` scope.
//
// This endpoint is available to Claude Enterprise organizations only. It is not
// available to Claude Platform (Claude Console) organizations, or to organizations
// with HIPAA readiness enabled.
func (r *OrganizationAcademyEnrollmentService) List(ctx context.Context, query OrganizationAcademyEnrollmentListParams, opts ...option.RequestOption) (res *pagination.PageCursor[AcademyEnrollment], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/organizations/academy/enrollments"
	opts = append(opts, requestconfig.WithSpan("anthropic.organization.academy.enrollments.list", "/v1/organizations/academy/enrollments", "limit", "order", "order_by", "page", "updated_at[gt]", "updated_at[gte]", "updated_at[lt]", "updated_at[lte]"))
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

// List the Academy Enrollments of the organization's members. Each one shows a
// member's progress in one Claude Academy course.
//
// The list includes only current members' enrollments that count toward the
// organization. An enrollment usually counts toward the organization that the
// member was signed in to when they enrolled. An enrollment can leave the list
// without notice, such as when a member leaves the organization or deletes their
// Claude Academy data.
//
// **Accepted credentials:** an Admin API key with the `read:academy` scope.
//
// This endpoint is available to Claude Enterprise organizations only. It is not
// available to Claude Platform (Claude Console) organizations, or to organizations
// with HIPAA readiness enabled.
func (r *OrganizationAcademyEnrollmentService) ListAutoPaging(ctx context.Context, query OrganizationAcademyEnrollmentListParams, opts ...option.RequestOption) *pagination.PageCursorAutoPager[AcademyEnrollment] {
	return pagination.NewPageCursorAutoPager(r.List(ctx, query, opts...))
}

// One member's record in one Claude Academy course.
type AcademyEnrollment struct {
	// Tagged ID of the enrollment (`acen_` prefix).
	ID string `json:"id" api:"required"`
	// The member whose enrollment this is. Check `type` before reading the other
	// fields, because other types can be added.
	Actor AcademyEnrollmentActorUnion `json:"actor" api:"required"`
	// RFC 3339 timestamp of when the member's badge for the course was issued; null
	// while the member has no badge.
	BadgeIssuedAt time.Time `json:"badge_issued_at" api:"required" format:"date-time"`
	// ID of the course (`acco_` prefix).
	CourseID string `json:"course_id" api:"required"`
	// The course's current title, in English; null when the course is no longer
	// offered to the organization.
	CourseTitle string `json:"course_title" api:"required"`
	// RFC 3339 timestamp of when the member first enrolled.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// How far the member got. Treat a `type` that you do not recognize as not
	// completed.
	Status AcademyEnrollmentStatusUnion `json:"status" api:"required"`
	Type   constant.AcademyEnrollment   `json:"type" default:"academy_enrollment"`
	// RFC 3339 timestamp of the latest of: when Claude Academy recorded the
	// enrollment, the last change to `status` or `badge_issued_at`, and when the
	// member moved the enrollment to this organization.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		Actor         respjson.Field
		BadgeIssuedAt respjson.Field
		CourseID      respjson.Field
		CourseTitle   respjson.Field
		CreatedAt     respjson.Field
		Status        respjson.Field
		Type          respjson.Field
		UpdatedAt     respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// AcademyEnrollmentActorUnion contains all possible properties and values from
// [AcademyEnrollmentUserActor].
//
// Use the [AcademyEnrollmentActorUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type AcademyEnrollmentActorUnion struct {
	// This field is from variant [AcademyEnrollmentUserActor].
	EmailAddress string `json:"email_address"`
	// Any of "user_actor".
	Type string `json:"type"`
	// This field is from variant [AcademyEnrollmentUserActor].
	UserID string `json:"user_id"`
	JSON   struct {
		EmailAddress respjson.Field
		Type         respjson.Field
		UserID       respjson.Field
		raw          string
	} `json:"-"`
}

// The member has completed the course.
type AcademyEnrollmentCompletedStatus struct {
	// RFC 3339 timestamp of when the member completed the course; null when the date
	// is not known.
	CompletedAt time.Time          `json:"completed_at" api:"required" format:"date-time"`
	Type        constant.Completed `json:"type" default:"completed"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CompletedAt respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The member has enrolled.
type AcademyEnrollmentEnrolledStatus struct {
	Type constant.Enrolled `json:"type" default:"enrolled"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The member has started a lesson.
type AcademyEnrollmentInProgressStatus struct {
	Type constant.InProgress `json:"type" default:"in_progress"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// AcademyEnrollmentStatusUnion contains all possible properties and values from
// [AcademyEnrollmentEnrolledStatus], [AcademyEnrollmentInProgressStatus],
// [AcademyEnrollmentCompletedStatus], [AcademyEnrollmentWithdrawnStatus].
//
// Use the [AcademyEnrollmentStatusUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type AcademyEnrollmentStatusUnion struct {
	// Any of "enrolled", "in_progress", "completed", "withdrawn".
	Type string `json:"type"`
	// This field is from variant [AcademyEnrollmentCompletedStatus].
	CompletedAt time.Time `json:"completed_at"`
	JSON        struct {
		Type        respjson.Field
		CompletedAt respjson.Field
		raw         string
	} `json:"-"`
}

// The member whose enrollment this is.
type AcademyEnrollmentUserActor struct {
	// The member's email address; null if they have no verified one.
	EmailAddress string             `json:"email_address" api:"required"`
	Type         constant.UserActor `json:"type" default:"user_actor"`
	// Tagged ID of the user (`user_` prefix).
	UserID string `json:"user_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EmailAddress respjson.Field
		Type         respjson.Field
		UserID       respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// The member has withdrawn from the course.
type AcademyEnrollmentWithdrawnStatus struct {
	Type constant.Withdrawn `json:"type" default:"withdrawn"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

type OrganizationAcademyEnrollmentListParams struct {
	// Optionally set to the `next_page` token from the previous response.
	Page param.Opt[string] `query:"page,omitzero" json:"-"`
	// Filter by `updated_at`, as an RFC 3339 timestamp. Set `order_by=updated_at` too.
	// You can combine [gte], [gt], [lte] and [lt]. [gte] and [gt] also return
	// enrollments updated slightly before the timestamp.
	UpdatedAtGt param.Opt[time.Time] `query:"updated_at[gt],omitzero" format:"date-time" json:"-"`
	// Filter by `updated_at`, as an RFC 3339 timestamp. Set `order_by=updated_at` too.
	// You can combine [gte], [gt], [lte] and [lt]. [gte] and [gt] also return
	// enrollments updated slightly before the timestamp.
	UpdatedAtGte param.Opt[time.Time] `query:"updated_at[gte],omitzero" format:"date-time" json:"-"`
	// Filter by `updated_at`, as an RFC 3339 timestamp. Set `order_by=updated_at` too.
	// You can combine [gte], [gt], [lte] and [lt]. [gte] and [gt] also return
	// enrollments updated slightly before the timestamp.
	UpdatedAtLt param.Opt[time.Time] `query:"updated_at[lt],omitzero" format:"date-time" json:"-"`
	// Filter by `updated_at`, as an RFC 3339 timestamp. Set `order_by=updated_at` too.
	// You can combine [gte], [gt], [lte] and [lt]. [gte] and [gt] also return
	// enrollments updated slightly before the timestamp.
	UpdatedAtLte param.Opt[time.Time] `query:"updated_at[lte],omitzero" format:"date-time" json:"-"`
	// Number of items to return per page.
	//
	// Defaults to `20`. Ranges from `1` to `1000`.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Sort direction. Defaults to `desc`, newest first.
	//
	// Any of "asc", "desc".
	Order OrganizationAcademyEnrollmentListParamsOrder `query:"order,omitzero" json:"-"`
	// Timestamp field to sort by. Defaults to `created_at`. Enrollments with the same
	// timestamp are sorted by `id`.
	//
	// Any of "created_at", "updated_at".
	OrderBy OrganizationAcademyEnrollmentListParamsOrderBy `query:"order_by,omitzero" json:"-"`
	paramObj
}

// Sort direction. Defaults to `desc`, newest first.
type OrganizationAcademyEnrollmentListParamsOrder string

const (
	OrganizationAcademyEnrollmentListParamsOrderAsc  OrganizationAcademyEnrollmentListParamsOrder = "asc"
	OrganizationAcademyEnrollmentListParamsOrderDesc OrganizationAcademyEnrollmentListParamsOrder = "desc"
)

// Timestamp field to sort by. Defaults to `created_at`. Enrollments with the same
// timestamp are sorted by `id`.
type OrganizationAcademyEnrollmentListParamsOrderBy string

const (
	OrganizationAcademyEnrollmentListParamsOrderByCreatedAt OrganizationAcademyEnrollmentListParamsOrderBy = "created_at"
	OrganizationAcademyEnrollmentListParamsOrderByUpdatedAt OrganizationAcademyEnrollmentListParamsOrderBy = "updated_at"
)
