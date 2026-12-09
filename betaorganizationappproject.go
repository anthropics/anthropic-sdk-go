package anthropic

import (
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// BetaOrganizationAppProjectService contains methods and other services that help
// with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaOrganizationAppProjectService] method instead.
type BetaOrganizationAppProjectService struct {
	Options []option.RequestOption
	Tags    BetaOrganizationAppProjectTagService
}

// NewBetaOrganizationAppProjectService generates a new service that applies the
// given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewBetaOrganizationAppProjectService(opts ...option.RequestOption) (r BetaOrganizationAppProjectService) {
	r = BetaOrganizationAppProjectService{}
	r.Options = opts
	r.Tags = NewBetaOrganizationAppProjectTagService(opts...)
	return
}
