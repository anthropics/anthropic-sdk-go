package anthropic_test

// The fake writes only event sequences and responses that the API can produce.

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"log/slog"
	"maps"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/stretchr/testify/require"
)

const (
	primary = "sthr_primary"
	child   = "sthr_child"
	// grader is a thread whose calls reach the session's log while its status events never do.
	grader = "sthr_grader"

	// minLatency keeps what the runner does from tying with a step.
	minLatency            = 1.0 / 512
	toolOverhead          = minLatency / 64
	streamInactivityLimit = 600.0
	maxBody               = 20_000

	// reset is the status of a request that got a connection error.
	reset = -1
	// letThrough is the status of a fault that leaves its request alone.
	letThrough = 0

	confirmationType = "user.tool_confirmation"
)

var (
	never   = math.Inf(1)
	mcpCall = event{"type": "agent.mcp_tool_use", "mcp_server_name": "server"}
)

type event = map[string]any

func seconds(s float64) time.Duration { return time.Duration(math.Round(s * float64(time.Second))) }

// fakeCall's zero values mean an allowed call of bash by the primary thread.
type fakeCall struct {
	id, name, thread string
	custom           bool
	// permission is what the server does with the call. The event of a custom call can leave it out.
	permission string
	byServer   bool
	seconds    float64
	// output is what the tools of defaultTools do: ok, fail, empty_image (the API refuses it) or huge (too large).
	output string
	extra  event
}

func (c fakeCall) withDefaults() fakeCall {
	c.name, c.thread = cmp.Or(c.name, "bash"), cmp.Or(c.thread, primary)
	c.permission, c.output = cmp.Or(c.permission, "allow"), cmp.Or(c.output, "ok")
	return c
}

func (c fakeCall) in(thread string) fakeCall {
	c.thread = thread
	return c
}

func (c fakeCall) with(permission string) fakeCall {
	c.permission = permission
	return c
}

func (c fakeCall) for10s() fakeCall {
	c.seconds = 10
	return c
}

func (c fakeCall) isMCP() bool          { return c.extra["type"] == mcpCall["type"] }
func (c fakeCall) customPrefix() string { return map[bool]string{true: "custom_"}[c.custom] }

type callState struct {
	call            fakeCall
	shownPermission string
	resolved        bool // a result sent now is dropped
	confirmed       bool // the thread has processed an allow
	confirmations   []event
	results         []string
	listedBy        []string
	// waitEndedBy has the status events that show that the session or the call's thread no longer waits on it.
	waitEndedBy []string
}

type fakeThread struct {
	status     string
	batch      []string
	stopReason string
}

type tracedRequest struct {
	at     float64
	kind   string
	status int
	http   *http.Request
}

type tracedPost struct {
	at     float64
	events []event
	status int
}

type timed[T any] struct {
	at    float64
	value T
}

// sessionTrace has times in seconds since the runner attached, or never.
type sessionTrace struct {
	steps    []step
	starts   []timed[string]
	cancels  []timed[string]
	requests []tracedRequest
	posts    []tracedPost
	yields   []timed[anthropic.DispatchedToolCall]
	closes   []float64

	ended     float64
	cancelled float64
	exited    float64
	err       error
}

func mapSlice[T, U any](in []T, f func(T) U) []U {
	out := make([]U, 0, len(in))
	for _, v := range in {
		out = append(out, f(v))
	}
	return out
}

func filter[T any](in []T, keep func(T) bool) []T {
	return slices.DeleteFunc(slices.Clone(in), func(v T) bool { return !keep(v) })
}

func values[T any](in []timed[T]) []T { return mapSlice(in, func(t timed[T]) T { return t.value }) }

func atTenths(at float64, id string) string { return fmt.Sprintf("%s@%g", id, math.Round(at*10)/10) }

func (t *sessionTrace) started() []string { return values(t.starts) }

func (t *sessionTrace) startedAt() []string {
	return mapSlice(t.starts, func(s timed[string]) string { return atTenths(s.at, s.value) })
}

func (t *sessionTrace) cancelledAt() []string {
	return mapSlice(t.cancels, func(s timed[string]) string { return atTenths(s.at, s.value) })
}

func (t *sessionTrace) calls() []anthropic.DispatchedToolCall { return values(t.yields) }

func (t *sessionTrace) yielded() []string {
	return mapSlice(t.calls(), func(c anthropic.DispatchedToolCall) string { return c.ToolUseID })
}

func (t *sessionTrace) yieldedAt() []string {
	return mapSlice(t.yields, func(y timed[anthropic.DispatchedToolCall]) string { return atTenths(y.at, y.value.ToolUseID) })
}

func (t *sessionTrace) kinds() []string {
	return mapSlice(t.requests, func(r tracedRequest) string { return r.kind })
}

func (t *sessionTrace) ofKind(kind string) []tracedRequest {
	return filter(t.requests, func(r tracedRequest) bool { return r.kind == kind })
}

func (t *sessionTrace) times(kind string) []float64 {
	return mapSlice(t.ofKind(kind), func(r tracedRequest) float64 { return r.at })
}

func (t *sessionTrace) statuses(kind string) []int {
	return mapSlice(t.ofKind(kind), func(r tracedRequest) int { return r.status })
}

func (t *sessionTrace) postsOf(id string) []tracedPost {
	return filter(t.posts, func(p tracedPost) bool { return target(p.events[0]) == id })
}

func (t *sessionTrace) textsSent(id string) []string {
	return mapSlice(t.postsOf(id), func(p tracedPost) string {
		return p.events[0]["content"].([]any)[0].(event)["text"].(string)
	})
}

func (t *sessionTrace) headers(name string) []string {
	return mapSlice(t.requests, func(r tracedRequest) string { return r.http.Header.Get(name) })
}

type connection struct {
	session *fakeSession
	ctx     context.Context

	delivered                       map[string]bool
	sessionStatus                   string
	retrievedAt, listedAt, closedAt float64
	listed                          []event
	filteredOut                     map[string]bool
	pagedAt                         map[string]float64
	inOrder, streamed, ended        bool

	queue  []any
	pushed chan struct{}

	unread bytes.Buffer
	reads  int
}

func (c *connection) push(items ...any) {
	c.queue = append(c.queue, items...)
	select {
	case c.pushed <- struct{}{}:
	default:
	}
}

func (c *connection) Read(p []byte) (int, error) {
	if c.unread.Len() == 0 {
		if err := c.receiveChunk(); err != nil {
			return 0, err
		}
	}
	return c.unread.Read(p)
}

func (c *connection) receiveChunk() error {
	f := c.session
	f.mu.Lock()
	defer f.mu.Unlock()
	c.reads++
	if c.reads == 1 {
		c.unread.WriteString(": connected\n\n")
		return nil
	}
	alreadyArrived := c.reads == 2 && f.inOneChunk && len(c.queue) > 0
	for !c.ended {
		if err := c.waitForItem(alreadyArrived); err != nil {
			return err
		}
		var item any = "eof"
		if len(c.queue) > 0 {
			item, c.queue = c.queue[0], c.queue[1:]
		}
		ev, isEvent := item.(event)
		if !isEvent {
			return c.end(item.(string))
		}
		c.deliver(ev)
		if !f.inOneChunk || len(c.queue) == 0 {
			return nil
		}
		if _, nextIsEvent := c.queue[0].(event); !nextIsEvent {
			return nil
		}
	}
	return io.EOF
}

func (c *connection) waitForItem(alreadyArrived bool) error {
	f := c.session
	inactive := time.After(seconds(streamInactivityLimit))
	for timedOut := false; len(c.queue) == 0 && !timedOut; {
		f.mu.Unlock()
		select {
		case <-c.pushed:
		case <-inactive:
			timedOut = true
		case <-c.ctx.Done():
		}
		f.mu.Lock()
		if c.ctx.Err() != nil {
			return c.ctx.Err()
		}
	}
	if alreadyArrived {
		return nil
	}
	return f.sleep(c.ctx, minLatency)
}

func (c *connection) end(how string) error {
	c.ended = true
	switch how {
	case "eof":
		return io.EOF
	case "reset":
		return errors.New("connection reset")
	}
	c.unread.WriteString("event: error\ndata: {\"type\":\"error\",\"error\":{\"type\":\"api_error\",\"message\":\"failed\"}}\n\n")
	return nil
}

func (c *connection) deliver(ev event) {
	f := c.session
	c.streamed = true
	c.delivered[id(ev)] = true
	// A status that the history left out can arrive after a newer one that it listed.
	c.inOrder = c.inOrder && !(c.filteredOut[id(ev)] && strings.HasPrefix(ev["type"].(string), "session.status_"))
	f.recordRead(id(ev), f.now())
	f.recordMustStop(ev["type"] == "session.status_terminated" || ev["type"] == "session.deleted")
	fmt.Fprintf(&c.unread, "event: %s\ndata: %s\n\n", ev["type"], toJSON(ev))
}

func (c *connection) Close() error {
	f := c.session
	f.mu.Lock()
	defer f.mu.Unlock()
	if slices.Contains(f.streams, c) {
		f.removeStream(c)
		f.observer.streamClosed(f, c)
		c.closedAt = f.now()
		f.trace.closes = append(f.trace.closes, c.closedAt)
	}
	return nil
}

type fault struct {
	status    int
	committed bool
}

