package anthropic_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/exitstack"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/tools/agenttoolset"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

var (
	callA, callB     = fakeCall{id: "a"}, fakeCall{id: "b"}
	aFor10s          = fakeCall{id: "a", seconds: 10}
	askA, askB       = fakeCall{id: "a", permission: "ask"}, fakeCall{id: "b", permission: "ask"}
	denyA            = fakeCall{id: "a", permission: "deny"}
	customA, customB = fakeCall{id: "a", name: "lookup", custom: true}, fakeCall{id: "b", name: "lookup", custom: true}
	childA, childB   = fakeCall{id: "a", thread: child}, fakeCall{id: "b", thread: child}
	childAFor10s     = fakeCall{id: "a", thread: child, seconds: 10}
	childAskA        = fakeCall{id: "a", thread: child, permission: "ask"}
	unownedA         = fakeCall{id: "a", name: "other_clients_tool"}
	unownedB         = fakeCall{id: "b", name: "other_clients_tool"}
	unownedChildA    = unownedA.in(child)

	endedTurn = at(0).startTurn(primary).endTurn(primary)
	// idleWhileASubagentRuns has a session status that says the turn ended.
	idleWhileASubagentRuns = at(0).running(child).exhaustRetries(primary)
	cAndDThenAAndB         = at(0).requiringAction(fakeCall{id: "c", thread: child, seconds: 20}, fakeCall{id: "d", thread: child}).
				emitCalls(aFor10s, callB)

	inHistoryOrLive = map[string]float64{"in history": 0, "live": 1}
)

const (
	timedOut = "tool 'bash' timed out"
	stopped  = "tool 'bash' was stopped, and may have already done some or all of its work"
)

func eachEntry[K comparable, V any](t *testing.T, cases map[K]V, test func(t *testing.T, key K, c V)) {
	t.Helper()
	for key, c := range cases {
		t.Run(fmt.Sprint(key), func(t *testing.T) { test(t, key, c) })
	}
}

func each[K comparable, V any](t *testing.T, cases map[K]V, test func(t *testing.T, c V)) {
	t.Helper()
	eachEntry(t, cases, func(t *testing.T, _ K, c V) { test(t, c) })
}

func eachOf[V any](t *testing.T, cases []V, test func(t *testing.T, c V)) {
	t.Helper()
	for _, c := range cases {
		t.Run(fmt.Sprint(c), func(t *testing.T) { test(t, c) })
	}
}

type timeRange struct{ from, to float64 }

// after is the time that backoffs, each shortened by up to half, take from start.
func after(start float64, backoffs ...float64) timeRange {
	total := 0.0
	for _, backoff := range backoffs {
		total += backoff
	}
	return timeRange{start + total/2, start + total}
}

// requireWithin allows for the milliseconds that the fake's responses take.
func requireWithin(t *testing.T, want timeRange, got float64) {
	t.Helper()
	require.True(t, want.from-0.05 <= got && got <= want.to+0.05, "%g is not within %v", got, want)
}

func requireTimes(t *testing.T, want []timeRange, got []float64) {
	t.Helper()
	require.Len(t, got, len(want))
	for i := range want {
		requireWithin(t, want[i], got[i])
	}
}

func requireBackoffs(t *testing.T, want []float64, attempts []float64) {
	t.Helper()
	require.Len(t, attempts, len(want)+1)
	for i := range want {
		requireWithin(t, after(attempts[i], want[i]), attempts[i+1])
	}
}

func idleFor(s float64) runOptions {
	return runOptions{runner: anthropic.SessionToolRunnerOptions{MaxIdle: maxIdle(s)}}
}

func concurrent(limit int) runOptions {
	return runOptions{runner: anthropic.SessionToolRunnerOptions{MaxConcurrentCalls: limit}}
}

func withTools(tools ...anthropic.BetaTool) runOptions {
	return runOptions{runner: anthropic.SessionToolRunnerOptions{Tools: tools}}
}

func (o runOptions) withLatency(latency float64, pageSize int) runOptions {
	o.latency, o.pageSize = latency, pageSize
	return o
}

func (o runOptions) cancelledAt(until float64) runOptions {
	o.until = until
	return o
}

func returning(name string, content blocks, err error) anthropic.BetaTool {
	return funcTool{name, func(context.Context, json.RawMessage) (blocks, error) { return content, err }}
}

func blockUntilCancelled(ctx context.Context) bool { <-ctx.Done(); return true }
func closeOnTheFirstCall(context.Context) bool     { return false }

func onlyCall(t *testing.T, trace *sessionTrace) anthropic.DispatchedToolCall {
	t.Helper()
	require.Len(t, trace.yields, 1)
	return trace.calls()[0]
}

func resultJSON(call anthropic.DispatchedToolCall) string {
	switch {
	case call.CustomResult.CustomToolUseID != "":
		return toJSON(call.CustomResult)
	case call.Result.ToolUseID != "":
		return toJSON(call.Result)
	}
	return "null"
}

func TestSessionTestHelpers_AfterAllowsEachBackoffToBeHalved(t *testing.T) {
	require.Equal(t, timeRange{11.5, 13}, after(10, 1, 2))
}

func TestSessionTestHelpers_ResultJSONIsTheResultOfTheKindOfCall(t *testing.T) {
	builtin := anthropic.DispatchedToolCall{Result: anthropic.BetaManagedAgentsUserToolResultEventParams{ToolUseID: "a"}}
	custom := anthropic.DispatchedToolCall{CustomResult: anthropic.BetaManagedAgentsUserCustomToolResultEventParams{CustomToolUseID: "a"}}

	require.JSONEq(t, `{"type":"user.tool_result","tool_use_id":"a"}`, resultJSON(builtin))
	require.JSONEq(t, `{"type":"user.custom_tool_result","custom_tool_use_id":"a"}`, resultJSON(custom))
	require.Equal(t, "null", resultJSON(anthropic.DispatchedToolCall{}))
}

func TestSessionToolRunner_CallThatTheSessionWaitsOnRunsAndItsResultIsPosted(t *testing.T) {
	type test struct {
		call fakeCall
		want string
	}
	each(t, inHistoryOrLive, func(t *testing.T, now float64) {
		each(t, map[string]test{
			"builtin": {callA, `{"type":"user.tool_result","tool_use_id":"a","is_error":false,"content":[{"type":"text","text":"done"}]}`},
			"custom":  {customA, `{"type":"user.custom_tool_result","custom_tool_use_id":"a","is_error":false,"content":[{"type":"text","text":"done"}]}`},
		}, func(t *testing.T, c test) {
			tools := withTools(returning("bash", textBlocks("done"), nil), returning("lookup", textBlocks("done"), nil))

			trace := runSession(t, at(now).requiringAction(c.call), tools)

			require.Len(t, trace.posts, 1)
			require.JSONEq(t, "["+c.want+"]", toJSON(trace.posts[0].events))
		})
	})
}

func TestSessionToolRunner_BuiltinCallIsYieldedWithItsEventAndThePostedResult(t *testing.T) {
	trace := runSession(t, at(0).requiringAction(callA), runOptions{})

	call := onlyCall(t, trace)
	require.Equal(t, anthropic.DispatchedToolCall{ToolUse: call.ToolUse, Result: call.Result, ToolUseID: "a", Name: "bash", Posted: true}, call)
	require.Equal(t, "a", call.ToolUse.ID)
	require.JSONEq(t, toJSON(trace.posts[0].events[0]), toJSON(call.Result))
}

func TestSessionToolRunner_CustomCallIsYieldedWithItsEventAndThePostedResult(t *testing.T) {
	trace := runSession(t, at(0).requiringAction(customA), runOptions{})

	call := onlyCall(t, trace)
	require.Equal(t, anthropic.DispatchedToolCall{
		Custom: true, CustomToolUse: call.CustomToolUse, CustomResult: call.CustomResult, ToolUseID: "a", Name: "lookup", Posted: true,
	}, call)
	require.Equal(t, "a", call.CustomToolUse.ID)
	require.JSONEq(t, toJSON(trace.posts[0].events[0]), toJSON(call.CustomResult))
}

func TestSessionToolRunner_CallsRunOneAtATimeOldestFirst(t *testing.T) {
	steps := at(0).running(child).emitCalls(fakeCall{id: "a", permission: "ask", seconds: 1}, callB).
		at(1).emitCalls(fakeCall{id: "c", thread: child, seconds: 5}, fakeCall{id: "d", thread: child}).
		at(2).confirm("a", "allow").processInput(primary)

	trace := runSession(t, steps, runOptions{})

	require.Equal(t, []string{"c@1", "a@6", "b@7", "d@7"}, trace.startedAt())
}

func TestSessionToolRunner_SlowConsumerDoesNotDelayTools(t *testing.T) {
	calls := make([]fakeCall, 200)
	for i := range calls {
		calls[i].id = strconv.Itoa(i)
	}

	trace := runSession(t, at(0).requiringAction(calls...), runOptions{afterCall: blockUntilCancelled, until: 10})

	require.Len(t, trace.started(), 200)
}

func TestSessionToolRunner_CallsOfDifferentThreadsRunConcurrentlyAndInOrderInsideAThread(t *testing.T) {
	eachOf(t, []int{2, -1}, func(t *testing.T, limit int) {
		trace := runSession(t, cAndDThenAAndB, concurrent(limit))

		require.ElementsMatch(t, []string{"a@0", "c@0", "b@10", "d@20"}, trace.startedAt())
	})
}

func TestSessionToolRunner_CallOverTheLimitWaitsForARunningCall(t *testing.T) {
	steps := at(0).requiringAction(fakeCall{id: "c", thread: child, seconds: 20}).emitCalls(aFor10s).
		at(1).continueWithoutResults(primary).startTurn(grader).emitCalls(fakeCall{id: "g", thread: grader})
	eachEntry(t, map[int][]string{
		1:  {"c@0", "a@20", "g@30"},
		2:  {"a@0", "c@0", "g@10"},
		-1: {"a@0", "c@0", "g@1"},
	}, func(t *testing.T, limit int, want []string) {
		trace := runSession(t, steps, concurrent(limit))

		require.ElementsMatch(t, want, trace.startedAt())
	})
}

func TestSessionToolRunner_FailingPostDelaysOnlyTheCallsOfItsThread(t *testing.T) {
	steps := at(0).requiringAction(childA, childB).fail("send", 503, 1).at(0.2).emitCalls(fakeCall{id: "c"})

	trace := runSession(t, steps, concurrent(2))

	require.Equal(t, []string{"a", "c", "b"}, trace.started())
	requireWithin(t, after(0.2), trace.starts[1].at)
}

type stopAndYields struct {
	stop    schedule
	yielded []string
}

func TestSessionToolRunner_AllRunningCallsArePostedAndQueuedCallsNeverStartOnceStopping(t *testing.T) {
	each(t, map[string]stopAndYields{
		"terminated": {at(7).terminate(), []string{"a", "c"}},
		"cancelled":  {at(7).cancelConsumer(), []string{}},
	}, func(t *testing.T, c stopAndYields) {
		trace := runSession(t, cAndDThenAAndB.and(c.stop), concurrent(2))

		require.ElementsMatch(t, []string{"a", "c"}, trace.started())
		requireWithin(t, after(20.01, 0.02), slices.Max(trace.times("send")))
		require.Equal(t, c.yielded, trace.yielded())
	})
}

func TestSessionToolRunner_CountdownStartsWhenTheLastOfTheRunningCallsHasFinished(t *testing.T) {
	opts := idleFor(5)
	opts.runner.MaxConcurrentCalls = 2

	trace := runSession(t, cAndDThenAAndB.at(7).interrupt(), opts)

	requireWithin(t, after(25, 0.5), trace.ended)
}

func bashCall(id, command, thread string) fakeCall {
	return fakeCall{id: id, thread: thread, extra: event{"input": event{"command": command, "timeout_ms": 20_000}}}
}

func newShell(t *testing.T) anthropic.BetaTool {
	if runtime.GOOS == "windows" {
		t.Skip("needs /bin/bash")
	}
	t.Parallel()
	shell := agenttoolset.BetaBashTool(&agenttoolset.AgentToolContext{Workdir: t.TempDir()})
	t.Cleanup(func() { agenttoolset.CloseAll([]anthropic.BetaTool{shell}) })
	return shell
}

func withShell(t *testing.T, limit, calls int) runOptions {
	shell := newShell(t)
	opts := withTools(funcTool{"bash", func(ctx context.Context, input json.RawMessage) (blocks, error) {
		return shell.Execute(context.WithoutCancel(ctx), input)
	}}).cancelledAt(30)
	opts.runner.MaxConcurrentCalls = limit
	opts.afterCall = func(context.Context) bool { calls--; return calls > 0 }
	return opts
}

func posted(id string) func(*sessionTrace) bool {
	return func(trace *sessionTrace) bool { return len(trace.postsOf(id)) > 0 }
}

func exists(path string) func(*sessionTrace) bool {
	return func(*sessionTrace) bool { _, err := os.Stat(path); return err == nil }
}

func processIsRunning(t *testing.T, pid string) bool {
	n, err := strconv.Atoi(strings.TrimSpace(pid))
	require.NoError(t, err)
	process, err := os.FindProcess(n)
	return err == nil && process.Signal(syscall.Signal(0)) == nil
}

func TestSessionToolRunner_EachThreadHasItsOwnShell(t *testing.T) {
	steps := at(0).requiringAction(bashCall("c", "X=child; touch done", child)).
		at(0.3).emitCalls(bashCall("a", "until [ -e done ]; do sleep 0.01; done; printf ${X:-unset}", primary))
	eachOf(t, []int{1, 2, -1}, func(t *testing.T, limit int) {
		trace := runOnCurrentClock(t, steps, withShell(t, limit, 2))

		require.Equal(t, []string{"unset"}, trace.textsSent("a"))
	})
}

func TestSessionToolRunner_ResumedThreadKeepsItsShellBetweenCalls(t *testing.T) {
	steps := at(0).running(child).terminateThread().resumeTerminatedThread().emitCalls(bashCall("c", "X=kept", child)).requireAction(child).
		at(0.1).waitUntil(posted("c")).continueWithoutResults(child).emitCalls(bashCall("d", "printf ${X:-lost}", child))

	trace := runOnCurrentClock(t, steps, withShell(t, 2, 2))

	require.Equal(t, []string{"kept"}, trace.textsSent("d"))
}

func restartCall(id, thread string) fakeCall {
	return fakeCall{id: id, thread: thread, extra: event{"input": event{"restart": true}}}
}

const commandNotRun = "[This command did not run, because the shell is gone. Call bash with restart set to true to start a new one. " +
	"It starts in the original working directory, without the old shell's variables, activated environments and background jobs.]"

func TestSessionToolRunner_RestartReplacesOnlyTheShellOfTheCallsThread(t *testing.T) {
	eachOf(t, []string{"true", "exit"}, func(t *testing.T, end string) {
		before := bashCall("c", "X=stale; until [ -e set ]; do sleep 0.01; done; "+end, child)
		restart := restartCall("d", child)
		later := bashCall("e", "touch done; printf ${X:-fresh}", child)
		steps := at(0).requiringAction(before, restart, later).emitCalls(
			bashCall("a", "X=kept; touch set; until [ -e done ]; do sleep 0.01; done", primary), bashCall("b", "printf $X", primary))

		trace := runOnCurrentClock(t, steps, withShell(t, 2, 5))

		require.Equal(t, []string{"fresh"}, trace.textsSent("e"))
		require.Equal(t, []string{"kept"}, trace.textsSent("b"))
	})
}

func TestSessionToolRunner_InterruptedCommandStopsAndLaterCommandsDoNotRun(t *testing.T) {
	started := filepath.Join(t.TempDir(), "started")
	steps := at(0).requiringAction(bashCall("a", "X=kept; sleep 15 > '"+started+"'; X=finished", primary)).
		at(0.1).waitUntil(exists(started)).interrupt().startTurn(primary).
		emitCalls(bashCall("b", "X=ran", primary), bashCall("c", "printf ${X:-lost}", primary))
	opts, calls := withTools(newShell(t)).cancelledAt(30), 0
	opts.afterCall = func(context.Context) bool { calls++; return calls < 3 }

	trace := runOnCurrentClock(t, steps, opts)

	require.Equal(t, []string{stopped}, trace.textsSent("a"))
	require.Equal(t, []string{commandNotRun}, trace.textsSent("b"))
	require.Equal(t, []string{commandNotRun}, trace.textsSent("c"))
}

