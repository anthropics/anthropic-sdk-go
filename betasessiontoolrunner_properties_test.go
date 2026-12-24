package anthropic_test

import (
	"context"
	"encoding/json"
	"fmt"
	"iter"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"
)

const (
	// recoveryTime is the time after the last step for inactive streams to close, faults to run out and calls to finish.
	// It is a margin well above what schedules are likely to need, not a bound: enough slow calls and retries outlast it.
	recoveryTime = 6500.0
	startDelay   = 0.001
	toolTimeout  = 325.0
)

// evenly exists because SampledFrom favors the first options.
func evenly[T any](options ...T) *rapid.Generator[T] {
	return rapid.Map(rapid.Permutation(options), func(shuffled []T) T { return shuffled[0] })
}

var (
	toolsetCalls = rapid.Custom(func(t *rapid.T) fakeCall {
		return fakeCall{
			name:       evenly("bash", "bash", "bash", "read", "write", "edit").Draw(t, "name"),
			permission: evenly(append(slices.Repeat([]string{"allow"}, 6), "ask", "deny", "a_future_permission")...).Draw(t, "permission"),
			seconds:    evenly(3.0, 0, 1, 10, 30, 200, 400).Draw(t, "seconds"),
			output:     evenly("ok", "ok", "fail", "empty_image", "huge").Draw(t, "output"),
		}
	})
	otherCalls = evenly(append(slices.Repeat([]fakeCall{{name: "lookup", custom: true, seconds: 1}}, 4),
		fakeCall{name: "other_clients_tool", custom: true},
		fakeCall{name: "other_clients_tool", permission: "ask"},
		// The agent has no tool of this name, so the server refuses the call.
		fakeCall{name: "no_such_tool", custom: true, permission: "deny"},
		fakeCall{name: "lookup", custom: true, permission: "deny"},
		fakeCall{name: "web_fetch", byServer: true},
		fakeCall{name: "web_search", byServer: true, permission: "ask"},
		fakeCall{name: "lookup", byServer: true, permission: "ask", extra: mcpCall},
	)...)
)

// action has its call ids filled in when its time comes.
type action struct {
	name  string
	build func(t *rapid.T, f *fakeSession, calls []fakeCall) schedule
}

func fixed(schedules ...schedule) []action {
	return mapSlice(schedules, func(s schedule) action {
		return action{s.steps[0].String(), func(*rapid.T, *fakeSession, []fakeCall) schedule { return s }}
	})
}

func forEach[T any](options []T, build func(T) schedule) []action {
	return fixed(mapSlice(options, build)...)
}

func emitGeneratedCalls(thread string) action {
	return action{"emitCalls " + thread, func(t *rapid.T, f *fakeSession, calls []fakeCall) schedule {
		batch := make([]fakeCall, evenly(1, 2, 3, 4).Draw(t, "batch"))
		for n := range batch {
			batch[n] = evenly(calls...).Draw(t, "call")
			batch[n].id, batch[n].thread = fmt.Sprint("call_", len(f.callIDs)+n), thread
		}
		return at(0).emitCalls(batch...)
	}}
}

func onRecentCall(name string, build func(id string) schedule) action {
	return action{name, func(t *rapid.T, f *fakeSession, _ []fakeCall) schedule {
		recent := f.callIDs[max(0, len(f.callIDs)-4):]
		return build(evenly(append([]string{""}, recent...)...).Draw(t, "id"))
	}}
}

func confirmRecentCall(result string) action {
	return onRecentCall("confirm "+result, func(id string) schedule { return at(0).confirm(id, result) })
}

func closeRecentCall(customResultType string) action {
	return onRecentCall("closeCall "+customResultType, func(id string) schedule { return at(0).closeCall(id, customResultType) })
}

func failEach(kinds []string, statuses []int, times int, committed bool) []action {
	return slices.Concat(mapSlice(kinds, func(kind string) []action {
		return forEach(statuses, func(status int) schedule { return at(0).failCommitted(kind, status, times, committed) })
	})...)
}

var (
	threads      = []string{primary, primary, child, child, grader}
	requestKinds = []string{"stream", "list", "get", "send"}

	progress = slices.Concat(
		slices.Repeat(slices.Concat(
			mapSlice(threads, emitGeneratedCalls),
			forEach(threads, func(thread string) schedule { return at(0).requireAction(thread) }),
			forEach(threads, at(0).processInput),
		), 3),
		forEach(threads, at(0).startTurn), forEach(threads, at(0).resume),
		forEach(threads, at(0).writeServerResult), forEach(threads, at(0).endTurn),
		forEach(slices.Repeat([]string{child}, 4), at(0).startTurn),
		mapSlice([]string{"allow", "allow", "deny", "a_future_result"}, confirmRecentCall),
		[]action{onRecentCall("sendResult", at(0).sendResult)},
		mapSlice([]string{"user.custom_tool_result", "agent.tool_result"}, closeRecentCall),
	)
	unusualSteps = slices.Concat(
		mapSlice([]string{"", child, primary}, at(0).interruptThread),
		mapSlice(slices.Repeat([]string{primary, child}, 2), at(0).reschedule),
		mapSlice(slices.Repeat([]string{primary, child}, 4), at(0).exhaustRetries),
		mapSlice(slices.Repeat([]string{"refusal", "budget_reached", "a_future_stop_reason"}, 3),
			func(stopReason string) schedule { return at(0).endTurnWith(primary, stopReason) }),
		mapSlice([]bool{true, false}, at(0).terminateThreadShown),
		slices.Repeat([]schedule{at(0).resumeTerminatedThread()}, 4),
		mapSlice(slices.Repeat([]string{primary, child}, 3), at(0).continueWithoutResults),
		slices.Repeat([]schedule{at(0).emitEarlyEndTurn()}, 20),
		[]schedule{at(0).requireAction(primary, "sevt_not_a_call"), at(0).updateSessionStatus(), at(0).sendMessage()},
		mapSlice([]string{"", "", "a_future_status"}, at(0).setRetrievedStatus),
		mapSlice([]string{"session.updated", "user.interrupt", "session.status_of_the_future"}, at(0).emitOtherEvent),
	)
	publishedEndings = []schedule{at(0).terminate(), at(0).archive(true), at(0).delete(true)}
	endings          = append(slices.Clip(publishedEndings), at(0).archive(false), at(0).delete(false))
	reconnectSteps   = slices.Concat(mapSlice([]string{"eof", "error", "reset"}, at(0).closeStream), mapSlice([]int{1, 3, 6}, at(0).duplicate))
	faults           = slices.Concat(
		fixed(reconnectSteps...),
		forEach([]int{1, 2}, at(0).lose),
		fixed(at(0).reorder()),
		failEach(requestKinds, []int{503, reset}, 2, false),
		failEach([]string{"send"}, []int{503, reset}, 1, true),
		failEach([]string{"stream", "send", "send"}, []int{503}, 6, false),
		// Enough to reach the end of the retry window.
		failEach([]string{"send"}, []int{503}, 25, false),
	)
	rareSteps = slices.Concat(endings, []schedule{at(0).cancelConsumer()},
		mapSlice(requestKinds, func(kind string) schedule { return at(0).fail(kind, 403, 1) }))
	firstSteps = []schedule{
		at(0),
		at(0).running(child),
		at(0).running(child).exhaustRetries(primary),
		at(0).running(child).endTurn(primary).emitEarlyEndTurn(),
	}
)