type fakeOptions struct {
	latency  float64
	pageSize int // zero means 1000
	// hidesCustomPermissions leaves the permission out of the events of custom calls.
	hidesCustomPermissions bool
	hidesPending           bool
	// selfHosted makes a thread idle only on custom and unconfirmed calls, and
	// write the server's results only once no call needs a client's input.
	selfHosted bool
	// asyncTools is the async_tools.type of the session. With enabled, a thread other than the grader makes calls
	// and takes input while other calls are open, and idles only once the server has nothing left to do.
	asyncTools string
}

func (o fakeOptions) isAsync(thread string) bool {
	return o.asyncTools == "enabled" && thread != grader
}

type fakeSession struct {
	fakeOptions
	mu       sync.Mutex
	observer observer
	cancel   func()
	misuse   []string
	workAPI  *fakeWorkAPI // the API in front of the session, if workers share it

	trace           sessionTrace
	log, pending    []event
	calls           map[string]*callState
	callIDs         []string
	threads         map[string]*fakeThread
	state           string
	inOneChunk      bool
	retrievedStatus string
	streams         []*connection
	// view is the latest connection whose history was read to the end.
	view      *connection
	firstSeen map[string]float64
	readAt    float64
	// activeAt is when the history was last read to the end after the session was retrieved as not idle.
	activeAt float64
	// mustStopAt is when the runner was told that the session ended, or a read of it was refused permanently.
	mustStopAt float64

	newest        *connection
	start         time.Time
	until         float64
	nextID        int
	appends       [][]event
	sessionStatus string
	toLose        int
	reordering    bool
	delayed       []event
	faults        map[string][]fault
}

func newFakeSession(opts fakeOptions) *fakeSession {
	opts.pageSize = cmp.Or(opts.pageSize, 1000)
	f := &fakeSession{
		fakeOptions: opts,
		observer:    noObserver{},
		trace:       sessionTrace{ended: never, cancelled: never, exited: never},
		calls:       map[string]*callState{},
		threads:     map[string]*fakeThread{},
		state:       "live",
		firstSeen:   map[string]float64{},
		mustStopAt:  never,
		start:       time.Now(),
		faults:      map[string][]fault{},
	}
	for _, thread := range []string{primary, child, grader} {
		f.threads[thread] = &fakeThread{status: "new", stopReason: "end_turn"}
	}
	return f
}

func (f *fakeSession) now() float64 { return time.Since(f.start).Seconds() }

// sleep releases f.mu while it sleeps.
func (f *fakeSession) sleep(ctx context.Context, s float64) error {
	f.mu.Unlock()
	defer f.mu.Lock()
	select {
	case <-time.After(seconds(s)):
	case <-ctx.Done():
	}
	return ctx.Err()
}

func (f *fakeSession) recordMustStop(must bool) {
	if must {
		f.mustStopAt = min(f.mustStopAt, f.now())
	}
}

func (f *fakeSession) recordRead(id string, at float64) {
	f.readAt = f.now()
	if _, ok := f.firstSeen[id]; !ok {
		f.firstSeen[id] = at
	}
}

func (f *fakeSession) removeStream(c *connection) {
	f.streams = filter(f.streams, func(other *connection) bool { return other != c })
}

// Steps at time 0 happen before the runner attaches.
type step struct {
	at   float64
	name string
	args []any
	// apply returns false, and changes nothing, if the API cannot take the action in this state.
	apply func(*fakeSession) bool
	// candidates, if set, returns the steps to try in place of this one. The first that applies takes place.
	candidates func(*fakeSession) iter.Seq[step]
}

func (s step) String() string { return fmt.Sprintf("%g %s%+v", s.at, s.name, s.args) }

type schedule struct {
	now   float64
	steps []step
}

func at(now float64) schedule { return schedule{now: now} }

func (s schedule) at(now float64) schedule { return schedule{now, s.steps} }

func (s schedule) and(other schedule) schedule {
	return schedule{s.now, slices.Concat(s.steps, other.steps)}
}

func (s schedule) then(other schedule) schedule {
	for _, step := range other.steps {
		s = s.add(step.name, step.apply, step.args...)
	}
	return s
}

func (s schedule) add(name string, apply func(*fakeSession) bool, args ...any) schedule {
	return schedule{s.now, append(slices.Clip(s.steps), step{at: s.now, name: name, args: args, apply: apply})}
}

type disabled struct{}

// requireEnabled ends the action, before it changes anything, if the API cannot take it in this state.
func requireEnabled(enabled bool) {
	if !enabled {
		panic(disabled{})
	}
}

func (s schedule) act(name string, action func(*fakeSession), args ...any) schedule {
	return s.add(name, func(f *fakeSession) bool {
		defer func() {
			if cause := recover(); cause != nil && cause != (disabled{}) {
				panic(cause)
			}
		}()
		action(f)
		return true
	}, args...)
}

func (s schedule) running(thread string) schedule {
	if s = s.startTurn(primary); thread != primary {
		s = s.startTurn(thread)
	}
	return s
}

func (s schedule) requiringAction(calls ...fakeCall) schedule {
	thread := calls[0].withDefaults().thread
	return s.running(thread).emitCalls(calls...).requireAction(thread)
}

func oneOf(value string, options ...string) bool { return slices.Contains(options, value) }

func (s schedule) startTurn(thread string) schedule {
	return s.act("startTurn", func(f *fakeSession) {
		t, p := f.threads[thread], f.threads[primary]
		requireEnabled(oneOf(t.status, "new", "turn_ended", "retries_exhausted") && len(t.batch) == 0 && f.canAct(thread))
		requireEnabled(thread == primary || p.status == "running" && (len(p.batch) == 0 || f.isAsync(thread)))
		if thread == child && t.status == "new" {
			f.append(f.event("session.thread_created", event{"session_thread_id": thread, "agent_name": "child"}))
		}
		f.setStatus(thread, "running", statusOptions{})
		if thread == primary {
			f.acceptMessage()
			f.moveToLog(f.pendingMessages()...)
		}
	}, thread)
}

func (s schedule) emitCalls(calls ...fakeCall) schedule {
	args := mapSlice(calls, func(c fakeCall) any { return c })
	calls = mapSlice(calls, fakeCall.withDefaults)
	return s.act("emitCalls", func(f *fakeSession) {
		thread := calls[0].thread
		t := f.threads[thread]
		requireEnabled(t.status == "running" && (len(t.batch) == 0 || f.isAsync(thread)) && f.canAct(thread))
		requireEnabled(thread != grader || !slices.ContainsFunc(calls, func(c fakeCall) bool { return c.custom }))
		var events []event
		for _, call := range calls {
			ev := f.recordCall(call)
			if thread == primary || slices.Contains(f.blockedOn(thread), call.id) {
				events = append(events, ev)
			}
		}
		f.append(events...)
	}, args...)
}

// otherIDs are ids of no tool call.
func (s schedule) requireAction(thread string, otherIDs ...string) schedule {
	return s.act("requireAction", func(f *fakeSession) {
		requireEnabled(oneOf(f.threads[thread].status, "running", "rescheduled", "retries_exhausted") && f.canRequireAction(thread) && f.canAct(thread))
		requireEnabled(!f.isAsync(thread) || len(f.blockedOn(thread)) == len(f.threads[thread].batch))
		f.setStatus(thread, "requires_action", statusOptions{otherIDs: otherIDs})
	}, thread, otherIDs)
}

func (s schedule) resume(thread string) schedule {
	return s.act("resume", func(f *fakeSession) {
		t := f.threads[thread]
		work := f.isAsync(thread) || len(f.blockedOn(thread)) < len(t.batch)
		requireEnabled((t.status == "requires_action" && work || t.status == "rescheduled") && f.canAct(thread))
		f.setStatus(thread, "running", statusOptions{})
	}, thread)
}

func (s schedule) writeServerResult(thread string) schedule {
	return s.act("writeServerResult", func(f *fakeSession) {
		t := f.threads[thread]
		ids := filter(t.batch, func(id string) bool { return !slices.Contains(f.blockedOn(thread), id) })
		requireEnabled(len(ids) > 0 && t.status == "running" && f.canAct(thread))
		requireEnabled(!f.selfHosted || len(f.blockedOn(thread)) == 0)
		if thread == primary {
			f.writeResult(ids[0], "")
		} else {
			f.resolve(ids[0])
		}
	}, thread)
}

// processInput moves one pending input to the log under the same id.
func (s schedule) processInput(thread string) schedule {
	return s.act("processInput", func(f *fakeSession) {
		t, blockedOn := f.threads[thread], f.blockedOn(thread)
		requireEnabled(len(blockedOn) > 0 && oneOf(t.status, "running", "requires_action", "retries_exhausted") && f.canAct(thread))
		if f.isAsync(thread) {
			f.processInputOfAnyCall(thread)
			return
		}
		head := f.calls[blockedOn[0]]
		confirming := !oneOf(head.call.permission, "allow", "deny") && !head.confirmed
		rows := filter(f.pending, func(row event) bool {
			return slices.Contains(blockedOn, target(row)) && (row["type"] == confirmationType) == confirming &&
				(target(row) == blockedOn[0] || f.calls[target(row)].call.permission == "allow")
		})
		requireEnabled(len(rows) > 0)

		f.take(rows[0])

		if t.status != "running" && (t.status == "retries_exhausted" || !slices.Equal(f.blockedOn(thread), blockedOn)) {
			status := "running"
			if f.canRequireAction(thread) && !head.call.byServer {
				status = "requires_action"
			}
			f.setStatus(thread, status, statusOptions{})
		}
	}, thread)
}

