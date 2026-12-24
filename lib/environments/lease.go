package environments

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/anthropic-sdk-go/v2/shared"
)

const (
	heartbeatInterval = 30 * time.Second
	// claimTimeout is the API's default lease TTL.
	claimTimeout = 300 * time.Second
	// heartbeatGrace is how long a heartbeat in flight may delay the stop.
	heartbeatGrace = 5 * time.Second
)

// lease allows only ttl and untilLost to be used while holdDuring runs.
type lease struct {
	client  anthropic.Client
	work    *anthropic.BetaSelfHostedWork
	reqOpts []option.RequestOption
	log     *slog.Logger

	untilLost      context.Context // canceled once another worker may hold the item
	lose           context.CancelFunc
	ttlNanos       atomic.Int64
	shutdown       bool
	lastHeartbeat  string
	heartbeatDueAt time.Time
	expiresAt      time.Time
}

func newLease(client anthropic.Client, work *anthropic.BetaSelfHostedWork, lastHeartbeat string, reqOpts []option.RequestOption, log *slog.Logger) *lease {
	now := time.Now()
	l := &lease{
		client:         client,
		work:           work,
		reqOpts:        reqOpts,
		log:            log,
		lastHeartbeat:  lastHeartbeat,
		heartbeatDueAt: now,
		expiresAt:      now.Add(claimTimeout),
	}
	l.ttlNanos.Store(int64(claimTimeout))
	return l
}

func (l *lease) ttl() time.Duration { return time.Duration(l.ttlNanos.Load()) }

func (l *lease) lost() bool { return l.untilLost.Err() != nil }

// holdDuring cancels held when the lease ends or ctx is canceled.
func (l *lease) holdDuring(ctx context.Context, serve func(held context.Context) error) (err error) {
	l.untilLost, l.lose = context.WithCancel(context.WithoutCancel(ctx))
	claimed := false
	defer func() {
		l.stopIfHeld(ctx)
		if err != nil && claimed && l.lost() {
			l.log.Error("work item failed after its lease was lost", slog.Any("error", err))
			err = nil
		}
	}()
	if err := l.extendWhenDue(ctx); err != nil || l.shutdown || l.lost() || ctx.Err() != nil {
		return err
	}
	claimed = true

	held, cancel := context.WithCancel(ctx)
	serving, served := context.WithCancel(l.untilLost)
	var heartbeats sync.WaitGroup
	heartbeats.Go(func() {
		for !l.shutdown && !l.lost() && held.Err() == nil {
			_ = l.extendWhenDue(held)
		}
		cancel()
		// A tool that ignores its context can outlive the last heartbeat.
		if !l.shutdown && sleep(serving, time.Until(l.expiresAt)) {
			l.log.Error("lease assumed lost: no heartbeat succeeded in time")
			l.lose()
		}
	})
	defer func() {
		cancel()
		served()
		heartbeats.Wait()
	}()
	return serve(held)
}

func (l *lease) extendWhenDue(ctx context.Context) error {
	if !sleep(ctx, time.Until(l.heartbeatDueAt)) {
		return nil
	}
	return l.extend(ctx)
}

func (l *lease) stopIfHeld(ctx context.Context) {
	if l.lost() {
		l.log.Info("lease lost; not stopping the work item")
		return
	}
	if err := stop(ctx, l.client, l.work, true, l.reqOpts, l.log); isStatus(err, http.StatusUnauthorized) {
		l.lose()
	}
}

// extend returns only a permanent error.
func (l *lease) extend(ctx context.Context) error {
	unexpired, cancel := context.WithDeadline(ctx, l.expiresAt)
	defer cancel()
	for attempt := 0; ; attempt++ {
		err := l.sendHeartbeat(ctx)
		if err == nil {
			return nil
		}
		if isHeartbeatPreconditionFailure(err) {
			// API ISSUE: our heartbeat whose response was lost causes the same 412 as another worker's.
			l.log.Error("lease lost: heartbeat precondition failed", slog.Any("error", err))
			l.lose()
			return nil
		}
		if isFatal4xx(err) {
			l.log.Error("permanent heartbeat failure", slog.Any("error", err))
			l.lose()
			return fmt.Errorf("heartbeat: %w", err)
		}
		l.log.Warn("transient heartbeat failure", slog.Any("error", err))

		delay := backoff(attempt, heartbeatInterval)
		if !sleep(unexpired, jitter(delay/2, delay)) {
			break
		}
	}
	if ctx.Err() == nil {
		l.log.Error("lease assumed lost: no heartbeat succeeded in time")
		l.lose()
	}
	return nil
}

func (l *lease) sendHeartbeat(ctx context.Context) error {
	sentAt := time.Now()
	params := anthropic.BetaEnvironmentWorkHeartbeatParams{
		EnvironmentID:         l.work.EnvironmentID,
		ExpectedLastHeartbeat: param.NewOpt(l.lastHeartbeat),
	}
	opts := append(slices.Clip(l.reqOpts), option.WithMaxRetries(0), option.WithRequestTimeout(workRequestTimeout))
	// The response decides whether to stop the item. A late one still extends a lease that nothing has ended.
	graceCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	defer cancel()
	defer context.AfterFunc(ctx, func() { time.AfterFunc(heartbeatGrace, cancel) })()
	heartbeat, err := l.client.Beta.Environments.Work.Heartbeat(graceCtx, l.work.ID, params, opts...)
	if err == nil {
		l.recordResponse(heartbeat, sentAt)
	}
	return err
}

func (l *lease) recordResponse(heartbeat *anthropic.BetaSelfHostedWorkHeartbeatResponse, sentAt time.Time) {
	if !heartbeat.LeaseExtended {
		l.log.Info("heartbeat signals shutdown", slog.String("state", string(heartbeat.State)))
		l.shutdown = true
		return
	}

	ttl := time.Duration(heartbeat.TTLSeconds) * time.Second
	l.ttlNanos.Store(int64(ttl))
	l.heartbeatDueAt = sentAt.Add(min(ttl/2, heartbeatInterval))
	l.expiresAt = sentAt.Add(ttl)
	l.lastHeartbeat = heartbeat.LastHeartbeat
}

func isHeartbeatPreconditionFailure(err error) bool {
	var apiErr *anthropic.Error
	if !errors.As(err, &apiErr) {
		return false
	}
	_, ok := apiErr.Details.AsAny().(shared.BetaHeartbeatPreconditionFailedErrorDetails)
	return ok
}
