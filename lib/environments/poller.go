// Package environments provides helpers for running self-hosted environment
// workers: the [WorkPoller] (claim work items and hand them
// back) and the [EnvironmentWorker] (claim work items and serve their
// sessions). They are designed to feel at home alongside the SDK's other
// iterators (ssestream.Stream[T], BetaToolRunner): pull-style
// Next/Current/Err/Close plus a Go 1.23 range-over-func All().
//
// The per-session tool-execution loop itself lives next to the Messages tool
// runner as [github.com/anthropics/anthropic-sdk-go/v2.SessionToolRunner]
// (client.Beta.Sessions.Events.NewToolRunner), and the agent_toolset_20260401
// tool implementations live in
// [github.com/anthropics/anthropic-sdk-go/v2/tools/agenttoolset].
package environments

import (
	"cmp"
	"context"
	crand "crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"iter"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"os"
	"slices"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/stainlessheader"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/telemetry"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/tracing"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// ManagedAgentsBeta is the anthropic-beta value gating self-hosted
// environments access. The work resource and the sessions.events.*
// resource both auto-inject this header on every call, so the runner
// does not need to set it explicitly; the constant is exported so
// consumers issuing custom requests against the same APIs can reference
// it.
//
// As of the managed-agents-2026-04-01 rollup, this beta replaces the
// older `environments-2026-03-01` header and shares the value with the
// managed-agents beta used elsewhere in the SDK.
//
// TODO(codegen): the generator emits "managed-agents-2026-04-01" as a
// string literal in every relevant method body rather than as an
// exported named constant. Source from a generated constant when
// one exists.
const ManagedAgentsBeta = "managed-agents-2026-04-01"

const (
	// pollBlockMillis is the long-poll block_ms we request from the API.
	// The server caps this at 999 — we rely on client-side jitter between
	// empty polls to spread reconnections across workers.
	pollBlockMillis = 999

	pollBackoffCap = 60 * time.Second

	stopTimeout        = 60 * time.Second
	stopAttemptTimeout = 10 * time.Second
	stopRetries        = 5

	idleReportInterval = 5 * time.Minute

	// workRequestTimeout is needed because the client's own timeout can be longer than the lease.
	workRequestTimeout = 30 * time.Second
)

type pollDelays struct {
	log        *slog.Logger
	failures   int
	idleSince  time.Time // zero unless the last poll that succeeded was empty
	lastReport time.Time
}

func (d *pollDelays) afterFailedPoll(ctx context.Context, err error) time.Duration {
	delay := d.afterFailure()
	d.log.WarnContext(ctx, "poll failed, backing off", slog.Any("error", err), slog.Duration("backoff", delay))
	return delay
}

func (d *pollDelays) afterFailure() time.Duration {
	d.failures++
	return backoff(d.failures, pollBackoffCap) + jitter(0, time.Second)
}

func (d *pollDelays) afterEmptyPoll(ctx context.Context) time.Duration {
	d.failures = 0
	switch now := time.Now(); {
	case d.idleSince.IsZero():
		d.idleSince, d.lastReport = now, now
		d.log.InfoContext(ctx, "idle; polling for work")
	case now.Sub(d.lastReport) >= idleReportInterval:
		d.lastReport = now
		d.log.InfoContext(ctx, fmt.Sprintf("still polling; idle for %s", now.Sub(d.idleSince).Round(time.Second)))
	default:
		d.log.DebugContext(ctx, "poll returned no work")
	}
	return jitter(time.Second, 3*time.Second)
}

func (d *pollDelays) reset() {
	d.failures = 0
	d.idleSince = time.Time{}
}

// WorkPollerOptions configures a WorkPoller.
type WorkPollerOptions struct {
	// EnvironmentID is the self-hosted environment to claim work from.
	// Required.
	EnvironmentID string

	// EnvironmentKey is the bearer token used to authorize Poll and Ack, and
	// the Stop of an item whose secret has no sessions token or whose token
	// the API refused. Required unless UseClientAuth is set.
	EnvironmentKey string

	// UseClientAuth keeps the client's configured authentication for every work
	// request, instead of sending an environment key or an item sessions token.
	// Set it explicitly for platforms such as Claude Platform on AWS, whose
	// workers authenticate with cloud credentials. EnvironmentKey is ignored.
	UseClientAuth bool

	// WorkerID is a stable identifier reported back to the server. Defaults
	// to "<os.Hostname()>-<random hex>".
	WorkerID string

	// RequestOptions are applied to every work.* call the poller issues —
	// Poll, Ack and Stop — on top of the auth and
	// x-stainless-helper telemetry the poller adds itself. Use it for a
	// proxy/custom header or a base-URL override. These options are applied
	// first, so the poller's own auth and helper header take
	// precedence and cannot be clobbered by a caller option. With UseClientAuth,
	// the usual client and request option precedence applies instead.
	RequestOptions []option.RequestOption

	// Drain controls what the poller does when the work queue is empty.
	// When false (default) the poller long-polls forever, sleeping with
	// jitter between empty polls — the long-running-runner shape. When true
	// the poller returns as soon as a poll comes back empty: Next returns
	// false and Err stays nil (normal termination, same as ctx
	// cancellation), so a webhook-driven dispatcher can drain the queue and
	// respond instead of blocking. Pair with BlockMs set to param.Null for a
	// single non-blocking pass.
	Drain bool

	// AutoStop controls whether the poller force-stops each
	// yielded item once the consumer is done with it (the next Next call or
	// Close). Omitted (zero value) means on: the poller owns the whole
	// work-item lifecycle. Set param.NewOpt(false) when the consumer stops or
	// releases each item itself — as [EnvironmentWorker.Run] does, and as a
	// dispatcher handing items to another process should — so the item is
	// not stopped twice or taken from whoever owns it by then.
	//
	// Orthogonal to Drain: AutoStop is per-item lifecycle, Drain is loop
	// termination. The long-running runner is Drain false with AutoStop on
	// (the defaults); drain-and-dispatch is Drain true with AutoStop off.
	AutoStop param.Opt[bool]

	// BlockMs is the long-poll block_ms forwarded to work.poll — how long
	// the server holds an empty poll open. Three states:
	//   - omitted (zero value): the poller uses the default of 999ms (the
	//     server caps block_ms at 999).
	//   - param.NewOpt(n): request block_ms=n.
	//   - param.Null[int64](): omit block_ms entirely for a non-blocking
	//     poll (the server rejects an explicit 0). Drain callers usually
	//     want this so the final empty poll returns immediately.
	BlockMs param.Opt[int64]

	// ReclaimOlderThanMs is forwarded to work.poll: reclaim un-ack'd work
	// older than this many milliseconds. Omitted (zero value) by default so
	// no reclaim is requested. Useful in drain mode so a dead runner's work
	// re-surfaces on the next poll. Set with param.NewOpt(n).
	ReclaimOlderThanMs param.Opt[int64]

	// Logger receives non-fatal warnings (poll backoff, ack failure,
	// stop failure). Defaults to slog.Default().
	Logger *slog.Logger
}

// WorkPoller long-polls an environment's work queue, claims items, and posts
// ack — yielding each claimed [anthropic.BetaSelfHostedWork] to the consumer
// via Next/Current. After the consumer finishes with a yielded item (the next
// Next call or Close), the poller force-stops that work item unless
// [WorkPollerOptions.AutoStop] is off.
//
// The poller emits an OpenTelemetry span, anthropic.environment.work, for each
// work item: from when a poll returns the item until the next Next or Close. It
// is a child of the span in the context that the poller was made with, so the
// polls are its siblings, and a root span when that context has none. The
// client's OpenTelemetry options and RequestOptions apply to the span.
//
// A WorkPoller is NOT safe for concurrent use. All methods must be called
// from a single goroutine. Always pair construction with a Close, ideally
// via defer, so the final yielded work item is reliably stopped.
//
// Typical usage:
//
//	poller := environments.NewWorkPoller(ctx, client, environments.WorkPollerOptions{
//	    EnvironmentID:  envID,
//	    EnvironmentKey: environmentKey,
//	})
//	defer poller.Close()
//	for poller.Next() {
//	    work := poller.Current()
//	    // handle work
//	}
//	if err := poller.Err(); err != nil {
//	    log.Fatal(err)
//	}
type WorkPoller struct {
	ctx    context.Context
	client anthropic.Client
	opts   WorkPollerOptions
	log    *slog.Logger

	reqOpts    []option.RequestOption
	pollParams anthropic.BetaEnvironmentWorkPollParams

	current *anthropic.BetaSelfHostedWork
	toStop  *anthropic.BetaSelfHostedWork
	err     error
	closed  bool
	delays  pollDelays

	// workCtx is the context to handle the current work item with: ctx, with
	// workSpan, the item's span. workSpan is nil when the spans are off, and
	// once it has ended.
	workCtx  context.Context
	workSpan trace.Span
}

// NewWorkPoller returns a WorkPoller bound to ctx and client. WorkerID
// defaults to "<os.Hostname()>-<random hex>"; Logger defaults to
// slog.Default().
//
// Required option fields are validated here: if EnvironmentID or
// EnvironmentKey is empty without UseClientAuth, Next returns false on
// the first call and Err returns the corresponding error. The returned pointer is never nil so
// `defer poller.Close()` is always safe.
func NewWorkPoller(ctx context.Context, client anthropic.Client, opts WorkPollerOptions) *WorkPoller {
	log := cmp.Or(opts.Logger, slog.Default()).With(
		slog.String("component", "work-poller"),
		slog.String("environment_id", opts.EnvironmentID),
	)
	p := &WorkPoller{
		ctx:        ctx,
		client:     client,
		opts:       opts,
		log:        log,
		reqOpts:    helperReqOpts(opts.RequestOptions, opts.EnvironmentKey, opts.UseClientAuth, stainlessheader.EnvironmentsWorkPoller),
		pollParams: opts.pollParams(log),
		delays:     pollDelays{log: log},
		workCtx:    ctx,
	}
	switch {
	case opts.EnvironmentID == "":
		p.err = errors.New("environments: WorkPollerOptions.EnvironmentID is required")
	case opts.EnvironmentKey == "" && !opts.UseClientAuth:
		p.err = errors.New("environments: WorkPollerOptions.EnvironmentKey is required")
	default:
		log.InfoContext(ctx, "poller starting", slog.Bool("drain", opts.Drain), slog.Bool("auto_stop", opts.AutoStop.Or(true)))
	}
	return p
}

func (o WorkPollerOptions) pollParams(log *slog.Logger) anthropic.BetaEnvironmentWorkPollParams {
	if o.WorkerID == "" {
		o.WorkerID = defaultWorkerID(log)
	}
	params := anthropic.BetaEnvironmentWorkPollParams{AnthropicWorkerID: param.NewOpt(o.WorkerID)}
	if !param.IsNull(o.BlockMs) {
		params.BlockMs = param.NewOpt(o.BlockMs.Or(pollBlockMillis))
	}
	if o.ReclaimOlderThanMs.Valid() {
		params.ReclaimOlderThanMs = o.ReclaimOlderThanMs
	}
	return params
}

// Next advances the poller. Returns true if a work item is now available
// via Current. Returns false when the bound context is cancelled, Close
// has been called, or a non-retryable error occurred (check Err).
//
// Each Next call first runs the deferred Stop for the previously yielded
// work item (if any), then long-polls until a claimable item arrives and
// acks it. An item whose ack fails is skipped, and polling continues.
func (p *WorkPoller) Next() bool {
	p.finishCurrent()
	for p.err == nil && !p.closed && p.ctx.Err() == nil {
		work, err := p.client.Beta.Environments.Work.Poll(p.ctx, p.opts.EnvironmentID, p.pollParams, p.reqOpts...)
		switch {
		case p.ctx.Err() != nil:
		case isFatal4xx(err):
			p.log.ErrorContext(p.ctx, "poll failed permanently", slog.Any("error", err))
			p.err = fmt.Errorf("environments: poll failed: %w", err)
		case err != nil:
			sleep(p.ctx, p.delays.afterFailedPoll(p.ctx, err))
		case work == nil && p.opts.Drain:
			p.log.InfoContext(p.ctx, "queue drained")
			return false
		case work == nil:
			sleep(p.ctx, p.delays.afterEmptyPoll(p.ctx))
		case p.ack(work):
			p.current = work
			if p.opts.AutoStop.Or(true) {
				p.toStop = work
			}
			return true
		}
	}
	return false
}

func (p *WorkPoller) ack(work *anthropic.BetaSelfHostedWork) bool {
	p.startWorkSpan(work)
	log := p.log.With(slog.String("work_id", work.ID), slog.String("work_type", string(work.Data.Type)))
	params := anthropic.BetaEnvironmentWorkAckParams{EnvironmentID: work.EnvironmentID}
	opts := append(slices.Clip(p.reqOpts), option.WithRequestTimeout(workRequestTimeout))

	if _, err := p.client.Beta.Environments.Work.Ack(p.workCtx, work.ID, params, opts...); err != nil {
		if p.ctx.Err() == nil {
			log.WarnContext(p.ctx, "ack failed", slog.Any("error", err))
		}
		p.finishWork(err)
		sleep(p.ctx, p.delays.afterFailure())
		return false
	}
	p.delays.reset()
	log.InfoContext(p.ctx, "claimed work")
	return true
}

func (p *WorkPoller) finishCurrent() {
	if work := p.toStop; work != nil {
		p.toStop = nil
		reqOpts := p.reqOpts
		if !p.opts.UseClientAuth {
			credential := cmp.Or(sessionsTokenFromSecret(work.Secret), p.opts.EnvironmentKey)
			reqOpts = helperReqOpts(p.opts.RequestOptions, credential, false, stainlessheader.EnvironmentsWorkPoller)
		}
		log := p.log.With(slog.String("work_id", work.ID))
		if err := stop(p.workCtx, p.client, work, true, reqOpts, log); isStatus(err, http.StatusUnauthorized) && !p.opts.UseClientAuth {
			// Not forced, because another worker may be serving the item by now.
			_ = stop(p.workCtx, p.client, work, false, p.reqOpts, log)
		}
	}
	p.finishWork(nil)
}

// Current returns the most recent claimed work item. Only valid after Next
// returned true and before the next Next call.
func (p *WorkPoller) Current() *anthropic.BetaSelfHostedWork {
	return p.current
}

func (p *WorkPoller) startWorkSpan(work *anthropic.BetaSelfHostedWork) {
	p.workCtx = p.ctx
	// The options apply to an empty JSON request as they do to the poller's requests.
	cfg, err := requestconfig.NewRequestConfig(p.ctx, http.MethodPost, "", []byte("{}"), nil, slices.Concat(p.client.Options, p.reqOpts)...)
	if err != nil {
		return
	}
	p.workCtx, p.workSpan = telemetry.StartEnvironmentWorkSpan(p.ctx, cfg.OpenTelemetry.Options, work.EnvironmentID, work.ID, work.Data.ID)
}

// finishWork ends the span of the current work item: nil is OK and err fails it.
// The status stays unset when err is a cancellation or the poller's context was
// canceled first. It does nothing without an open span.
func (p *WorkPoller) finishWork(err error) {
	span := p.workSpan
	if span == nil {
		return
	}
	p.workSpan = nil
	tracing.Guard(func() {
		defer span.End()
		switch {
		case p.ctx.Err() != nil:
			// Stopped before the item was finished with: no status.
		case err != nil:
			tracing.SetErrorStatus(span, err, "")
		default:
			span.SetStatus(codes.Ok, "")
		}
	})
}

// Err returns the first non-retryable error, or nil if iteration ended
// normally (consumer break, ctx cancellation, or Close). Construction-time
// option errors are surfaced here on the first Next call.
func (p *WorkPoller) Err() error {
	return p.err
}

// Close runs the deferred Stop for the last yielded work item (if any)
// and marks the poller closed. Safe to call multiple times; subsequent
// Next calls return false. Always returns nil — the signature satisfies
// io.Closer so callers can `defer poller.Close()` uniformly.
func (p *WorkPoller) Close() error {
	if p.closed {
		return nil
	}
	p.closed = true
	p.finishCurrent()
	return nil
}

// All returns a Go 1.23 range-over-func iterator yielding each claimed
// [anthropic.BetaSelfHostedWork]. On the final iteration (or on early break)
// err carries the value of Err.
//
//	for work, err := range poller.All() {
//	    if err != nil { return err }
//	    // ...
//	}
func (p *WorkPoller) All() iter.Seq2[*anthropic.BetaSelfHostedWork, error] {
	return func(yield func(*anthropic.BetaSelfHostedWork, error) bool) {
		for p.Next() {
			if !yield(p.Current(), nil) {
				return
			}
		}
		if err := p.Err(); err != nil {
			yield(nil, err)
		}
	}
}

func stop(ctx context.Context, client anthropic.Client, work *anthropic.BetaSelfHostedWork, force bool, reqOpts []option.RequestOption, log *slog.Logger) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), stopTimeout)
	defer cancel()
	params := anthropic.BetaEnvironmentWorkStopParams{
		EnvironmentID:                 work.EnvironmentID,
		BetaSelfHostedWorkStopRequest: anthropic.BetaSelfHostedWorkStopRequestParam{Force: param.NewOpt(force)},
	}
	// As bytes, the body of the response can also be empty.
	opts := append(slices.Clip(reqOpts), option.WithMaxRetries(stopRetries), option.WithRequestTimeout(stopAttemptTimeout), option.WithResponseBodyInto(new([]byte)))
	_, err := client.Beta.Environments.Work.Stop(ctx, work.ID, params, opts...)
	if isStatus(err, http.StatusConflict) {
		return nil // the item has already stopped
	}
	if err != nil {
		log.ErrorContext(ctx, "stop failed", slog.Any("error", err))
	}
	return err
}

