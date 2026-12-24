package anthropic_test

import (
	"archive/zip"
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/iotest"
	"testing/synctest"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/lib/environments"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/stretchr/testify/require"
)

const (
	// A work item has the ID of its session.
	environmentID, environmentKey, sessionID = "env_1", "env_key", "sesn_1"

	tokenLife         = 3600.0
	redeliverySeconds = 5.0
	maxDeliveries     = 3
	inputInterval     = 60.0
	unclaimedLimit    = 600.0
	transportTimeout  = 600.0

	// hang is the status of a request that gets no response until it times out.
	hang = -2
	// cutOff is the status of a fault whose response has a body that cannot be read.
	cutOff = -4
	// html is the status of a request that gets a 200 with the page of a proxy.
	html = -5
	// halfJSON is the status of a request that gets a 200 with the start of a JSON body.
	halfJSON = -6
	// abandoned is the status of a request whose client stopped waiting for it.
	abandoned = -3
)

// variant has the responses that the API reference does not specify, so that a client has to handle each.
type variant struct {
	ttl              int     // zero means 300
	emptyPollSeconds float64 // zero means 0.1
	issuesNoTokens   bool
	hidesLeaseState  bool
	// acceptsEarlierHeartbeat lets a heartbeat expect the time of any heartbeat since the ack.
	acceptsEarlierHeartbeat bool
	// rejectsEarlierTokens gives the token of an earlier delivery 412 for a heartbeat, and its stop does nothing.
	rejectsEarlierTokens bool
	// pollClaims makes a poll start the lease, and the heartbeats of its token are not compared. Needs rejectsEarlierTokens.
	pollClaims             bool
	stopsBeforeTokenExpiry bool
	// requeuesUnfinished queues an item again, up to a limit, that becomes stopped while its session is running or waits for a result.
	requeuesUnfinished bool
}

type workItem struct {
	id, state              string
	data                   event
	delivery               int
	inQueue, claimedByPoll bool
	polls                  []float64
	ackedAt, lastHeartbeat float64
	// holder is the client whose claim, ack or heartbeat took effect last in this delivery. No response shows it.
	holder string
}

func (i *workItem) leaseStart() float64 {
	if i.lastHeartbeat == never && i.claimedByPoll {
		return i.ackedAt
	}
	return i.lastHeartbeat
}

type workToken struct {
	delivery  int
	expiresAt float64
}

type workRequest struct {
	at           float64
	client, kind string
	http         *http.Request
	content      string
	// status is what the client got, and respondedAt is when it got that or stopped waiting.
	status      int
	respondedAt float64
	body        event
	delivery    int
	stream      *connection
}

func (r *workRequest) credential() string {
	return strings.TrimPrefix(r.http.Header.Get("Authorization"), "Bearer ")
}

func (r *workRequest) expected() string { return r.http.URL.Query().Get("expected_last_heartbeat") }

// workTrace has times in seconds since the clients started.
type workTrace struct {
	api                 *fakeWorkAPI
	requests            []*workRequest
	starts              []timed[startedCall]
	items               []anthropic.BetaSelfHostedWork
	logs                bytes.Buffer
	cancelledAt, exited map[string]float64
	errors              map[string]error
}

type startedCall struct{ worker, id string }

func (t *workTrace) started() []startedCall { return values(t.starts) }

func (t *workTrace) yielded() []string {
	return mapSlice(t.items, func(item anthropic.BetaSelfHostedWork) string { return item.ID })
}

func (t *workTrace) of(kinds ...string) workRequests {
	return filter(t.requests, func(r *workRequest) bool { return len(kinds) == 0 || oneOf(r.kind, kinds...) })
}

type workRequests []*workRequest

func (rs workRequests) by(client string) workRequests {
	return filter(rs, func(r *workRequest) bool { return r.client == client })
}

func (rs workRequests) kinds() []string {
	return mapSlice(rs, func(r *workRequest) string { return r.kind })
}

func (rs workRequests) times() []float64 {
	return mapSlice(rs, func(r *workRequest) float64 { return r.at })
}

func (rs workRequests) statuses() []int {
	return mapSlice(rs, func(r *workRequest) int { return r.status })
}

func (rs workRequests) credentials() []string {
	return distinct(mapSlice(rs, (*workRequest).credential))
}

func (rs workRequests) headers(name string) []string {
	return distinct(mapSlice(rs, func(r *workRequest) string { return r.http.Header.Get(name) }))
}

func (t *workTrace) results() []event {
	return mapSlice(t.of("send"), func(r *workRequest) event { return sentEvents([]byte(r.content))[0] })
}

func (t *workTrace) textsSent() [][]string {
	return mapSlice(t.results(), func(result event) []string {
		return mapSlice(result["content"].([]any), func(block any) string { return block.(event)["text"].(string) })
	})
}

func (t *workTrace) errorsSent() []bool {
	return mapSlice(t.results(), func(result event) bool { return result["is_error"].(bool) })
}

func distinct(all []string) []string { return slices.Compact(slices.Sorted(slices.Values(all))) }