func indexes(n int) []int {
	all := make([]int, n)
	for i := range all {
		all[i] = i
	}
	return all
}

func generateSchedule(t *rapid.T, kinds [][]action, gaps []float64) schedule {
	calls := append(rapid.SliceOfN(toolsetCalls, 6, 6).Draw(t, "toolset"), rapid.SliceOfN(otherCalls, 6, 6).Draw(t, "others")...)
	// Without some of the actions, a schedule stays longer in states that they would end.
	names := mapSlice(slices.Concat(kinds...), func(a action) string { return a.name })
	slices.Sort(names)
	names = slices.Compact(names)
	leftOut := rapid.Permutation(names).Draw(t, "left out")[:len(names)/3]

	candidates := func(f *fakeSession) iter.Seq[step] {
		return func(yield func(step) bool) {
			kind := kinds[evenly(indexes(len(kinds))...).Draw(t, "kind")]
			for _, i := range rapid.Permutation(indexes(len(kind))).Draw(t, "order") {
				if !slices.Contains(leftOut, kind[i].name) && !yield(kind[i].build(t, f, calls).steps[0]) {
					return
				}
			}
		}
	}

	s := firstSteps[evenly(indexes(len(firstSteps))...).Draw(t, "first steps")]
	inHistory := make([]float64, evenly(indexes(11)...).Draw(t, "in history"))
	for _, gap := range append(inHistory, rapid.SliceOfN(evenly(gaps...), 20, 40).Draw(t, "gaps")...) {
		s = schedule{s.now + gap, append(slices.Clip(s.steps), step{at: s.now + gap, candidates: candidates})}
	}
	return s
}

func generateEnding(t *rapid.T, now float64) schedule {
	s := at(now)
	for _, thread := range []string{primary, child} {
		queue := make([]fakeCall, evenly(0, 1, 2).Draw(t, "queued"))
		for n := range queue {
			queue[n] = fakeCall{id: fmt.Sprint("last_", n, "_", thread), thread: thread, seconds: 10}
		}
		if len(queue) > 0 {
			s = s.emitCalls(queue...)
		}
		s = s.requireAction(thread)
	}
	kinds := [][]schedule{unusualSteps, endings, rareSteps, {at(0).cancelConsumer()}}
	kind := kinds[evenly(indexes(len(kinds))...).Draw(t, "last kind")]
	return s.at(now + 5).then(kind[evenly(indexes(len(kind))...).Draw(t, "last")])
}

// generateReconnects leaves out what would delay a call, also by moving the time at which an inactive stream closes.
func generateReconnects(t *rapid.T, plain *sessionTrace) schedule {
	var added schedule
	for _, s := range plain.steps {
		delaysACall := slices.ContainsFunc(plain.starts, func(start timed[string]) bool {
			return s.at+10 <= start.at && math.Mod(start.at-s.at-10, streamInactivityLimit) <= 11
		})
		if rapid.Bool().Draw(t, "added") && !delaysACall {
			added = added.at(s.at + 10).then(reconnectSteps[evenly(indexes(len(reconnectSteps))...).Draw(t, "reconnect")])
		}
	}
	return added
}

type oracle struct {
	maxIdle, until              float64
	maxCalls                    int
	violations                  []string
	closed, readsAfterCountdown []*connection
}

func (o *oracle) check(f *fakeSession, holds bool, violation string, args ...any) {
	if !holds {
		o.violations = append(o.violations, fmt.Sprintf("%.4fs: ", f.now())+fmt.Sprintf(violation, args...))
	}
}

func (o *oracle) report() string { return strings.Join(o.violations, "\n") }

func wasGiven(f *fakeSession, ids ...string) bool {
	return f.view != nil && slices.ContainsFunc(ids, func(id string) bool { return f.view.delivered[id] })
}

func givenAmong(f *fakeSession, events []event) []event {
	return filter(events, func(ev event) bool { return wasGiven(f, id(ev)) })
}

func stoppingSince(f *fakeSession) float64 { return min(f.mustStopAt, f.trace.cancelled) }

func upToDate(f *fakeSession) bool {
	return f.view != nil && f.view.inOrder && !slices.ContainsFunc(f.log, func(ev event) bool {
		return !f.view.delivered[id(ev)] && !f.view.filteredOut[id(ev)]
	})
}

// permission is allow, deny or unconfirmed, as far as the runner was told.
func permission(f *fakeSession, state *callState) string {
	if oneOf(state.shownPermission, "", "allow") {
		return "allow"
	}
	known := givenAmong(f, state.confirmations)
	switch {
	case state.shownPermission != "deny" && len(known) == 0:
		return "unconfirmed"
	case state.shownPermission != "deny" && known[0]["result"] == "allow":
		return "allow"
	}
	return "deny"
}

