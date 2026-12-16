package anthropic_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/testutil"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

func TestOrganizationTelemetryDestinationNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Organization.TelemetryDestinations.New(context.TODO(), anthropic.OrganizationTelemetryDestinationNewParams{
		EndpointURL: "https://gateway.example.com",
		Workspaces: anthropic.TelemetryDestinationWorkspacesParamsUnion{
			OfAll: &anthropic.TelemetryDestinationWorkspacesAllParams{},
		},
		DisplayName: anthropic.String("display_name"),
		Headers: map[string]string{
			"foo": "string",
		},
		Traces: anthropic.TelemetryDestinationTracesParams{
			ContentMode:     anthropic.TelemetryDestinationContentModeMetadataOnly,
			Enabled:         anthropic.Bool(true),
			EndpointURL:     anthropic.String("endpoint_url"),
			MaxContentBytes: anthropic.Int(0),
		},
	})
	if err != nil {
		var apierr *anthropic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestOrganizationTelemetryDestinationGet(t *testing.T) {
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
	_, err := client.Organization.TelemetryDestinations.Get(context.TODO(), "destination_id")
	if err != nil {
		var apierr *anthropic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestOrganizationTelemetryDestinationUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.Organization.TelemetryDestinations.Update(
		context.TODO(),
		"destination_id",
		anthropic.OrganizationTelemetryDestinationUpdateParams{
			DisplayName: anthropic.String("display_name"),
			EndpointURL: anthropic.String("endpoint_url"),
			Headers: map[string]string{
				"foo": "string",
			},
			State: anthropic.TelemetryDestinationStateParamsUnion{
				OfEnabled: &anthropic.TelemetryDestinationStateEnabledParams{},
			},
			Traces: anthropic.TelemetryDestinationTracesParams{
				ContentMode:     anthropic.TelemetryDestinationContentModeMetadataOnly,
				Enabled:         anthropic.Bool(true),
				EndpointURL:     anthropic.String("endpoint_url"),
				MaxContentBytes: anthropic.Int(0),
			},
			Workspaces: anthropic.TelemetryDestinationWorkspacesParamsUnion{
				OfAll: &anthropic.TelemetryDestinationWorkspacesAllParams{},
			},
		},
	)
	if err != nil {
		var apierr *anthropic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestOrganizationTelemetryDestinationListWithOptionalParams(t *testing.T) {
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
	_, err := client.Organization.TelemetryDestinations.List(context.TODO(), anthropic.OrganizationTelemetryDestinationListParams{
		Limit:        anthropic.Int(0),
		Page:         anthropic.String("page"),
		WorkspaceIDs: []string{"string"},
	})
	if err != nil {
		var apierr *anthropic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestOrganizationTelemetryDestinationDelete(t *testing.T) {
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
	_, err := client.Organization.TelemetryDestinations.Delete(context.TODO(), "destination_id")
	if err != nil {
		var apierr *anthropic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestOrganizationTelemetryDestinationTest(t *testing.T) {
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
	_, err := client.Organization.TelemetryDestinations.Test(context.TODO(), "destination_id")
	if err != nil {
		var apierr *anthropic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