// helperReqOpts keeps client authentication when explicitly requested. Otherwise
// CallBoundary lets the helper's credential replace one in the caller's options.
func helperReqOpts(callers []option.RequestOption, credential string, useClientAuth bool, helper stainlessheader.Value) []option.RequestOption {
	opts := slices.Clip(callers)
	if !useClientAuth {
		opts = append(opts, requestconfig.CallBoundary{}, option.WithHeaderDel("X-Api-Key"), option.WithAuthToken(credential))
	}
	return append(opts, stainlessheader.With(helper))
}

// Compile-time assertion that *WorkPoller satisfies io.Closer.
var _ io.Closer = (*WorkPoller)(nil)

func backoff(attempt int, limit time.Duration) time.Duration {
	return min(time.Second<<min(attempt, 30), limit)
}

func jitter(low, high time.Duration) time.Duration {
	if high <= low {
		return low
	}
	return low + time.Duration(rand.Int64N(int64(high-low)))
}

func sleep(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
	return ctx.Err() == nil
}

// defaultWorkerID returns a process-unique worker id. The id must be unique,
// so even when os.Hostname succeeds we append a random suffix rather than
// reusing a bare (and possibly shared) hostname; if Hostname fails the random
// suffix alone still keeps the id unique.
func defaultWorkerID(log *slog.Logger) string {
	var b [8]byte
	if _, err := crand.Read(b[:]); err != nil {
		log.Debug("crypto/rand failed generating worker id suffix", slog.Any("error", err))
	}
	suffix := hex.EncodeToString(b[:])
	host, err := os.Hostname()
	if err != nil || host == "" {
		if err != nil {
			log.Debug("os.Hostname failed; using random-only worker id", slog.Any("error", err))
		}
		return "anthropic-sdk-go-runner-" + suffix
	}
	return host + "-" + suffix
}

func isStatus(err error, code int) bool {
	var apiErr *anthropic.Error
	return errors.As(err, &apiErr) && apiErr.StatusCode == code
}

// isFatal4xx reports whether err is a client error that will not succeed
// on retry. 408 (timeout), 409 (conflict) and 429 (rate-limited) are
// excluded so callers back off rather than tear down, mirroring the statuses
// the core client itself retries (internal/requestconfig). Keep in step with
// anthropic.isFatal4xxStatus, the session tool runner's copy.
func isFatal4xx(err error) bool {
	var apiErr *anthropic.Error
	if !errors.As(err, &apiErr) {
		return false
	}
	c := apiErr.StatusCode
	return c >= 400 && c < 500 && c != 408 && c != 409 && c != 429
}