func (f *fakeSession) processInputOfAnyCall(thread string) {
	rows := filter(f.pending, func(row event) bool {
		state := f.calls[target(row)]
		return slices.Contains(f.blockedOn(thread), target(row)) &&
			(row["type"] == confirmationType) == (state.call.permission != "allow" && !state.confirmed)
	})
	requireEnabled(len(rows) > 0)
	if f.threads[thread].status != "running" {
		f.setStatus(thread, "running", statusOptions{})
	}
	f.take(rows[0])
}

func (f *fakeSession) take(row event) {
	f.moveToLog(row)
	switch {
	case row["type"] != confirmationType:
		f.resolve(target(row))
	case row["result"] == "allow":
		f.calls[target(row)].confirmed = true
	default:
		f.writeResult(target(row), "")
	}
}

// closeCall ends the script that made the call, or withdraws the call, while its thread keeps running.
func (s schedule) closeCall(id, customResultType string) schedule {
	return s.act("closeCall", func(f *fakeSession) {
		requireEnabled(f.calls[id] != nil)
		thread := f.calls[id].call.thread
		requireEnabled(f.isAsync(thread) && slices.Contains(f.threads[thread].batch, id))
		requireEnabled(f.threads[thread].status == "running" && f.canAct(thread))
		f.writeResult(id, customResultType)
	}, id, customResultType)
}

func (s schedule) reschedule(thread string) schedule {
	return s.act("reschedule", func(f *fakeSession) {
		requireEnabled(oneOf(f.threads[thread].status, "running", "requires_action") && thread != grader && f.canAct(thread))
		f.setStatus(thread, "rescheduled", statusOptions{})
	}, thread)
}

func (s schedule) exhaustRetries(thread string) schedule {
	return s.act("exhaustRetries", func(f *fakeSession) {
		requireEnabled(oneOf(f.threads[thread].status, "running", "requires_action", "rescheduled") && thread != grader && f.canAct(thread))
		f.setStatus(thread, "retries_exhausted", statusOptions{})
	}, thread)
}

// continueWithoutResults makes the thread move on from its calls, and the log shows no results for them.
func (s schedule) continueWithoutResults(thread string) schedule {
	return s.act("continueWithoutResults", func(f *fakeSession) {
		t := f.threads[thread]
		requireEnabled(len(t.batch) > 0 && oneOf(t.status, "running", "requires_action") && f.canAct(thread))
		requireEnabled(!f.isAsync(thread))
		t.batch = nil
		f.setStatus(thread, "running", statusOptions{})
	}, thread)
}

func (s schedule) endTurn(thread string) schedule { return s.endTurnWith(thread, "end_turn") }

func (s schedule) endTurnWith(thread, stopReason string) schedule {
	return s.act("endTurn", func(f *fakeSession) {
		t := f.threads[thread]
		requireEnabled(t.status == "running" && len(t.batch) == 0 && f.canAct(thread))
		t.stopReason = stopReason
		f.setStatus(thread, "turn_ended", statusOptions{})
	}, thread, stopReason)
}

// emitEarlyEndTurn makes the session's status say that the turn ended, though the subagent has not finished.
func (s schedule) emitEarlyEndTurn() schedule {
	return s.act("emitEarlyEndTurn", func(f *fakeSession) {
		requireEnabled(f.threads[primary].status == "turn_ended" && oneOf(f.threads[child].status, "running", "requires_action") && f.state == "live")
		f.sessionStatus = ""
		f.append(f.statusEvent("session.status_", "end_turn", "idle", nil))
	})
}

func (s schedule) updateSessionStatus() schedule {
	return s.act("updateSessionStatus", func(f *fakeSession) {
		requireEnabled(f.state == "live" && f.threads[primary].status != "new")
		f.append(f.sessionEvents(primary)...)
	})
}

func (s schedule) emitOtherEvent(eventType string) schedule {
	return s.act("emitOtherEvent", func(f *fakeSession) {
		requireEnabled(f.state == "live")
		f.append(f.event(eventType, nil))
	}, eventType)
}

// setRetrievedStatus sets a status that this version of the SDK does not know, or clears it.
func (s schedule) setRetrievedStatus(status string) schedule {
	return s.act("setRetrievedStatus", func(f *fakeSession) { f.retrievedStatus = status }, status)
}

// sendMessage sends a message that is listed as pending until a turn starts, which may never happen.
func (s schedule) sendMessage() schedule {
	return s.act("sendMessage", func(f *fakeSession) {
		requireEnabled(f.state == "live")
		f.acceptMessage()
	})
}

func (s schedule) confirm(id, result string) schedule {
	return s.act("confirm", func(f *fakeSession) {
		state := f.calls[id]
		requireEnabled(f.state == "live" && state != nil && !oneOf(state.shownPermission, "", "allow", "deny") && f.logged(id))
		row := f.accept(state.call.thread, event{"type": confirmationType, "tool_use_id": id, "result": result})
		state.confirmations = append(state.confirmations, row)
		state.resolved = state.resolved || state.confirmations[0]["result"] != "allow"
	}, id, result)
}

func (s schedule) sendResult(id string) schedule {
	return s.act("sendResult", func(f *fakeSession) {
		requireEnabled(f.calls[id] != nil && f.logged(id))
		custom := f.calls[id].call.customPrefix()
		accepted, _ := f.send(event{"type": "user." + custom + "tool_result", custom + "tool_use_id": id, "content": []any{}}).body["data"].([]event)
		requireEnabled(len(accepted) > 0)
	}, id)
}

func (s schedule) interrupt() schedule { return s.interruptThread("") }

// The log shows no interrupt that names a subagent.
func (s schedule) interruptThread(named string) schedule {
	return s.act("interrupt", func(f *fakeSession) {
		requireEnabled(f.state == "live" && f.threads[primary].status != "new")
		interrupted := map[string][]string{"": {grader, child, primary}, primary: {grader, primary}, child: {child}}[named]
		var stale []string
		if named == "" && f.threads[child].status == "requires_action" {
			stale = f.blockedOn(child)
		}
		for _, thread := range interrupted {
			f.resolveBatch(thread)
		}
		if named != child {
			f.moveToLog(f.pendingMessages()...)
			f.append(f.event("user.interrupt", nil))
		}
		for _, thread := range interrupted {
			if t := f.threads[thread]; !oneOf(t.status, "new", "turn_ended", "terminated") {
				t.stopReason = "end_turn"
				f.setStatus(thread, "turn_ended", statusOptions{threadOnly: true})
			}
		}
		if len(stale) > 0 {
			// The session's status lags the subagent's.
			f.append(f.statusEvent("session.status_", "requires_action", "idle", stale))
			f.sessionStatus = ""
		}
		f.append(f.sessionEvents(cmp.Or(named, primary))...)
	}, named)
}

func (s schedule) terminateThread() schedule { return s.terminateThreadShown(true) }

// terminateThreadShown writes no result, and the log may not show the termination.
func (s schedule) terminateThreadShown(shown bool) schedule {
	return s.act("terminateThread", func(f *fakeSession) {
		t := f.threads[child]
		requireEnabled(f.state == "live" && !oneOf(t.status, "new", "terminated"))
		t.batch = nil
		f.setStatus(child, "terminated", statusOptions{hidden: !shown})
	}, shown)
}

// resumeTerminatedThread is late input that makes the subagent's terminated thread run again.
func (s schedule) resumeTerminatedThread() schedule {
	return s.act("resumeTerminatedThread", func(f *fakeSession) {
		requireEnabled(f.state == "live" && f.threads[child].status == "terminated")
		f.setStatus(child, "running", statusOptions{})
	})
}

func (s schedule) terminate() schedule {
	return s.act("terminate", func(f *fakeSession) {
		requireEnabled(f.state == "live")
		f.setStatus(primary, "terminated", statusOptions{threadOnly: true})
		f.append(f.event("session.status_terminated", nil))
		f.end("terminated", true)
	})
}

// archive can show only on the streams that are open now. If it is not published, they stay open.
func (s schedule) archive(published bool) schedule {
	return s.act("archive", func(f *fakeSession) {
		requireEnabled(f.state == "live" && f.status() == "idle")
		f.end("terminated", published, "session.status_terminated")
	}, published)
}

func (s schedule) delete(published bool) schedule {
	return s.act("delete", func(f *fakeSession) {
		requireEnabled(f.state != "deleted" && oneOf(f.status(), "idle", "terminated"))
		f.end("deleted", published, "session.deleted")
	}, published)
}

func (s schedule) cancelConsumer() schedule {
	return s.act("cancelConsumer", func(f *fakeSession) {
		f.trace.cancelled = min(f.trace.cancelled, f.now())
		f.cancel()
	})
}

// waitUntil needs a runner that has attached.
func (s schedule) waitUntil(done func(*sessionTrace) bool) schedule {
	return s.act("waitUntil", func(f *fakeSession) {
		requireEnabled(s.now > 0)
		for !done(&f.trace) && f.trace.exited == never && f.now() < f.until {
			_ = f.sleep(context.Background(), 0.01)
		}
	})
}

func (s schedule) lose(appends int) schedule {
	return s.act("lose", func(f *fakeSession) { f.toLose += appends }, appends)
}

