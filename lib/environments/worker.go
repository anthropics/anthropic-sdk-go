package environments

import (
	"cmp"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	anthropic "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/stainlessheader"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/worklease"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/anthropic-sdk-go/v2/tools/agenttoolset"
)

const (
	sessionReadBackoffCap = 8 * time.Second

	noHeartbeatSentinel = "NO_HEARTBEAT"
)

// EnvironmentWorkerOptions configures an [EnvironmentWorker].
type EnvironmentWorkerOptions struct {
	// EnvironmentID is the self-hosted environment to poll for work. Required
	// by [EnvironmentWorker.Run]; unused by [EnvironmentWorker.HandleItem] (which
	// takes the work item's environment via [HandleItemOptions]).
	EnvironmentID string

	// EnvironmentKey authorizes polling, and the calls for an item whose
	// secret has no sessions token. Required by
	// [EnvironmentWorker.Run] unless UseClientAuth is set. For
	// [EnvironmentWorker.HandleItem] see [HandleItemOptions]. Ignored when
	// UseClientAuth is set.
	EnvironmentKey string

	// UseClientAuth uses the client's configured authentication for poll, ack,
	// heartbeat, force-stop, skill and session requests, rather than an
	// environment key or a work item's sessions token. Opt in explicitly for
	// cloud platforms that authenticate workers with their own credentials,
	// such as Claude Platform on AWS. It does not enable memory stores on
	// platforms where self-hosted sessions cannot attach them.
	UseClientAuth bool

	// WorkerID is a stable identifier reported back to the server. Defaults
	// to "<os.Hostname()>-<random hex>" — forwarded to [WorkPoller].
	WorkerID string

	// Workdir is the base directory for the per-session
	// [agenttoolset.AgentToolContext]. When empty it defaults to the process
	// working directory captured when [NewEnvironmentWorker] is called.
	Workdir string

	// Deprecated: no longer supported and slated for removal. The file tools
	// are always confined to Workdir plus the session's memory-store folders,
	// so a true value is not reinterpreted: [EnvironmentWorker.Run] and
	// [EnvironmentWorker.HandleItem] return
	// [agenttoolset.ErrUnrestrictedPathsUnsupported] instead.
	UnrestrictedPaths bool

	// MaxFileBytes is forwarded to the per-session
	// [agenttoolset.AgentToolContext], capping the size of files the read and
	// edit tools load into memory. Zero uses the built-in defaults; a
	// positive value sets a custom cap; a negative value disables the cap (use
	// only when the sandbox can absorb arbitrarily large files). The images and
	// PDFs that read returns keep their own caps, which only a lower positive
	// value tightens.
	MaxFileBytes int64

	// Tools, if non-nil, is exposed to every claimed session as-is. Ignored
	// when ToolsFunc is set. When both Tools and ToolsFunc are nil the worker
	// uses agenttoolset.BetaAgentToolset20260401(env) — the standard
	// agent_toolset_20260401 set bound to the per-session AgentToolContext. Tool
	// lifetime is the caller's responsibility; the worker never closes tools it
	// was given via Tools.
	Tools []anthropic.BetaTool

	// ToolsFunc, if non-nil, is invoked once per claimed session with that
	// session's [agenttoolset.AgentToolContext] — use it to bind
	// agenttoolset.BetaAgentToolset20260401 (or any tool that needs the workdir) to the
	// right session. The worker calls [agenttoolset.CloseAll] on the result
	// after the session finishes.
	ToolsFunc func(env *agenttoolset.AgentToolContext) []anthropic.BetaTool

	// MaxIdle is forwarded to the per-session
	// [github.com/anthropics/anthropic-sdk-go/v2.SessionToolRunner].
	MaxIdle *time.Duration

	// MaxConcurrentCalls is forwarded to the per-session
	// [github.com/anthropics/anthropic-sdk-go/v2.SessionToolRunner]: how many
	// tool calls of a session may run at once. Zero uses the default of 1, and a
	// negative value sets no limit.
	MaxConcurrentCalls int

	// MemorySyncInterval is how often the session's attached memory stores
	// are synced back while it runs — checked after each dispatched tool
	// call, plus one final sync when the session ends cleanly. The worker
	// also uploads when the session goes idle.
	// A write or edit of a memory file fails unless the store saves it.
	// A bash call uploads the memory files that changed, and its result names
	// those that are not saved. A session
	// that ends on an error or cancel instead gets a push-only
	// [SessionMemoryStores.FlushWrites], bounded by [MemoryFlushTimeout] like
	// the final sync, with a warning logged when either bound cuts work off;
	// it can still lose edits. Zero uses [DefaultMemorySyncInterval]; a
	// positive value below [MinMemorySyncInterval] makes Run and HandleItem
	// fail up front with [ErrMemorySyncIntervalTooShort]; a negative value
	// disables memory download and sync entirely, silently.
	// Memory stores are only touched for work items whose secret carries a
	// sessions token, because the memory endpoints reject the environment
	// key. Without a token, a work item whose session has stores attached and
	// has not terminated fails — its memory cannot be mounted — unless the
	// interval is negative, in which case the session quietly runs without
	// memory: disabling sync is the operator's explicit choice.
	//
	// A store the worker cannot materialise on disk fails the work item too:
	// see [SessionMemoryStores.Download].
	MemorySyncInterval time.Duration

	// MemorySyncDeletions gates whether local deletions may delete server
	// memories; see [MemoryDeleteMode]. Uploads and pulls are unaffected.
	// The zero value is [MemorySyncDeletionsEnabled].
	MemorySyncDeletions MemoryDeleteMode

	// RequestOptions are applied to every request the worker issues, on top
	// of the auth and x-stainless-helper telemetry it adds
	// itself: the [WorkPoller]'s Poll/Ack, the lease heartbeat and
	// force-stop, the skill and memory requests, and the SessionToolRunner's
	// event stream/list/send. Use it for a proxy/custom header or a base-URL
	// override that must reach the whole self-hosted runner. These options are
	// applied first, so the worker's own auth and helper
	// header take precedence and cannot be clobbered by a caller option. With
	// UseClientAuth, the usual client and request option precedence applies.
	RequestOptions []option.RequestOption

	// Logger receives non-fatal warnings. Defaults to slog.Default().
	Logger *slog.Logger
}

