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

func TestBetaBedrockMemoryStoreMemoryVersionGetWithOptionalParams(t *testing.T) {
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
	_, err := client.Beta.Bedrock.MemoryStores.MemoryVersions.Get(
		context.TODO(),
		"memver_011CZkZBJq5dWxk9fVLNcPht",
		anthropic.BetaBedrockMemoryStoreMemoryVersionGetParams{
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

func TestBetaBedrockMemoryStoreMemoryVersionListWithOptionalParams(t *testing.T) {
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
	_, err := client.Beta.Bedrock.MemoryStores.MemoryVersions.List(
		context.TODO(),
		"memstore_01Wf3kQ8tZxB2mVr7HcJ4aNd",
		anthropic.BetaBedrockMemoryStoreMemoryVersionListParams{
			CreatedAtGte:    anthropic.Time(time.Now()),
			CreatedAtLte:    anthropic.Time(time.Now()),
			CreatedByMe:     anthropic.Bool(true),
			Limit:           anthropic.Int(0),
			MemoryID:        anthropic.String("memory_id"),
			Operation:       anthropic.BetaManagedAgentsMemoryVersionOperationCreated,
			Page:            anthropic.String("page"),
			SessionID:       anthropic.String("session_id"),
			SessionThreadID: anthropic.String("session_thread_id"),
			ToolUseID:       anthropic.String("tool_use_id"),
			View:            anthropic.BetaManagedAgentsMemoryViewBasic,
			Betas:           []anthropic.AnthropicBeta{anthropic.AnthropicBetaComputerUse2024_10_22},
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

func TestBetaBedrockMemoryStoreMemoryVersionRedactWithOptionalParams(t *testing.T) {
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
	_, err := client.Beta.Bedrock.MemoryStores.MemoryVersions.Redact(
		context.TODO(),
		"memver_011CZkZBJq5dWxk9fVLNcPht",
		anthropic.BetaBedrockMemoryStoreMemoryVersionRedactParams{
			MemoryStoreID: "memstore_01Wf3kQ8tZxB2mVr7HcJ4aNd",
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
