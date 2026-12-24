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

func TestBetaBedrockSessionNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Beta.Bedrock.Sessions.New(context.TODO(), anthropic.BetaBedrockSessionNewParams{
		Agent: anthropic.BetaBedrockSessionNewParamsAgentUnion{
			OfString: anthropic.String("agent_011CZkYpogX7uDKUyvBTophP"),
		},
		EnvironmentID: "arn:aws:bedrock-agentcore:us-east-1:111122223333:runtime/example-sandbox-a1b2c3d4e5",
		Budget: anthropic.BetaManagedAgentsBudgetLimitParam{
			MaxListCost: anthropic.BetaMonetaryAmountParam{
				Amount:   "2500",
				Currency: anthropic.BetaCurrencyUSD,
			},
		},
		ExecutionIdentity: anthropic.BetaManagedAgentsBedrockExecutionIdentityParamsUnion{
			OfAWSRole: &anthropic.BetaManagedAgentsAWSRoleExecutionIdentityParams{
				RoleARN: "arn:aws:iam::111122223333:role/ExampleRole",
			},
		},
		InitialEvents: []anthropic.BetaManagedAgentsBedrockSessionInitialEventParamsUnion{{
			OfUserMessage: &anthropic.BetaManagedAgentsBedrockUserMessageEventParams{
				Content: []anthropic.BetaManagedAgentsBedrockUserContentBlockUnionParam{{
					OfText: &anthropic.BetaManagedAgentsTextBlockParam{
						Text: "Summarize claim 2291.",
					},
				}},
			},
		}},
		Metadata: map[string]string{
			"foo": "string",
		},
		Resources: []anthropic.BetaManagedAgentsBedrockSessionResourceParamsUnion{{
			OfS3Mount: &anthropic.BetaManagedAgentsS3MountResourceParams{
				MountAs:      anthropic.BetaManagedAgentsS3MountResourceParamsMountAsReadWrite,
				MountPath:    "/mnt/outputs",
				Region:       "us-east-1",
				S3URI:        "s3://acme-agents/outputs/{session_id}/",
				Description:  anthropic.String("The finished claim report"),
				Instructions: anthropic.String("Cite the file and page for every fact you take from these."),
				IsOutput:     anthropic.Bool(true),
			},
		}},
		RoleARN:          anthropic.String("arn:y:iam::i:role/y"),
		Title:            anthropic.String("Claim 2291"),
		WorkingDirectory: anthropic.String("/"),
		Betas:            []anthropic.AnthropicBeta{anthropic.AnthropicBetaComputerUse2024_10_22},
	})
	if err != nil {
		var apierr *anthropic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestBetaBedrockSessionGetWithOptionalParams(t *testing.T) {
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
	_, err := client.Beta.Bedrock.Sessions.Get(
		context.TODO(),
		"sesn_011CZkZAtmR3yMPDzynEDxu7",
		anthropic.BetaBedrockSessionGetParams{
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

func TestBetaBedrockSessionUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.Beta.Bedrock.Sessions.Update(
		context.TODO(),
		"sesn_011CZkZAtmR3yMPDzynEDxu7",
		anthropic.BetaBedrockSessionUpdateParams{
			Agent: anthropic.BetaManagedAgentsBedrockSessionAgentUpdateParam{
				MCPServers: []anthropic.BetaManagedAgentsGatewayMCPServerParamsUnion{{
					OfAWSAgentcoreGateway: &anthropic.BetaManagedAgentsAWSAgentCoreGatewayMCPServerParams{
						GatewayARN: "arn:aws:bedrock-agentcore:us-east-1:111122223333:gateway/example-gateway-a1b2c3d4e5",
						Name:       "example-mcp",
					},
				}},
				Tools: []anthropic.BetaManagedAgentsBedrockAgentToolParamsUnion{{
					OfAgentToolset20260401: &anthropic.BetaManagedAgentsAgentToolset20260401Params{
						Configs: []anthropic.BetaManagedAgentsAgentToolConfigParamsUnion{{
							OfBash: &anthropic.BetaManagedAgentsBashToolConfigParams{
								Enabled: anthropic.Bool(true),
								PermissionPolicy: anthropic.BetaManagedAgentsBashToolConfigParamsPermissionPolicyUnion{
									OfAlwaysAllow: &anthropic.BetaManagedAgentsAlwaysAllowPolicyParam{},
								},
								Type: anthropic.BetaManagedAgentsBashToolConfigParamsTypeBash,
							},
						}},
						DefaultConfig: anthropic.BetaManagedAgentsAgentToolsetDefaultConfigParams{
							Enabled: anthropic.Bool(true),
							PermissionPolicy: anthropic.BetaManagedAgentsAgentToolsetDefaultConfigParamsPermissionPolicyUnion{
								OfAlwaysAllow: &anthropic.BetaManagedAgentsAlwaysAllowPolicyParam{},
							},
						},
					},
				}},
			},
			Budget: anthropic.BetaManagedAgentsBudgetLimitParam{
				MaxListCost: anthropic.BetaMonetaryAmountParam{
					Amount:   "2500",
					Currency: anthropic.BetaCurrencyUSD,
				},
			},
			Metadata: map[string]string{
				"foo": "string",
			},
			Title: anthropic.String("Claim 2291"),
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

func TestBetaBedrockSessionListWithOptionalParams(t *testing.T) {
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
	_, err := client.Beta.Bedrock.Sessions.List(context.TODO(), anthropic.BetaBedrockSessionListParams{
		AgentID:         anthropic.String("agent_id"),
		AgentVersion:    anthropic.Int(0),
		CreatedAtGt:     anthropic.Time(time.Now()),
		CreatedAtGte:    anthropic.Time(time.Now()),
		CreatedAtLt:     anthropic.Time(time.Now()),
		CreatedAtLte:    anthropic.Time(time.Now()),
		CreatedByMe:     anthropic.Bool(true),
		IncludeArchived: anthropic.Bool(true),
		Limit:           anthropic.Int(0),
		MemoryStoreID:   anthropic.String("memory_store_id"),
		Order:           anthropic.BetaBedrockSessionListParamsOrderAsc,
		Page:            anthropic.String("page"),
		Statuses:        []string{"rescheduling"},
		Betas:           []anthropic.AnthropicBeta{anthropic.AnthropicBetaComputerUse2024_10_22},
	})
	if err != nil {
		var apierr *anthropic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestBetaBedrockSessionDeleteWithOptionalParams(t *testing.T) {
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
	_, err := client.Beta.Bedrock.Sessions.Delete(
		context.TODO(),
		"sesn_011CZkZAtmR3yMPDzynEDxu7",
		anthropic.BetaBedrockSessionDeleteParams{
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

func TestBetaBedrockSessionArchiveWithOptionalParams(t *testing.T) {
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
	_, err := client.Beta.Bedrock.Sessions.Archive(
		context.TODO(),
		"sesn_011CZkZAtmR3yMPDzynEDxu7",
		anthropic.BetaBedrockSessionArchiveParams{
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
