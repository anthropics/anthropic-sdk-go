package anthropic

import (
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// BetaOrganizationAppService contains methods and other services that help with
// interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaOrganizationAppService] method instead.
type BetaOrganizationAppService struct {
	Options        []option.RequestOption
	ProjectTagKeys BetaOrganizationAppProjectTagKeyService
	Projects       BetaOrganizationAppProjectService
}

// NewBetaOrganizationAppService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewBetaOrganizationAppService(opts ...option.RequestOption) (r BetaOrganizationAppService) {
	r = BetaOrganizationAppService{}
	r.Options = opts
	r.ProjectTagKeys = NewBetaOrganizationAppProjectTagKeyService(opts...)
	r.Projects = NewBetaOrganizationAppProjectService(opts...)
	return
}
