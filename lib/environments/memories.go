package environments

// Session-level memory-store download and sync.
//
// A session may have several memory stores attached. SessionMemoryStores
// resolves where each store's folder goes on disk, creates it, and reconciles
// each folder with its remote store — the merge rules live on Sync.

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"iter"
	"log/slog"
	"maps"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	anthropic "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/securefs"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/semaphore"
)

// MemoryDeleteMode is whether a locally deleted file may delete its
// memory on the server. [MemorySyncDeletionsLogOnly] runs the same checks and
// only logs what it would delete.
type MemoryDeleteMode int

const (
	MemorySyncDeletionsEnabled MemoryDeleteMode = iota
	MemorySyncDeletionsLogOnly
	MemorySyncDeletionsDisabled
)

// DefaultMemorySyncInterval is how often the worker syncs the session's
// memory stores back while the session runs. Checked after each dispatched
// tool call.
const DefaultMemorySyncInterval = 15 * time.Second

// MinMemorySyncInterval is the shortest sync interval accepted; a shorter
// positive interval is rejected with [ErrMemorySyncIntervalTooShort].
const MinMemorySyncInterval = 5 * time.Second

// ErrMemorySyncIntervalTooShort reports a positive sync interval below
// [MinMemorySyncInterval]. Zero (the default) and negative (disabled)
// intervals are never rejected.
var ErrMemorySyncIntervalTooShort = fmt.Errorf(
	"memory sync interval must be at least %s (or zero for the default, negative to disable)",
	MinMemorySyncInterval,
)

// MemoryFlushTimeout bounds each of the two network passes
// [SessionMemoryStores.Cleanup] runs — the Finish, then the
// [SessionMemoryStores.FlushWrites] — so a slow server cannot stall
// teardown. A pass that hits the bound logs a warning. It also bounds a write
// or edit of a memory file, which fails at the bound.
var MemoryFlushTimeout = 30 * time.Second

// MarkerPath is the reserved file at each store root whose content gates
// whether a sync trusts the folder. Never itself synced.
const MarkerPath = ".anthropic-memory-store"

const markerVersion = 1

func isMarker(rel string) bool { return fold(strings.TrimLeft(rel, "/")) == MarkerPath }

// fold gives one spelling to the names that some disk takes for the same file.
func fold(path string) string { return securefs.FoldName(path, false) }

func markerSHA(memoryStoreID string) string {
	return contentSHA(fmt.Sprintf("version %d\n%s", markerVersion, memoryStoreID))
}