// unhandled returns the calls that the runner knows to be waited on or denied and has not started or yielded, oldest first.
func unhandled(f *fakeSession) []*callState {
	handled := slices.Concat(f.trace.started(), f.trace.yielded())
	ids := filter(f.callIDs, func(id string) bool {
		return !slices.Contains(handled, id) && !f.calls[id].call.isMCP() && wasGiven(f, id) && (waitedOn(f, f.calls[id]) || denied(f, f.calls[id]))
	})
	return mapSlice(ids, func(id string) *callState { return f.calls[id] })
}

func waitedOn(f *fakeSession, state *callState) bool {
	return (state.shownPermission != "" || state.call.thread != primary || wasGiven(f, state.listedBy...)) &&
		!wasGiven(f, state.results...) && !waitEnded(f, state)
}

// denied reports whether the runner was told of a denial before any result, and not that the call's thread terminated.
func denied(f *fakeSession, state *callState) bool {
	if permission(f, state) != "deny" {
		return false
	}
	if !f.view.inOrder {
		return true
	}
	events := givenAmong(f, slices.Concat(f.log, f.pending))
	inputs := filter(events, func(ev event) bool { return target(ev) == state.call.id })
	statuses := types(filter(events, func(ev event) bool {
		return strings.HasPrefix(ev["type"].(string), "session.thread_status_") && ev["session_thread_id"] == state.call.thread
	}))
	beforeResult := state.shownPermission == "deny" || len(inputs) == 0 || !slices.Contains(state.results, id(inputs[0]))
	return beforeResult && !slices.Contains(last(statuses), "session.thread_status_terminated")
}

// The result of a call whose thread ever terminated may not be posted.
func wasTerminated(f *fakeSession, id string) bool {
	return slices.ContainsFunc(f.log, func(ev event) bool {
		return ev["type"] == "session.thread_status_terminated" && ev["session_thread_id"] == f.calls[id].call.thread
	})
}

func last[T any](items []T) []T { return items[max(0, len(items)-1):] }

// lastStatuses returns the last status event about the call that the runner was given, and the last one of a thread.
func lastStatuses(f *fakeSession, state *callState) (ofAny, ofThread []event) {
	events := filter(givenAmong(f, f.log), func(ev event) bool {
		return slices.Contains(state.listedBy, id(ev)) || slices.Contains(state.waitEndedBy, id(ev))
	})
	return last(events), last(filter(events, func(ev event) bool { return ev["session_thread_id"] != nil }))
}

func waitEnded(f *fakeSession, state *callState) bool {
	if f.view == nil || !f.view.inOrder {
		return false
	}
	ofAny, ofThread := lastStatuses(f, state)
	return slices.ContainsFunc(slices.Concat(ofAny, ofThread), func(ev event) bool { return slices.Contains(state.waitEndedBy, id(ev)) })
}

// resolved reports whether the runner was told that the session no longer accepts a result for the call.
func resolved(f *fakeSession, state *callState) bool {
	_, ofThread := lastStatuses(f, state)
	return wasGiven(f, state.results...) || slices.ContainsFunc(ofThread, func(ev event) bool {
		return slices.Contains(state.waitEndedBy, id(ev)) && stopReasonOf(ev)["type"] != "retries_exhausted"
	})
}

func runnable(f *fakeSession) []string {
	states := filter(unhandled(f), func(s *callState) bool {
		return oneOf(s.call.name, ownedTools...) && permission(f, s) == "allow" && !behindUnansweredCall(f, s)
	})
	return mapSlice(states, func(s *callState) string { return s.call.id })
}

func behindUnansweredCall(f *fakeSession, state *callState) bool {
	if f.view == nil || !f.view.inOrder || f.isAsync(state.call.thread) {
		return false
	}
	events := givenAmong(f, f.log)
	ids := mapSlice(events, id)
	listedAt := func(other *callState) int {
		return slices.Max(append(mapSlice(other.listedBy, func(idle string) int { return slices.Index(ids, idle) }), -1))
	}
	unanswered := func(other *callState) bool {
		if other.call.isMCP() || !oneOf(other.call.name, ownedTools...) || wasGiven(f, other.results...) || waitEnded(f, other) {
			return false
		}
		if !waitedOn(f, other) {
			return !slices.ContainsFunc(events[slices.Index(ids, other.call.id):], func(ev event) bool {
				return ev["type"] == "session.status_idle" && stopReasonOf(ev)["type"] != "requires_action"
			})
		}
		return permission(f, other) == "unconfirmed"
	}

	hasStatus := state.call.thread == primary || slices.ContainsFunc(events, func(ev event) bool {
		return strings.HasPrefix(ev["type"].(string), "session.thread_status_") && ev["session_thread_id"] == state.call.thread
	})
	return hasStatus && slices.ContainsFunc(f.callIDs[:slices.Index(f.callIDs, state.call.id)], func(earlier string) bool {
		other := f.calls[earlier]
		return other.call.thread == state.call.thread && slices.Contains(ids, earlier) && listedAt(other) >= listedAt(state) && unanswered(other)
	})
}

func (o *oracle) withinLimits(f *fakeSession, running []string, id string) bool {
	concurrencyGroupOf := func(id string) string {
		switch call := f.calls[id].call; {
		case !f.isAsync(call.thread):
			return call.thread
		case call.custom:
			return id
		case oneOf(call.name, "write", "edit"):
			return call.thread + " files"
		default:
			return call.thread + " " + call.name
		}
	}
	return len(running) < o.maxCalls && !slices.Contains(mapSlice(running, concurrencyGroupOf), concurrencyGroupOf(id))
}

// startable returns calls that start at the same instant, and so in any order.
func (o *oracle) startable(f *fakeSession, running []string) []string {
	var starting []string
	for _, id := range runnable(f) {
		if o.withinLimits(f, slices.Concat(running, starting), id) {
			starting = append(starting, id)
		}
	}
	return starting
}

func unposted(f *fakeSession) []string {
	return filter(unyielded(f), func(id string) bool {
		return !slices.ContainsFunc(last(f.trace.postsOf(id)), func(p tracedPost) bool { return p.status == 200 || isFatal(p.status) })
	})
}

