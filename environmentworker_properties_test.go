package anthropic_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"
)

const (
	// workRecoveryTime is long enough after the last fault for every call and backoff to finish.
	workRecoveryTime = 700.0

	heartbeatInterval, workRequestTimeout, claimTimeout, toolReturnLimit, stoppedToolLimit, drainTimeout, stopTimeout, slack = 30.0, 30.0, 300.0, 330.0, 150.0, 30.0, 60.0, 0.1
)

func failEachFor(worker string, kinds []string, statuses, times []int, applied ...bool) []schedule {
	var faults []schedule
	for _, kind := range kinds {
		for _, status := range statuses {
			for _, n := range times {
				faults = append(faults, mapSlice(applied, func(applied bool) schedule { return at(0).failForApplied(worker, kind, status, n, applied) })...)
			}
		}
	}
	return faults
}

func forBothWorkers(build func(worker string) []schedule) []schedule {
	return slices.Concat(build("a"), build("b"))
}

var (
	emitSlowCalls = action{"emitCalls", func(t *rapid.T, f *fakeSession, _ []fakeCall) schedule {
		batch := make([]fakeCall, evenly(1, 2, 3).Draw(t, "batch"))
		for n := range batch {
			batch[n] = fakeCall{id: fmt.Sprint("call_", len(f.callIDs)+n), seconds: evenly(0.0, 3, 40, 160).Draw(t, "seconds")}
		}
		return at(0).emitCalls(batch...)
	}}
	workProgress = append(fixed(at(0).message(), at(0).requireAction(primary), at(0).processInput(primary), at(0).endTurn(primary)), emitSlowCalls)
	unusualWork  = fixed(at(0).stopFromOutside(true), at(0).stopFromOutside(false), at(0).userInput(),
		at(0).expireLease(), at(0).interrupt(), at(0).closeStream("eof"))
	workFaults = fixed(forBothWorkers(func(worker string) []schedule {
		return slices.Concat(
			failEachFor(worker, []string{"ack", "heartbeat", "heartbeat", "stop"}, []int{reset, hang, 503}, []int{1, 2, 5}, false, true),
			failEachFor(worker, []string{"ack", "heartbeat", "stop"}, []int{401, 409, 429}, []int{1, 4}, false),
			failEachFor(worker, []string{"poll"}, []int{reset, 503, 429}, []int{1, 3}, false, true),
			failEachFor(worker, []string{"get", "list", "send", "stream"}, []int{reset, 503}, []int{3}, false),
			mapSlice(slices.Repeat([]float64{20, 100, 400}, 8), func(s float64) schedule { return at(0).disconnect(worker, s) }),
		)
	})...)
	rareWork = fixed(append(forBothWorkers(func(worker string) []schedule {
		return append(failEachFor(worker, []string{"heartbeat", "get", "list"}, []int{403}, []int{1}, false), at(0).cancel(worker))
	}), at(0).expireTokens(0), at(0).expireTokens(200), at(0).terminate(), at(0).delete(true))...)

	generatedVariants = rapid.Custom(func(t *rapid.T) variant {
		rejectsEarlierTokens := rapid.Bool().Draw(t, "rejects earlier tokens")
		return variant{
			ttl: evenly(300, 300, 60, 20).Draw(t, "ttl"),
			// Slow polls keep long schedules fast.
			emptyPollSeconds:        12,
			issuesNoTokens:          evenly(false, false, true).Draw(t, "issues no tokens"),
			acceptsEarlierHeartbeat: rapid.Bool().Draw(t, "accepts earlier heartbeat"),
			rejectsEarlierTokens:    rejectsEarlierTokens,
			pollClaims:              rejectsEarlierTokens && evenly(false, false, true).Draw(t, "poll claims"),
			stopsBeforeTokenExpiry:  rapid.Bool().Draw(t, "stops before token expiry"),
			requeuesUnfinished:      rapid.Bool().Draw(t, "requeues unfinished"),
		}
	})
)

func generateWorkSchedule(t *rapid.T, kinds [][]action, gaps []float64) schedule {
	candidates := func(f *fakeSession) iter.Seq[step] {
		return func(yield func(step) bool) {
			kind := kinds[evenly(indexes(len(kinds))...).Draw(t, "kind")]
			for _, i := range rapid.Permutation(indexes(len(kind))).Draw(t, "order") {
				if !yield(kind[i].build(t, f, nil).steps[0]) {
					return
				}
			}
		}
	}

	var s schedule
	first := make([]float64, evenly(indexes(7)...).Draw(t, "first"))
	for _, gap := range append(first, rapid.SliceOfN(evenly(gaps...), 15, 30).Draw(t, "gaps")...) {
		s = schedule{s.now + gap, append(s.steps, step{at: s.now + gap, candidates: candidates})}
	}
	return s
}

