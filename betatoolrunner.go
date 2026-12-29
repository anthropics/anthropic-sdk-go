package anthropic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"net/http"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/autoresume"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/stainlessheader"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/telemetry"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/tracing"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/tidwall/gjson"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"golang.org/x/sync/errgroup"
)

// BetaTool represents a tool that can be executed by the BetaToolRunner.
type BetaTool interface {
	// Name returns the tool's name
	Name() string
	// Description returns the tool's description
	Description() string
	// InputSchema returns the JSON schema for the tool's input
	InputSchema() BetaToolInputSchemaParam
	// Execute runs the tool with raw JSON input and returns one or more result blocks.
	Execute(ctx context.Context, input json.RawMessage) ([]BetaToolResultBlockParamContentUnion, error)
}

// BetaToolRunnerParams contains parameters for creating a BetaToolRunner or BetaToolRunnerStreaming.
type BetaToolRunnerParams struct {
	BetaMessageNewParams
	// MaxIterations limits the number of API calls. When set to 0 (the default),
	// there is no limit and the runner continues until the model stops using tools.
	// Compaction requests sent for CompactBeforeNextTurn are not counted.
	MaxIterations int
	// DisableThread sends the whole history with every request. By default the
	// runner sends its requests on a message thread, on which System and Tools
	// cannot change after the first request. It is read when the runner is created.
	DisableThread bool
}

// betaToolRunnerBase holds state and logic shared by BetaToolRunner and BetaToolRunnerStreaming.
type betaToolRunnerBase struct {
	messageService *BetaMessageService
	// thread sends the requests of a runner on a message thread. It is nil on a
	// runner without one.
	thread *BetaMessageThread
	// threadLen counts the thread's messages that Params.Messages accounts for, and
	// is 0 when the thread has stored them all. The caller appended what follows
	// them to the thread.
	threadLen int
	// Params contains the configuration for the tool runner.
	// This field is exported so users can modify parameters directly.
	// To change a field that is fixed on a message thread, such as System or
	// Tools, during a run, create the runner with DisableThread.
	Params         BetaToolRunnerParams
	toolMap        map[string]BetaTool
	iterationCount int
	lastMessage    *BetaMessage
	completed      bool
	opts           []option.RequestOption
	err            error

	// toolResultsAppended records whether lastMessage's tool results are already in
	// the history, so retrying a failed request does not run those tools again.
	toolResultsAppended bool

	autoResume          *autoresume.Call[BetaMessage, BetaRawMessageStreamEventUnion]
	contentBeforeResume []BetaContentBlockUnion
	containerJSON       string

	pendingCompaction *BetaCompactionConfigUnionParam
	// compacting is set from sending a compaction request until the next request
	// is built, or until that request fails. CompactBeforeNextTurn does nothing
	// meanwhile: there is nothing new to summarize.
	compacting         bool
	pendingToolChanges []BetaSystemMessageParamContentUnion

	// telemetry configures the OpenTelemetry spans of the current loop.
	telemetry tracing.Options
	loopSpan  *toolRunnerLoopSpan
}

// toolRunnerLoopSpan is the span of the current loop. It is the argument of the
// runner's cleanup, which runs on another goroutine, hence mu, and never runs if
// this type points back to the runner.
type toolRunnerLoopSpan struct {
	mu sync.Mutex
	// span is anthropic.messages.tool_runner, or nil when no loop is running.
	span trace.Span
	// off is whether the current loop found the spans off: its steps do not look again.
	off bool
}

// take returns the open span, or nil, and leaves the loop without one. mu is not held
// while the span ends: a span processor may block, and the cleanup would wait for mu.
func (s *toolRunnerLoopSpan) take() trace.Span {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.off = false
	span := s.span
	s.span = nil
	return span
}

// end ends the span of a loop that ended with err, or with no error. A canceled
// context is not a failure, so it leaves the status unset.
func (s *toolRunnerLoopSpan) end(err error) {
	span := s.take()
	if span == nil {
		return
	}
	tracing.Guard(func() {
		defer span.End()
		if err != nil {
			tracing.SetErrorStatus(span, err, "")
		} else {
			span.SetStatus(codes.Ok, "")
		}
	})
}

// stop ends the span of a loop that the application stopped. The status stays unset.
func (s *toolRunnerLoopSpan) stop() {
	if span := s.take(); span != nil {
		tracing.Guard(func() { span.End() })
	}
}

// stopDropped is the runner's cleanup. An open span ends on a goroutine of its own: a span
// processor may block, and other cleanups would wait for it.
func (s *toolRunnerLoopSpan) stopDropped() {
	if span := s.take(); span != nil {
		go tracing.Guard(func() { span.End() })
	}
}

func newBetaToolRunnerBase(messageService *BetaMessageService, tools []BetaTool, params BetaToolRunnerParams, opts []option.RequestOption) betaToolRunnerBase {
	toolMap := make(map[string]BetaTool)
	apiTools := append(make([]BetaToolUnionParam, 0, len(params.Tools)+len(tools)), params.Tools...)

	for _, tool := range tools {
		toolMap[tool.Name()] = tool
		if !slices.ContainsFunc(params.Tools, func(definition BetaToolUnionParam) bool {
			return definitionName(definition) == tool.Name()
		}) {
			apiTools = append(apiTools, betaToolDefinition(tool))
		}
	}

	// Add tools to the API params
	params.BetaMessageNewParams.Tools = apiTools
	params.Messages = cloneBetaMessageParams(params.Messages)

	opts = append([]option.RequestOption{stainlessheader.With(stainlessheader.BetaToolRunner)}, opts...)

	base := betaToolRunnerBase{
		messageService: messageService,
		Params:         params,
		toolMap:        toolMap,
		opts:           opts,
		loopSpan:       &toolRunnerLoopSpan{},
	}
	if !params.DisableThread && messageService.supportsMessageThreads(opts) {
		base.thread = messageService.NewThread(BetaMessageThreadCreateParams{
			UnsupportedRequestBehavior: BetaMessageThreadUnsupportedRequestBehaviorContinueUnthreaded,
		})
	}
	return base
}

