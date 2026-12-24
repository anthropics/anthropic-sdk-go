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

func TestBetaOrganizationClaudeTagBundleCredentialNewWithOptionalParams(t *testing.T) {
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
		option.WithQuery("beta", "true"),
	)
	_, err := client.Beta.Organization.ClaudeTag.Bundles.Credentials.New(
		context.TODO(),
		"capp_011CZkZjLP1cWxj5EtMmdgbq",
		anthropic.BetaOrganizationClaudeTagBundleCredentialNewParams{
			AllowedHosts: []string{"api.example.com"},
			Auth: anthropic.BetaClaudeTagBundleCredentialAuthParamUnion{
				OfBearer: &anthropic.BetaClaudeTagBundleCredentialBearerAuthParam{
					Headers: []anthropic.BetaClaudeTagBundleCredentialHeaderParam{{
						Name:  "Authorization",
						Value: "Bearer YOUR_TOKEN",
					}},
				},
			},
			DisplayName:  "Internal billing API",
			PathPrefixes: []string{"string"},
			Betas:        []anthropic.AnthropicBeta{anthropic.AnthropicBetaComputerUse2024_10_22},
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

func TestBetaOrganizationClaudeTagBundleCredentialGetWithOptionalParams(t *testing.T) {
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
		option.WithQuery("beta", "true"),
	)
	_, err := client.Beta.Organization.ClaudeTag.Bundles.Credentials.Get(
		context.TODO(),
		"apc_01SvpyRQK3nN6eH9uhRA7n1q",
		anthropic.BetaOrganizationClaudeTagBundleCredentialGetParams{
			BundleID: "capp_011CZkZjLP1cWxj5EtMmdgbq",
			Betas:    []anthropic.AnthropicBeta{anthropic.AnthropicBetaComputerUse2024_10_22},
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

func TestBetaOrganizationClaudeTagBundleCredentialUpdateWithOptionalParams(t *testing.T) {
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
		option.WithQuery("beta", "true"),
	)
	_, err := client.Beta.Organization.ClaudeTag.Bundles.Credentials.Update(
		context.TODO(),
		"apc_01SvpyRQK3nN6eH9uhRA7n1q",
		anthropic.BetaOrganizationClaudeTagBundleCredentialUpdateParams{
			BundleID:     "capp_011CZkZjLP1cWxj5EtMmdgbq",
			AllowedHosts: []string{"string"},
			Auth: anthropic.BetaClaudeTagBundleCredentialAuthUpdateUnionParam{
				OfBearer: &anthropic.BetaClaudeTagBundleCredentialBearerAuthParam{
					Headers: []anthropic.BetaClaudeTagBundleCredentialHeaderParam{{
						Name:  "name",
						Value: "value",
					}},
				},
			},
			DisplayName:  anthropic.String("Internal billing API"),
			PathPrefixes: []string{"string"},
			Betas:        []anthropic.AnthropicBeta{anthropic.AnthropicBetaComputerUse2024_10_22},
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

func TestBetaOrganizationClaudeTagBundleCredentialListWithOptionalParams(t *testing.T) {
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
		option.WithQuery("beta", "true"),
	)
	_, err := client.Beta.Organization.ClaudeTag.Bundles.Credentials.List(
		context.TODO(),
		"capp_011CZkZjLP1cWxj5EtMmdgbq",
		anthropic.BetaOrganizationClaudeTagBundleCredentialListParams{
			Limit: anthropic.Int(0),
			Page:  anthropic.String("page"),
			Betas: []anthropic.AnthropicBeta{anthropic.AnthropicBetaComputerUse2024_10_22},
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

func TestBetaOrganizationClaudeTagBundleCredentialDeleteWithOptionalParams(t *testing.T) {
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
		option.WithQuery("beta", "true"),
	)
	_, err := client.Beta.Organization.ClaudeTag.Bundles.Credentials.Delete(
		context.TODO(),
		"apc_01SvpyRQK3nN6eH9uhRA7n1q",
		anthropic.BetaOrganizationClaudeTagBundleCredentialDeleteParams{
			BundleID: "capp_011CZkZjLP1cWxj5EtMmdgbq",
			Betas:    []anthropic.AnthropicBeta{anthropic.AnthropicBetaComputerUse2024_10_22},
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