func unyielded(f *fakeSession) []string {
	return filter(f.trace.started(), func(id string) bool { return !slices.Contains(f.trace.yielded(), id) })
}

func executing(f *fakeSession) []string {
	return values(filter(f.trace.starts, func(s timed[string]) bool {
		return f.now() < s.at+min(f.calls[s.value].call.seconds, toolTimeout) && !slices.Contains(values(f.trace.cancels), s.value)
	}))
}

func turnEndingIdle(events []event) int {
	for i, ev := range slices.Backward(events) {
		if strings.HasPrefix(ev["type"].(string), "session.status_") {
			if reason := stopReasonOf(ev)["type"]; reason != nil && reason != "requires_action" {
				return i
			}
			break
		}
	}
	return -1
}

func finishedAt(f *fakeSession) []float64 {
	ran := filter(f.trace.yields, func(y timed[anthropic.DispatchedToolCall]) bool { return resultJSON(y.value) != "null" })
	return mapSlice(ran, func(y timed[anthropic.DispatchedToolCall]) float64 { return y.at })
}

// countdownEnd assumes that the stream has been in order.
func (o *oracle) countdownEnd(f *fakeSession) float64 {
	events := givenAmong(f, f.log)
	idle := turnEndingIdle(events)
	if idle < 0 || o.maxIdle == 0 || len(unyielded(f)) > 0 {
		return never
	}
	activity := append(finishedAt(f), f.activeAt)
	for _, ev := range events[idle:] {
		if eventType := ev["type"].(string); strings.HasSuffix(eventType, "_idle") || strings.HasSuffix(eventType, "_terminated") {
			activity = append(activity, f.firstSeen[id(ev)])
		}
	}
	return slices.Max(activity) + o.maxIdle
}

func refusedOriginal(post, first tracedPost) bool {
	return (post.status == 400 || post.status == 413) && toJSON(post.events) == toJSON(first.events)
}

// nextAttempt returns when the runner may post again after posts, and whether it must.
func (o *oracle) nextAttempt(f *fakeSession, posts []tracedPost) (due timeRange, required bool) {
	latest := posts[len(posts)-1]
	failed := latest.at + f.latency + minLatency
	if refusedOriginal(latest, posts[0]) {
		return after(failed), true
	}
	if latest.status == 200 || isFatal(latest.status) {
		return after(never), false
	}
	retry, windowEnd := after(failed, min(math.Exp2(float64(len(posts)-1)), 30)), posts[0].at+300
	stopping := max(failed, stoppingSince(f))
	if stopping < windowEnd {
		return timeRange{min(retry.from, windowEnd), min(retry.to, windowEnd)}, true
	}
	return timeRange{retry.from, min(retry.to, stopping)}, retry.to <= stopping
}

func onTime(got float64, want timeRange) bool {
	return want.from-minLatency <= got && got <= want.to+minLatency
}

func (o *oracle) toolStarted(f *fakeSession, id string) {
	state := f.calls[id]
	allowed := state.call.permission == "allow" || len(state.confirmations) > 0 && state.confirmations[0]["result"] == "allow"
	o.check(f, allowed, "ran %s, which the server does not allow", id)
	o.check(f, slices.Contains(runnable(f), id), "ran %s, which is not waited on, owned and allowed", id)
	running := unposted(f)
	o.check(f, o.withinLimits(f, running, id), "ran %s outside the limits", id)
	o.check(f, stoppingSince(f) == never, "ran %s while stopping", id)
	o.check(f, slices.Contains(f.streams, f.view), "ran %s while disconnected", id)
	if readWhileStarting := f.now()-f.readAt < 0.99*startDelay; upToDate(f) && !readWhileStarting {
		o.check(f, slices.Contains(o.startable(f, running), id), "ran %s before an older call", id)
	}
}

func (o *oracle) toolCancelled(f *fakeSession, id string) {
	if f.view.inOrder && stoppingSince(f) == never {
		o.check(f, resolved(f, f.calls[id]), "cancelled %s, whose result the session accepts", id)
	}
}

func (o *oracle) yielded(f *fakeSession, call anthropic.DispatchedToolCall) {
	id, state := call.ToolUseID, f.calls[call.ToolUseID]
	known, confirmation := permission(f, state), ""
	if !oneOf(state.shownPermission, "", "allow") {
		confirmation = known
	}
	eventID := call.ToolUse.ID + call.CustomToolUse.ID
	o.check(f, eventID == id && call.Name == state.call.name && call.Custom == state.call.custom, "wrong event for %s", id)

	var result, yieldedResult event
	_ = json.Unmarshal([]byte(resultJSON(call)), &yieldedResult)
	var posted bool
	if posts := f.trace.postsOf(id); slices.Contains(unyielded(f), id) && len(posts) == 0 {
		o.check(f, wasTerminated(f, id), "did not post the result of %s", id)
		result = yieldedResult
	} else if slices.Contains(unyielded(f), id) {
		result = posts[0].events[0]
		if posted = posts[len(posts)-1].status == 200; posted {
			result = posts[len(posts)-1].events[0]
		}
	} else {
		o.check(f, slices.Contains(unhandled(f), state), "yielded %s, which is not waited on or was handled", id)
		o.check(f, f.mustStopAt == never, "yielded %s while stopping", id)
		unowned := known == "allow" && !oneOf(call.Name, ownedTools...)
		o.check(f, known == "deny" || unowned, "skipped %s, which is unconfirmed or should run", id)
	}
	got := toJSON([]any{yieldedResult, call.IsError, call.Posted, call.Confirmation})
	want := toJSON([]any{result, result["is_error"] == true, posted, confirmation})
	o.check(f, got == want, "yielded %.200s for %s instead of %.200s", got, id, want)
}

