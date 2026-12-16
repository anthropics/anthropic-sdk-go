package auth

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"
)

type observingContext struct {
	context.Context
	doneCalled chan struct{}
	once        sync.Once
}

func (ctx *observingContext) Done() <-chan struct{} {
	ctx.once.Do(func() { close(ctx.doneCalled) })
	return ctx.Context.Done()
}

func TestTokenCache_CanceledFetcherDoesNotFailWaiters(t *testing.T) {
	const baseURL = "https://example.com"

	providerStarted := make(chan context.Context, 1)
	releaseProvider := make(chan struct{})
	cache := newTestCache(func(ctx context.Context, _ string, _ func(*http.Request) (*http.Response, error)) (*AccessToken, error) {
		providerStarted <- ctx
		select {
		case <-releaseProvider:
			return &AccessToken{Token: "shared-token"}, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	})

	fetcherCtx, cancelFetcher := context.WithCancel(context.Background())
	fetcherResult := make(chan error, 1)
	go func() {
		_, err := cache.Token(fetcherCtx, baseURL)
		fetcherResult <- err
	}()

	var providerCtx context.Context
	select {
	case providerCtx = <-providerStarted:
	case <-time.After(time.Second):
		t.Fatal("token provider did not start")
	}
	if _, ok := providerCtx.Deadline(); !ok {
		t.Fatal("shared token fetch should have its own bounded deadline")
	}

	waiterCtx := &observingContext{
		Context:    context.Background(),
		doneCalled: make(chan struct{}),
	}
	type tokenResult struct {
		token string
		err   error
	}
	waiterResult := make(chan tokenResult, 1)
	go func() {
		token, err := cache.Token(waiterCtx, baseURL)
		waiterResult <- tokenResult{token: token, err: err}
	}()

	select {
	case <-waiterCtx.doneCalled:
	case <-time.After(time.Second):
		t.Fatal("second caller did not begin waiting for the shared refresh")
	}

	cancelFetcher()
	select {
	case err := <-fetcherResult:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("fetching caller got %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("canceled caller did not stop waiting promptly")
	}

	if err := providerCtx.Err(); err != nil {
		t.Fatalf("initiating caller cancellation reached shared provider: %v", err)
	}

	close(releaseProvider)
	select {
	case result := <-waiterResult:
		if result.err != nil {
			t.Fatalf("waiting caller got unexpected error: %v", result.err)
		}
		if result.token != "shared-token" {
			t.Fatalf("waiting caller got %q, want %q", result.token, "shared-token")
		}
	case <-time.After(time.Second):
		t.Fatal("waiting caller did not receive the shared token")
	}
}