func contentSHA(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

// DeleteCorroborationWindow is how long a file must stay missing locally
// before its server delete is sent.
const DeleteCorroborationWindow = 30 * time.Second

// One sync sends at most a quarter of the store's files as deletes,
// clamped to [floor, ceiling] so small stores don't crawl.
const (
	deleteCapFloor   = 8
	deleteCapCeiling = 50
)

// Page sizes for memory listings — the API's maximum per view: basic pages
// carry up to 100 items, full pages are capped by the server at 20.
const (
	listPageSize     = 100
	fullListPageSize = 20
)

// fetchConcurrency is how many single-memory content fetches may be in
// flight at once during one store's pull pass. A sync rarely pulls more
// than a handful of memories, so a higher cap buys nothing in the common
// case.
const fetchConcurrency = 16

// uploadConcurrency is how many uploads one store's flush keeps in flight.
// At ~0.3s per upload, 32 clears the server's 2000-memories-per-store cap
// inside [MemoryFlushTimeout].
const uploadConcurrency = 32

// memoryRequestTimeout bounds each list, get and delete request of a sync, because a write to a memory file waits for a running sync.
const memoryRequestTimeout = 30 * time.Second

// uploadAfterCommandTimeout is how long the result of a bash call waits for the upload of the files that the command changed.
const uploadAfterCommandTimeout = 5 * time.Second

const maxFilesInNote = 10

const changedByAnotherSession = "another session changed this memory, so the next sync replaces this file with that version. " +
	"Then read the file and make your change again"

// pendingPull is a memory the sha pass decided to write to disk; the
// content pass fetches and writes it.
type pendingPull struct {
	rel    string
	listed anthropic.BetaManagedAgentsMemory
}

// pendingUpload is a file the flush decided to push; uploadAll sends it.
type pendingUpload struct {
	rel      string
	localSHA string
	existing *anthropic.BetaManagedAgentsMemory
}

type deletePass struct {
	mode MemoryDeleteMode
	cap  int
	// True on the final sync, where waiting would drop the delete.
	waiveWindow bool
	attempted   int
	capped      int
	suppressed  int
}

func (d *deletePass) takeSlot() bool {
	if d.attempted >= d.cap {
		d.capped++
		return false
	}
	d.attempted++
	return true
}

// markerScan is one directory scan with the marker checked and removed —
// same scan, so a folder deleted mid-sync cannot pass the check and then
// read as empty.
type markerScan struct {
	files map[string]string
	// The only state in which the scan may drive uploads or deletes.
	markerOK       bool
	distrustReason string
}

// SessionMemoryError reports a memory store that could not be materialised on
// disk. Only [SessionMemoryStores.Download] returns it.
//
// Err is the cause — the refusal of a directory that already existed, a failed
// listing, an unusable root — and [errors.As]/[errors.Is] reach it through
// Unwrap.
type SessionMemoryError struct {
	// MemoryStoreID is the store that could not be materialised.
	MemoryStoreID string
	// Err is why it could not be. Never nil.
	Err error
}

func (e *SessionMemoryError) Error() string {
	return fmt.Sprintf("memory store %s: %v", e.MemoryStoreID, e.Err)
}

func (e *SessionMemoryError) Unwrap() error { return e.Err }

// ErrSessionMemoryNoToken reports a work item that carried no sessions token
// for a session with memory stores attached. The item fails, as a hosted
// sandbox does; the poller must issue a per-item secret carrying a sessions
// token, or the operator must disable memory sync with a negative interval.
var ErrSessionMemoryNoToken = errors.New(
	"the work item carried no sessions token, so the session's memory stores cannot be mounted",
)

// memoryWriteError is the text that tells the agent why a write to a memory file failed.
type memoryWriteError string

func (e memoryWriteError) Error() string { return string(e) }

const notUTF8 = "the file is not valid utf-8"

func notSaved(reason string) memoryWriteError {
	return memoryWriteError("not saved to memory, so the change was not made: " + reason)
}

func notConfirmed(reason string) memoryWriteError {
	return memoryWriteError("the memory store did not confirm the change, so read the file again before you retry: " + reason)
}

// storeFiles is the part of [securefs.Root] that the sync uses; an interface so tests can inject disk failures.
type storeFiles interface {
	Read(path string, maxBytes securefs.Limit) (data []byte, found bool, err error)
	ReadStream(path string, use func(securefs.File) error) (found bool, err error)
	Stat(path string) (stat securefs.Stat, found bool, err error)
	Walk(path string, ifUnlistable securefs.IfUnlistable, maxEntries, maxDepth securefs.Limit, visit func(securefs.Entry) error) error
	Write(path string, data securefs.Data, ifExists securefs.IfExists) error
	Remove(path string) error
	PathForSubprocess(path string) (securefs.SubprocessPath, error)
}

// attachedStore is one attached store: its folder on disk plus the sync baseline.
type attachedStore struct {
	memoryStoreID string
	// root is the configured path of the folder.
	root string
	// created is the same folder, for removing it.
	created  *securefs.OwnedRoot
	files    storeFiles
	readOnly bool
	// realRoot is the folder with its symlinks resolved, as in the paths that the file tools write.
	realRoot string
	hashMu   sync.Mutex
	// hashes is {rel path → sha} of each file, and the stat of the file that has it. It always needs hashMu.
	hashes map[string]hashedFile
	// mu guards baseline, refusedSHAs, uploadErrors, sentSHAs, shasBeforeWrite, ids and toRestore while a pass fans out its
	// fetches or uploads; the merge decisions before the fan-out run serially
	// and take no lock.
	mu sync.Mutex
	// baseline is {rel path → content sha} as of the last download or
	// successful sync.
	baseline map[string]string
	// refusedSHAs is {rel path → sha} the server refused; retried only after
	// the file changes.
	refusedSHAs map[string]string
	// uploadErrors says why the store did not take a file's content, in words for the agent.
	uploadErrors map[fileContent]string
	// ids is {rel path → memory id} as of the last listing or upload.
	ids map[string]string
	// When each path was first seen missing locally.
	pendingDeletes map[string]time.Time
	// sentSHAs is {rel path → shas} of content sent that may be on the server but not in the
	// baseline. They are recorded before the request, and dropped once it succeeded and the
	// content is on disk, else settled by a listing.
	sentSHAs map[string][]string
	// shasBeforeWrite is {rel path → sha on disk} from before a writeFile that is in sentSHAs.
	shasBeforeWrite map[string]string
	// onDiskAtStops lists the files each time a tool was stopped since the last pass. It always needs mu.
	onDiskAtStops []map[string]string
	// toRestore has the paths to pull, not delete, until they are on disk again.
	toRestore map[string]bool
	// afterLastTurn is the state at the end of the last sync, flush or write. It can be read while another one runs.
	afterLastTurn atomic.Pointer[savedState]
}

type hashedFile struct {
	stat securefs.Stat
	sha  string
}

type fileContent struct{ rel, sha string }

type savedState struct {
	baseline     map[string]string
	uploadErrors map[fileContent]string
}

func (s *SessionMemoryStores) publishSavedState() {
	for _, store := range s.stores {
		store.afterLastTurn.Store(&savedState{maps.Clone(store.baseline), maps.Clone(store.uploadErrors)})
	}
}

func (store *attachedStore) noteUploadError(rel, sha, why string) {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.uploadErrors[fileContent{rel, sha}] = why
}

func (store *attachedStore) lastSynced(rel string) *anthropic.BetaManagedAgentsMemory {
	if sha, synced := store.baseline[rel]; synced && store.ids[rel] != "" {
		return &anthropic.BetaManagedAgentsMemory{ID: store.ids[rel], ContentSha256: sha}
	}
	return nil
}

// SessionMemoryStoresOptions configures a [SessionMemoryStores].
type SessionMemoryStoresOptions struct {
	// Workdir anchors the {workdir}/memory/<name> fallback for stores that
	// carry no mount path. Required.
	Workdir string
	// SyncInterval is the minimum gap between SyncIfDue syncs. Zero uses
	// [DefaultMemorySyncInterval]; a positive value below
	// [MinMemorySyncInterval] is rejected.
	SyncInterval time.Duration
	// SyncDeletions is whether a file deleted locally may delete its memory
	// on the server; the zero value is [MemorySyncDeletionsEnabled].
	SyncDeletions MemoryDeleteMode
	// RequestOptions are applied to every request — the memory endpoints
	// reject the environment key, so the worker passes its per-item
	// token-scoped auth options here.
	RequestOptions []option.RequestOption
	// Logger receives non-fatal warnings. Defaults to slog.Default().
	Logger *slog.Logger
}

// SessionMemoryStores is the memory stores attached to one session,
// materialised on disk.
//
// [SessionMemoryStores.Download] creates each attached
// store's directory (its mount path, or a workdir fallback — see Download),
// pulls its memories, and records each one's content_sha256 as the sync
// baseline. Each sync ([SessionMemoryStores.SyncIfDue] on the worker's
// cadence, [SessionMemoryStores.Finish] once at the end) reconciles disk
// against server, per store and per path:
//
//   - a memory changed only remotely is written to disk;
//   - a file changed only locally is uploaded — an update with a
//     content_sha256 precondition, or a create for a new file;
//   - a file changed on both sides logs a warning and takes the server
//     version;
//   - a file the server refuses (too large, invalid content) is skipped —
//     warned once and retried only after the file changes; other files keep
//     syncing;
//   - an upload whose response never arrives may still have been saved, so
//     the sha of the bytes sent is remembered until the next sync has listed
//     the server: a memory holding exactly that sha is this sync's own
//     upload, not a remote edit, and a newer local edit goes out over it;
//   - a file deleted locally is deleted on the server, guarded by an
//     expected_content_sha256 precondition so a concurrent server-side
//     edit wins and restores the file. The delete waits
//     [DeleteCorroborationWindow] for a later sync to confirm the file is
//     still gone (Finish skips the wait), and each sync sends a bounded
//     number. [MemoryDeleteMode] gates whether deletes are sent at all;
//   - a memory deleted on the server is deleted on disk — unless the
//     local file holds an un-pushed edit, in which case a writable
//     store re-creates the memory from it and a read-only store keeps
//     the file unsynced;
//   - a store attached read-only pulls but never pushes.
//
// A download pulls the whole store, so it lists with content included. The
// recurring syncs instead run two phases: a content-free listing (paths and
// shas) drives the merge decisions, then only the memories actually being
// written to disk are fetched, a bounded number at a time. A sync that finds
// nothing changed moves no content at all.
//
// A file whose write to disk failed is never in the baseline, so its absence
// reads as a failed download — it is pulled again, never deleted. A write
// never re-creates a store folder that vanished mid-sync: it fails, and the
// next sync's scan finds whatever is at the path by then — nothing
// (re-downloaded) or someone else's files (left alone) — under the rules
// below.
//
// Download writes a [MarkerPath] file into each folder, and sync only acts
// on a folder whose marker matches the store. An empty or missing folder is
// rebuilt from the server. A folder with files but no matching marker is
// left untouched: nothing is uploaded from it, and nothing is deleted on
// the server because of it.
//
// The syncs never fail: one bad store or file is logged and the rest
// continue. Instances are not safe for concurrent use, except that the worker's
// uploads for tool calls take turns with the syncs. Lifecycle:
// Download, SyncIfDue per tool call, Cleanup at the end.
type SessionMemoryStores struct {
	client        anthropic.Client
	workdir       string
	syncInterval  time.Duration
	syncDeletions MemoryDeleteMode
	reqOpts       []option.RequestOption
	timedReqOpts  []option.RequestOption
	log           *slog.Logger
	lastSync      time.Time
	finished      bool
	stores        []*attachedStore
	// turn is held by each sync, flush and writeFile, so that they run one at a time. endTurn releases it.
	turn *semaphore.Weighted
	// syncSoon makes the next SyncIfDue run a sync whatever the interval.
	syncSoon atomic.Bool
	// unsaved has the files that were not saved after the last command, and whether a note has listed them.
	unsaved atomic.Pointer[map[unsavedFile]bool]

	// now is the time source SyncIfDue measures the gap with; setClock
	// swaps it (the worker's test hook and this package's tests).
	now func() time.Time
	// openFiles is swapped by tests to inject disk failures.
	openFiles func(*securefs.Root) storeFiles
}

// checkMemorySyncInterval rejects a positive interval below the floor.
func checkMemorySyncInterval(d time.Duration) error {
	if d > 0 && d < MinMemorySyncInterval {
		return fmt.Errorf("%w: got %s", ErrMemorySyncIntervalTooShort, d)
	}
	return nil
}

// NewSessionMemoryStores returns a [SessionMemoryStores] bound to client.
// Call [SessionMemoryStores.Download] to materialise the stores. It fails
// only on an invalid SyncInterval ([ErrMemorySyncIntervalTooShort]).
func NewSessionMemoryStores(client anthropic.Client, opts SessionMemoryStoresOptions) (*SessionMemoryStores, error) {
	if err := checkMemorySyncInterval(opts.SyncInterval); err != nil {
		return nil, err
	}
	if opts.SyncInterval == 0 {
		opts.SyncInterval = DefaultMemorySyncInterval
	}
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	return &SessionMemoryStores{
		client:        client,
		workdir:       opts.Workdir,
		syncInterval:  opts.SyncInterval,
		syncDeletions: opts.SyncDeletions,
		reqOpts:       opts.RequestOptions,
		timedReqOpts:  append(slices.Clip(opts.RequestOptions), option.WithRequestTimeout(memoryRequestTimeout)),
		log:           opts.Logger,
		turn:          semaphore.NewWeighted(1),
		now:           time.Now,
		lastSync:      time.Now(),
		openFiles:     func(root *securefs.Root) storeFiles { return root },
	}, nil
}

// setClock replaces the time source and re-seeds the last-sync mark so the
// cadence math runs entirely on the new clock.
func (s *SessionMemoryStores) setClock(now func() time.Time) {
	s.now = now
	s.lastSync = now()
}

// Roots returns every attached store's folder. The worker lists the ones outside
// the working directory in the file tools' AllowedRoots.
func (s *SessionMemoryStores) Roots() []string {
	var roots []string
	for _, st := range s.stores {
		roots = append(roots, st.root)
	}
	return roots
}

// ReadOnlyRoots returns the root directories of stores attached read-only.
// The file tools consult this to refuse writes into read-only stores.
func (s *SessionMemoryStores) ReadOnlyRoots() []string {
	var roots []string
	for _, st := range s.stores {
		if st.readOnly {
			roots = append(roots, st.root)
		}
	}
	return roots
}

// Download downloads every attached store's memories to disk.
//
// session arrives already fetched — one snapshot shared with the skills
// download, so the two cannot disagree about the resources.
//
// Fails on the first store it cannot materialise, returning a
// [SessionMemoryError] — a session missing a folder its system prompt names
// runs with amnesia and syncs nothing back. Stores that did land stay
// tracked, so the caller's Dispose still removes the directories this created.
func (s *SessionMemoryStores) Download(ctx context.Context, session *anthropic.BetaManagedAgentsSession) error {
	for _, res := range session.Resources {
		if res.Type != "memory_store" {
			continue
		}
		resource := res.AsMemoryStore()
		root, err := s.storeRoot(resource)
		if err != nil {
			return &SessionMemoryError{MemoryStoreID: resource.MemoryStoreID, Err: err}
		}
		if err := s.downloadStore(ctx, resource, root); err != nil {
			return &SessionMemoryError{MemoryStoreID: resource.MemoryStoreID, Err: err}
		}
	}
	s.lastSync = s.now()
	return nil
}

// storeRoot is where one store's files land on disk.
//
// The store's files land at its MountPath — the very location the agent's
// system prompt tells it to read. A MountPath we cannot use verbatim is refused
// rather than quietly relocated: the agent would read an empty folder at the
// path it was told about, and write notes somewhere the next session looks for
// nothing.
func (s *SessionMemoryStores) storeRoot(resource anthropic.BetaManagedAgentsMemoryStoreResource) (string, error) {
	if root := resource.MountPath; root != "" {
		if !strings.HasPrefix(root, "/") || slices.Contains(strings.Split(root, "/"), "..") {
			return "", fmt.Errorf("mount_path is not a clean absolute path: %q", root)
		}
		return filepath.Abs(root)
	}
	// No mount path at all: nothing points the agent anywhere, so the workdir
	// is as good a home as any — {workdir}/memory/<name>, or the store id when
	// there is no name.
	return filepath.Abs(filepath.Join(s.workdir, "memory", cmp.Or(resource.Name, resource.MemoryStoreID)))
}

// parentOf returns the directory that holds the folder root, created if it is missing.
func (s *SessionMemoryStores) parentOf(root string) (*securefs.Root, error) {
	workdir, err := filepath.Abs(s.workdir)
	if err != nil {
		return nil, err
	}
	top := filepath.Dir(root)
	var names []string
	// A command can replace a directory in the workdir with a link that leads out of it.
	if rel, isInside := relativePath(workdir, top); isInside && rel != "." {
		top, names = workdir, strings.Split(rel, string(filepath.Separator))
	}
	trusted, err := securefs.Trust(top)
	if err != nil {
		return nil, err
	}
	parent, err := securefs.EnsureRootAt(trusted, securefs.KeepPermissions)
	for _, name := range names {
		if err != nil {
			return nil, err
		}
		parent, err = parent.EnsureRoot(name)
	}
	return parent, err
}

func (s *SessionMemoryStores) downloadStore(ctx context.Context, resource anthropic.BetaManagedAgentsMemoryStoreResource, root string) (err error) {
	if runtime.GOOS == "windows" {
		return errors.New("memory stores don't work on Windows yet")
	}
	var created *securefs.OwnedRoot
	parent, err := s.parentOf(root)
	if err == nil {
		created, err = parent.CreateRoot(filepath.Base(root))
	}
	if errors.Is(err, securefs.Exists) {
		// What is already there is a dead run's leftovers; the first sync
		// would upload them into the customer's store.
		return fmt.Errorf("something already exists at the memory store's path: %s; it must not exist when the session starts", root)
	}
	if err != nil {
		// An unmountable root fails the item, not just one file.
		return fmt.Errorf("cannot create the memory store's folder: %s: %w; the worker host must make this mount path writable", root, err)
	}
	defer func() {
		if err != nil {
			// A half-downloaded folder self-destructs.
			_ = created.Destroy()
		}
	}()
	files, err := parent.EnsureRoot(filepath.Base(root))
	if err != nil {
		return err
	}
	realRoot, err := securefs.ResolveTrusted(root)
	if err != nil {
		return err
	}
	store := &attachedStore{
		memoryStoreID:   resource.MemoryStoreID,
		root:            root,
		created:         created,
		files:           s.openFiles(files),
		realRoot:        realRoot[0],
		readOnly:        resource.Access == anthropic.BetaManagedAgentsMemoryStoreResourceAccessReadOnly,
		hashes:          map[string]hashedFile{},
		baseline:        map[string]string{},
		refusedSHAs:     map[string]string{},
		uploadErrors:    map[fileContent]string{},
		ids:             map[string]string{},
		pendingDeletes:  map[string]time.Time{},
		toRestore:       map[string]bool{},
		sentSHAs:        map[string][]string{},
		shasBeforeWrite: map[string]string{},
	}
	if err := s.stampAndPull(ctx, store, s.reqOpts); err != nil {
		return err
	}
	s.log.Info("downloaded memories",
		slog.Int("count", len(store.baseline)),
		slog.String("memory_store_id", store.memoryStoreID),
		slog.String("dir", store.root))
	s.stores = append(s.stores, store)
	s.publishSavedState()
	return nil
}

func (s *SessionMemoryStores) endTurn() {
	s.publishSavedState()
	s.turn.Release(1)
}

func (s *SessionMemoryStores) scanMarker(store *attachedStore) (markerScan, error) {
	// Only a scan that starts after a stop can show that a file is back.
	store.noteMissingAtStops()
	local, err := s.hashFiles(store)
	if err != nil {
		return markerScan{}, err
	}
	for rel := range local {
		delete(store.toRestore, rel)
	}
	marker, hasMarker := local[MarkerPath]
	maps.DeleteFunc(local, func(rel, _ string) bool { return isMarker(rel) })
	if hasMarker && marker == markerSHA(store.memoryStoreID) {
		return markerScan{files: local, markerOK: true}, nil
	}
	reason := "the marker file is gone"
	if hasMarker {
		reason = "the marker file does not match this store"
	}
	return markerScan{files: local, markerOK: false, distrustReason: reason}, nil
}

// rebuild rebuilds a destroyed folder from the server; sends no deletes, no uploads.
func (s *SessionMemoryStores) rebuild(ctx context.Context, store *attachedStore, reason string) error {
	s.log.Warn(reason+"; re-downloading the memory store folder instead of syncing",
		slog.String("root", store.root),
		slog.String("memory_store_id", store.memoryStoreID))
	parent, err := s.parentOf(store.root)
	if err == nil {
		_, err = parent.EnsureRoot(filepath.Base(store.root))
	}
	if err != nil {
		return err
	}
	return s.stampAndPull(ctx, store, s.timedReqOpts)
}

// listAndSettle lists the store by path. An upload whose response never arrived enters the baseline
// if the store has it. If writeFile sent it and the file has not changed since, the file is older and
// must be pulled over, so the record stays.
func (s *SessionMemoryStores) listAndSettle(ctx context.Context, store *attachedStore) (map[string]anthropic.BetaManagedAgentsMemory, error) {
	remote := map[string]anthropic.BetaManagedAgentsMemory{}
	ids := map[string]string{}
	for item, err := range s.listMemories(ctx, store.memoryStoreID, anthropic.BetaManagedAgentsMemoryViewBasic, s.timedReqOpts) {
		if err != nil {
			return nil, err
		}
		rel := strings.TrimLeft(item.Path, "/")
		remote[rel], ids[rel] = item, item.ID
	}
	store.ids = ids
	for rel, shas := range store.sentSHAs {
		if listed, ok := remote[rel]; ok && slices.Contains(shas, listed.ContentSha256) {
			if before, written := store.shasBeforeWrite[rel]; written {
				if sha, _ := hashFile(store.files, rel); sha == "" || sha == before {
					continue
				}
			}
			store.baseline[rel] = listed.ContentSha256
		}
		delete(store.sentSHAs, rel)
		delete(store.shasBeforeWrite, rel)
	}
	return remote, nil
}

// stampAndPull writes the trust marker, then pulls every remote memory;
// pushes nothing. The baseline is rebuilt from only the writes that
// succeed, so it never holds a file that isn't on disk. Every memory is
// needed here, so the listing carries the content — pages cost far fewer
// round-trips than a request per memory.
func (s *SessionMemoryStores) stampAndPull(ctx context.Context, store *attachedStore, reqOpts []option.RequestOption) error {
	store.baseline = map[string]string{}
	clear(store.sentSHAs)
	clear(store.toRestore)
	clear(store.pendingDeletes) // earlier absence observations no longer describe this disk
	marker := fmt.Appendf(nil, "version %d\n%s", markerVersion, store.memoryStoreID)
	if err := store.files.Write(MarkerPath, securefs.Bytes(marker), securefs.ReplaceExisting); err != nil {
		return err
	}
	for item, err := range s.listMemories(ctx, store.memoryStoreID, anthropic.BetaManagedAgentsMemoryViewFull, reqOpts) {
		if err != nil {
			return err
		}
		rel := strings.TrimLeft(item.Path, "/")
		store.ids[rel] = item.ID
		if s.write(store, rel, item.Content) {
			store.baseline[rel] = item.ContentSha256
		}
	}
	return nil
}

// listMemories iterates the store's memories at the largest page size the
// view allows — basic (shas, no content) at [listPageSize], full at
// [fullListPageSize]. Prefix rollups and the marker path are skipped.
func (s *SessionMemoryStores) listMemories(ctx context.Context, memoryStoreID string, view anthropic.BetaManagedAgentsMemoryView, reqOpts []option.RequestOption) iter.Seq2[anthropic.BetaManagedAgentsMemory, error] {
	limit := int64(listPageSize)
	if view == anthropic.BetaManagedAgentsMemoryViewFull {
		limit = fullListPageSize
	}
	return func(yield func(anthropic.BetaManagedAgentsMemory, error) bool) {
		pager := s.client.Beta.MemoryStores.Memories.ListAutoPaging(ctx, memoryStoreID,
			anthropic.BetaMemoryStoreMemoryListParams{View: view, Limit: param.NewOpt(limit)}, reqOpts...)
		for pager.Next() {
			item := pager.Current()
			if item.Type != "memory" {
				continue
			}
			if isMarker(item.Path) {
				s.log.Warn("the server listed the reserved marker path; skipping",
					slog.String("path", item.Path), slog.String("memory_store_id", memoryStoreID))
				continue
			}
			if !yield(item.AsMemory(), nil) {
				return
			}
		}
		if err := pager.Err(); err != nil {
			yield(anthropic.BetaManagedAgentsMemory{}, err)
		}
	}
}

// Cleanup is the teardown, run once the session's tools are closed: the
// last full sync when the session ended cleanly, a flush of unsynced
// writes always, then the folders are removed. Each network step gets its
// own [MemoryFlushTimeout]-bounded context — the session context may
// already be cancelled — and a step that hits the bound logs a warning.
func (s *SessionMemoryStores) Cleanup(cleanEnd bool) {
	s.cleanup(context.Background(), cleanEnd)
}

func (s *SessionMemoryStores) cleanup(parent context.Context, cleanEnd bool) {
	parent = context.WithoutCancel(parent)
	if cleanEnd {
		ctx, cancel := context.WithTimeout(parent, MemoryFlushTimeout)
		s.Finish(ctx)
		if ctx.Err() != nil {
			s.log.Warn(fmt.Sprintf("final memory sync cut off after %s; the flush that follows still uploads changed files",
				MemoryFlushTimeout))
		}
		cancel()
	}
	// A fresh bound of its own even after Finish: Finish may have hit its
	// bound or swallowed a failure, and after a clean Finish the flush
	// finds nothing dirty and makes no network calls.
	ctx, cancel := context.WithTimeout(parent, MemoryFlushTimeout)
	s.FlushWrites(ctx)
	if ctx.Err() != nil {
		s.log.Warn(fmt.Sprintf("memory flush cut off after %s; changed files it had not uploaded yet are not saved",
			MemoryFlushTimeout))
	}
	cancel()
	s.Dispose()
}

// Finish is the session's last sync — call once, at a clean end. Server
// deletes skip the [DeleteCorroborationWindow] wait. Panics if called twice.
func (s *SessionMemoryStores) Finish(ctx context.Context) {
	if s.finished {
		panic("Finish() was already called: it is the session's last sync and runs once")
	}
	s.finished = true
	s.syncAll(ctx, true)
}

func (s *SessionMemoryStores) syncAll(ctx context.Context, final bool) {
	if s.turn.Acquire(ctx, 1) != nil {
		return
	}
	defer s.endTurn()
	var wg sync.WaitGroup
	for _, store := range s.stores {
		wg.Go(func() { s.syncStoreOrWarn(ctx, store, final) })
	}
	wg.Wait()
	s.lastSync = s.now()
}

func (s *SessionMemoryStores) syncStoreOrWarn(ctx context.Context, store *attachedStore, final bool) {
	if err := s.syncStore(ctx, store, final); err != nil && ctx.Err() == nil {
		s.log.Warn("memory sync failed",
			slog.String("memory_store_id", store.memoryStoreID), slog.Any("error", err))
	}
}

// SyncIfDue runs one sync when the interval has elapsed since the last.
// Never returns an error — a store that fails is logged and the rest
// continue.
func (s *SessionMemoryStores) SyncIfDue(ctx context.Context) {
	if !s.syncSoon.Swap(false) && s.now().Sub(s.lastSync) < s.syncInterval {
		return
	}
	s.syncAll(ctx, false)
}

// keepMissing makes the next sync restore the files that are missing now, because
// a stopped tool can leave a move half done. It may be called during a sync.
func (s *SessionMemoryStores) keepMissing() {
	for _, store := range s.stores {
		onDisk, _ := s.hashFiles(store)
		store.mu.Lock()
		store.onDiskAtStops = append(store.onDiskAtStops, onDisk)
		store.mu.Unlock()
	}
}

// noteMissingAtStops must come before a pass adds files to the baseline.
func (store *attachedStore) noteMissingAtStops() {
	store.mu.Lock()
	defer store.mu.Unlock()
	for _, onDisk := range store.onDiskAtStops {
		for _, synced := range []iter.Seq[string]{maps.Keys(store.baseline), maps.Keys(store.sentSHAs)} {
			for rel := range synced {
				store.toRestore[rel] = store.toRestore[rel] || onDisk[rel] == ""
			}
		}
	}
	store.onDiskAtStops = nil
}

func (s *SessionMemoryStores) writeFile(ctx context.Context, path, content string, replacing *string) (bool, error) {
	var rel string
	holder := slices.IndexFunc(s.stores, func(store *attachedStore) bool {
		var isInside bool
		rel, isInside = relativePath(store.realRoot, path)
		return isInside && !store.readOnly
	})
	if holder < 0 {
		for _, store := range s.stores {
			_, isInside := relativePath(store.realRoot, path)
			if _, isSimilar := relativePath(fold(store.realRoot), fold(path)); isSimilar && !isInside {
				return true, notSaved("the path of this memory folder is " + store.root + ".")
			}
		}
		return false, nil
	}
	store, rel := s.stores[holder], filepath.ToSlash(rel)

	ctx, cancel := context.WithTimeout(ctx, MemoryFlushTimeout)
	defer cancel()
	err := s.turn.Acquire(ctx, 1)
	if err == nil {
		defer s.endTurn()
		err = s.save(ctx, store, rel, content, replacing)
	}

	switch {
	case err == nil, errors.As(err, new(memoryWriteError)):
		return true, err
	case errors.As(err, new(*securefs.Error)):
		return true, notSaved(err.Error())
	}

	s.log.Warn("failed to save memory",
		slog.String("path", rel), slog.String("memory_store_id", store.memoryStoreID), slog.Any("error", err))
	var apiErr *anthropic.Error
	deadline, _ := ctx.Deadline()
	switch {
	case isStatus(err, 409):
		s.syncStoreOrWarn(ctx, store, false)
		return true, notSaved(apiMessage(err) + ". Read the file again before you retry.")
	case errors.As(err, &apiErr) && apiErr.StatusCode < 500:
		return true, notSaved(apiMessage(err))
	case time.Until(deadline) <= 0:
		return true, notConfirmed(fmt.Sprintf("no answer within %g seconds", MemoryFlushTimeout.Seconds()))
	default:
		return true, notConfirmed(apiMessage(err))
	}
}

func relativePath(folder, path string) (string, bool) {
	rel, err := filepath.Rel(folder, path)
	return rel, err == nil && filepath.IsLocal(rel)
}

// pathOnDisk returns rel as the folder lists it. A disk can find a file under other spellings too.
func pathOnDisk(files storeFiles, rel string) (string, error) {
	onDisk := ""
	for name := range strings.SplitSeq(rel, "/") {
		dir, wanted := onDisk, path.Join(onDisk, name)
		onDisk = wanted
		if _, found, err := files.Stat(wanted); err != nil {
			return "", err
		} else if !found {
			continue
		}
		entries, err := list(files, dir)
		if err != nil {
			return "", err
		}
		if !slices.ContainsFunc(entries, func(entry securefs.Entry) bool { return entry.Path == wanted }) {
			i := slices.IndexFunc(entries, func(entry securefs.Entry) bool { return fold(entry.Path) == fold(wanted) })
			if i >= 0 {
				onDisk = entries[i].Path
			}
		}
	}
	return onDisk, nil
}

func (s *SessionMemoryStores) save(ctx context.Context, store *attachedStore, rel, content string, replacing *string) error {
	if _, synced := store.baseline[rel]; !synced {
		var err error
		if rel, err = pathOnDisk(store.files, rel); err != nil {
			return err
		}
	}
	if isMarker(rel) {
		return notSaved("this file marks the folder as a memory store.")
	}
	if marker, err := hashFile(store.files, MarkerPath); err != nil {
		return err
	} else if marker != markerSHA(store.memoryStoreID) {
		return notSaved("the folder cannot sync without its original " + MarkerPath + " file.")
	}
	// Or the store would save a path that is below a file on disk.
	if _, err := store.files.PathForSubprocess(rel); err != nil && !errors.Is(err, securefs.NotFound) {
		return err
	}
	onDisk, err := hashFile(store.files, rel)
	if err != nil {
		return err
	}
	if replacing != nil && onDisk != contentSHA(*replacing) {
		return notSaved("the file changed in the meantime. Read it again before you retry.")
	}
	// The request would replace the invalid bytes, so the store would save other content.
	if !utf8.ValidString(content) {
		return notSaved(notUTF8)
	}
	if _, unsettled := store.sentSHAs[rel]; unsettled {
		if _, err := s.listAndSettle(ctx, store); err != nil {
			return err
		}
	}
	store.noteMissingAtStops()

	existing := store.lastSynced(rel)
	store.shasBeforeWrite[rel] = onDisk
	sha, err := s.send(ctx, store, rel, content, existing)
	if existing != nil && isStatus(err, 404) {
		sha, err = s.send(ctx, store, rel, content, nil)
	}
	if isStatus(err, 409) {
		// The client's retry of an upload that was saved gets a 409 too.
		remote, listErr := s.listAndSettle(ctx, store)
		if listErr != nil {
			return listErr
		}
		if sha = contentSHA(content); remote[rel].ContentSha256 == sha {
			err = nil
		}
	}
	if err != nil {
		return err
	}
	if !s.write(store, rel, content) {
		// The next sync pulls what the store saved, unless the file has changed by then.
		store.sentSHAs[rel] = []string{sha}
		return memoryWriteError("the memory store saved this, but the file could not be written.")
	}
	store.baseline[rel] = sha
	delete(store.sentSHAs, rel)
	return nil
}

// apiMessage leaves out the URL and the address that a network error names, because the agent reads it.
func apiMessage(err error) string {
	var apiErr *anthropic.Error
	if !errors.As(err, &apiErr) {
		return "connection error"
	}
	return cmp.Or(apiErr.Message, fmt.Sprintf("status %d", apiErr.StatusCode))
}

// saveChangedFiles uploads the changed files, waiting at most uploadAfterCommandTimeout, and returns a note
// for the agent that lists the files that are still not saved, once for each content and reason.
func (s *SessionMemoryStores) saveChangedFiles(ctx context.Context) string {
	var before map[unsavedFile]bool
	if last := s.unsaved.Load(); last != nil {
		before = *last
	}
	unsaved := s.findUnsaved()
	// A file that was tried before and has not changed is left to the syncs.
	isNew := func(file unsavedFile) bool { _, tried := before[file]; return !tried }
	if slices.ContainsFunc(unsaved, isNew) {
		uploadCtx, cancel := context.WithTimeout(ctx, uploadAfterCommandTimeout)
		defer cancel()
		if s.turn.Acquire(uploadCtx, 1) == nil {
			s.flush(uploadCtx, false)
			// Before the turn ends, because a running sync can make a saved file look unsaved.
			s.publishSavedState()
			unsaved = s.findUnsaved()
			s.turn.Release(1)
		}
	}

	var lines []string
	after, later := map[unsavedFile]bool{}, 0
	for _, file := range unsaved {
		after[file] = true
		switch {
		case before[file]:
		case len(lines) == maxFilesInNote:
			after[file] = false
			later++
		default:
			lines = append(lines, file.path+": "+cmp.Or(file.why, "not uploaded yet, and the upload will be tried again"))
		}
	}
	// The result of a call that was stopped can be dropped, so the next one lists the files again.
	if ctx.Err() == nil {
		s.unsaved.Store(&after)
	}
	if len(lines) == 0 {
		return ""
	}

	if later > 0 {
		lines = append(lines, fmt.Sprintf("and %d more files, which the next bash results list", later))
	}
	return "[These memory files are not saved, so each one is the only copy of its current content, including anything " +
		"you merged into it from files you deleted. That content is lost if the session ends first. Each line says why. " +
		"Fix what you can, for example by splitting a file that is too large. " +
		"A file is listed again only if it or its reason changes.\n" +
		strings.Join(lines, "\n") + "]"
}

// unsavedFile has no why if an upload can still save it.
type unsavedFile struct{ path, sha, why string }

func (s *SessionMemoryStores) findUnsaved() []unsavedFile {
	var unsaved []unsavedFile
	for _, store := range s.stores {
		saved := store.afterLastTurn.Load()
		files, err := s.hashFiles(store)
		if err != nil {
			unsaved = append(unsaved, unsavedFile{store.root, "", "the folder or a file in it cannot be read, so it cannot sync"})
			continue
		}

		for _, rel := range slices.Sorted(maps.Keys(files)) {
			if files[rel] == saved.baseline[rel] || isMarker(rel) {
				continue
			}
			why := saved.uploadErrors[fileContent{rel, files[rel]}]
			switch {
			case store.readOnly:
				why = "the memory store is read-only"
			case files[MarkerPath] != markerSHA(store.memoryStoreID):
				why = "the folder cannot sync without its original " + MarkerPath + " file"
			}
			unsaved = append(unsaved, unsavedFile{filepath.Join(store.root, rel), files[rel], why})
		}
	}
	return unsaved
}

// FlushWrites uploads new and changed files and does nothing else — no
// server deletes, no local removals, no pulls.
//
// For a session that went idle, and the shutdown rescue for one that ended on
// an error or cancel: best-effort, bounded by the caller, so an errored session can still
// lose edits. Each store uploads up to [uploadConcurrency] files at a
// time; a store cut off part-way logs how many changed files it had not
// uploaded. Read-only stores, refused files, files the server already
// holds, and folders that fail the marker check are skipped. Never
// returns an error.
func (s *SessionMemoryStores) FlushWrites(ctx context.Context) {
	if s.turn.Acquire(ctx, 1) != nil {
		return
	}
	defer s.endTurn()
	s.flush(ctx, true)
}

func (s *SessionMemoryStores) flush(ctx context.Context, alwaysList bool) {
	var wg sync.WaitGroup
	for _, store := range s.stores {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := s.flushStore(ctx, store, alwaysList); err != nil {
				s.log.Warn("memory flush failed",
					slog.String("memory_store_id", store.memoryStoreID), slog.Any("error", err))
			}
		}()
	}
	wg.Wait()
}

