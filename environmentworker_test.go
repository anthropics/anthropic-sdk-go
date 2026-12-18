package anthropic_test

import (
	"cmp"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/worklease"
	"github.com/anthropics/anthropic-sdk-go/v2/lib/environments"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/tools/agenttoolset"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type (
	workerConfig = environments.EnvironmentWorkerOptions
	itemOptions  = environments.HandleItemOptions

	stepsCase[T any] struct {
		steps schedule
		want  T
	}
	workerCase[T any] struct {
		steps schedule
		opts  workerOptions
		want  T
	}
)

var (
	aFor40s, aFor100s = fakeCall{id: "a", seconds: 40}, fakeCall{id: "a", seconds: 100}
	waitingOnA        = at(0).requiringAction(callA)
	firstSucceeds     = at(0).failFor("a", "heartbeat", letThrough, 1)
	dispatched        = at(0).dispatch()
	itemIDs           = itemOptions{WorkID: sessionID, EnvironmentID: environmentID, SessionID: sessionID}
	itemWithToken     = itemOptions{WorkID: sessionID, EnvironmentID: environmentID, SessionID: sessionID, WorkSecret: secretOf("token_0")}
	handling          = workerOptions{handleItem: &itemIDs}
	aRanA             = []startedCall{{"a", "a"}}

	noClearResponse = []int{reset, hang, 500, 503}
	variants        = map[string]variant{
		"plain":                  {},
		"no tokens":              {issuesNoTokens: true},
		"earlier heartbeat":      {acceptsEarlierHeartbeat: true},
		"rejects earlier tokens": {rejectsEarlierTokens: true},
		"both earlier":           {rejectsEarlierTokens: true, acceptsEarlierHeartbeat: true},
		"poll claims":            {rejectsEarlierTokens: true, pollClaims: true},
	}
	stoppingOrCancelledAt5 = map[string]schedule{"stopping": at(5).stopFromOutside(false), "cancelled": at(5).cancel("a")}
)

func requeuedAndClaimed(now float64) schedule {
	return at(now).stopFromOutside(true).message().otherWorkerClaims()
}

func until(s float64) workerOptions { return workerOptions{}.until(s) }

func (o workerOptions) until(s float64) workerOptions {
	o.workOptions.until = s
	return o
}

func (o workerOptions) on(v variant) workerOptions {
	o.variant = v
	return o
}

func (o workerOptions) withoutClientRetries() workerOptions {
	o.client = noClientRetries
	return o
}

func (o workerOptions) with(configure func(*workerConfig)) workerOptions {
	o.configure = append(slices.Clip(o.configure), configure)
	return o
}

func (o workerOptions) idleFor(s float64) workerOptions {
	return o.with(func(w *workerConfig) { w.MaxIdle = maxIdle(s) })
}

func (o workerOptions) in(workdir string) workerOptions {
	return o.with(func(w *workerConfig) { w.Workdir = workdir })
}

func (o workerOptions) withTools(tools ...anthropic.BetaTool) workerOptions {
	return o.with(func(w *workerConfig) { w.Tools = tools })
}

func (o workerOptions) withToolsFunc(tools ...anthropic.BetaTool) workerOptions {
	return o.with(func(w *workerConfig) {
		w.ToolsFunc = func(*agenttoolset.AgentToolContext) []anthropic.BetaTool { return tools }
	})
}

func (o workerOptions) capturing(contexts *[]*agenttoolset.AgentToolContext) workerOptions {
	return o.with(func(w *workerConfig) {
		w.ToolsFunc = func(env *agenttoolset.AgentToolContext) []anthropic.BetaTool {
			*contexts = append(*contexts, env)
			return nil
		}
	})
}

func workKinds(trace *workTrace) []string {
	return workRequests(filter(trace.of("poll", "ack", "heartbeat", "stop"), func(r *workRequest) bool {
		return r.kind != "poll" || r.body != nil
	})).kinds()
}

func nextPollAfter(trace *workTrace, now float64) float64 {
	return slices.Min(append(filter(trace.of("poll").times(), func(at float64) bool { return at > now }), never))
}

func running(run func()) anthropic.BetaTool {
	return funcTool{"bash", func(context.Context, json.RawMessage) (blocks, error) { run(); return nil, nil }}
}

type closingTool struct {
	anthropic.BetaTool
	onClose func()
}

func (c closingTool) Close() error { c.onClose(); return nil }

func namesIn(t *testing.T, dir string) []string {
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	return mapSlice(entries, os.DirEntry.Name)
}

func TestEnvironmentWorker_ItemIsClaimedServedAndForceStoppedWhenTheSessionIsIdle(t *testing.T) {
	each(t, variants, func(t *testing.T, v variant) {
		trace := runWorkers(t, waitingOnA.at(1).processInput(primary).at(2).endTurn(primary), until(200).on(v).idleFor(10))

		require.Equal(t, []string{"poll", "ack", "heartbeat", "stop"}, workKinds(trace))
		require.Equal(t, aRanA, trace.started())
		require.JSONEq(t, `{"force": true}`, trace.of("stop")[0].content)
		requireTimes(t, []timeRange{after(12, 0.5)}, trace.of("stop").times())
	})
}

func TestEnvironmentWorker_ItemIsStoppedWhenItsSessionEndsOrTheWorkerIsCancelled(t *testing.T) {
	each(t, map[string]schedule{
		"terminated": at(5).terminate(), "archived": at(5).archive(true), "deleted": at(5).delete(true), "cancelled": at(5).cancel("a"),
		"cancelled during the backoff of a heartbeat": at(0).failFor("a", "heartbeat", 503, 99).at(5).cancel("a"),
	}, func(t *testing.T, ending schedule) {
		trace := runWorkers(t, endedTurn.and(ending), workerOptions{})

		requireTimes(t, around(5), trace.of("stop").times())
		require.Empty(t, trace.errors)
	})
}

func TestEnvironmentWorker_CancelledWorkerCancelsTheRunningCallAndStartsNoOther(t *testing.T) {
	each(t, map[bool]float64{true: 20, false: 40}, func(t *testing.T, returnsAt float64) {
		opts := until(20)
		opts.stopWhenCancelled = returnsAt == 20

		trace := runWorkers(t, at(0).requiringAction(aFor40s, callB), opts)

		require.Equal(t, aRanA, trace.started())
		requireTimes(t, around(returnsAt), trace.of("send").times())
		requireTimes(t, around(returnsAt), trace.of("stop").times())
	})
}

func TestEnvironmentWorker_ItemThatFailsIsStoppedAndPollingContinues(t *testing.T) {
	eachOf(t, []string{"get", "list", "stream"}, func(t *testing.T, refused string) {
		trace := runWorkers(t, waitingOnA.failFor("a", refused, 403, 1), workerOptions{})

		require.Equal(t, []string{"poll", "ack", "heartbeat", "stop"}, workKinds(trace))
		require.Less(t, nextPollAfter(trace, 5), never)
		require.Empty(t, trace.errors)
		require.Contains(t, trace.logs.String(), "403 injected")
	})
}

func TestEnvironmentWorker_ItemIsStoppedWhenTheToolsFuncPanics(t *testing.T) {
	opts := workerOptions{work: func(ctx context.Context, client anthropic.Client, w workerConfig) error {
		w.ToolsFunc = func(*agenttoolset.AgentToolContext) []anthropic.BetaTool { panic("the tools could not start") }
		defer func() { _ = recover() }()
		return environments.NewEnvironmentWorker(client, w).Run(ctx)
	}}

	trace := runWorkers(t, at(0), opts)

	require.Equal(t, []string{"poll", "ack", "heartbeat", "get", "stop"}, trace.of().kinds())
}

func TestEnvironmentWorker_ItemThatIsNotForASessionIsStoppedAndPollingContinues(t *testing.T) {
	eachOf(t, []event{{"type": "a_future_type"}, {"type": "a_future_type", "id": sessionID}}, func(t *testing.T, data event) {
		trace := runWorkers(t, at(0).enqueue(sessionID, data), until(9))

		require.Equal(t, []string{"poll", "ack", "heartbeat", "stop", "poll"}, trace.of().kinds()[:5])
		require.NotContains(t, trace.logs.String(), "level=ERROR")
	})
}

func TestEnvironmentWorker_RunReturnsTheRefusalOfAPoll(t *testing.T) {
	trace := runWorkers(t, at(0), workerOptions{}.with(func(w *workerConfig) { w.EnvironmentKey = "wrong" }))

	requireStatus(t, 401, trace.errors["a"])
}

func TestEnvironmentWorker_NothingIsReadOrRunUntilAHeartbeatSucceeds(t *testing.T) {
	eachOf(t, []int{reset, hang, 408, 409, 429, 503}, func(t *testing.T, fault int) {
		trace := runWorkers(t, waitingOnA.failFor("a", "heartbeat", fault, 2), until(69))

		require.Equal(t, []string{"poll", "ack", "heartbeat", "heartbeat", "heartbeat", "get"}, trace.of().kinds()[:6])
		require.Equal(t, aRanA, trace.started())
	})
}

func TestEnvironmentWorker_RequestThatGetsAnUnreadableResponseIsRepeated(t *testing.T) {
	eachOf(t, []string{"poll", "ack", "heartbeat", "send"}, func(t *testing.T, kind string) {
		eachOf(t, []int{html, halfJSON, cutOff}, func(t *testing.T, fault int) {
			trace := runWorkers(t, waitingOnA.failFor("a", kind, fault, 1), until(600).withoutClientRetries())

			require.Equal(t, []int{fault, 200}, trace.of(kind).statuses()[:2])
			require.Equal(t, aRanA, trace.started())
			require.Equal(t, []int{200}, last(trace.of("send").statuses()))
			require.Empty(t, trace.errors)
		})
	})
}

func TestEnvironmentWorker_ItemThatIsNeverServedIsStoppedOnlyIfTheWorkerMayHoldIt(t *testing.T) {
	claimedAndStopped := []string{"poll", "ack", "heartbeat", "stop"}
	each(t, map[string]workerCase[[]string]{
		"Run is already cancelled":          {at(0).cancel("a"), workerOptions{}, []string{}},
		"HandleItem is already cancelled":   {dispatched.cancel("a"), handling, []string{"stop"}},
		"the ack fails":                     {failing("ack", 403), until(3.05), []string{"poll", "ack", "poll"}},
		"the ack is cancelled":              {failing("ack", hang), until(5), []string{"poll", "ack"}},
		"another worker claimed it first":   {at(0).otherWorkerClaims(), handling, []string{"heartbeat"}},
		"it is stopped":                     {dispatched.stopFromOutside(true), handling, []string{"heartbeat", "stop"}},
		"it is stopping":                    {dispatched.stopFromOutside(false), handling, []string{"heartbeat", "stop"}},
		"the claim is cancelled":            {at(0), workerOptions{workOptions: workOptions{latency: 1, until: 2.7}}, claimedAndStopped},
		"a failed claim is cancelled":       {failing("heartbeat", 503), until(0.4), claimedAndStopped},
		"the response to the claim is lost": {dispatched.failForApplied("a", "heartbeat", reset, 1, true), handling, []string{"heartbeat", "heartbeat"}},
	}, func(t *testing.T, c workerCase[[]string]) {
		trace := runWorkers(t, waitingOnA.and(c.steps), c.opts)

		require.Equal(t, c.want, trace.of().kinds())
		require.Empty(t, trace.errors)
	})
}

func TestEnvironmentWorker_ClaimIsTriedFor300SecondsAndTheItemIsNotStopped(t *testing.T) {
	trace := runWorkers(t, waitingOnA.dispatch().failFor("a", "heartbeat", 503, 999), handling.until(999))

	require.Equal(t, []string{"heartbeat"}, distinct(trace.of().kinds()))
	requireWithin(t, after(300), trace.exited["a"])
}

func TestEnvironmentWorker_WorkerCancelledDuringAHeartbeatDoesNotStopAnItemThatTheResponseShowsAsLost(t *testing.T) {
	trace := runWorkers(t, requeuedAndClaimed(20), workerOptions{workOptions: workOptions{latency: 1, until: 32.5}})

	require.Equal(t, []int{200, 412}, trace.of("heartbeat").statuses())
	require.Empty(t, trace.of("stop"))
}

func TestEnvironmentWorker_HeartbeatInFlightDelaysTheStopByAtMost5Seconds(t *testing.T) {
	each(t, map[string]stepsCase[float64]{
		"claim cancelled": {failing("heartbeat", hang).at(2).cancel("a"), 7},
		"cancelled":       {secondHeartbeatFails(hang).at(32).cancel("a"), 37},
		"terminated":      {secondHeartbeatFails(hang).at(32).terminate(), 37},
		"about to end":    {secondHeartbeatFails(hang).at(58).cancel("a"), 60},
	}, func(t *testing.T, c stepsCase[float64]) {
		trace := runWorkers(t, c.steps, until(200))

		requireTimes(t, around(c.want), trace.of("stop").times())
	})
}