// itemRun is what one worker did about the item between a poll that returned it and the worker's next poll or exit.
type itemRun struct {
	worker                                       string
	poll                                         *workRequest
	requests, heartbeats, stops, sessionRequests workRequests
	starts                                       []timed[startedCall]
	token                                        string
	endedAt, cancelledAt                         float64
	violations                                   []string
}

func newItemRun(trace *workTrace, poll *workRequest, requests workRequests, endedAt float64) *itemRun {
	of := func(kinds ...string) workRequests {
		return filter(requests, func(r *workRequest) bool { return oneOf(r.kind, kinds...) })
	}
	run := &itemRun{
		worker: poll.client, poll: poll, requests: requests, token: environmentKey, endedAt: endedAt, cancelledAt: never,
		heartbeats: of("heartbeat"), stops: of("stop"), sessionRequests: of("get", "list", "send", "stream"),
		starts: filter(trace.starts, func(s timed[startedCall]) bool {
			return s.value.worker == poll.client && poll.at < s.at && s.at < endedAt
		}),
	}
	if cancelledAt, ok := trace.cancelledAt[run.worker]; ok {
		run.cancelledAt = cancelledAt
	}
	for token := range trace.api.tokens {
		if secretOf(token) == poll.body["secret"] {
			run.token = token
		}
	}
	return run
}

func (r *itemRun) check(holds bool, violation string, args ...any) {
	if !holds {
		r.violations = append(r.violations, fmt.Sprintf("%s, polled at %.1f: ", r.worker, r.poll.at)+fmt.Sprintf(violation, args...))
	}
}

func (r *itemRun) outcome(heartbeat *workRequest) string {
	switch {
	case heartbeat.status == 200 && heartbeat.body["lease_extended"] == true:
		return "extended"
	case heartbeat.status == 200:
		return heartbeat.body["state"].(string)
	case heartbeat.status == 401, heartbeat.status == 403, heartbeat.status == 412:
		return "lost"
	}
	return "unknown"
}

func (r *itemRun) firstAt(outcomes ...string) float64 {
	first := never
	for _, heartbeat := range r.heartbeats {
		if oneOf(r.outcome(heartbeat), outcomes...) {
			first = min(first, heartbeat.respondedAt)
		}
	}
	return first
}

func ttlIn(heartbeat *workRequest) float64 { return float64(heartbeat.body["ttl_seconds"].(int)) }

func (r *itemRun) expiresAt(now float64) float64 {
	expiresAt := r.heartbeats[0].at + claimTimeout
	for _, heartbeat := range r.heartbeats {
		if r.outcome(heartbeat) == "extended" && heartbeat.respondedAt <= now {
			expiresAt = heartbeat.at + ttlIn(heartbeat)
		}
	}
	return expiresAt
}

func nextHeartbeatDueAt(heartbeat *workRequest) float64 {
	if heartbeat.status == 200 {
		return max(heartbeat.at+min(ttlIn(heartbeat)/2, heartbeatInterval), heartbeat.respondedAt)
	}
	return heartbeat.respondedAt + heartbeatInterval
}

func (r *itemRun) checkAll() {
	for _, request := range r.requests {
		want := map[bool]string{true: environmentKey, false: r.token}[request.kind == "ack"]
		r.check(request.credential() == want, "wrong credential for %s", request.kind)
	}
	acked := slices.ContainsFunc(r.requests, func(request *workRequest) bool { return request.kind == "ack" && request.status == 200 })
	r.check(acked || len(r.heartbeats)+len(r.stops) == 0, "used an item without an ack")
	if len(r.heartbeats) == 0 {
		r.check(len(r.sessionRequests)+len(r.starts) == 0, "used an item without a heartbeat")
		r.check(!acked || len(r.stops) > 0, "sent no heartbeat for an acked item")
		return
	}
	r.checkWorkHasALease()
	r.checkHeartbeats()
	if len(r.stops) > 0 {
		r.checkStops()
	} else {
		r.checkNoStopWasDue()
	}
}