func (s *SessionMemoryStores) flushStore(ctx context.Context, store *attachedStore, alwaysList bool) error {
	if store.readOnly {
		return nil
	}
	scan, err := s.scanMarker(store)
	if err != nil {
		return err
	}
	if !scan.markerOK {
		s.log.Warn(scan.distrustReason+"; not uploading anything from the memory store folder",
			slog.String("root", store.root),
			slog.String("memory_store_id", store.memoryStoreID))
		return nil
	}
	dirty := map[string]string{}
	for rel, sha := range scan.files {
		// A path with an unsettled send counts even at its baseline sha: the
		// send may have landed, leaving the server ahead of the file.
		_, unsettled := store.sentSHAs[rel]
		if (sha != store.baseline[rel] || unsettled) && store.refusedSHAs[rel] != sha {
			dirty[rel] = sha
		}
	}
	if len(dirty) == 0 {
		return nil
	}
	unfinished := len(dirty)
	defer func() {
		if ctx.Err() != nil && unfinished > 0 {
			s.log.Warn(fmt.Sprintf("memory flush cut off part-way; %d of %d changed files had not finished uploading",
				unfinished, len(dirty)),
				slog.String("memory_store_id", store.memoryStoreID))
		}
	}()
	// Only a listing can tell whether an upload that failed was saved, or lost to another session.
	hasFailedUpload := func() bool {
		for rel := range dirty {
			if store.sentSHAs[rel] != nil {
				return true
			}
		}
		return false
	}
	mustList := alwaysList || hasFailedUpload()
	var remote map[string]anthropic.BetaManagedAgentsMemory
	if mustList {
		if remote, err = s.listAndSettle(ctx, store); err != nil {
			if ctx.Err() != nil {
				return nil // reported by the cut-off line, not as a failure
			}
			return err
		}
	}
	store.noteMissingAtStops()
	var uploads []pendingUpload
	for _, rel := range slices.Sorted(maps.Keys(dirty)) {
		localSHA := dirty[rel]
		baseSHA, hasBase := store.baseline[rel]
		var existing *anthropic.BetaManagedAgentsMemory
		if item, ok := remote[rel]; ok {
			existing = &item
		} else if !mustList {
			existing = store.lastSynced(rel)
		}
		if hasBase && localSHA == baseSHA {
			// Listed only for its unsettled send: the file has not changed since the last sync.
			continue
		}
		if existing != nil && existing.ContentSha256 == localSHA {
			store.baseline[rel] = localSHA
			continue
		}
		if existing != nil && (!hasBase || existing.ContentSha256 != baseSHA) {
			s.log.Warn("memory changed both locally and remotely; the flush leaves the remote version",
				slog.String("path", rel), slog.String("memory_store_id", store.memoryStoreID))
			store.noteUploadError(rel, localSHA, changedByAnotherSession)
			// The agent is told to wait for the next sync.
			s.syncSoon.Store(true)
			continue
		}
		uploads = append(uploads, pendingUpload{rel: rel, localSHA: localSHA, existing: existing})
	}
	unfinished = s.uploadAll(ctx, store, uploads)
	if !mustList && hasFailedUpload() && ctx.Err() == nil {
		return s.flushStore(ctx, store, true)
	}
	return nil
}