func TestSessionToolRunner_ShellOfAThreadIsClosedWhenTheThreadTerminates(t *testing.T) {
	waitForExit := "until [ -s pid ] && ! kill -0 $(cat pid) 2>/dev/null; do sleep 0.01; done; printf closed"
	steps := at(0).requiringAction(bashCall("c", "echo $$ > pid", child)).emitCalls(bashCall("a", waitForExit, primary)).
		at(0.1).waitUntil(posted("c")).terminateThread()

	trace := runOnCurrentClock(t, steps, withShell(t, 2, 2))

	require.Equal(t, []string{"closed"}, trace.textsSent("a"))
}

func TestSessionToolRunner_ResumedThreadIsRefusedUntilItRestartsItsShell(t *testing.T) {
	steps := at(0).requiringAction(bashCall("c", "X=stale", child)).at(1).terminateThread().at(1.5).resumeTerminatedThread().
		emitCalls(bashCall("d", "true", child), restartCall("e", child), bashCall("f", "printf ${X:-fresh}", child))

	trace := runOnCurrentClock(t, steps, withShell(t, 2, 4))

	require.Equal(t, commandNotRun, trace.textsSent("d")[0])
	require.Equal(t, "fresh", trace.textsSent("f")[0])
}

func TestSessionToolRunner_LaterRunnerOfTheSessionIsRefusedUntilItRestartsTheShell(t *testing.T) {
	shell := newShell(t)
	run := func(calls ...fakeCall) *sessionTrace {
		opts, left := withTools(shell).cancelledAt(30), len(calls)
		opts.afterCall = func(context.Context) bool { left--; return left > 0 }
		return runOnCurrentClock(t, at(0).requiringAction(calls...), opts)
	}

	run(bashCall("a", "true", primary))
	trace := run(bashCall("b", "true", primary), restartCall("c", primary), bashCall("d", "echo $$", primary))

	require.Equal(t, []string{commandNotRun}, trace.textsSent("b"))
	require.False(t, processIsRunning(t, trace.textsSent("d")[0]))
}

func TestSessionToolRunner_ShellOfATerminatedThreadStaysOpenUntilItsCallFinishes(t *testing.T) {
	started := filepath.Join(t.TempDir(), "started")
	steps := at(0).requiringAction(bashCall("c", "sleep 1 > '"+started+"'; printf finished", child)).
		at(0.1).waitUntil(exists(started)).terminateThread()

	trace := runOnCurrentClock(t, steps, withShell(t, 2, 1))

	require.Contains(t, resultJSON(onlyCall(t, trace)), "finished")
}

func TestSessionToolRunner_ShellOfAThreadIsClosedWhenIterationEnds(t *testing.T) {
	trace := runOnCurrentClock(t, at(0).requiringAction(bashCall("a", "echo $$", primary)), withShell(t, 1, 1))

	require.False(t, processIsRunning(t, trace.textsSent("a")[0]))
}

func TestSessionToolRunner_ClosingTheBashToolClosesTheShellOfAThread(t *testing.T) {
	shell := newShell(t)
	closeShellAndCheck := funcTool{"lookup", func(ctx context.Context, _ json.RawMessage) (blocks, error) {
		pid, _ := shell.Execute(ctx, json.RawMessage(`{"command":"echo $$"}`))
		agenttoolset.CloseAll([]anthropic.BetaTool{shell})
		return textBlocks(fmt.Sprint(processIsRunning(t, pid[0].OfText.Text))), nil
	}}
	opts := withTools(closeShellAndCheck).cancelledAt(30)
	opts.afterCall = closeOnTheFirstCall

	trace := runOnCurrentClock(t, at(0).requiringAction(customA), opts)

	require.Equal(t, []string{"false"}, trace.textsSent("a"))
}

func TestSessionToolRunner_CallRunsBeforeAnyIdleListsIt(t *testing.T) {
	type test struct {
		steps schedule
		fake  fakeOptions
	}
	each(t, map[string]test{
		"allowed":                     {steps: emitting(callA)},
		"allowed custom":              {steps: emitting(customA)},
		"subagent's custom":           {steps: emitting(customA.in(child))},
		"no permission in a subagent": {emitting(customA.in(child)), fakeOptions{hidesCustomPermissions: true}},
		"grader":                      {steps: emitting(callA.in(grader))},
	}, func(t *testing.T, c test) {
		trace := runSession(t, c.steps, runOptions{fakeOptions: c.fake})

		require.Equal(t, []string{"a@1"}, trace.startedAt())
	})
}

func TestSessionToolRunner_PrimaryThreadCallWithNoPermissionRunsWhenAnIdleListsIt(t *testing.T) {
	each(t, map[string]schedule{
		"thread idle":                       at(1).emitCalls(customA).at(2).requireAction(primary, "sevt_not_a_call"),
		"session idle":                      at(1).emitCalls(customA).lose(1).requireAction(primary).at(2).endTurn(child),
		"thread idle read before the call":  at(1).reorder().emitCalls(customA).at(2).requireAction(primary),
		"session idle read before the call": at(1).reorder().emitCalls(customA).lose(1).requireAction(primary).at(2).endTurn(child),
	}, func(t *testing.T, steps schedule) {
		trace := runSession(t, at(0).running(child).and(steps), runOptions{fakeOptions: fakeOptions{hidesCustomPermissions: true}})

		require.Equal(t, []string{"a@2"}, trace.startedAt())
	})
}

func TestSessionToolRunner_CustomCallWithNoPermissionRunsOnlyOnceAnIdleListsIt(t *testing.T) {
	each(t, map[string]event{"absent": nil, "null": {"evaluated_permission": nil}}, func(t *testing.T, extra event) {
		eachOf(t, []string{"enabled", ""}, func(t *testing.T, asyncTools string) {
			opts := withAsyncTools(asyncTools, 0)
			opts.hidesCustomPermissions = true
			call := customA
			call.extra = extra

			unlisted := runSession(t, emitting(call), opts)
			listed := runSession(t, emitting(call).at(5).requireAction(primary), opts)

			require.Empty(t, unlisted.yielded())
			require.Equal(t, []string{"a@5"}, listed.startedAt())
		})
	})
}

func TestSessionToolRunner_CustomCallThatNoIdleListedRunsAfterTheRetriesWereExhausted(t *testing.T) {
	trace := runSession(t, at(0).running(primary).emitCalls(customA).exhaustRetries(primary), runOptions{})

	require.True(t, onlyCall(t, trace).Posted)
}

func TestSessionToolRunner_ListedCallStillRunsAfterTheStatusChanges(t *testing.T) {
	each(t, map[string]schedule{
		"running":           at(1).resume(primary),
		"rescheduled":       at(1).reschedule(primary),
		"retries exhausted": at(1).exhaustRetries(primary),
		"listed again":      at(1).reschedule(primary).at(2).requireAction(primary),
	}, func(t *testing.T, then schedule) {
		steps := at(0).requiringAction(fakeCall{id: "x", name: "web_fetch", byServer: true}, aFor10s, customB).and(then)

		trace := runSession(t, steps, runOptions{})

		require.Equal(t, []string{"a@0", "b@10"}, trace.startedAt())
	})
}

func TestSessionToolRunner_ListedCallStillRunsAfterAnotherThreadListsItsOwnCalls(t *testing.T) {
	steps := at(0).running(child).emitCalls(fakeCall{id: "x", permission: "deny"}, aFor10s, customB).requireAction(primary).
		at(1).resume(primary).
		at(2).emitCalls(fakeCall{id: "c", thread: child, permission: "ask"}).requireAction(child)

	trace := runSession(t, steps, runOptions{})

	require.Equal(t, []string{"a@0", "b@10"}, trace.startedAt())
}

func TestSessionToolRunner_CallThatNeedsNoClientIsNeitherRunNorYielded(t *testing.T) {
	each(t, inHistoryOrLive, func(t *testing.T, now float64) {
		each(t, map[string]fakeCall{
			"denied with no permission shown":             {id: "x", name: "lookup", custom: true, permission: "deny"},
			"unknown and denied with no permission shown": {id: "x", name: "no_such_tool", custom: true, permission: "deny"},
			"mcp": {id: "x", name: "lookup", byServer: true, extra: mcpCall},
		}, func(t *testing.T, call fakeCall) {
			trace := runSession(t, at(now).requiringAction(call, callA), runOptions{fakeOptions: fakeOptions{hidesCustomPermissions: true}})

			require.Equal(t, []string{"a"}, trace.yielded())
		})
	})
}

func TestSessionToolRunner_CallThatTheSessionStoppedWaitingOnIsNeitherRunNorYielded(t *testing.T) {
	type test struct {
		a, b fakeCall
		then schedule
	}
	movedOn := at(0).continueWithoutResults(primary)
	each(t, inHistoryOrLive, func(t *testing.T, now float64) {
		each(t, map[string]test{
			"has a result":                   {aFor10s, callB, at(0).sendResult("b").processInput(primary)},
			"custom has a result":            {aFor10s, customB, at(0).sendResult("b").processInput(primary)},
			"interrupted":                    {aFor10s, callB, at(0).interrupt()},
			"no result, end_turn":            {aFor10s, callB, movedOn.endTurn(primary)},
			"no result, refusal":             {aFor10s, callB, movedOn.endTurnWith(primary, "refusal")},
			"no result, budget_reached":      {aFor10s, callB, movedOn.endTurnWith(primary, "budget_reached")},
			"no result, unknown reason":      {aFor10s, callB, movedOn.endTurnWith(primary, "a_future_reason")},
			"subagent interrupted with all":  {childAFor10s, childB, at(0).interrupt()},
			"subagent interrupted":           {childAFor10s, childB, at(0).interruptThread(child)},
			"subagent terminated":            {childAFor10s, childB, at(0).terminateThread()},
			"subagent exhausted its retries": {childAFor10s, childB, at(0).exhaustRetries(child)},
			"subagent lists another call":    {childAFor10s, childB, at(0).continueWithoutResults(child).emitCalls(fakeCall{id: "c", thread: child}).requireAction(child)},
			"grader interrupted":             {fakeCall{id: "a", thread: grader, seconds: 10}, fakeCall{id: "b", thread: grader}, at(0).interrupt()},
		}, func(t *testing.T, c test) {
			trace := runSession(t, at(0).requiringAction(c.a, c.b).at(now).then(c.then), runOptions{})

			require.NotContains(t, trace.started(), "b")
			require.NotContains(t, trace.yielded(), "b")
		})
	})
}

func TestSessionToolRunner_CallResolvedBeforeItStartsIsNeitherRunNorYielded(t *testing.T) {
	readWithA := at(0).startTurn(primary).at(1).deliverInOneChunk().emitCalls(callA)
	each(t, map[string]schedule{
		"pending result":                    at(0).requiringAction(callA).sendResult("a"),
		"pending custom result":             at(0).requiringAction(customA).sendResult("a"),
		"allowed after it was resolved":     at(0).requiringAction(childAskA).at(1).interruptThread(child).at(2).confirm("a", "allow").at(3).closeStream("eof"),
		"interrupt read with it":            readWithA.interrupt(),
		"termination read with it":          readWithA.terminate(),
		"interrupt read with a custom call": at(0).startTurn(primary).at(1).deliverInOneChunk().emitCalls(customA).interrupt(),
		"end_turn, listed by no idle":       at(0).running(primary).emitCalls(customA).continueWithoutResults(primary).endTurn(primary),
	}, func(t *testing.T, steps schedule) {
		trace := runSession(t, steps, runOptions{})

		require.Empty(t, trace.started())
		require.Empty(t, trace.yielded())
	})
}

func TestSessionToolRunner_InterruptOfThePrimaryThreadLeavesASubagentsCallsToRun(t *testing.T) {
	each(t, inHistoryOrLive, func(t *testing.T, now float64) {
		steps := at(0).running(child).emitCalls(childAFor10s, childB).at(now).interruptThread(primary)

		trace := runSession(t, steps, runOptions{})

		require.Equal(t, []string{"a@0", "b@10"}, trace.startedAt())
	})
}

func TestSessionToolRunner_SubagentsCallRunsWhenItsThreadListsItAgain(t *testing.T) {
	each(t, inHistoryOrLive, func(t *testing.T, now float64) {
		steps := at(0).deliverInOneChunk().at(now).requiringAction(childA).exhaustRetries(child).at(5).requireAction(child)

		trace := runSession(t, steps, runOptions{})

		require.Equal(t, []string{"a@5"}, trace.startedAt())
	})
}

func TestSessionToolRunner_SubagentsCallRunsWhenAnIdleListsItAfterAnEarlyEndOfTurn(t *testing.T) {
	each(t, map[string]schedule{
		"session idle": at(0).requireAction(child).emitEarlyEndTurn().at(5).updateSessionStatus(),
		"thread idle":  at(0).emitEarlyEndTurn().startTurn(primary).at(5).requireAction(child),
	}, func(t *testing.T, then schedule) {
		trace := runSession(t, at(0).running(child).emitCalls(childA).endTurn(primary).and(then), runOptions{})

		require.Equal(t, []string{"a@5"}, trace.startedAt())
	})
}

func TestSessionToolRunner_SessionIdleThatLagsAnInterruptDoesNotRunASubagentsCall(t *testing.T) {
	steps := at(0).requiringAction(childA, childB).emitCalls(fakeCall{id: "c", seconds: 1}).requireAction(primary).exhaustRetries(child).
		at(0.5).lose(1).requireAction(child).
		at(2).interrupt()

	trace := runSession(t, steps, runOptions{})

	require.Equal(t, []string{"c"}, trace.started())
}

func TestSessionToolRunner_UnconfirmedCallRunsOnceItIsAllowed(t *testing.T) {
	each(t, map[string]fakeCall{
		"builtin":            askA,
		"custom":             customA.with("ask"),
		"unknown permission": callA.with("a_future_permission"),
	}, func(t *testing.T, call fakeCall) {
		each(t, map[string]schedule{"listed": at(1).requireAction(primary), "unlisted": at(1)}, func(t *testing.T, listing schedule) {
			steps := at(0).startTurn(primary).at(1).emitCalls(call).then(listing).at(5).confirm("a", "allow").processInput(primary)

			trace := runSession(t, steps, runOptions{})

			require.Equal(t, []string{"a@5"}, trace.startedAt())
			require.Equal(t, "allow", onlyCall(t, trace).Confirmation)
		})
	})
}

func TestSessionToolRunner_UnconfirmedCallIsYieldedAsDeniedUnlessItIsAllowed(t *testing.T) {
	eachOf(t, []string{"deny", "a_future_result", ""}, func(t *testing.T, result string) {
		steps := at(0).requiringAction(askA).at(5).confirm("a", result).processInput(primary)

		trace := runSession(t, steps, runOptions{})

		require.Empty(t, trace.started())
		require.Equal(t, []string{"a@5"}, trace.yieldedAt())
		require.Equal(t, "deny", onlyCall(t, trace).Confirmation)
	})
}

func TestSessionToolRunner_UnconfirmedCallIsLoggedOnce(t *testing.T) {
	type test struct {
		steps schedule
		times int
	}
	each(t, map[string]test{
		"in the history":      {at(0).requiringAction(askA), 1},
		"on the stream":       {at(0).running(primary).at(1).emitCalls(askA), 1},
		"across a reconnect":  {at(0).requiringAction(askA).at(5).closeStream("eof"), 1},
		"already allowed":     {at(0).requiringAction(askA).confirm("a", "allow"), 0},
		"already interrupted": {at(0).requiringAction(askA).interrupt(), 0},
	}, func(t *testing.T, c test) {
		var logged bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&logged, nil))

		runSession(t, c.steps, runOptions{runner: anthropic.SessionToolRunnerOptions{Logger: logger}, until: 20})

		held := regexp.MustCompile(`msg="tool call awaiting confirmation; holding" .* tool=bash tool_use_id=a\n`)
		require.Len(t, held.FindAllString(logged.String(), -1), c.times)
	})
}

