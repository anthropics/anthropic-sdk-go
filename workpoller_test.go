package anthropic_test

import (
	"context"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/lib/environments"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

const workSpan = "anthropic.environment.work"

var (
	noClientRetries = []option.RequestOption{option.WithMaxRetries(0)}
	oneAndTwo       = []string{"one", "two"}
	noItems         = []string{}
	draining        = environments.WorkPollerOptions{Drain: true}
)

func exitLoop(context.Context) bool { return false }

func sleepingFor(s float64) func(context.Context) bool {
	return func(ctx context.Context) bool {
		select {
		case <-time.After(seconds(s)):
		case <-ctx.Done():
		}
		return true
	}
}

func around(times ...float64) []timeRange {
	return mapSlice(times, func(at float64) timeRange { return after(at) })
}

func requireGaps(t *testing.T, want []timeRange, times []float64) {
	t.Helper()
	require.Greater(t, len(times), len(want))
	for i, gap := range want {
		requireWithin(t, gap, times[i+1]-times[i])
	}
}

func requireStatus(t *testing.T, status int, err error) {
	t.Helper()
	var apiErr *anthropic.Error
	require.ErrorAs(t, err, &apiErr)
	require.Equal(t, status, apiErr.StatusCode)
}

func tracedBy(recorder trace.TracerProvider) workOptions {
	return workOptions{client: []option.RequestOption{option.WithTracerProvider(recorder)}}
}

func spanIDs(spans []sdktrace.ReadOnlySpan) []trace.SpanID {
	return mapSlice(spans, func(span sdktrace.ReadOnlySpan) trace.SpanID { return span.SpanContext().SpanID() })
}

func parentIDs(spans []sdktrace.ReadOnlySpan) []trace.SpanID {
	return mapSlice(spans, func(span sdktrace.ReadOnlySpan) trace.SpanID { return span.Parent().SpanID() })
}

func TestWorkPoller_ItemsAreAckedAndThenYieldedInOrder(t *testing.T) {
	opts := environments.WorkPollerOptions{Drain: true, AutoStop: param.NewOpt(false)}

	trace := runPoller(t, at(0), pollerOptions{items: oneAndTwo, poller: opts})

	require.Equal(t, oneAndTwo, trace.yielded())
	require.Equal(t, []string{"poll", "ack", "poll", "ack", "poll"}, trace.of().kinds())
}

func TestWorkPoller_YieldedItemHasTheSecretOfThePoll(t *testing.T) {
	trace := runPoller(t, at(0).setSecret("the secret"), pollerOptions{poller: draining})

	require.Equal(t, "the secret", trace.items[0].Secret)
}

func TestWorkPoller_EmptyPollIsRepeatedAfter1To3Seconds(t *testing.T) {
	trace := runPoller(t, at(0), pollerOptions{items: noItems})

	polls := trace.of("poll").times()
	requireGaps(t, mapSlice(polls[1:], func(float64) timeRange { return timeRange{1.1, 3.1} }), polls)
}

func TestWorkPoller_FailedPollIsRepeatedWithBackoff(t *testing.T) {
	eachOf(t, []int{reset, 408, 409, 429, 500}, func(t *testing.T, fault int) {
		trace := runPoller(t, at(0).failFor("a", "poll", fault, 7), pollerOptions{workOptions: workOptions{client: noClientRetries}})

		requireGaps(t, []timeRange{{2, 3}, {4, 5}, {8, 9}, {16, 17}, {32, 33}, {60, 61}, {60, 61}}, trace.of("poll").times())
		require.Equal(t, []string{sessionID}, trace.yielded())
	})
}

func TestWorkPoller_PollBackoffStartsOverAfterAResponse(t *testing.T) {
	each(t, map[string][]string{"empty poll": noItems, "item": {sessionID}}, func(t *testing.T, items []string) {
		steps := at(0).failFor("a", "poll", 500, 1).failFor("a", "poll", letThrough, 1).failFor("a", "poll", 500, 1)

		trace := runPoller(t, steps, pollerOptions{items: items, workOptions: workOptions{client: noClientRetries}})

		requireGaps(t, []timeRange{{2, 3}}, trace.of("poll").times()[2:])
	})
}

func TestWorkPoller_PollThatCannotSucceedEndsWithItsError(t *testing.T) {
	eachOf(t, []int{400, 401}, func(t *testing.T, status int) {
		trace := runPoller(t, failing("poll", status), pollerOptions{items: noItems})

		require.Equal(t, []string{"poll"}, trace.of().kinds())
		requireStatus(t, status, trace.errors["a"])
	})
}

func TestWorkPoller_CancelledPollOrAckEndsWithoutAnErrorOrAWarning(t *testing.T) {
	eachOf(t, []string{"poll", "ack"}, func(t *testing.T, kind string) {
		trace := runPoller(t, failing(kind, hang), pollerOptions{workOptions: workOptions{until: 5}})

		requireWithin(t, after(5), trace.exited["a"])
		require.Empty(t, trace.errors)
		require.NotRegexp(t, "level=(WARN|ERROR)", trace.logs.String())
	})
}

func TestWorkPoller_PollHasTheGivenParameters(t *testing.T) {
	type test struct {
		blockMs, reclaimOlderThanMs param.Opt[int64]
		want                        url.Values
	}
	each(t, map[string]test{
		"defaults": {want: url.Values{"block_ms": {"999"}}},
		"null":     {param.Null[int64](), param.Null[int64](), url.Values{}},
		"given":    {param.NewOpt[int64](5), param.NewOpt[int64](7), url.Values{"block_ms": {"5"}, "reclaim_older_than_ms": {"7"}}},
	}, func(t *testing.T, c test) {
		opts := environments.WorkPollerOptions{Drain: true, BlockMs: c.blockMs, ReclaimOlderThanMs: c.reclaimOlderThanMs}

		trace := runPoller(t, at(0), pollerOptions{items: noItems, poller: opts})

		require.Equal(t, c.want, trace.requests[0].http.URL.Query())
	})
}

func TestWorkPoller_PollNamesTheGivenWorker(t *testing.T) {
	opts := environments.WorkPollerOptions{Drain: true, WorkerID: "worker_7"}

	trace := runPoller(t, at(0), pollerOptions{items: noItems, poller: opts})

	require.Equal(t, []string{"worker_7"}, trace.of().headers("Anthropic-Worker-ID"))
}

func TestWorkPoller_EachPollerHasAWorkerIDOfItsOwnThatStartsWithTheHostNameByDefault(t *testing.T) {
	host, err := os.Hostname()
	require.NoError(t, err)

	first := runPoller(t, at(0), pollerOptions{items: noItems}).of().headers("Anthropic-Worker-ID")
	second := runPoller(t, at(0), pollerOptions{items: noItems}).of().headers("Anthropic-Worker-ID")

	require.Len(t, first, 1)
	require.NotEqual(t, first, second)
	require.True(t, strings.HasPrefix(first[0], host+"-"))
}

func TestWorkPoller_IdlePollerLogsOnceAndThenEvery5Minutes(t *testing.T) {
	trace := runPoller(t, at(400).enqueue("one", nil), pollerOptions{items: noItems, workOptions: workOptions{until: 500}})

	idle := regexp.MustCompile(`level=INFO msg="(idle|still polling);`).FindAllStringSubmatch(trace.logs.String(), -1)
	require.Equal(t, []string{"idle", "still polling", "idle"}, mapSlice(idle, func(match []string) string { return match[1] }))
}

func TestWorkPoller_NeedsAnEnvironmentIDAndKey(t *testing.T) {
	each(t, map[string]environments.WorkPollerOptions{
		"no ID":  {EnvironmentKey: environmentKey},
		"no key": {EnvironmentID: environmentID},
	}, func(t *testing.T, opts environments.WorkPollerOptions) {
		poller := environments.NewWorkPoller(t.Context(), anthropic.NewClient(), opts)

		require.False(t, poller.Next())
		require.ErrorContains(t, poller.Err(), "is required")
	})
}

func polling(use func(*environments.WorkPoller)) workerOptions {
	return workerOptions{work: func(ctx context.Context, client anthropic.Client, worker environments.EnvironmentWorkerOptions) error {
		opts := environments.WorkPollerOptions{EnvironmentID: environmentID, EnvironmentKey: environmentKey, Logger: worker.Logger}
		use(environments.NewWorkPoller(ctx, client, opts))
		return nil
	}}
}

func TestWorkPoller_ClosedPollerStopsItsItemOnceAndPollsNoMore(t *testing.T) {
	trace := runWorkers(t, at(0), polling(func(poller *environments.WorkPoller) {
		poller.Next()
		_, _ = poller.Close(), poller.Close()
		poller.Next()
	}))

	require.Equal(t, []string{"poll", "ack", "stop"}, trace.of().kinds())
}

func TestWorkPoller_AllYieldsTheItemsAndThenTheError(t *testing.T) {
	var found, failed []bool

	runWorkers(t, at(5).failFor("a", "poll", 400, 1), polling(func(poller *environments.WorkPoller) {
		for item, err := range poller.All() {
			found, failed = append(found, item != nil), append(failed, err != nil)
		}
	}))

	require.Equal(t, []bool{true, false}, found)
	require.Equal(t, []bool{false, true}, failed)
}

func TestWorkPoller_ItemWhoseAckFailsIsNotYieldedOrStoppedAndPollingContinues(t *testing.T) {
	eachOf(t, []int{reset, hang, 400, 401, 403, 404, 409, 429, 503}, func(t *testing.T, fault int) {
		eachOf(t, []bool{false, true}, func(t *testing.T, applied bool) {
			trace := runPoller(t, at(0).failForApplied("a", "ack", fault, 99, applied), pollerOptions{poller: draining})

			require.Equal(t, []string{"poll", "ack", "poll"}, slices.Compact(trace.of().kinds())[:3])
			require.Empty(t, trace.yielded())
			require.Empty(t, trace.of("stop"))
			require.Empty(t, trace.errors)
		})
	})
}

func TestWorkPoller_PollsBackOffWhileAcksFail(t *testing.T) {
	opts := pollerOptions{items: oneAndTwo, poller: draining, workOptions: workOptions{client: noClientRetries}}

	trace := runPoller(t, at(0).failFor("a", "ack", 503, 3), opts)

	requireGaps(t, []timeRange{{2, 3}, {4, 5}, {8, 9}}, trace.of("poll").times())
}

func TestWorkPoller_ItemThatIsNotForASessionIsYielded(t *testing.T) {
	trace := runPoller(t, at(0).enqueue("one", event{"type": "a_future_type"}), pollerOptions{items: noItems, poller: draining})

	require.Equal(t, []string{"one"}, trace.yielded())
}

func TestWorkPoller_AckThatGetsNoResponseTimesOutAfter30Seconds(t *testing.T) {
	trace := runPoller(t, failing("ack", hang), pollerOptions{poller: draining})

	requireWithin(t, after(30), trace.of("ack")[0].respondedAt)
}

func TestWorkPoller_ItemIsForceStoppedAfterTheLoopBody(t *testing.T) {
	trace := runPoller(t, at(0), pollerOptions{poller: draining, body: sleepingFor(7)})

	require.Equal(t, []string{"poll", "ack", "stop", "poll"}, trace.of().kinds())
	require.JSONEq(t, `{"force": true}`, trace.of("stop")[0].content)
	requireTimes(t, around(7), trace.of("stop").times())
}

func TestWorkPoller_ItemIsStoppedWhenTheLoopExitsUnlessAutoStopIsOff(t *testing.T) {
	type test struct {
		opts  pollerOptions
		state string
	}
	withoutAutoStop := environments.WorkPollerOptions{AutoStop: param.NewOpt(false)}
	each(t, map[string]test{
		"break":                      {pollerOptions{body: exitLoop}, "stopped"},
		"cancelled":                  {pollerOptions{body: sleepingFor(9), workOptions: workOptions{until: 5}}, "stopped"},
		"break without AutoStop":     {pollerOptions{body: exitLoop, poller: withoutAutoStop}, "starting"},
		"next item without AutoStop": {pollerOptions{poller: withoutAutoStop}, "starting"},
	}, func(t *testing.T, c test) {
		trace := runPoller(t, at(0), c.opts)

		require.Equal(t, c.state, trace.api.item().state)
	})
}

func TestWorkPoller_FailedStopIsRepeated(t *testing.T) {
	eachOf(t, []int{reset, hang, 429, 503}, func(t *testing.T, fault int) {
		opts := pollerOptions{poller: draining, workOptions: workOptions{client: noClientRetries}}

		trace := runPoller(t, at(0).failFor("a", "stop", fault, 3), opts)

		require.Equal(t, "stopped", trace.api.item().state)
	})
}

func TestWorkPoller_StopThatGetsA409OrAnEmptyResponseIsNotLogged(t *testing.T) {
	eachOf(t, []int{204, 409}, func(t *testing.T, status int) {
		respond := option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
			if strings.HasSuffix(req.URL.Path, "/stop") {
				return &http.Response{StatusCode: status, Header: http.Header{}, Body: http.NoBody, Request: req}, nil
			}
			return next(req)
		})

		trace := runPoller(t, at(0), pollerOptions{poller: draining, workOptions: workOptions{client: []option.RequestOption{respond}}})

		require.NotContains(t, trace.logs.String(), "stop failed")
	})
}

