package anthropic

import (
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// OrganizationAcademyService contains methods and other services that help with
// interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewOrganizationAcademyService] method instead.
type OrganizationAcademyService struct {
	Options     []option.RequestOption
	Enrollments OrganizationAcademyEnrollmentService
}

// NewOrganizationAcademyService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewOrganizationAcademyService(opts ...option.RequestOption) (r OrganizationAcademyService) {
	r = OrganizationAcademyService{}
	r.Options = opts
	r.Enrollments = NewOrganizationAcademyEnrollmentService(opts...)
	return
}
