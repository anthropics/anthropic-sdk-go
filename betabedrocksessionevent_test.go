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

func TestBetaBedrockSessionEventListWithOptionalParams(t *testing.T) {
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
	_, err := client.Beta.Bedrock.Sessions.Events.List(
		context.TODO(),
		"sesn_011CZkZAtmR3yMPDzynEDxu7",
		anthropic.BetaBedrockSessionEventListParams{
			CreatedAtGt:  anthropic.Time(time.Now()),
			CreatedAtGte: anthropic.Time(time.Now()),
			CreatedAtLt:  anthropic.Time(time.Now()),
			CreatedAtLte: anthropic.Time(time.Now()),
			Limit:        anthropic.Int(0),
			Order:        anthropic.BetaBedrockSessionEventListParamsOrderAsc,
			Page:         anthropic.String("page"),
			Types:        []anthropic.BetaManagedAgentsBedrockSessionEventType{anthropic.BetaManagedAgentsBedrockSessionEventTypeUserMessage},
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

func TestBetaBedrockSessionEventSendWithOptionalParams(t *testing.T) {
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
	_, err := client.Beta.Bedrock.Sessions.Events.Send(
		context.TODO(),
		"sesn_011CZkZAtmR3yMPDzynEDxu7",
		anthropic.BetaBedrockSessionEventSendParams{
			Events: []anthropic.BetaManagedAgentsBedrockEventParamsUnion{{
				OfUserMessage: &anthropic.BetaManagedAgentsBedrockUserMessageEventParams{
					Content: []anthropic.BetaManagedAgentsBedrockUserContentBlockUnionParam{{
						OfText: &anthropic.BetaManagedAgentsTextBlockParam{
							Text: "Summarize claim 2291.",
						},
					}},
				},
			}},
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