func TestWorkPoller_StopThatGetsNoResponseTimesOutAfter10Seconds(t *testing.T) {
	trace := runPoller(t, failing("stop", hang), pollerOptions{poller: draining})

	requireWithin(t, after(10), trace.of("stop")[0].respondedAt)
}

func TestWorkPoller_PollingContinuesAfterAStopThatNeverSucceeds(t *testing.T) {
	eachOf(t, []int{reset, hang, 401, 403, 503}, func(t *testing.T, fault int) {
		trace := runPoller(t, at(0).failFor("a", "stop", fault, 99), pollerOptions{items: oneAndTwo, workOptions: workOptions{until: 61}})

		require.Equal(t, oneAndTwo, trace.yielded())
	})
}

func TestWorkPoller_EveryRequestHasOneCredentialAndTheRequestOptions(t *testing.T) {
	opts := environments.WorkPollerOptions{Drain: true, RequestOptions: []option.RequestOption{
		option.WithHeader("X-Trace-ID", "trace"), option.WithAPIKey("other"), option.WithHeader("X-Api-Key", "other"),
	}}

	trace := runPoller(t, at(0), pollerOptions{poller: opts})

	require.Equal(t, []string{"poll", "ack", "stop", "poll"}, trace.of().kinds())
	require.Equal(t, []string{environmentKey}, trace.of("poll", "ack").credentials())
	require.Equal(t, []string{"token_0"}, trace.of("stop").credentials())
	require.Equal(t, []string{""}, trace.of().headers("X-Api-Key"))
	require.Equal(t, []string{"trace"}, trace.of().headers("X-Trace-ID"))
	require.Equal(t, []string{"environments-work-poller"}, trace.of().headers("X-Stainless-Helper"))
}