// Dispose removes every store directory that Download created. A folder
// that holds files but fails the marker check is kept — sync promised to
// leave it as found.
func (s *SessionMemoryStores) Dispose() {
	for _, store := range s.stores {
		scan, err := s.scanMarker(store)
		if err == nil && !scan.markerOK && len(scan.files) > 0 {
			s.log.Warn(scan.distrustReason+"; leaving the memory store folder on disk",
				slog.String("root", store.root),
				slog.String("memory_store_id", store.memoryStoreID))
			continue
		}
		if err == nil {
			err = store.created.Destroy()
		}
		if err != nil {
			s.log.Warn("failed to remove the memory store folder",
				slog.String("root", store.root),
				slog.String("memory_store_id", store.memoryStoreID), slog.Any("error", err))
			continue
		}
		s.log.Info("removed memory store dir",
			slog.String("dir", store.root), slog.String("memory_store_id", store.memoryStoreID))
	}
}

func (s *SessionMemoryStores) syncStore(ctx context.Context, store *attachedStore, final bool) error {
	scan, err := s.scanMarker(store)
	if err != nil {
		return err
	}
	local := scan.files
	if !scan.markerOK {
		if len(local) > 0 {
			s.log.Warn(scan.distrustReason+"; leaving the memory store folder as found and not syncing. "+
				"Delete it to recover — the server copy is intact.",
				slog.String("root", store.root),
				slog.String("memory_store_id", store.memoryStoreID))
			return nil
		}
		return s.rebuild(ctx, store, "the folder or its marker is gone")
	}
	remote, err := s.listAndSettle(ctx, store)
	if err != nil {
		return err
	}
	// A lone file vanishing is an ordinary deletion; two or more at once
	// with nothing left is a wiped folder — counted after settling, so an
	// upload that landed unheard counts.
	if len(local) == 0 && len(store.baseline) > 1 {
		return s.rebuild(ctx, store, "every memory file is gone at once")
	}
	store.noteMissingAtStops()

	deletes := &deletePass{
		mode:        s.syncDeletions,
		cap:         max(deleteCapFloor, min(deleteCapCeiling, len(store.baseline)/4)),
		waiveWindow: final,
	}
	var pulls []pendingPull
	// This sync uploads again what the store did not refuse.
	maps.DeleteFunc(store.uploadErrors, func(file fileContent, _ string) bool { return store.refusedSHAs[file.rel] != file.sha })
	for _, rel := range sortedKeyUnion(remote, local, store.baseline) {
		if ctx.Err() != nil {
			break
		}
		var remoteItem *anthropic.BetaManagedAgentsMemory
		if item, ok := remote[rel]; ok {
			remoteItem = &item
		}
		localSHA, localPresent := local[rel]
		baseSHA, hasBase := store.baseline[rel]
		if remoteItem == nil {
			delete(store.toRestore, rel)
		} else if !localPresent && store.toRestore[rel] {
			delete(store.pendingDeletes, rel)
			pulls = append(pulls, pendingPull{rel: rel, listed: *remoteItem})
			continue
		}
		var sha string
		var ok bool
		// Locally deleted, remotely unchanged: a candidate server delete.
		if !localPresent && hasBase && remoteItem != nil && remoteItem.ContentSha256 == baseSHA && !store.readOnly {
			sha, ok = s.corroboratedDelete(ctx, store, rel, remoteItem, baseSHA, deletes)
		} else {
			sha, ok = s.syncPath(ctx, store, rel, remoteItem, localSHA, localPresent, &pulls)
		}
		// Recorded at once, so that an interrupted sync keeps what it did.
		if ok {
			store.baseline[rel] = sha
		} else {
			delete(store.baseline, rel)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// The content pass: everything above moved only shas.
	s.pullAll(ctx, store, pulls)
	if deletes.suppressed > 0 {
		s.log.Debug("server deletes are disabled; locally deleted memories stay on the server",
			slog.Int("count", deletes.suppressed), slog.String("memory_store_id", store.memoryStoreID))
	}
	if deletes.capped > 0 {
		verb := "sent"
		if deletes.mode == MemorySyncDeletionsLogOnly {
			verb = "would send"
		}
		s.log.Warn(fmt.Sprintf("delete cap reached: %s %d deletes, held %d for later syncs",
			verb, deletes.attempted, deletes.capped),
			slog.String("memory_store_id", store.memoryStoreID))
	}
	return nil
}

// sortedKeyUnion returns the sorted union of the three maps' keys.
// Deterministic order keeps each store's logs and server traffic stable
// across runs (stores sync in parallel, so cross-store order is not).
func sortedKeyUnion(remote map[string]anthropic.BetaManagedAgentsMemory, local, base map[string]string) []string {
	keys := slices.Collect(maps.Keys(remote))
	keys = slices.AppendSeq(keys, maps.Keys(local))
	keys = slices.AppendSeq(keys, maps.Keys(base))
	slices.Sort(keys)
	return slices.Compact(keys)
}

// syncPath reconciles a single path and returns its entry in the next
// sync's baseline. The baseline advances only on a successful disk write
// or server call. A path that needs the remote content is appended to
// pulls and keeps its old baseline entry until the content pass writes it.
func (s *SessionMemoryStores) syncPath(ctx context.Context, store *attachedStore, rel string, remote *anthropic.BetaManagedAgentsMemory, localSHA string, localPresent bool, pulls *[]pendingPull) (string, bool) {
	baseSHA, hasBase := store.baseline[rel]
	if localPresent {
		delete(store.pendingDeletes, rel)
	}

	if remote == nil {
		if !localPresent {
			delete(store.pendingDeletes, rel)
			return "", false
		}
		if hasBase {
			if localSHA == baseSHA {
				fresh, onDisk := s.removeLocal(store, rel, baseSHA)
				if !onDisk {
					return "", false
				}
				if fresh == baseSHA {
					return baseSHA, true
				}
				localSHA = fresh
			}
			// The local edit is the only copy: fall through as a
			// local-only file (uploaded on a writable store, kept on a
			// read-only one).
			if store.readOnly {
				s.log.Warn("memory deleted remotely but edited locally; keeping the file, "+
					"which a read-only store cannot push",
					slog.String("path", rel), slog.String("memory_store_id", store.memoryStoreID))
			} else if store.refusedSHAs[rel] != localSHA {
				s.log.Info("memory deleted remotely but edited locally; re-creating it from the file",
					slog.String("path", rel), slog.String("memory_store_id", store.memoryStoreID))
			}
		}
		if store.readOnly {
			return "", false
		}
		if store.refusedSHAs[rel] == localSHA {
			return "", false // refused before, unchanged since
		}
		return s.upload(ctx, store, rel, localSHA, nil)
	}

	remoteSHA := remote.ContentSha256
	remoteChanged := !hasBase || remoteSHA != baseSHA
	locallyEdited := localPresent && (!hasBase || localSHA != baseSHA) && localSHA != remoteSHA
	// Read-only stores never push, so their local edits don't count.
	localChanged := !store.readOnly && locallyEdited

	if !localPresent && hasBase {
		// Only successful writes enter the baseline, so this file was
		// verifiably on disk and is now gone: a real local deletion.
		if remoteChanged {
			s.log.Warn("memory deleted locally but changed remotely; restoring the remote version",
				slog.String("path", rel), slog.String("memory_store_id", store.memoryStoreID))
			delete(store.pendingDeletes, rel)
			*pulls = append(*pulls, pendingPull{rel: rel, listed: *remote})
		}
		return baseSHA, true
	}

	switch {
	case remoteChanged:
		if localPresent && localSHA == remoteSHA {
			// The file already holds the remote bytes — adopt without a fetch.
			return remoteSHA, true
		}
		// Read-only stores too: overwriting a local edit deserves a trace.
		if locallyEdited {
			s.log.Warn("memory changed both locally and remotely; keeping the remote version",
				slog.String("path", rel), slog.String("memory_store_id", store.memoryStoreID))
		}
		*pulls = append(*pulls, pendingPull{rel: rel, listed: *remote})
		return baseSHA, hasBase
	case localChanged:
		if store.refusedSHAs[rel] == localSHA {
			return remoteSHA, true // refused before, unchanged since
		}
		if sha, ok := s.upload(ctx, store, rel, localSHA, remote); ok {
			return sha, true
		}
		return remoteSHA, true
	default:
		return remoteSHA, true
	}
}

// removeLocal removes the file for a memory the server no longer has, if
// it still holds expectSHA. Returns the file's sha after the call and
// whether it is still on disk: an edited file is left in place, and an
// I/O error is treated as still present so the next sync retries.
func (s *SessionMemoryStores) removeLocal(store *attachedStore, rel, expectSHA string) (freshSHA string, onDisk bool) {
	// The scan may be stale — re-read so a mid-sync edit isn't destroyed.
	fresh, err := hashFile(store.files, rel)
	if err != nil {
		// Dropping the entry would re-create the memory the server just deleted.
		return expectSHA, true
	}
	if fresh == "" {
		return "", false
	}
	if fresh != expectSHA {
		return fresh, true
	}
	if err := store.files.Remove(rel); err != nil {
		s.log.Warn("failed to remove memory deleted remotely",
			slog.String("path", rel), slog.String("memory_store_id", store.memoryStoreID), slog.Any("error", err))
		return expectSHA, true
	}
	return "", false
}

// write puts a memory's content on disk; false (and a warning) on failure.
func (s *SessionMemoryStores) write(store *attachedStore, rel, content string) bool {
	if err := writeAt(store.files, rel, content); err != nil {
		s.log.Warn("failed to write memory",
			slog.String("path", rel), slog.String("memory_store_id", store.memoryStoreID), slog.Any("error", err))
		return false
	}
	return true
}

func writeAt(files storeFiles, rel, content string) error {
	folder, err := files.PathForSubprocess("")
	if err != nil {
		return err
	}
	// Through a link or a "..", this would overwrite another memory's file.
	errElsewhere := fmt.Errorf("the path %q leads to another file", rel)
	if path.Clean(rel) != rel {
		return errElsewhere
	}
	names := strings.Split(rel, "/")
	for i := range names {
		at := strings.Join(names[:i+1], "/")
		found, err := files.PathForSubprocess(at)
		if err == nil && found.Value() != folder.Value()+string(filepath.Separator)+filepath.FromSlash(at) {
			return errElsewhere
		}
		if err == nil {
			continue
		}
		// Nothing is there, or a link to nothing, which RefuseExisting does not follow as the last name.
		if at != rel {
			siblings, err := list(files, path.Dir(at))
			if err != nil || slices.ContainsFunc(siblings, func(entry securefs.Entry) bool { return entry.Path == at }) {
				return cmp.Or(err, errElsewhere)
			}
		}
		return files.Write(rel, securefs.Bytes([]byte(content)), securefs.RefuseExisting)
	}
	return files.Write(rel, securefs.Bytes([]byte(content)), securefs.ReplaceExisting)
}

func list(files storeFiles, dir string) (entries []securefs.Entry, err error) {
	err = files.Walk(dir, securefs.SkipUnlistableNames, securefs.NoLimit(), securefs.AtMost(1), func(entry securefs.Entry) error {
		entries = append(entries, entry)
		return nil
	})
	return entries, err
}

// hashFiles returns {rel path → sha} of every file, and none when the folder is gone. Links are no files.
func (s *SessionMemoryStores) hashFiles(store *attachedStore) (map[string]string, error) {
	store.hashMu.Lock()
	defer store.hashMu.Unlock()
	// Disks stamp times with coarse clocks, so a later change could get the same ones.
	oldEnough := s.now().Add(-2 * time.Second).UnixNano()
	shas := map[string]string{}
	err := store.files.Walk("", securefs.SkipUnlistableNames, securefs.NoLimit(), securefs.NoLimit(), func(entry securefs.Entry) error {
		if entry.Kind != securefs.KindFile {
			return nil
		}
		hashed := store.hashes[entry.Path]
		if hashed.stat != entry.Stat {
			sha, err := hashFile(store.files, entry.Path)
			if sha == "" || err != nil {
				return err
			}
			hashed = hashedFile{entry.Stat, sha}
		}
		shas[entry.Path] = hashed.sha
		if entry.CtimeNs < oldEnough {
			store.hashes[entry.Path] = hashed
		}
		return nil
	})
	if errors.Is(err, securefs.NotFound) {
		err = nil
	}
	return shas, err
}

// hashFile returns one file's sha, and "" when it is absent.
func hashFile(files storeFiles, rel string) (sha string, err error) {
	_, err = files.ReadStream(rel, func(file securefs.File) error {
		digest := sha256.New()
		_, err := io.Copy(digest, file)
		sha = hex.EncodeToString(digest.Sum(nil))
		return err
	})
	if err != nil {
		return "", err
	}
	return sha, nil
}

// pullAll fetches and writes the given memories, [fetchConcurrency] at a
// time — the sync's content pass. The listing carried no content, so each
// memory is fetched individually and written as it arrives. On success the
// path's baseline advances; on a failed fetch or write the old entry stays
// and the next sync retries. A 404 means the memory was deleted after the
// listing — the next sync reconciles it.
func (s *SessionMemoryStores) pullAll(ctx context.Context, store *attachedStore, pulls []pendingPull) {
	if len(pulls) == 0 {
		return
	}
	var g errgroup.Group
	g.SetLimit(fetchConcurrency)
	for _, p := range pulls {
		g.Go(func() error {
			// The write stays inside the limited goroutine so a slow disk
			// cannot let fetched bodies pile up beyond the concurrency bound.
			item, err := s.client.Beta.MemoryStores.Memories.Get(ctx, p.listed.ID,
				anthropic.BetaMemoryStoreMemoryGetParams{
					MemoryStoreID: store.memoryStoreID,
					View:          anthropic.BetaManagedAgentsMemoryViewFull,
				}, s.timedReqOpts...)
			if err != nil {
				if !isStatus(err, 404) {
					s.log.Warn("failed to fetch memory content",
						slog.String("path", p.rel), slog.String("memory_store_id", store.memoryStoreID), slog.Any("error", err))
				}
				return nil
			}
			if s.write(store, p.rel, item.Content) {
				store.mu.Lock()
				store.baseline[p.rel] = item.ContentSha256
				delete(store.toRestore, p.rel)
				store.mu.Unlock()
			}
			return nil
		})
	}
	_ = g.Wait()
}

// uploadAll pushes the given files, [uploadConcurrency] at a time — the
// flush's send pass — and returns how many had not finished when ctx was
// done. A finished upload advances the path's baseline; one that failed on
// its own is settled too (upload logged it); none starts once ctx is done.
func (s *SessionMemoryStores) uploadAll(ctx context.Context, store *attachedStore, uploads []pendingUpload) int {
	unfinished := len(uploads)
	var g errgroup.Group
	g.SetLimit(uploadConcurrency)
	for _, u := range uploads {
		g.Go(func() error {
			if ctx.Err() != nil {
				return nil
			}
			sha, ok := s.upload(ctx, store, u.rel, u.localSHA, u.existing)
			if !ok && ctx.Err() != nil {
				return nil
			}
			store.mu.Lock()
			defer store.mu.Unlock()
			unfinished--
			if ok {
				store.baseline[u.rel] = sha
			}
			return nil
		})
	}
	_ = g.Wait()
	return unfinished
}

// writeContext ends at the deadline of ctx, and not on its cancellation. A cancelled request
// can still be saved after the next listing, and would then read as a remote edit.
func writeContext(ctx context.Context) (context.Context, context.CancelFunc) {
	writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), MemoryFlushTimeout)
	stop := context.AfterFunc(ctx, func() {
		if deadline, ok := ctx.Deadline(); ok {
			time.AfterFunc(time.Until(deadline), cancel)
		}
	})
	return writeCtx, func() { stop(); cancel() }
}