// newBetaToolRunnerBaseOverThread returns the base of a runner that sends its
// requests on thread and starts from its request fields and history.
func newBetaToolRunnerBaseOverThread(thread *BetaMessageThread, tools []BetaTool, opts []option.RequestOption) betaToolRunnerBase {
	params := BetaToolRunnerParams{BetaMessageNewParams: thread.Params.toBetaMessageNewParams()}
	params.Messages = thread.Messages()
	params.Tools = slices.Clone(params.Tools)

	toolMap := make(map[string]BetaTool)
	for _, tool := range tools {
		toolMap[tool.Name()] = tool
		// A definition the thread was created with has to stay as it was sent.
		if !slices.ContainsFunc(params.Tools, func(definition BetaToolUnionParam) bool {
			return definitionName(definition) == tool.Name()
		}) {
			params.Tools = append(params.Tools, betaToolDefinition(tool))
		}
	}

	return betaToolRunnerBase{
		messageService: thread.service,
		thread:         thread,
		threadLen:      len(params.Messages),
		Params:         params,
		toolMap:        toolMap,
		opts:           append([]option.RequestOption{stainlessheader.With(stainlessheader.BetaToolRunner)}, opts...),
		loopSpan:       &toolRunnerLoopSpan{},
	}
}

// NewToolRunner creates a [BetaToolRunner] whose turns are turns of this thread,
// and sends no request. During the run, change request fields through the runner.
func (t *BetaMessageThread) NewToolRunner(tools []BetaTool, opts ...option.RequestOption) *BetaToolRunner {
	runner := &BetaToolRunner{betaToolRunnerBase: newBetaToolRunnerBaseOverThread(t, tools, opts)}
	runtime.AddCleanup(runner, (*toolRunnerLoopSpan).stopDropped, runner.loopSpan)
	return runner
}

// NewToolRunnerStreaming creates a [BetaToolRunnerStreaming] over this thread
// like [BetaMessageThread.NewToolRunner].
func (t *BetaMessageThread) NewToolRunnerStreaming(tools []BetaTool, opts ...option.RequestOption) *BetaToolRunnerStreaming {
	runner := &BetaToolRunnerStreaming{betaToolRunnerBase: newBetaToolRunnerBaseOverThread(t, tools, opts)}
	runtime.AddCleanup(runner, (*toolRunnerLoopSpan).stopDropped, runner.loopSpan)
	return runner
}

func betaToolDefinition(tool BetaTool) BetaToolUnionParam {
	return BetaToolUnionParam{
		OfTool: &BetaToolParam{
			Name:        tool.Name(),
			Description: String(tool.Description()),
			InputSchema: tool.InputSchema(),
		},
	}
}

// AddTools gives the model more tools without changing Params.Tools, which
// keeps the prompt cache. Each definition goes out with the next request. The
// runner runs the tool at once, in place of any earlier tool of the same name,
// even for a call in the message it last returned. Requests must include the
// [AnthropicBetaInlineTools2026_09_15] beta.
func (b *betaToolRunnerBase) AddTools(tools ...BetaTool) {
	for _, tool := range tools {
		b.toolMap[tool.Name()] = tool
		b.queueToolAddition(betaToolDefinition(tool))
	}
}

// AddToolParams is like AddTools for definitions the runner has nothing to
// execute, such as server tools. Each is sent as given, and a registered tool
// of the same name stops running at once; a call to a client tool added this
// way gets the unknown-tool error result.
func (b *betaToolRunnerBase) AddToolParams(tools ...BetaToolUnionParam) {
	for _, definition := range tools {
		// An mcp_toolset has no name and takes nothing over.
		if name := definitionName(definition); name != "" {
			delete(b.toolMap, name)
		}
		b.queueToolAddition(definition)
	}
}

func (b *betaToolRunnerBase) queueToolAddition(definition BetaToolUnionParam) {
	b.pendingToolChanges = append(b.pendingToolChanges, BetaSystemMessageParamContentUnion{OfToolAddition: &BetaRequestToolAdditionBlockParam{
		Tool: BetaRequestToolAdditionBlockToolUnionParam{OfToolDefinition: &BetaToolChangeToolDefinitionParam{Definition: definition}},
	}})
}

// RemoveTools takes tools away from the model without changing Params.Tools.
// The runner stops running them at once, even for a call in the message it
// last returned, and the model is told with the next request. A removed tool
// stays removed until it is passed to AddTools again.
func (b *betaToolRunnerBase) RemoveTools(tools ...BetaTool) {
	names := make([]string, len(tools))
	for i, tool := range tools {
		names[i] = tool.Name()
	}
	b.RemoveToolsByNames(names...)
}

// RemoveToolsByNames is like RemoveTools for a caller that has names rather
// than tools, as with a definition added through AddToolParams.
func (b *betaToolRunnerBase) RemoveToolsByNames(names ...string) {
	for _, name := range names {
		delete(b.toolMap, name)
		b.pendingToolChanges = append(b.pendingToolChanges, BetaSystemMessageParamContentUnion{OfToolRemoval: &BetaRequestToolRemovalBlockParam{
			Tool: BetaRequestToolRemovalBlockToolUnionParam{OfToolReference: &BetaToolChangeToolReferenceParam{Name: name}},
		}})
	}
}

// flushToolChanges sends the queued tool changes as one system message. The API
// refuses one directly after a paused turn, so they wait a request.
func (b *betaToolRunnerBase) flushToolChanges() {
	if len(b.pendingToolChanges) == 0 || (b.lastMessage != nil && b.lastMessage.StopReason == BetaStopReasonPauseTurn) {
		return
	}
	b.Params.Messages = append(b.Params.Messages, BetaMessageParam{OfSystem: &BetaSystemMessageParam{Content: b.pendingToolChanges}})
	b.pendingToolChanges = nil
}

// LastMessage returns the most recent assistant message, or nil if no messages have been received yet.
func (b *betaToolRunnerBase) LastMessage() *BetaMessage {
	return b.lastMessage
}

// AppendMessages adds messages to the conversation history.
// This is a convenience method equivalent to:
//
//	runner.Params.Messages = append(runner.Params.Messages, messages...)
func (b *betaToolRunnerBase) AppendMessages(messages ...BetaMessageParam) {
	b.Params.Messages = append(b.Params.Messages, cloneBetaMessageParams(messages)...)
}