func TestEnvironmentWorker_FirstHeartbeatExpectsTheGivenOne(t *testing.T) {
	type test struct{ option, variable, want string }
	each(t, map[string]test{
		"option":   {"option", "", "option"},
		"variable": {"", "variable", "variable"},
		"both":     {"option", "variable", "option"},
	}, func(t *testing.T, c test) {
		t.Setenv("ANTHROPIC_WORK_LAST_HEARTBEAT", c.variable)
		item := itemIDs
		item.ExpectedLastHeartbeat = c.option

		trace := runWorkers(t, dispatched, workerOptions{handleItem: &item})

		require.Equal(t, c.want, trace.of("heartbeat")[0].expected())
	})
}

func TestEnvironmentWorker_ContinuedLeaseEndsLikeAClaimedOne(t *testing.T) {
	each(t, map[string]stepsCase[[]string]{
		"held":                    {at(0).terminate(), []string{"heartbeat", "get", "stop"}},
		"stopping":                {at(0).stopFromOutside(false), []string{"heartbeat", "stop"}},
		"stopped":                 {at(0).stopFromOutside(true), []string{"heartbeat", "stop"}},
		"lost":                    {requeuedAndClaimed(1), []string{"heartbeat"}},
		"first response was lost": {at(0).failForApplied("a", "heartbeat", reset, 1, true), []string{"heartbeat", "heartbeat"}},
	}, func(t *testing.T, c stepsCase[[]string]) {
		item := itemIDs
		item.ExpectedLastHeartbeat = timestamp(0)

		trace := runWorkers(t, at(0).otherWorkerClaims().and(c.steps), workerOptions{handleItem: &item, startAt: 2})

		require.Equal(t, c.want, trace.of().kinds())
		require.Empty(t, trace.errors)
	})
}

func TestEnvironmentWorker_HeartbeatsAreSentEveryHalfTTLOr30SecondsCountedFromWhenOneIsSent(t *testing.T) {
	type test struct {
		ttl               int
		latency, interval float64
	}
	eachOf(t, []test{{300, 0, 30}, {300, 2, 30}, {60, 0, 30}, {20, 0, 10}, {1, 0, 0.5}}, func(t *testing.T, c test) {
		opts := handling.until(70).on(variant{ttl: c.ttl})
		opts.latency = c.latency

		trace := runWorkers(t, dispatched, opts)

		requireTimes(t, around(0, c.interval, 2*c.interval), trace.of("heartbeat").times()[:3])
	})
}

func TestEnvironmentWorker_EachHeartbeatExpectsTheTimeThatTheOneBeforeReturned(t *testing.T) {
	heartbeats := runWorkers(t, at(0), until(70)).of("heartbeat")

	require.Equal(t, "NO_HEARTBEAT", heartbeats[0].expected())
	require.Equal(t, heartbeats[0].body["last_heartbeat"], heartbeats[1].expected())
	require.Equal(t, heartbeats[1].body["last_heartbeat"], heartbeats[2].expected())
}

func TestEnvironmentWorker_FailedHeartbeatIsRepeatedWithBackoff(t *testing.T) {
	eachOf(t, []int{reset, 408, 409, 429, 500}, func(t *testing.T, fault int) {
		trace := runWorkers(t, firstSucceeds.failFor("a", "heartbeat", fault, 8), workerOptions{})

		requireBackoffs(t, []float64{1, 2, 4, 8, 16, 30, 30, 30}, trace.of("heartbeat").times()[1:10])
		requireTimes(t, around(200), trace.of("stop").times())
	})
}

func TestEnvironmentWorker_HeartbeatThatGetsNoResponseTimesOutAfter30Seconds(t *testing.T) {
	each(t, map[string][]option.RequestOption{
		"no request options":        nil,
		"other retries and timeout": {option.WithMaxRetries(5), option.WithRequestTimeout(time.Minute)},
	}, func(t *testing.T, given []option.RequestOption) {
		trace := runWorkers(t, secondHeartbeatFails(hang), workerOptions{}.with(func(w *workerConfig) { w.RequestOptions = given }))

		requireTimes(t, []timeRange{after(30), after(60, 1)}, trace.of("heartbeat").times()[1:3])
	})
}

func TestEnvironmentWorker_LeaseIsKeptAfterALostResponseWhenTheAPIAcceptsTheRepeatedHeartbeat(t *testing.T) {
	eachOf(t, noClearResponse, func(t *testing.T, fault int) {
		eachOf(t, []string{"earlier heartbeat", "both earlier", "poll claims"}, func(t *testing.T, name string) {
			steps := firstSucceeds.failForApplied("a", "heartbeat", fault, 1, true).at(100).requiringAction(callA)

			trace := runWorkers(t, steps, until(200).on(variants[name]))

			require.Equal(t, aRanA, trace.started())
			requireTimes(t, around(200), trace.of("stop").times())
		})
	})
}

func TestEnvironmentWorker_LeaseIsKeptWhenAHeartbeatSucceedsAfterTheTTL(t *testing.T) {
	trace := runWorkers(t, waitingOnA, workerOptions{workOptions: workOptions{latency: 5, variant: variant{ttl: 4}}})

	require.Equal(t, aRanA, trace.started())
	requireTimes(t, []timeRange{{200, 206}}, trace.of("stop").times())
}

func TestEnvironmentWorker_ItemIsNotStoppedWhenItWasQueuedAgain(t *testing.T) {
	each(t, variants, func(t *testing.T, v variant) {
		trace := runWorkers(t, dispatched.at(5).stopFromOutside(true).at(6).message(), workerOptions{handleItem: &itemWithToken}.on(v))

		require.Equal(t, []int{200, 412}, trace.of("heartbeat").statuses())
		require.Empty(t, trace.of("stop"))
		requireWithin(t, after(30), trace.exited["a"])
	})
}

func TestEnvironmentWorker_LeaseOfAnotherWorkerIsNotExtendedAfterAFailedHeartbeat(t *testing.T) {
	eachOf(t, noClearResponse, func(t *testing.T, fault int) {
		eachOf(t, []bool{false, true}, func(t *testing.T, applied bool) {
			eachOf(t, []variant{{}, {acceptsEarlierHeartbeat: true}, {rejectsEarlierTokens: true}}, func(t *testing.T, v variant) {
				steps := firstSucceeds.failForApplied("a", "heartbeat", fault, 1, applied).and(requeuedAndClaimed(30.25))

				trace := runWorkers(t, steps, until(200).on(v))

				require.Equal(t, []int{200, fault, 412}, trace.of("heartbeat").statuses())
				require.Equal(t, []string{"active", "other"}, []string{trace.api.item().state, trace.api.item().holder})
			})
		})
	})
}

func TestEnvironmentWorker_ItemIsDroppedAfterALostResponseWhenTheAPIRefusesTheRepeatedHeartbeat(t *testing.T) {
	eachOf(t, noClearResponse, func(t *testing.T, fault int) {
		eachOf(t, []variant{{}, {rejectsEarlierTokens: true}, {hidesLeaseState: true}}, func(t *testing.T, v variant) {
			steps := dispatched.and(firstSucceeds).failForApplied("a", "heartbeat", fault, 1, true).at(100).requiringAction(callA)

			trace := runWorkers(t, steps, workerOptions{handleItem: &itemWithToken}.on(v))

			require.Equal(t, []int{200, fault, 412}, trace.of("heartbeat").statuses())
			require.Empty(t, trace.of("stop"))
			require.Empty(t, trace.starts)
			require.Empty(t, trace.errors)
		})
	})
}

func TestEnvironmentWorker_LeaseIsLostOneTTLAfterTheLastHeartbeatThatSucceededWasSent(t *testing.T) {
	eachOf(t, []int{300, 100}, func(t *testing.T, ttl int) {
		opts := handling.until(999).on(variant{ttl: ttl})
		opts.latency = 0.5

		trace := runWorkers(t, dispatched.at(35).failFor("a", "heartbeat", 503, 999).at(31+float64(ttl)).cancel("a"), opts)

		requireWithin(t, timeRange{30 + float64(ttl), 30.5 + float64(ttl)}, trace.exited["a"])
		require.Empty(t, trace.of("stop"))
	})
}

func TestEnvironmentWorker_RunningCallIsCancelledAndNoOtherStartsWhenTheLeaseEnds(t *testing.T) {
	type test struct {
		steps schedule
		stops int
	}
	each(t, map[string]test{
		"lost":                  {requeuedAndClaimed(5), 0},
		"stopping":              {at(5).stopFromOutside(false), 1},
		"stopped":               {at(5).stopFromOutside(true), 1},
		"refused":               {at(5).failFor("a", "heartbeat", 403, 1), 0},
		"token about to expire": {at(5).expireTokens(200), 1},
	}, func(t *testing.T, c test) {
		each(t, map[bool]float64{true: 30, false: 40}, func(t *testing.T, returnsAt float64) {
			opts := workerOptions{stopWhenCancelled: returnsAt == 30}.on(variant{stopsBeforeTokenExpiry: true})

			trace := runWorkers(t, at(0).requiringAction(aFor40s, callB).and(c.steps), opts)

			require.Equal(t, aRanA, trace.started())
			requireTimes(t, slices.Repeat(around(returnsAt), c.stops), trace.of("send").times())
			for _, send := range trace.of("send") {
				require.Equal(t, opts.stopWhenCancelled, strings.Contains(send.content, stopped))
			}
			requireTimes(t, slices.Repeat(around(returnsAt), c.stops), trace.of("stop").times())
			requireWithin(t, after(returnsAt), nextPollAfter(trace, 0))
		})
	})
}

func TestEnvironmentWorker_ItemIsStoppedBeforeItsTokenExpiresWhenAToolIgnoresTheCancellation(t *testing.T) {
	type test struct {
		text      string
		stoppedAt float64
	}
	eachEntry(t, map[float64]test{179: {"ran a", 179}, 310: {stopped, 180}}, func(t *testing.T, seconds float64, c test) {
		steps := at(0).requiringAction(fakeCall{id: "a", seconds: seconds}).at(5).expireTokens(295)

		trace := runWorkers(t, steps, until(400).on(variant{stopsBeforeTokenExpiry: true}))

		require.Equal(t, []string{c.text}, trace.api.session.trace.textsSent("a"))
		require.Equal(t, []int{200, 200}, trace.of("send", "stop").statuses())
		requireTimes(t, around(c.stoppedAt, c.stoppedAt), trace.of("send", "stop").times())
	})
}

func TestEnvironmentWorker_ResultIsNotPostedOnceTheLeaseIsLost(t *testing.T) {
	each(t, map[string]stepsCase[float64]{
		"expired":                {at(0).requiringAction(aFor100s).at(5).failFor("a", "heartbeat", 503, 999), 70},
		"expired after a cancel": {at(0).requiringAction(aFor100s).at(5).cancel("a"), 70},
		"retrying":               {waitingOnA.failFor("a", "send", 503, 999).and(requeuedAndClaimed(5)), 30},
		"in flight":              {at(0).requiringAction(fakeCall{id: "a", seconds: 20}).failFor("a", "send", hang, 999).and(requeuedAndClaimed(5)), 30},
		"shown after a cancel":   {at(0).requiringAction(aFor40s).at(5).failFor("a", "heartbeat", 403, 1).at(30.001).cancel("a"), 30.01},
	}, func(t *testing.T, c stepsCase[float64]) {
		trace := runWorkers(t, dispatched.and(c.steps), handling.until(999).on(variant{ttl: 70}))

		for _, send := range trace.of("send") {
			require.LessOrEqual(t, send.respondedAt, c.want+0.1)
		}
		require.Empty(t, trace.of("stop"))
	})
}

func TestEnvironmentWorker_RunningCallIsCancelledWhenTheSessionEnds(t *testing.T) {
	trace := runWorkers(t, at(0).requiringAction(aFor100s).at(5).terminate(), workerOptions{stopWhenCancelled: true})

	requireTimes(t, around(5), trace.of("stop").times())
}

func TestEnvironmentWorker_CallThatIsReadAsTheLeaseEndsDoesNotStartAfterward(t *testing.T) {
	for now := 29.98; now < 30; now += 0.0005 {
		steps := dispatched.startTurn(primary).at(5).stopFromOutside(true).at(now).emitCalls(callA).requireAction(primary)

		trace := runWorkers(t, steps, handling)

		leaseEndedAt := trace.of("heartbeat")[1].respondedAt
		require.Empty(t, filter(trace.starts, func(s timed[startedCall]) bool { return s.at > leaseEndedAt }))
	}
}

func TestEnvironmentWorker_ItemIsNotStoppedWhenAHeartbeatIsRefused(t *testing.T) {
	eachOf(t, []int{400, 401, 403, 404, 412}, func(t *testing.T, status int) {
		trace := runWorkers(t, secondHeartbeatFails(status), workerOptions{})

		require.Equal(t, []string{"poll", "ack", "heartbeat", "heartbeat"}, workKinds(trace))
		requireWithin(t, after(30), nextPollAfter(trace, 1))
		require.Contains(t, trace.logs.String(), "permanent heartbeat failure")
	})
}