func TestSessionToolRunner_FirstOfTwoConfirmationsDecidesTheCall(t *testing.T) {
	type test struct {
		first, second string
		started       []string
	}
	eachOf(t, []test{{"allow", "deny", []string{"a"}}, {"deny", "allow", []string{}}}, func(t *testing.T, c test) {
		trace := runSession(t, at(0).requiringAction(askA).confirm("a", c.first).confirm("a", c.second), runOptions{})

		require.Equal(t, c.first, onlyCall(t, trace).Confirmation)
		require.Equal(t, c.started, trace.started())
	})
}

func TestSessionToolRunner_CallWithNothingToRunIsYieldedWithNoResultAndNothingIsPosted(t *testing.T) {
	type test struct {
		steps        schedule
		confirmation string
	}
	each(t, map[string]test{
		"unowned":              {at(0).requiringAction(unownedA), ""},
		"run by the server":    {at(0).requiringAction(fakeCall{id: "a", name: "web_fetch", byServer: true}, askB), ""},
		"unowned and allowed":  {at(0).requiringAction(fakeCall{id: "a", name: "other_clients_tool", permission: "ask"}).confirm("a", "allow"), "allow"},
		"denied by the user":   {at(0).requiringAction(askA).confirm("a", "deny"), "deny"},
		"denied by the server": {at(0).requiringAction(denyA, askB), "deny"},
	}, func(t *testing.T, c test) {
		trace := runSession(t, c.steps, runOptions{})

		call := onlyCall(t, trace)
		require.Equal(t, anthropic.DispatchedToolCall{ToolUse: call.ToolUse, ToolUseID: "a", Name: call.Name, Confirmation: c.confirmation}, call)
		require.Empty(t, trace.posts)
	})
}

func TestSessionToolRunner_DeniedCallIsYieldedOnceAlthoughTheSessionNoLongerWaitsOnIt(t *testing.T) {
	type test struct {
		steps   schedule
		yielded timeRange
	}
	denyAndEndTurn := at(0).confirm("a", "deny").processInput(primary).endTurn(primary)
	deniedInChild := at(0).requiringAction(childAskA).confirm("a", "deny")
	each(t, map[string]test{
		"by the user, in history":                  {at(0).requiringAction(askA).then(denyAndEndTurn), after(0)},
		"by the server, in history":                {at(0).requiringAction(denyA, callB).interrupt(), after(0)},
		"in a subagent that ended its turn":        {deniedInChild.processInput(child).endTurn(child), after(0)},
		"in a terminated subagent that runs again": {deniedInChild.terminateThread().at(5).resumeTerminatedThread(), after(5)},
		"after another thread terminated":          {at(0).running(child).terminateThread().emitCalls(denyA).interrupt(), after(0)},
		"during a reconnect":                       {at(0).requiringAction(askA).at(5).closeStream("eof").at(5.1).then(denyAndEndTurn), after(5, 0.5)},
		"by a confirmation that the stream lost":   {at(0).requiringAction(askA).at(5).lose(1).then(denyAndEndTurn).at(9).closeStream("eof"), after(9, 0.5)},
	}, func(t *testing.T, c test) {
		trace := runSession(t, c.steps.at(30).closeStream("eof"), runOptions{})

		require.Equal(t, "deny", onlyCall(t, trace).Confirmation)
		requireWithin(t, c.yielded, trace.yields[0].at)
	})
}

func TestSessionToolRunner_DeniedCallIsNotYieldedWhenItsThreadTerminatedItsResultCameFirstOrItIsAnMCPCall(t *testing.T) {
	each(t, map[string]schedule{
		"thread terminated":       at(0).requiringAction(childAskA).confirm("a", "deny").terminateThread(),
		"denied after its result": at(0).requiringAction(askA).interrupt().confirm("a", "deny"),
		"mcp":                     at(0).requiringAction(mcpAskA).at(1).confirm("a", "deny").processInput(primary),
	}, func(t *testing.T, steps schedule) {
		trace := runSession(t, steps, runOptions{})

		require.Empty(t, trace.yielded())
	})
}

func TestSessionToolRunner_CallsWithNothingToRunAreYieldedAtOnceWhileAToolRuns(t *testing.T) {
	unownedAsk := fakeCall{id: "unowned_ask", name: "other_clients_tool", permission: "ask"}
	unowned := fakeCall{id: "unowned", name: "other_clients_tool"}
	denied := fakeCall{id: "denied", name: "lookup", custom: true, permission: "deny"}
	steps := at(0).requiringAction(childAFor10s).
		at(1).emitCalls(unownedAsk, unowned, denied).requireAction(primary).
		at(2).confirm("unowned_ask", "allow").processInput(primary)

	trace := runSession(t, steps, runOptions{})

	require.Equal(t, []string{"unowned@1", "denied@1", "unowned_ask@2", "a@10"}, trace.yieldedAt())
}

func TestSessionToolRunner_UnownedCallWithNoPermissionIsYieldedWhenAnIdleListsIt(t *testing.T) {
	trace := runSession(t, emitting(appsA).at(5).requireAction(primary), runOptions{fakeOptions: fakeOptions{hidesCustomPermissions: true}})

	require.Equal(t, []string{"a@5"}, trace.yieldedAt())
}

var (
	appsA    = fakeCall{id: "a", name: "other_clients_tool", custom: true}
	serversA = fakeCall{id: "a", name: "web_fetch", byServer: true}
	mcpAskA  = fakeCall{id: "a", name: "lookup", byServer: true, permission: "ask", extra: mcpCall}
)

func TestSessionToolRunner_CallWaitsForTheAnswerToAnEarlierCallOfItsThread(t *testing.T) {
	type test struct {
		earlier fakeCall
		answer  schedule
		started []string
	}
	each(t, map[string]test{
		"allowed":            {askA, at(5).confirm("a", "allow"), []string{"a@5", "b@5"}},
		"denied":             {askA, at(5).confirm("a", "deny"), []string{"b@5"}},
		"unknown permission": {askA.with("a_future_one"), at(5).confirm("a", "deny"), []string{"b@5"}},
	}, func(t *testing.T, c test) {
		eachOf(t, []string{primary, child}, func(t *testing.T, thread string) {
			each(t, inHistoryOrLive, func(t *testing.T, now float64) {
				steps := at(now).requiringAction(c.earlier.in(thread), callB.in(thread)).and(c.answer.processInput(thread))

				trace := runSession(t, steps, runOptions{})

				require.Equal(t, c.started, trace.startedAt())
			})
		})
	})
}

func TestSessionToolRunner_CallWaitsForASignOfADenialThatTheStreamLost(t *testing.T) {
	type test struct {
		thread  string
		lost    int
		sign    schedule
		started timeRange
	}
	each(t, map[string]test{
		"result":             {primary, 1, at(5), after(5)},
		"idle":               {primary, 2, at(7).requireAction(primary), after(7)},
		"reconnect":          {primary, 2, at(7).closeStream("eof"), after(7, 0.5)},
		"idle of a subagent": {child, 1, at(7).requireAction(child), after(7)},
	}, func(t *testing.T, c test) {
		steps := at(1).running(c.thread).emitCalls(askA.in(c.thread), callB.in(c.thread)).
			at(5).lose(c.lost).confirm("a", "deny").processInput(c.thread)

		trace := runSession(t, steps.and(c.sign), runOptions{})

		require.Equal(t, []string{"b"}, trace.started())
		requireWithin(t, c.started, trace.starts[0].at)
	})
}

func TestSessionToolRunner_CallDoesNotWaitForAnEarlierCallThatTheRunnerDoesNotRun(t *testing.T) {
	each(t, map[string]fakeCall{
		"built-in call of another client":    unownedA,
		"unconfirmed call of another client": unownedA.with("ask"),
		"custom call of another client":      appsA,
		"run by the server":                  serversA,
		"unconfirmed, run by the server":     serversA.with("ask"),
		"mcp":                                mcpAskA.with("allow"),
		"unconfirmed mcp":                    mcpAskA,
	}, func(t *testing.T, earlier fakeCall) {
		eachOf(t, []string{primary, child}, func(t *testing.T, thread string) {
			each(t, inHistoryOrLive, func(t *testing.T, now float64) {
				calls := at(now).running(thread).emitCalls(earlier.in(thread), callB.in(thread))
				each(t, map[string]schedule{"listed": calls.requireAction(thread), "not listed": calls}, func(t *testing.T, steps schedule) {
					trace := runSession(t, steps, runOptions{})

					require.Equal(t, []string{atTenths(now, "b")}, trace.startedAt())
				})
			})
		})
	})
}

func TestSessionToolRunner_TurnEndsWhenTheServerHoldsItsResultsUntilTheRunnerHasPostedItsOwn(t *testing.T) {
	type test struct {
		calls   []fakeCall
		started []string
	}
	webSearch := fakeCall{id: "x", name: "web_search", byServer: true}
	mcp := fakeCall{id: "x", name: "lookup", byServer: true, extra: mcpCall}
	each(t, map[string]test{
		"web search, bash":     {[]fakeCall{webSearch, callB}, []string{"b@1"}},
		"web search ask, bash": {[]fakeCall{webSearch.with("ask"), callB}, []string{"b@1"}},
		"mcp ask, bash":        {[]fakeCall{mcp.with("ask"), callB}, []string{"b@1"}},
		"bash, mcp, bash":      {[]fakeCall{callA, mcp, callB}, []string{"a@1", "b@1"}},
	}, func(t *testing.T, c test) {
		eachOf(t, []string{primary, child}, func(t *testing.T, thread string) {
			steps := at(0).running(thread).at(1).emitCalls(mapSlice(c.calls, func(call fakeCall) fakeCall { return call.in(thread) })...)
			if c.calls[0].permission == "ask" {
				steps = steps.requireAction(thread).at(3).confirm("x", "allow").processInput(thread)
			}
			steps = steps.at(5)
			for range c.started {
				steps = steps.processInput(thread)
			}

			trace := runSession(t, steps.writeServerResult(thread).endTurn(thread), runOptions{fakeOptions: fakeOptions{selfHosted: true}})

			require.Equal(t, c.started, trace.startedAt())
		})
	})
}

func TestSessionToolRunner_CallDoesNotWaitForACallThatIsNotAnEarlierUnansweredOneOfItsThread(t *testing.T) {
	turn := at(0).startTurn(primary).at(1)
	each(t, map[string]schedule{
		"denied":                            turn.emitCalls(denyA, callB),
		"later":                             turn.emitCalls(callB, askA),
		"of another thread":                 at(0).requiringAction(childAskA).at(1).emitCalls(callB),
		"of a thread with no status events": at(0).running(grader).at(1).emitCalls(askA.in(grader), callB.in(grader)),
		"with a result":                     at(0).running(child).emitCalls(askA).interruptThread(primary).at(1).startTurn(primary).emitCalls(callB),
		"of a turn that ended": at(0).requiringAction(askA).continueWithoutResults(primary).endTurn(primary).
			at(1).startTurn(primary).emitCalls(callB),
		"that its thread stopped waiting on": at(0).requiringAction(childAskA).interruptThread(child).at(1).startTurn(child).emitCalls(childB),
	}, func(t *testing.T, steps schedule) {
		trace := runSession(t, steps, runOptions{})

		require.Equal(t, []string{"b@1"}, trace.startedAt())
	})
}

func TestSessionToolRunner_CallRunsOnceAnIdleLeavesOutAnEarlierUnconfirmedCall(t *testing.T) {
	each(t, map[string]schedule{"read after the call": at(1), "read before the call": at(1).reorder()}, func(t *testing.T, order schedule) {
		steps := at(0).requiringAction(askA).at(1).continueWithoutResults(primary).then(order).emitCalls(callB).at(5).requireAction(primary)

		trace := runSession(t, steps, runOptions{})

		require.Equal(t, []string{"b@5"}, trace.startedAt())
	})
}

func TestSessionToolRunner_CallRunsOnceAnIdleLeavesOutAnEarlierRefusedCall(t *testing.T) {
	turn := at(0).startTurn(primary).at(1)
	each(t, map[string]schedule{
		"refused":           turn.emitCalls(customA.with("deny"), callB).at(5).requireAction(primary),
		"retries exhausted": turn.emitCalls(customA.with("deny"), callB).at(5).exhaustRetries(primary),
		"arrives first":     turn.reorder().emitCalls(customA.with("deny"), callB).at(5).requireAction(primary),
	}, func(t *testing.T, steps schedule) {
		trace := runSession(t, steps, runOptions{fakeOptions: fakeOptions{hidesCustomPermissions: true}})

		require.Equal(t, []string{"b@5"}, trace.startedAt())
	})
}

func TestSessionToolRunner_CallWaitsForAnEarlierCallThatWaitsForAnIdleToListIt(t *testing.T) {
	trace := runSession(t, emitting(customA, callB).at(5).requireAction(primary), runOptions{fakeOptions: fakeOptions{hidesCustomPermissions: true}})

	require.Equal(t, []string{"a@5", "b@5"}, trace.startedAt())
}

func TestSessionToolRunner_CallsWithNothingToRunAreYieldedBehindAnUnansweredCall(t *testing.T) {
	trace := runSession(t, at(0).requiringAction(askA, unownedB, fakeCall{id: "c", permission: "deny"}), runOptions{})

	require.Equal(t, []string{"b@0", "c@0"}, trace.yieldedAt())
}

func TestSessionToolRunner_CallBehindAnUnansweredCallDoesNotKeepTheRunnerFromStopping(t *testing.T) {
	trace := runSession(t, at(0).requiringAction(askA, callB).exhaustRetries(primary), idleFor(60))

	require.Empty(t, trace.starts)
	requireWithin(t, after(60, 0.5), trace.ended)
}

func withAsyncTools(asyncTools string, limit int) runOptions {
	opts := concurrent(limit)
	opts.asyncTools = asyncTools
	return opts
}

func emitting(calls ...fakeCall) schedule {
	return at(0).running(calls[0].withDefaults().thread).at(1).emitCalls(calls...)
}

func named(id, name, thread string) fakeCall { return fakeCall{id: id, name: name, thread: thread} }

func TestSessionToolRunner_CallsOfAThreadOverlapOnlyWithAsyncTools(t *testing.T) {
	type test struct {
		steps              schedule
		enabled, otherwise []string
	}
	allowingA := func(thread string) schedule {
		return emitting(askA.in(thread), named("b", "read", thread)).at(2).requireAction(thread).
			at(5).confirm("a", "allow").processInput(thread).processInput(thread)
	}
	each(t, map[string]test{
		"custom call":                         {emitting(customA), []string{"a@1"}, []string{"a@1"}},
		"call after a custom call":            {emitting(customA.for10s(), callB), []string{"a@1", "b@1"}, []string{"a@1", "b@11"}},
		"bash of two threads":                 {at(0).running(child).emitCalls(aFor10s).emitCalls(childB), []string{"a@0", "b@0"}, []string{"a@0", "b@0"}},
		"call after an unconfirmed call":      {allowingA(primary), []string{"b@1", "a@5"}, []string{"a@5", "b@5"}},
		"subagent's after an unconfirmed one": {allowingA(child), []string{"b@1", "a@5"}, []string{"a@5", "b@5"}},
		"two custom calls":                    {at(0).requiringAction(customA.for10s(), customB), []string{"a@0", "b@0"}, []string{"a@0", "b@10"}},
		"bash and a custom call":              {at(0).requiringAction(aFor10s, customB), []string{"a@0", "b@0"}, []string{"a@0", "b@10"}},
		"bash and read":                       {at(0).requiringAction(aFor10s, named("b", "read", primary)), []string{"a@0", "b@0"}, []string{"a@0", "b@10"}},
		"subagent's bash and write":           {at(0).requiringAction(childAFor10s, named("b", "write", child)), []string{"a@0", "b@0"}, []string{"a@0", "b@10"}},
		"running subagent's call before an end_turn": {
			at(0).running(child).emitCalls(childA).endTurn(primary).emitEarlyEndTurn().at(5).requireAction(child), []string{"a@5"}, []string{"a@5"},
		},
	}, func(t *testing.T, c test) {
		eachEntry(t, map[string][]string{
			"enabled": c.enabled, "disabled": c.otherwise, "a_future_type": c.otherwise, "": c.otherwise,
		}, func(t *testing.T, asyncTools string, want []string) {
			opts := withAsyncTools(asyncTools, -1)
			opts.skipDisabled = true

			trace := runSession(t, c.steps, opts)

			require.ElementsMatch(t, want, trace.startedAt())
		})
	})
}

