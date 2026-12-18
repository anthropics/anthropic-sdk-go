package main

import (
	"context"
	"fmt"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

func main() {
	client := anthropic.NewClient()
	ctx := context.TODO()

	environment, err := client.Beta.Environments.New(ctx, anthropic.BetaEnvironmentNewParams{
		Name: "streaming-deltas-example",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("Created environment:", environment.ID)

	agent, err := client.Beta.Agents.New(ctx, anthropic.BetaAgentNewParams{
		Name: "streaming-deltas-example",
		Model: anthropic.BetaManagedAgentsModelConfigParams{
			ID: anthropic.BetaManagedAgentsModelClaudeSonnet5_5,
		},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("Created agent:", agent.ID)

	session, err := client.Beta.Sessions.New(ctx, anthropic.BetaSessionNewParams{
		EnvironmentID: environment.ID,
		Agent: anthropic.BetaSessionNewParamsAgentUnion{
			OfBetaManagedAgentsAgent: &anthropic.BetaManagedAgentsAgentParams{
				ID: agent.ID,
			},
		},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("Created session:", session.ID)

	stream := client.Beta.Sessions.Events.StreamEvents(ctx, session.ID, anthropic.BetaSessionEventStreamParams{
		EventDeltas: []anthropic.BetaManagedAgentsDeltaType{anthropic.BetaManagedAgentsDeltaTypeAgentMessage},
	})
	defer stream.Close()

	_, err = client.Beta.Sessions.Events.Send(ctx, session.ID, anthropic.BetaSessionEventSendParams{
		Events: []anthropic.BetaManagedAgentsEventParamsUnion{
			{
				OfUserMessage: &anthropic.BetaManagedAgentsUserMessageEventParams{
					Content: []anthropic.BetaManagedAgentsUserMessageEventParamsContentUnion{
						{
							OfText: &anthropic.BetaManagedAgentsTextBlockParam{
								Text: "Write a short haiku about the ocean.",
							},
						},
					},
				},
			},
		},
	})
	if err != nil {
		panic(err)
	}

	var previews anthropic.BetaManagedAgentsEventAccumulator

	fmt.Println("\nStreaming:")
	for stream.Next() {
		event := stream.Current()
		previews.Accumulate(event)

		switch event.Type {
		case "event_delta":
			fmt.Printf("\r%s", previews.AgentMessageText(event.EventID))

		case "agent.message":
			fmt.Println()
			fmt.Println("[final]", previews.AgentMessageText(event.ID))

		case "session.status_idle":
			// The session is no longer doing work (whatever the stop reason) and
			// the stream stays open, so stop reading.
			return

		case "session.error":
			fmt.Println("[error]", event.Error.Type, event.Error.Message)
		}
	}
	if stream.Err() != nil {
		panic(stream.Err())
	}
}
