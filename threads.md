# Message Threads

A message thread (beta) keeps the conversation on the server, so each request sends only the new messages instead of the whole history. `client.Beta.Messages.NewThread(...)` takes what `New` takes and sends nothing until the first turn.

```go
thread := client.Beta.Messages.NewThread(anthropic.BetaMessageThreadCreateParams{
	Model:     anthropic.ModelClaudeSonnet5_6,
	MaxTokens: 1024,
	System:    []anthropic.BetaTextBlockParam{{Text: "You are a concise assistant."}},
})

first, err := thread.Send(ctx, anthropic.BetaMessageThreadSendParams{
	Messages: []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock("What is a goroutine?"))},
})
second, err := thread.Send(ctx, anthropic.BetaMessageThreadSendParams{
	Messages: []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock("And in one sentence?"))},
})
```

`thread.NewToolRunner(tools)` runs the [tool loop](./tools.md) over this thread.

With the `resumption-2026-10-08` beta and `Resumption` enabled, a `Send` with no messages resumes a turn that stopped early. To continue a runner from `thread.NewToolRunner` that stopped there, create a new one. With [`betaresumption.WithResumes` or `ResumeIf`](./examples/auto-resume) on the client, the thread does that itself. Middleware runs again on each resume, so the API rejects most body edits that differ per request, such as a timestamp in `System`.

Slices, maps and pointers you pass aren't copied and edits to them can reach later requests, including automatic resumes, so give each user their own thread and values. `Fork` and `NewToolRunner` share the thread's `MCPServers` slice.

If you use a tool runner or might resume by hand, set credentials and MCP servers on the thread when you create it, not per call. A resume reuses the params of the call that stopped, credentials included, for that request only. Pass per-call values again after any failed call or broken stream, or when you pass a token or disable resumption.

Replace each param separately: pass it to the call that resumes, or give it a different value in `thread.Params` or a runner's `Params`. Assigning the value they already hold, even the zero value, does not replace it, and neither does `option.WithHeader`. A resume does not reuse `FallbackCreditToken` or request options, so pass an option such as `option.WithAPIKey` again. A resume must keep most request fields the same, including its model, user profile, workspace and which MCP servers it uses.

A tool runner that resumes a turn also runs the turn's earlier tool calls, which are not in the message it returns, even ones an earlier runner stopped at with `break`. To choose which calls run, finish the turn with `Send` instead, then answer its calls in `thread.Messages()` yourself.

If `Send` or `SendStreaming` fails and `thread.Messages()` is longer than before the call, the thread kept your message. Call `Send` with no messages to try again, because sending the message again would repeat it. Otherwise, make the same call again.

After an automatic resume fails or you leave its stream, trying again starts the call over, so output is billed again and tools can run again. The thread keeps that call's container, and its `System` and `Tools` if it created the thread. If the call started that container, clear `thread.Params.Container` before you try again, or set it to just its `Skills` if it has any. Pass the call's other params and request options again. If you set a token on the thread, set it again to repeat a `Send` that had messages, and clear it if you replace the history.

See [examples/message-threads](./examples/message-threads).