func TestSessionToolRunner_AsyncToolsAddNoRequest(t *testing.T) {
	eachOf(t, []string{"enabled", "disabled"}, func(t *testing.T, asyncTools string) {
		trace := runSession(t, at(0).requiringAction(customA), withAsyncTools(asyncTools, 0).cancelledAt(10))

		require.Equal(t, []string{"stream", "get", "list", "send"}, trace.kinds())
	})
}

func TestSessionToolRunner_CallsThatShareAShellOrFilesRunOneAtATimeWithAsyncTools(t *testing.T) {
	each(t, map[string][2]fakeCall{
		"bash and bash":            {callA, callB},
		"write and edit":           {named("a", "write", primary), named("b", "edit", primary)},
		"subagent's bash and bash": {childA, childB},
		"grader's write and bash":  {named("a", "write", grader), named("b", "bash", grader)},
	}, func(t *testing.T, calls [2]fakeCall) {
		trace := runSession(t, at(0).requiringAction(calls[0].for10s(), calls[1]), withAsyncTools("enabled", -1))

		require.Equal(t, []string{"a@0", "b@10"}, trace.startedAt())
	})
}

func TestSessionToolRunner_CallsStartOldestFirstWithinTheLimitWithAsyncTools(t *testing.T) {
	customC := fakeCall{id: "c", name: "lookup", custom: true}
	eachEntry(t, map[int][]string{0: {"a@0", "b@10", "c@20"}, 2: {"a@0", "b@0", "c@10"}}, func(t *testing.T, limit int, want []string) {
		trace := runSession(t, at(0).requiringAction(customA.for10s(), customB.for10s(), customC), withAsyncTools("enabled", limit))

		require.ElementsMatch(t, want, trace.startedAt())
	})
}

func TestSessionToolRunner_CallDoesNotWaitForAnEarlierCallOfABusyToolWithAsyncTools(t *testing.T) {
	trace := runSession(t, emitting(aFor10s, callB, named("c", "read", primary)), withAsyncTools("enabled", -1))

	require.ElementsMatch(t, []string{"a@1", "c@1", "b@11"}, trace.startedAt())
}

func TestSessionToolRunner_CustomCallFollowsItsPermissionBeforeAnyIdleWithAsyncTools(t *testing.T) {
	eachEntry(t, map[string][]string{"allow": {"a@1"}, "ask": {}, "deny": {}}, func(t *testing.T, permission string, want []string) {
		trace := runSession(t, emitting(customA.with(permission)), withAsyncTools("enabled", -1))

		require.Equal(t, want, trace.startedAt())
	})
}

func TestSessionToolRunner_OnlyTheCallThatTheServerClosesIsCancelled(t *testing.T) {
	type test struct {
		call   fakeCall
		result string
	}
	each(t, map[string]test{
		"user.custom_tool_result":             {customA, "user.custom_tool_result"},
		"agent.tool_result for a custom call": {customA, "agent.tool_result"},
		"agent.tool_result":                   {callA, "agent.tool_result"},
	}, func(t *testing.T, c test) {
		steps := at(0).requiringAction(c.call.for10s(), customB.for10s()).at(2).resume(primary).closeCall("a", c.result)

		trace := runSession(t, steps, withAsyncTools("enabled", -1))

		require.Equal(t, []string{"a@2"}, trace.cancelledAt())
	})
}

var subagentsCallClosedBy = map[string]fakeCall{"user.custom_tool_result": customA.in(child), "agent.tool_result": childA}

func TestSessionToolRunner_RunningSubagentsCallThatTheServerClosesIsCancelledAndPostedAsStopped(t *testing.T) {
	eachEntry(t, subagentsCallClosedBy, func(t *testing.T, result string, closed fakeCall) {
		opts := withAsyncTools("enabled", -1)
		opts.stopWhenCancelled = true

		trace := runSession(t, emitting(closed.for10s(), named("b", "read", child).for10s()).at(2).closeCall("a", result), opts)

		require.Equal(t, []string{"a@2"}, trace.cancelledAt())
		require.Len(t, trace.textsSent("a"), 1)
		require.Contains(t, trace.textsSent("a")[0], "was stopped")
		require.Equal(t, []string{"a@2", "b@11"}, trace.yieldedAt())
		require.True(t, trace.calls()[0].Posted)
	})
}

func TestSessionToolRunner_QueuedSubagentsCallThatTheServerClosesIsNeitherRunNorYielded(t *testing.T) {
	eachEntry(t, subagentsCallClosedBy, func(t *testing.T, result string, closed fakeCall) {
		each(t, map[string]schedule{
			"read on the stream":     at(2).closeCall("a", result),
			"read after a reconnect": at(2).lose(1).closeCall("a", result).at(3).closeStream("eof"),
		}, func(t *testing.T, closing schedule) {
			trace := runSession(t, emitting(childB.for10s(), closed).and(closing), withAsyncTools("enabled", 0))

			require.Equal(t, []string{"b"}, trace.started())
			require.Equal(t, []string{"b"}, trace.yielded())
		})
	})
}

func TestSessionToolRunner_InterruptCancelsEveryRunningCall(t *testing.T) {
	customC := fakeCall{id: "c", name: "lookup", custom: true, seconds: 10}

	trace := runSession(t, at(0).requiringAction(aFor10s, customB.for10s(), customC).at(2).interrupt(), withAsyncTools("enabled", -1))

	require.ElementsMatch(t, []string{"a@2", "b@2", "c@2"}, trace.cancelledAt())
}

func TestSessionToolRunner_QueuedCallDoesNotRunOnceItIsResolvedWithAsyncTools(t *testing.T) {
	each(t, map[string]schedule{
		"server closes it":          emitting(aFor10s, callB).at(2).closeCall("b", "agent.tool_result"),
		"subagent idles without it": emitting(childAFor10s, childB).at(2).lose(1).closeCall("b", "agent.tool_result").requireAction(child),
		"subagent terminates":       emitting(childAFor10s, childB).at(2).terminateThread(),
		"grader is interrupted":     emitting(aFor10s.in(grader), callB.in(grader)).at(2).interrupt(),
	}, func(t *testing.T, steps schedule) {
		trace := runSession(t, steps, withAsyncTools("enabled", -1))

		require.Equal(t, []string{"a"}, trace.started())
	})
}

func TestSessionToolRunner_TerminatedThreadIsCleanedUpOnceAllItsCallsHaveFinished(t *testing.T) {
	var cleanedUpAfter time.Duration
	opts := withAsyncTools("enabled", -1)
	opts.runner.Tools = []anthropic.BetaTool{
		funcTool{"bash", func(ctx context.Context, _ json.RawMessage) (blocks, error) {
			startedAt := time.Now()
			exitstack.FromContext(ctx).Push(func() { cleanedUpAfter = time.Since(startedAt) })
			time.Sleep(3 * time.Second)
			return nil, nil
		}},
		funcTool{"read", func(context.Context, json.RawMessage) (blocks, error) { time.Sleep(6 * time.Second); return nil, nil }},
	}

	runSession(t, emitting(childA, named("b", "read", child)).at(2).terminateThread(), opts)

	requireWithin(t, after(6), cleanedUpAfter.Seconds())
}

func document(source anthropic.BetaRequestDocumentBlockSourceUnionParam) blocks {
	return blocks{{OfDocument: &anthropic.BetaRequestDocumentBlockParam{Source: source}}}
}

var (
	toolReference   = blocks{{OfToolReference: &anthropic.BetaToolReferenceBlockParam{ToolName: "weather"}}}
	contentDocument = document(anthropic.BetaRequestDocumentBlockSourceUnionParam{
		OfContent: &anthropic.BetaContentBlockSourceParam{Content: anthropic.BetaContentBlockSourceContentUnionParam{OfString: anthropic.String("nested")}},
	})
)

func TestSessionToolRunner_ToolOutputIsPostedAsSessionContent(t *testing.T) {
	type test struct {
		returned blocks
		posted   string
	}
	searchResult := anthropic.BetaSearchResultBlockParam{Source: "https://example.com", Title: "hit", Content: []anthropic.BetaTextBlockParam{{Text: "snippet"}}}
	citedResult := searchResult
	citedResult.Citations.Enabled = anthropic.Bool(true)
	each(t, map[string]fakeCall{"builtin": callA, "custom": {id: "a", custom: true}}, func(t *testing.T, call fakeCall) {
		each(t, map[string]test{
			"text":                 {textBlocks("hello"), `[{"type":"text","text":"hello"}]`},
			"no blocks":            {nil, `[{"type":"text","text":"(no output)"}]`},
			"whitespace":           {textBlocks(" \n"), `[{"type":"text","text":" \n"}]`},
			"empty text and image": {append(textBlocks(""), imageBlocks("QUJD")...), `[{"type":"text","text":"(no output)"},{"type":"image","source":{"type":"base64","media_type":"image/png","data":"QUJD"}}]`},
			"pdf": {
				document(anthropic.BetaRequestDocumentBlockSourceUnionParam{OfBase64: &anthropic.BetaBase64PDFSourceParam{Data: "UERG"}}),
				`[{"type":"document","source":{"type":"base64","media_type":"application/pdf","data":"UERG"}}]`,
			},
			"text document": {
				document(anthropic.BetaRequestDocumentBlockSourceUnionParam{OfText: &anthropic.BetaPlainTextSourceParam{Data: "plain"}}),
				`[{"type":"document","source":{"type":"text","media_type":"text/plain","data":"plain"}}]`,
			},
			"search result": {
				blocks{{OfSearchResult: &searchResult}},
				`[{"type":"search_result","source":"https://example.com","title":"hit","content":[{"type":"text","text":"snippet"}],"citations":{"enabled":false}}]`,
			},
			"search result with citations": {
				blocks{{OfSearchResult: &citedResult}},
				`[{"type":"search_result","source":"https://example.com","title":"hit","content":[{"type":"text","text":"snippet"}],"citations":{"enabled":true}}]`,
			},
			"block that a session does not take":  {toolReference, toJSON([]event{{"type": "text", "text": toJSON(toolReference[0])}})},
			"source that a session does not take": {contentDocument, toJSON([]event{{"type": "text", "text": toJSON(contentDocument[0])}})},
		}, func(t *testing.T, c test) {
			trace := runSession(t, at(0).requiringAction(call), withTools(returning("bash", c.returned, nil)))

			require.False(t, onlyCall(t, trace).IsError)
			require.JSONEq(t, c.posted, toJSON(trace.posts[0].events[0]["content"]))
		})
	})
}

func TestSessionToolRunner_ToolThatFailsPostsAnErrorResult(t *testing.T) {
	eachEntry(t, map[string]string{"nope": "nope", "(no output)": ""}, func(t *testing.T, posted, message string) {
		tool := returning("bash", textBlocks("ignored"), errors.New(message))

		trace := runSession(t, at(0).requiringAction(callA), withTools(tool))

		require.True(t, onlyCall(t, trace).IsError)
		require.Equal(t, true, trace.posts[0].events[0]["is_error"])
		require.Equal(t, []string{posted}, trace.textsSent("a"))
	})
}

func TestSessionToolRunner_ToolGetsTheInputOfTheEvent(t *testing.T) {
	echo := funcTool{"bash", func(_ context.Context, input json.RawMessage) (blocks, error) { return textBlocks(string(input)), nil }}

	trace := runSession(t, at(0).requiringAction(fakeCall{id: "a", extra: event{"input": event{"x": 1}}}), withTools(echo))

	require.Equal(t, []string{`{"x":1}`}, trace.textsSent("a"))
}

func TestSessionToolRunner_InputThatCannotBeEncodedPostsAnErrorResult(t *testing.T) {
	call := fakeCall{id: "a", extra: event{"input": json.RawMessage(`{"x":1e999}`)}}

	trace := runSession(t, at(0).requiringAction(call), runOptions{})

	require.Empty(t, trace.started())
	require.True(t, onlyCall(t, trace).IsError)
	require.True(t, onlyCall(t, trace).Posted)
}

func TestSessionToolRunner_LastOfTwoToolsWithOneNameRuns(t *testing.T) {
	tools := withTools(returning("bash", textBlocks("first"), nil), returning("bash", textBlocks("last"), nil))

	trace := runSession(t, at(0).requiringAction(callA), tools)

	require.Equal(t, []string{"last"}, trace.textsSent("a"))
}

func TestSessionToolRunner_ToolThatRunsTooLongTimesOutWithAnErrorResult(t *testing.T) {
	eachEntry(t, map[time.Duration]string{0: "a@325", -1: "a@325", 7 * time.Second: "a@7"}, func(t *testing.T, timeout time.Duration, yielded string) {
		opts := runOptions{runner: anthropic.SessionToolRunnerOptions{ToolTimeout: timeout}}

		trace := runSession(t, at(0).requiringAction(fakeCall{id: "a", seconds: 500}), opts)

		require.Equal(t, []string{yielded}, trace.yieldedAt())
		require.True(t, onlyCall(t, trace).IsError)
		require.Equal(t, []string{timedOut}, trace.textsSent("a"))
	})
}

func TestSessionToolRunner_ToolIsNotTimedOutBeforeTheTimeoutOfTheBashTool(t *testing.T) {
	trace := runSession(t, at(0).requiringAction(fakeCall{id: "a", seconds: 295}), runOptions{})

	require.False(t, onlyCall(t, trace).IsError)
}

func TestSessionToolRunner_ContextOfARunningToolIsCancelledWhenItsResultIsNoLongerNeeded(t *testing.T) {
	each(t, map[string]schedule{
		"interrupted":                   at(0).requiringAction(aFor10s).at(1).interrupt(),
		"another client's result":       at(0).requiringAction(aFor10s).at(1).sendResult("a").processInput(primary),
		"subagent interrupted":          at(0).requiringAction(childAFor10s).at(1).interruptThread(child),
		"subagent lists another call":   at(0).requiringAction(childAFor10s).at(1).continueWithoutResults(child).emitCalls(fakeCall{id: "b", thread: child, permission: "ask"}).requireAction(child),
		"interrupt read on a reconnect": at(0).requiringAction(aFor10s).at(0.5).lose(9).interrupt().at(0.6).closeStream("eof"),
		"session terminated":            at(0).requiringAction(aFor10s).at(1).terminate(),
		"read refused":                  at(0).requiringAction(aFor10s).at(0.6).fail("stream", 401, 1).closeStream("eof"),
		"consumer cancelled":            at(0).requiringAction(aFor10s).at(1).cancelConsumer(),
	}, func(t *testing.T, steps schedule) {
		trace := runSession(t, steps, runOptions{stopWhenCancelled: true})

		require.Len(t, trace.cancels, 1)
		requireWithin(t, timeRange{0.85, 1.1}, trace.cancels[0].at)
		require.Equal(t, stopped, trace.textsSent("a")[0])
	})
}

func TestSessionToolRunner_ContextOfACustomToolIsCancelledByAnInterruptBeforeAnyIdle(t *testing.T) {
	eachOf(t, []string{"enabled", ""}, func(t *testing.T, asyncTools string) {
		opts := withAsyncTools(asyncTools, 0)
		opts.stopWhenCancelled = true

		trace := runSession(t, emitting(customA.for10s()).at(2).interrupt(), opts)

		require.Equal(t, []string{"a@2"}, trace.cancelledAt())
		require.True(t, onlyCall(t, trace).IsError)
		require.True(t, onlyCall(t, trace).Posted)
	})
}