func (s schedule) duplicate(appends int) schedule {
	return s.act("duplicate", func(f *fakeSession) {
		latest := slices.Concat(f.appends[max(0, len(f.appends)-appends):]...)
		for _, stream := range f.streams {
			sent := maps.Clone(stream.delivered)
			for _, item := range stream.queue {
				if ev, ok := item.(event); ok {
					sent[id(ev)] = true
				}
			}
			stream.push(items(filter(latest, func(ev event) bool { return sent[id(ev)] }))...)
		}
	}, appends)
}

// reorder gives streams the next append after the one that follows it, unless that puts a result before its call.
func (s schedule) reorder() schedule {
	return s.act("reorder", func(f *fakeSession) { f.reordering = true })
}

// deliverInOneChunk makes the runner read all queued events at once, and its first read does not wait.
func (s schedule) deliverInOneChunk() schedule {
	return s.act("deliverInOneChunk", func(f *fakeSession) { f.inOneChunk = true })
}

// closeStream ends the streams with eof, error (an error frame) or reset.
func (s schedule) closeStream(how string) schedule {
	return s.act("closeStream", func(f *fakeSession) {
		for _, stream := range f.streams {
			stream.push(how)
		}
	}, how)
}

func (s schedule) fail(kind string, status, times int) schedule {
	return s.failCommitted(kind, status, times, false)
}

func (s schedule) failCommitted(kind string, status, times int, committed bool) schedule {
	return s.act("fail", func(f *fakeSession) {
		f.faults[kind] = append(f.faults[kind], slices.Repeat([]fault{{status, committed}}, times)...)
	}, kind, status, times, committed)
}

type fakeResponse struct {
	status int
	body   event
	stream *connection
	final  bool // tells the client not to retry
}

func (r fakeResponse) toHTTP(req *http.Request) *http.Response {
	if r.stream != nil {
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: r.stream, Request: req}
	}
	header := http.Header{"Content-Type": {"application/json"}}
	if r.final {
		header.Set("X-Should-Retry", "false")
	}
	return &http.Response{StatusCode: r.status, Header: header, Body: io.NopCloser(strings.NewReader(toJSON(r.body))), Request: req}
}

func apiError(status int, message string) fakeResponse {
	return fakeResponse{status: status, body: event{"type": "error", "error": event{"type": "error", "message": message}}}
}

func (f *fakeSession) status() string {
	anyThread := func(status string) bool {
		return slices.ContainsFunc(slices.Collect(maps.Values(f.threads)), func(t *fakeThread) bool { return t.status == status })
	}
	switch {
	case f.state != "live":
		return "terminated"
	case f.retrievedStatus != "":
		return f.retrievedStatus
	case anyThread("running"):
		return "running"
	case anyThread("rescheduled"):
		return "rescheduling"
	}
	return "idle"
}