func (r *itemRun) checkWorkHasALease() {
	claimedAt := r.firstAt("extended")
	r.check(len(r.sessionRequests) == 0 || r.sessionRequests[0].at >= claimedAt, "used the session before the claim")
	leaseEndedAt := min(r.firstAt("lost", "stopping", "stopped"), r.cancelledAt)
	drainFrom := leaseEndedAt
	for _, start := range r.starts {
		drainFrom = max(drainFrom, min(start.at+toolReturnLimit, leaseEndedAt+stoppedToolLimit))
	}
	r.check(slices.Max(append(r.sessionRequests.times(), 0)) <= drainFrom+drainTimeout+slack, "used the session long after the lease ended")
	for _, start := range r.starts {
		r.check(start.at >= claimedAt, "ran %s before the claim", start.value.id)
		r.check(start.at <= leaseEndedAt+slack, "ran %s after the lease ended", start.value.id)
		r.check(start.at <= r.expiresAt(start.at)+workRequestTimeout+slack, "ran %s after the lease expired", start.value.id)
	}
}

func (r *itemRun) checkHeartbeats() {
	r.check(r.heartbeats[len(r.heartbeats)-1].at < r.firstAt("lost", "stopped"), "sent a heartbeat after the lease ended")
	doneAt := append(r.stops.times(), r.endedAt)[0]
	leaseEndedAt := r.firstAt("lost", "stopping", "stopped")
	for i, nextAt := range append(r.heartbeats[1:].times(), doneAt) {
		dueAt := nextHeartbeatDueAt(r.heartbeats[i])
		notDueAfter := min(leaseEndedAt, r.cancelledAt, r.expiresAt(dueAt))
		r.check(nextAt <= dueAt+slack || notDueAfter <= dueAt, "no heartbeat at %.1f", dueAt)
	}
}

func (r *itemRun) checkStops() {
	first, last, latest := r.stops[0], r.stops[len(r.stops)-1], r.heartbeats[len(r.heartbeats)-1]
	r.check(latest.at <= first.at, "sent a heartbeat after the stop")
	r.check(first.at < r.firstAt("lost"), "stopped an item that it does not hold")
	r.check(latest.status == 200 || min(first.at, r.cancelledAt) <= r.expiresAt(first.at)+workRequestTimeout+slack, "stopped after the lease expired")
	r.check(!slices.ContainsFunc(r.stops, func(stop *workRequest) bool { return stop.content != `{"force":true}` }), "stopped without force")
	r.check(last.at <= first.at+stopTimeout+slack, "stopped too late")
	stoppedRetrying := slices.Contains([]int{reset, hang, 409, 429, 503}, last.status) && len(r.stops) < 6
	r.check(!stoppedRetrying || r.endedAt >= first.at+stopTimeout-slack, "stopped retrying the stop")
}

func (r *itemRun) checkNoStopWasDue() {
	latest := r.heartbeats[len(r.heartbeats)-1]
	if r.outcome(latest) == "lost" {
		return
	}
	r.check((latest.status != 200 || r.cancelledAt <= r.endedAt) && r.endedAt >= r.expiresAt(r.endedAt)-slack, "neither stopped the item nor lost the lease")
}

func workViolations(trace *workTrace) []string {
	var found []string
	for worker, err := range trace.errors {
		found = append(found, fmt.Sprint(worker, " returned ", err))
	}
	for worker, exitedAt := range trace.exited {
		// A call that outlives its cancelled worker can still try to send its result.
		requests := filter(trace.of().by(worker), func(r *workRequest) bool { return r.at <= exitedAt })
		for start, poll := range requests {
			if poll.kind != "poll" || poll.status != 200 || poll.body == nil {
				continue
			}
			item, endedAt := requests[start+1:], exitedAt
			if end := slices.IndexFunc(item, func(r *workRequest) bool { return r.kind == "poll" }); end >= 0 {
				item, endedAt = item[:end], item[end].at
			}
			run := newItemRun(trace, poll, item, endedAt)
			run.checkAll()
			found = append(found, run.violations...)
		}
	}

	holders := map[int]string{}
	for _, heartbeat := range trace.of("heartbeat") {
		if heartbeat.body["lease_extended"] != true {
			continue
		}
		if holder, held := holders[heartbeat.delivery]; held && holder != heartbeat.client {
			found = append(found, fmt.Sprint("two workers held delivery ", heartbeat.delivery))
		}
		holders[heartbeat.delivery] = heartbeat.client
	}
	return found
}