func TestSessionToolRunner_CallOfATerminatedThreadStartsOnceTheThreadIsReadAsRunning(t *testing.T) {
	steps := at(0).running(child).at(1).terminateThread().at(2).lose(1).resumeTerminatedThread().emitCalls(childA).at(30).closeStream("eof")

	trace := runSession(t, steps, runOptions{})

	requireWithin(t, after(30, 0.5), trace.starts[0].at)
	require.True(t, onlyCall(t, trace).Posted)
}

func TestSessionToolRunner_OtherClientsCallOfATerminatedThreadIsNotYielded(t *testing.T) {
	unowned := fakeCall{id: "unowned", name: "other_clients_tool", thread: child}
	steps := at(0).running(child).at(1).terminateThread().at(2).lose(1).resumeTerminatedThread().emitCalls(unowned).at(3).terminate()

	require.Empty(t, runSession(t, steps, runOptions{}).yielded())
}

func TestSessionToolRunner_ResultOfACallWhoseThreadTerminatedIsNotPosted(t *testing.T) {
	trace := runSession(t, at(0).requiringAction(childAFor10s).at(1).terminateThread(), runOptions{stopWhenCancelled: true})

	require.Equal(t, []string{"a@1"}, trace.cancelledAt())
	require.Empty(t, trace.posts)
	require.False(t, onlyCall(t, trace).Posted)
	require.Contains(t, resultJSON(onlyCall(t, trace)), "was stopped")
}

func TestSessionToolRunner_ContextOfARunningToolIsNotCancelledWhileTheSessionAcceptsItsResult(t *testing.T) {
	each(t, map[string]schedule{
		"listed":                         at(0).running(child).emitCalls(childAFor10s).at(1).requireAction(child),
		"primary thread interrupted":     at(0).requiringAction(childAFor10s).at(1).interruptThread(primary),
		"early end of turn":              at(0).requiringAction(childAFor10s).endTurn(primary).at(1).emitEarlyEndTurn(),
		"retries exhausted":              at(0).requiringAction(aFor10s).at(1).exhaustRetries(primary),
		"subagent exhausted its retries": at(0).requiringAction(childAFor10s).at(1).exhaustRetries(child),
		"another thread terminated":      at(0).running(child).emitCalls(aFor10s).at(1).terminateThread(),
		"reconnect":                      at(0).requiringAction(aFor10s).at(1).closeStream("eof"),
	}, func(t *testing.T, steps schedule) {
		trace := runSession(t, steps, runOptions{})

		require.Equal(t, []string{"a"}, trace.started())
		require.Empty(t, trace.cancels)
	})
}

func TestSessionToolRunner_CallRunsWhenALateIdleThatOmitsItIsReadWithTheIdleThatListsIt(t *testing.T) {
	steps := at(0).running(child).emitCalls(fakeCall{id: "x", thread: child}).
		at(1).deliverInOneChunk().reorder().requireAction(child).lose(1).continueWithoutResults(child).emitCalls(childA).
		requireAction(child)

	trace := runSession(t, steps, runOptions{})

	require.Equal(t, []string{"ran a"}, trace.textsSent("a"))
}

func TestSessionToolRunner_OnlyTheContextOfTheResolvedCallIsCancelled(t *testing.T) {
	trace := runSession(t, cAndDThenAAndB.at(1).interruptThread(child), concurrent(2))

	require.Equal(t, []string{"c@1"}, trace.cancelledAt())
}

func TestSessionToolRunner_NextCallStartsWhenACancelledToolReturns(t *testing.T) {
	steps := at(0).requiringAction(aFor10s).at(1).interrupt().at(2).requiringAction(callB)

	trace := runSession(t, steps, runOptions{stopWhenCancelled: true})

	require.Equal(t, []string{"a@0", "b@2"}, trace.startedAt())
}

func TestSessionToolRunner_ToolIsAbandoned5SecondsAfterItsTimeout(t *testing.T) {
	type test struct {
		steps   schedule
		text    string
		yielded []string
		exited  float64
	}
	stuckOnA := funcTool{"bash", func(_ context.Context, input json.RawMessage) (blocks, error) {
		if strings.Contains(string(input), `"a"`) {
			time.Sleep(50 * time.Minute)
		}
		return textBlocks("done"), nil
	}}
	aAndB := at(0).requiringAction(callA, callB)
	each(t, map[string]test{
		"timed out":          {aAndB.at(400).terminate(), timedOut, []string{"a@330", "b@330"}, 400},
		"interrupted":        {at(0).requiringAction(callA).at(1).interrupt().at(2).requiringAction(callB).at(400).terminate(), stopped, []string{"a@330", "b@330"}, 400},
		"terminated":         {aAndB.at(200).terminate(), stopped, []string{"a@330"}, 330},
		"consumer cancelled": {aAndB.at(200).cancelConsumer(), stopped, []string{}, 330},
	}, func(t *testing.T, c test) {
		opts := withTools(stuckOnA)
		opts.runner.DrainTimeout = -1

		trace := runSession(t, c.steps, opts)

		require.Equal(t, c.text, trace.textsSent("a")[0])
		require.Equal(t, true, trace.posts[0].events[0]["is_error"])
		require.Equal(t, c.yielded, trace.yieldedAt())
		requireWithin(t, after(c.exited), trace.exited)
	})
}

func TestSessionToolRunner_ToolIsAbandoned150SecondsAfterTheRunnerStops(t *testing.T) {
	type test struct {
		text   string
		exited float64
	}
	each(t, map[string]schedule{
		"terminated":         at(10).terminate(),
		"read refused":       at(9.5).fail("stream", 401, 1).closeStream("eof"),
		"consumer cancelled": at(10).cancelConsumer(),
	}, func(t *testing.T, ending schedule) {
		eachEntry(t, map[float64]test{159: {"ran a", 159}, 161: {stopped, 160}}, func(t *testing.T, seconds float64, c test) {
			trace := runSession(t, at(0).requiringAction(fakeCall{id: "a", seconds: seconds}).and(ending), runOptions{})

			require.Equal(t, c.text, trace.textsSent("a")[0])
			requireWithin(t, timeRange{c.exited - 0.25, c.exited}, trace.exited)
		})
	})
}

func TestSessionToolRunner_AbandonedToolPostsNothingWhenItEndsLater(t *testing.T) {
	opts := withTools(funcTool{"bash", func(context.Context, json.RawMessage) (blocks, error) {
		time.Sleep(10 * time.Second)
		return textBlocks("done"), nil
	}})
	opts.runner.ToolTimeout = 2 * time.Second

	trace := runSession(t, at(0).requiringAction(callA).at(1).interrupt(), opts)

	require.Equal(t, []string{stopped}, trace.textsSent("a"))
}

func TestSessionToolRunner_ToolTimesOutUnlessItWasCancelledBeforeItsTimeout(t *testing.T) {
	eachEntry(t, map[float64]string{6: stopped, 9: timedOut}, func(t *testing.T, cancelledAt float64, text string) {
		opts := runOptions{runner: anthropic.SessionToolRunnerOptions{ToolTimeout: 7 * time.Second}}

		trace := runSession(t, at(0).requiringAction(aFor10s).at(cancelledAt).interrupt(), opts)

		require.Equal(t, []string{text}, trace.textsSent("a"))
	})
}

func untilASecondHasPassed(ctx context.Context, client anthropic.Client, opts anthropic.SessionToolRunnerOptions) callIterator {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	context.AfterFunc(ctx, cancel)
	return newToolRunner(ctx, client, opts)
}

func TestSessionToolRunner_ToolStoppedByTheDeadlineOfTheConsumersContextHasNotTimedOut(t *testing.T) {
	opts := withTools(funcTool{"bash", func(ctx context.Context, _ json.RawMessage) (blocks, error) {
		<-ctx.Done()
		return textBlocks("partial"), nil
	}})
	opts.newRunner = untilASecondHasPassed

	trace := runSession(t, at(0).requiringAction(callA), opts)

	require.Equal(t, []string{"partial"}, trace.textsSent("a"))
}

func TestSessionToolRunner_ToolWithTheLongestTimeoutIsAwaited(t *testing.T) {
	opts := runOptions{runner: anthropic.SessionToolRunnerOptions{ToolTimeout: math.MaxInt64}}

	trace := runSession(t, at(0).requiringAction(aFor10s), opts)

	require.Equal(t, []string{"a@10"}, trace.yieldedAt())
}

func TestSessionToolRunner_CancelledToolIsAwaitedUntilItReturns(t *testing.T) {
	steps := at(0).requiringAction(fakeCall{id: "a", seconds: 300}).at(1).interrupt().at(2).requiringAction(callB)

	trace := runSession(t, steps, runOptions{})

	require.Equal(t, []string{"ran a"}, trace.textsSent("a"))
	require.Equal(t, []string{"a@0", "b@300"}, trace.startedAt())
}

type closableTool struct {
	anthropic.BetaTool
	closed *bool
}

func (c closableTool) Close() error { *c.closed = true; return nil }

func TestSessionToolRunner_ToolsAreNotClosed(t *testing.T) {
	closed := false

	runSession(t, at(0).requiringAction(callA).at(1).terminate(), withTools(closableTool{returning("bash", nil, nil), &closed}))

	require.False(t, closed)
}

func TestSessionToolRunner_FailedPostIsRetriedWithBackoff(t *testing.T) {
	eachOf(t, []int{408, 409, 429, 500, 503, reset}, func(t *testing.T, status int) {
		trace := runSession(t, at(0).requiringAction(callA).fail("send", status, 7), runOptions{})

		requireBackoffs(t, []float64{1, 2, 4, 8, 16, 30, 30}, trace.times("send"))
		require.True(t, onlyCall(t, trace).Posted)
	})
}

func TestSessionToolRunner_BackoffIsJittered(t *testing.T) {
	type test struct {
		kind    string
		backoff float64
	}
	eachOf(t, []test{{"send", 30}, {"stream", 10}}, func(t *testing.T, c test) {
		trace := runSession(t, at(0).requiringAction(callA).fail(c.kind, 503, 105), runOptions{until: 4000})

		attempts := trace.times(c.kind)
		require.InDelta(t, 0.75*c.backoff, (attempts[105]-attempts[5])/100, 0.1*c.backoff)
	})
}

func TestSessionToolRunner_FailedPostIsRetriedPastTheRetryWindowWhileTheRunnerIsAttached(t *testing.T) {
	trace := runSession(t, at(0).requiringAction(callA).fail("send", 503, 100), runOptions{until: 4000})

	require.True(t, onlyCall(t, trace).Posted)
}

func TestSessionToolRunner_PostThatTimesOutIsRetried(t *testing.T) {
	eachEntry(t, map[time.Duration]float64{0: 15, -1: 15, 12 * time.Second: 12}, func(t *testing.T, timeout time.Duration, failed float64) {
		opts := runOptions{runner: anthropic.SessionToolRunnerOptions{SendTimeout: timeout}}.withLatency(20, 0)

		trace := runSession(t, at(0).requiringAction(callA), opts)

		sends := trace.times("send")
		requireWithin(t, after(sends[0]+failed, 1), sends[1])
	})
}

func TestSessionToolRunner_EachAttemptToPostMayTakeTwiceAsLongUpTo240Seconds(t *testing.T) {
	eachEntry(t, map[time.Duration][]float64{0: {15, 30, 60, 120, 240, 240}, 300 * time.Second: {300, 300}}, func(t *testing.T, timeout time.Duration, limits []float64) {
		opts := runOptions{runner: anthropic.SessionToolRunnerOptions{SendTimeout: timeout}}.withLatency(0, 0).cancelledAt(2000)
		var got []float64
		opts.client = []option.RequestOption{option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
			if deadline, ok := req.Context().Deadline(); ok && req.Method == "POST" {
				got = append(got, time.Until(deadline).Seconds())
			}
			return next(req)
		})}

		runSession(t, at(0).requiringAction(callA).fail("send", 503, len(limits)-1), opts)

		require.Equal(t, limits, got)
	})
}

func TestSessionToolRunner_PostRefusedForAnotherReasonIsNotRepeatedAndTheNextCallRuns(t *testing.T) {
	eachOf(t, []int{401, 403, 404, 412, 422}, func(t *testing.T, status int) {
		trace := runSession(t, at(0).requiringAction(callA, callB).fail("send", status, 1), runOptions{})

		require.Equal(t, []int{status, 200}, trace.statuses("send"))
		require.Equal(t, []bool{false, true}, mapSlice(trace.calls(), func(c anthropic.DispatchedToolCall) bool { return c.Posted }))
	})
}

func TestSessionToolRunner_RefusedResultIsReplacedWithAnErrorResult(t *testing.T) {
	type test struct {
		call fakeCall
		want string
	}
	each(t, map[string]test{
		"invalid content": {fakeCall{id: "a", output: "empty_image"}, `{"type":"user.tool_result","tool_use_id":"a","is_error":true,
			"content":[{"type":"text","text":"The API refused the result of tool 'bash': anthropic: 400 Invalid content (path: /v1/sessions/sesn_1/events, type: error)"}]}`},
		"too large": {fakeCall{id: "a", name: "lookup", custom: true, output: "huge"}, `{"type":"user.custom_tool_result","custom_tool_use_id":"a","is_error":true,
			"content":[{"type":"text","text":"The API refused the result of tool 'lookup': anthropic: 413 Request is too large (path: /v1/sessions/sesn_1/events, type: error)"}]}`},
	}, func(t *testing.T, c test) {
		trace := runSession(t, at(0).requiringAction(c.call), runOptions{})

		require.Len(t, trace.posts, 2)
		require.JSONEq(t, "["+c.want+"]", toJSON(trace.posts[1].events))
		call := onlyCall(t, trace)
		require.JSONEq(t, c.want, resultJSON(call))
		require.True(t, call.IsError)
		require.True(t, call.Posted)
	})
}

func TestSessionToolRunner_RefusalThatIsNotJSONIsDescribedByItsBody(t *testing.T) {
	refused := false
	refuseFirstPost := option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		if req.Method != http.MethodPost || refused {
			return next(req)
		}
		refused = true
		return &http.Response{StatusCode: 413, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("<html>")), Request: req}, nil
	})

	trace := runSession(t, at(0).requiringAction(callA), runOptions{client: []option.RequestOption{refuseFirstPost}})

	require.Equal(t, []string{"The API refused the result of tool 'bash': anthropic: 413 <html> (path: /v1/sessions/sesn_1/events)"}, trace.textsSent("a"))
}

func TestSessionToolRunner_ErrorResultIsSentAtOnceAndRetriedWithTheBackoffOfALaterFailure(t *testing.T) {
	steps := at(0).requiringAction(callA).fail("send", 503, 2).fail("send", 400, 1).fail("send", 503, 1)

	trace := runSession(t, steps, runOptions{})

	requireBackoffs(t, []float64{1, 2, 0, 8}, trace.times("send"))
	require.Equal(t, trace.posts[3].events, trace.posts[4].events)
}

func TestSessionToolRunner_OriginalResultIsYieldedWhenTheErrorResultIsRefusedToo(t *testing.T) {
	trace := runSession(t, at(0).requiringAction(callA).fail("send", 400, 2), runOptions{})

	require.Len(t, trace.posts, 2)
	call := onlyCall(t, trace)
	require.JSONEq(t, toJSON(trace.posts[0].events[0]), resultJSON(call))
	require.False(t, call.IsError)
	require.False(t, call.Posted)
}

func TestSessionToolRunner_StoppingRunnerStopsRetryingAtTheEndOfTheRetryWindow(t *testing.T) {
	type test struct {
		stopAt      float64
		lastAttempt timeRange
		exited      float64
	}
	each(t, map[string]schedule{"terminated": at(0).terminate(), "cancelled": at(0).cancelConsumer()}, func(t *testing.T, stop schedule) {
		each(t, map[string]test{
			"stopped inside the window": {5, after(300), 300},
			"stopped after the window":  {400, timeRange{370, 400}, 400},
		}, func(t *testing.T, c test) {
			steps := at(0).requiringAction(callA).fail("send", 503, 100).at(c.stopAt).then(stop)

			trace := runSession(t, steps, runOptions{})

			requireWithin(t, c.lastAttempt, slices.Max(trace.times("send")))
			requireWithin(t, after(c.exited), trace.exited)
		})
	})
}