// fakeWorkAPI is guarded by the mutex of its session.
type fakeWorkAPI struct {
	variant
	session *fakeSession
	trace   workTrace
	cancels map[string]context.CancelFunc

	items        map[string]*workItem
	itemIDs      []string
	tokens       map[string]workToken
	secret       func(token string) any
	skills       []string
	multiagent   any
	resources    []event
	memories     map[string]string
	memoryWrites []string
	// maxMemoryBytes is the size above which an upload gets a 400. Zero means no limit.
	maxMemoryBytes int

	faults            map[[2]string][]fault
	disconnectedUntil map[string]float64
	inputAt           float64
}

func newFakeWorkAPI(v variant, latency float64, items ...string) *fakeWorkAPI {
	v.ttl, v.emptyPollSeconds = cmp.Or(v.ttl, 300), cmp.Or(v.emptyPollSeconds, 0.1)
	api := &fakeWorkAPI{
		variant:           v,
		session:           newFakeSession(fakeOptions{latency: latency}),
		cancels:           map[string]context.CancelFunc{},
		items:             map[string]*workItem{},
		tokens:            map[string]workToken{},
		secret:            func(token string) any { return secretOf(token) },
		memories:          map[string]string{},
		faults:            map[[2]string][]fault{},
		disconnectedUntil: map[string]float64{},
		inputAt:           math.Inf(-1),
	}
	api.session.workAPI = api
	api.trace = workTrace{api: api, cancelledAt: map[string]float64{}, exited: map[string]float64{}, errors: map[string]error{}}
	for _, id := range items {
		api.enqueue(id, event{"type": "session", "id": id}, 0)
	}
	return api
}

func (api *fakeWorkAPI) now() float64    { return api.session.now() }
func (api *fakeWorkAPI) item() *workItem { return api.items[sessionID] }

func (api *fakeWorkAPI) waitsForResult() bool {
	requiresAction := func(t *fakeThread) bool { return t.status == "requires_action" }
	return api.session.state == "live" && slices.ContainsFunc(slices.Collect(maps.Values(api.session.threads)), requiresAction)
}

func (s schedule) addWork(name string, apply func(*fakeWorkAPI) bool, args ...any) schedule {
	return s.add(name, func(f *fakeSession) bool { return apply(f.workAPI) }, args...)
}

func (s schedule) always(name string, apply func(*fakeWorkAPI), args ...any) schedule {
	return s.addWork(name, func(api *fakeWorkAPI) bool { apply(api); return true }, args...)
}

func (s schedule) message() schedule {
	return s.addWork("message", func(api *fakeWorkAPI) bool {
		if api.session.state != "live" {
			return false
		}
		if !at(0).startTurn(primary).steps[0].apply(api.session) {
			api.session.acceptMessage()
		}
		api.userInput()
		return true
	})
}

// userInput soon after another does nothing.
func (s schedule) userInput() schedule { return s.always("userInput", (*fakeWorkAPI).userInput) }

func (api *fakeWorkAPI) userInput() {
	if api.now()-api.inputAt < inputInterval {
		return
	}
	api.inputAt = api.now()
	if api.item().state == "stopped" {
		api.requeue(api.item())
	}
}

func (s schedule) stopFromOutside(force bool) schedule {
	return s.always("stopFromOutside", func(api *fakeWorkAPI) { api.handleStop(api.item(), force, nil) }, force)
}

func (s schedule) otherWorkerClaims() schedule {
	return s.addWork("otherWorkerClaims", func(api *fakeWorkAPI) bool {
		if api.handleAck(api.item(), "other").status != 200 {
			return false
		}
		api.handleHeartbeat(api.item(), "other", "NO_HEARTBEAT", nil)
		return true
	})
}

// dispatch polls and acks the item with token_0, for a worker's HandleItem.
func (s schedule) dispatch() schedule {
	return s.always("dispatch", func(api *fakeWorkAPI) {
		api.handlePoll("dispatcher")
		api.handleAck(api.item(), "dispatcher")
	})
}

func (s schedule) enqueue(id string, data event) schedule {
	return s.always("enqueue", func(api *fakeWorkAPI) { api.enqueue(id, data, 0) }, id, data)
}

func (s schedule) attachSkills(ids ...string) schedule {
	return s.always("attachSkills", func(api *fakeWorkAPI) { api.skills = ids }, ids)
}

func skillsJSON(ids ...string) []event {
	return mapSlice(ids, func(id string) event { return event{"type": "custom", "skill_id": id, "version": "latest"} })
}

func (s schedule) setMultiagent(multiagent event) schedule {
	return s.always("setMultiagent", func(api *fakeWorkAPI) { api.multiagent = multiagent }, multiagent)
}

func (s schedule) attachMemory(files map[string]string, mountPath, access string) schedule {
	return s.always("attachMemory", func(api *fakeWorkAPI) {
		api.resources = []event{{"type": "memory_store", "memory_store_id": "memstore_notes", "mount_path": mountPath, "access": access}}
		maps.Copy(api.memories, files)
	}, files, mountPath, access)
}

func (api *fakeWorkAPI) note(name string) string {
	return filepath.Join(api.resources[0]["mount_path"].(string), name)
}