// EnvironmentWorker is the self-hosted environment runner, composed from the
// [WorkPoller] and the per-session
// [github.com/anthropics/anthropic-sdk-go/v2.SessionToolRunner].
//
// For each work item it claims the item with a first heartbeat, builds the
// per-session [agenttoolset.AgentToolContext], downloads the session agent's
// skills ([agenttoolset.AgentToolContext.SetupSkillsFromSession]), and runs a
// SessionToolRunner for the session while it keeps the lease. Then it
// force-stops the item, unless the lease was lost, and polls again. The end of
// the lease cancels the session runner. The work item of a session that has
// already terminated is force-stopped without running any tools.
//
// [EnvironmentWorker.Run] drives the poll loop. [EnvironmentWorker.HandleItem]
// exposes the per-item flow for callers that already hold a claimed work item
// (for example an `ant beta:worker poll --on-work` hook) and only need the
// run/heartbeat/force-stop machinery.
//
// Run emits an OpenTelemetry span, anthropic.environment.work, for each work
// item, as a child of the span in its context, with the spans of everything
// the worker does for the item as its children (see [WorkPoller]). HandleItem
// emits none.
type EnvironmentWorker struct {
	client anthropic.Client
	opts   EnvironmentWorkerOptions
}

// NewEnvironmentWorker returns an [EnvironmentWorker] bound to client. Call
// [EnvironmentWorker.Run] to start polling.
func NewEnvironmentWorker(client anthropic.Client, opts EnvironmentWorkerOptions) *EnvironmentWorker {
	if opts.Workdir == "" {
		// Read now, so that a later os.Chdir does not move the workdir.
		if wd, err := os.Getwd(); err == nil {
			opts.Workdir = wd
		} else {
			opts.Workdir = "."
		}
	}
	return &EnvironmentWorker{client: client, opts: opts}
}