// Messages returns a copy of the current conversation history.
// The returned slice can be safely modified without affecting the runner's state.
func (b *betaToolRunnerBase) Messages() []BetaMessageParam {
	return cloneBetaMessageParams(b.Params.Messages)
}

// CompactBeforeNextTurn compacts the conversation before the model's next turn.
// Once the current turn has finished, including any tool calls, the runner
// requests a summary, replaces the message history with the compaction response
// and returns that response like any other message. Calling this again before
// the compaction runs replaces the earlier call. compaction is the same config
// as [BetaMessageNewParams.Compaction]; its zero value means {"type": "summarize"}.
func (b *betaToolRunnerBase) CompactBeforeNextTurn(compaction BetaCompactionConfigUnionParam) {
	if b.compacting {
		return
	}
	if param.IsOmitted(compaction) {
		compaction.OfSummarize = &BetaSummarizeCompactionParam{}
	}
	b.pendingCompaction = &compaction
}

// IterationCount returns the number of API calls made so far, not counting
// compaction requests sent for CompactBeforeNextTurn.
// This is incremented each time a turn makes an API call.
func (b *betaToolRunnerBase) IterationCount() int {
	return b.iterationCount
}

// IsCompleted returns true if the conversation has finished, either because
// the model stopped using tools or the maximum iteration limit was reached.
func (b *betaToolRunnerBase) IsCompleted() bool {
	return b.completed
}

// Err returns the last error that occurred during iteration, if any.
// This is useful when using All() or AllStreaming() to check for errors
// after the iteration completes.
func (b *betaToolRunnerBase) Err() error {
	return b.err
}

// toolRunnerStep is what the runner does with a turn, decided by its stop reason.
type toolRunnerStep int

const (
	// stepRunTools answers the turn's client tool calls and continues, or stops
	// when there are none.
	stepRunTools toolRunnerStep = iota
	// stepResume sends the unfinished turn back unchanged, without executing
	// any tool calls it carries, so the server continues it.
	stepResume
	// stepStop ends the conversation with the turn as the final message,
	// without executing its tool calls.
	stepStop
)

// determineNextStepFromStopReason classifies every generated stop reason
// explicitly so a new one has to be placed in a bucket here; values unknown at
// runtime stop like end_turn rather than erroring.
func determineNextStepFromStopReason(reason BetaStopReason) toolRunnerStep {
	switch reason {
	case BetaStopReasonToolUse:
		return stepRunTools
	case BetaStopReasonPauseTurn:
		// A long-running server tool paused the turn; sending it back unchanged
		// resumes it.
		return stepResume
	case BetaStopReasonCompaction:
		// pause_after_compaction hands the turn back before the model answers;
		// sending it back unchanged continues it.
		return stepResume
	case BetaStopReasonRefusal:
		// A refusal-terminated turn is terminal: its tool calls belong to a dead
		// conversation — executing them fires side effects the caller never
		// confirmed and produces tool_results that cannot be coherently replayed.
		return stepStop
	case BetaStopReasonSchemaEnforcementFailed:
		return stepStop
	case BetaStopReasonMaxTokens, BetaStopReasonServerTimeout, BetaStopReasonModelContextWindowExceeded:
		// A cut-off turn left its last call's arguments incomplete.
		return stepStop
	case BetaStopReasonEndTurn, BetaStopReasonStopSequence:
		return stepStop
	default:
		// An unrecognized stop reason stops like end_turn.
		return stepStop
	}
}

// openTelemetryOptions returns the OpenTelemetry options of the requests that a
// tool runner sends with opts, for the runner's own spans.
func openTelemetryOptions(ctx context.Context, opts []option.RequestOption) tracing.Options {
	// The options apply to an empty JSON request as they do to the runner's requests.
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "", []byte("{}"), nil, opts...)
	if err != nil {
		off := false
		return tracing.Options{Traces: tracing.TracesOptions{Enabled: &off}}
	}
	return cfg.OpenTelemetry.Options
}

// startToolRunnerSpan starts the tool runner span of a loop, when no loop is
// running, and returns runnerCtx: ctx, the context that the application passed
// to the step, with the tool runner span. A loop whose first step found the
// spans off starts none: its later steps cost that check alone.
//
// A step derives runnerCtx once and passes it to everything that the runner
// does until it hands control back to the application: its bookkeeping, its
// requests, and its tools. So whatever other instrumentation runs in between is
// inside the tool runner span, whichever context the step was called with. The
// application's own context is never changed.
func (b *betaToolRunnerBase) startToolRunnerSpan(ctx context.Context) context.Context {
	b.loopSpan.mu.Lock()
	defer b.loopSpan.mu.Unlock()
	if b.completed || b.loopSpan.off {
		return ctx
	}
	if b.loopSpan.span == nil {
		b.telemetry = openTelemetryOptions(ctx, slices.Concat(b.messageService.Options, b.threadOptions(), b.opts))
		hasOutputFormat := !param.IsOmitted(b.Params.OutputConfig.Format) || !param.IsOmitted(b.Params.OutputFormat)
		b.loopSpan.span = telemetry.StartToolRunnerSpan(ctx, b.telemetry, string(b.Params.Model), hasOutputFormat)
		b.loopSpan.off = b.loopSpan.span == nil
	}
	if b.loopSpan.span == nil {
		return ctx
	}
	return trace.ContextWithSpan(ctx, b.loopSpan.span)
}