func (o *oracle) streamClosed(f *fakeSession, stream *connection) {
	o.closed = append(o.closed, stream)
	forTheCountdown := stream == f.view && !stream.ended && stoppingSince(f) == never
	if forTheCountdown && stream.inOrder {
		end := o.countdownEnd(f)
		o.check(f, onTime(f.now(), after(max(end, stream.listedAt))), "closed the stream, but the countdown ends at %g", end)
		if stream.retrievedAt >= end {
			o.readsAfterCountdown = append(o.readsAfterCountdown, stream)
		}
	}
}

func (o *oracle) beforeStep(f *fakeSession) {
	if stoppingSince(f) < never {
		stoppedJustNow := stoppingSince(f) == f.now()
		o.check(f, stoppedJustNow || len(executing(f)) == 0, "has not cancelled %v while stopping", executing(f))
		return
	}
	if slices.Contains(f.streams, f.view) && f.view.inOrder {
		o.check(f, f.now() <= o.countdownEnd(f)+minLatency, "read the stream past the countdown")
	}
	if !upToDate(f) {
		return
	}
	for _, state := range unhandled(f) {
		known := permission(f, state)
		waits := known == "unconfirmed" || known == "allow" && oneOf(state.call.name, ownedTools...)
		o.check(f, waits, "has not yielded %s", state.call.id)
	}
	for _, id := range executing(f) {
		o.check(f, !resolved(f, f.calls[id]), "has not cancelled %s", id)
	}
	if mayBeStarting := f.now()-slices.Max(append(finishedAt(f), f.readAt)) <= 2*startDelay; !mayBeStarting && slices.Contains(f.streams, f.view) {
		startable := o.startable(f, unyielded(f))
		o.check(f, len(startable) == 0, "has not started %v", startable)
	}
}

func (o *oracle) finished(f *fakeSession) {
	trace := &f.trace
	for _, id := range trace.started() {
		o.checkPosts(f, id)
	}
	for _, post := range trace.posts {
		o.check(f, slices.Contains(trace.started(), target(post.events[0])), "posted the result of a call that did not run")
	}
	o.check(f, trace.cancelled < never || len(unyielded(f)) == 0, "did not yield a call it ran")

	o.checkReconnects(f)
	for _, request := range trace.requests {
		o.check(f, request.kind == "send" || request.at <= stoppingSince(f), "read the session while stopping")
	}

	if trace.ended < never && f.mustStopAt == never {
		o.checkIdleStop(f)
	}
	if trace.ended == never && trace.cancelled >= o.until {
		o.check(f, f.state == "live" && f.mustStopAt == never, "did not stop when the session ended")
		o.check(f, upToDate(f) && len(unyielded(f)) == 0, "did not read every event")
		idle := turnEndingIdle(f.log) >= 0 && f.status() == "idle" && len(runnable(f)) == 0
		o.check(f, !idle || o.maxIdle == 0, "did not stop when idle")
	}
}

func (o *oracle) checkPosts(f *fakeSession, id string) {
	posts := f.trace.postsOf(id)
	kind := "user." + f.calls[id].call.customPrefix() + "tool_result"
	if len(posts) == 0 {
		o.check(f, wasTerminated(f, id), "no result for %s", id)
		return
	}
	for n, post := range posts {
		o.check(f, len(post.events) == 1 && post.events[0]["type"] == kind, "wrong result events for %s", id)
		if n > 0 {
			changed := toJSON(posts[n-1].events) != toJSON(post.events)
			o.check(f, changed == refusedOriginal(posts[n-1], posts[0]), "changed the result of %s", id)
			due, _ := o.nextAttempt(f, posts[:n])
			o.check(f, onTime(post.at, due), "posted the result of %s again at %g instead of %v", id, post.at, due)
		}
	}
	_, required := o.nextAttempt(f, posts)
	o.check(f, !required, "stopped retrying the result of %s", id)
}

func (o *oracle) checkReconnects(f *fakeSession) {
	streams, backoff, opens := o.closed, 0.5, f.trace.ofKind("stream")
	for n, before := range opens[:max(0, len(opens)-1)] {
		closed := before.at + f.latency + minLatency
		if before.status == 200 {
			stream := streams[0]
			streams, closed = streams[1:], stream.closedAt
			if stream.streamed {
				backoff = 0.5
			}
			o.check(f, !slices.Contains(o.readsAfterCountdown, stream), "did not stop after a read that began after the countdown ended")
		}
		due := after(closed, backoff)
		o.check(f, onTime(opens[n+1].at, due), "reconnected at %g instead of %v", opens[n+1].at, due)
		backoff = min(2*backoff, 10)
	}
}

func (o *oracle) checkIdleStop(f *fakeSession) {
	o.check(f, f.view.sessionStatus == "idle", "stopped while the session was running")
	o.check(f, !f.view.inOrder || len(runnable(f)) == 0, "stopped with a call left to run")
	o.check(f, last(f.trace.kinds())[0] == "list", "stopped without reading the history again")
	o.check(f, f.view.retrievedAt >= o.countdownEnd(f), "stopped early")
}

func TestSessionToolRunnerProperty_OracleFindsNoViolationInAnyScheduleOfActionsAndFaults(t *testing.T) {
	kinds := slices.Concat(slices.Repeat([][]action{progress}, 40), slices.Repeat([][]action{fixed(unusualSteps...)}, 12),
		slices.Repeat([][]action{faults}, 8), [][]action{fixed(rareSteps...)})
	gaps := append(slices.Repeat([]float64{0.25, 1, 5}, 4), 30, 700)
	rapid.Check(t, func(t *rapid.T) {
		rapid.SyncTest(t, func(t *rapid.T) {
			defer time.Sleep(time.Hour) // A tool can outlive the runner.
			// Not whole seconds, so that the countdown does not end at the instant that an event arrives.
			idle := evenly(20.0003, 20.0003, 3.0003, 0).Draw(t, "max idle")
			limit := evenly(1, 2, -1).Draw(t, "limit")
			scheduled := generateSchedule(t, kinds, gaps)
			o := &oracle{
				maxIdle:  idle,
				until:    scheduled.now + recoveryTime,
				maxCalls: map[int]int{1: 1, 2: 2, -1: math.MaxInt}[limit],
			}
			opts := runOptions{
				fakeOptions: fakeOptions{
					latency:                evenly(0, 0.5, 2).Draw(t, "latency"),
					pageSize:               evenly(8, 1000).Draw(t, "page size"),
					hidesCustomPermissions: rapid.Bool().Draw(t, "hides custom permissions"),
					hidesPending:           evenly(false, false, true).Draw(t, "hides pending"),
					asyncTools:             evenly("", "", "enabled", "enabled", "disabled").Draw(t, "async tools"),
				},
				runner:            anthropic.SessionToolRunnerOptions{MaxIdle: maxIdle(idle), MaxConcurrentCalls: limit},
				until:             o.until,
				stopWhenCancelled: rapid.Bool().Draw(t, "stop when cancelled"),
				skipDisabled:      true,
				observer:          o,
			}

			trace := runOnCurrentClock(t, scheduled.and(generateEnding(t, scheduled.now)), opts)

			require.Empty(t, o.report(), "steps: %v", trace.steps)
		})
	})
}

