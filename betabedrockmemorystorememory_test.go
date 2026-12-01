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

func TestBetaBedrockMemoryStoreMemoryNewWithOptionalParams(t *testing.T) {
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
		option.WithQuery("bedrock", "true"),
	)
	_, err := client.Beta.Bedrock.MemoryStores.Memories.New(
		context.TODO(),
		"memstore_01Wf3kQ8tZxB2mVr7HcJ4aNd",
		anthropic.BetaBedrockMemoryStoreMemoryNewParams{
			Content: anthropic.String("content"),
			Path:    "/P",
			View:    anthropic.BetaManagedAgentsMemoryViewBasic,
			Betas:   []anthropic.AnthropicBeta{anthropic.AnthropicBetaComputerUse2024_10_22},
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

func TestBetaBedrockMemoryStoreMemoryGetWithOptionalParams(t *testing.T) {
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
		option.WithQuery("bedrock", "true"),
	)
	_, err := client.Beta.Bedrock.MemoryStores.Memories.Get(
		context.TODO(),
		"mem_011CZkZ9X2dpNyB6YbtxvB6e",
		anthropic.BetaBedrockMemoryStoreMemoryGetParams{
			MemoryStoreID: "memstore_01Wf3kQ8tZxB2mVr7HcJ4aNd",
			View:          anthropic.BetaManagedAgentsMemoryViewBasic,
			Betas:         []anthropic.AnthropicBeta{anthropic.AnthropicBetaComputerUse2024_10_22},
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

func TestBetaBedrockMemoryStoreMemoryUpdateWithOptionalParams(t *testing.T) {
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
		option.WithQuery("bedrock", "true"),
	)
	_, err := client.Beta.Bedrock.MemoryStores.Memories.Update(
		context.TODO(),
		"mem_011CZkZ9X2dpNyB6YbtxvB6e",
		anthropic.BetaBedrockMemoryStoreMemoryUpdateParams{
			MemoryStoreID: "memstore_01Wf3kQ8tZxB2mVr7HcJ4aNd",
			View:          anthropic.BetaManagedAgentsMemoryViewBasic,
			Content:       anthropic.String("content"),
			Path:          anthropic.String("/P"),
			Precondition: anthropic.BetaManagedAgentsPreconditionParam{
				ContentSha256: anthropic.String("210b9798eb53baa4e69d31c1071cf03d212b8ad0ca30cf321e0ea82e120aac26"),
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

func TestBetaBedrockMemoryStoreMemoryListWithOptionalParams(t *testing.T) {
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
		option.WithQuery("bedrock", "true"),
	)
	_, err := client.Beta.Bedrock.MemoryStores.Memories.List(
		context.TODO(),
		"memstore_01Wf3kQ8tZxB2mVr7HcJ4aNd",
		anthropic.BetaBedrockMemoryStoreMemoryListParams{
			Depth:      anthropic.Int(0),
			Limit:      anthropic.Int(0),
			Page:       anthropic.String("page"),
			PathPrefix: anthropic.String("path_prefix"),
			View:       anthropic.BetaManagedAgentsMemoryViewBasic,
			Betas:      []anthropic.AnthropicBeta{anthropic.AnthropicBetaComputerUse2024_10_22},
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

func TestBetaBedrockMemoryStoreMemoryDeleteWithOptionalParams(t *testing.T) {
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
		option.WithQuery("bedrock", "true"),
	)
	_, err := client.Beta.Bedrock.MemoryStores.Memories.Delete(
		context.TODO(),
		"mem_011CZkZ9X2dpNyB6YbtxvB6e",
		anthropic.BetaBedrockMemoryStoreMemoryDeleteParams{
			MemoryStoreID:         "memstore_01Wf3kQ8tZxB2mVr7HcJ4aNd",
			ExpectedContentSha256: anthropic.String("expected_content_sha256"),
			Betas:                 []anthropic.AnthropicBeta{anthropic.AnthropicBetaComputerUse2024_10_22},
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