func TestEnvironmentWorker_HandleItemReturnsTheRefusalOfTheFirstHeartbeatOnly(t *testing.T) {
	eachOf(t, []int{401, 403, 412}, func(t *testing.T, status int) {
		first := runWorkers(t, dispatched.failFor("a", "heartbeat", status, 1), handling)
		later := runWorkers(t, dispatched.at(5).failFor("a", "heartbeat", status, 1), handling)

		requireStatus(t, status, first.errors["a"])
		require.Empty(t, later.errors)
		requireWithin(t, after(30), later.exited["a"])
		require.Empty(t, slices.Concat(first.of("stop"), later.of("stop")))
	})
}

func TestEnvironmentWorker_LateStopIsSentWithoutAHeartbeat(t *testing.T) {
	each(t, map[string]stepsCase[float64]{
		"stopping":  {at(5).stopFromOutside(false), 100},
		"cancelled": {at(29).cancel("a"), 100},
	}, func(t *testing.T, c stepsCase[float64]) {
		trace := runWorkers(t, at(0).requiringAction(aFor100s).and(c.steps), workerOptions{})

		require.Less(t, slices.Max(trace.of("heartbeat").times()), 31.0)
		requireTimes(t, around(c.want), trace.of("stop").times())
	})
}

func TestEnvironmentWorker_StopThatNeverSucceedsIsTriedAtMost6TimesAndForAtMostAMinute(t *testing.T) {
	type test struct {
		fault, tries int
		exited       timeRange
	}
	eachOf(t, []test{{reset, 6, timeRange{16, 21}}, {hang, 5, after(65)}, {403, 1, after(5)}, {503, 6, timeRange{16, 21}}}, func(t *testing.T, c test) {
		trace := runWorkers(t, at(0).failFor("a", "stop", c.fault, 99), until(5))

		require.GreaterOrEqual(t, len(trace.of("stop")), c.tries)
		requireWithin(t, c.exited, trace.exited["a"])
		require.Empty(t, trace.errors)
	})
}

func TestEnvironmentWorker_FailingResultIsNotRetriedAfterTheLeaseTTL(t *testing.T) {
	type test struct {
		stopAt, stoppedAt float64
		lastAttempt       timeRange
	}
	each(t, map[string]schedule{"terminated": at(0).terminate(), "cancelled": at(0).cancel("a")}, func(t *testing.T, stop schedule) {
		eachOf(t, []test{{6, 10, after(10)}, {20, 20, timeRange{7.5, 20}}}, func(t *testing.T, c test) {
			steps := waitingOnA.failFor("a", "send", 503, 100).at(c.stopAt).then(stop)

			trace := runWorkers(t, steps, until(200).on(variant{ttl: 10}).withoutClientRetries())

			requireWithin(t, c.lastAttempt, slices.Max(trace.of("send").times()))
			requireTimes(t, around(c.stoppedAt), trace.of("stop").times())
		})
	})
}

func TestEnvironmentWorker_RetryWindowShrinksWithTheLeaseTTL(t *testing.T) {
	steps := waitingOnA.failFor("a", "send", 503, 100).at(0.2).terminate().at(20).setTTL(70)

	trace := runWorkers(t, steps, until(200).withoutClientRetries())

	requireWithin(t, after(70), slices.Max(trace.of("send").times()))
}

func TestEnvironmentWorker_FailingResultDelaysTheStopUntilItsRetriesEnd(t *testing.T) {
	each(t, map[string]stepsCase[float64]{
		"30 seconds after the worker was cancelled": {at(5).cancel("a"), 35},
		"30 seconds after the lease ended":          {at(5).stopFromOutside(false), 60},
	}, func(t *testing.T, c stepsCase[float64]) {
		steps := waitingOnA.failFor("a", "send", 503, 100).and(c.steps)

		trace := runWorkers(t, steps, until(200).on(variant{ttl: 100}).withoutClientRetries())

		requireTimes(t, around(c.want), trace.of("stop").times())
	})
}

func TestEnvironmentWorker_RetryWindowStartsAtTheFirstAttemptAndItsLastAttemptCanBeReplaced(t *testing.T) {
	steps := at(0).requiringAction(fakeCall{id: "a", seconds: 5}).failFor("a", "send", hang, 1).failFor("a", "send", 503, 1).failFor("a", "send", 400, 1)
	opts := until(200).on(variant{ttl: 17}).withoutClientRetries()
	// The window then ends after the second attempt has failed and before the third is due, whatever the jitter.
	opts.latency = 0.7

	sends := runWorkers(t, steps.at(12).terminate(), opts).of("send").times()

	requireTimes(t, []timeRange{after(sends[0]+15, 1), after(sends[0] + 17), after(sends[0] + 17.7)}, sends[1:])
}

func TestEnvironmentWorker_ReadOfTheSessionIsRepeatedUntilItSucceeds(t *testing.T) {
	eachOf(t, []int{reset, cutOff, html, 429, 503}, func(t *testing.T, fault int) {
		trace := runWorkers(t, waitingOnA.failFor("a", "get", fault, 70), until(600).withoutClientRetries())

		requireBackoffs(t, []float64{1, 2, 4, 8, 8}, trace.of("get").times()[:6])
		require.Equal(t, aRanA, trace.started())
	})
}

func TestEnvironmentWorker_ReadOfTheSessionTimesOutAfter30Seconds(t *testing.T) {
	trace := runWorkers(t, waitingOnA.failFor("a", "get", hang, 1), until(600).withoutClientRetries())

	requireWithin(t, after(30, 1), trace.of("get").times()[1])
}

func TestEnvironmentWorker_ReadOfTheSessionEndsWithTheLease(t *testing.T) {
	eachOf(t, []int{503, hang}, func(t *testing.T, fault int) {
		trace := runWorkers(t, dispatched.failFor("a", "get", fault, 999).at(5).stopFromOutside(false), handling)

		requireTimes(t, around(30), trace.of("stop").times())
		require.Empty(t, trace.errors)
	})
}

func TestEnvironmentWorker_ItemOfATerminatedSessionIsStoppedWithoutSetup(t *testing.T) {
	steps := dispatched.attachSkills("one").attachMemory(nil, filepath.Join(t.TempDir(), "m"), "read_write").terminate()
	var contexts []*agenttoolset.AgentToolContext

	trace := runWorkers(t, steps, handling.capturing(&contexts))

	require.Equal(t, []string{"heartbeat", "get", "stop"}, trace.of().kinds())
	require.Empty(t, contexts)
	require.Empty(t, trace.errors)
}

func TestEnvironmentWorker_ToolsFuncIsCalledForEachItemWithAContextOfItsOwn(t *testing.T) {
	var contexts []*agenttoolset.AgentToolContext
	workdir := t.TempDir()
	opts := until(200).idleFor(1).in(workdir).capturing(&contexts).with(func(w *workerConfig) { w.MaxFileBytes = 9 })

	runWorkers(t, endedTurn.at(70).message(), opts)

	require.Len(t, contexts, 2)
	require.NotSame(t, contexts[0], contexts[1])
	require.Equal(t, workdir, contexts[0].Workdir)
	require.EqualValues(t, 9, contexts[0].MaxFileBytes)
}

func TestEnvironmentWorker_WorkdirIsTheCurrentDirectoryAtConstructionByDefault(t *testing.T) {
	var contexts []*agenttoolset.AgentToolContext
	atConstruction, later := t.TempDir(), t.TempDir()
	t.Chdir(atConstruction)
	opts := until(1).in("").capturing(&contexts)
	opts.work = func(ctx context.Context, client anthropic.Client, w workerConfig) error {
		worker := environments.NewEnvironmentWorker(client, w)
		_ = os.Chdir(later)
		return worker.Run(ctx)
	}

	runWorkers(t, at(0), opts)

	require.Equal(t, atConstruction, contexts[0].Workdir)
}

func TestEnvironmentWorker_DefaultToolsAreTheAgentToolsetInTheWorkdir(t *testing.T) {
	workdir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(workdir, "note.txt"), []byte("hello"), 0o600))
	read := fakeCall{id: "a", name: "read", extra: event{"input": event{"file_path": "note.txt"}}}

	trace := runWorkers(t, at(0).requiringAction(read), until(5).in(workdir).withTools())

	require.Contains(t, trace.of("send")[0].content, "hello")
}

func TestEnvironmentWorker_OnToolCallReceivesInputAndResult(t *testing.T) {
	each(t, map[string]workerOptions{"Run": {}, "HandleItem": handling}, func(t *testing.T, opts workerOptions) {
		var calls []anthropic.DispatchedToolCall
		opts = opts.with(func(w *workerConfig) {
			w.OnToolCall = func(_ context.Context, call anthropic.DispatchedToolCall) {
				calls = append(calls, call)
			}
		}).withTools(funcTool{"read", func(context.Context, json.RawMessage) (blocks, error) {
			return textBlocks("hello"), nil
		}})
		read := fakeCall{id: "a", name: "read", extra: event{"input": event{"file_path": "note.txt"}}}

		steps := at(0).requiringAction(read)
		if opts.handleItem != nil {
			steps = steps.dispatch()
		}
		trace := runWorkers(t, steps, opts.until(5))
		require.Empty(t, trace.errors)
		require.Len(t, calls, 1)
		call := calls[0]
		require.Equal(t, "a", call.ToolUseID)
		require.Equal(t, "read", call.Name)
		require.Equal(t, "note.txt", call.ToolUse.Input["file_path"])
		require.True(t, call.Posted)
		require.Len(t, call.Result.Content, 1)
		require.NotNil(t, call.Result.Content[0].OfText)
		require.Equal(t, "hello", call.Result.Content[0].OfText.Text)
	})
}

func TestEnvironmentWorker_SkillsAreAvailableToTheToolsAndRemovedAfterward(t *testing.T) {
	workdir := t.TempDir()
	var found []string
	look := running(func() { found = namesIn(t, filepath.Join(workdir, "skills")) })

	runWorkers(t, waitingOnA.attachSkills("one", "two"), until(5).in(workdir).withTools(look))

	require.Equal(t, oneAndTwo, found)
	require.Empty(t, namesIn(t, filepath.Join(workdir, "skills")))
}

func TestEnvironmentWorker_SkillsOfSubagentsAreDownloadedOnceAfterThoseOfTheAgent(t *testing.T) {
	agent := func(version string, ids ...string) event {
		return event{"type": "agent", "skills": mapSlice(ids, func(id string) event { return event{"type": "custom", "skill_id": id, "version": version} })}
	}
	group := func(kind string, ids ...string) event {
		return event{"type": kind, "predefined_agents": []event{agent("2", ids...)}}
	}
	members := []event{agent("2", "two", "one"), {"type": "advisor", "skills": skillsJSON("four")}, agent("3", "two", "three")}
	type test struct {
		multiagent event
		downloaded []string
	}
	each(t, map[string]test{
		"coordinator": {event{"type": "coordinator", "agents": members}, []string{"one/latest", "two/2", "three/3"}},
		"subagents and workflows": {
			event{"type": "multiagent_20261001", "subagents": group("enabled", "two"), "workflows": group("enabled", "one", "three")},
			[]string{"one/latest", "two/2", "three/2"},
		},
		"disabled": {
			event{"type": "multiagent_20261001", "subagents": group("disabled", "two"), "workflows": group("disabled", "three")},
			[]string{"one/latest"},
		},
		"unknown": {event{"type": "a_future_type", "agents": members, "subagents": group("enabled", "two")}, []string{"one/latest"}},
	}, func(t *testing.T, c test) {
		trace := runWorkers(t, at(0).attachSkills("one").setMultiagent(c.multiagent), until(5))

		require.Equal(t, c.downloaded, mapSlice(trace.of("skill"), func(r *workRequest) string {
			return strings.Replace(strings.TrimPrefix(r.http.URL.Path, "/v1/skills/"), "/versions", "", 1)
		}))
	})
}

func TestEnvironmentWorker_ToolsRunWhenASkillFailsToDownload(t *testing.T) {
	trace := runWorkers(t, waitingOnA.attachSkills("one").failFor("a", "skill", 403, 1), until(5))

	require.Equal(t, aRanA, trace.started())
}

func TestEnvironmentWorker_SkillsAreRemovedAndNoToolsAreMadeWhenTheDownloadIsInterrupted(t *testing.T) {
	each(t, stoppingOrCancelledAt5, func(t *testing.T, ending schedule) {
		workdir := t.TempDir()
		var contexts []*agenttoolset.AgentToolContext
		secondHangs := at(0).failFor("a", "skill_content", letThrough, 1).failFor("a", "skill_content", hang, 1)

		trace := runWorkers(t, secondHangs.attachSkills("one", "two", "three").and(ending), until(60).in(workdir).capturing(&contexts))

		require.Empty(t, namesIn(t, filepath.Join(workdir, "skills")))
		require.Empty(t, contexts)
		require.Len(t, trace.of("skill"), 2)
		require.Less(t, trace.of("stop")[0].at, 31.0)
	})
}