func (s schedule) writeNote(name, text string) schedule {
	return s.addWork("writeNote", func(api *fakeWorkAPI) bool { return os.WriteFile(api.note(name), []byte(text), 0o600) == nil }, name, text)
}

func (s schedule) removeNote(name string) schedule {
	return s.addWork("removeNote", func(api *fakeWorkAPI) bool { return os.Remove(api.note(name)) == nil }, name)
}

func (s schedule) acceptMemoryBytes(limit int) schedule {
	return s.always("acceptMemoryBytes", func(api *fakeWorkAPI) { api.maxMemoryBytes = limit }, limit)
}

func (s schedule) writeMemory(path, content string) schedule {
	return s.always("writeMemory", func(api *fakeWorkAPI) { api.memories[path] = content }, path, content)
}

func (s schedule) deleteMemory(path string) schedule {
	return s.always("deleteMemory", func(api *fakeWorkAPI) { delete(api.memories, path) }, path)
}

func (s schedule) cancel(client string) schedule {
	return s.always("cancel", func(api *fakeWorkAPI) {
		if _, ok := api.trace.cancelledAt[client]; !ok {
			api.trace.cancelledAt[client] = api.now()
		}
		api.cancels[client]()
	}, client)
}

func (s schedule) expireLease() schedule {
	return s.addWork("expireLease", func(api *fakeWorkAPI) bool {
		item := api.item()
		expired := item.state != "stopped" && api.now()-item.leaseStart() >= float64(api.ttl)
		if item.leaseStart() == never {
			expired = item.state == "starting" && api.now()-item.ackedAt >= unclaimedLimit
		}
		if expired {
			api.stop(item)
		}
		return expired
	})
}

func (s schedule) setTTL(ttl int) schedule {
	return s.always("setTTL", func(api *fakeWorkAPI) { api.ttl = ttl }, ttl)
}

func (s schedule) expireTokens(inSeconds float64) schedule {
	return s.always("expireTokens", func(api *fakeWorkAPI) {
		for name, token := range api.tokens {
			api.tokens[name] = workToken{token.delivery, min(token.expiresAt, api.now()+inSeconds)}
		}
	}, inSeconds)
}

func (s schedule) setSecret(secret any) schedule {
	return s.always("setSecret", func(api *fakeWorkAPI) { api.secret = func(string) any { return secret } }, secret)
}

func (s schedule) failFor(client, kind string, status, times int) schedule {
	return s.failForApplied(client, kind, status, times, false)
}

func (s schedule) failForApplied(client, kind string, status, times int, applied bool) schedule {
	return s.always("failFor", func(api *fakeWorkAPI) {
		key := [2]string{client, kind}
		api.faults[key] = append(api.faults[key], slices.Repeat([]fault{{status, applied}}, times)...)
	}, client, kind, status, times, applied)
}

func (s schedule) disconnect(client string, seconds float64) schedule {
	return s.always("disconnect", func(api *fakeWorkAPI) {
		api.disconnectedUntil[client] = max(api.disconnectedUntil[client], api.now()+seconds)
		for _, request := range api.trace.of("stream").by(client) {
			if request.stream != nil {
				request.stream.push("reset")
			}
		}
	}, client, seconds)
}

func (s schedule) clearFaults() schedule {
	return s.always("clearFaults", func(api *fakeWorkAPI) {
		clear(api.faults)
		clear(api.disconnectedUntil)
	})
}