func TestWorkPoller_ItemWithNoTokenIsStoppedWithTheEnvironmentKey(t *testing.T) {
	trace := runPoller(t, at(0), pollerOptions{poller: draining, workOptions: workOptions{variant: variant{issuesNoTokens: true}}})

	require.Equal(t, []string{environmentKey}, trace.of("stop").credentials())
}

func TestWorkPoller_StopWithAnExpiredTokenIsRepeatedWithoutForceWithTheEnvironmentKey(t *testing.T) {
	trace := runPoller(t, at(5).expireTokens(0), pollerOptions{poller: draining, body: sleepingFor(7)})

	require.Equal(t, []int{401, 200}, trace.of("stop").statuses())
	require.Equal(t, []string{"token_0", environmentKey}, mapSlice(trace.of("stop"), (*workRequest).credential))
	require.Equal(t, "stopping", trace.api.item().state)
}

func TestWorkPoller_StopIsNotRepeatedWithTheEnvironmentKeyAfterAnotherFailure(t *testing.T) {
	eachOf(t, []int{reset, 403, 404, 503}, func(t *testing.T, fault int) {
		trace := runPoller(t, at(0).failFor("a", "stop", fault, 99), pollerOptions{poller: draining})

		require.Equal(t, []string{"token_0"}, trace.of("stop").credentials())
	})
}