func TestEnvironmentWorker_HeartbeatsContinueWhileSkillsDownload(t *testing.T) {
	trace := runWorkers(t, at(0).attachSkills("one").failFor("a", "skill_content", hang, 1), until(70))

	requireTimes(t, around(0, 30, 60), trace.of("heartbeat").times())
}

func TestEnvironmentWorker_OnlyToolsOfTheToolsFuncAreClosedAfterTheRunningCallAndBeforeTheStop(t *testing.T) {
	slowToRun := running(func() { time.Sleep(10 * time.Second) })
	slowToClose := closingTool{slowToRun, func() { time.Sleep(3 * time.Second) }}
	each(t, map[string]workerCase[float64]{
		"ToolsFunc": {waitingOnA, until(5).withToolsFunc(slowToClose), 13},
		"Tools":     {waitingOnA, until(5).withTools(slowToClose), 10},
	}, func(t *testing.T, c workerCase[float64]) {
		trace := runWorkers(t, c.steps, c.opts)

		requireTimes(t, around(c.want), trace.of("stop").times())
	})
}

func TestEnvironmentWorker_RequestsHaveTheCredentialAndTheNameOfTheHelperThatSendsThem(t *testing.T) {
	poller, worker := " env_key environments-work-poller", " token_0 environments-worker"
	runner := worker + ", session-tool-runner"

	trace := runWorkers(t, waitingOnA.attachSkills("one"), until(5).with(func(w *workerConfig) { w.WorkerID = "worker_7" }))

	require.Equal(t, []string{
		"poll" + poller, "ack" + poller,
		"heartbeat" + worker, "get" + worker, "skill" + worker, "skill_content" + worker,
		"stream" + runner, "get" + runner, "list" + runner, "send" + runner,
		"stop" + worker,
	}, mapSlice(trace.requests, func(r *workRequest) string {
		return r.kind + " " + r.credential() + " " + r.http.Header.Get("X-Stainless-Helper")
	}))
	require.Equal(t, []string{"worker_7"}, trace.of("poll").headers("Anthropic-Worker-ID"))
}

func TestEnvironmentWorker_ItemUsesTheEnvironmentKeyWhenItsSecretHasNoToken(t *testing.T) {
	each(t, map[string]any{
		"none":                  nil,
		"empty":                 "",
		"not base64":            "!!! not base64 !!!",
		"not only base64":       encoded(event{"sessions_token": "token_0", "x": "1"}) + "!",
		"not text":              base64.RawURLEncoding.EncodeToString([]byte("\xff\xfe\xfd")),
		"not JSON":              base64.RawURLEncoding.EncodeToString([]byte("plain text")),
		"not an object":         encoded([]string{"token_0"}),
		"no token":              encoded(event{"other_token": "token_0"}),
		"empty token":           encoded(event{"sessions_token": ""}),
		"token is not a string": encoded(event{"sessions_token": 7}),
	}, func(t *testing.T, secret any) {
		trace := runWorkers(t, waitingOnA.setSecret(secret), until(5))

		require.Equal(t, aRanA, trace.started())
		require.Equal(t, []string{environmentKey}, trace.of().credentials())
	})
}

func TestEnvironmentWorker_SecretIsReadWithOrWithoutPadding(t *testing.T) {
	eachOf(t, []string{"", "=="}, func(t *testing.T, padding string) {
		secret := encoded(event{"sessions_token": "token_0", "x": "~~~???"}) + padding

		trace := runWorkers(t, at(0).setSecret(secret), until(5))

		require.Equal(t, []string{"token_0"}, trace.of("heartbeat").credentials())
	})
}

func TestEnvironmentWorker_OnlyASecretWithoutATokenIsWarnedAbout(t *testing.T) {
	warning := []string{`level=WARN msg="work item carried a secret payload but no sessions token could be extracted`}
	each(t, map[string]stepsCase[[]string]{
		"not a payload": {at(0).setSecret("not a payload"), warning},
		"empty token":   {at(0).setSecret(secretOf("")), warning},
		"no secret":     {at(0).setSecret(nil), nil},
		"token":         {at(0), nil},
	}, func(t *testing.T, c stepsCase[[]string]) {
		trace := runWorkers(t, waitingOnA.and(c.steps), until(5))

		require.Equal(t, c.want, regexp.MustCompile(`level=(WARN|ERROR) msg="[^;"]*`).FindAllString(trace.logs.String(), -1))
	})
}

func TestEnvironmentWorker_SecretAndTokenAreNeverLogged(t *testing.T) {
	eachOf(t, []string{secretOf("token_0"), "not a payload"}, func(t *testing.T, secret string) {
		trace := runWorkers(t, at(0).setSecret(secret).failFor("a", "list", 403, 9).failFor("a", "stop", 403, 9), until(5))

		require.NotContains(t, trace.logs.String(), secret)
		require.NotContains(t, trace.logs.String(), "token_0")
	})
}

func TestEnvironmentWorker_EveryRequestHasTheRequestOptionsAndNoneOfTheirCredentials(t *testing.T) {
	opts := until(5).with(func(w *workerConfig) {
		w.RequestOptions = []option.RequestOption{
			option.WithHeader("X-Trace-ID", "trace"), option.WithAuthToken("other"), option.WithHeader("X-Api-Key", "other"),
		}
	})

	trace := runWorkers(t, waitingOnA.attachSkills("one").and(attached(notesIn(t))), opts)

	require.Equal(t, []string{"trace"}, trace.of().headers("X-Trace-ID"))
	require.Equal(t, []string{environmentKey, "token_0"}, trace.of().credentials())
	require.Equal(t, []string{""}, trace.of().headers("X-Api-Key"))
}

func TestEnvironmentWorker_HandleItemServesOneItemWithoutPolling(t *testing.T) {
	trace := runWorkers(t, waitingOnA.dispatch().at(1).processInput(primary).at(2).endTurn(primary), handling.idleFor(5))

	require.Equal(t, aRanA, trace.started())
	require.Equal(t, []string{"heartbeat", "stop"}, workKinds(trace))
	require.Empty(t, trace.cancelledAt)
	require.Empty(t, trace.errors)
}

func TestEnvironmentWorker_HandleItemTakesTheIDsFromItsOptionsOrElseTheEnvironment(t *testing.T) {
	other := itemOptions{WorkID: "other", EnvironmentID: "other", SessionID: "other"}
	each(t, map[string][2]itemOptions{"variables": {{}, itemIDs}, "options": {itemIDs, other}}, func(t *testing.T, c [2]itemOptions) {
		options, variables := c[0], c[1]
		t.Setenv("ANTHROPIC_WORK_ID", variables.WorkID)
		t.Setenv("ANTHROPIC_ENVIRONMENT_ID", variables.EnvironmentID)
		t.Setenv("ANTHROPIC_SESSION_ID", variables.SessionID)
		opts := workerOptions{handleItem: &options}.until(5).with(func(w *workerConfig) { w.EnvironmentID = "other" })

		trace := runWorkers(t, waitingOnA.dispatch(), opts)

		require.Equal(t, aRanA, trace.started())
		require.Equal(t, "stopped", trace.api.item().state)
	})
}

func TestEnvironmentWorker_HandleItemPicksItsCredential(t *testing.T) {
	type test struct{ key, secret, workersKey, keyVariable, secretVariable, want string }
	each(t, map[string]test{
		"key option":           {key: "option", workersKey: "worker", keyVariable: "variable", want: "option"},
		"worker's key":         {workersKey: "worker", keyVariable: "variable", want: "worker"},
		"key variable":         {keyVariable: "variable", want: "variable"},
		"secret option":        {secret: secretOf("option"), workersKey: "worker", secretVariable: secretOf("variable"), want: "option"},
		"secret variable":      {key: "option", secretVariable: secretOf("variable"), want: "variable"},
		"secret alone":         {secret: secretOf("token"), want: "token"},
		"secret without token": {secret: "not a payload", workersKey: "worker", want: "worker"},
	}, func(t *testing.T, c test) {
		t.Setenv("ANTHROPIC_ENVIRONMENT_KEY", c.keyVariable)
		t.Setenv("ANTHROPIC_WORK_SECRET", c.secretVariable)
		item := itemIDs
		item.EnvironmentKey, item.WorkSecret = c.key, c.secret

		trace := runWorkers(t, at(0), workerOptions{handleItem: &item}.with(func(w *workerConfig) { w.EnvironmentKey = c.workersKey }))

		require.Equal(t, []string{c.want}, trace.of().credentials())
	})
}

func TestEnvironmentWorker_HandleItemFailsWithoutARequestWhenSomethingIsMissing(t *testing.T) {
	for missing, item := range map[string]itemOptions{
		"ANTHROPIC_WORK_ID":         {EnvironmentID: environmentID, SessionID: sessionID},
		"ANTHROPIC_ENVIRONMENT_ID":  {WorkID: sessionID, SessionID: sessionID},
		"ANTHROPIC_SESSION_ID":      {WorkID: sessionID, EnvironmentID: environmentID},
		"ANTHROPIC_ENVIRONMENT_KEY": itemIDs,
		"carries no sessions token": {WorkID: sessionID, EnvironmentID: environmentID, SessionID: sessionID, WorkSecret: secretOf("")},
	} {
		trace := runWorkers(t, at(0), workerOptions{handleItem: &item}.with(func(w *workerConfig) { w.EnvironmentKey = "" }))

		require.ErrorContains(t, trace.errors["a"], missing)
		require.Empty(t, trace.requests)
	}
}

func TestEnvironmentWorker_HandleItemStopsTheItemAndReturnsItsFailure(t *testing.T) {
	each(t, map[string]stepsCase[int]{
		"deleted session":            {at(0).delete(true), 404},
		"refused read of the runner": {at(5).failFor("a", "list", 403, 1).closeStream("eof"), 403},
	}, func(t *testing.T, c stepsCase[int]) {
		trace := runWorkers(t, dispatched.and(c.steps), handling)

		requireStatus(t, c.want, trace.errors["a"])
		require.Equal(t, "stopped", trace.api.item().state)
	})
}

func TestEnvironmentWorker_HandleItemReturnsNilWhenTheLeaseOrTheSessionEnds(t *testing.T) {
	each(t, map[string]schedule{
		"lost":       requeuedAndClaimed(5),
		"stopping":   at(5).stopFromOutside(false),
		"terminated": at(5).terminate(),
	}, func(t *testing.T, steps schedule) {
		trace := runWorkers(t, dispatched.and(steps), handling)

		require.Empty(t, trace.cancelledAt)
		require.Empty(t, trace.errors)
	})
}

func TestEnvironmentWorker_HandleItemLogsAFailureWhenItsCredentialHasEnded(t *testing.T) {
	each(t, map[string]string{"at the stop": "stop", "during the cleanup": "heartbeat"}, func(t *testing.T, refused string) {
		steps := dispatched.at(28.5).failFor("a", "stream", 404, 1).failFor("a", refused, 401, 1).closeStream("eof")

		trace := runWorkers(t, steps, workerOptions{handleItem: &itemIDs, workOptions: workOptions{latency: 2}})

		require.Less(t, trace.of("stream")[1].respondedAt, trace.of("heartbeat")[1].respondedAt)
		require.Empty(t, trace.cancelledAt)
		require.Empty(t, trace.errors)
		require.Contains(t, trace.logs.String(), "work item failed after its lease was lost")
	})
}

func TestEnvironmentWorker_RunNeedsAnEnvironmentIDAndKey(t *testing.T) {
	each(t, map[string]func(*workerConfig){
		"no ID":  func(w *workerConfig) { w.EnvironmentID = "" },
		"no key": func(w *workerConfig) { w.EnvironmentKey = "" },
	}, func(t *testing.T, configure func(*workerConfig)) {
		trace := runWorkers(t, at(0), workerOptions{}.with(configure))

		require.ErrorContains(t, trace.errors["a"], "EnvironmentID and EnvironmentKey are required")
		require.Empty(t, trace.requests)
	})
}

func TestEnvironmentWorker_OptionThatCannotWorkIsRejectedWithoutARequest(t *testing.T) {
	for want, configure := range map[error]func(*workerConfig){
		agenttoolset.ErrUnrestrictedPathsUnsupported: func(w *workerConfig) { w.UnrestrictedPaths = true },
		environments.ErrMemorySyncIntervalTooShort:   func(w *workerConfig) { w.MemorySyncInterval = 4900 * time.Millisecond },
	} {
		each(t, map[string]workerOptions{"Run": {}, "HandleItem": handling}, func(t *testing.T, opts workerOptions) {
			trace := runWorkers(t, at(0), opts.with(configure))

			require.ErrorIs(t, trace.errors["a"], want)
			require.Empty(t, trace.requests)
		})
	}
}