func unfinished(api *fakeWorkAPI, workers []string) []string {
	var found []string
	for _, worker := range workers {
		if _, cancelled := api.trace.cancelledAt[worker]; cancelled {
			continue
		}
		requests := api.trace.of("poll", "heartbeat").by(worker)
		latest := requests[len(requests)-1]
		hasNoResult := func(id string) bool { return len(api.session.calls[id].results) == 0 }
		if latest.at < api.now()-heartbeatInterval-slack {
			found = append(found, worker+" neither polls nor holds the item")
		}
		if latest.kind == "poll" && api.item().state == "queued" && api.item().inQueue {
			found = append(found, worker+" did not poll the queued item")
		}
		if latest.kind == "heartbeat" && api.waitsForResult() && slices.ContainsFunc(api.session.threads[primary].batch, hasNoResult) {
			found = append(found, worker+" did not post results for the calls")
		}
	}
	return found
}

func runAndCheckOnCurrentClock(t require.TestingT, workdir string, steps schedule, opts workerOptions) (*workTrace, string) {
	var found []string
	end := slices.Max(append(mapSlice(steps.steps, func(s step) float64 { return s.at }), 0))
	steps = steps.at(end+1).clearFaults().at(end+workRecoveryTime-1).always("look", func(api *fakeWorkAPI) { found = unfinished(api, opts.workers) })
	opts.skipDisabled = true

	trace := runWorkersOnCurrentClock(t, workdir, steps, opts.until(end+workRecoveryTime))

	return trace, strings.Join(append(found, workViolations(trace)...), "\n")
}

func TestEnvironmentWorkerProperty_OracleFindsNoViolationInAnyScheduleOfActionsAndFaults(t *testing.T) {
	kinds := slices.Concat(slices.Repeat([][]action{workProgress}, 12), slices.Repeat([][]action{unusualWork}, 6),
		slices.Repeat([][]action{workFaults}, 8), [][]action{rareWork})
	gaps := append(slices.Repeat([]float64{0.25, 1, 5, 20}, 3), 61, 330)
	workdir := t.TempDir()
	rapid.Check(t, func(t *rapid.T) {
		rapid.SyncTest(t, func(t *rapid.T) {
			opts := workerOptions{
				workOptions:       workOptions{variant: generatedVariants.Draw(t, "variant"), latency: evenly(0, 0.5, 2).Draw(t, "latency")},
				workers:           []string{"a", "b"},
				stopWhenCancelled: rapid.Bool().Draw(t, "stop when cancelled"),
			}.idleFor(evenly(20.0, 20, 3, 0).Draw(t, "max idle"))

			trace, found := runAndCheckOnCurrentClock(t, workdir, generateWorkSchedule(t, kinds, gaps), opts)

			require.Empty(t, found, "steps: %v", trace.api.session.trace.steps)
		})
	})
}

type scriptedWorker struct {
	ctx           context.Context
	client        anthropic.Client
	tool          anthropic.BetaTool
	lastHeartbeat string
	err           error
}

type workerAction func(*scriptedWorker)

func performingWork(actions ...[]workerAction) workerOptions {
	return workerOptions{workers: []string{"a"}, work: func(ctx context.Context, client anthropic.Client, w workerConfig) error {
		scripted := &scriptedWorker{ctx: ctx, client: client, tool: w.Tools[0], lastHeartbeat: "NO_HEARTBEAT"}
		for _, action := range slices.Concat(actions...) {
			action(scripted)
		}
		return scripted.err
	}}
}

func as(credential string) []option.RequestOption {
	return []option.RequestOption{option.WithAuthToken(credential), option.WithMaxRetries(0), option.WithRequestTimeout(10 * time.Second)}
}

func doing(action workerAction) []workerAction { return []workerAction{action} }

func doHeartbeatExpecting(expected func(*scriptedWorker) param.Opt[string]) []workerAction {
	return doing(func(w *scriptedWorker) {
		params := anthropic.BetaEnvironmentWorkHeartbeatParams{EnvironmentID: environmentID, ExpectedLastHeartbeat: expected(w)}
		if res, err := w.client.Beta.Environments.Work.Heartbeat(w.ctx, sessionID, params, as("token_0")...); err == nil {
			w.lastHeartbeat = res.LastHeartbeat
		}
	})
}