func TestWorkPoller_PollsKeepTheRetriesOfTheClient(t *testing.T) {
	trace := runPoller(t, at(1).failFor("a", "poll", 500, 1), pollerOptions{body: sleepingFor(2)})

	requireGaps(t, []timeRange{{0.3, 0.5}}, trace.of("poll").times()[1:])
}

func TestWorkPoller_EachItemHasASpanThatStartsWithItsIDs(t *testing.T) {
	recorder := newSpanRecorder()

	runPoller(t, at(0), pollerOptions{items: []string{"one"}, poller: draining, workOptions: tracedBy(recorder)})

	require.Equal(t, map[string]any{
		"gen_ai.provider.name":          "anthropic",
		"anthropic.environment.id":      environmentID,
		"anthropic.environment.work.id": "one",
		"anthropic.session.id":          "one",
	}, recorder.sampler.last(workSpan))
	span := spanNamed(t, recorder, workSpan)
	require.Equal(t, trace.SpanKindInternal, span.SpanKind())
	require.False(t, span.Parent().IsValid())
}

func TestWorkPoller_SpanUsesTheTracerProviderOfTheRequestOptions(t *testing.T) {
	recorder := newSpanRecorder()
	poller := draining
	poller.RequestOptions = []option.RequestOption{option.WithTracerProvider(recorder)}

	runPoller(t, at(0), pollerOptions{poller: poller})

	require.Len(t, spansNamed(recorder, workSpan), 1)
}