func (f *fakeSession) RoundTrip(req *http.Request) (*http.Response, error) {
	kind := map[string]string{"GET ": "get", "GET /events/stream": "stream", "GET /events": "list", "POST /events": "send"}[req.Method+" "+strings.TrimPrefix(req.URL.Path, "/v1/sessions/sesn_1")]
	var body []byte
	if req.Body != nil {
		body, _ = io.ReadAll(req.Body)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	at := f.now()
	if err := f.sleep(req.Context(), f.latency/2); err != nil {
		return nil, err
	}

	var injected fault
	if faults := f.faults[kind]; len(faults) > 0 {
		injected, f.faults[kind] = faults[0], faults[1:]
	}
	var response fakeResponse
	if injected.status == letThrough || injected.committed {
		response = f.respond(kind, req, body)
	}
	status := cmp.Or(injected.status, response.status)
	f.trace.requests = append(f.trace.requests, tracedRequest{at, kind, status, req})
	if kind == "send" {
		f.trace.posts = append(f.trace.posts, tracedPost{at, sentEvents(body), status})
	}
	if err := f.sleep(req.Context(), f.latency/2+minLatency); err != nil {
		f.removeStream(response.stream)
		return nil, err
	}

	f.recordMustStop(kind != "send" && isFatal(status))
	if status == reset {
		return nil, errors.New("connection reset")
	}
	if injected.status != letThrough {
		response = apiError(status, "injected")
	}
	if kind == "list" && status == 200 {
		f.recordPage(response.body)
	}
	return response.toHTTP(req), nil
}

func (f *fakeSession) respond(kind string, req *http.Request, body []byte) fakeResponse {
	if f.state == "deleted" {
		return apiError(404, "Session not found")
	}
	if f.workAPI != nil {
		if response, ok := f.workAPI.respondShared(kind, req); ok {
			return response
		}
	}
	if kind == "stream" {
		if len(f.streams) > 0 {
			f.misuse = append(f.misuse, "the runner opened a second event stream")
		}
		return f.openStream(req)
	}
	if f.newest == nil {
		f.misuse = append(f.misuse, "the session was used before a stream was opened")
		return apiError(500, "no stream")
	}
	switch kind {
	case "get":
		f.newest.sessionStatus, f.newest.retrievedAt = f.status(), f.now()-f.latency/2
		session := event{"id": "sesn_1", "type": "session", "status": f.status()}
		if f.asyncTools != "" {
			session["async_tools"] = event{"type": f.asyncTools}
		}
		return fakeResponse{status: 200, body: session}
	case "list":
		return f.page(req)
	}
	if len(body) > maxBody {
		return apiError(413, "Request is too large")
	}
	return f.send(sentEvents(body)[0])
}

func (f *fakeSession) openStream(req *http.Request) fakeResponse {
	f.newest = &connection{
		session: f, ctx: req.Context(), delivered: map[string]bool{}, filteredOut: map[string]bool{}, pagedAt: map[string]float64{},
		retrievedAt: never, listedAt: never, closedAt: never, inOrder: true, pushed: make(chan struct{}, 1),
	}
	f.streams = append(f.streams, f.newest)
	return fakeResponse{status: 200, stream: f.newest}
}

func (f *fakeSession) page(req *http.Request) fakeResponse {
	start, _ := strconv.Atoi(req.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(cmp.Or(req.URL.Query().Get("limit"), "20"))
	end := start + min(limit, f.pageSize)
	wanted := req.URL.Query()["types[]"]
	isWanted := func(ev event) bool { return wanted == nil || oneOf(ev["type"].(string), wanted...) }
	log := filter(f.log, isWanted)
	for _, ev := range f.log {
		f.newest.filteredOut[id(ev)] = !isWanted(ev)
	}
	page := log[start:min(end, len(log))]
	var nextPage any = strconv.Itoa(end)
	if end >= len(log) {
		nextPage = nil
		if !f.hidesPending {
			page = append(page, filter(f.pending, isWanted)...)
		}
	}
	if start == 0 {
		f.newest.listed = nil
	}
	f.newest.listed = append(f.newest.listed, page...)
	return fakeResponse{status: 200, body: event{"data": append([]event{}, page...), "next_page": nextPage}}
}

func (f *fakeSession) recordPage(body event) {
	for _, ev := range body["data"].([]event) {
		f.newest.pagedAt[id(ev)] = f.now()
	}
	if body["next_page"] != nil {
		return
	}
	f.view = f.newest
	f.recordMustStop(f.view.sessionStatus == "terminated" || slices.Contains(types(f.view.listed), "session.status_terminated"))
	f.view.listedAt, f.readAt = f.now(), f.now()
	if f.view.sessionStatus != "idle" {
		f.activeAt = f.now()
	}
	for _, ev := range f.view.listed {
		f.view.delivered[id(ev)] = true
		f.recordRead(id(ev), f.view.pagedAt[id(ev)])
	}
}

func (f *fakeSession) send(ev event) fakeResponse {
	state := f.calls[target(ev)]
	content, _ := ev["content"].([]any)
	isEmpty := func(block any) bool {
		source, _ := block.(event)["source"].(event)
		return block.(event)["text"] == "" || source["data"] == ""
	}
	switch {
	case f.state != "live":
		return apiError(400, "Cannot send events to archived session")
	case slices.ContainsFunc(content, isEmpty):
		return apiError(400, "Invalid content")
	case state == nil || state.call.byServer || state.call.custom != (ev["type"] == "user.custom_tool_result") ||
		f.threads[state.call.thread].status == "terminated":
		return apiError(400, "The id does not match any tool use event")
	case state.resolved:
		return fakeResponse{status: 200, body: event{"data": []event{}}}
	case state.call.permission != "allow" && len(state.confirmations) == 0:
		return apiError(400, "The tool use is not allowed")
	}
	state.resolved = true
	row := f.accept(state.call.thread, ev)
	state.results = append(state.results, id(row))
	return fakeResponse{status: 200, body: event{"data": []event{row}}}
}

const processedAt = "2026-01-01T00:00:00Z"

func (f *fakeSession) event(eventType string, fields event) event {
	ev := event{"id": fmt.Sprintf("sevt_%d", f.nextID), "type": eventType, "processed_at": processedAt}
	f.nextID++
	maps.Copy(ev, fields)
	return ev
}

func (f *fakeSession) recordCall(call fakeCall) event {
	state := &callState{call: call}
	if !(f.hidesCustomPermissions && call.custom) {
		state.shownPermission = call.permission
	}
	f.calls[call.id] = state
	f.callIDs = append(f.callIDs, call.id)
	f.threads[call.thread].batch = append(f.threads[call.thread].batch, call.id)

	input := event{"id": call.id, "seconds": call.seconds, "output": call.output}
	ev := f.event("agent."+call.customPrefix()+"tool_use", event{"name": call.name, "input": input})
	maps.Copy(ev, call.extra)
	ev["id"] = call.id
	if state.shownPermission != "" {
		ev["evaluated_permission"] = state.shownPermission
	}
	if call.thread != primary {
		ev["session_thread_id"] = call.thread
	}
	return ev
}

func (f *fakeSession) logged(eventID string) bool {
	return slices.ContainsFunc(f.log, func(ev event) bool { return id(ev) == eventID })
}

func (f *fakeSession) canAct(thread string) bool {
	grading := oneOf(f.threads[grader].status, "running", "requires_action")
	return f.state == "live" && !(thread == primary && grading)
}

func (f *fakeSession) blockedOn(thread string) []string {
	return filter(f.threads[thread].batch, func(id string) bool {
		state := f.calls[id]
		return state.call.permission != "deny" && (!state.call.byServer || state.call.permission != "allow" && !state.confirmed)
	})
}

func (f *fakeSession) canRequireAction(thread string) bool {
	return slices.ContainsFunc(f.blockedOn(thread), func(id string) bool {
		state := f.calls[id]
		return !f.selfHosted || state.call.custom || state.call.permission != "allow" && !state.confirmed
	})
}

func (f *fakeSession) accept(thread string, ev event) event {
	row := f.event("", ev)
	if thread != primary {
		row["session_thread_id"] = thread
	}
	delete(row, "processed_at")
	f.pending = append(f.pending, row)
	return row
}

func (f *fakeSession) acceptMessage() {
	f.accept(primary, event{"type": "user.message", "content": []event{{"type": "text", "text": "hi"}}})
}

func (f *fakeSession) pendingMessages() []event {
	return filter(f.pending, func(row event) bool { return row["type"] == "user.message" })
}

func (f *fakeSession) moveToLog(rows ...event) {
	moved := mapSlice(rows, id)
	f.pending = filter(f.pending, func(row event) bool { return !slices.Contains(moved, id(row)) })
	f.append(mapSlice(rows, func(row event) event {
		row = maps.Clone(row)
		row["processed_at"] = processedAt
		return row
	})...)
}

func (f *fakeSession) resolve(id string) {
	f.calls[id].resolved = true
	t := f.threads[f.calls[id].call.thread]
	t.batch = filter(t.batch, func(other string) bool { return other != id })
	f.pending = filter(f.pending, func(row event) bool { return target(row) != id })
}

func (f *fakeSession) resolveBatch(thread string) {
	batch := f.threads[thread].batch
	confirmations := filter(f.pending, func(row event) bool {
		return slices.Contains(batch, target(row)) && row["type"] == confirmationType
	})
	for _, id := range batch {
		results := filter(f.pending, func(row event) bool { return target(row) == id && row["type"] != confirmationType })
		if len(results) > 0 {
			f.moveToLog(results[0])
			f.resolve(id)
		} else if f.asyncTools == "enabled" {
			f.writeResult(id, "user.custom_tool_result")
		} else {
			f.writeResult(id, "agent.tool_result")
		}
	}
	f.moveToLog(confirmations...)
}

// The log shows the result that closes a subagent's call only with async tools.
func (f *fakeSession) writeResult(callID, customResultType string) {
	state, thread := f.calls[callID], f.calls[callID].call.thread
	if customResultType == "" && state.shownPermission != "" {
		customResultType = "user.custom_tool_result"
	}
	f.resolve(callID)
	if thread != primary && !(f.isAsync(thread) && f.logged(callID)) {
		return
	}
	eventType, key := "agent.tool_result", "tool_use_id"
	if state.call.custom && customResultType == "user.custom_tool_result" {
		eventType, key = "user.custom_tool_result", "custom_tool_use_id"
	} else if state.call.isMCP() {
		eventType, key = "agent.mcp_tool_result", "mcp_tool_use_id"
	}
	ev := f.event(eventType, event{key: callID})
	if thread != primary {
		ev["session_thread_id"] = thread
	}
	state.results = append(state.results, id(ev))
	f.append(ev)
}

type statusOptions struct {
	otherIDs           []string
	hidden, threadOnly bool
}

func (f *fakeSession) setStatus(thread, status string, opts statusOptions) {
	t := f.threads[thread]
	t.status = status
	var events, session []event
	if thread == grader && status == "turn_ended" {
		events = append(events, f.event("span.outcome_evaluation_end", nil))
	}
	if !opts.hidden && thread != grader && (status != "rescheduled" || thread == primary) {
		reasons := map[string]string{"requires_action": status, "retries_exhausted": status, "turn_ended": t.stopReason}
		ev := f.statusEvent("session.thread_status_", reasons[status], status, append(f.blockedOn(thread), opts.otherIDs...))
		ev["session_thread_id"], ev["agent_name"] = thread, "agent"
		events = append(events, ev)
	}
	if !opts.threadOnly {
		session = f.sessionEvents(thread, opts.otherIDs...)
	}
	if status == "running" {
		f.append(append(session, events...)...)
	} else {
		f.append(append(events, session...)...)
	}
}

// sessionEvents follows the statuses of all threads, or only the primary thread's if that failed.
func (f *fakeSession) sessionEvents(thread string, otherIDs ...string) []event {
	var blockedOn []string
	for _, name := range []string{primary, child, grader} {
		if f.threads[name].status == "requires_action" {
			blockedOn = append(blockedOn, f.blockedOn(name)...)
		}
	}
	stopReason, status, ids := f.threads[primary].stopReason, "idle", []string(nil)
	switch {
	case f.threads[primary].status == "retries_exhausted":
		stopReason = "retries_exhausted"
	case f.status() != "idle" && f.threads[primary].status == "rescheduled":
		stopReason, status = "", "rescheduled"
	case f.status() != "idle":
		stopReason, status = "", "running"
	case len(blockedOn) > 0:
		stopReason, ids = "requires_action", append(blockedOn, otherIDs...)
	}
	session := fmt.Sprint(stopReason, status, ids)
	if session == f.sessionStatus || stopReason == "" && thread != primary {
		return nil
	}
	f.sessionStatus = session
	if stopReason == "" {
		return []event{f.statusEvent("session.status_", stopReason, status, ids)}
	}
	return []event{f.event("session.usage", nil), f.statusEvent("session.status_", stopReason, status, ids)}
}

func (f *fakeSession) statusEvent(prefix, stopReason, status string, ids []string) event {
	if stopReason == "" {
		return f.event(prefix+status, nil)
	}
	reason := event{"type": stopReason}
	if stopReason == "requires_action" {
		// The API does not promise that the ids are in the order of the calls.
		ids = slices.Clone(ids)
		slices.Reverse(ids)
		reason["event_ids"] = ids
	}
	return f.event(prefix+"idle", event{"stop_reason": reason})
}

func (f *fakeSession) append(events ...event) {
	if len(events) == 0 {
		return
	}
	f.log = append(f.log, events...)
	for _, ev := range events {
		f.recordWaits(ev)
	}
	switch {
	case f.toLose > 0:
		f.toLose--
	case f.reordering && f.delayed == nil:
		f.delayed = events
	default:
		f.appends = append(f.appends, events)
		swapped := f.reordering && !hasResultOf(events, f.delayed)
		delivered := slices.Concat(f.delayed, events)
		if swapped {
			delivered = slices.Concat(events, f.delayed)
		}
		for _, stream := range f.streams {
			stream.inOrder = stream.inOrder && !swapped
			stream.push(items(delivered)...)
		}
		f.reordering, f.delayed = false, nil
	}
}

func hasResultOf(events, calls []event) bool {
	return slices.ContainsFunc(events, func(ev event) bool {
		return strings.HasSuffix(ev["type"].(string), "tool_result") && slices.Contains(mapSlice(calls, id), target(ev))
	})
}

func (f *fakeSession) recordWaits(ev event) {
	listed, _ := stopReasonOf(ev)["event_ids"].([]string)
	stopReason, _ := stopReasonOf(ev)["type"].(string)
	endsTurn := ev["type"] == "session.status_idle" && !oneOf(stopReason, "requires_action", "retries_exhausted")
	stopsThread := oneOf(ev["type"].(string), "session.thread_status_idle", "session.thread_status_terminated")
	for callID, state := range f.calls {
		if slices.Contains(listed, callID) {
			state.listedBy = append(state.listedBy, id(ev))
		} else if endsTurn || stopsThread && ev["session_thread_id"] == state.call.thread && state.call.thread != primary {
			state.waitEndedBy = append(state.waitEndedBy, id(ev))
		}
	}
}

func (f *fakeSession) end(state string, published bool, eventTypes ...string) {
	f.state = state
	if !published {
		return
	}
	events := mapSlice(eventTypes, func(eventType string) event { return f.event(eventType, nil) })
	for _, stream := range f.streams {
		stream.push(append(items(events), "eof")...)
	}
}

func id(ev event) string { return ev["id"].(string) }

func items(events []event) []any { return mapSlice(events, func(ev event) any { return ev }) }

func types(events []event) []string {
	return mapSlice(events, func(ev event) string { return ev["type"].(string) })
}

func stopReasonOf(ev event) event {
	reason, _ := ev["stop_reason"].(event)
	return reason
}

func target(ev event) string {
	toolUseID, _ := ev["tool_use_id"].(string)
	customToolUseID, _ := ev["custom_tool_use_id"].(string)
	mcpToolUseID, _ := ev["mcp_tool_use_id"].(string)
	return cmp.Or(toolUseID, customToolUseID, mcpToolUseID)
}

func isFatal(status int) bool {
	return 400 <= status && status < 500 && !slices.Contains([]int{408, 409, 429}, status)
}

func toJSON(v any) string {
	data, _ := json.Marshal(v)
	return string(data)
}

func sentEvents(body []byte) []event {
	var sent struct{ Events []event }
	_ = json.Unmarshal(body, &sent)
	return sent.Events
}

type blocks = []anthropic.BetaToolResultBlockParamContentUnion

type funcTool struct {
	name string
	fn   func(ctx context.Context, input json.RawMessage) (blocks, error)
}

func (t funcTool) Name() string        { return t.name }
func (t funcTool) Description() string { return "Runs " + t.name }
func (t funcTool) InputSchema() anthropic.BetaToolInputSchemaParam {
	return anthropic.BetaToolInputSchemaParam{}
}
func (t funcTool) Execute(ctx context.Context, input json.RawMessage) (blocks, error) {
	return t.fn(ctx, input)
}

func textBlocks(text string) blocks {
	return blocks{{OfText: &anthropic.BetaTextBlockParam{Text: text}}}
}

func imageBlocks(data string) blocks {
	source := anthropic.BetaBase64ImageSourceParam{Data: data, MediaType: "image/png"}
	return blocks{{OfImage: &anthropic.BetaImageBlockParam{Source: anthropic.BetaImageBlockParamSourceUnion{OfBase64: &source}}}}
}

var ownedTools = []string{"bash", "lookup", "read", "write", "edit"}

func defaultTools(f *fakeSession, stopWhenCancelled bool) []anthropic.BetaTool {
	execute := func(ctx context.Context, raw json.RawMessage) (blocks, error) {
		var input struct {
			ID, Output string
			Seconds    float64
		}
		_ = json.Unmarshal(raw, &input)
		f.mu.Lock()
		f.observer.toolStarted(f, input.ID)
		f.trace.starts = append(f.trace.starts, timed[string]{f.now(), input.ID})
		f.mu.Unlock()

		if err := f.work(ctx, input.ID, input.Seconds+toolOverhead, stopWhenCancelled); err != nil {
			return nil, err
		}

		switch input.Output {
		case "fail":
			return nil, errors.New("failed")
		case "empty_image":
			return imageBlocks(""), nil
		case "huge":
			return textBlocks(strings.Repeat("x", maxBody)), nil
		}
		return textBlocks("ran " + input.ID), nil
	}
	return mapSlice(ownedTools, func(name string) anthropic.BetaTool { return funcTool{name, execute} })
}

func (f *fakeSession) work(ctx context.Context, id string, s float64, stopWhenCancelled bool) error {
	finished := time.After(seconds(s))
	select {
	case <-finished:
		return nil
	case <-ctx.Done():
	}
	if ctx.Err() == context.DeadlineExceeded {
		return ctx.Err()
	}

	f.mu.Lock()
	f.observer.toolCancelled(f, id)
	f.trace.cancels = append(f.trace.cancels, timed[string]{f.now(), id})
	f.mu.Unlock()
	if stopWhenCancelled {
		return ctx.Err()
	}
	deadline, _ := ctx.Deadline()
	select {
	case <-finished:
		return nil
	case <-time.After(time.Until(deadline)):
		return ctx.Err()
	}
}

type observer interface {
	toolStarted(f *fakeSession, id string)
	toolCancelled(f *fakeSession, id string)
	yielded(f *fakeSession, call anthropic.DispatchedToolCall)
	streamClosed(f *fakeSession, stream *connection)
	beforeStep(f *fakeSession)
	finished(f *fakeSession)
}

type noObserver struct{}

func (noObserver) toolStarted(*fakeSession, string)                   {}
func (noObserver) toolCancelled(*fakeSession, string)                 {}
func (noObserver) yielded(*fakeSession, anthropic.DispatchedToolCall) {}
func (noObserver) streamClosed(*fakeSession, *connection)             {}
func (noObserver) beforeStep(*fakeSession)                            {}
func (noObserver) finished(*fakeSession)                              {}

type callIterator interface {
	Next() bool
	Current() anthropic.DispatchedToolCall
	Err() error
	Close() error
}

type runOptions struct {
	fakeOptions
	// Tools are defaultTools if nil, and DrainTimeout is an hour if zero, so that Close waits for the running calls.
	runner anthropic.SessionToolRunnerOptions
	client []option.RequestOption
	// until is when the consumer is cancelled. Zero means 1000.
	until             float64
	stopWhenCancelled bool
	// afterCall stops the iteration on false.
	afterCall    func(ctx context.Context) bool
	skipDisabled bool
	observer     observer
	newRunner    func(context.Context, anthropic.Client, anthropic.SessionToolRunnerOptions) callIterator
}

func maxIdle(s float64) *time.Duration {
	d := seconds(s)
	return &d
}

func runSession(t *testing.T, steps schedule, opts runOptions) (trace *sessionTrace) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		trace = runOnCurrentClock(t, steps, opts)
		// A tool can outlive a Close that stopped waiting for it.
		time.Sleep(time.Hour)
	})
	return trace
}

