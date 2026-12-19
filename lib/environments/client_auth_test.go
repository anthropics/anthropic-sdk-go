package environments_test

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	anthropicaws "github.com/anthropics/anthropic-sdk-go/v2/aws"
	"github.com/anthropics/anthropic-sdk-go/v2/lib/environments"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/stretchr/testify/require"
)

func TestClientAuthUsesAWSClient(t *testing.T) {
	const (
		environmentID = "env_test"
		workID        = "work_test"
		sessionID     = "sesn_test"
		poll          = "/v1/environments/env_test/work/poll"
		ack           = "/v1/environments/env_test/work/work_test/ack"
		heartbeat     = "/v1/environments/env_test/work/work_test/heartbeat"
		stop          = "/v1/environments/env_test/work/work_test/stop"
		session       = "/v1/sessions/sesn_test"
	)
	secret := base64.RawURLEncoding.EncodeToString([]byte(`{"sessions_token":"ignored-test-token"}`))
	log := slog.New(slog.DiscardHandler)

	for _, auth := range []string{"api-key", "sigv4"} {
		for _, helper := range []string{"poller", "poller-unauthorized-stop", "run", "handle-item", "handle-item-no-credentials"} {
			t.Run(auth+"/"+helper, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
				defer cancel()
				var mu sync.Mutex
				var paths []string
				polls := 0
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					mu.Lock()
					defer mu.Unlock()
					paths = append(paths, r.URL.Path)
					authHeader := r.Header.Get("Authorization")
					switch auth {
					case "api-key":
						if authHeader != "Bearer test-cloud-key" {
							t.Errorf("expected AWS API-key credential, got %q", authHeader)
						}
					case "sigv4":
						if !strings.HasPrefix(authHeader, "AWS4-HMAC-SHA256 Credential=test-access-key/") ||
							!strings.Contains(authHeader, "/aws-external-anthropic/aws4_request") {
							t.Errorf("expected AWS SigV4 credential, got %q", authHeader)
						}
					}
					if got := r.Header.Get("Anthropic-Workspace-ID"); got != "workspace_test" {
						t.Errorf("workspace = %q, want workspace_test", got)
					}
					if got := r.Header.Get("X-Trace-ID"); got != "test-trace" {
						t.Errorf("trace header = %q, want test-trace", got)
					}
					if !strings.Contains(r.Header.Get("X-Stainless-Helper"), "environments-") {
						t.Error("missing helper telemetry")
					}
					w.Header().Set("Content-Type", "application/json")
					switch r.URL.Path {
					case poll:
						polls++
						if polls == 1 {
							fmt.Fprintf(w, `{"id":%q,"environment_id":%q,"type":"work","state":"queued","secret":%q,"data":{"id":%q,"type":"session"}}`, workID, environmentID, secret, sessionID)
						} else {
							io.WriteString(w, "null")
						}
					case ack:
						io.WriteString(w, `{"id":"work_test","type":"work","state":"active"}`)
					case heartbeat:
						io.WriteString(w, `{"lease_extended":true,"state":"active","last_heartbeat":"2026-01-01T00:00:00Z","ttl_seconds":300}`)
					case session:
						io.WriteString(w, `{"id":"sesn_test","type":"session","status":"terminated","resources":[]}`)
					case stop:
						if helper == "poller-unauthorized-stop" {
							w.WriteHeader(http.StatusUnauthorized)
							io.WriteString(w, `{"type":"error","error":{"type":"authentication_error","message":"test refusal"}}`)
							return
						}
						io.WriteString(w, "{}")
						if helper == "run" {
							cancel()
						}
					default:
						t.Errorf("unexpected path %q", r.URL.Path)
						w.WriteHeader(http.StatusNotFound)
						io.WriteString(w, "{}")
					}
				}))
				defer server.Close()

				cfg := anthropicaws.ClientConfig{AWSRegion: "us-east-1", WorkspaceID: "workspace_test", BaseURL: server.URL}
				if auth == "api-key" {
					cfg.APIKey = "test-cloud-key"
				} else {
					cfg.AWSAccessKey, cfg.AWSSecretAccessKey = "test-access-key", "test-secret-key"
				}
				awsClient, err := anthropicaws.NewClient(ctx, cfg, option.WithMaxRetries(0))
				require.NoError(t, err)
				client := anthropic.NewClient(awsClient.Options...)
				reqOpts := []option.RequestOption{option.WithHeader("X-Trace-ID", "test-trace")}
				worker := environments.NewEnvironmentWorker(client, environments.EnvironmentWorkerOptions{
					EnvironmentID: environmentID, UseClientAuth: true, Workdir: t.TempDir(), RequestOptions: reqOpts, Logger: log,
				})

				var want []string
				switch helper {
				case "poller", "poller-unauthorized-stop":
					p := environments.NewWorkPoller(ctx, client, environments.WorkPollerOptions{
						EnvironmentID: environmentID, UseClientAuth: true, Drain: true, RequestOptions: reqOpts, Logger: log,
					})
					defer p.Close()
					require.True(t, p.Next(), "error: %v", p.Err())
					require.Equal(t, workID, p.Current().ID)
					require.False(t, p.Next())
					require.NoError(t, p.Err())
					want = []string{poll, ack, stop, poll}
				case "run":
					require.NoError(t, worker.Run(ctx))
					want = []string{poll, ack, heartbeat, session, stop}
				case "handle-item", "handle-item-no-credentials":
					item := environments.HandleItemOptions{WorkID: workID, EnvironmentID: environmentID, SessionID: sessionID}
					if helper == "handle-item" {
						item.EnvironmentKey = "ignored-environment-key"
						item.WorkSecret = secret
					} else {
						t.Setenv("ANTHROPIC_ENVIRONMENT_KEY", "")
						t.Setenv("ANTHROPIC_WORK_SECRET", "")
					}
					require.NoError(t, worker.HandleItem(ctx, item))
					want = []string{heartbeat, session, stop}
				}
				mu.Lock()
				defer mu.Unlock()
				require.Equal(t, want, paths)
			})
		}
	}
}