func TestEnvironmentWorker_MaxIdleDecidesWhenTheItemOfAnIdleSessionIsStopped(t *testing.T) {
	each(t, map[string]workerCase[timeRange]{
		"default":  {endedTurn, until(200), after(60, 0.5)},
		"given":    {endedTurn, until(200).idleFor(7), after(7, 0.5)},
		"disabled": {endedTurn, until(200).idleFor(0), after(200)},
	}, func(t *testing.T, c workerCase[timeRange]) {
		trace := runWorkers(t, c.steps, c.opts)

		requireTimes(t, []timeRange{c.want}, trace.of("stop").times())
	})
}

func TestEnvironmentWorker_MaxConcurrentCallsDecidesWhenTheCallOfASecondThreadStarts(t *testing.T) {
	type test struct {
		limit          int
		secondStartsAt float64
	}
	eachOf(t, []test{{0, 40}, {2, 1}, {-1, 1}}, func(t *testing.T, c test) {
		steps := at(0).requiringAction(fakeCall{id: "a", thread: child, seconds: 40}).at(1).emitCalls(callB)

		trace := runWorkers(t, steps, until(60).with(func(w *workerConfig) { w.MaxConcurrentCalls = c.limit }))

		requireTimes(t, around(0, c.secondStartsAt), mapSlice(trace.starts, func(s timed[startedCall]) float64 { return s.at }))
	})
}

func attached(notes string) schedule {
	return at(0).attachMemory(map[string]string{"note.md": "v1"}, notes, "read_write")
}

func notesIn(t *testing.T) string { return filepath.Join(t.TempDir(), "notes") }

func turnWithCall(id string, now float64) schedule {
	return at(now).requiringAction(fakeCall{id: id}).at(now + 1).processInput(primary).endTurn(primary)
}

func TestEnvironmentWorker_FileToolsAreGivenTheMemoryFolders(t *testing.T) {
	eachOf(t, []string{"read_write", "read_only"}, func(t *testing.T, access string) {
		notes := notesIn(t)
		var contexts []*agenttoolset.AgentToolContext

		runWorkers(t, at(0).attachMemory(nil, notes, access), until(5).capturing(&contexts))

		require.Equal(t, []string{notes}, contexts[0].AllowedRoots)
		require.Equal(t, access == "read_only", slices.Contains(contexts[0].ReadOnlyRoots, notes))
	})
}

func TestEnvironmentWorker_MemoryStoreWithoutAMountPathIsDownloadedToTheWorkdir(t *testing.T) {
	trace := runWorkers(t, attached("").requiringAction(reading("memory/memstore_notes/note.md")), until(5).in(t.TempDir()).withTools())

	require.Equal(t, [][]string{{"v1"}}, trace.textsSent())
}

func TestEnvironmentWorker_MemoryFolderInTheWorkdirStaysConfinedToIt(t *testing.T) {
	workdir, outside := t.TempDir(), t.TempDir()
	file := filepath.Join(outside, "a.md")
	var contexts []*agenttoolset.AgentToolContext
	runWorkers(t, attached(""), until(5).in(workdir).capturing(&contexts))
	require.NoError(t, os.WriteFile(file, nil, 0o600))
	require.NoError(t, os.Symlink(outside, filepath.Join(workdir, "memory", "memstore_notes")))

	_, err := agenttoolset.BetaReadTool(contexts[0]).Execute(t.Context(), json.RawMessage(fmt.Sprintf(`{"file_path": %q}`, file)))

	require.ErrorContains(t, err, "path leads outside the root")
}

func TestEnvironmentWorker_SessionIsReadOnceForMemoryAndThenSkills(t *testing.T) {
	trace := runWorkers(t, attached(notesIn(t)).attachSkills("one"), until(5))

	require.Equal(t, []string{"heartbeat", "get", "memory_read", "skill", "skill_content", "stream"}, trace.of().kinds()[2:8])
}

func TestEnvironmentWorker_MemoryIsSyncedAfterACallOnceTheIntervalHasPassed(t *testing.T) {
	type test struct {
		interval float64
		syncs    []timeRange
	}
	final := after(111, 0.5)
	eachOf(t, []test{{10, append(around(20, 40, 60), final)}, {30, append(around(40), final)}, {300, []timeRange{final}}}, func(t *testing.T, c test) {
		opts := until(200).idleFor(50).with(func(w *workerConfig) { w.MemorySyncInterval = seconds(c.interval) })

		trace := runWorkers(t, attached(notesIn(t)).and(turnWithCall("1", 20)).and(turnWithCall("2", 40)).and(turnWithCall("3", 60)), opts)

		requireTimes(t, c.syncs, trace.of("memory_read").times()[1:])
	})
}

func writing(id, path, content string) fakeCall {
	return fakeCall{id: id, name: "write", extra: event{"input": event{"file_path": path, "content": content}}}
}

func editing(path, old, replacement string) fakeCall {
	return fakeCall{id: "a", name: "edit", extra: event{"input": event{"file_path": path, "old_string": old, "new_string": replacement}}}
}

func reading(path string) fakeCall {
	return fakeCall{id: "read", name: "read", extra: event{"input": event{"file_path": path}}}
}

const (
	notSaved     = "not saved to memory, so the change was not made"
	notConfirmed = "the memory store did not confirm the change, so read the file again before you retry"
	noAnswer     = notConfirmed + ": no answer within 30 seconds"
)

func TestEnvironmentWorker_WriteIsSavedBeforeItsResultAndWithoutAListing(t *testing.T) {
	eachOf(t, []string{"note.md", "new.md", `a\b.md`}, func(t *testing.T, name string) {
		notes := notesIn(t)
		note := filepath.Join(notes, name)

		trace := runWorkers(t, attached(notes).at(2).requiringAction(writing("a", note, "v2"), writing("b", note, "v3")), until(5).withTools())

		whileRunning := filter(trace.of("memory_read", "memory_write", "send"), func(r *workRequest) bool { return 1 < r.at && r.at < 5 })
		require.Equal(t, []string{"memory_write", "send", "memory_write", "send"}, workRequests(whileRunning).kinds())
		require.Equal(t, "v3", trace.api.memories[name])
		require.Equal(t, [][]string{{"wrote 2 bytes to " + note}, {"wrote 2 bytes to " + note}}, trace.textsSent())
	})
}

// bashIn answers with the note on memory files, or with "no note". The shell of the real tool would stop the fake clock.
func bashIn(notes string) anthropic.BetaTool {
	return funcTool{"bash", func(ctx context.Context, raw json.RawMessage) (blocks, error) {
		var input struct{ Command string }
		_ = json.Unmarshal(raw, &input)
		command := exec.Command("bash", "-c", input.Command)
		command.Dir = notes
		if err := command.Run(); err != nil {
			return nil, err
		}
		lease, _ := worklease.FromContext(ctx)
		return textBlocks(cmp.Or(lease.SaveMemoryFiles(ctx), "no note")), nil
	}}
}

func noteAbout(lines ...string) string {
	return "[These memory files are not saved, so each one is the only copy of its current content, including anything " +
		"you merged into it from files you deleted. That content is lost if the session ends first. Each line says why. " +
		"Fix what you can, for example by splitting a file that is too large. " +
		"A file is listed again only if it or its reason changes.\n" +
		strings.Join(lines, "\n") + "]"
}

const (
	notYet                  = "not uploaded yet, and the upload will be tried again"
	changedByAnotherSession = "another session changed this memory, so the next sync replaces this file with that version. " +
		"Then read the file and make your change again"
)

func TestEnvironmentWorker_FileThatBashChangedIsSavedBeforeTheResultAndWithoutAListing(t *testing.T) {
	eachOf(t, []string{"note.md", "new.md"}, func(t *testing.T, name string) {
		notes := notesIn(t)

		trace := runWorkers(t, attached(notes).at(2).requiringAction(bashCall("a", "printf v2 >"+name, primary)), until(5).withTools(bashIn(notes)))

		whileRunning := filter(trace.of("memory_read", "memory_write", "send"), func(r *workRequest) bool { return 1 < r.at && r.at < 5 })
		require.Equal(t, []string{"memory_write", "send"}, workRequests(whileRunning).kinds())
		require.Equal(t, "v2", trace.api.memories[name])
		require.Equal(t, [][]string{{"no note"}}, trace.textsSent())
	})
}

func TestEnvironmentWorker_BashResultsNameARefusedFileOnceForEachContent(t *testing.T) {
	notes := notesIn(t)
	var calls []fakeCall
	for n, command := range []string{"printf 123456789 >note.md", "true", "printf 0 >>note.md", "printf 12345678 >note.md"} {
		calls = append(calls, bashCall(fmt.Sprint(n), command, primary))
	}

	trace := runWorkers(t, attached(notes).acceptMemoryBytes(8).at(2).requiringAction(calls...), until(5).withTools(bashIn(notes)))

	note := noteAbout(notes + "/note.md: refused")
	require.Equal(t, [][]string{{note}, {"no note"}, {note}, {"no note"}}, trace.textsSent())
	require.Len(t, trace.of("memory_write"), 3)
}

func TestEnvironmentWorker_BashResultNamesAFileAgainWhenASyncFindsTheReason(t *testing.T) {
	notes := notesIn(t)
	steps := attached(notes).acceptMemoryBytes(8).at(1).failFor("a", "memory_write", 503, 2).
		at(20).requiringAction(bashCall("a", "printf 123456789 >note.md", primary)).at(21).processInput(primary).endTurn(primary).
		at(22).requiringAction(bashCall("b", "true", primary))

	trace := runWorkers(t, steps, until(25).withoutClientRetries().withTools(bashIn(notes)))

	require.Equal(t, [][]string{{noteAbout(notes + "/note.md: " + notYet)}, {noteAbout(notes + "/note.md: refused")}}, trace.textsSent())
}

func TestEnvironmentWorker_BashResultSaysWhyAFileIsNotSaved(t *testing.T) {
	type test struct {
		access, command, line string
		steps                 schedule
	}
	each(t, map[string]test{
		"binary":    {"read_write", `printf '\xff' >new.md`, "new.md: the file is not valid utf-8", at(1)},
		"read-only": {"read_only", "echo >new.md", "new.md: the memory store is read-only", at(1)},
		"no marker": {"read_write", "rm .anthropic-memory-store; echo >new.md", "new.md: the folder cannot sync without its original .anthropic-memory-store file", at(1)},
		"403":       {"read_write", "echo >new.md", "new.md: injected", at(1).failFor("a", "memory_write", 403, 2)},
		"429":       {"read_write", "echo >new.md", "new.md: " + notYet, at(1).failFor("a", "memory_write", 429, 2)},
		"503":       {"read_write", "echo >new.md", "new.md: " + notYet, at(1).failFor("a", "memory_write", 503, 2)},
	}, func(t *testing.T, c test) {
		notes := notesIn(t)
		steps := at(0).attachMemory(map[string]string{"note.md": "v1"}, notes, c.access).and(c.steps).at(2).requiringAction(bashCall("a", c.command, primary))

		trace := runWorkers(t, steps, until(5).withoutClientRetries().withTools(bashIn(notes)))

		require.Equal(t, [][]string{{noteAbout(notes + "/" + c.line)}}, trace.textsSent())
	})
}

func TestEnvironmentWorker_BashUploadDoesNotOverwriteAnotherSession(t *testing.T) {
	eachOf(t, []string{"note.md", "new.md"}, func(t *testing.T, name string) {
		notes := notesIn(t)
		steps := attached(notes).at(1).writeMemory(name, "theirs").at(2).requiringAction(bashCall("a", "echo mine >"+name, primary))

		trace := runWorkers(t, steps, until(5).withTools(bashIn(notes)))

		require.Equal(t, "theirs", trace.api.memories[name])
		require.Equal(t, [][]string{{noteAbout(notes + "/" + name + ": " + changedByAnotherSession)}}, trace.textsSent())
	})
}

func TestEnvironmentWorker_BashResultSaysThatTheFolderCannotBeRead(t *testing.T) {
	notes := notesIn(t)
	steps := attached(notes).at(2).requiringAction(bashCall("a", "cd ..; rm -r notes; touch notes", primary))

	trace := runWorkers(t, steps, until(5).withTools(bashIn(notes)))

	require.Equal(t, [][]string{{noteAbout(notes + ": the folder or a file in it cannot be read, so it cannot sync")}}, trace.textsSent())
}

func TestEnvironmentWorker_BashUploadWaitsForASync(t *testing.T) {
	notes := notesIn(t)
	steps := attached(notes).at(19).failFor("a", "memory_read", hang, 1).
		at(20).requiringAction(bashCall("a", "true", primary)).at(21).processInput(primary).endTurn(primary).
		at(22).requiringAction(bashCall("b", "echo >note.md", primary))

	trace := runWorkers(t, steps, until(30).withTools(bashIn(notes)))

	require.InDeltaSlice(t, []float64{20, 27}, trace.of("send").times(), 0.1)
	require.InDeltaSlice(t, []float64{30}, trace.of("memory_write").times(), 0.1)
}