func (api *fakeWorkAPI) handle(client string, req *http.Request) (*http.Response, error) {
	var content []byte
	if req.Body != nil {
		content, _ = io.ReadAll(req.Body)
		req.Body = io.NopCloser(bytes.NewReader(content))
	}
	f := api.session
	f.mu.Lock()
	defer f.mu.Unlock()
	request := &workRequest{at: api.now(), client: client, kind: kindOf(req), http: req, content: string(content), status: abandoned, respondedAt: never}
	api.trace.requests = append(api.trace.requests, request)
	defer func() { request.respondedAt = api.now() }()

	injected := api.nextFault(client, request.kind)
	var res *http.Response
	var err error
	if injected.status == letThrough || injected.committed {
		res, err = api.respond(request)
	} else {
		err = f.sleep(req.Context(), f.latency+minLatency)
	}
	if err != nil {
		return nil, err
	}

	request.status = injected.status
	switch injected.status {
	case letThrough:
		request.status = res.StatusCode
		return res, nil
	case hang:
		return nil, cmp.Or(f.sleep(req.Context(), transportTimeout), errors.New("timed out"))
	case reset:
		return nil, errors.New("connection reset")
	case cutOff:
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(iotest.ErrReader(io.ErrUnexpectedEOF)), Request: req}, nil
	case halfJSON:
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"id": `)), Request: req}, nil
	case html:
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/html"}}, Body: io.NopCloser(strings.NewReader("<html>")), Request: req}, nil
	}
	return apiError(injected.status, "injected").toHTTP(req), nil
}

func (api *fakeWorkAPI) nextFault(client, kind string) fault {
	if api.now() < api.disconnectedUntil[client] {
		return fault{status: reset}
	}
	key := [2]string{client, kind}
	if len(api.faults[key]) == 0 {
		return fault{}
	}
	next := api.faults[key][0]
	api.faults[key] = api.faults[key][1:]
	return next
}

func (api *fakeWorkAPI) respond(request *workRequest) (*http.Response, error) {
	f, req := api.session, request.http
	var token *workToken
	valid := request.credential() == environmentKey
	if issued, ok := api.tokens[request.credential()]; ok {
		token, valid = &issued, api.now() < issued.expiresAt
	}
	if valid && oneOf(request.kind, "get", "list", "send", "stream") {
		f.mu.Unlock()
		res, err := f.RoundTrip(req)
		f.mu.Lock()
		if err == nil {
			request.stream, _ = res.Body.(*connection)
		}
		return res, err
	}

	if err := f.sleep(req.Context(), f.latency/2); err != nil {
		return nil, err
	}
	res, delay := refusal(401, nil).toHTTP(req), f.latency/2+minLatency
	switch {
	case !valid:
	case strings.HasPrefix(request.kind, "memory") && token == nil:
		res = refusal(403, nil).toHTTP(req)
	case strings.HasPrefix(request.kind, "memory"):
		res = api.handleMemory(request).toHTTP(req)
	case strings.HasPrefix(request.kind, "skill"):
		res = api.skillResponse(request)
	default:
		response := api.handleWork(request, token)
		request.body, res = response.body, response.toHTTP(req)
		if response.body == nil && req.URL.Query().Has("block_ms") {
			delay += api.emptyPollSeconds
		}
	}
	return res, f.sleep(req.Context(), delay)
}

func (api *fakeWorkAPI) respondShared(kind string, req *http.Request) (fakeResponse, bool) {
	f := api.session
	switch kind {
	case "get":
		return fakeResponse{status: 200, body: event{"id": sessionID, "status": f.status(), "agent": event{"skills": skillsJSON(api.skills...), "multiagent": api.multiagent}, "resources": api.resources}}, true
	case "stream":
		return f.openStream(req), true
	}
	return fakeResponse{}, false
}

func (api *fakeWorkAPI) handleWork(request *workRequest, token *workToken) fakeResponse {
	path := strings.Split(request.http.URL.Path, "/")
	if request.kind == "poll" {
		if token != nil {
			return refusal(401, nil)
		}
		return api.handlePoll(request.client)
	}
	item := api.items[path[5]]
	if path[3] != environmentID || item == nil {
		return refusal(404, nil)
	}
	request.delivery = item.delivery
	switch request.kind {
	case "ack":
		return api.handleAck(item, request.client)
	case "heartbeat":
		return api.handleHeartbeat(item, request.client, request.expected(), token)
	}
	var params struct{ Force bool }
	_ = json.Unmarshal([]byte(request.content), &params)
	api.handleStop(item, params.Force, token)
	return fakeResponse{status: 200, body: workJSON(item)}
}

func (api *fakeWorkAPI) handlePoll(client string) fakeResponse {
	for _, id := range api.itemIDs {
		item := api.items[id]
		if !item.inQueue || len(item.polls) > 0 && api.now()-slices.Max(item.polls) < redeliverySeconds {
			continue
		}
		if len(item.polls) == maxDeliveries {
			item.inQueue = false
			continue
		}
		if api.pollClaims && item.state != "queued" {
			continue
		}
		item.polls = append(item.polls, api.now())
		if api.pollClaims {
			item.state, item.inQueue, item.claimedByPoll = "active", false, true
			item.ackedAt, item.holder = api.now(), client
		}
		body := workJSON(item)
		body["secret"] = api.issueSecret(item)
		return fakeResponse{status: 200, body: body}
	}
	return fakeResponse{status: 200}
}

func (api *fakeWorkAPI) issueSecret(item *workItem) any {
	token := fmt.Sprint("token_", len(api.tokens))
	api.tokens[token] = workToken{item.delivery, api.now() + tokenLife}
	if api.issuesNoTokens {
		return nil
	}
	return api.secret(token)
}

func (api *fakeWorkAPI) handleAck(item *workItem, client string) fakeResponse {
	if item.claimedByPoll && item.state == "active" && item.lastHeartbeat == never {
		return fakeResponse{status: 200, body: workJSON(item)}
	}
	if item.state != "queued" || !item.inQueue {
		return refusal(409, nil)
	}
	item.inQueue, item.holder = false, client
	item.state, item.ackedAt = "starting", api.now()
	return fakeResponse{status: 200, body: workJSON(item)}
}

func (api *fakeWorkAPI) handleHeartbeat(item *workItem, client, expected string, token *workToken) fakeResponse {
	if !oneOf(item.state, "stopping", "stopped") {
		if !api.acceptsHeartbeat(item, expected, token) {
			details := event{"error_code": "heartbeat_precondition_failed", "current_state": api.leaseJSON(item, false)}
			if api.hidesLeaseState {
				delete(details, "current_state")
			}
			return refusal(412, details)
		}
		if item.state == "queued" {
			item.ackedAt = api.now()
		}
		item.state, item.holder = "active", client
		if api.stopsBeforeTokenExpiry && token != nil && token.expiresAt-api.now() < 300 {
			item.state = "stopping"
		} else {
			item.lastHeartbeat = api.now()
		}
	}
	body := api.leaseJSON(item, item.state == "active")
	body["type"], body["last_heartbeat"] = "work_heartbeat", timestamp(item.lastHeartbeat)
	return fakeResponse{status: 200, body: body}
}

func (api *fakeWorkAPI) acceptsHeartbeat(item *workItem, expected string, token *workToken) bool {
	switch {
	case api.isRejectedAsEarlier(item, token):
		return false
	case expected == "" || item.claimedByPoll && token != nil:
		return true
	case expected == "NO_HEARTBEAT":
		return item.lastHeartbeat == never
	case expected == timestamp(item.leaseStart()):
		return true
	case !api.acceptsEarlierHeartbeat || item.ackedAt == never || item.leaseStart() == never:
		return false
	}
	return parseTime(timestamp(item.ackedAt)) <= parseTime(expected) && parseTime(expected) < parseTime(timestamp(item.leaseStart()))
}

func (api *fakeWorkAPI) handleStop(item *workItem, force bool, token *workToken) {
	switch {
	case item.state == "stopped" || api.isRejectedAsEarlier(item, token):
	case force:
		api.stop(item)
	default:
		item.state = "stopping"
	}
}

func (api *fakeWorkAPI) isRejectedAsEarlier(item *workItem, token *workToken) bool {
	return api.rejectsEarlierTokens && token != nil && token.delivery < item.delivery
}

func (api *fakeWorkAPI) stop(item *workItem) {
	item.state = "stopped"
	unfinished := api.waitsForResult() || api.session.status() == "running"
	if api.requeuesUnfinished && unfinished && item.delivery < 9 {
		api.requeue(item)
	}
}

func (api *fakeWorkAPI) requeue(item *workItem) {
	api.enqueue(item.id, item.data, item.delivery+1)
}

func (api *fakeWorkAPI) enqueue(id string, data event, delivery int) {
	if api.items[id] == nil {
		api.itemIDs = append(api.itemIDs, id)
	}
	api.items[id] = &workItem{id: id, state: "queued", data: data, delivery: delivery, inQueue: true, ackedAt: never, lastHeartbeat: never}
}

func (api *fakeWorkAPI) leaseJSON(item *workItem, extended bool) event {
	lease := event{"lease_extended": extended, "state": item.state, "last_heartbeat": nil, "ttl_seconds": api.ttl}
	if item.lastHeartbeat != never {
		lease["last_heartbeat"] = timestamp(item.lastHeartbeat)
	}
	return lease
}

// A memory has its path as its ID.
func (api *fakeWorkAPI) handleMemory(request *workRequest) fakeResponse {
	req := request.http
	var body struct {
		Path, Content string
		Precondition  struct {
			ContentSha256 string `json:"content_sha256"`
		}
	}
	_ = json.Unmarshal([]byte(request.content), &body)
	memory := func(path string) event {
		return event{"type": "memory", "id": path, "path": "/" + path, "content": api.memories[path], "content_sha256": sha(api.memories[path])}
	}
	_, path, _ := strings.Cut(req.URL.Path, "/memories/")
	if path == "" && req.Method == "GET" {
		return fakeResponse{status: 200, body: event{"data": mapSlice(slices.Sorted(maps.Keys(api.memories)), memory), "next_page": nil}}
	}
	tooLarge := api.maxMemoryBytes > 0 && len(body.Content) > api.maxMemoryBytes
	if path == "" {
		path = strings.TrimPrefix(body.Path, "/")
		api.memoryWrites = append(api.memoryWrites, created(path, body.Content))
		if tooLarge {
			return refusal(400, nil)
		}
		if _, exists := api.memories[path]; exists {
			return refusal(409, nil)
		}
		api.memories[path] = body.Content
		return fakeResponse{status: 200, body: memory(path)}
	}

	expected := cmp.Or(body.Precondition.ContentSha256, req.URL.Query().Get("expected_content_sha256"))
	if req.Method != "GET" {
		api.memoryWrites = append(api.memoryWrites, fmt.Sprint(req.Method, " ", path, " ", body.Content, " if ", expected))
	}
	current, exists := api.memories[path]
	switch {
	case tooLarge:
		return refusal(400, nil)
	case !exists:
		return refusal(404, nil)
	case expected != "" && expected != sha(current):
		return refusal(409, nil)
	case req.Method == "DELETE":
		delete(api.memories, path)
		return fakeResponse{status: 200, body: event{"id": path, "type": "memory_deleted"}}
	case req.Method == "POST":
		api.memories[path] = body.Content
	}
	return fakeResponse{status: 200, body: memory(path)}
}

func created(path, content string) string { return "create " + path + " " + content }
func updated(path, content, was string) string {
	return "POST " + path + " " + content + " if " + sha(was)
}
func deleted(path, was string) string { return "DELETE " + path + "  if " + sha(was) }

func sha(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

func kindOf(req *http.Request) string {
	path := strings.Split(req.URL.Path, "/")
	resource, end, isGet := path[2], path[len(path)-1], req.Method == "GET"
	switch {
	case resource == "environments" || end == "stream":
		return end
	case resource == "skills":
		return map[bool]string{true: "skill_content", false: "skill"}[end == "content"]
	case resource == "memory_stores":
		return map[bool]string{true: "memory_read", false: "memory_write"}[isGet]
	case end == "events":
		return map[bool]string{true: "list", false: "send"}[isGet]
	}
	return "get"
}

var epoch = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

// timestamp writes a whole second without a fraction, and never as the empty string.
func timestamp(at float64) string {
	if at == never {
		return ""
	}
	stamped := epoch.Add(seconds(at)).Round(time.Microsecond).Format("2006-01-02T15:04:05.000000Z")
	return strings.Replace(stamped, ".000000", "", 1)
}

func parseTime(stamped string) float64 {
	parsed, _ := time.Parse(time.RFC3339, stamped)
	return parsed.Sub(epoch).Seconds()
}

func encoded(payload any) string {
	return base64.RawURLEncoding.EncodeToString([]byte(toJSON(payload)))
}

func secretOf(token string) string { return encoded(event{"version": 1, "sessions_token": token}) }

func workJSON(item *workItem) event {
	return event{
		"id": item.id, "type": "work", "environment_id": environmentID, "state": item.state,
		"data": item.data, "created_at": timestamp(-1), "metadata": event{},
	}
}

func refusal(status int, details any) fakeResponse {
	body := event{"type": "error", "error": event{"type": fmt.Sprint("error_", status), "message": "refused", "details": details}}
	return fakeResponse{status: status, body: body, final: true}
}

func (api *fakeWorkAPI) skillResponse(request *workRequest) *http.Response {
	id := strings.Split(request.http.URL.Path, "/")[3]
	if request.kind == "skill" {
		return fakeResponse{status: 200, body: event{"id": "version_1", "name": id, "skill_id": id}}.toHTTP(request.http)
	}
	var archive bytes.Buffer
	zipped := zip.NewWriter(&archive)
	file, _ := zipped.Create(id + "/SKILL.md")
	_, _ = file.Write([]byte(id))
	_ = zipped.Close()
	return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(&archive), Request: request.http}
}

type workOptions struct {
	variant variant
	latency float64
	client  []option.RequestOption
	ctx     context.Context
	// until is when the clients are cancelled. Zero means 200.
	until        float64
	skipDisabled bool
}

type workerOptions struct {
	workOptions
	workers           []string // nil means one worker, "a"
	startAt           float64
	handleItem        *environments.HandleItemOptions
	configure         []func(*environments.EnvironmentWorkerOptions)
	stopWhenCancelled bool
	work              func(context.Context, anthropic.Client, environments.EnvironmentWorkerOptions) error
}

func runWorkers(t *testing.T, steps schedule, opts workerOptions) (trace *workTrace) {
	t.Helper()
	workdir := t.TempDir()
	synctest.Test(t, func(t *testing.T) { trace = runWorkersOnCurrentClock(t, workdir, steps, opts) })
	return trace
}

func runWorkersOnCurrentClock(t require.TestingT, workdir string, steps schedule, opts workerOptions) *workTrace {
	if opts.workers == nil {
		opts.workers = []string{"a"}
	}
	api := newFakeWorkAPI(opts.variant, opts.latency, sessionID)
	return api.run(t, steps, opts.workOptions, opts.workers, func(ctx context.Context, name string, client anthropic.Client) error {
		time.Sleep(seconds(opts.startAt))
		worker := environments.EnvironmentWorkerOptions{
			EnvironmentID:  environmentID,
			EnvironmentKey: environmentKey,
			Workdir:        filepath.Join(workdir, name),
			Tools:          api.toolsOf(name, opts.stopWhenCancelled),
			Logger:         api.logger(),
		}
		for _, configure := range opts.configure {
			configure(&worker)
		}
		switch {
		case opts.work != nil:
			return opts.work(ctx, client, worker)
		case opts.handleItem != nil:
			return environments.NewEnvironmentWorker(client, worker).HandleItem(ctx, *opts.handleItem)
		}
		return environments.NewEnvironmentWorker(client, worker).Run(ctx)
	})
}

type pollerOptions struct {
	workOptions
	poller environments.WorkPollerOptions
	items  []string // nil means the item of sessionID
	// body exits the loop on false.
	body func(ctx context.Context) bool
}

func runPoller(t *testing.T, steps schedule, opts pollerOptions) (trace *workTrace) {
	t.Helper()
	if opts.items == nil {
		opts.items = []string{sessionID}
	}
	synctest.Test(t, func(t *testing.T) {
		api := newFakeWorkAPI(opts.variant, opts.latency, opts.items...)
		trace = api.run(t, steps, opts.workOptions, []string{"a"}, func(ctx context.Context, _ string, client anthropic.Client) error {
			opts.poller.EnvironmentID, opts.poller.EnvironmentKey, opts.poller.Logger = environmentID, environmentKey, api.logger()
			poller := environments.NewWorkPoller(ctx, client, opts.poller)
			defer poller.Close()
			for poller.Next() {
				api.trace.items = append(api.trace.items, *poller.Current())
				if opts.body != nil && !opts.body(ctx) {
					break
				}
			}
			return poller.Err()
		})
	})
	return trace
}

func (api *fakeWorkAPI) run(t require.TestingT, steps schedule, opts workOptions, clients []string, work func(context.Context, string, anthropic.Client) error) *workTrace {
	f, contexts := api.session, map[string]context.Context{}
	for _, name := range clients {
		contexts[name], api.cancels[name] = context.WithCancel(cmp.Or(opts.ctx, context.Background()))
		steps = steps.at(cmp.Or(opts.until, 200)).cancel(name)
	}
	ordered := slices.SortedStableFunc(slices.Values(steps.steps), func(a, b step) int { return cmp.Compare(a.at, b.at) })
	live := slices.IndexFunc(ordered, func(s step) bool { return s.at > 0 })
	for _, s := range ordered[:live] {
		require.True(t, f.applyStep(s) || opts.skipDisabled, "disabled step %v", s)
	}

	var working sync.WaitGroup
	for _, name := range clients {
		working.Go(func() {
			err := work(contexts[name], name, api.clientFor(name, opts.client))
			f.mu.Lock()
			defer f.mu.Unlock()
			api.trace.exited[name] = api.now()
			if err != nil {
				api.trace.errors[name] = err
			}
		})
	}
	exited := make(chan struct{})
	go func() { working.Wait(); close(exited) }()
	defer func() {
		// A failed check or draw must not leave goroutines behind, and a tool can outlive its worker.
		for _, cancel := range api.cancels {
			cancel()
		}
		<-exited
		time.Sleep(time.Hour)
	}()
	for _, s := range ordered[live:] {
		select {
		case <-exited:
		case <-time.After(time.Until(f.start.Add(seconds(s.at)))):
			require.True(t, f.applyLiveStep(s) || opts.skipDisabled, "disabled step %v", s)
		}
	}

	<-exited
	require.Empty(t, f.misuse)
	require.Empty(t, f.streams, "a worker left an event stream open")
	return &api.trace
}

func (api *fakeWorkAPI) clientFor(name string, opts []option.RequestOption) anthropic.Client {
	transport := &closureTransport{fn: func(req *http.Request) (*http.Response, error) { return api.handle(name, req) }}
	return anthropic.NewClient(append([]option.RequestOption{
		option.WithBaseURL("http://api.test"),
		option.WithAPIKey("api_key"),
		option.WithHTTPClient(&http.Client{Transport: transport}),
		option.WithStreamIdleTimeout(0), // the fake sends no keepalives
	}, opts...)...)
}

func (api *fakeWorkAPI) toolsOf(worker string, stopWhenCancelled bool) []anthropic.BetaTool {
	return mapSlice(defaultTools(api.session, stopWhenCancelled), func(tool anthropic.BetaTool) anthropic.BetaTool {
		return funcTool{tool.Name(), func(ctx context.Context, raw json.RawMessage) (blocks, error) {
			var input struct{ ID string }
			_ = json.Unmarshal(raw, &input)
			api.session.mu.Lock()
			api.trace.starts = append(api.trace.starts, timed[startedCall]{api.now(), startedCall{worker, input.ID}})
			api.session.mu.Unlock()
			return tool.Execute(ctx, raw)
		}}
	})
}

func (api *fakeWorkAPI) logger() *slog.Logger {
	return slog.New(slog.NewTextHandler(api, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

func (api *fakeWorkAPI) Write(p []byte) (int, error) {
	api.session.mu.Lock()
	defer api.session.mu.Unlock()
	return api.trace.logs.Write(p)
}

var rejectingEarlierTokens = variant{rejectsEarlierTokens: true}

func TestFakeWorkAPI_PollFindsTheItem(t *testing.T) {
	type test struct {
		opts  workerOptions
		found []bool
	}
	each(t, map[string]test{
		"not again at once":            {performingWork(doPoll, doPoll), []bool{true, false}},
		"again without an ack":         {performingWork(doPoll, doSleep(5), doPoll), []bool{true, true}},
		"not again after an ack":       {performingWork(doPoll, doAck, doSleep(5), doPoll), []bool{true, false}},
		"again after only a heartbeat": {performingWork(doPoll, doHeartbeat, doSleep(5), doPoll), []bool{true, true}},
		"at most three times":          {performingWork(slices.Repeat(slices.Concat(doPoll, doSleep(5)), 4)), []bool{true, true, true, false}},
	}, func(t *testing.T, c test) {
		trace := runWorkers(t, at(0), c.opts)

		require.Equal(t, c.found, mapSlice(trace.of("poll"), func(poll *workRequest) bool { return poll.body != nil }))
	})
}

func TestFakeWorkAPI_StatusOfTheLastRequest(t *testing.T) {
	claimAgain, pollClaims := doHeartbeatAfter("NO_HEARTBEAT"), variant{rejectsEarlierTokens: true, pollClaims: true}
	acceptingEarlier := variant{acceptsEarlierHeartbeat: true}
	each(t, map[string]workerCase[int]{
		"repeated ack":                     {at(0), performingWork(doAck, doAck), 409},
		"ack of an active item":            {at(0), performingWork(doPoll, doHeartbeat, doAck), 409},
		"repeated ack when polls claim":    {at(0), performingWork(doPoll, doAck, doAck).on(pollClaims), 200},
		"heartbeat without an ack":         {at(0), performingWork(doPoll, doHeartbeat), 200},
		"heartbeat after the latest":       {at(0), performingWork(doClaim, doHeartbeat), 200},
		"late heartbeat":                   {at(0), performingWork(doClaim, doSleep(999), doHeartbeat), 200},
		"second claim":                     {at(0), performingWork(doClaim, claimAgain).on(acceptingEarlier), 412},
		"heartbeat after an earlier one":   {secondResponseLost, performingWork(doClaim, doHeartbeat, doHeartbeat), 412},
		"accepted earlier heartbeat":       {secondResponseLost, performingWork(doClaim, doHeartbeat, doHeartbeat).on(acceptingEarlier), 200},
		"heartbeat of an earlier delivery": {requeued, performingWork(doClaim, doSleep(9), doHeartbeat).on(acceptingEarlier), 412},
		"earlier token":                    {requeued, performingWork(doPoll, doSleep(9), doHeartbeat), 200},
		"rejected earlier token":           {requeued, performingWork(doPoll, doSleep(9), doHeartbeat).on(rejectingEarlierTokens), 412},
		"second claim when polls claim":    {at(0), performingWork(doClaim, claimAgain).on(pollClaims), 200},
		"expired token":                    {at(5).expireTokens(0), performingWork(doClaim, doSleep(9), doHeartbeat), 401},
		"disconnected":                     {at(0.5).disconnect("a", 5), performingWork(doPoll, doSleep(1), doRead), reset},
		"connected again":                  {at(0.5).disconnect("a", 5), performingWork(doPoll, doSleep(9), doRead), 200},
		"cleared fault":                    {failing("poll", 503).at(5).clearFaults(), performingWork(doSleep(9), doPoll), 200},
	}, func(t *testing.T, c workerCase[int]) {
		trace := runWorkers(t, c.steps, c.opts.until(9999))

		require.Equal(t, c.want, trace.requests[len(trace.requests)-1].status)
	})
}

func TestFakeWorkAPI_StateOfTheItem(t *testing.T) {
	type test struct {
		steps    schedule
		opts     workerOptions
		state    string
		delivery int
	}
	stoppedAfterInput, requeuing := at(0).userInput().at(1).stopFromOutside(true), variant{requeuesUnfinished: true}
	each(t, map[string]test{
		"graceful stop":             {at(0), performingWork(doClaim, doStopWith(false)), "stopping", 0},
		"graceful stop after force": {at(0), performingWork(doClaim, doStop, doStopWith(false)), "stopped", 0},
		"late stop":                 {requeued, performingWork(doClaim, doSleep(9), doStop), "stopped", 1},
		"stop with rejected token":  {requeued, performingWork(doClaim, doSleep(9), doStop).on(rejectingEarlierTokens), "queued", 1},
		"input soon after input":    {stoppedAfterInput.at(59).userInput(), performingWork(doSleep(99)), "stopped", 0},
		"input long after input":    {stoppedAfterInput.at(61).userInput(), performingWork(doSleep(99)), "queued", 1},
		"input while active":        {at(5).userInput(), performingWork(doClaim, doSleep(9)), "active", 0},
		"lease expired":             {at(301).expireLease(), performingWork(doClaim, doSleep(400)), "stopped", 0},
		"never claimed":             {at(601).expireLease(), performingWork(doAck, doSleep(700)), "stopped", 0},
		"unfinished":                {waitingOnA, performingWork(doClaim, doStop).on(requeuing), "queued", 1},
		"finished":                  {at(0), performingWork(doClaim, doStop).on(requeuing), "stopped", 0},
		"token about to expire":     {at(0.5).expireTokens(99), performingWork(doClaim, doSleep(1), doHeartbeat).on(variant{stopsBeforeTokenExpiry: true}), "stopping", 0},
		"fault not applied":         {failing("ack", reset), performingWork(doAck), "queued", 0},
		"fault applied":             {at(0).failForApplied("a", "ack", reset, 1, true), performingWork(doAck), "starting", 0},
	}, func(t *testing.T, c test) {
		item := runWorkers(t, c.steps, c.opts.until(9999)).api.item()

		require.Equal(t, c.state, item.state)
		require.Equal(t, c.delivery, item.delivery)
	})
}

func TestFakeWorkAPI_LeaseCannotExpireEarly(t *testing.T) {
	for expireAt, actions := range map[float64][]workerAction{299: doClaim, 599: doAck, 700: doPoll} {
		opts := performingWork(actions, doSleep(800)).until(9999)
		opts.skipDisabled = true

		trace := runWorkers(t, at(expireAt).expireLease(), opts)

		require.NotEqual(t, "stopped", trace.api.item().state, expireAt)
	}
}

func TestFakeWorkAPI_TimesAreWrittenWithoutAZeroFraction(t *testing.T) {
	for stamped, at := range map[string]float64{"2026-01-01T00:00:01Z": 1, "2026-01-01T00:00:01.500000Z": 1.5} {
		require.Equal(t, stamped, timestamp(at))
		require.Equal(t, at, parseTime(stamped))
	}
}