func observable(trace *sessionTrace) string {
	yields := mapSlice(trace.yields, func(y timed[anthropic.DispatchedToolCall]) string {
		return fmt.Sprint(y.at, y.value.ToolUseID, resultJSON(y.value), y.value.IsError, y.value.Posted, y.value.Confirmation)
	})
	return fmt.Sprintf("%v\n%v\n%v\n%v\n%v", trace.starts, trace.cancels, trace.posts, yields, trace.ended)
}

func TestSessionToolRunnerProperty_ReconnectsAndRepeatedEventsChangeNothingThatIsObservable(t *testing.T) {
	// A reconnect must tell the runner nothing new, so the history has no pending input and every ending is published.
	kinds := slices.Concat(slices.Repeat([][]action{progress}, 40), slices.Repeat([][]action{fixed(unusualSteps...)}, 12),
		[][]action{fixed(publishedEndings...)})
	rapid.Check(t, func(t *rapid.T) {
		rapid.SyncTest(t, func(t *rapid.T) {
			defer time.Sleep(time.Hour)
			steps := generateSchedule(t, kinds, []float64{40})
			opts := idleFor(0).cancelledAt(steps.now + 500)
			opts.skipDisabled, opts.hidesPending = true, true
			opts.asyncTools = evenly("", "enabled").Draw(t, "async tools")
			plain := runOnCurrentClock(t, steps, opts)
			added := generateReconnects(t, plain)

			reconnected := runOnCurrentClock(t, added.and(schedule{steps: plain.steps}), opts)

			require.Equal(t, observable(plain), observable(reconnected), "steps: %v\nadded: %v", plain.steps, added.steps)
		})
	})
}

type scripted struct {
	ctx     context.Context
	client  anthropic.Client
	tool    anthropic.BetaTool
	actions []runnerAction
	close   func() error
}

type runnerAction func(*scripted)

func performing(actions ...runnerAction) runOptions {
	return runOptions{newRunner: func(ctx context.Context, client anthropic.Client, opts anthropic.SessionToolRunnerOptions) callIterator {
		return &scripted{ctx: ctx, client: client, tool: opts.Tools[0], actions: actions}
	}}
}

func (s *scripted) Next() bool {
	for _, perform := range s.actions {
		perform(s)
	}
	return false
}
func (s *scripted) Current() anthropic.DispatchedToolCall { return anthropic.DispatchedToolCall{} }
func (s *scripted) Err() error                            { return nil }
func (s *scripted) Close() error                          { return s.close() }

func connect(s *scripted) {
	s.close = s.client.Beta.Sessions.Events.StreamEvents(s.ctx, "sesn_1", anthropic.BetaSessionEventStreamParams{}).Close
	_, _ = s.client.Beta.Sessions.Get(s.ctx, "sesn_1", anthropic.BetaSessionGetParams{})
	_, _ = s.client.Beta.Sessions.Events.List(s.ctx, "sesn_1", anthropic.BetaSessionEventListParams{Limit: anthropic.Int(1000)})
}

func disconnect(s *scripted) { _ = s.close() }

func sleepForever(s *scripted) { <-s.ctx.Done() }

func wait(s float64) runnerAction { return func(*scripted) { time.Sleep(seconds(s)) } }

func execute(id string, s, cancelAfter float64) runnerAction {
	return func(r *scripted) {
		ctx, cancel := context.WithCancel(context.Background())
		defer time.AfterFunc(seconds(cancelAfter), cancel).Stop()
		_, _ = r.tool.Execute(ctx, json.RawMessage(toJSON(event{"id": id, "seconds": s})))
	}
}

func post(ev event) runnerAction {
	return func(s *scripted) {
		events := []anthropic.BetaManagedAgentsEventParamsUnion{param.Override[anthropic.BetaManagedAgentsEventParamsUnion](ev)}
		_, _ = s.client.Beta.Sessions.Events.Send(s.ctx, "sesn_1", anthropic.BetaSessionEventSendParams{Events: events})
	}
}

type yielding struct {
	callIterator
	delay   float64
	changes []func(*anthropic.DispatchedToolCall)
	queue   []anthropic.DispatchedToolCall
}

func (y *yielding) Next() bool {
	y.queue = y.queue[min(1, len(y.queue)):]
	for len(y.queue) == 0 && y.callIterator.Next() {
		time.Sleep(seconds(y.delay))
		for _, change := range y.changes {
			call := y.callIterator.Current()
			change(&call)
			y.queue = append(y.queue, call)
		}
	}
	return len(y.queue) > 0
}

func (y *yielding) Current() anthropic.DispatchedToolCall { return y.queue[0] }

func yieldingEach(delay float64, changes ...func(*anthropic.DispatchedToolCall)) runOptions {
	opts := idleFor(20)
	opts.newRunner = func(ctx context.Context, client anthropic.Client, opts anthropic.SessionToolRunnerOptions) callIterator {
		return &yielding{callIterator: newToolRunner(ctx, client, opts), delay: delay, changes: changes}
	}
	return opts
}

func violations(t *testing.T, maxCalls int, steps schedule, opts runOptions) string {
	o := &oracle{maxIdle: 20, until: 100, maxCalls: maxCalls}
	opts.observer, opts.until = o, o.until
	runSession(t, steps, opts)
	return o.report()
}