func TestWorkPoller_SpanIsOpenInTheLoopBodyAndAChildOfTheSpanOfTheContext(t *testing.T) {
	recorder := newSpanRecorder()
	opts := pollerOptions{items: oneAndTwo, poller: draining, workOptions: tracedBy(recorder)}
	var app trace.Span
	opts.ctx, app = recorder.Tracer("app").Start(context.Background(), "app")
	var endedSpans []int
	opts.body = func(context.Context) bool {
		endedSpans = append(endedSpans, len(spansNamed(recorder, workSpan)))
		return true
	}

	runPoller(t, at(0), opts)

	require.Equal(t, []int{0, 1}, endedSpans)
	require.Equal(t, []trace.SpanID{app.SpanContext().SpanID(), app.SpanContext().SpanID()}, parentIDs(spansNamed(recorder, workSpan)))
}

func TestWorkPoller_RequestsForAnItemAreInItsSpanAndPollsAreNot(t *testing.T) {
	recorder := newSpanRecorder()

	runPoller(t, at(0), pollerOptions{items: oneAndTwo, poller: draining, workOptions: tracedBy(recorder)})

	items := spanIDs(spansNamed(recorder, workSpan))
	require.Equal(t, items, parentIDs(spansNamed(recorder, "anthropic.environments.work.ack")))
	require.Equal(t, items, parentIDs(spansNamed(recorder, "anthropic.environments.work.stop")))
	require.Equal(t, []trace.SpanID{{}, {}, {}}, parentIDs(spansNamed(recorder, "anthropic.environments.work.poll")))
}

func TestWorkPoller_SpanStatusMatchesHowTheItemEnded(t *testing.T) {
	type test struct {
		steps     schedule
		body      func(context.Context) bool
		status    codes.Code
		errorType any
	}
	each(t, map[string]test{
		"next item":                {at(0), nil, codes.Ok, nil},
		"break":                    {at(0), exitLoop, codes.Ok, nil},
		"ack refused":              {at(0).failFor("a", "ack", 404, 9), nil, codes.Error, "error"},
		"already stopped":          {at(0).failFor("a", "stop", 409, 1), exitLoop, codes.Ok, nil},
		"stop refused":             {at(0).failFor("a", "stop", 403, 1), exitLoop, codes.Error, "error"},
		"stop fallback succeeds":   {at(0).failFor("a", "stop", 401, 1), exitLoop, codes.Ok, nil},
		"stop fallback fails":      {at(0).failFor("a", "stop", 401, 2), exitLoop, codes.Error, "error"},
		"cancelled during the ack": {at(0).failFor("a", "ack", hang, 1).at(1).cancel("a"), nil, codes.Unset, nil},
		"cancel then stop fails":   {at(0).failFor("a", "stop", 403, 1).at(1).cancel("a"), sleepingFor(9), codes.Unset, nil},
		"cancelled in the body":    {at(1).cancel("a"), sleepingFor(9), codes.Unset, nil},
	}, func(t *testing.T, c test) {
		recorder := newSpanRecorder()

		runPoller(t, c.steps, pollerOptions{body: c.body, workOptions: tracedBy(recorder)})

		span := spansNamed(recorder, workSpan)[0]
		require.Equal(t, c.status, span.Status().Code)
		wantAttrs(t, span, map[string]any{"error.type": c.errorType})
	})
}

func TestWorkPoller_TracingThatPanicsDoesNotChangeTheRequests(t *testing.T) {
	eachOf(t, []string{"TracerProvider.Tracer", "Tracer.Start", "Span.SetStatus", "Span.End"}, func(t *testing.T, method string) {
		provider := &brokenProvider{panicsIn: method}

		trace := runPoller(t, at(0), pollerOptions{items: oneAndTwo, poller: draining, workOptions: tracedBy(provider)})

		require.Equal(t, []string{"poll", "ack", "stop", "poll", "ack", "stop", "poll"}, trace.of().kinds())
		require.Equal(t, provider.started.Load(), provider.ended.Load())
	})
}
