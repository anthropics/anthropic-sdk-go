package main

import (
	"context"
	"fmt"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/bedrock"
)

func main() {
	ctx := context.TODO()

	client := anthropic.NewClient(bedrock.WithLoadDefaultConfig(ctx))

	agent, err := client.Beta.Bedrock.Agents.New(ctx, anthropic.BetaBedrockAgentNewParams{
		Name:  "simple-example-agent",
		Model: anthropic.BetaManagedAgentsBedrockModelConfigParams{ID: "global.anthropic.claude-sonnet-5-5"},
		// Amazon Bedrock refuses a create-agent request that names no role.
		ExecutionIdentity: anthropic.BetaManagedAgentsBedrockExecutionIdentityParamsUnion{
			OfAWSRole: &anthropic.BetaManagedAgentsAWSRoleExecutionIdentityParams{
				RoleARN: "arn:aws:iam::111122223333:role/ExampleAgentRole",
			},
		},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("Created agent:", agent.ID, agent.ResourceARN)
}