// checkOptions rejects option values that can never work, before any request
// is sent: the deprecated UnrestrictedPaths, and a MemorySyncInterval below
// the floor.
func (w *EnvironmentWorker) checkOptions() error {
	if w.opts.UnrestrictedPaths {
		return agenttoolset.ErrUnrestrictedPathsUnsupported
	}
	return checkMemorySyncInterval(w.opts.MemorySyncInterval)
}

// Run polls the environment and services each claimed session until ctx is
// cancelled. A cancelled ctx (deadline or otherwise) is normal termination and
// yields a nil error; a non-retryable poll error is returned.
//
// EnvironmentID and (unless UseClientAuth is set) EnvironmentKey are required
// to poll; Run returns an error immediately if a required field is missing,
// and likewise if the deprecated UnrestrictedPaths option is set or
// MemorySyncInterval is below [MinMemorySyncInterval].
func (w *EnvironmentWorker) Run(ctx context.Context) error {
	if err := w.checkOptions(); err != nil {
		return fmt.Errorf("EnvironmentWorker.Run: %w", err)
	}
	if w.opts.UseClientAuth && w.opts.EnvironmentID == "" {
		return errors.New("EnvironmentWorker.Run: EnvironmentID is required to poll for work")
	}
	if w.opts.EnvironmentID == "" || (w.opts.EnvironmentKey == "" && !w.opts.UseClientAuth) {
		return errors.New("EnvironmentWorker.Run: EnvironmentID and EnvironmentKey are required to poll for work")
	}

	poller := NewWorkPoller(ctx, w.client, WorkPollerOptions{
		EnvironmentID:  w.opts.EnvironmentID,
		EnvironmentKey: w.opts.EnvironmentKey,
		UseClientAuth:  w.opts.UseClientAuth,
		WorkerID:       w.opts.WorkerID,
		RequestOptions: w.opts.RequestOptions,
		AutoStop:       param.NewOpt(false),
		Logger:         w.opts.Logger,
	})
	defer poller.Close()

	for poller.Next() {
		run := w.newWorkItemRun(poller.Current(), w.opts.EnvironmentKey, noHeartbeatSentinel)
		err := run.handle(poller.workCtx)
		if err != nil {
			run.log.Error("work item failed", slog.Any("error", err))
		}
		// An error after the lease was lost is a result of losing it, not a failed item.
		if run.lease.lost() {
			err = context.Canceled
		}
		poller.finishWork(err)
	}
	return poller.Err()
}

