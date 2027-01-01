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

func TestBetaOrganizationClaudeTagBundleDomainNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Beta.Organization.ClaudeTag.Bundles.Domains.New(
		context.TODO(),
		"capp_011CZkZjLP1cWxj5EtMmdgbq",
		anthropic.BetaOrganizationClaudeTagBundleDomainNewParams{
			Action: anthropic.BetaClaudeTagBundleDomainActionUnionParam{
				OfAllow: &anthropic.BetaClaudeTagBundleDomainAllowParam{},
			},
			Match: anthropic.BetaClaudeTagBundleDomainMatchParam{
				Hosts:        []string{"example.com"},
				Methods:      []anthropic.BetaClaudeTagBundleDomainMethod{anthropic.BetaClaudeTagBundleDomainMethodGet},
				PathPatterns: []string{"string"},
				Ports:        []int64{0},
			},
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

func TestBetaOrganizationClaudeTagBundleDomainGetWithOptionalParams(t *testing.T) {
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
	_, err := client.Beta.Organization.ClaudeTag.Bundles.Domains.Get(
		context.TODO(),
		"apr_01SvpyRQK3nN6eH9uhRA7n1q",
		anthropic.BetaOrganizationClaudeTagBundleDomainGetParams{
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

func TestBetaOrganizationClaudeTagBundleDomainUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.Beta.Organization.ClaudeTag.Bundles.Domains.Update(
		context.TODO(),
		"apr_01SvpyRQK3nN6eH9uhRA7n1q",
		anthropic.BetaOrganizationClaudeTagBundleDomainUpdateParams{
			BundleID: "capp_011CZkZjLP1cWxj5EtMmdgbq",
			Action: anthropic.BetaClaudeTagBundleDomainActionUnionParam{
				OfAllow: &anthropic.BetaClaudeTagBundleDomainAllowParam{},
			},
			Match: anthropic.BetaClaudeTagBundleDomainMatchUpdateParam{
				Hosts:        []string{"example.com", "*.example.com"},
				Methods:      []anthropic.BetaClaudeTagBundleDomainMethod{anthropic.BetaClaudeTagBundleDomainMethodGet},
				PathPatterns: []string{"string"},
				Ports:        []int64{0},
			},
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

func TestBetaOrganizationClaudeTagBundleDomainListWithOptionalParams(t *testing.T) {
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
	_, err := client.Beta.Organization.ClaudeTag.Bundles.Domains.List(
		context.TODO(),
		"capp_011CZkZjLP1cWxj5EtMmdgbq",
		anthropic.BetaOrganizationClaudeTagBundleDomainListParams{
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

func TestBetaOrganizationClaudeTagBundleDomainDeleteWithOptionalParams(t *testing.T) {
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
	_, err := client.Beta.Organization.ClaudeTag.Bundles.Domains.Delete(
		context.TODO(),
		"apr_01SvpyRQK3nN6eH9uhRA7n1q",
		anthropic.BetaOrganizationClaudeTagBundleDomainDeleteParams{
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