func TestSessionToolRunner_StoppingRunnerKeepsBackingOffInsideTheRetryWindow(t *testing.T) {
	trace := runSession(t, at(0).requiringAction(callA).fail("send", 503, 5).at(0.2).cancelConsumer(), runOptions{})

	requireBackoffs(t, []float64{1, 2, 4, 8, 16}, trace.times("send"))
}

func TestSessionToolRunner_CallIsYieldedAsNotPostedWhenTheRunnerStoppedRetrying(t *testing.T) {
	trace := runSession(t, at(0).requiringAction(callA).fail("send", 503, 100).at(5).terminate(), runOptions{})

	require.False(t, onlyCall(t, trace).Posted)
}

func TestSessionToolRunner_ErrorResultSharesTheRetryWindowOfTheRefusedResult(t *testing.T) {
	steps := at(0).requiringAction(callA).
		fail("send", 503, 3).fail("send", 400, 1).fail("send", 503, 100).
		at(0.2).cancelConsumer()

	trace := runSession(t, steps, runOptions{})

	requireWithin(t, after(300), trace.exited)
}

func TestSessionToolRunner_ConnectsByOpeningTheStreamThenReadingTheSessionAndTheHistory(t *testing.T) {
	trace := runSession(t, at(0).requiringAction(callA), runOptions{until: 10}.withLatency(0, 4))

	require.Equal(t, []string{"stream", "get", "list", "list", "send"}, trace.kinds())
}

var historyEventTypes = []string{
	"agent.tool_use", "agent.custom_tool_use", "agent.tool_result",
	"user.tool_result", "user.custom_tool_result", "user.tool_confirmation",
	"session.status_idle", "session.status_running", "session.status_rescheduled", "session.status_terminated",
	"session.thread_status_running", "session.thread_status_rescheduled", "session.thread_status_idle", "session.thread_status_terminated",
}

func TestSessionToolRunner_HistoryIsAskedForInPagesOf1000ToolAndStatusEvents(t *testing.T) {
	trace := runSession(t, endedTurn, runOptions{until: 10}.withLatency(0, 2))

	require.Equal(t, []url.Values{
		{"limit": {"1000"}, "types[]": historyEventTypes},
		{"limit": {"1000"}, "types[]": historyEventTypes, "page": {"2"}},
	}, mapSlice(trace.ofKind("list"), func(r tracedRequest) url.Values { return r.http.URL.Query() }))
}

func TestSessionToolRunner_RequestIsRetriedAsTheClientIsConfiguredTo(t *testing.T) {
	eachEntry(t, map[string][]string{
		"stream": {"0", "1", "0", "0", "0"},
		"get":    {"0", "0", "1", "0", "0"},
		"list":   {"0", "0", "0", "1", "0"},
		"send":   {"0", "0", "0", "0", "1"},
	}, func(t *testing.T, kind string, want []string) {
		opts := runOptions{client: []option.RequestOption{option.WithMaxRetries(1)}, until: 10}

		trace := runSession(t, at(0).requiringAction(callA).fail(kind, 503, 1), opts)

		require.Equal(t, want, trace.headers("x-stainless-retry-count"))
	})
}

func TestSessionToolRunner_FailedConnectionIsRetriedWithBackoffBeforeAnythingRuns(t *testing.T) {
	eachOf(t, []string{"stream", "get", "list"}, func(t *testing.T, kind string) {
		eachOf(t, []int{408, 409, 429, 500, reset}, func(t *testing.T, status int) {
			trace := runSession(t, at(0).fail(kind, status, 7).at(1).requiringAction(callA), runOptions{until: 100})

			opened := trace.times("stream")
			requireBackoffs(t, []float64{0.5, 1, 2, 4, 8, 10, 10}, opened)
			requireWithin(t, after(opened[7]), trace.starts[0].at)
		})
	})
}

func TestSessionToolRunner_StreamOfAFailedConnectionIsClosedBeforeTheBackoff(t *testing.T) {
	trace := runSession(t, at(0).fail("get", 503, 1), runOptions{until: 10})

	requireWithin(t, after(0), trace.closes[0])
}

func TestSessionToolRunner_BackoffStartsOverWhenTheStreamDeliversAnEvent(t *testing.T) {
	eachOf(t, []string{"eof", "error", "reset"}, func(t *testing.T, how string) {
		steps := at(1).closeStream(how).at(2).closeStream(how).at(4).closeStream(how).at(7).startTurn(primary).at(8).closeStream(how)

		trace := runSession(t, steps, runOptions{until: 20})

		requireTimes(t, []timeRange{after(0), after(1, 0.5), after(2, 1), after(4, 2), after(8, 0.5)}, trace.times("stream"))
	})
}

func TestSessionToolRunner_BackoffStartsOverWhenTheStreamDeliversAnEventThatTheHistoryHad(t *testing.T) {
	steps := at(0).fail("stream", 503, 2).at(7.6).startTurn(primary).at(20).closeStream("eof")

	trace := runSession(t, steps, runOptions{until: 25}.withLatency(2, 0))

	requireWithin(t, after(20, 0.5), trace.times("stream")[3])
}

func TestSessionToolRunner_NothingRunsFromAPartlyReadHistory(t *testing.T) {
	steps := at(0).requiringAction(callA).interrupt().fail("list", letThrough, 1).fail("list", 500, 1)

	trace := runSession(t, steps, runOptions{}.withLatency(0, 4))

	require.Empty(t, trace.started())
}

func TestSessionToolRunner_CallThatFinishesDuringAHistoryReadIsNotFollowedByACallFromItsFirstPages(t *testing.T) {
	steps := at(0).requiringAction(aFor10s, callB).at(7).interrupt().at(10).closeStream("eof")

	trace := runSession(t, steps, runOptions{}.withLatency(1, 3))

	require.Equal(t, []string{"a"}, trace.started())
}

// withReads answers the nth GET of the path, from 1, with respond unless that returns neither a response nor an error.
func (o runOptions) withReads(path string, respond func(n int, req *http.Request) (*http.Response, error)) runOptions {
	n := 0
	o.client = []option.RequestOption{option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		if req.Method == "GET" && strings.HasSuffix(req.URL.Path, path) {
			n++
			if res, err := respond(n, req); res != nil || err != nil {
				return res, err
			}
		}
		return next(req)
	})}
	return o
}

func TestSessionToolRunner_ReadsGetLongerLimitsUntilTheHistoryIsRead(t *testing.T) {
	eachOf(t, []string{"/events/stream", "/sesn_1", "/events"}, func(t *testing.T, path string) {
		var limits []float64
		opts := runOptions{until: 2000}.withReads(path, func(n int, req *http.Request) (*http.Response, error) {
			if n == 7 || n > 8 {
				return nil, nil
			}
			sentAt := time.Now()
			<-req.Context().Done()
			limits = append(limits, time.Since(sentAt).Seconds())
			return nil, req.Context().Err()
		})

		runSession(t, at(0).startTurn(primary).at(1000).closeStream("eof"), opts)

		require.Equal(t, []float64{15, 30, 60, 120, 240, 240, 15}, limits)
	})
}

func TestSessionToolRunner_EachReadHasALimitOfItsOwnAndTheOpenStreamHasNone(t *testing.T) {
	trace := runSession(t, at(0).requiringAction(aFor10s, callB), runOptions{until: 100}.withLatency(14, 4))

	require.Equal(t, []string{"stream", "get", "list", "list", "send", "send"}, trace.kinds())
}

func TestSessionToolRunner_UnreadableResponseReconnects(t *testing.T) {
	eachOf(t, []string{"/sesn_1", "/events"}, func(t *testing.T, path string) {
		eachEntry(t, map[string]string{"application/json": `{"data": [`, "text/html": "<html>"}, func(t *testing.T, contentType, body string) {
			opts := runOptions{}.withReads(path, func(n int, req *http.Request) (*http.Response, error) {
				if n != 2 {
					return nil, nil
				}
				return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {contentType}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
			})

			trace := runSession(t, at(0).requiringAction(aFor10s, callB).at(1).closeStream("eof"), opts)

			require.Empty(t, trace.cancelledAt())
			require.Equal(t, []string{"a@10", "b@10"}, trace.yieldedAt())
		})
	})
}

func TestSessionToolRunner_ReadRefusedPermanentlyEndsIterationWithItsError(t *testing.T) {
	each(t, map[string][]string{"stream": {"stream"}, "get": {"stream", "get"}, "list": {"stream", "get", "list"}}, func(t *testing.T, requests []string) {
		eachOf(t, []int{400, 401, 403, 404, 422}, func(t *testing.T, status int) {
			trace := runSession(t, at(0).requiringAction(callA).fail(requests[len(requests)-1], status, 1), runOptions{})

			requireWithin(t, after(0), trace.ended)
			require.Equal(t, requests, trace.kinds())
			var apiErr *anthropic.Error
			require.ErrorAs(t, trace.err, &apiErr)
			require.Equal(t, status, apiErr.StatusCode)
		})
	})
}

func TestSessionToolRunner_NoCallStartsWhileDisconnected(t *testing.T) {
	eachOf(t, []string{"stream", "get", "list"}, func(t *testing.T, kind string) {
		steps := at(0).requiringAction(aFor10s, callB).at(5).fail(kind, 503, 6).closeStream("eof")

		require.Equal(t, []string{"a"}, runSession(t, steps.at(6).interrupt(), runOptions{}).started())
		require.Equal(t, []string{"a", "b"}, runSession(t, steps, runOptions{}).started())
	})
}

func TestSessionToolRunner_CallThatTheStreamLostRunsAfterTheNextReconnect(t *testing.T) {
	steps := at(0).startTurn(primary).at(1).lose(1).emitCalls(callA).at(2).requireAction(primary).at(30).closeStream("eof")

	trace := runSession(t, steps, runOptions{})

	require.Equal(t, []string{"a"}, trace.started())
	requireWithin(t, after(30, 0.5), trace.starts[0].at)
}

func TestSessionToolRunner_HandledCallIsNotHandledAgainAfterAReconnect(t *testing.T) {
	each(t, map[string]fakeCall{"ran": callA, "unowned": unownedA, "denied": denyA}, func(t *testing.T, call fakeCall) {
		keepsTheThreadWaiting := fakeCall{id: "x", permission: "ask"}
		steps := at(0).requiringAction(call, keepsTheThreadWaiting).fail("send", 403, 1).at(5).closeStream("eof")

		trace := runSession(t, steps, runOptions{})

		require.Equal(t, []string{"a"}, trace.yielded())
	})
}

func TestSessionToolRunner_RepeatedEventsNeitherRunACallNorChangeTheStatus(t *testing.T) {
	steps := at(0).requiringAction(aFor10s).
		at(1).continueWithoutResults(primary).startTurn(child).
		at(2).emitCalls(childB).requireAction(child).
		at(3).interrupt().
		at(9).duplicate(9).closeStream("reset")

	trace := runSession(t, steps, idleFor(60).withLatency(0.5, 0))

	require.Equal(t, []string{"a"}, trace.started())
	requireWithin(t, after(73.5, 1), trace.ended)
}

func TestSessionToolRunner_ConfirmationThatArrivesBeforeItsCallDecidesIt(t *testing.T) {
	eachOf(t, []string{"allow", "deny"}, func(t *testing.T, result string) {
		steps := at(0).startTurn(primary).at(1).reorder().emitCalls(askA).confirm("a", result).processInput(primary)

		trace := runSession(t, steps, runOptions{})

		require.Equal(t, []string{"a@1"}, trace.yieldedAt())
		require.Equal(t, result, onlyCall(t, trace).Confirmation)
	})
}

func TestSessionToolRunner_CallsThatAnIdleListsBeforeTheyArriveRunInTheOrderOfTheirEvents(t *testing.T) {
	steps := at(0).requiringAction(fakeCall{id: "c", thread: child, seconds: 10}).
		at(1).reorder().emitCalls(callA, callB).at(2).requireAction(primary)

	trace := runSession(t, steps, runOptions{})

	require.Equal(t, []string{"c", "a", "b"}, trace.started())
}

func TestSessionToolRunner_CallWithNothingToRunIsYieldedWhenTheEventThatResolvesItIsReadWithIt(t *testing.T) {
	trace := runSession(t, at(0).startTurn(primary).at(1).deliverInOneChunk().emitCalls(unownedA).interrupt(), runOptions{})

	require.Equal(t, []string{"a"}, trace.yielded())
}

func TestSessionToolRunner_IterationEndsWhenTheSessionEnds(t *testing.T) {
	type test struct {
		end   schedule
		ended timeRange
	}
	each(t, map[string]test{
		"terminated": {at(1).terminate(), after(1)},
		"archived":   {at(1).archive(true), after(1)},
		"deleted":    {at(1).delete(true), after(1)},
		"archived with no event until the inactive stream closes": {at(1).archive(false), after(600, 0.5)},
	}, func(t *testing.T, c test) {
		trace := runSession(t, at(0).requiringAction(askA).and(c.end), idleFor(0))

		requireWithin(t, c.ended, trace.ended)
		require.ErrorIs(t, trace.err, anthropic.ErrSessionTerminated)
	})
}

func TestSessionToolRunner_IterationEndsWithNotFoundWhenTheSessionIsDeletedWithNoEvent(t *testing.T) {
	trace := runSession(t, at(0).requiringAction(askA).at(1).delete(false), idleFor(0))

	requireWithin(t, after(600, 0.5), trace.ended)
	var apiErr *anthropic.Error
	require.ErrorAs(t, trace.err, &apiErr)
	require.Equal(t, 404, apiErr.StatusCode)
}

func TestSessionToolRunner_NothingRunsAndIterationEndsAfterOneConnectionToAnEndedSession(t *testing.T) {
	type test struct {
		end      schedule
		requests []string
	}
	each(t, map[string]test{
		"terminated": {at(0).terminate(), []string{"stream", "get", "list"}},
		"archived":   {at(0).archive(true), []string{"stream", "get", "list"}},
		"deleted":    {at(0).delete(true), []string{"stream"}},
	}, func(t *testing.T, c test) {
		trace := runSession(t, at(0).requiringAction(callA, unownedB, fakeCall{id: "c", permission: "deny"}).and(c.end), runOptions{})

		requireWithin(t, after(0), trace.ended)
		require.Equal(t, c.requests, trace.kinds())
		require.Empty(t, trace.started())
		require.Empty(t, trace.yielded())
	})
}

func TestSessionToolRunner_NothingRunsWhenTheSessionEndsBetweenTheReadsOfAConnection(t *testing.T) {
	trace := runSession(t, at(0).requiringAction(callA).at(4).lose(2).terminate(), runOptions{}.withLatency(2, 0))

	require.Empty(t, trace.started())
	requireWithin(t, after(6), trace.ended)
}

func TestSessionToolRunner_RefusedReadIsReportedAfterTheRunningCallIsYielded(t *testing.T) {
	trace := runSession(t, at(0).requiringAction(aFor10s).at(6).fail("stream", 403, 1).closeStream("eof"), runOptions{})

	var refusal *anthropic.Error
	require.ErrorAs(t, trace.err, &refusal)
	require.Equal(t, []string{"a@10"}, trace.yieldedAt())
	requireWithin(t, after(10), trace.ended)
}