func TestEnvironmentWorker_BashResultDoesNotNameAFileThatWasSavedWithoutAResponse(t *testing.T) {
	eachOf(t, []string{"note.md", "new.md"}, func(t *testing.T, name string) {
		notes := notesIn(t)
		steps := attached(notes).at(1).failForApplied("a", "memory_write", reset, 1, true).at(2).requiringAction(bashCall("a", "echo >"+name, primary))

		trace := runWorkers(t, steps, until(5).withoutClientRetries().withTools(bashIn(notes)))

		require.Equal(t, [][]string{{"no note"}}, trace.textsSent())
	})
}

func TestEnvironmentWorker_BashResultNamesTenFilesAtATimeByTheirMountPath(t *testing.T) {
	link := filepath.Join(t.TempDir(), "link")
	require.NoError(t, os.Symlink(t.TempDir(), link))
	notes := filepath.Join(link, "notes")
	steps := attached(notes).acceptMemoryBytes(8).at(2).requiringAction(bashCall("a", "for n in {10..21}; do printf 123456789 >$n; done", primary), bashCall("b", "true", primary))

	trace := runWorkers(t, steps, until(5).withTools(bashIn(notes)))

	var lines []string
	for n := 10; n < 22; n++ {
		lines = append(lines, fmt.Sprintf("%s/%d: refused", notes, n))
	}
	require.Equal(t, [][]string{
		{noteAbout(append(lines[:10:10], "and 2 more files, which the next bash results list")...)},
		{noteAbout(lines[10:]...)},
	}, trace.textsSent())
}

func TestEnvironmentWorker_BashResultWaitsFiveSecondsForAnUploadOnce(t *testing.T) {
	notes := notesIn(t)
	steps := attached(notes).at(1).failFor("a", "memory_write", hang, 99).
		at(2).requiringAction(bashCall("a", "touch {10..21}", primary), bashCall("b", "true", primary))

	trace := runWorkers(t, steps, until(10).withTools(bashIn(notes)))

	require.InDeltaSlice(t, []float64{7, 7}, trace.of("send").times(), 0.1)
	var lines []string
	for n := 10; n < 22; n++ {
		lines = append(lines, fmt.Sprintf("%s/%d: %s", notes, n, notYet))
	}
	require.Equal(t, [][]string{
		{noteAbout(append(lines[:10:10], "and 2 more files, which the next bash results list")...)},
		{noteAbout(lines[10:]...)},
	}, trace.textsSent())
}

func TestEnvironmentWorker_BashCallThatHasNothingToUploadDoesNotWaitForASync(t *testing.T) {
	eachOf(t, []string{"true", "printf 123456789 >note.md"}, func(t *testing.T, first string) {
		notes := notesIn(t)
		steps := attached(notes).acceptMemoryBytes(8).at(19).failFor("a", "memory_read", hang, 1).
			at(20).requiringAction(bashCall("a", first, primary), bashCall("b", "true", primary))

		trace := runWorkers(t, steps, until(25).withTools(bashIn(notes)))

		require.InDeltaSlice(t, []float64{20, 20}, trace.of("send").times(), 0.1)
	})
}

func TestEnvironmentWorker_BashChangeIsSavedWhenItIsMadeAgainAfterAConflict(t *testing.T) {
	notes := notesIn(t)
	steps := attached(notes).at(1).writeMemory("note.md", "theirs").
		at(2).requiringAction(bashCall("a", "printf mine >note.md", primary)).at(3).processInput(primary).endTurn(primary).
		at(4).requiringAction(bashCall("b", "printf mine >note.md", primary))

	trace := runWorkers(t, steps, until(25).withTools(bashIn(notes)))

	require.Equal(t, []string{"no note"}, trace.textsSent()[1])
	require.Equal(t, map[string]string{"note.md": "mine"}, trace.api.memories)
}

func TestEnvironmentWorker_WriteToAFolderBelowASymlinkIsSavedBeforeItsResult(t *testing.T) {
	link := filepath.Join(t.TempDir(), "link")
	require.NoError(t, os.Symlink(t.TempDir(), link))
	notes := filepath.Join(link, "notes")

	trace := runWorkers(t, attached(notes).at(2).requiringAction(writing("a", notes+"/note.md", "v2")), until(5).withTools())

	require.Equal(t, []string{"memory_write", "send"}, trace.of("memory_write", "send").kinds())
}

func TestEnvironmentWorker_WriteOutsideTheMemoryFoldersSendsNoMemoryRequest(t *testing.T) {
	notes := notesIn(t)
	other := notes + "-other.md"

	trace := runWorkers(t, attached(notes).requiringAction(writing("a", other, "v1")), until(5).in(filepath.Dir(notes)).withTools())

	require.FileExists(t, other)
	require.Empty(t, trace.of("memory_write"))
}

func TestEnvironmentWorker_WriteByToolsThatWereNotToldOfAReadOnlyStoreIsNotUploaded(t *testing.T) {
	notes := notesIn(t)
	write := agenttoolset.BetaWriteTool(&agenttoolset.AgentToolContext{Workdir: filepath.Dir(notes)})
	steps := at(0).attachMemory(nil, notes, "read_only").requiringAction(writing("a", notes+"/new.md", "v1"))

	trace := runWorkers(t, steps, until(5).withTools(write))

	require.Equal(t, []bool{false}, trace.errorsSent())
	require.Empty(t, trace.of("memory_write"))
}

func TestEnvironmentWorker_WriteThatTheStoreRefusesFailsAndChangesNothing(t *testing.T) {
	type test struct{ tool, name, read string }
	eachOf(t, []test{{"write", "new.md", "no such file or directory"}, {"write", "note.md", "v1"}, {"edit", "note.md", "v1"}}, func(t *testing.T, c test) {
		notes := notesIn(t)
		note := filepath.Join(notes, c.name)
		call := map[string]fakeCall{"write": writing("a", note, "123456789"), "edit": editing(note, "v1", "123456789")}[c.tool]

		trace := runWorkers(t, attached(notes).acceptMemoryBytes(8).requiringAction(call, reading(note)), until(5).withTools())

		require.True(t, trace.errorsSent()[0])
		require.Equal(t, []string{c.tool + ": " + note + ": " + notSaved + ": refused"}, trace.textsSent()[0])
		require.Contains(t, trace.textsSent()[1][0], c.read)
		require.Len(t, trace.api.memoryWrites, 1)
	})
}

func TestEnvironmentWorker_WriteFailsWhenItsUploadFails(t *testing.T) {
	errors := map[int]string{403: notSaved + ": injected", 503: notConfirmed + ": injected", reset: notConfirmed + ": connection error", hang: noAnswer}
	eachEntry(t, errors, func(t *testing.T, status int, want string) {
		notes := notesIn(t)
		note := notes + "/note.md"
		steps := attached(notes).at(1).failFor("a", "memory_write", status, 1).at(2).requiringAction(writing("a", note, "v2"), reading(note))

		trace := runWorkers(t, steps, until(40).withoutClientRetries().withTools())

		require.Equal(t, [][]string{{"write: " + note + ": " + want}, {"v1"}}, trace.textsSent())
		require.Contains(t, trace.logs.String(), "failed to save memory")
		require.Equal(t, status == reset, strings.Contains(trace.logs.String(), "connection reset"))
		require.Equal(t, map[string]string{"note.md": "v1"}, trace.api.memories)
	})
}

func TestEnvironmentWorker_WriteThatWasSavedWithoutAResponseStaysSaved(t *testing.T) {
	type test struct {
		name    string
		retried bool
	}
	eachOf(t, []test{{"note.md", false}, {"note.md", true}, {"new.md", false}, {"new.md", true}}, func(t *testing.T, c test) {
		notes := notesIn(t)
		calls := []fakeCall{writing("a", notes+"/"+c.name, "v2")}
		failed, saved := []bool{true}, map[string]string{"note.md": "v1"}
		saved[c.name] = "v2"
		if c.retried {
			calls = append(calls, writing("b", notes+"/"+c.name, "v2"))
			failed = append(failed, false)
		}
		steps := attached(notes).at(1).failForApplied("a", "memory_write", reset, 1, true).at(2).requiringAction(calls...).at(5).terminate()

		trace := runWorkers(t, steps, until(10).withoutClientRetries().withTools())

		require.Equal(t, failed, trace.errorsSent())
		require.Equal(t, saved, trace.api.memories)
	})
}

func TestEnvironmentWorker_WriteThatWasSavedWithoutAResponseIsTrackedAfterAnotherWriteFails(t *testing.T) {
	failures := map[string]schedule{
		"refused":                     at(1).failFor("a", "memory_write", 400, 1),
		"not confirmed":               at(1).failFor("a", "memory_write", 503, 1),
		"conflict and failed listing": at(1).failFor("a", "memory_read", 0, 1).failFor("a", "memory_read", 503, 1),
		"conflict and failed sync":    at(1).failFor("a", "memory_read", 0, 2).failFor("a", "memory_read", 503, 1),
	}
	each(t, failures, func(t *testing.T, failure schedule) {
		type test struct {
			name    string
			changes schedule
			want    string
		}
		eachOf(t, []test{
			{"note.md", at(4).writeNote("note.md", "later"), "later"},
			{"new.md", at(4).writeNote("new.md", "later"), "later"},
			{"note.md", at(4), "v2"},
			{"new.md", at(4), "v2"},
		}, func(t *testing.T, c test) {
			notes := notesIn(t)
			steps := attached(notes).at(1).failForApplied("a", "memory_write", reset, 1, true).and(failure).
				at(2).requiringAction(writing("a", notes+"/"+c.name, "v2"), writing("b", notes+"/"+c.name, "v3")).
				and(c.changes).at(5).terminate()

			trace := runWorkers(t, steps, until(10).withoutClientRetries().withTools())

			require.Equal(t, []bool{true, true}, trace.errorsSent())
			require.Equal(t, c.want, trace.api.memories[c.name])
		})
	})
}

func TestEnvironmentWorker_LaterChangeIsUploadedOverTwoWritesThatWereSavedWithoutAResponse(t *testing.T) {
	changes := map[string]schedule{"later": at(4).writeNote("note.md", "later"), "v2": at(4)}
	eachEntry(t, changes, func(t *testing.T, want string, change schedule) {
		notes := notesIn(t)
		// The first write has the same content as the file, so the second one's precondition holds.
		steps := attached(notes).at(1).failForApplied("a", "memory_write", reset, 2, true).
			at(2).requiringAction(writing("a", notes+"/note.md", "v1"), writing("b", notes+"/note.md", "v2")).
			and(change).at(5).terminate()

		trace := runWorkers(t, steps, until(10).withoutClientRetries().withTools())

		require.Equal(t, []bool{true, true}, trace.errorsSent())
		require.Equal(t, map[string]string{"note.md": want}, trace.api.memories)
	})
}

func TestEnvironmentWorker_FileRemovedAfterAWriteThatWasSavedWithoutAResponseStaysInTheStore(t *testing.T) {
	notes := notesIn(t)
	steps := attached(notes).at(1).failForApplied("a", "memory_write", reset, 1, true).
		at(2).requiringAction(writing("a", notes+"/note.md", "v2")).at(4).removeNote("note.md").at(5).terminate()

	trace := runWorkers(t, steps, until(10).withoutClientRetries().withTools())

	require.Equal(t, map[string]string{"note.md": "v2"}, trace.api.memories)
}

func TestEnvironmentWorker_WriteSucceedsWhenTheClientRetriesAnUploadThatWasSaved(t *testing.T) {
	notes := notesIn(t)
	note := notes + "/note.md"
	steps := attached(notes).at(1).failForApplied("a", "memory_write", reset, 1, true).at(2).requiringAction(writing("a", note, "v2"), reading(note))

	trace := runWorkers(t, steps, until(60).withTools())

	require.Equal(t, []string{"memory_write", "memory_write", "send", "send"}, trace.of("memory_write", "send").kinds())
	require.Equal(t, []int{reset, 409}, trace.of("memory_write").statuses())
	require.Equal(t, [][]string{{"wrote 2 bytes to " + note}, {"v2"}}, trace.textsSent())
	require.Equal(t, map[string]string{"note.md": "v2"}, trace.api.memories)
}

func TestEnvironmentWorker_WriteFailsWhenASyncDoesNotEnd(t *testing.T) {
	notes := notesIn(t)
	note := notes + "/note.md"
	steps := attached(notes).startTurn(primary).at(5).failFor("a", "memory_read", hang, 2).
		at(20).emitCalls(reading(note)).at(21).processInput(primary).emitCalls(writing("a", note, "v2"))

	trace := runWorkers(t, steps, until(55).withTools())

	require.Equal(t, []string{"write: " + note + ": " + noAnswer}, trace.textsSent()[1])
}