// HandleItemOptions selects the already-claimed work item that
// [EnvironmentWorker.HandleItem] services. Each empty field falls back to the
// matching ANTHROPIC_* environment variable — the same variables the
// `ant beta:worker poll --on-work` hook exports into the child process:
//
//	WorkID          ← ANTHROPIC_WORK_ID
//	EnvironmentID   ← ANTHROPIC_ENVIRONMENT_ID
//	SessionID       ← ANTHROPIC_SESSION_ID
//	EnvironmentKey  ← ANTHROPIC_ENVIRONMENT_KEY
//
// WorkID, EnvironmentID and SessionID are required (after the env-var
// fallback). EnvironmentKey resolves in order: this field, then the
// [EnvironmentWorker]'s own EnvironmentKey option, then
// ANTHROPIC_ENVIRONMENT_KEY — and is required only when WorkSecret is absent;
// a work secret whose payload carries a sessions token authorizes the item on
// its own. In UseClientAuth mode, both credentials are ignored.
// ExpectedLastHeartbeat is optional: set it to continue a lease
// another process already started.
type HandleItemOptions struct {
	// WorkID identifies the already-claimed work item; falls back to
	// ANTHROPIC_WORK_ID when empty.
	WorkID string
	// EnvironmentID is the self-hosted environment the work item belongs to;
	// falls back to ANTHROPIC_ENVIRONMENT_ID when empty.
	EnvironmentID string
	// SessionID is the managed-agents session the work item refers to; falls
	// back to ANTHROPIC_SESSION_ID when empty.
	SessionID string
	// EnvironmentKey authorizes the per-session calls; falls back to the
	// [EnvironmentWorker]'s own EnvironmentKey, then ANTHROPIC_ENVIRONMENT_KEY.
	// Optional when WorkSecret carries a sessions token — that token then
	// authorizes the item on its own. Ignored in UseClientAuth mode.
	EnvironmentKey string
	// WorkSecret is the work item's per-item secret payload from the poll
	// response; falls back to ANTHROPIC_WORK_SECRET (the variable the
	// `ant beta:worker poll --on-work` command sets alongside the others). When
	// present, the sessions token extracted from it is preferred over
	// EnvironmentKey as the Bearer credential for this item's heartbeat /
	// force-stop / skill-download / session calls, and EnvironmentKey may be
	// left empty. A secret that yields no token uses EnvironmentKey instead —
	// or, when no key resolved either, fails the item up front. Its token
	// is ignored in UseClientAuth mode.
	WorkSecret string
	// ExpectedLastHeartbeat continues a lease another process already
	// started: the last_heartbeat value that process's most recent heartbeat
	// response returned, sent as this item's first expected_last_heartbeat.
	// Pass it only when that process has stopped sending heartbeats.
	// Falls back to ANTHROPIC_WORK_LAST_HEARTBEAT; when both are empty the
	// worker starts the lease itself. A first heartbeat the server rejects
	// with 412 releases the item without stopping it, like any later one.
	ExpectedLastHeartbeat string
}

// HandleItem services a single already-claimed session work item — the per-item
// flow [EnvironmentWorker.Run] runs for each item: it claims the item with a
// first heartbeat, builds the per-session [agenttoolset.AgentToolContext]
// (Workdir/MaxFileBytes from the worker's options), downloads the session
// agent's skills ([agenttoolset.AgentToolContext.SetupSkillsFromSession]), and
// runs a SessionToolRunner for the session while it keeps the lease. On exit —
// success or error — it force-stops the work item, unless the lease was lost:
// the item may then be queued again or held by another worker. Use it from an
// `ant beta:worker poll --on-work` hook (or any caller that has already claimed
// a work item itself).
//
// Each empty field of opts is read from the matching ANTHROPIC_* environment
// variable (see [HandleItemOptions]); inside an `ant beta:worker poll --on-work` child
// process every value is already exported, so HandleItem(ctx, HandleItemOptions{})
// just works. After the env-var fallback, WorkID/EnvironmentID/SessionID must
// all be non-empty or HandleItem returns an error naming the missing one.
// EnvironmentKey resolves in order — the opts field, the [EnvironmentWorker]'s
// own EnvironmentKey option, then ANTHROPIC_ENVIRONMENT_KEY — and is required
// only when the item carries no work secret: a secret whose payload carries a
// sessions token authorizes the item on its own, while a secret that yields
// no token, with no key resolved, fails the item before any request is sent.
// UseClientAuth on the worker opts out of both key and sessions-token auth.
// ExpectedLastHeartbeat, when set, is the last_heartbeat token another
// process's heartbeat returned; HandleItem sends it as its first heartbeat's
// expected_last_heartbeat and continues that lease instead of starting one.
// A worker built with the deprecated
// UnrestrictedPaths option, or a MemorySyncInterval below
// [MinMemorySyncInterval], returns an error before any of this.
//
// It returns the SessionToolRunner's terminal error unless that error is a
// benign session termination or idle timeout, in which case it returns nil,
// as it does when the lease ends or ctx is cancelled. A session lookup that
// the API refuses fails the item (the force-stop still runs), and so
// do memory stores that cannot be mounted: the work item carried no sessions
// token for a session that has stores attached, or a store failed to
// download (a [SessionMemoryError]). A negative MemorySyncInterval is the
// exception — the item runs without its memory. For a session that has already
// terminated, HandleItem runs no tools and returns nil, whatever is attached to
// the session.
func (w *EnvironmentWorker) HandleItem(ctx context.Context, opts HandleItemOptions) error {
	if err := w.checkOptions(); err != nil {
		return fmt.Errorf("EnvironmentWorker.HandleItem: %w", err)
	}
	workID := cmp.Or(opts.WorkID, os.Getenv("ANTHROPIC_WORK_ID"))
	environmentID := cmp.Or(opts.EnvironmentID, os.Getenv("ANTHROPIC_ENVIRONMENT_ID"))
	sessionID := cmp.Or(opts.SessionID, os.Getenv("ANTHROPIC_SESSION_ID"))
	environmentKey := cmp.Or(opts.EnvironmentKey, w.opts.EnvironmentKey, os.Getenv("ANTHROPIC_ENVIRONMENT_KEY"))
	workSecret := cmp.Or(opts.WorkSecret, os.Getenv("ANTHROPIC_WORK_SECRET"))
	expectedLastHeartbeat := cmp.Or(opts.ExpectedLastHeartbeat, os.Getenv("ANTHROPIC_WORK_LAST_HEARTBEAT"), noHeartbeatSentinel)

	for _, req := range []struct{ name, val, env string }{
		{"work_id", workID, "ANTHROPIC_WORK_ID"},
		{"environment_id", environmentID, "ANTHROPIC_ENVIRONMENT_ID"},
		{"session_id", sessionID, "ANTHROPIC_SESSION_ID"},
	} {
		if req.val == "" {
			return fmt.Errorf("EnvironmentWorker.HandleItem: %s is required — pass it in HandleItemOptions or set %s", req.name, req.env)
		}
	}
	if !w.opts.UseClientAuth {
		if err := checkItemCredential(environmentKey, workSecret); err != nil {
			return err
		}
	}

	work := &anthropic.BetaSelfHostedWork{
		ID:            workID,
		EnvironmentID: environmentID,
		Secret:        workSecret,
		Data: anthropic.BetaSessionWorkData{
			ID:   sessionID,
			Type: "session",
		},
	}
	return w.newWorkItemRun(work, environmentKey, expectedLastHeartbeat).handle(ctx)
}

