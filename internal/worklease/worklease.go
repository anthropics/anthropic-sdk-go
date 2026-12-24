// Package worklease carries the lease on a work item from
// lib/environments.EnvironmentWorker to anthropic.SessionToolRunner and its tools.
package worklease

import (
	"context"
	"time"
)

// Lease is what a SessionToolRunner and its tools share with the worker that holds the lease.
type Lease struct {
	// TTL is the retry window for the results of a runner that is stopping.
	TTL func() time.Duration
	// UntilLost is canceled once another worker may hold the item, which runs unanswered calls again.
	UntilLost context.Context
	// Idle gets a value, unless it is full, when the session goes idle with no call running.
	Idle chan<- struct{}
	// ToolStopped is called when a tool was stopped or timed out, before its result is posted.
	ToolStopped func()
	// WriteMemoryFile saves content to the memory store whose folder holds path, and then writes the file.
	// If replacing is not nil, the file must still have that text. It returns false and does nothing
	// if no writable store's folder holds path.
	WriteMemoryFile func(ctx context.Context, path, content string, replacing *string) (bool, error)
	// SaveMemoryFiles uploads the changed memory files, and returns a note for the agent that lists those that are still not saved.
	SaveMemoryFiles func(ctx context.Context) string
}

type ctxKey struct{}

// NewContext returns a child of ctx carrying lease.
func NewContext(ctx context.Context, lease Lease) context.Context {
	return context.WithValue(ctx, ctxKey{}, lease)
}

// FromContext returns the Lease carried by ctx, if any.
func FromContext(ctx context.Context) (Lease, bool) {
	lease, ok := ctx.Value(ctxKey{}).(Lease)
	return lease, ok
}