// executeTools processes any tool use blocks in the given message and returns a tool result message.
// Returns:
//   - (result, nil) if tools executed successfully
//   - (nil, nil) if the turn did not stop for tool use or has no client tool calls
//   - (nil, ctx.Err()) if context was cancelled
func (b *betaToolRunnerBase) executeTools(ctx context.Context, message *BetaMessage) (*BetaMessageParam, error) {
	toolUseBlocks := clientToolCalls(message)
	if len(toolUseBlocks) == 0 {
		return nil, nil
	}

	// Execute all tools in parallel using errgroup for proper cancellation handling
	results := make([]BetaContentBlockParamUnion, len(toolUseBlocks))
	available := b.availableToolNames()

	g, gctx := errgroup.WithContext(ctx)
	for i, toolUse := range toolUseBlocks {
		g.Go(func() error {
			// Check for cancellation before executing tool
			select {
			case <-gctx.Done():
				return gctx.Err()
			default:
			}
			result := b.executeToolUse(gctx, toolUse, available)
			results[i] = BetaContentBlockParamUnion{OfToolResult: &result}
			return nil // tool errors become result content, not Go errors
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	// Create user message with tool results
	userMessage := NewBetaUserMessage(results...)
	return &userMessage, nil
}

// clientToolCalls returns the tool calls the runner answers for the given
// message: none unless the turn stopped for tool use.
func clientToolCalls(message *BetaMessage) []BetaToolUseBlock {
	if determineNextStepFromStopReason(message.StopReason) != stepRunTools {
		return nil
	}
	return unansweredToolCalls(message)
}

// unansweredToolCalls returns the message's client tool calls that a
// tool_result can still answer.
func unansweredToolCalls(message *BetaMessage) []BetaToolUseBlock {
	// Tool calls before the last fallback block belong to the attempt that
	// refused; the fallback middleware strips them from replayed history, so
	// answering them would orphan the tool_result.
	seam := -1
	for i, block := range message.Content {
		if block.Type == "fallback" {
			seam = i
		}
	}

	var toolUseBlocks []BetaToolUseBlock

	// Find all tool use blocks in the message
	for i, block := range message.Content {
		if i > seam && block.Type == "tool_use" {
			toolUseBlocks = append(toolUseBlocks, block.AsToolUse())
		}
	}
	return toolUseBlocks
}

func newBetaToolResultErrorBlockParam(toolUseID string, errorText string) BetaToolResultBlockParam {
	return NewBetaToolResultTextBlockParam(toolUseID, errorText, true)
}

// availableToolNames returns the tool names currently offered to the model:
// every registered tool, minus names dropped by tool_removal blocks in
// role "system" messages, plus names re-enabled by later tool_addition
// blocks, with the queued changes read as the last such message. Removal is
// only a hint — the model can still call a removed tool — so a removed tool
// must resolve to the same not-found result as one that was never registered.
func (b *betaToolRunnerBase) availableToolNames() map[string]struct{} {
	available := make(map[string]struct{}, len(b.toolMap))
	for name := range b.toolMap {
		available[name] = struct{}{}
	}
	for _, message := range b.Params.Messages {
		if message.OfSystem != nil {
			for _, block := range message.OfSystem.Content {
				applyToolChange(block, available)
			}
			continue
		}
		// A Role set by hand goes out as given, so another variant can be a
		// system message too.
		content, ok := message.GetContent().AsAny().(*[]BetaContentBlockParamUnion)
		if !ok || *message.GetRole() != "system" {
			continue
		}
		for _, block := range *content {
			applyToolChange(BetaSystemMessageParamContentUnion{OfToolAddition: block.OfToolAddition, OfToolRemoval: block.OfToolRemoval}, available)
		}
	}
	for _, block := range b.pendingToolChanges {
		applyToolChange(block, available)
	}
	return available
}

// applyToolChange folds one system-message content block into the available
// tool-name set. The populated Of* variant is the discriminator; every other
// block type, including ones added after this SDK was generated, leaves the
// set untouched.
func applyToolChange(block BetaSystemMessageParamContentUnion, available map[string]struct{}) {
	switch {
	case block.OfToolRemoval != nil:
		if name, ok := removalRefName(block.OfToolRemoval.Tool); ok {
			delete(available, name)
		}
	case block.OfToolAddition != nil:
		if name, ok := additionRefName(block.OfToolAddition.Tool); ok {
			available[name] = struct{}{}
		}
	}
}

// additionRefName and removalRefName resolve the referenced tool's name across
// the generated addition/removal tool unions. A tool_reference names a locally
// runnable tool, as does a tool_definition whose definition has a name (an
// mcp_toolset has none); MCP references run server-side and unknown variants
// are ignored.
func additionRefName(u BetaRequestToolAdditionBlockToolUnionParam) (string, bool) {
	switch {
	case u.OfToolReference != nil:
		return u.OfToolReference.Name, u.OfToolReference.Name != ""
	case u.OfToolDefinition != nil:
		name := definitionName(u.OfToolDefinition.Definition)
		return name, name != ""
	default:
		return "", false
	}
}

func removalRefName(u BetaRequestToolRemovalBlockToolUnionParam) (string, bool) {
	switch {
	case u.OfToolReference != nil:
		return u.OfToolReference.Name, u.OfToolReference.Name != ""
	default:
		return "", false
	}
}

// definitionName returns the name a tool definition carries on the wire, which
// for a server tool with its constant Name elided exists only once marshaled.
func definitionName(definition BetaToolUnionParam) string {
	if name := definition.GetName(); name != nil && *name != "" {
		return *name
	}
	data, err := json.Marshal(definition)
	if err != nil {
		return ""
	}
	var wire struct {
		Name string `json:"name"`
	}
	_ = json.Unmarshal(data, &wire)
	return wire.Name
}

// executeToolUse executes a single tool use block and returns the result.
// available is the current set of offered tool names (see availableToolNames).
func (b *betaToolRunnerBase) executeToolUse(ctx context.Context, toolUse BetaToolUseBlock, available map[string]struct{}) BetaToolResultBlockParam {
	_, allowed := available[toolUse.Name]
	tool, exists := b.toolMap[toolUse.Name]
	if !exists || !allowed {
		return newBetaToolResultErrorBlockParam(
			toolUse.ID,
			fmt.Sprintf("Error: Tool '%s' not found", toolUse.Name),
		)
	}

	// Parse and execute the tool
	inputBytes, err := json.Marshal(toolUse.Input)
	if err != nil {
		return newBetaToolResultErrorBlockParam(
			toolUse.ID,
			fmt.Sprintf("Error: Failed to marshal tool input: %v", err),
		)
	}

	ctx, span := telemetry.StartToolUseSpan(ctx, b.telemetry, toolSpanName(tool, false), toolUse.Name, toolUse.ToolsetName, tool.Description, toolUse.ID)
	content, err := tool.Execute(ctx, inputBytes)
	result := BetaToolResultBlockParam{ToolUseID: toolUse.ID, Content: content}
	if err != nil {
		result = newBetaToolResultErrorBlockParam(toolUse.ID, fmt.Sprintf("Error: %v", err))
	}
	telemetry.EndToolUseSpan(ctx, span, b.telemetry, inputBytes, result.Content, err)
	return result
}

// toolSpanName returns the name that the OpenTelemetry span of a run of tool
// starts with, which says where tool comes from. agentTool is whether an
// agent.tool_use Session event calls it.
func toolSpanName(tool BetaTool, agentTool bool) string {
	if agentTool {
		return "anthropic.tool_use"
	}
	if _, ok := tool.(telemetry.MCPHelperTool); ok {
		return "anthropic.mcp_tool_use"
	}
	return "anthropic.custom_tool_use"
}

// toolRunnerRequest is the next request the runner sends.
type toolRunnerRequest struct {
	params        BetaMessageNewParams
	containerJSON string
}

// nextRequest answers the last turn's tool calls and works out what to send
// next. It returns nil once the run is over.
func (b *betaToolRunnerBase) nextRequest(ctx context.Context) (*toolRunnerRequest, error) {
	if b.completed {
		return nil, nil
	}
	var link betaThreadLink
	if b.thread != nil {
		b.takeAppended()
		link = b.thread.link
		b.syncThread(b.Params.BetaMessageNewParams)
	}
	if !param.IsOmitted(b.Params.Thread) {
		return nil, errors.New("anthropic: Params.Thread cannot be set on a tool runner because the runner sets it itself; leave it unset, and set DisableThread when you create the runner to run without a message thread")
	}
	if !param.IsOmitted(b.Params.Compaction) {
		// Unset it so the refusal is reported once; left set, it would block
		// every later turn.
		b.Params.Compaction = BetaCompactionConfigUnionParam{}
		return nil, errors.New("anthropic: Params.Compaction cannot be set on a tool runner because every request in the loop would compact again, so it was cleared; call CompactBeforeNextTurn when the conversation should be compacted instead")
	}
	if b.pendingCompaction != nil {
		if err := b.checkCanCompact(); err != nil {
			b.pendingCompaction = nil
			return nil, err
		}
	}

	// The response to a compaction request has nothing to answer or resume,
	// whatever it stopped for.
	turn := b.lastMessage
	if b.compacting {
		turn = nil
	}
	b.compacting = false

	paused := false
	if turn != nil {
		whole := *turn
		whole.Content = slices.Concat(b.contentBeforeResume, turn.Content)
		turn = &whole
		paused = determineNextStepFromStopReason(turn.StopReason) == stepResume
		if !paused && len(clientToolCalls(turn)) == 0 {
			return b.finalTurnRequest(turn), nil
		}
		atResumeLimit := paused && b.autoResume.Turn != nil && turn.StopDetails.Resumption.Type == "available"
		if atResumeLimit && endWithBetaReply(b.Params.Messages, b.lastMessage) {
			b.completed = true
			return nil, nil
		}
	}
	if b.Params.MaxIterations > 0 && b.iterationCount >= b.Params.MaxIterations {
		b.completed = true
		return nil, nil
	}
	if b.thread != nil && turn == nil && b.thread.endsWithPartialWithResumption() {
		b.thread.dropPartialReply()
		b.Params.Messages = b.thread.Messages()
	}
	resuming := sendsBetaResumptionToken(b.Params.BetaMessageNewParams)
	// A turn that the thread would refuse runs no tool and is not counted.
	if b.thread != nil {
		next := *b.thread
		if turn == nil {
			next.dropPartialReply()
		}
		request, err := next.planRequest(BetaMessageThreadSendParams{}, b.opts)
		// System and Tools stay for the run, also when a changed history starts a new thread.
		if link, ok := link.(betaThreadContinue); ok && err == nil && turn != nil {
			err = request.createOnly.errChangedSince(link.createdWith)
		}
		if err != nil {
			return nil, err
		}
		resuming = sendsBetaResumptionToken(request.params) || endWithBetaReply(next.Params.Messages, next.lastReply) && next.lastReply.StopReason == BetaStopReasonPauseTurn
	}
	if turn != nil && !paused && !b.toolResultsAppended {
		toolMessage, err := b.executeTools(ctx, turn)
		if err != nil {
			return nil, err
		}
		if toolMessage != nil {
			index := len(b.Params.Messages)
			// On a thread the results go directly after the reply, ahead of the
			// messages that were added since.
			if b.thread != nil {
				b.takeAppended()
				index = b.afterLastReply()
			}
			b.Params.Messages = slices.Insert(b.Params.Messages, index, *toolMessage)
			b.toolResultsAppended = true
		}
	}

	// Ahead of the params copy: a message appended after it would miss the request.
	if !resuming {
		b.flushToolChanges()
	}

	// The API cannot compact a conversation that stops mid-turn, so a paused
	// turn is resumed first.
	if b.pendingCompaction != nil && !paused && !resuming {
		return b.compactionRequest(), nil
	}
	b.iterationCount++
	params := b.Params.BetaMessageNewParams
	containerJSON := betaThreadJSON(params.Container)
	if b.thread == nil {
		continued := continueBetaReply(&params, b.lastMessage)
		if continued && containerJSON != b.containerJSON {
			adoptBetaContainer(&params.Container, b.lastMessage)
		} else if continued && sendsBetaResumptionToken(params) {
			setBetaContainer(&params.Container, b.lastMessage)
		}
		if sendsBetaResumptionToken(params) {
			params.Messages = joinLastBetaTurn(params.Messages)
		}
	}
	return &toolRunnerRequest{params: params, containerJSON: containerJSON}, nil
}

// afterLastReply returns the index in Params.Messages that follows the last reply.
func (b *betaToolRunnerBase) afterLastReply() int {
	for i, message := range slices.Backward(b.Params.Messages) {
		if message.OfAssistant != nil {
			return i + 1
		}
	}
	return len(b.Params.Messages)
}

// finalTurnRequest ends the run. It returns one last request when a compaction
// is pending and the API can accept it after turn.
func (b *betaToolRunnerBase) finalTurnRequest(turn *BetaMessage) *toolRunnerRequest {
	b.completed = true
	if b.pendingCompaction == nil {
		return nil
	}
	var reason string
	switch {
	// A turn that was cut short can end with tool calls that are never run, and
	// the API cannot compact a conversation whose last turn has an unanswered
	// tool call.
	case len(unansweredToolCalls(turn)) > 0:
		reason = "ended with tool calls that were not run"
	case turn.JSON.IncompleteContent.Valid() && endWithThinkingOrServerTool(b.Params.Messages):
		reason = "was cut short"
	default:
		return b.compactionRequest()
	}
	fmt.Fprintf(os.Stderr, "Warning: The tool runner skipped the pending compaction because the last turn (stop_reason %q) %s. Call CompactBeforeNextTurn again if you continue the conversation.\n", turn.StopReason, reason)
	b.pendingCompaction = nil
	return nil
}

func endWithThinkingOrServerTool(messages []BetaMessageParam) bool {
	_, content := lastBetaTurn(messages)
	if len(content) == 0 {
		return false
	}
	blockType := gjson.GetBytes(content[len(content)-1], "type").Str
	return strings.HasSuffix(blockType, "thinking") || strings.HasSuffix(blockType, "_tool_use") || strings.HasSuffix(blockType, "_tool_result")
}

func (b *betaToolRunnerBase) checkCanCompact() error {
	// The compaction request goes out without context_management, so the API
	// cannot reject this pairing there: it would run and bill the compaction,
	// then reject the next request.
	for _, edit := range b.Params.ContextManagement.Edits {
		if edit.OfCompact20260112 != nil {
			return errors.New("anthropic: CompactBeforeNextTurn cannot be used while Params.ContextManagement has a compaction edit because the API does not accept a compaction block together with one; remove the edit and call it again")
		}
	}
	return nil
}

func (b *betaToolRunnerBase) compactionRequest() *toolRunnerRequest {
	compaction := *b.pendingCompaction
	b.pendingCompaction = nil
	b.compacting = true
	params := withoutCompactionIncompatibleParams(b.Params.BetaMessageNewParams)
	params.Compaction = compaction
	// The request carries the whole history that it summarizes.
	if b.thread != nil {
		b.thread.startNewThread()
	}
	return &toolRunnerRequest{params: params}
}

// syncThread gives the thread the request fields and the history of params.
func (b *betaToolRunnerBase) syncThread(params BetaMessageNewParams) {
	threadParams := params.toBetaMessageThreadCreateParams()
	threadParams.Messages = slices.Clone(params.Messages)
	threadParams.UnsupportedRequestBehavior = b.thread.Params.UnsupportedRequestBehavior
	b.thread.Params = threadParams
	b.thread.adoptHistory()
	b.threadLen = len(params.Messages)
	// The thread counts what it has stored itself: its next turn may leave out a partial reply.
	if b.threadLen == len(b.thread.stored) {
		b.threadLen = 0
	}
}

// takeAppended adds what the caller appended to the thread to Params.Messages,
// which would otherwise replace it on the thread.
func (b *betaToolRunnerBase) takeAppended() {
	history := b.thread.Params.Messages
	// The thread puts the reply of a turn ahead of what was appended during it.
	from := max(b.threadLen, len(b.thread.stored))
	b.Params.Messages = append(b.Params.Messages, history[min(from, len(history)):]...)
	b.threadLen = len(history)
}

// threadOptions returns the options that the thread adds to the runner's requests.
func (b *betaToolRunnerBase) threadOptions() []option.RequestOption {
	if b.thread == nil {
		return nil
	}
	return b.thread.Options
}

// leaveCompaction takes the fields and the history of a compaction request back off
// the thread. The next request would be too late: a compaction can end the run.
func (b *betaToolRunnerBase) leaveCompaction(request *toolRunnerRequest) {
	if b.thread != nil && !param.IsOmitted(request.params.Compaction) {
		b.takeAppended()
		b.syncThread(b.Params.BetaMessageNewParams)
	}
}

// send sends request, on the thread when there is one.
func (b *betaToolRunnerBase) send(ctx context.Context, request *toolRunnerRequest) (*BetaMessage, error) {
	opts, call := autoresume.WithCall[BetaMessage, BetaRawMessageStreamEventUnion](b.opts)
	b.autoResume = call
	if b.thread == nil {
		return b.messageService.New(ctx, request.params, opts...)
	}
	b.syncThread(request.params)
	return b.thread.Send(ctx, BetaMessageThreadSendParams{}, opts...)
}

// betaToolRunnerStream is what the runner reads a streamed response from.
type betaToolRunnerStream interface {
	Next() bool
	Current() BetaRawMessageStreamEventUnion
	Err() error
	Close() error
}

// stream is send for a streamed response.
func (b *betaToolRunnerBase) stream(ctx context.Context, request *toolRunnerRequest) betaToolRunnerStream {
	opts, call := autoresume.WithCall[BetaMessage, BetaRawMessageStreamEventUnion](b.opts)
	b.autoResume = call
	if b.thread == nil {
		return b.messageService.NewStreaming(ctx, request.params, opts...)
	}
	b.syncThread(request.params)
	return b.thread.SendStreaming(ctx, BetaMessageThreadSendParams{}, opts...)
}

// withoutCompactionIncompatibleParams returns params without the ones that only
// shape a reply. A compaction request returns only the compaction block, never
// a reply, so the API rejects them. The runner's later requests keep them.
func withoutCompactionIncompatibleParams(params BetaMessageNewParams) BetaMessageNewParams {
	params.ContextManagement = BetaContextManagementConfigParam{}
	params.StopSequences = nil
	params.OutputFormat = BetaJSONOutputFormatParam{}
	if params.ToolChoice.OfAny != nil || params.ToolChoice.OfTool != nil {
		params.ToolChoice = BetaToolChoiceUnionParam{}
	}
	params.OutputConfig.Format = BetaJSONOutputFormatParam{}
	// Cloned because the value copy shares the slice's backing array with the caller's params.
	params.Fallbacks.OfBetaFallbackArray = slices.Clone(params.Fallbacks.OfBetaFallbackArray)
	for i := range params.Fallbacks.OfBetaFallbackArray {
		params.Fallbacks.OfBetaFallbackArray[i].OutputConfig.Format = BetaJSONOutputFormatParam{}
	}
	return params
}

// handleResponse records the response to request and carries it into the
// conversation history.
func (b *betaToolRunnerBase) handleResponse(request *toolRunnerRequest, message *BetaMessage) error {
	dropBetaResumptionToken(&b.Params.Resumption)
	if b.compacting {
		return b.finishCompaction(request, message)
	}
	b.lastMessage = message
	b.toolResultsAppended = false
	b.containerJSON = request.containerJSON
	sent := request.params
	if b.thread != nil && endWithBetaReply([]BetaMessageParam{message.ToParam()}, b.thread.lastReply) {
		sent = b.thread.lastRequest.params
	}
	b.contentBeforeResume = nil
	if !param.IsOmitted(sent.Resumption) {
		_, content := lastBetaTurn(sent.Messages)
		data, _ := json.Marshal(content)
		_ = json.Unmarshal(data, &b.contentBeforeResume)
	}
	// The thread does not record a refused turn, so the history goes without its reply.
	if b.thread != nil && message.StopReason == BetaStopReasonRefusal {
		return nil
	}
	b.Params.Messages = append(b.Params.Messages, message.ToParam())
	// The thread may have sent less than it was given: it leaves out the partial
	// reply of a turn that it sends again. A change made while the response was
	// streaming stays.
	if b.thread != nil && len(b.Params.Messages) == len(request.params.Messages)+1 {
		b.Params.Messages = b.thread.Messages()
		b.threadLen = len(b.Params.Messages)
	}
	adoptBetaContainer(&b.Params.Container, message)
	return nil
}

func (b *betaToolRunnerBase) finishCompaction(request *toolRunnerRequest, message *BetaMessage) error {
	// Params is an exported field, so a change made while the response was
	// streaming can only be noticed here: appending changes the length and
	// assigning a new slice changes the first element's address.
	sent, current := request.params.Messages, b.Params.Messages
	if len(current) != len(sent) || (len(sent) > 0 && &current[0] != &sent[0]) {
		return errors.New("anthropic: the tool runner's messages were changed while the conversation was being compacted, so the compaction response did not replace them; change Params.Messages once the compaction response has been read")
	}
	// A failed compaction comes back as a block with null content, or as no
	// block at all.
	for _, block := range message.Content {
		if block.Type == "compaction" && block.Content.OfString != "" {
			// The replaced messages' tool changes go with them, so what they made
			// unavailable leaves toolMap now.
			available := b.availableToolNames()
			for name := range b.toolMap {
				if _, ok := available[name]; !ok {
					delete(b.toolMap, name)
				}
			}
			// The response has to be sent back as it came, first, replacing the
			// messages it summarizes.
			b.lastMessage = message
			b.toolResultsAppended = false
			b.Params.Messages = []BetaMessageParam{message.ToParam()}
			if b.thread != nil {
				b.takeAppended()
				// The thread goes on holding the response, so appending it again does nothing.
				b.thread.stored = []betaThreadEntry{{sent: betaThreadJSON(message.ToParam()), reply: message}}
				b.thread.startNewThread()
			}
			return nil
		}
	}
	fmt.Fprint(os.Stderr, "Warning: Compaction produced no summary, so the tool runner kept the conversation as it is.\n")
	return nil
}

// BetaToolRunner manages the automatic conversation loop between the assistant and tools
// using non-streaming API calls. It implements an iterator pattern for processing
// conversation turns.
//
// A BetaToolRunner is NOT safe for concurrent use. All methods must be called
// from a single goroutine. However, tool handlers ARE called concurrently
// when multiple tools are invoked in a single turn - ensure your handlers
// are thread-safe.
type BetaToolRunner struct {
	betaToolRunnerBase
}

// NewToolRunner creates a BetaToolRunner that automatically handles the loop between
// the model generating tool calls, executing those tool calls, and sending the
// results back to the model until a final answer is produced or the maximum
// number of iterations is reached.
//
// The runner sends its requests on a message thread unless params.DisableThread
// is set or the client's API has no message threads. To run over an existing
// thread, use [BetaMessageThread.NewToolRunner].
func (r *BetaMessageService) NewToolRunner(tools []BetaTool, params BetaToolRunnerParams, opts ...option.RequestOption) *BetaToolRunner {
	runner := &BetaToolRunner{
		betaToolRunnerBase: newBetaToolRunnerBase(r, tools, params, opts),
	}
	runtime.AddCleanup(runner, (*toolRunnerLoopSpan).stopDropped, runner.loopSpan)
	return runner
}

// NextMessage advances the conversation by one turn. It executes any pending tool calls
// from the previous message, then makes an API call to get the model's next response.
//
// Returns:
//   - (message, nil) on success with the assistant's response
//   - (nil, nil) when the conversation is complete (no more tool calls or max iterations reached)
//   - (nil, error) if an error occurred during tool execution or API call
//
// A caller that stops stepping before the conversation is complete has nothing to
// release: the tool runner span of the loop, anthropic.messages.tool_runner, ends with
// no status once the runner is garbage collected.
func (r *BetaToolRunner) NextMessage(ctx context.Context) (*BetaMessage, error) {
	runnerCtx := r.startToolRunnerSpan(ctx)
	message, err := r.nextMessage(runnerCtx)
	if message == nil {
		// The loop has ended: it is complete, or it failed.
		r.loopSpan.end(err)
		// The cleanup of a runner that nothing else refers to would end the span first, with no status.
		runtime.KeepAlive(r)
	}
	return message, err
}

// nextMessage runs one step of the loop inside the tool runner span, which
// runnerCtx carries.
func (r *BetaToolRunner) nextMessage(runnerCtx context.Context) (*BetaMessage, error) {
	if r.completed {
		return nil, nil
	}

	// Execute any pending tool calls from the last message
	request, err := r.nextRequest(runnerCtx)
	if err != nil {
		r.err = err
		return nil, err
	}
	if request == nil {
		return nil, nil
	}
	defer r.leaveCompaction(request)

	// Make API call
	message, err := r.send(runnerCtx, request)
	if err != nil {
		r.compacting = false
		r.err = err
		return nil, fmt.Errorf("failed to get next message: %w", err)
	}

	if err := r.handleResponse(request, message); err != nil {
		r.err = err
		return nil, err
	}

	return message, nil
}

// RunToCompletion repeatedly calls NextMessage until the conversation is complete,
// either because the model stopped using tools or the maximum iteration limit was reached.
//
// Returns the final assistant message and any error that occurred.
func (r *BetaToolRunner) RunToCompletion(ctx context.Context) (*BetaMessage, error) {
	for {
		message, err := r.NextMessage(ctx)
		if err != nil {
			return nil, err
		}
		if message == nil {
			return r.lastMessage, nil
		}
	}
}

// All returns an iterator that yields all messages until the conversation completes.
// This is a convenience method for iterating over the entire conversation.
//
// Example usage:
//
//	for message, err := range runner.All(ctx) {
//	    if err != nil {
//	        return err
//	    }
//	    // process message
//	}
func (r *BetaToolRunner) All(ctx context.Context) iter.Seq2[*BetaMessage, error] {
	return func(yield func(*BetaMessage, error) bool) {
		defer r.loopSpan.stop()
		for {
			message, err := r.NextMessage(ctx)
			r.err = err
			if message == nil {
				if err != nil {
					yield(nil, err)
				}
				return
			}
			if !yield(message, err) {
				return
			}
		}
	}
}

// BetaToolRunnerStreaming manages the automatic conversation loop between the assistant
// and tools using streaming API calls. It implements an iterator pattern for processing
// streaming events across conversation turns.
//
// A BetaToolRunnerStreaming is NOT safe for concurrent use. All methods must be called
// from a single goroutine. However, tool handlers ARE called concurrently
// when multiple tools are invoked in a single turn - ensure your handlers
// are thread-safe.
type BetaToolRunnerStreaming struct {
	betaToolRunnerBase
}

// NewToolRunnerStreaming creates a BetaToolRunnerStreaming that automatically handles
// the loop between the model generating tool calls, executing those tool calls, and
// sending the results back to the model using streaming API calls until a final answer
// is produced or the maximum number of iterations is reached.
//
// The runner sends its requests on a message thread unless params.DisableThread
// is set or the client's API has no message threads. To run over an existing
// thread, use [BetaMessageThread.NewToolRunnerStreaming].
func (r *BetaMessageService) NewToolRunnerStreaming(tools []BetaTool, params BetaToolRunnerParams, opts ...option.RequestOption) *BetaToolRunnerStreaming {
	runner := &BetaToolRunnerStreaming{
		betaToolRunnerBase: newBetaToolRunnerBase(r, tools, params, opts),
	}
	runtime.AddCleanup(runner, (*toolRunnerLoopSpan).stopDropped, runner.loopSpan)
	return runner
}

// NextStreaming advances the conversation by one turn with streaming. It executes any
// pending tool calls from the previous message, then makes a streaming API call.
//
// Returns an iterator that yields streaming events as they arrive. The iterator should
// be fully consumed to ensure the message is properly accumulated for subsequent turns.
//
// If an error occurs, it will be yielded as the second value in the iterator pair.
// Check IsCompleted() after consuming the iterator to determine if the conversation
// has finished. A caller that stops stepping before it has, has nothing to release:
// the tool runner span of the loop ends with no status once the runner is garbage
// collected.
func (r *BetaToolRunnerStreaming) NextStreaming(ctx context.Context) iter.Seq2[BetaRawMessageStreamEventUnion, error] {
	return func(yield func(BetaRawMessageStreamEventUnion, error) bool) {
		if r.completed {
			return
		}
		var failed error
		stopped := false
		runnerCtx := r.startToolRunnerSpan(ctx)
		r.nextStreaming(runnerCtx, func(event BetaRawMessageStreamEventUnion, err error) bool {
			if err != nil {
				failed = err
			}
			stopped = !yield(event, err)
			return !stopped
		})
		switch {
		case failed != nil:
			r.loopSpan.end(failed)
		case stopped:
			r.loopSpan.stop()
		case r.completed:
			r.loopSpan.end(nil)
		}
		// The cleanup of a runner that nothing else refers to would end the span first, with no status.
		runtime.KeepAlive(r)
	}
}

// nextStreaming runs one streamed step of the loop inside the tool runner span,
// which runnerCtx carries, yielding each event; yield returns false when the application stops.
func (r *BetaToolRunnerStreaming) nextStreaming(runnerCtx context.Context, yield func(BetaRawMessageStreamEventUnion, error) bool) {
	// Execute any pending tool calls from the last message
	request, err := r.nextRequest(runnerCtx)
	if err != nil {
		r.err = err
		yield(BetaRawMessageStreamEventUnion{}, err)
		return
	}
	if request == nil {
		return
	}
	defer r.leaveCompaction(request)

	// Make streaming API call
	stream := r.stream(runnerCtx, request)
	defer stream.Close()
	responded := false
	defer func() {
		if !responded {
			r.compacting = false
		}
	}()

	// We need to collect the final message from the stream for the next iteration
	finalMessage := &BetaMessage{}
	for stream.Next() {
		event := stream.Current()
		err := finalMessage.Accumulate(event)
		if err != nil {
			r.err = fmt.Errorf("failed to accumulate streaming event: %w", err)
			yield(BetaRawMessageStreamEventUnion{}, r.err)
			return
		}
		if !yield(event, nil) {
			return
		}
	}

	// Check for stream errors after the loop exits
	if stream.Err() != nil {
		r.err = stream.Err()
		yield(BetaRawMessageStreamEventUnion{}, r.err)
		return
	}

	responded = true
	if err := r.handleResponse(request, finalMessage); err != nil {
		r.err = err
		yield(BetaRawMessageStreamEventUnion{}, err)
	}
}

// AllStreaming returns an iterator of iterators, where each inner iterator yields
// streaming events for a single turn of the conversation. The outer iterator continues
// until the conversation completes.
//
// Example usage:
//
//	for events, err := range runner.AllStreaming(ctx) {
//	    if err != nil {
//	        return err
//	    }
//	    for event, err := range events {
//	        if err != nil {
//	            return err
//	        }
//	        // process streaming event
//	    }
//	}
func (r *BetaToolRunnerStreaming) AllStreaming(ctx context.Context) iter.Seq2[iter.Seq2[BetaRawMessageStreamEventUnion, error], error] {
	return func(yield func(iter.Seq2[BetaRawMessageStreamEventUnion, error], error) bool) {
		defer r.loopSpan.stop()
		for !r.completed {
			eventSeq := r.NextStreaming(ctx)
			if !yield(eventSeq, nil) {
				return
			}
		}
	}
}