func doHeartbeatAfter(expected string) []workerAction {
	return doHeartbeatExpecting(func(*scriptedWorker) param.Opt[string] { return param.NewOpt(expected) })
}

func doStopWith(force bool) []workerAction {
	return doing(func(w *scriptedWorker) {
		params := anthropic.BetaEnvironmentWorkStopParams{EnvironmentID: environmentID}
		params.BetaSelfHostedWorkStopRequest.Force = param.NewOpt(force)
		_, _ = w.client.Beta.Environments.Work.Stop(w.ctx, sessionID, params, as("token_0")...)
	})
}

func doReadAs(credential string) []workerAction {
	return doing(func(w *scriptedWorker) {
		_, _ = w.client.Beta.Sessions.Get(w.ctx, sessionID, anthropic.BetaSessionGetParams{}, as(credential)...)
	})
}

func doSleep(s float64) []workerAction {
	return doing(func(*scriptedWorker) { time.Sleep(seconds(s)) })
}

var (
	doPoll = doing(func(w *scriptedWorker) {
		_, _ = w.client.Beta.Environments.Work.Poll(w.ctx, environmentID, anthropic.BetaEnvironmentWorkPollParams{}, as(environmentKey)...)
	})
	doAck = doing(func(w *scriptedWorker) {
		_, _ = w.client.Beta.Environments.Work.Ack(w.ctx, sessionID, anthropic.BetaEnvironmentWorkAckParams{EnvironmentID: environmentID}, as(environmentKey)...)
	})
	doHeartbeat                = doHeartbeatExpecting(func(w *scriptedWorker) param.Opt[string] { return param.NewOpt(w.lastHeartbeat) })
	doHeartbeatUnconditionally = doHeartbeatExpecting(func(*scriptedWorker) param.Opt[string] { return param.Opt[string]{} })
	doStop, doRead             = doStopWith(true), doReadAs("token_0")
	doCall                     = doing(func(w *scriptedWorker) { _, _ = w.tool.Execute(w.ctx, json.RawMessage(`{"id":"a"}`)) })
	doFail                     = doing(func(w *scriptedWorker) { w.err = errors.New("a bug") })
	doNothingMore              = doing(func(w *scriptedWorker) { <-w.ctx.Done() })
	doClaim                    = slices.Concat(doPoll, doAck, doHeartbeat)

	requeued = at(5).stopFromOutside(true).message()
)

func failing(kind string, status int) schedule { return at(0).failFor("a", kind, status, 1) }

func secondHeartbeatFails(status int) schedule {
	return firstSucceeds.and(failing("heartbeat", status))
}

var secondResponseLost = firstSucceeds.failForApplied("a", "heartbeat", reset, 1, true)

func runAndCheck(t *testing.T, steps schedule, opts workerOptions) (found string) {
	workdir := t.TempDir()
	synctest.Test(t, func(t *testing.T) { _, found = runAndCheckOnCurrentClock(t, workdir, steps, opts) })
	return found
}