func TestSessionToolRunner_QueuedCallDoesNotStartWhenACallFinishesAsAReconnectStopsTheRun(t *testing.T) {
	each(t, map[string]schedule{"session ended": at(1).archive(false), "read refused": at(1).fail("list", 403, 1)}, func(t *testing.T, stop schedule) {
		// The reconnect's delay is random, so the tool returns when the second list request is sent.
		returningAtSecondList := func(ctx context.Context, client anthropic.Client, opts anthropic.SessionToolRunnerOptions) callIterator {
			listed := make(chan struct{}, 2)
			opts.Tools = []anthropic.BetaTool{funcTool{"bash", func(context.Context, json.RawMessage) (blocks, error) {
				<-listed
				<-listed
				return nil, nil
			}}}
			opts.RequestOptions = []option.RequestOption{option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
				if req.Method == http.MethodGet && strings.HasSuffix(req.URL.Path, "/events") {
					listed <- struct{}{}
				}
				return next(req)
			})}
			return newToolRunner(ctx, client, opts)
		}

		trace := runSession(t, at(0).requiringAction(callA, callB).and(stop.closeStream("eof")), runOptions{newRunner: returningAtSecondList})

		require.Equal(t, last(trace.times("list")), trace.times("send")[:1], "the post and the last read should happen at the same time")
		require.Equal(t, []string{"a"}, trace.yielded())
	})
}

func TestSessionToolRunner_RunningCallFinishesAndQueuedCallsNeverStartOnceStopping(t *testing.T) {
	each(t, map[string]stopAndYields{
		"session ended":      {at(6).archive(true), []string{"a"}},
		"read refused":       {at(6).fail("stream", 401, 1).closeStream("eof"), []string{"a"}},
		"consumer cancelled": {at(6).cancelConsumer(), []string{}},
	}, func(t *testing.T, c stopAndYields) {
		trace := runSession(t, at(0).requiringAction(aFor10s, callB).and(c.stop), runOptions{})

		require.Equal(t, []string{"a"}, trace.started())
		requireWithin(t, after(10), trace.times("send")[0])
		requireWithin(t, after(10), trace.exited)
		require.Equal(t, c.yielded, trace.yielded())
	})
}

func TestSessionToolRunner_OnlyTheRunningCallIsYieldedOnceAReconnectReadsThatTheSessionEnded(t *testing.T) {
	steps := at(0).requiringAction(childAFor10s).
		at(1).lose(9).emitCalls(unownedB).requireAction(primary).
		at(2).archive(false).closeStream("eof")

	trace := runSession(t, steps, runOptions{})

	require.Equal(t, []string{"a"}, trace.yielded())
}

func TestSessionToolRunner_StopsMaxIdleAfterTheTurnEndsIfALaterReadIsStillIdle(t *testing.T) {
	each(t, inHistoryOrLive, func(t *testing.T, now float64) {
		each(t, map[string]schedule{
			"end_turn":          at(0).endTurn(primary),
			"refusal":           at(0).endTurnWith(primary, "refusal"),
			"budget_reached":    at(0).endTurnWith(primary, "budget_reached"),
			"unknown reason":    at(0).endTurnWith(primary, "a_future_reason"),
			"retries_exhausted": at(0).exhaustRetries(primary),
		}, func(t *testing.T, end schedule) {
			trace := runSession(t, at(0).startTurn(primary).at(now).then(end), idleFor(30))

			require.Equal(t, []string{"stream", "get", "list", "stream", "get", "list"}, trace.kinds())
			requireWithin(t, after(now+30), trace.closes[0])
			requireWithin(t, after(now+30, 0.5), trace.ended)
			require.ErrorIs(t, trace.err, anthropic.ErrIdleTimeout)
		})
	})
}

func TestSessionToolRunner_MaxIdleIs60SecondsByDefault(t *testing.T) {
	trace := runSession(t, endedTurn, runOptions{})

	requireWithin(t, after(60, 0.5), trace.ended)
}

func TestSessionToolRunner_StaysAttachedToAnIdleSessionWhenMaxIdleIsNotPositive(t *testing.T) {
	eachOf(t, []float64{0, -1}, func(t *testing.T, disabled float64) {
		trace := runSession(t, endedTurn, idleFor(disabled).cancelledAt(2000))

		require.Equal(t, never, trace.ended)
	})
}

func TestSessionToolRunner_StaysAttachedWhileTheSessionMayStillNeedIt(t *testing.T) {
	each(t, map[string]schedule{
		"no events":                     at(0),
		"unowned call":                  at(0).requiringAction(unownedA),
		"new turn lost":                 endedTurn.at(30).lose(2).startTurn(primary),
		"unknown retrieved status":      endedTurn.at(30).setRetrievedStatus("of_the_future"),
		"unconfirmed call":              at(0).requiringAction(askA),
		"unconfirmed call listed again": at(0).requiringAction(askA).at(1).exhaustRetries(primary).at(5).requireAction(primary),
		"unknown status event and retrieved status": endedTurn.at(30).
			emitOtherEvent("session.status_of_the_future").setRetrievedStatus("of_the_future"),
		"unconfirmed call when a subagent ends": at(0).requiringAction(childA).
			at(1).interruptThread(child).emitCalls(askB).requireAction(primary).at(5).terminateThread(),
	}, func(t *testing.T, steps schedule) {
		trace := runSession(t, steps, idleFor(60).cancelledAt(2000))

		require.Equal(t, never, trace.ended)
	})
}

func TestSessionToolRunner_DoesNotCountDownWhileTheSessionRuns(t *testing.T) {
	each(t, map[string]schedule{
		"running":     endedTurn.at(30).startTurn(primary),
		"rescheduled": endedTurn.at(30).lose(1).startTurn(primary).at(31).reschedule(primary),
		"unknown":     endedTurn.at(30).emitOtherEvent("session.status_of_the_future"),
	}, func(t *testing.T, steps schedule) {
		trace := runSession(t, steps, idleFor(60).cancelledAt(500))

		require.Equal(t, []float64{0}, trace.times("stream"))
	})
}

type idleStop struct {
	steps schedule
	ended timeRange
}

func requireIdleStop(t *testing.T, c idleStop) {
	trace := runSession(t, c.steps, idleFor(60))

	requireWithin(t, c.ended, trace.ended)
}

func TestSessionToolRunner_CountdownStartsWhenTheLastCallHasFinished(t *testing.T) {
	each(t, map[string]idleStop{
		"interrupted call": {at(0).requiringAction(fakeCall{id: "a", seconds: 100}).at(1).interrupt(), after(160, 0.5)},
		"queued calls":     {at(0).requiringAction(aFor10s, fakeCall{id: "b", seconds: 100}).at(1).exhaustRetries(primary), after(170, 0.5)},
		"failing post":     {at(0).requiringAction(callA).fail("send", 503, 4).at(0.2).exhaustRetries(primary), after(60, 1, 2, 4, 8, 0.5)},
	}, requireIdleStop)
}

func TestSessionToolRunner_CountdownStartsWhenThePageWithTheIdleIsRead(t *testing.T) {
	steps := idleWhileASubagentRuns.emitCalls(unownedChildA).terminateThreadShown(false)

	trace := runSession(t, steps, idleFor(60).withLatency(2, 5))

	require.Equal(t, []string{"stream", "get", "list", "list"}, trace.kinds()[:4])
	requireWithin(t, after(66), trace.closes[0])
}

func TestSessionToolRunner_CountdownStartsOverAfterActivityOfTheSessionOrAThread(t *testing.T) {
	each(t, map[string]idleStop{
		"new turn":                 {endedTurn.at(30).startTurn(primary).at(40).endTurn(primary), after(100, 0.5)},
		"lost turn, once read":     {endedTurn.at(30).lose(9).startTurn(primary).at(40).endTurn(primary), after(120, 0.5, 1)},
		"subagent terminated":      {at(0).requiringAction(childA).interrupt().at(30).terminateThread(), after(90, 0.5)},
		"subagent's turn ended":    {idleWhileASubagentRuns.at(90).endTurn(child), after(150, 0.5)},
		"subagent requires action": {idleWhileASubagentRuns.at(20).emitCalls(unownedChildA).at(30).requireAction(child), after(90, 0.5)},
		"lost idle, older than a thread's": {
			at(0).running(child).at(1).lose(4).interrupt().at(2).terminateThread().at(30).closeStream("eof"),
			after(90, 0.5, 1),
		},
		"retrieved as running": {idleWhileASubagentRuns.at(30).closeStream("eof").at(40).terminateThreadShown(false), after(90, 0.5, 1)},
	}, requireIdleStop)
}

func TestSessionToolRunner_CountdownGoesOnThroughWhatGivesTheRunnerNothingToRun(t *testing.T) {
	each(t, map[string]idleStop{
		"session updated": {endedTurn.at(30).emitOtherEvent("session.updated"), after(60, 0.5)},
		"pending message": {endedTurn.at(30).sendMessage(), after(60, 0.5)},
		"interrupt":       {endedTurn.at(30).emitOtherEvent("user.interrupt"), after(60, 0.5)},
		"workflow event":  {endedTurn.at(30).emitOtherEvent("workflow_run.status_running"), after(60, 0.5)},
		"unknown event":   {endedTurn.at(30).emitOtherEvent("a.future_event"), after(60, 0.5)},
		"reconnect":       {endedTurn.at(30).closeStream("eof"), after(60, 1)},
		"duplicates":      {endedTurn.at(30).duplicate(9), after(60, 0.5)},
		"reconnect after an unknown status event": {
			endedTurn.at(30).emitOtherEvent("session.status_of_the_future").at(40).closeStream("eof"),
			after(60, 1),
		},
		"reordered events, listed in order": {
			at(0).requiringAction(childA).at(1).reorder().terminateThread().at(2).endTurn(primary).at(30).closeStream("eof"),
			after(62, 1),
		},
		"unowned call":    {at(0).requiringAction(unownedA).at(1).exhaustRetries(primary), after(61, 0.5)},
		"subagent's call": {idleWhileASubagentRuns.at(30).emitCalls(unownedChildA).at(31).terminateThreadShown(false), after(60, 0.5)},
		"call read together with its result": {
			idleWhileASubagentRuns.deliverInOneChunk().at(30).emitCalls(childA).sendResult("a").processInput(child).at(31).terminateThreadShown(false),
			after(60, 0.5),
		},
		"subagent running": {
			at(0).requiringAction(childA).exhaustRetries(primary).at(10).processInput(child).at(11).terminateThreadShown(false),
			after(60, 0.5),
		},
	}, requireIdleStop)
}

func TestSessionToolRunner_IdleStopWaitsForAConnectionThatSucceeds(t *testing.T) {
	each(t, map[string]idleStop{
		"last connection retried": {endedTurn.at(30).fail("stream", 503, 3), after(60, 0.5, 1, 2, 4)},
		"outage spans the end":    {endedTurn.at(59.5).fail("list", 503, 2).closeStream("eof"), after(59.5, 0.5, 1, 2)},
	}, requireIdleStop)
}

func TestSessionToolRunner_OnlyReadsThatBeganAfterTheCountdownEndedStopTheRunner(t *testing.T) {
	type test struct {
		closed    float64
		retrieved []timeRange
	}
	each(t, map[string]test{
		"began before": {60, []timeRange{after(2), after(62, 0.5), after(68, 0.5, 1)}},
		"began after":  {64, []timeRange{after(2), after(66, 0.5)}},
	}, func(t *testing.T, c test) {
		trace := runSession(t, endedTurn.at(c.closed).closeStream("eof"), idleFor(60).withLatency(2, 0))

		requireTimes(t, c.retrieved, trace.times("get"))
		require.ErrorIs(t, trace.err, anthropic.ErrIdleTimeout)
	})
}

func TestSessionToolRunner_CallMadeBetweenTheLastReadsBeforeAnIdleStopRuns(t *testing.T) {
	steps := idleWhileASubagentRuns.at(70).emitCalls(childA).requireAction(child)

	trace := runSession(t, steps, idleFor(60).withLatency(2, 0))

	require.Equal(t, []string{"a"}, trace.started())
}

func TestSessionToolRunner_CallThatReachesTheStreamDuringTheLastReadsDoesNotDelayTheIdleStop(t *testing.T) {
	steps := endedTurn.deliverInOneChunk().at(71.9).startTurn(primary).emitCalls(callA)

	trace := runSession(t, steps, idleFor(60).withLatency(2, 0))

	requireWithin(t, after(72, 0.5), trace.ended)
	require.Empty(t, trace.started())
}

func TestSessionToolRunner_ShortMaxIdleDoesNotReconnectWithoutBackoffWhileASubagentRuns(t *testing.T) {
	trace := runSession(t, idleWhileASubagentRuns, idleFor(1e-9).cancelledAt(30))

	requireBackoffs(t, []float64{0.5, 1, 2, 4, 8}, trace.times("stream")[:6])
}

func TestSessionToolRunner_NoCallStartsAfterTheOneThatTheConsumerClosesTheRunnerOn(t *testing.T) {
	type test struct {
		second  fakeCall
		started []string
	}
	each(t, inHistoryOrLive, func(t *testing.T, now float64) {
		each(t, map[string]test{"ran": {callB, []string{"a"}}, "unowned": {unownedB, []string{}}}, func(t *testing.T, c test) {
			trace := runSession(t, at(0).deliverInOneChunk().at(now).requiringAction(callA, c.second), runOptions{afterCall: closeOnTheFirstCall})

			require.Equal(t, c.started, trace.started())
		})
	})
}

func TestSessionToolRunner_QueuedCallsAreNotYieldedToACancelledConsumer(t *testing.T) {
	trace := runSession(t, at(0).requiringAction(callA, callB), runOptions{afterCall: blockUntilCancelled, until: 10})

	require.Equal(t, []string{"a"}, trace.yielded())
}

func TestSessionToolRunner_StopsWhileACancelledConsumerFinishesItsWork(t *testing.T) {
	busy := func(context.Context) bool { time.Sleep(500 * time.Second); return true }
	steps := at(0).requiringAction(callA, fakeCall{id: "b", seconds: 4}, fakeCall{id: "c"}).at(1).cancelConsumer().fail("send", 503, 100)

	trace := runSession(t, steps, runOptions{afterCall: busy})

	require.Equal(t, []string{"a", "b"}, trace.started())
	requireWithin(t, after(304), slices.Max(trace.times("send")))
}

func TestSessionToolRunner_CancellationDoesNotCutAPostShort(t *testing.T) {
	trace := runSession(t, at(0).requiringAction(callA).at(6.5).cancelConsumer(), runOptions{}.withLatency(2, 0))

	require.Equal(t, []int{200}, trace.statuses("send"))
	requireWithin(t, after(8), trace.exited)
}

func TestSessionToolRunner_CancellationDuringAConnectionAttemptEndsIterationAtOnce(t *testing.T) {
	each(t, map[string]float64{"backoff": 2.2, "stream": 3, "get": 5, "list": 7}, func(t *testing.T, now float64) {
		trace := runSession(t, at(0).fail("stream", 503, 1).at(now).cancelConsumer(), runOptions{}.withLatency(2, 0))

		require.Equal(t, now, trace.exited)
	})
}

func TestSessionToolRunner_CloseStopsPostingTheDrainTimeoutAfterTheToolReturned(t *testing.T) {
	type test struct {
		steps     schedule
		drainFrom float64
	}
	each(t, map[string]test{
		"running tool":                {at(0).requiringAction(fakeCall{id: "a", seconds: 70}), 70},
		"finished tool":               {at(0).requiringAction(callA), 5},
		"after the session has ended": {at(0).requiringAction(callA).at(1).terminate(), 5},
	}, func(t *testing.T, c test) {
		eachEntry(t, map[time.Duration]float64{-1: 30, 9 * time.Second: 9, 3 * time.Second: 3}, func(t *testing.T, timeout time.Duration, drain float64) {
			opts := runOptions{runner: anthropic.SessionToolRunnerOptions{DrainTimeout: timeout}}

			trace := runSession(t, at(0).fail("send", 503, 100).and(c.steps).at(5).cancelConsumer(), opts)

			requireWithin(t, after(c.drainFrom+drain), trace.exited)
			require.LessOrEqual(t, slices.Max(append(trace.times("send"), 0)), trace.exited)
		})
	})
}

func TestSessionToolRunner_DrainTimeoutDoesNotCutShortAPostOfARunnerThatStopsByItself(t *testing.T) {
	each(t, map[string]schedule{
		"session ended": at(6).terminate(),
		"read refused":  at(6).fail("list", 403, 1).closeStream("eof"),
	}, func(t *testing.T, stop schedule) {
		opts := runOptions{runner: anthropic.SessionToolRunnerOptions{DrainTimeout: time.Second}}

		trace := runSession(t, at(0).requiringAction(callA).fail("send", 503, 5).and(stop), opts)

		require.GreaterOrEqual(t, len(trace.times("send")), 6)
		require.Error(t, trace.err)
	})
}

