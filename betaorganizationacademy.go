package anthropic

import (
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// BetaOrganizationAcademyService contains methods and other services that help
// with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaOrganizationAcademyService] method instead.
type BetaOrganizationAcademyService struct {
	Options     []option.RequestOption
	Enrollments BetaOrganizationAcademyEnrollmentService
}

// NewBetaOrganizationAcademyService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewBetaOrganizationAcademyService(opts ...option.RequestOption) (r BetaOrganizationAcademyService) {
	r = BetaOrganizationAcademyService{}
	r.Options = opts
	r.Enrollments = NewBetaOrganizationAcademyEnrollmentService(opts...)
	return
}