// checkItemCredential verifies that the item will have a Bearer credential:
// the environment key, or the sessions token inside the work secret. Without
// either, the item must fail here rather than run unauthenticated.
func checkItemCredential(environmentKey, workSecret string) error {
	if environmentKey != "" {
		return nil
	}
	if workSecret == "" {
		return errors.New("EnvironmentWorker.HandleItem: environment_key is required when there is no work secret — pass it in HandleItemOptions, construct the worker with it, or set ANTHROPIC_ENVIRONMENT_KEY")
	}
	if sessionsTokenFromSecret(workSecret) == "" {
		return errors.New("EnvironmentWorker.HandleItem: the work secret carries no sessions token and no environment key is set — provide a work secret whose payload carries a sessions token, or provide the environment key")
	}
	return nil
}

type workItemRun struct {
	worker        *EnvironmentWorker
	work          *anthropic.BetaSelfHostedWork
	log           *slog.Logger
	sessionsToken string
	reqOpts       []option.RequestOption
	lease         *lease
}

func (w *EnvironmentWorker) newWorkItemRun(work *anthropic.BetaSelfHostedWork, environmentKey, lastHeartbeat string) *workItemRun {
	log := cmp.Or(w.opts.Logger, slog.Default()).With(slog.String("work_id", work.ID), slog.String("session_id", work.Data.ID))
	var sessionsToken string
	if !w.opts.UseClientAuth {
		sessionsToken = sessionsTokenFromSecret(work.Secret)
		if work.Secret != "" && sessionsToken == "" {
			log.Warn("work item carried a secret payload but no sessions token could be extracted; falling back to the environment key")
		}
	}
	itemCredential := cmp.Or(sessionsToken, environmentKey)
	reqOpts := helperReqOpts(w.opts.RequestOptions, itemCredential, w.opts.UseClientAuth, stainlessheader.EnvironmentsWorker)
	return &workItemRun{
		worker:        w,
		work:          work,
		log:           log,
		sessionsToken: sessionsToken,
		reqOpts:       reqOpts,
		lease:         newLease(w.client, work, lastHeartbeat, reqOpts, log),
	}
}

