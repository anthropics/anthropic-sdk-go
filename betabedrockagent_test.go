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

func TestBetaBedrockAgentNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Beta.Bedrock.Agents.New(context.TODO(), anthropic.BetaBedrockAgentNewParams{
		ExecutionIdentity: anthropic.BetaManagedAgentsBedrockExecutionIdentityParamsUnion{
			OfAWSRole: &anthropic.BetaManagedAgentsAWSRoleExecutionIdentityParams{
				RoleARN: "arn:aws:iam::111122223333:role/ExampleAgentRole",
			},
		},
		Model: anthropic.BetaManagedAgentsBedrockModelConfigParams{
			ID: "us.anthropic.claude-sonnet-5-5",
			Effort: anthropic.BetaManagedAgentsBedrockModelConfigParamsEffortUnion{
				OfBetaManagedAgentsBedrockModelConfigEffortBetaManagedAgentsEffortLevel: anthropic.String("low"),
			},
		},
		Name:        "My First Agent",
		Description: anthropic.String("A general-purpose starter agent."),
		MCPServers: []anthropic.BetaManagedAgentsGatewayMCPServerParamsUnion{{
			OfAWSAgentcoreGateway: &anthropic.BetaManagedAgentsAWSAgentCoreGatewayMCPServerParams{
				GatewayARN: "arn:aws:bedrock-agentcore:us-east-1:111122223333:gateway/example-gateway-a1b2c3d4e5",
				Name:       "example-mcp",
			},
		}},
		Metadata: map[string]string{
			"foo": "bar",
		},
		Multiagent: anthropic.BetaManagedAgentsBedrockMultiagentParamsUnion{
			OfCoordinator: &anthropic.BetaManagedAgentsBedrockMultiagentCoordinatorParams{
				Agents: []anthropic.BetaManagedAgentsBedrockMultiagentRosterEntryParamsUnion{{
					OfString: anthropic.String("agent_011CZkYqphY8vELVzwCUpqiQ"),
				}, {
					OfBetaManagedAgentsMultiagentSelf: &anthropic.BetaManagedAgentsMultiagentSelfParams{},
				}},
			},
		},
		Skills: []anthropic.BetaManagedAgentsSandboxSkillParamsUnion{{
			OfSandboxPath: &anthropic.BetaManagedAgentsSandboxPathSkillParams{
				Path: "/workspace/skills",
			},
		}},
		System: anthropic.String("You are a general-purpose agent that can research, write code, run commands, and use connected tools to complete the user's task end to end."),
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
		Betas: []anthropic.AnthropicBeta{anthropic.AnthropicBetaComputerUse2024_10_22},
	})
	if err != nil {
		var apierr *anthropic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestBetaBedrockAgentGetWithOptionalParams(t *testing.T) {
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
	_, err := client.Beta.Bedrock.Agents.Get(
		context.TODO(),
		"agent_011CZkYpogX7uDKUyvBTophP",
		anthropic.BetaBedrockAgentGetParams{
			Version: anthropic.Int(0),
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

func TestBetaBedrockAgentUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.Beta.Bedrock.Agents.Update(
		context.TODO(),
		"agent_011CZkYpogX7uDKUyvBTophP",
		anthropic.BetaBedrockAgentUpdateParams{
			Description: anthropic.String("description"),
			MCPServers: []anthropic.BetaManagedAgentsGatewayMCPServerParamsUnion{{
				OfAWSAgentcoreGateway: &anthropic.BetaManagedAgentsAWSAgentCoreGatewayMCPServerParams{
					GatewayARN: "arn:aws:bedrock-agentcore:us-east-1:111122223333:gateway/example-gateway-a1b2c3d4e5",
					Name:       "example-mcp",
				},
			}},
			Metadata: map[string]string{
				"foo": "string",
			},
			Model: anthropic.BetaManagedAgentsBedrockModelConfigParams{
				ID: "us.anthropic.claude-sonnet-5-5",
				Effort: anthropic.BetaManagedAgentsBedrockModelConfigParamsEffortUnion{
					OfBetaManagedAgentsBedrockModelConfigEffortBetaManagedAgentsEffortLevel: anthropic.String("low"),
				},
			},
			Multiagent: anthropic.BetaManagedAgentsBedrockMultiagentParamsUnion{
				OfCoordinator: &anthropic.BetaManagedAgentsBedrockMultiagentCoordinatorParams{
					Agents: []anthropic.BetaManagedAgentsBedrockMultiagentRosterEntryParamsUnion{{
						OfString: anthropic.String("agent_011CZkYqphY8vELVzwCUpqiQ"),
					}, {
						OfBetaManagedAgentsMultiagentSelf: &anthropic.BetaManagedAgentsMultiagentSelfParams{},
					}},
				},
			},
			Name: anthropic.String("x"),
			Skills: []anthropic.BetaManagedAgentsSandboxSkillParamsUnion{{
				OfSandboxPath: &anthropic.BetaManagedAgentsSandboxPathSkillParams{
					Path: "/workspace/skills",
				},
			}},
			System: anthropic.String("You are a general-purpose agent that can research, write code, run commands, and use connected tools to complete the user's task end to end."),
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
			Version: anthropic.Int(1),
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

func TestBetaBedrockAgentListWithOptionalParams(t *testing.T) {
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
	_, err := client.Beta.Bedrock.Agents.List(context.TODO(), anthropic.BetaBedrockAgentListParams{
		CreatedAtGte:    anthropic.Time(time.Now()),
		CreatedAtLte:    anthropic.Time(time.Now()),
		IncludeArchived: anthropic.Bool(true),
		Limit:           anthropic.Int(0),
		Page:            anthropic.String("page"),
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

func TestBetaBedrockAgentArchiveWithOptionalParams(t *testing.T) {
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
	_, err := client.Beta.Bedrock.Agents.Archive(
		context.TODO(),
		"agent_011CZkYpogX7uDKUyvBTophP",
		anthropic.BetaBedrockAgentArchiveParams{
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