var (
	resultOfA        = event{"type": "user.tool_result", "tool_use_id": "a"}
	postA            = post(resultOfA)
	runA, runB, runC = execute("a", 0, 1), execute("b", 0, 1), execute("c", 0, 1)
	runAFor10s       = execute("a", 10, 20)
	twoThreads       = at(0).requiringAction(fakeCall{id: "c", thread: child}).emitCalls(callA, callB)
)

type wrongRun struct {
	steps     schedule
	opts      runOptions
	violation string
}

func (c wrongRun) String() string { return c.violation }

func requireViolation(t *testing.T, c wrongRun) {
	require.Contains(t, violations(t, 1, c.steps, c.opts), c.violation)
}

func TestSessionOracle_ReportsAWrongAction(t *testing.T) {
	a, aAndB := at(0).requiringAction(callA), at(0).requiringAction(callA, callB)
	customResultOfA, errorResultOfA := event{"type": "user.custom_tool_result", "custom_tool_use_id": "a"}, event{"type": "user.tool_result", "tool_use_id": "a", "is_error": true}
	eachOf(t, []wrongRun{
		{at(0).requiringAction(askA), performing(connect, runA), "ran a, which the server does not allow"},
		{a.interrupt(), performing(connect, runA), "ran a, which is not waited on"},
		{at(0).requiringAction(childA).terminateThread(), performing(connect, runA), "ran a, which is not waited on"},
		{at(0).requiringAction(askA, callB), performing(connect, runB), "ran b, which is not waited on"},
		{at(0).requiringAction(appsA, callB).at(1).sendMessage(), performing(connect, sleepForever), "has not started [b]"},
		{at(0).requiringAction(mcpAskA, callB).at(1).sendMessage(), performing(connect, sleepForever), "has not started [b]"},
		{at(0).running(primary).emitCalls(customA).at(1).sendMessage(), performing(connect, sleepForever), "has not started [a]"},
		{aAndB, performing(connect, runA, runB), "ran b outside the limits"},
		{a.archive(true), performing(connect, runA), "ran a while stopping"},
		{a, performing(connect, disconnect, runA), "ran a while disconnected"},
		{aAndB, performing(connect, wait(1), runB), "ran b before an older call"},
		{a.at(1).sendMessage(), performing(connect, sleepForever), "has not started [a]"},
		{a, performing(connect, execute("a", 10, 5)), "cancelled a, whose result the session accepts"},
		{at(0).requiringAction(aFor10s).sendResult("a").at(1).sendMessage(), performing(connect, runAFor10s), "has not cancelled a"},
		{at(0).requiringAction(aFor10s).archive(true).at(1).closeStream("eof"), performing(connect, runAFor10s), "has not cancelled [a] while stopping"},
		{a, performing(connect, postA), "posted the result of a call that did not run"},
		{a, performing(connect, runA), "no result for a"},
		{a, performing(connect, runA, post(customResultOfA)), "wrong result events for a"},
		{a.fail("send", 503, 1), performing(connect, runA, postA, wait(1), post(errorResultOfA)), "changed the result of a"},
		{a.fail("send", 503, 1), performing(connect, runA, postA), "stopped retrying the result of a"},
		{a.fail("send", 503, 1), performing(connect, runA, postA, wait(0.4), postA), "posted the result of a again at"},
		{a.fail("send", 503, 1), performing(connect, runA, postA, wait(1.1), postA), "posted the result of a again at"},
		{at(0).archive(true), performing(connect, disconnect, wait(0.5), connect), "read the session while stopping"},
		{at(0), performing(connect, disconnect, wait(0.2), connect), "reconnected at"},
		{at(0), performing(connect, disconnect, wait(0.6), connect), "reconnected at"},
		{at(1).archive(false), performing(connect, sleepForever), "did not stop when the session ended"},
		{at(1).startTurn(primary), performing(connect, sleepForever), "did not read every event"},
		{at(0).running(primary), performing(connect), "stopped while the session was running"},
		{a, performing(connect), "stopped with a call left to run"},
		{endedTurn, performing(connect, postA), "stopped without reading the history again"},
		{
			endedTurn, performing(connect, wait(20), disconnect, wait(0.5), connect, disconnect, wait(1), connect),
			"did not stop after a read that began after the countdown ended",
		},
	}, requireViolation)
}

func TestSessionOracle_ReportsAWrongActionWithCallsOfTwoThreads(t *testing.T) {
	type test struct {
		maxCalls  int
		opts      runOptions
		violation string
	}
	each(t, map[string]test{
		"over the limit":               {1, performing(connect, runC, runA), "ran a outside the limits"},
		"same thread":                  {3, performing(connect, runA, runB), "ran b outside the limits"},
		"older call of another thread": {1, performing(connect, wait(1), runA), "ran a before an older call"},
		"older call of the thread":     {3, performing(connect, wait(1), runB), "ran b before an older call"},
		"within the limits":            {2, performing(connect, runC, sleepForever), "has not started [a]"},
	}, func(t *testing.T, c test) {
		require.Contains(t, violations(t, c.maxCalls, twoThreads, c.opts), c.violation)
	})
}

func TestSessionOracle_LetsCallsOfTwoThreadsStartInEitherOrder(t *testing.T) {
	each(t, map[string]runOptions{
		"c first": performing(connect, wait(1), runC, runA),
		"a first": performing(connect, wait(1), runA, runC),
	}, func(t *testing.T, opts runOptions) {
		require.NotContains(t, violations(t, 2, twoThreads, opts), "s: ran ")
	})
}