func (r *workItemRun) handle(ctx context.Context) error {
	return r.lease.holdDuring(ctx, func(held context.Context) error {
		err := r.serveSession(held)
		if err != nil && held.Err() != nil {
			r.log.Info("work item interrupted", slog.Any("error", err))
			return nil
		}
		return err
	})
}

func (r *workItemRun) serveSession(held context.Context) error {
	// The queue can have items of types that the generated type does not model.
	if r.work.Data.Type != "session" {
		r.log.Info("skipping a work item that is not for a session", slog.String("type", string(r.work.Data.Type)))
		return nil
	}
	session, err := r.readSession(held)
	if err != nil {
		return fmt.Errorf("retrieve session %s: %w", r.work.Data.ID, err)
	}
	if session.Status == anthropic.BetaManagedAgentsSessionStatusTerminated {
		r.log.Info("skipping the work item of a terminated session")
		return nil
	}

	memory, err := NewSessionMemoryStores(r.worker.client, SessionMemoryStoresOptions{
		Workdir:        r.worker.opts.Workdir,
		SyncInterval:   r.worker.opts.MemorySyncInterval,
		SyncDeletions:  r.worker.opts.MemorySyncDeletions,
		RequestOptions: r.reqOpts,
		Logger:         r.log,
	})
	if err != nil {
		return err
	}
	// Only after a clean end, because the final sync sends deletions without waiting to confirm them.
	cleanEnd := false
	defer func() { memory.cleanup(held, cleanEnd) }()
	if err := r.downloadMemory(held, memory, session); err != nil {
		return err
	}
	err = r.runTools(held, session, memory)
	cleanEnd = err == nil && held.Err() == nil
	return err
}

func (r *workItemRun) readSession(held context.Context) (*anthropic.BetaManagedAgentsSession, error) {
	// A failed read would stop the item, so retry while the lease lasts.
	opts := append(slices.Clip(r.reqOpts), option.WithRequestTimeout(workRequestTimeout))
	for attempt := 0; ; attempt++ {
		session, err := r.worker.client.Beta.Sessions.Get(held, r.work.Data.ID, anthropic.BetaSessionGetParams{}, opts...)
		if err == nil || isFatal4xx(err) {
			return session, err
		}
		delay := backoff(attempt, sessionReadBackoffCap)
		if !sleep(held, jitter(delay/2, delay)) {
			return nil, err
		}
	}
}

func (r *workItemRun) downloadMemory(held context.Context, memory *SessionMemoryStores, session *anthropic.BetaManagedAgentsSession) error {
	if r.worker.opts.MemorySyncInterval < 0 {
		return nil
	}
	if r.sessionsToken == "" && hasMemoryStore(session) {
		return fmt.Errorf("session %s: %w", r.work.Data.ID, ErrSessionMemoryNoToken)
	}
	return memory.Download(held, session)
}