func TestWorkOracle_ReportsAWrongAction(t *testing.T) {
	type actions = [][]workerAction
	for _, c := range []struct {
		steps     schedule
		actions   actions
		violation string
	}{
		{at(0), actions{doClaim, doReadAs(environmentKey)}, "wrong credential for get"},
		{at(0), actions{doPoll, doAck, doRead}, "used an item without a heartbeat"},
		{at(0), actions{doPoll, doAck}, "sent no heartbeat for an acked item"},
		{failing("ack", reset), actions{doClaim}, "used an item without an ack"},
		{failing("ack", reset), actions{doPoll, doAck, doStop}, "used an item without an ack"},
		{at(0), actions{doPoll, doAck, doRead, doHeartbeat}, "used the session before the claim"},
		{at(0), actions{doPoll, doAck, doCall, doHeartbeat}, "ran a before the claim"},
		{at(5).stopFromOutside(false), actions{doClaim, doSleep(9), doHeartbeat, doSleep(1), doCall, doSleep(1)}, "ran a after the lease ended"},
		{secondHeartbeatFails(403), actions{doClaim, doHeartbeat, doSleep(1), doCall, doSleep(1)}, "ran a after the lease ended"},
		{at(5).stopFromOutside(false), actions{doClaim, doSleep(9), doHeartbeat, doSleep(31), doRead}, "used the session long after the lease ended"},
		{failing("heartbeat", 401), actions{doClaim, doHeartbeat}, "sent a heartbeat after the lease ended"},
		{at(0), actions{doClaim, doSleep(331), doCall, doSleep(1)}, "ran a after the lease expired"},
		{requeued, actions{doClaim, doSleep(9), doHeartbeat, doHeartbeat}, "sent a heartbeat after the lease ended"},
		{at(0), actions{doClaim, doSleep(31), doHeartbeat}, "no heartbeat at 30.0"},
		{failing("heartbeat", 503), actions{doClaim, doSleep(31), doHeartbeat}, "no heartbeat at 30.0"},
		{secondResponseLost, actions{doClaim, doHeartbeat, doHeartbeat, doHeartbeat}, "sent a heartbeat after the lease ended"},
		{at(0), actions{doClaim, doStop, doHeartbeat}, "sent a heartbeat after the stop"},
		{requeued, actions{doClaim, doSleep(9), doHeartbeat, doStop}, "stopped an item that it does not hold"},
		{secondHeartbeatFails(503), actions{doClaim, doHeartbeat, doSleep(331), doStop}, "stopped after the lease expired"},
		{at(0), actions{doClaim, doStopWith(false)}, "stopped without force"},
		{failing("stop", 503), actions{doClaim, doStop, doSleep(61), doStop}, "stopped too late"},
		{failing("stop", 503), actions{doClaim, doStop}, "stopped retrying the stop"},
		{at(0), actions{doClaim}, "neither stopped the item nor lost the lease"},
		{secondHeartbeatFails(503), actions{doClaim, doRead, doHeartbeat, doSleep(299)}, "neither stopped the item nor lost the lease"},
		{secondResponseLost, actions{doClaim, doHeartbeat, doHeartbeat, doStop}, "stopped an item that it does not hold"},
		{at(0), actions{doFail}, "a returned a bug"},
		{at(0), actions{doClaim, doNothingMore}, "a neither polls nor holds the item"},
		{at(0), actions{doSleep(workRecoveryTime - 10), doPoll, doNothingMore}, "a did not poll the queued item"},
		{waitingOnA, actions{doSleep(workRecoveryTime - 10), doClaim, doNothingMore}, "a did not post results for the calls"},
	} {
		t.Run(c.violation, func(t *testing.T) {
			require.Contains(t, runAndCheck(t, c.steps, performingWork(c.actions...)), c.violation)
		})
	}
}

func TestWorkOracle_ReportsTwoHolders(t *testing.T) {
	opts := performingWork(doPoll, doHeartbeatUnconditionally)
	opts.workers = []string{"a", "b"}

	require.Contains(t, runAndCheck(t, at(0), opts), "two workers held delivery 0")
}

func TestWorkOracle_AcceptsRightActions(t *testing.T) {
	type test struct {
		steps schedule
		opts  workerOptions
	}
	each(t, map[string]test{
		"served":                     {at(0), performingWork(doClaim, doRead, doCall, doStop)},
		"response to the claim lost": {at(0).failForApplied("a", "heartbeat", reset, 1, true), performingWork(doClaim, doHeartbeat)},
		"later response lost":        {secondResponseLost, performingWork(doClaim, doHeartbeat, doHeartbeat)},
		"lost":                       {requeued, performingWork(doClaim, doSleep(9), doHeartbeat)},
		"unconfirmed":                {firstSucceeds.failFor("a", "heartbeat", 503, 10), performingWork(doClaim, slices.Repeat(slices.Concat(doSleep(30), doHeartbeat), 10))},
		"ack failed":                 {failing("ack", reset), performingWork(doPoll, doAck)},
		"refused":                    {secondHeartbeatFails(403), performingWork(doClaim, doHeartbeat)},
	}, func(t *testing.T, c test) {
		require.Empty(t, workViolations(runWorkers(t, c.steps, c.opts)))
	})
}

func TestWorkGenerators_ScheduleTakesOnlyActionsOfItsKinds(t *testing.T) {
	workdir := t.TempDir()
	rapid.Check(t, func(t *rapid.T) {
		rapid.SyncTest(t, func(t *rapid.T) {
			opts := until(31)
			opts.skipDisabled = true

			trace := runWorkersOnCurrentClock(t, workdir, generateWorkSchedule(t, [][]action{workProgress}, []float64{1}), opts)

			names := mapSlice(trace.api.session.trace.steps, func(s step) string { return s.name })
			require.Subset(t, []string{"message", "requireAction", "processInput", "endTurn", "emitCalls", "cancel"}, names)
		})
	})
}