func runOnCurrentClock(t require.TestingT, steps schedule, opts runOptions) *sessionTrace {
	f := newFakeSession(opts.fakeOptions)
	f.observer = cmp.Or[observer](opts.observer, noObserver{})
	ctx, cancel := context.WithCancel(context.Background())
	f.cancel, f.until = cancel, cmp.Or(opts.until, 1000)
	ordered := steps.at(f.until).cancelConsumer().steps
	slices.SortStableFunc(ordered, func(a, b step) int { return cmp.Compare(a.at, b.at) })
	live := slices.IndexFunc(ordered, func(s step) bool { return s.at > 0 })
	for _, s := range ordered[:live] {
		require.True(t, f.applyStep(s) || opts.skipDisabled, "disabled step %v", s)
	}

	exited := make(chan struct{})
	go func() {
		defer close(exited)
		f.consume(ctx, opts)
	}()
	func() {
		// A failed check or draw must not leave the runner's goroutines behind.
		defer func() { cancel(); <-exited }()
		for _, s := range ordered[live:] {
			select {
			case <-exited:
				return
			case <-time.After(time.Until(f.start.Add(seconds(s.at)))):
				require.True(t, f.applyLiveStep(s) || opts.skipDisabled, "disabled step %v", s)
			}
		}
	}()

	f.mu.Lock()
	defer f.mu.Unlock()
	require.Empty(t, f.misuse)
	require.Empty(t, f.streams, "the runner left an event stream open")
	return &f.trace
}

func (f *fakeSession) applyLiveStep(s step) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.observer.beforeStep(f)
	return f.applyStep(s)
}

func (f *fakeSession) applyStep(s step) bool {
	candidates := slices.Values([]step{s})
	if s.candidates != nil {
		candidates = s.candidates(f)
	}
	for candidate := range candidates {
		if candidate.apply(f) {
			candidate.at = s.at
			f.trace.steps = append(f.trace.steps, candidate)
			return true
		}
	}
	return false
}

func (f *fakeSession) client(opts ...option.RequestOption) anthropic.Client {
	return anthropic.NewClient(append([]option.RequestOption{
		option.WithBaseURL("http://api.test"),
		option.WithAPIKey("api_key"),
		option.WithHTTPClient(&http.Client{Transport: f}),
		option.WithStreamIdleTimeout(0), // the fake sends no keepalives
		option.WithMaxRetries(0),
	}, opts...)...)
}

func newToolRunner(ctx context.Context, client anthropic.Client, opts anthropic.SessionToolRunnerOptions) callIterator {
	return client.Beta.Sessions.Events.NewToolRunner(ctx, "sesn_1", opts)
}

func (f *fakeSession) consume(ctx context.Context, opts runOptions) {
	if opts.runner.Tools == nil {
		opts.runner.Tools = defaultTools(f, opts.stopWhenCancelled)
	}
	opts.runner.Logger = cmp.Or(opts.runner.Logger, slog.New(slog.DiscardHandler))
	opts.runner.DrainTimeout = cmp.Or(opts.runner.DrainTimeout, time.Hour)
	if opts.newRunner == nil {
		opts.newRunner = newToolRunner
	}
	runner := opts.newRunner(ctx, f.client(opts.client...), opts.runner)

	for runner.Next() {
		f.mu.Lock()
		f.observer.yielded(f, runner.Current())
		f.trace.yields = append(f.trace.yields, timed[anthropic.DispatchedToolCall]{f.now(), runner.Current()})
		f.mu.Unlock()
		if opts.afterCall != nil && !opts.afterCall(ctx) {
			break
		}
	}
	f.mu.Lock()
	if ctx.Err() == nil {
		f.trace.ended = f.now()
	}
	f.mu.Unlock()
	_ = runner.Close()

	f.mu.Lock()
	defer f.mu.Unlock()
	f.trace.exited, f.trace.err = f.now(), runner.Err()
	f.observer.finished(f)
}

var (
	idleEvents    = []string{"session.thread_status_idle", "session.usage", "session.status_idle"}
	runningEvents = []string{"session.status_running", "session.thread_status_running"}
)

func applied(t *testing.T, f *fakeSession, steps schedule) *fakeSession {
	t.Helper()
	for _, s := range steps.steps {
		require.True(t, f.applyStep(s), "disabled step %v", s)
	}
	return f
}

func request(t *testing.T, f *fakeSession, method, path string, body any) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, "http://api.test/v1/sessions/sesn_1"+path, strings.NewReader(toJSON(body)))
	require.NoError(t, err)
	res, err := f.RoundTrip(req)
	require.NoError(t, err)
	return res
}