func TestEnvironmentWorker_RequestOfASyncIsCutOffAfter30Seconds(t *testing.T) {
	each(t, map[string]schedule{
		"list":    at(5).failFor("a", "memory_read", hang, 1),
		"get":     at(5).writeMemory("note.md", "theirs").failFor("a", "memory_read", 0, 1).failFor("a", "memory_read", hang, 1),
		"delete":  at(5).removeNote("note.md").failFor("a", "memory_write", hang, 1),
		"rebuild": at(5).removeNote("note.md").removeNote(environments.MarkerPath).failFor("a", "memory_read", hang, 1),
	}, func(t *testing.T, steps schedule) {
		calls := turnWithCall("a", 20).and(turnWithCall("b", 55))

		trace := runWorkers(t, attached(notesIn(t)).and(steps).and(calls), until(100))

		hung := filter(trace.of("memory_read", "memory_write"), func(r *workRequest) bool { return r.status == hang })
		require.Len(t, hung, 1)
		requireWithin(t, after(hung[0].at+30), hung[0].respondedAt)
	})
}

func TestEnvironmentWorker_DownloadIsNotCutOffAfter30Seconds(t *testing.T) {
	trace := runWorkers(t, attached(notesIn(t)).failFor("a", "memory_read", hang, 1), until(45))

	require.Len(t, trace.of("memory_read"), 1)
	requireWithin(t, after(45), trace.of("memory_read")[0].respondedAt)
}

func TestEnvironmentWorker_WriteToAMemoryThatAnotherSessionChangedFailsAndGetsThatVersion(t *testing.T) {
	type test struct{ name, content string }
	eachOf(t, []test{{"note.md", "mine"}, {"note.md", "v1"}, {"new.md", "mine"}}, func(t *testing.T, c test) {
		notes := notesIn(t)
		note := filepath.Join(notes, c.name)
		steps := attached(notes).at(1).writeMemory(c.name, "theirs").
			at(2).requiringAction(writing("a", note, c.content), reading(note), writing("b", note, "merged"))

		trace := runWorkers(t, steps, until(5).withTools())

		require.Equal(t, []bool{true, false, false}, trace.errorsSent())
		require.Equal(t, []string{"write: " + note + ": " + notSaved + ": refused. Read the file again before you retry."}, trace.textsSent()[0])
		require.Equal(t, []string{"theirs"}, trace.textsSent()[1])
		require.Equal(t, "merged", trace.api.memories[c.name])
	})
}

func TestEnvironmentWorker_WriteToAMemoryThatAnotherSessionDeletedCreatesItAgain(t *testing.T) {
	eachOf(t, []string{"mine", "v1"}, func(t *testing.T, content string) {
		notes := notesIn(t)
		steps := attached(notes).at(1).deleteMemory("note.md").at(2).requiringAction(writing("a", notes+"/note.md", content))

		trace := runWorkers(t, steps, until(5).withTools())

		require.Equal(t, []bool{false}, trace.errorsSent())
		require.Equal(t, []int{404, 200}, trace.of("memory_write").statuses())
		require.Equal(t, map[string]string{"note.md": content}, trace.api.memories)
	})
}

func TestEnvironmentWorker_EditFailsWhenASyncReplacesTheFileWhileItWaits(t *testing.T) {
	notes := notesIn(t)
	note := notes + "/note.md"
	steps := attached(notes).startTurn(primary).at(10).writeMemory("note.md", "theirs").
		at(20).emitCalls(reading(note)).at(21.6).processInput(primary).emitCalls(editing(note, "v1", "mine"))
	opts := until(40).withTools()
	opts.latency = 1

	trace := runWorkers(t, steps, opts)

	require.Equal(t, []string{"edit: " + note + ": " + notSaved + ": the file changed in the meantime. Read it again before you retry."}, trace.textsSent()[1])
	require.Equal(t, map[string]string{"note.md": "theirs"}, trace.api.memories)
}

func TestEnvironmentWorker_WriteThatCannotBeSavedFailsWithoutARequest(t *testing.T) {
	type test struct {
		steps schedule
		call  func(notes string) fakeCall
		want  string
	}
	each(t, map[string]test{
		"the marker": {
			at(1), func(notes string) fakeCall { return writing("a", notes+"/"+environments.MarkerPath, "v2") },
			notSaved + ": this file marks the folder as a memory store.",
		},
		"the marker in another letter case": {
			at(1), func(notes string) fakeCall {
				return writing("a", notes+"/"+strings.ToUpper(environments.MarkerPath), "v2")
			}, notSaved + ": this file marks the folder as a memory store.",
		},
		"marker removed": {
			at(1).removeNote(environments.MarkerPath), func(notes string) fakeCall { return writing("a", notes+"/note.md", "v2") },
			notSaved + ": the folder cannot sync without its original .anthropic-memory-store file.",
		},
		"the folder": {
			at(1), func(notes string) fakeCall { return writing("a", notes, "v2") }, notSaved + `: not a regular file: "."`,
		},
		"below a file": {
			at(1), func(notes string) fakeCall { return writing("a", notes+"/note.md/new.md", "v2") }, notSaved + `: not a directory: "note.md/new.md"`,
		},
		"binary file": {
			at(1).writeNote("new.md", "v1\xff"), func(notes string) fakeCall { return editing(notes+"/new.md", "v1", "v2") },
			notSaved + ": the file is not valid utf-8",
		},
	}, func(t *testing.T, c test) {
		notes := notesIn(t)

		trace := runWorkers(t, attached(notes).and(c.steps).at(2).requiringAction(c.call(notes)), until(5).withTools())

		require.Equal(t, []bool{true}, trace.errorsSent())
		require.True(t, strings.HasSuffix(trace.textsSent()[0][0], c.want), trace.textsSent())
		require.Empty(t, trace.of("memory_write"))
	})
}

func TestEnvironmentWorker_FileThatIsWrittenAndRemovedAfterAToolWasStoppedIsDeleted(t *testing.T) {
	notes := notesIn(t)
	steps := attached(notes).running(child).emitCalls(fakeCall{id: "c", thread: child, seconds: 40}).requireAction(child).at(6).interruptThread(child).
		at(7).emitCalls(writing("a", notes+"/new.md", "v1")).at(8).removeNote("new.md").at(9).terminate()
	opts := until(60).with(func(w *workerConfig) {
		w.ToolsFunc = func(env *agenttoolset.AgentToolContext) []anthropic.BetaTool {
			return append(slices.Clip(w.Tools), agenttoolset.BetaWriteTool(env))
		}
	})
	opts.stopWhenCancelled = true

	trace := runWorkers(t, steps, opts)

	require.Equal(t, []string{created("new.md", "v1"), deleted("new.md", "v1")}, trace.api.memoryWrites)
}

func TestEnvironmentWorker_SyncIsInterruptedWhenServingEnds(t *testing.T) {
	endings := map[string]schedule{"stopping": at(25).stopFromOutside(false), "cancelled": at(30).cancel("a"), "terminated": at(30).terminate()}
	each(t, endings, func(t *testing.T, ending schedule) {
		steps := attached(notesIn(t)).at(10).failFor("a", "memory_read", hang, 1).and(turnWithCall("1", 20))

		trace := runWorkers(t, steps.and(ending), workerOptions{})

		requireTimes(t, around(30), trace.of("stop").times())
		require.NotContains(t, trace.logs.String(), "memory sync failed")
	})
}

func TestEnvironmentWorker_InterruptedSyncDoesNotGoOnWithTheOtherFiles(t *testing.T) {
	notes := notesIn(t)
	steps := at(0).requiringAction(fakeCall{id: "a", seconds: 20}).
		at(5).writeNote("local.md", "local").attachMemory(map[string]string{"remote.md": "remote"}, notes, "read_write").
		failFor("a", "memory_write", hang, 1)

	trace := runWorkers(t, attached(notes).and(steps), until(25))

	require.NotContains(t, trace.logs.String(), "level=WARN")
	require.Equal(t, map[string]string{"note.md": "v1", "local.md": "local", "remote.md": "remote"}, trace.api.memories)
}

func TestEnvironmentWorker_EditOfAFileThatASyncUploadedBeforeItWasInterruptedIsSaved(t *testing.T) {
	each(t, map[string]schedule{"cancelled": at(25).cancel("a"), "terminated": at(25).terminate()}, func(t *testing.T, ending schedule) {
		steps := at(0).startTurn(primary).
			at(5).writeNote("a.md", "first").writeNote("b.md", "b").writeNote("c.md", "c").
			failFor("a", "memory_write", letThrough, 1).failFor("a", "memory_write", hang, 1).
			at(20).emitCalls(callA).at(22).writeNote("a.md", "second")

		trace := runWorkers(t, attached(notesIn(t)).and(steps).and(ending), workerOptions{})

		require.Equal(t, map[string]string{"note.md": "v1", "a.md": "second", "b.md": "b", "c.md": "c"}, trace.api.memories)
	})
}

func TestEnvironmentWorker_FinalSyncSendsTheLastChangesWhenTheSessionGoesIdle(t *testing.T) {
	noDeletions := func(w *workerConfig) { w.MemorySyncDeletions = environments.MemorySyncDeletionsDisabled }
	each(t, map[string]workerCase[[]string]{
		"edit":     {at(5).writeNote("note.md", "last"), until(200), []string{updated("note.md", "last", "v1")}},
		"deletion": {at(45).removeNote("note.md"), until(200), []string{deleted("note.md", "v1")}},
		"cancelled once it has begun": {
			at(45).removeNote("note.md").failFor("a", "memory_read", 503, 2), until(50.7), []string{deleted("note.md", "v1")},
		},
		"deletions disabled": {
			at(5).removeNote("note.md").writeNote("new.md", "new"), until(200).with(noDeletions), []string{created("new.md", "new")},
		},
	}, func(t *testing.T, c workerCase[[]string]) {
		trace := runWorkers(t, attached(notesIn(t)).and(endedTurn).and(c.steps), c.opts.idleFor(50))

		require.Equal(t, c.want, trace.api.memoryWrites)
		require.NotContains(t, trace.logs.String(), "cut off")
	})
}

func TestEnvironmentWorker_WritesAreUploadedAndDeletionsAreNotSentAfterAnUncleanEnd(t *testing.T) {
	each(t, map[string]schedule{
		"cancelled":      at(20).cancel("a"),
		"stopping":       at(20).stopFromOutside(false),
		"lease lost":     requeuedAndClaimed(20),
		"runner refused": at(20).failFor("a", "get", 403, 1).closeStream("eof"),
	}, func(t *testing.T, ending schedule) {
		notes := notesIn(t)
		edits := at(5).removeNote("note.md").writeNote("new.md", "new")

		trace := runWorkers(t, attached(notes).and(edits).and(ending), until(60))

		require.Equal(t, []string{created("new.md", "new")}, trace.api.memoryWrites)
		require.NoDirExists(t, notes)
	})
}

func TestEnvironmentWorker_FileThatIsMissingWhenAToolIsStoppedIsNotDeleted(t *testing.T) {
	removed := at(5).removeNote("note.md")
	interrupted := at(0).requiringAction(aFor40s).at(6).interrupt()
	subagentInterrupted := at(0).running(child).emitCalls(fakeCall{id: "c", thread: child, seconds: 40}).requireAction(child).at(6).interruptThread(child)
	each(t, map[string]stepsCase[[]string]{
		"session terminated":       {removed.and(at(0).requiringAction(aFor40s).at(6).terminate()), nil},
		"interrupted":              {removed.and(interrupted), nil},
		"timed out":                {removed.and(at(0).requiringAction(fakeCall{id: "a", seconds: 400}).at(330).terminate()), nil},
		"then a call finished":     {removed.and(interrupted.at(7).startTurn(primary).emitCalls(callB).at(8).terminate()), nil},
		"then put back and edited": {removed.and(interrupted.at(7).writeNote("note.md", "v2").at(8).terminate()), []string{updated("note.md", "v2", "v1")}},
		"removed afterward":        {subagentInterrupted.at(7).removeNote("note.md").emitCalls(callB).at(8).terminate(), []string{deleted("note.md", "v1")}},
		"made and removed afterward": {
			interrupted.at(7).startTurn(primary).writeNote("my-note.md", "v1").at(8).endTurn(primary).at(9).removeNote("my-note.md").at(10).terminate(),
			[]string{created("my-note.md", "v1"), deleted("my-note.md", "v1")},
		},
		"failed and not cancelled": {removed.and(at(0).requiringAction(fakeCall{id: "a", seconds: 6, output: "fail"}).at(7).terminate()), []string{deleted("note.md", "v1")}},
	}, func(t *testing.T, c stepsCase[[]string]) {
		opts := until(500)
		opts.stopWhenCancelled = true

		trace := runWorkers(t, attached(notesIn(t)).at(1).writeNote("new.md", "new").and(c.steps), opts)

		require.Contains(t, trace.api.memories, "new.md")
		require.ElementsMatch(t, c.want, filter(trace.api.memoryWrites, func(write string) bool { return strings.Contains(write, "note.md") }))
	})
}

