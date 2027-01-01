package anthropic_test

import (
	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/lib/betaresumption"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

func init() {
	*anthropic.AutoResumeForTest = betaresumption.WithResumes
	*anthropic.AutoResumeIfForTest = func(should func(anthropic.ResumeContextForTest) bool) option.RequestOption {
		return betaresumption.ResumeIf(func(c betaresumption.Context) bool {
			return should(anthropic.ResumeContextForTest(c))
		})
	}
}