// An empty environment key must not silently fall back to the base client's
// credential. Preserve the legacy validation even when the client is configured.
func TestClientAuthRequiresExplicitOptIn(t *testing.T) {
	t.Setenv("ANTHROPIC_ENVIRONMENT_KEY", "")
	t.Setenv("ANTHROPIC_WORK_SECRET", "")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request without opt-in: %s", r.URL.Path)
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()
	client := anthropic.NewClient(option.WithoutEnvironmentDefaults(), option.WithAPIKey("test-cloud-key"), option.WithBaseURL(server.URL))
	poller := environments.NewWorkPoller(t.Context(), client, environments.WorkPollerOptions{EnvironmentID: "env_test"})
	defer poller.Close()
	require.False(t, poller.Next())
	require.ErrorContains(t, poller.Err(), "EnvironmentKey is required")
	worker := environments.NewEnvironmentWorker(client, environments.EnvironmentWorkerOptions{EnvironmentID: "env_test"})
	require.ErrorContains(t, worker.Run(t.Context()), "EnvironmentID and EnvironmentKey are required")
	require.ErrorContains(t, worker.HandleItem(t.Context(), environments.HandleItemOptions{
		WorkID: "work_test", EnvironmentID: "env_test", SessionID: "sesn_test",
	}), "environment_key is required")

	// Opting in changes only the key requirement, not the required IDs.
	poller = environments.NewWorkPoller(t.Context(), client, environments.WorkPollerOptions{UseClientAuth: true})
	defer poller.Close()
	require.False(t, poller.Next())
	require.ErrorContains(t, poller.Err(), "EnvironmentID is required")
	worker = environments.NewEnvironmentWorker(client, environments.EnvironmentWorkerOptions{UseClientAuth: true})
	require.ErrorContains(t, worker.Run(t.Context()), "EnvironmentID is required")
}