func TestEnvironmentWorker_MemoryIsNotSyncedForACallThatFinishesAfterTheLeaseEnded(t *testing.T) {
	steps := attached(notesIn(t)).requiringAction(aFor40s).at(5).stopFromOutside(true)

	trace := runWorkers(t, steps, until(60))

	require.NotContains(t, trace.logs.String(), "memory sync failed")
}

func TestEnvironmentWorker_LastEditIsUploadedAfterAFinalSyncThatFailedOrWasCutOff(t *testing.T) {
	each(t, map[string]stepsCase[float64]{
		"failed":  {at(5).failFor("a", "memory_read", 403, 1), 50},
		"cut off": {at(5).failFor("a", "memory_read", hang, 1), 80},
	}, func(t *testing.T, c stepsCase[float64]) {
		steps := attached(notesIn(t)).and(endedTurn).at(5).writeNote("note.md", "last").and(c.steps)

		trace := runWorkers(t, steps, until(200).idleFor(50))

		requireTimes(t, []timeRange{after(c.want, 0.5)}, trace.of("memory_write").times())
		require.Equal(t, map[string]string{"note.md": "last"}, trace.api.memories)
	})
}

func TestEnvironmentWorker_FlushIsCutOffAndLogsWhatItDidNotUpload(t *testing.T) {
	notes := notesIn(t)
	edits := at(5).writeNote("one.md", "only copy").writeNote("two.md", "only copy")

	trace := runWorkers(t, attached(notes).and(edits).failFor("a", "memory_write", hang, 1), until(20))

	requireTimes(t, around(50), trace.of("stop").times())
	require.Len(t, trace.api.memoryWrites, 1)
	require.Contains(t, trace.logs.String(), "memory flush cut off after 30s")
	require.NoDirExists(t, notes)
}

func TestEnvironmentWorker_LeaseIsKeptUntilTheMemoryIsSaved(t *testing.T) {
	steps := at(5).writeNote("note.md", "last").failFor("a", "memory_write", hang, 2)

	trace := runWorkers(t, attached(notesIn(t)).and(endedTurn).and(steps), until(200).idleFor(50))

	requireTimes(t, around(0, 30, 60, 90), trace.of("heartbeat").times())
	requireTimes(t, []timeRange{after(110, 0.5)}, trace.of("stop").times())
	require.Contains(t, trace.logs.String(), "final memory sync cut off after 30s")
}

func TestEnvironmentWorker_MemoryIsSavedAfterTheToolsAreClosed(t *testing.T) {
	notes := notesIn(t)
	writesOnClose := closingTool{running(nil), func() { _ = os.WriteFile(notes+"/note.md", []byte("from a running process"), 0o600) }}

	trace := runWorkers(t, attached(notes).and(endedTurn), until(200).withToolsFunc(writesOnClose))

	require.Equal(t, map[string]string{"note.md": "from a running process"}, trace.api.memories)
}

func TestEnvironmentWorker_InterruptedDownloadRemovesItsFolderAndIsNotAFailure(t *testing.T) {
	each(t, stoppingOrCancelledAt5, func(t *testing.T, ending schedule) {
		notes := notesIn(t)
		steps := attached(notes).dispatch().failFor("a", "memory_read", hang, 1).and(ending)

		trace := runWorkers(t, steps, workerOptions{handleItem: &itemWithToken}.until(60))

		require.NoDirExists(t, notes)
		require.Empty(t, trace.errors)
		require.Less(t, trace.exited["a"], 31.0)
	})
}

func TestEnvironmentWorker_WritesAreUploadedWhenTheSessionGoesIdle(t *testing.T) {
	each(t, map[string]schedule{
		"turn ended":         at(7).endTurn(primary),
		"waiting on the app": at(7).emitCalls(askB).requireAction(primary),
		"idle was not read":  at(7).lose(9).endTurn(primary).closeStream("eof"),
	}, func(t *testing.T, idle schedule) {
		notes := notesIn(t)
		steps := attached(notes).startTurn(primary).at(5).writeNote("note.md", "v2").removeNote("other.md")

		trace := runWorkers(t, at(0).attachMemory(map[string]string{"other.md": "v1"}, notes, "read_write").and(steps).and(idle), until(20))

		requireTimes(t, []timeRange{{7, 8}}, trace.of("memory_write").times())
		require.Equal(t, []string{updated("note.md", "v2", "v1")}, trace.api.memoryWrites)
	})
}

func TestEnvironmentWorker_UploadAtIdleIsSkippedWhileACallIsRunning(t *testing.T) {
	each(t, map[string]schedule{
		"idle event": at(5).requireAction(primary),
		"reconnect":  at(1).requireAction(primary).at(5).closeStream("eof"),
	}, func(t *testing.T, idle schedule) {
		steps := attached(notesIn(t)).startTurn(primary).emitCalls(aFor10s).at(4).writeNote("note.md", "half").at(9).writeNote("note.md", "whole")

		trace := runWorkers(t, steps.and(idle), until(12))

		require.Equal(t, []string{updated("note.md", "whole", "v1")}, trace.api.memoryWrites)
	})
}

func TestEnvironmentWorker_WriteInFlightFinishesWhenServingEnds(t *testing.T) {
	each(t, map[string]schedule{"cancelled": at(42.7).cancel("a"), "terminated": at(42.7).terminate()}, func(t *testing.T, ending schedule) {
		steps := attached(notesIn(t)).startTurn(primary).at(40).writeNote("note.md", "v2").endTurn(primary).at(42.5).writeNote("note.md", "v3")
		opts := until(90)
		opts.latency = 2

		trace := runWorkers(t, steps.and(ending), opts)

		require.Equal(t, []string{updated("note.md", "v2", "v1"), updated("note.md", "v3", "v2")}, trace.api.memoryWrites)
		require.Equal(t, []int{200, 200}, trace.of("memory_write").statuses())
	})
}

func TestEnvironmentWorker_ReconnectToARunningSessionUploadsNothing(t *testing.T) {
	steps := attached(notesIn(t)).startTurn(primary).at(5).writeNote("note.md", "v2").at(10).closeStream("eof")

	trace := runWorkers(t, steps, until(20))

	requireTimes(t, around(20), trace.of("memory_write").times())
}

func TestEnvironmentWorker_UploadAtIdleDoesNotDelayResultsAndDelaysTheStopByAtMost30Seconds(t *testing.T) {
	steps := attached(notesIn(t)).startTurn(primary).at(5).writeNote("note.md", "v2").failFor("a", "memory_write", hang, 1).endTurn(primary).
		at(6).startTurn(primary).emitCalls(callA).at(7).terminate()

	trace := runWorkers(t, steps, workerOptions{})

	requireTimes(t, around(6), trace.of("send").times())
	requireTimes(t, around(35), trace.of("stop").times())
	require.Equal(t, map[string]string{"note.md": "v2"}, trace.api.memories)
}

func TestEnvironmentWorker_UploadAtIdleIsCutOffAfter30SecondsAndSyncsDoNotOverlap(t *testing.T) {
	steps := attached(notesIn(t)).startTurn(primary).at(20).writeNote("note.md", "v2").failFor("a", "memory_write", hang, 1).endTurn(primary).
		at(21).startTurn(primary).emitCalls(callA)

	trace := runWorkers(t, steps, until(60))

	requireTimes(t, around(20, 50), trace.of("memory_write").times())
}

func TestEnvironmentWorker_ItemFailsWhenItHasMemoryAndNoToken(t *testing.T) {
	trace := runWorkers(t, attached(notesIn(t)).requiringAction(callA).dispatch(), handling)

	require.ErrorIs(t, trace.errors["a"], environments.ErrSessionMemoryNoToken)
	require.Equal(t, []string{"heartbeat", "get", "stop"}, trace.of().kinds())
}

func TestEnvironmentWorker_ItemFailsBeforeSkillsAreDownloadedWhenItsMemoryCannotBe(t *testing.T) {
	notes := notesIn(t)
	steps := attached(notes).attachSkills("one").failFor("a", "memory_read", 403, 1).dispatch()

	trace := runWorkers(t, steps, workerOptions{handleItem: &itemWithToken})

	require.ErrorAs(t, trace.errors["a"], new(*environments.SessionMemoryError))
	require.Equal(t, []string{"heartbeat", "get", "memory_read", "stop"}, trace.of().kinds())
	require.NoDirExists(t, notes)
}

func TestEnvironmentWorker_ItemFailsAndDoesNotChangeTheFolderWhenOneIsAlreadyThere(t *testing.T) {
	notes := t.TempDir()
	require.NoError(t, os.WriteFile(notes+"/left-behind.md", []byte("from a dead run"), 0o600))

	trace := runWorkers(t, attached(notes).requiringAction(callA).dispatch(), workerOptions{handleItem: &itemWithToken})

	require.ErrorAs(t, trace.errors["a"], new(*environments.SessionMemoryError))
	require.Equal(t, []string{"heartbeat", "get", "stop"}, trace.of().kinds())
	require.Equal(t, []string{"left-behind.md"}, namesIn(t, notes))
}

func TestEnvironmentWorker_ItemIsServedWithoutMemoryWhenSyncIsDisabled(t *testing.T) {
	eachOf(t, []any{secretOf("token_0"), nil}, func(t *testing.T, secret any) {
		steps := attached(notesIn(t)).setSecret(secret).requiringAction(callA)

		trace := runWorkers(t, steps, until(20).with(func(w *workerConfig) { w.MemorySyncInterval = -1 }))

		require.Equal(t, aRanA, trace.started())
		require.Empty(t, trace.of("memory_read", "memory_write"))
	})
}

func TestEnvironmentWorker_EachItemHasASpanThatIsAChildOfTheSpanOfTheContext(t *testing.T) {
	recorder := newSpanRecorder()
	opts := workerOptions{workOptions: tracedBy(recorder)}.idleFor(1)
	var app trace.Span
	opts.ctx, app = recorder.Tracer("app").Start(context.Background(), "app")

	runWorkers(t, endedTurn.at(70).message(), opts)

	require.Equal(t, []trace.SpanID{app.SpanContext().SpanID(), app.SpanContext().SpanID()}, parentIDs(spansNamed(recorder, workSpan)))
}

func TestEnvironmentWorker_RequestsAndToolsForAnItemAreInItsSpan(t *testing.T) {
	work := "anthropic.environments.work."
	eachOf(t, []string{work + "ack", work + "heartbeat", work + "stop", "anthropic.sessions.events.list", sendSpan, bashSpan}, func(t *testing.T, name string) {
		recorder := newSpanRecorder()

		runWorkers(t, waitingOnA, workerOptions{workOptions: tracedBy(recorder)}.until(5))

		require.Equal(t, spanIDs(spansNamed(recorder, workSpan)), parentIDs(spansNamed(recorder, name)))
	})
}

func TestEnvironmentWorker_LastUploadOfMemoryIsInTheSpanOfTheItem(t *testing.T) {
	recorder := newSpanRecorder()

	runWorkers(t, attached(notesIn(t)).at(1).writeNote("new.md", "new"), workerOptions{workOptions: tracedBy(recorder)}.until(5))

	require.Equal(t, spanIDs(spansNamed(recorder, workSpan)), parentIDs(spansNamed(recorder, "anthropic.memory_stores.memories.create")))
}

func TestEnvironmentWorker_HandleItemHasNoSpanOfItsOwn(t *testing.T) {
	recorder := newSpanRecorder()

	runWorkers(t, dispatched, workerOptions{workOptions: tracedBy(recorder), handleItem: &itemIDs}.until(5))

	require.Empty(t, spansNamed(recorder, workSpan))
}

func TestEnvironmentWorker_SpanStatusMatchesHowTheItemEnded(t *testing.T) {
	type test struct {
		steps     schedule
		status    codes.Code
		errorType any
	}
	each(t, map[string]test{
		"idle":              {endedTurn, codes.Ok, nil},
		"stopping":          {at(5).stopFromOutside(false), codes.Ok, nil},
		"stopped":           {at(5).stopFromOutside(true), codes.Ok, nil},
		"not for a session": {at(0).enqueue(sessionID, event{"type": "a_future_type"}), codes.Ok, nil},
		"ack failed":        {endedTurn.failFor("a", "ack", 404, 1), codes.Error, "error"},
		"read refused":      {at(0).failFor("a", "get", 404, 1), codes.Error, "error"},
		"runner refused":    {at(0).failFor("a", "list", 403, 1), codes.Error, "error"},
		"lost":              {requeuedAndClaimed(5), codes.Unset, nil},
		"heartbeat refused": {at(5).failFor("a", "heartbeat", 403, 1), codes.Unset, nil},
		"cancelled":         {at(5).cancel("a"), codes.Unset, nil},
	}, func(t *testing.T, c test) {
		recorder := newSpanRecorder()

		runWorkers(t, c.steps, workerOptions{workOptions: tracedBy(recorder)})

		span := spansNamed(recorder, workSpan)[0]
		require.Equal(t, c.status, span.Status().Code)
		wantAttrs(t, span, map[string]any{"error.type": c.errorType})
	})
}