func TestSessionOracle_ReportsAWrongYield(t *testing.T) {
	unchanged := func(*anthropic.DispatchedToolCall) {}
	eachOf(t, []wrongRun{
		{at(0).requiringAction(callA), yieldingEach(0, unchanged, unchanged), "yielded a, which is not waited on or was handled"},
		{at(0).requiringAction(callA), yieldingEach(0, func(c *anthropic.DispatchedToolCall) { c.Name = "other" }), "wrong event for a"},
		{at(0).requiringAction(callA), yieldingEach(0, func(c *anthropic.DispatchedToolCall) { c.Posted = false }), "for a instead of"},
		{at(0).requiringAction(callA).at(1).terminate(), yieldingEach(0), "did not yield a call it ran"},
		{at(0).requiringAction(unownedA).at(1).sendMessage(), yieldingEach(0), "has not yielded a"},
		{at(0).requiringAction(askA).confirm("a", "deny").processInput(primary).at(1).sendMessage(), yieldingEach(0), "has not yielded a"},
		{at(0).requiringAction(denyA, callB).interrupt().at(1).sendMessage(), yieldingEach(0), "has not yielded a"},
		{at(0).requiringAction(childAskA).confirm("a", "deny").at(1).terminateThread(), yieldingEach(5, unchanged), "yielded a, which is not waited on or was handled"},
		{at(0).requiringAction(unownedA).at(1).terminate(), yieldingEach(5, unchanged), "yielded a while stopping"},
	}, requireViolation)
}

func TestSessionOracle_ReportsARunnerWithOtherSettingsThanItExpects(t *testing.T) {
	type test struct {
		steps schedule
		opts  runOptions
	}
	for violation, c := range map[string]test{
		"closed the stream, but the countdown ends at 20": {endedTurn, idleFor(10)},
		"stopped early":                                 {endedTurn, idleFor(10)},
		"read the stream past the countdown":            {endedTurn.at(30).sendMessage(), idleFor(40)},
		"did not stop when idle":                        {endedTurn, idleFor(0)},
		"skipped a, which is unconfirmed or should run": {at(0).requiringAction(callA), withTools(returning("other", nil, nil))},
	} {
		t.Run(violation, func(t *testing.T) {
			require.Contains(t, violations(t, 1, c.steps, c.opts), violation)
		})
	}
}

func TestSessionOracle_ChecksTheRunnerByTheEventsItWasGiven(t *testing.T) {
	each(t, map[string]schedule{
		"call listed again after the last reads":               at(26.2).updateSessionStatus(),
		"resolved call listed when its thread's idle was lost": at(5).lose(2).interrupt(),
	}, func(t *testing.T, then schedule) {
		steps := at(0).requiringAction(childA).endTurn(primary).emitEarlyEndTurn().and(then)

		require.Empty(t, violations(t, 1, steps, idleFor(20).withLatency(1, 0)))
	})
}

func TestSessionOracle_ExpectsNoCancelAtTheInstantThatTheConsumerIsCancelled(t *testing.T) {
	steps := at(0).requiringAction(aFor10s).at(1).cancelConsumer().sendMessage()

	require.NotContains(t, violations(t, 1, steps, performing(connect, runAFor10s)), "has not cancelled")
}

func TestSessionOracle_ExpectsNoCallToRunOnceEventsAreReorderedAfterTheLastRead(t *testing.T) {
	steps := at(0).requiringAction(childA).terminateThread().interrupt().at(1).reorder().interrupt().interrupt()

	require.NotContains(t, violations(t, 1, steps, performing(connect, wait(2))), "left to run")
}

func TestSessionOracle_ExpectsNoCountdownOnceAStatusThatTheHistoryLeftOutIsStreamed(t *testing.T) {
	steps := at(0).startTurn(primary).at(1).emitOtherEvent("session.status_of_the_future").endTurn(primary).at(50).sendMessage()

	require.NotContains(t, violations(t, 1, steps, idleFor(20).withLatency(1, 0)), "past the countdown")
}

func TestSessionOracle_ExpectsNoYieldForADenialThatFollowsTheResultOfTheCall(t *testing.T) {
	steps := at(0).requiringAction(askA).confirm("a", "deny").interrupt().at(1).sendMessage()

	require.Empty(t, violations(t, 1, steps, yieldingEach(0)))
}

func TestSessionGenerators_EvenlyCanPickTheLastOfManyOptions(t *testing.T) {
	picked := map[int]bool{}

	for seed := range 2000 {
		picked[evenly(indexes(100)...).Example(seed)] = true
	}

	require.Len(t, picked, 100)
}

func TestSessionGenerators_ScheduleTakesOnlyActionsOfItsKindsAfterItsFirstSteps(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		rapid.SyncTest(t, func(t *rapid.T) {
			defer time.Sleep(time.Hour)
			steps := generateSchedule(t, [][]action{forEach([]string{"x", "y", "z"}, at(0).emitOtherEvent)}, []float64{1})

			trace := runOnCurrentClock(t, steps, idleFor(0).cancelledAt(100))

			for _, s := range filter(trace.steps, func(s step) bool { return 0 < s.at && s.at < 100 }) {
				require.Equal(t, "emitOtherEvent", s.name)
			}
		})
	})
}

func TestSessionGenerators_ScheduleGivesEachCallItsOwnID(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		rapid.SyncTest(t, func(t *rapid.T) {
			defer time.Sleep(time.Hour)
			steps := generateSchedule(t, [][]action{progress}, []float64{1})

			trace := runOnCurrentClock(t, steps, runOptions{until: 100, skipDisabled: true})

			seen := map[string]bool{}
			for _, s := range filter(trace.steps, func(s step) bool { return s.name == "emitCalls" }) {
				for _, call := range s.args {
					require.NotContains(t, seen, call.(fakeCall).id)
					seen[call.(fakeCall).id] = true
				}
			}
		})
	})
}

func TestSessionGenerators_RunsThatBehaveDifferentlyAreObservablyDifferent(t *testing.T) {
	each(t, map[string]schedule{
		"no start":     at(0).sendResult("a"),
		"cancel":       at(1).sendResult("a").processInput(primary),
		"another post": at(0).fail("send", 503, 1),
		"end":          at(50).terminate(),
	}, func(t *testing.T, difference schedule) {
		plain := runSession(t, at(0).requiringAction(aFor10s), runOptions{})

		other := runSession(t, at(0).requiringAction(aFor10s).and(difference), runOptions{})

		require.NotEqual(t, observable(plain), observable(other))
	})
}