// upload pushes one local file. On failure the path stays out of the
// baseline, so the next pass retries.
//
// A refusal the server would repeat (400/413, the utf-8 gate) enters
// refusedSHAs: warned once, retried only after the file changes.
func (s *SessionMemoryStores) upload(ctx context.Context, store *attachedStore, rel, localSHA string, existing *anthropic.BetaManagedAgentsMemory) (string, bool) {
	data, found, err := store.files.Read(rel, securefs.NoLimit())
	if err != nil {
		s.log.Warn("failed to upload memory",
			slog.String("path", rel), slog.String("memory_store_id", store.memoryStoreID), slog.Any("error", err))
		return "", false
	}
	if !found {
		// The file vanished since the scan; the next sync sees the deletion.
		return "", false
	}
	if !utf8.Valid(data) {
		// The same bytes would be refused again.
		store.noteUploadError(rel, localSHA, notUTF8)
		store.mu.Lock()
		store.refusedSHAs[rel] = localSHA
		store.mu.Unlock()
		s.log.Warn("the server rejected this memory file, so it stays un-synced until its content changes",
			slog.String("path", rel), slog.String("memory_store_id", store.memoryStoreID), slog.String("rejection", notUTF8))
		return "", false
	}
	store.mu.Lock()
	delete(store.shasBeforeWrite, rel)
	store.mu.Unlock()
	sha, err := s.send(ctx, store, rel, string(data), existing)
	if err != nil {
		var apiErr *anthropic.Error
		if errors.As(err, &apiErr) && apiErr.StatusCode < 500 && !isStatus(err, 408) && !isStatus(err, 429) {
			store.noteUploadError(rel, localSHA, apiMessage(err))
		}
		switch {
		case ctx.Err() != nil:
			// The pass was cancelled or hit its bound — not this file's
			// failure, so no per-file line and no refusal recorded.
		case existing != nil && isStatus(err, 404):
			// Deleted remotely since the listing, so this file is now the only copy.
			return s.upload(ctx, store, rel, localSHA, nil)
		case existing != nil && isStatus(err, 409):
			// The precondition lost a race: the remote moved under us, so the
			// push is dropped. The local file is now stale — the next sync
			// sees remoteChanged and pulls the winner over it. A client retry
			// of an attempt that was saved ends here too, so the sent sha
			// stays for the next listing to tell the two apart.
			s.log.Warn("memory changed both locally and remotely; the upload was refused and "+
				"the local edit loses",
				slog.String("path", rel), slog.String("memory_store_id", store.memoryStoreID))
		case (isStatus(err, 400) || isStatus(err, 413)) && localSHA != "":
			// The same bytes would be refused again.
			store.mu.Lock()
			store.refusedSHAs[rel] = localSHA
			store.mu.Unlock()
			s.log.Warn("the server rejected this memory file, so it stays un-synced until its content changes",
				slog.String("path", rel), slog.String("memory_store_id", store.memoryStoreID), slog.Any("rejection", err))
		default:
			s.log.Warn("failed to upload memory",
				slog.String("path", rel), slog.String("memory_store_id", store.memoryStoreID), slog.Any("error", err))
		}
		return "", false
	}
	return sha, true
}

