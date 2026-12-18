package anthropic_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/testutil"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

func TestOrganizationAcademyEnrollmentListWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := anthropic.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("my-anthropic-api-key"),
	)
	_, err := client.Organization.Academy.Enrollments.List(context.TODO(), anthropic.OrganizationAcademyEnrollmentListParams{
		Limit:        anthropic.Int(1),
		Order:        anthropic.OrganizationAcademyEnrollmentListParamsOrderAsc,
		OrderBy:      anthropic.OrganizationAcademyEnrollmentListParamsOrderByCreatedAt,
		Page:         anthropic.String("x"),
		UpdatedAtGt:  anthropic.Time(time.Now()),
		UpdatedAtGte: anthropic.Time(time.Now()),
		UpdatedAtLt:  anthropic.Time(time.Now()),
		UpdatedAtLte: anthropic.Time(time.Now()),
	})
	if err != nil {
		var apierr *anthropic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