func streaming(t *testing.T, opts fakeOptions) (*fakeSession, io.Reader) {
	f := newFakeSession(opts)
	return f, request(t, f, "GET", "/events/stream", nil).Body
}

func TestFakeSession_ActionAppendsItsEventsToTheLog(t *testing.T) {
	type test struct {
		before, step schedule
		appended     []string
	}
	each(t, map[string]test{
		"turn":                   {at(0), at(0).startTurn(primary), append(slices.Clip(runningEvents), "user.message")},
		"subagent":               {at(0).running(primary), at(0).startTurn(child), []string{"session.thread_created", runningEvents[1]}},
		"grader":                 {at(0).running(primary), at(0).startTurn(grader), []string{}},
		"call":                   {at(0).running(primary), at(0).emitCalls(callA), []string{"agent.tool_use"}},
		"custom call":            {at(0).running(primary), at(0).emitCalls(customA), []string{"agent.custom_tool_use"}},
		"subagent's server call": {at(0).running(child), at(0).emitCalls(fakeCall{id: "a", thread: child, byServer: true}), []string{}},
		"end of turn":            {at(0).running(primary), at(0).endTurn(primary), idleEvents},
		"pending result":         {at(0).requiringAction(callA), at(0).sendResult("a"), []string{}},
		"processed result":       {at(0).requiringAction(callA).sendResult("a"), at(0).processInput(primary), append([]string{"user.tool_result"}, runningEvents...)},
		"no result":              {at(0).requiringAction(callA), at(0).continueWithoutResults(primary), runningEvents},
		"interrupt":              {at(0).requiringAction(callA), at(0).interrupt(), append([]string{"agent.tool_result", "user.interrupt"}, idleEvents...)},
		"subagent interrupt":     {at(0).requiringAction(childA), at(0).interruptThread(child), []string{"session.thread_status_idle"}},
		"subagent terminated":    {at(0).requiringAction(childA), at(0).terminateThread(), []string{"session.thread_status_terminated"}},
		"subagent failed":        {at(0).requiringAction(childA), at(0).terminateThreadShown(false), []string{}},
		"subagent resumed":       {at(0).running(child).terminateThread(), at(0).resumeTerminatedThread(), []string{"session.thread_status_running"}},
		"archive":                {at(0).requiringAction(callA), at(0).archive(true), []string{}},
		"terminate":              {at(0).requiringAction(callA), at(0).terminate(), []string{"session.thread_status_terminated", "session.status_terminated"}},
	}, func(t *testing.T, c test) {
		f := applied(t, newFakeSession(fakeOptions{}), c.before)
		length := len(f.log)

		applied(t, f, c.step)

		require.Equal(t, c.appended, types(f.log[length:]))
	})
}

func TestFakeSession_SessionIdleListsTheCallsThatNeedAClient(t *testing.T) {
	type test struct {
		steps      schedule
		stopReason string
	}
	each(t, map[string]test{
		"needed":            {at(0).requiringAction(callA, customB), `{"type":"requires_action","event_ids":["b","a"]}`},
		"denied":            {at(0).requiringAction(callA, fakeCall{id: "b", permission: "deny"}), `{"type":"requires_action","event_ids":["a"]}`},
		"run by the server": {at(0).requiringAction(callA, fakeCall{id: "b", byServer: true}), `{"type":"requires_action","event_ids":["a"]}`},
		"retries exhausted": {at(0).requiringAction(callA).exhaustRetries(primary), `{"type":"retries_exhausted"}`},
		"refusal":           {at(0).running(primary).endTurnWith(primary, "refusal"), `{"type":"refusal"}`},
		"early end of turn": {at(0).requiringAction(childA).endTurn(primary).emitEarlyEndTurn(), `{"type":"end_turn"}`},
	}, func(t *testing.T, c test) {
		f := applied(t, newFakeSession(fakeOptions{}), c.steps)

		require.JSONEq(t, c.stopReason, toJSON(f.log[len(f.log)-1]["stop_reason"]))
	})
}

func TestFakeSession_InterruptListsTheResolvedCallOfASubagentBeforeTheTurnEnds(t *testing.T) {
	f := applied(t, newFakeSession(fakeOptions{}), at(0).requiringAction(childA))

	applied(t, f, at(0).interrupt())

	stale, final := f.log[len(f.log)-3], f.log[len(f.log)-1]
	require.JSONEq(t, `{"type":"requires_action","event_ids":["a"]}`, toJSON(stale["stop_reason"]))
	require.JSONEq(t, `{"type":"end_turn"}`, toJSON(final["stop_reason"]))
}

func TestFakeSession_CustomCallShowsItsPermissionUnlessItIsHidden(t *testing.T) {
	type test struct {
		custom, hidden bool
		shown          any
	}
	eachOf(t, []test{{false, true, "allow"}, {true, true, nil}, {true, false, "allow"}}, func(t *testing.T, c test) {
		f := applied(t, newFakeSession(fakeOptions{hidesCustomPermissions: c.hidden}), at(0).running(primary))

		applied(t, f, at(0).emitCalls(fakeCall{id: "a", custom: c.custom}))

		require.Equal(t, c.shown, f.log[len(f.log)-1]["evaluated_permission"])
	})
}

func TestFakeSession_ResultThatClosesASubagentsCallIsShownOnlyWithAsyncTools(t *testing.T) {
	type test struct {
		asyncTools string
		steps      schedule
		threads    []any
	}
	serversChildA := serversA.in(child)
	each(t, map[string]test{
		"interrupted":                     {"enabled", at(0).running(child).emitCalls(childA).interruptThread(child), []any{child}},
		"interrupted, run by the server":  {"enabled", at(0).running(child).emitCalls(serversChildA).interruptThread(child), []any{}},
		"interrupted without async tools": {"", at(0).running(child).emitCalls(childA).interruptThread(child), []any{}},
		"allowed, run by the server": {
			"enabled", at(0).requiringAction(serversChildA.with("ask")).confirm("a", "allow").processInput(child).writeServerResult(child), []any{},
		},
	}, func(t *testing.T, c test) {
		f := applied(t, newFakeSession(fakeOptions{asyncTools: c.asyncTools}), c.steps)

		results := filter(f.log, func(ev event) bool { return ev["type"] == "agent.tool_result" && ev["tool_use_id"] == "a" })
		require.Equal(t, c.threads, mapSlice(results, func(ev event) any { return ev["session_thread_id"] }))
	})
}

func TestFakeSession_ActionThatTheAPICannotTakeIsDisabled(t *testing.T) {
	type test struct{ before, step schedule }
	each(t, map[string]test{
		"subagent with no turn":             {at(0), at(0).startTurn(child)},
		"call with no turn":                 {at(0), at(0).emitCalls(callA)},
		"idle on no call":                   {at(0).running(primary), at(0).requireAction(primary)},
		"process no input":                  {at(0).requiringAction(callA), at(0).processInput(primary)},
		"end with an unresolved call":       {at(0).requiringAction(callA), at(0).endTurn(primary)},
		"confirm an allowed call":           {at(0).requiringAction(callA), at(0).confirm("a", "allow")},
		"result of an unconfirmed call":     {at(0).requiringAction(askA), at(0).sendResult("a")},
		"primary thread acts while grading": {at(0).running(grader), at(0).endTurn(primary)},
		"resume a running subagent":         {at(0).running(child), at(0).resumeTerminatedThread()},
		"archive while running":             {at(0).running(primary), at(0).archive(true)},
		"turn after archive":                {at(0).archive(true), at(0).startTurn(primary)},
	}, func(t *testing.T, c test) {
		f := applied(t, newFakeSession(fakeOptions{}), c.before)

		require.False(t, f.applyStep(c.step.steps[0]))
	})
}

func TestFakeSession_ActionIsEnabledOnlyWithOrOnlyWithoutAsyncTools(t *testing.T) {
	type test struct {
		before, step schedule
		needs        string
	}
	each(t, map[string]test{
		"call while another is open":        {at(0).running(primary).emitCalls(callA), at(0).emitCalls(callB), "enabled"},
		"resume with only calls of clients": {at(0).requiringAction(callA), at(0).resume(primary), "enabled"},
		"close a call":                      {at(0).running(primary).emitCalls(callA), at(0).closeCall("a", "user.custom_tool_result"), "enabled"},
		"result after an unconfirmed call":  {at(0).requiringAction(askA, callB).sendResult("b"), at(0).processInput(primary), "enabled"},
		"idle while the server runs a call": {at(0).running(primary).emitCalls(serversA, callB), at(0).requireAction(primary), ""},
		"call left without a result":        {at(0).requiringAction(callA), at(0).continueWithoutResults(primary), ""},
	}, func(t *testing.T, c test) {
		eachOf(t, []string{"enabled", ""}, func(t *testing.T, asyncTools string) {
			f := applied(t, newFakeSession(fakeOptions{asyncTools: asyncTools}), c.before)

			require.Equal(t, asyncTools == c.needs, f.applyStep(c.step.steps[0]))
		})
	})
}