func (r *workItemRun) runTools(held context.Context, session *anthropic.BetaManagedAgentsSession, memory *SessionMemoryStores) error {
	workdir, err := filepath.Abs(r.worker.opts.Workdir)
	if err != nil {
		return err
	}
	// Workdir covers a memory folder inside it, and keeps the folder confined to it.
	allowedRoots := slices.DeleteFunc(memory.Roots(), func(root string) bool {
		_, isInside := relativePath(workdir, root)
		return isInside
	})
	env := &agenttoolset.AgentToolContext{
		Workdir:       r.worker.opts.Workdir,
		MaxFileBytes:  r.worker.opts.MaxFileBytes,
		AllowedRoots:  allowedRoots,
		ReadOnlyRoots: memory.ReadOnlyRoots(),
	}
	defer func() {
		if err := env.Cleanup(); err != nil {
			r.log.Warn("skill cleanup failed", slog.Any("error", err))
		}
	}()
	if err := env.SetupSkillsFromSession(held, r.worker.client, session, r.reqOpts...); err != nil || held.Err() != nil {
		return err
	}

	tools, closeTools := r.toolsFor(env)
	defer closeTools()

	dispatched, idle := make(chan struct{}, 1), make(chan struct{}, 1)
	serving, stopSyncing := context.WithCancel(held)
	var syncing sync.WaitGroup
	syncing.Go(func() { syncMemory(serving, memory, dispatched, idle) })
	defer syncing.Wait()
	defer stopSyncing()

	ctx := worklease.NewContext(held, worklease.Lease{
		TTL:             r.lease.ttl,
		UntilLost:       r.lease.untilLost,
		Idle:            idle,
		ToolStopped:     memory.keepMissing,
		WriteMemoryFile: memory.writeFile,
		SaveMemoryFiles: memory.saveChangedFiles,
	})
	runner := r.worker.client.Beta.Sessions.Events.NewToolRunner(ctx, r.work.Data.ID, anthropic.SessionToolRunnerOptions{
		Tools:              tools,
		MaxIdle:            r.worker.opts.MaxIdle,
		MaxConcurrentCalls: r.worker.opts.MaxConcurrentCalls,
		Logger:             r.log,
		RequestOptions:     r.reqOpts,
	})
	defer runner.Close()
	for runner.Next() {
		select {
		case dispatched <- struct{}{}:
		default:
		}
	}
	if err := runner.Err(); !errors.Is(err, anthropic.ErrSessionTerminated) && !errors.Is(err, anthropic.ErrIdleTimeout) {
		return err
	}
	return nil
}

func syncMemory(ctx context.Context, memory *SessionMemoryStores, dispatched, idle <-chan struct{}) {
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
		case <-dispatched:
			memory.SyncIfDue(ctx)
		case <-idle:
			bounded, cancel := context.WithTimeout(ctx, MemoryFlushTimeout)
			memory.FlushWrites(bounded)
			cancel()
		}
	}
}

func (r *workItemRun) toolsFor(env *agenttoolset.AgentToolContext) (tools []anthropic.BetaTool, closeTools func()) {
	switch {
	case r.worker.opts.ToolsFunc != nil:
		tools = r.worker.opts.ToolsFunc(env)
	case r.worker.opts.Tools != nil:
		return r.worker.opts.Tools, func() {}
	default:
		tools = agenttoolset.BetaAgentToolset20260401(env)
	}
	return tools, func() { agenttoolset.CloseAll(tools) }
}

// hasMemoryStore reports whether the session has at least one memory store
// attached.
func hasMemoryStore(session *anthropic.BetaManagedAgentsSession) bool {
	for _, res := range session.Resources {
		if res.Type == "memory_store" {
			return true
		}
	}
	return false
}

// sessionsTokenFromSecret extracts the per-item sessions token from a work
// item's secret payload.
//
// The secret the poll response populates is not itself a credential: it is a
// URL-safe base64 JSON payload bundling the per-item material — the
// sessions_token (the bearer for this item's work lifecycle and session-level
// calls) plus ingress / source tokens this worker does not consume. Returns
// the sessions token, or "" (meaning: fall back to the environment key) when
// the payload is missing, doesn't decode, or carries no token. Never log the
// payload or anything extracted from it.
func sessionsTokenFromSecret(secret string) string {
	if secret == "" {
		return ""
	}
	// The payload may arrive with or without base64 padding; RawURLEncoding
	// after stripping any padding accepts both forms.
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(secret, "="))
	if err != nil {
		return ""
	}
	var parsed struct {
		SessionsToken string `json:"sessions_token"`
	}
	// A payload that is not a JSON object (or has no usable token) resolves
	// to "" — the caller falls back to the environment key.
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return ""
	}
	return parsed.SessionsToken
}