func TestSessionToolRunner_NothingIsLoggedAsFailedForACancelledConsumerOrAnIdleStop(t *testing.T) {
	eachEntry(t, map[float64]error{0.5: nil, 1.5: nil, 2.5: nil, 5: nil, 1000: anthropic.ErrIdleTimeout}, func(t *testing.T, until float64, want error) {
		var logged bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&logged, &slog.HandlerOptions{Level: slog.LevelWarn}))
		opts := runOptions{runner: anthropic.SessionToolRunnerOptions{Logger: logger}, until: until}.withLatency(1, 0)

		trace := runSession(t, endedTurn, opts)

		require.Equal(t, want, trace.err)
		require.Empty(t, logged.String())
	})
}

func TestSessionToolRunner_EmptySessionIDIsAnError(t *testing.T) {
	session := newFakeSession(fakeOptions{})
	client := session.client()
	runner := client.Beta.Sessions.Events.NewToolRunner(t.Context(), "", anthropic.SessionToolRunnerOptions{})

	require.False(t, runner.Next())
	require.ErrorContains(t, runner.Err(), "session id")
	require.NoError(t, runner.Close())
	require.Empty(t, session.trace.requests)
}

func TestSessionToolRunner_ClosedRunnerSendsNoRequest(t *testing.T) {
	session := newFakeSession(fakeOptions{})
	runner := newToolRunner(t.Context(), session.client(), anthropic.SessionToolRunnerOptions{})

	require.NoError(t, runner.Close())
	require.NoError(t, runner.Close())

	require.False(t, runner.Next())
	require.NoError(t, runner.Err())
	require.Empty(t, session.trace.requests)
}

func TestSessionToolRunner_CurrentIsTheLastCallAfterIterationEnds(t *testing.T) {
	var runner callIterator
	keep := func(ctx context.Context, client anthropic.Client, opts anthropic.SessionToolRunnerOptions) callIterator {
		runner = newToolRunner(ctx, client, opts)
		return runner
	}

	runSession(t, at(0).requiringAction(callA).at(1).terminate(), runOptions{newRunner: keep})

	require.Equal(t, "a", runner.Current().ToolUseID)
}

func TestSessionToolRunner_AllYieldsTheCallsAndThenTheError(t *testing.T) {
	var ids []string
	var errs []error
	iterate := func(ctx context.Context, client anthropic.Client, opts anthropic.SessionToolRunnerOptions) callIterator {
		runner := anthropic.NewSessionToolRunner(ctx, client, "sesn_1", opts)
		for call, err := range runner.All() {
			ids, errs = append(ids, call.ToolUseID), append(errs, err)
		}
		return runner
	}

	runSession(t, at(0).requiringAction(callA).at(1).terminate(), runOptions{newRunner: iterate})

	require.Equal(t, []string{"a", ""}, ids)
	require.Equal(t, []error{nil, anthropic.ErrSessionTerminated}, errs)
}

func TestSessionToolRunner_AllLeavesTheRemainingCallsAfterABreak(t *testing.T) {
	takeOne := func(ctx context.Context, client anthropic.Client, opts anthropic.SessionToolRunnerOptions) callIterator {
		runner := anthropic.NewSessionToolRunner(ctx, client, "sesn_1", opts)
		for range runner.All() {
			break
		}
		return runner
	}

	trace := runSession(t, at(0).requiringAction(callA, callB), runOptions{newRunner: takeOne})

	require.Equal(t, []string{"b"}, trace.yielded())
}

func TestSessionToolRunner_EveryRequestHasTheHeader(t *testing.T) {
	type test struct {
		opts        []option.RequestOption
		name, value string
	}
	each(t, map[string]test{
		"client's credential": {nil, "authorization", "Bearer api_key"},
		"environment key":     {[]option.RequestOption{option.WithAuthToken("env_key")}, "authorization", "Bearer env_key"},
		"custom header":       {[]option.RequestOption{option.WithHeader("x-trace-id", "abc")}, "x-trace-id", "abc"},
		"helper":              {nil, "x-stainless-helper", "session-tool-runner"},
		"beta":                {nil, "anthropic-beta", "managed-agents-2026-04-01"},
	}, func(t *testing.T, c test) {
		opts := runOptions{runner: anthropic.SessionToolRunnerOptions{RequestOptions: c.opts}, until: 10}

		trace := runSession(t, at(0).requiringAction(callA), opts)

		require.Equal(t, slices.Repeat([]string{c.value}, 4), trace.headers(c.name))
	})
}

const (
	bashSpan = "anthropic.tool_use bash"
	sendSpan = "anthropic.sessions.events.send"
)

func runTraced(t *testing.T, steps schedule, opts runOptions, client ...option.RequestOption) *spanRecorder {
	recorder := newSpanRecorder()
	opts.client = append(client, option.WithTracerProvider(recorder))
	runSession(t, steps, opts.cancelledAt(20))
	return recorder
}

func spansNamed(recorder *spanRecorder, name string) []sdktrace.ReadOnlySpan {
	return filter(recorder.Spans(), func(s sdktrace.ReadOnlySpan) bool { return s.Name() == name })
}

func spanNamed(t *testing.T, recorder *spanRecorder, name string) sdktrace.ReadOnlySpan {
	t.Helper()
	spans := spansNamed(recorder, name)
	require.Len(t, spans, 1)
	return spans[0]
}

var contentMode = option.WithOpenTelemetryTracesContentMode(option.OpenTelemetryContentModeContent)

func TestSessionToolRunner_SpanHasTheToolsetNameOfTheEvent(t *testing.T) {
	recorder := runTraced(t, at(0).requiringAction(fakeCall{id: "a", extra: event{"toolset_name": "shell"}}), runOptions{})

	wantAttrs(t, spanNamed(t, recorder, bashSpan), map[string]any{"anthropic.toolset.name": "shell"})
}

func TestSessionToolRunner_CallRunsInASpanOfItsKind(t *testing.T) {
	eachEntry(t, map[string]bool{bashSpan: false, "anthropic.custom_tool_use bash": true}, func(t *testing.T, name string, custom bool) {
		recorder := runTraced(t, at(0).requiringAction(fakeCall{id: "a", custom: custom}), runOptions{})

		span := spanNamed(t, recorder, name)
		require.Equal(t, codes.Ok, span.Status().Code)
		wantAttrs(t, span, map[string]any{
			"gen_ai.tool.call.id": "a", "anthropic.session.id": "sesn_1", "gen_ai.tool.description": "Runs bash", "gen_ai.tool.call.arguments": nil,
		})
	})
}

func TestSessionToolRunner_SpanIsAChildOfTheApplicationsSpan(t *testing.T) {
	eachOf(t, []string{bashSpan, sendSpan, "anthropic.sessions.retrieve"}, func(t *testing.T, name string) {
		app := newSpanRecorder()
		inAppSpan := func(ctx context.Context, client anthropic.Client, opts anthropic.SessionToolRunnerOptions) callIterator {
			ctx, _ = app.Tracer("app").Start(ctx, "app")
			return newToolRunner(ctx, client, opts)
		}

		recorder := runTraced(t, at(0).requiringAction(callA), runOptions{newRunner: inAppSpan})

		require.Equal(t, app.Started()[0].SpanContext().SpanID(), spanNamed(t, recorder, name).Parent().SpanID())
	})
}

func TestSessionToolRunner_OnlyTheSpanOfASubagentsCallNamesItsThread(t *testing.T) {
	eachEntry(t, map[string]any{primary: nil, child: child}, func(t *testing.T, thread string, want any) {
		recorder := runTraced(t, at(0).requiringAction(fakeCall{id: "a", thread: thread}), runOptions{})

		wantAttrs(t, spanNamed(t, recorder, bashSpan), map[string]any{"anthropic.session.thread.id": want})
	})
}

func TestSessionToolRunner_SpanHasTheContentOfTheResultEventInContentMode(t *testing.T) {
	type test struct {
		tool     anthropic.BetaTool
		recorded string
	}
	each(t, map[string]test{
		"text":                {returning("bash", textBlocks("42"), nil), `[{"type":"text","text":"42"}]`},
		"empty text":          {returning("bash", textBlocks(""), nil), `[{"type":"text","text":"(no output)"}]`},
		"error":               {returning("bash", nil, errors.New("nope")), `[{"type":"text","text":"nope"}]`},
		"blocks sent as JSON": {returning("bash", slices.Concat(contentDocument, toolReference), nil), `[{"type":"document"},{"type":"tool_reference"}]`},
		"over the size limit": {returning("bash", textBlocks(strings.Repeat("x", 2<<20)), nil), `[]`},
	}, func(t *testing.T, c test) {
		call := fakeCall{id: "a", extra: event{"input": event{"x": 21}}}

		recorder := runTraced(t, at(0).requiringAction(call), withTools(c.tool), contentMode)

		span := spanNamed(t, recorder, bashSpan)
		wantJSON(t, span, "gen_ai.tool.call.arguments", `{"x":21}`)
		wantJSON(t, span, "anthropic.tool_result.content", c.recorded)
	})
}

func TestSessionToolRunner_SpanStatusTellsAFailedToolFromACancelledOne(t *testing.T) {
	type test struct {
		steps  schedule
		opts   runOptions
		status codes.Code
	}
	each(t, map[string]test{
		"failed":                             {at(0).requiringAction(fakeCall{id: "a", output: "fail"}), runOptions{}, codes.Error},
		"timed out":                          {at(0).requiringAction(aFor10s), runOptions{}, codes.Error},
		"interrupted":                        {at(0).requiringAction(aFor10s).at(1).interrupt(), runOptions{}, codes.Unset},
		"cancelled":                          {at(0).requiringAction(aFor10s).at(1).cancelConsumer(), runOptions{}, codes.Unset},
		"failed after it was interrupted":    {at(0).requiringAction(fakeCall{id: "a", seconds: 2, output: "fail"}).at(1).interrupt(), runOptions{}, codes.Unset},
		"stopped by the consumer's deadline": {at(0).requiringAction(aFor10s), runOptions{newRunner: untilASecondHasPassed}, codes.Unset},
	}, func(t *testing.T, c test) {
		c.opts.runner.ToolTimeout = 5 * time.Second

		recorder := runTraced(t, c.steps, c.opts)

		require.Equal(t, c.status, spanNamed(t, recorder, bashSpan).Status().Code)
	})
}

func TestSessionToolRunner_ConversationIDIsTheApplicationsOrElseTheCallsThread(t *testing.T) {
	type test struct {
		steps schedule
		opts  []option.RequestOption
		want  any
	}
	setByApplication := []option.RequestOption{option.WithOpenTelemetryConversationID("c")}
	eachOf(t, []string{bashSpan, sendSpan}, func(t *testing.T, name string) {
		each(t, map[string]test{
			"primary thread in history":         {at(0).requiringAction(callA), nil, primary},
			"primary thread on the stream":      {at(1).requiringAction(callA), nil, primary},
			"subagent":                          {at(0).requiringAction(childA), nil, child},
			"first thread event, not the last":  {at(0).running(child).emitCalls(callA).requireAction(primary).endTurn(child), nil, primary},
			"primary thread not known":          {at(1).lose(1).requiringAction(fakeCall{id: "a", seconds: 1}), nil, nil},
			"primary thread known by its idle":  {at(1).lose(1).requiringAction(askA).confirm("a", "allow").processInput(primary), nil, primary},
			"primary thread after a reconnect":  {at(1).lose(1).running(child).at(2).closeStream("eof").at(4).emitCalls(callA), nil, primary},
			"application's, for primary thread": {at(0).requiringAction(callA), setByApplication, "c"},
			"application's, for subagent":       {at(0).requiringAction(childA), setByApplication, "c"},
		}, func(t *testing.T, c test) {
			recorder := runTraced(t, c.steps, runOptions{runner: anthropic.SessionToolRunnerOptions{RequestOptions: c.opts}})

			wantAttrs(t, spanNamed(t, recorder, name), map[string]any{"gen_ai.conversation.id": c.want})
		})
	})
}

func TestSessionToolRunner_ResultsOfTwoThreadsAreEachSentInTheirOwnConversation(t *testing.T) {
	recorder := runTraced(t, at(0).running(child).emitCalls(callA).at(1).emitCalls(childB), runOptions{})

	sends := spansNamed(recorder, sendSpan)
	require.Len(t, sends, 2)
	wantAttrs(t, sends[0], map[string]any{"gen_ai.conversation.id": primary})
	wantAttrs(t, sends[1], map[string]any{"gen_ai.conversation.id": child})
}

func variantsNamed[Union any](part string) []string {
	var names []string
	for method := range reflect.TypeFor[Union]().NumMethod() {
		name := reflect.TypeFor[Union]().Method(method).Name
		if strings.HasPrefix(name, "As") && name != "AsAny" && strings.Contains(name, part) {
			names = append(names, name)
		}
	}
	return names
}

func TestSessionToolRunner_StopReasonsTrackGeneratedTypes(t *testing.T) {
	want := []string{"AsRequiresAction", "AsRetriesExhausted", "AsEndTurn", "AsBudgetReached", "AsRefusal"}
	const message = "Decide in sessionView.apply whether the session still waits on tool calls after the new stop reason, then list it here."

	require.ElementsMatch(t, want, variantsNamed[anthropic.BetaManagedAgentsSessionStatusIdleEventStopReasonUnion](""), message)
	require.ElementsMatch(t, want, variantsNamed[anthropic.BetaManagedAgentsSessionThreadStatusIdleEventStopReasonUnion](""), message)
}

func TestSessionToolRunner_ToolAndThreadStatusEventsTrackGeneratedTypes(t *testing.T) {
	const message = "Decide how sessionView.apply treats the new event, then list it here."

	require.ElementsMatch(t, []string{
		"AsAgentToolUse", "AsAgentCustomToolUse", "AsUserToolConfirmation",
		"AsAgentToolResult", "AsUserToolResult", "AsUserCustomToolResult",
		"AsAgentMCPToolUse", "AsAgentMCPToolResult",
	}, variantsNamed[anthropic.BetaManagedAgentsSessionEventUnion]("Tool"), message)
	require.ElementsMatch(t, []string{
		"AsSessionThreadStatusRunning", "AsSessionThreadStatusRescheduled", "AsSessionThreadStatusIdle", "AsSessionThreadStatusTerminated",
	}, variantsNamed[anthropic.BetaManagedAgentsSessionEventUnion]("ThreadStatus"), message)
}

func TestSessionToolRunner_AgentToolsetToolsTrackGeneratedTypes(t *testing.T) {
	require.ElementsMatch(t, []string{"AsBash", "AsEdit", "AsRead", "AsWrite", "AsGlob", "AsGrep", "AsWebFetch", "AsWebSearch"},
		variantsNamed[anthropic.BetaManagedAgentsAgentToolConfigUnion](""),
		"Decide in sessionView.concurrencyGroupOf whether the new tool changes files, then list it here.")
}

func TestSessionToolRunner_HistoryEventTypesTrackGeneratedTypes(t *testing.T) {
	union := reflect.TypeFor[anthropic.BetaManagedAgentsSessionEventUnion]()
	generated := mapSlice(variantsNamed[anthropic.BetaManagedAgentsSessionEventUnion](""), func(name string) string {
		method, _ := union.MethodByName(name)
		field, _ := method.Type.Out(0).FieldByName("Type")
		return field.Tag.Get("default")
	})
	toolOrStatus := regexp.MustCompile(`tool|^session\.(thread_)?status_`)
	serverSide := []string{"agent.mcp_tool_use", "agent.mcp_tool_result"}

	require.ElementsMatch(t, slices.Concat(historyEventTypes, serverSide), filter(generated, toolOrStatus.MatchString),
		"If sessionView.apply acts on the new event, add it to historyEventTypes in betasessiontoolrunner.go and in this file. Otherwise exclude it here.")
}