func TestFakeSession_SelfHostedThreadNeitherIdlesOnAnAllowedCallNorWritesAServerResultBeforeItsResult(t *testing.T) {
	each(t, map[string]schedule{"idle": at(0).requireAction(primary), "server result": at(0).writeServerResult(primary)}, func(t *testing.T, step schedule) {
		eachOf(t, []bool{false, true}, func(t *testing.T, selfHosted bool) {
			f := applied(t, newFakeSession(fakeOptions{selfHosted: selfHosted}), at(0).running(primary).emitCalls(serversA, callB))

			require.Equal(t, !selfHosted, f.applyStep(step.steps[0]))
		})
	})
}

func TestFakeSession_SessionIsRetrievedWithTheStatusOfItsThreads(t *testing.T) {
	eachEntry(t, map[string]schedule{
		"idle":          at(0).requiringAction(callA),
		"running":       at(0).running(child).exhaustRetries(primary),
		"rescheduling":  at(0).running(primary).reschedule(primary),
		"terminated":    at(0).archive(false),
		"of_the_future": at(0).setRetrievedStatus("of_the_future"),
	}, func(t *testing.T, status string, steps schedule) {
		f, _ := streaming(t, fakeOptions{})
		applied(t, f, steps)

		body, _ := io.ReadAll(request(t, f, "GET", "", nil).Body)

		require.JSONEq(t, toJSON(event{"id": "sesn_1", "type": "session", "status": status}), string(body))
	})
}

func TestFakeSession_HistoryIsPagedAndCanEndWithThePendingInput(t *testing.T) {
	type test struct {
		page         string
		hidesPending bool
		listed       []string
		nextPage     any
	}
	each(t, map[string]test{
		"first page":                      {"0", false, runningEvents, "2"},
		"last page":                       {"2", false, []string{"user.message", "user.message"}, nil},
		"last page without pending input": {"2", true, []string{"user.message"}, nil},
	}, func(t *testing.T, c test) {
		f, _ := streaming(t, fakeOptions{hidesPending: c.hidesPending})
		applied(t, f, at(0).startTurn(primary).sendMessage())

		res := request(t, f, "GET", "/events?limit=2&page="+c.page, nil)

		var page struct {
			Data     []event
			NextPage any `json:"next_page"`
		}
		require.NoError(t, json.NewDecoder(res.Body).Decode(&page))
		require.Equal(t, c.listed, types(page.Data))
		require.Equal(t, c.nextPage, page.NextPage)
	})
}

func TestFakeSession_HistoryAndPendingInputAreFilteredByType(t *testing.T) {
	f, _ := streaming(t, fakeOptions{})
	applied(t, f, at(0).requiringAction(askA).sendMessage().confirm("a", "allow"))

	res := request(t, f, "GET", "/events?types[]=agent.tool_use&types[]=user.tool_confirmation", nil)

	var page struct{ Data []event }
	require.NoError(t, json.NewDecoder(res.Body).Decode(&page))
	require.Equal(t, []string{"agent.tool_use", "user.tool_confirmation"}, types(page.Data))
}

func TestFakeSession_ResultIsKeptOnlyForACallThatIsWaitedOnAndAllowed(t *testing.T) {
	type test struct {
		steps   schedule
		fields  event
		status  int
		pending []string
	}
	waiting, kept, none := at(0).requiringAction(callA), []string{"user.tool_result"}, []string{}
	each(t, map[string]test{
		"waited on":             {waiting, nil, 200, kept},
		"resolved":              {waiting.interrupt(), nil, 200, none},
		"unconfirmed":           {at(0).requiringAction(askA), nil, 400, none},
		"unknown id":            {waiting, event{"tool_use_id": "b"}, 400, none},
		"wrong type":            {at(0).requiringAction(customA), nil, 400, none},
		"terminated thread":     {at(0).requiringAction(childA).terminateThread(), nil, 400, none},
		"empty text":            {waiting, event{"content": textBlocks("")}, 400, none},
		"empty image":           {waiting, event{"content": imageBlocks("")}, 400, none},
		"too large":             {waiting, event{"content": textBlocks(strings.Repeat("x", maxBody))}, 413, none},
		"archived":              {waiting.archive(false), nil, 400, none},
		"deleted":               {waiting.delete(false), nil, 404, none},
		"fault":                 {waiting.fail("send", 503, 1), nil, 503, none},
		"committed fault":       {waiting.failCommitted("send", 503, 1, true), nil, 503, kept},
		"fault of another kind": {waiting.fail("list", 503, 1), nil, 200, kept},
	}, func(t *testing.T, c test) {
		f, _ := streaming(t, fakeOptions{})
		applied(t, f, c.steps)
		result := maps.Clone(resultOfA)
		maps.Copy(result, c.fields)

		res := request(t, f, "POST", "/events", event{"events": []event{result}})

		require.Equal(t, c.status, res.StatusCode)
		require.Equal(t, c.pending, types(f.pending))
	})
}

func TestFakeSession_StreamDeliversTheAppendsThatItsFaultsLetThrough(t *testing.T) {
	type test struct {
		steps    schedule
		received []string
	}
	xAndY := at(0).emitOtherEvent("x").emitOtherEvent("y")
	each(t, map[string]test{
		"in order":                   {xAndY, []string{"x", "y"}},
		"lost":                       {at(0).lose(1).and(xAndY), []string{"y"}},
		"duplicated":                 {xAndY.duplicate(1), []string{"x", "y", "y"}},
		"lost and so not duplicated": {at(0).lose(1).emitOtherEvent("x").duplicate(1), []string{}},
		"reordered":                  {at(0).reorder().and(xAndY), []string{"y", "x"}},
		"result not before its call": {
			at(0).running(primary).reorder().emitCalls(denyA).writeServerResult(primary),
			append(slices.Clip(runningEvents), "user.message", "agent.tool_use", "agent.tool_result"),
		},
		"error frame":     {at(0).emitOtherEvent("x").closeStream("error"), []string{"x", "error"}},
		"archived":        {at(0).archive(true), []string{"session.status_terminated"}},
		"archived unseen": {at(0).archive(false), []string{}},
		"deleted":         {at(0).delete(true), []string{"session.deleted"}},
	}, func(t *testing.T, c test) {
		f, stream := streaming(t, fakeOptions{})
		applied(t, f, c.steps.closeStream("eof"))

		body, _ := io.ReadAll(stream)

		names := filter(strings.Split(string(body), "\n"), func(line string) bool { return strings.HasPrefix(line, "event: ") })
		require.Equal(t, c.received, mapSlice(names, func(line string) string { return strings.TrimPrefix(line, "event: ") }))
	})
}

func TestFakeSession_QueuedEventsCanBeDeliveredInOneChunk(t *testing.T) {
	eachEntry(t, map[int]schedule{1: at(0), 2: at(0).deliverInOneChunk()}, func(t *testing.T, want int, before schedule) {
		f, stream := streaming(t, fakeOptions{})
		applied(t, f, before.emitOtherEvent("x").emitOtherEvent("y"))
		chunk := make([]byte, 4096)
		_, _ = stream.Read(chunk)

		n, _ := stream.Read(chunk)

		require.Equal(t, want, bytes.Count(chunk[:n], []byte("event: ")))
	})
}

func TestFakeSession_ClientErrorsAreFatalUnlessTheyCanPass(t *testing.T) {
	statuses := []int{400, 404, 408, 409, 429, 500, 200, reset}

	require.Equal(t, []int{400, 404}, filter(statuses, isFatal))
}

func TestFakeSession_TargetIsTheCallThatAnInputIsAbout(t *testing.T) {
	inputs := []event{{"tool_use_id": "a"}, {"custom_tool_use_id": "b"}, {"type": "user.message"}}

	require.Equal(t, []string{"a", "b", ""}, mapSlice(inputs, target))
}

type panickingT struct{}

func (panickingT) Errorf(string, ...any) {}
func (panickingT) FailNow()              { panic("failed") }

func TestFakeSession_DisabledStepFailsTheRunUnlessItMayBeSkipped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		require.Panics(t, func() { runOnCurrentClock(panickingT{}, at(0).endTurn(primary), runOptions{}) })
		require.NotPanics(t, func() { runOnCurrentClock(panickingT{}, at(0).endTurn(primary), runOptions{skipDisabled: true}) })
	})
}

func TestFakeSession_StepsAreAppliedInOrderOfTimeUntilTheConsumerIsCancelled(t *testing.T) {
	trace := runSession(t, at(2).endTurn(primary).at(1).startTurn(primary).at(9).startTurn(primary), runOptions{until: 5})

	require.Equal(t, fmt.Sprint(at(1).startTurn(primary).at(2).endTurn(primary).at(5).cancelConsumer().steps), fmt.Sprint(trace.steps))
	require.Equal(t, []float64{5, never}, []float64{trace.cancelled, trace.ended})
}

func TestFakeSession_StepsAfterAWaitAreAppliedOnceItsConditionHolds(t *testing.T) {
	steps := at(0).requiringAction(fakeCall{id: "a", seconds: 3}).at(1).waitUntil(posted("a")).terminate()

	trace := runSession(t, steps, runOptions{stopWhenCancelled: true})

	require.Equal(t, []string{"ran a"}, trace.textsSent("a"))
}

func TestFakeSession_FirstCandidateThatTheAPICanTakeIsApplied(t *testing.T) {
	f := newFakeSession(fakeOptions{})
	candidates := func(*fakeSession) iter.Seq[step] {
		return slices.Values(at(0).endTurn(primary).startTurn(primary).sendMessage().steps)
	}

	f.applyStep(step{at: 1, candidates: candidates})

	require.Equal(t, fmt.Sprint(at(1).startTurn(primary).steps), fmt.Sprint(f.trace.steps))
}