func (s *SessionMemoryStores) send(ctx context.Context, store *attachedStore, rel, content string, existing *anthropic.BetaManagedAgentsMemory) (string, error) {
	store.mu.Lock()
	unsettled := store.sentSHAs[rel]
	store.sentSHAs[rel] = append(slices.Clip(unsettled), contentSHA(content))
	store.mu.Unlock()
	writeCtx, cancel := writeContext(ctx)
	defer cancel()
	var item *anthropic.BetaManagedAgentsMemory
	var err error
	if existing == nil {
		item, err = s.client.Beta.MemoryStores.Memories.New(writeCtx, store.memoryStoreID,
			anthropic.BetaMemoryStoreMemoryNewParams{
				Path:    "/" + rel,
				Content: param.NewOpt(content),
			}, s.reqOpts...)
	} else {
		item, err = s.client.Beta.MemoryStores.Memories.Update(writeCtx, existing.ID,
			anthropic.BetaMemoryStoreMemoryUpdateParams{
				MemoryStoreID: store.memoryStoreID,
				Content:       param.NewOpt(content),
				Precondition: anthropic.BetaManagedAgentsPreconditionParam{
					ContentSha256: param.NewOpt(existing.ContentSha256),
				},
			}, s.reqOpts...)
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	if err != nil {
		if isStatus(err, 400) || isStatus(err, 413) {
			// An earlier upload may still have been saved.
			if store.sentSHAs[rel] = unsettled; len(unsettled) == 0 {
				delete(store.sentSHAs, rel)
			}
		}
		return "", err
	}
	delete(store.refusedSHAs, rel)
	delete(store.sentSHAs, rel)
	store.ids[rel] = item.ID
	return item.ContentSha256, nil
}

// corroboratedDelete records when the file was first seen absent and
// sends the server delete only after [DeleteCorroborationWindow], a fresh
// re-check that the file is still gone and the marker still intact,
// and the pass's cap.
func (s *SessionMemoryStores) corroboratedDelete(ctx context.Context, store *attachedStore, rel string, remote *anthropic.BetaManagedAgentsMemory, baseSHA string, deletes *deletePass) (string, bool) {
	if deletes.mode == MemorySyncDeletionsDisabled {
		deletes.suppressed++
		return baseSHA, true
	}
	if _, ok := store.pendingDeletes[rel]; !ok {
		store.pendingDeletes[rel] = s.now()
	}
	firstAbsent := store.pendingDeletes[rel]
	if !deletes.waiveWindow && s.now().Sub(firstAbsent) < DeleteCorroborationWindow {
		return baseSHA, true
	}
	// The folder may have been destroyed since this sync's own scan.
	markerNow, err := hashFile(store.files, MarkerPath)
	if err != nil || markerNow != markerSHA(store.memoryStoreID) {
		return baseSHA, true
	}
	fileNow, err := hashFile(store.files, rel)
	if err != nil {
		return baseSHA, true
	}
	if fileNow != "" {
		delete(store.pendingDeletes, rel)
		return baseSHA, true
	}
	if !deletes.takeSlot() {
		return baseSHA, true
	}
	if deletes.mode == MemorySyncDeletionsLogOnly {
		s.log.Info("log-only: sync would delete this memory on the server",
			slog.String("path", rel), slog.String("memory_store_id", store.memoryStoreID))
		return baseSHA, true
	}
	sha, ok := s.deleteRemote(ctx, store, rel, remote, baseSHA)
	if !ok {
		delete(store.pendingDeletes, rel)
	}
	return sha, ok
}

// deleteRemote propagates a local deletion, guarded by the last-synced
// content hash. A concurrent remote edit wins: the baseline entry is kept so
// the next sync restores the remote version instead of re-deleting.
func (s *SessionMemoryStores) deleteRemote(ctx context.Context, store *attachedStore, rel string, remote *anthropic.BetaManagedAgentsMemory, baseSHA string) (string, bool) {
	_, err := s.client.Beta.MemoryStores.Memories.Delete(ctx, remote.ID,
		anthropic.BetaMemoryStoreMemoryDeleteParams{
			MemoryStoreID:         store.memoryStoreID,
			ExpectedContentSha256: param.NewOpt(baseSHA),
		}, s.timedReqOpts...)
	if err != nil {
		switch {
		case isStatus(err, 404):
			return "", false // already gone remotely too
		case isStatus(err, 409), isStatus(err, 412):
			s.log.Warn("memory deleted locally but changed remotely; keeping the remote version",
				slog.String("path", rel), slog.String("memory_store_id", store.memoryStoreID))
		default:
			s.log.Warn("failed to delete memory",
				slog.String("path", rel), slog.String("memory_store_id", store.memoryStoreID), slog.Any("error", err))
		}
		return baseSHA, true
	}
	s.log.Info("propagated local deletion",
		slog.String("path", rel), slog.String("memory_store_id", store.memoryStoreID))
	return "", false
}
