// Example of a client that resumes turns that stop early, so that each call returns the
// whole turn.
package main

import (
	"context"
	"fmt"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/lib/betaresumption"
)

func main() {
	client := anthropic.NewClient(
		betaresumption.WithResumes(5),
		betaresumption.ResumeIf(func(resume betaresumption.Context) bool {
			fmt.Printf("\n--- stopped with %s ---\n", resume.Message.StopReason)
			return resume.Message.Usage.OutputTokens < 200_000
		}),
	)

	stream := client.Beta.Messages.NewStreaming(context.Background(), anthropic.BetaMessageNewParams{
		Model:     anthropic.ModelClaudeSonnet5_5,
		MaxTokens: 64000,
		Messages: []anthropic.BetaMessageParam{
			anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock("Write a novel about a lighthouse keeper.")),
		},
	})
	defer stream.Close()

	var message anthropic.BetaMessage
	for stream.Next() {
		event := stream.Current()
		if err := message.Accumulate(event); err != nil {
			panic(err)
		}
		if event.Delta.Type == "text_delta" {
			fmt.Print(event.Delta.Text)
		}
	}

	if err := stream.Err(); err != nil {
		panic(err)
	}
	fmt.Printf("\nDone with %s after %d output tokens.\n", message.StopReason, message.Usage.OutputTokens)
}
