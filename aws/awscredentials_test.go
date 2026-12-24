package aws

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	awssdk "github.com/aws/aws-sdk-go-v2/aws"

	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// countingProvider returns a new access key on each call, so a request's
// signature shows which call its credentials came from. With err set, each call fails.
type countingProvider struct {
	calls   int
	expired bool
	err     error
}

func (p *countingProvider) Retrieve(context.Context) (awssdk.Credentials, error) {
	p.calls++
	if p.err != nil {
		return awssdk.Credentials{}, p.err
	}
	return awssdk.Credentials{
		AccessKeyID:     fmt.Sprintf("provider-key-%d", p.calls),
		SecretAccessKey: "provider-secret",
		SessionToken:    fmt.Sprintf("provider-token-%d", p.calls),
		CanExpire:       p.expired,
		Expires:         time.Now().Add(-time.Minute),
	}, nil
}

// recordingTransport answers each request itself, so these tests open no connection.
type recordingTransport struct {
	requests []*http.Request
}

func (rt *recordingTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	rt.requests = append(rt.requests, r)
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{"id":"msg_test","type":"message","role":"assistant","content":[]}`)),
		Request:    r,
	}, nil
}

// signingKeys returns the access key ID each recorded request was signed with.
func (rt *recordingTransport) signingKeys() []string {
	var keys []string
	for _, r := range rt.requests {
		keys = append(keys, strings.Split(credentialScope(r), "/")[0])
	}
	return keys
}

// credentialScope returns the "key/date/region/service/aws4_request" part of r's signature.
func credentialScope(r *http.Request) string {
	_, after, _ := strings.Cut(r.Header.Get("Authorization"), "Credential=")
	scope, _, _ := strings.Cut(after, ",")
	return scope
}

// useCredentialProcess leaves a credential_process, in the default profile and in
// one named "process", as the only credentials in the environment. The returned
// function reports how many times the process has run.
func useCredentialProcess(t *testing.T) func() int {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the credential process is a shell script")
	}

	dir := t.TempDir()
	runs, script, config := filepath.Join(dir, "runs"), filepath.Join(dir, "credentials.sh"), filepath.Join(dir, "config")
	for path, content := range map[string]string{
		script: fmt.Sprintf("echo run >> '%s'\necho '%s'\n", runs, `{"Version":1,"AccessKeyId":"process-key","SecretAccessKey":"process-secret"}`),
		config: fmt.Sprintf("[default]\ncredential_process = sh '%[1]s'\n[profile process]\ncredential_process = sh '%[1]s'\n", script),
	} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	t.Setenv("AWS_CONFIG_FILE", config)
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(dir, "credentials"))
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")
	for _, name := range []string{
		"AWS_ACCESS_KEY_ID", "AWS_ACCESS_KEY", "AWS_SECRET_ACCESS_KEY", "AWS_SECRET_KEY", "AWS_SESSION_TOKEN",
		"AWS_PROFILE", "AWS_DEFAULT_PROFILE", "AWS_REGION", "AWS_DEFAULT_REGION",
		"AWS_WEB_IDENTITY_TOKEN_FILE", "AWS_ROLE_ARN", "AWS_CONTAINER_CREDENTIALS_RELATIVE_URI", "AWS_CONTAINER_CREDENTIALS_FULL_URI",
		"ANTHROPIC_AWS_API_KEY", "ANTHROPIC_AWS_WORKSPACE_ID", "ANTHROPIC_AWS_BASE_URL",
	} {
		t.Setenv(name, "")
	}

	return func() int {
		noted, _ := os.ReadFile(runs)
		return bytes.Count(noted, []byte("\n"))
	}
}

func newRecordedClient(t *testing.T, cfg ClientConfig) (*Client, *recordingTransport) {
	t.Helper()
	transport := &recordingTransport{}
	client, err := NewClient(context.Background(), cfg, option.WithHTTPClient(&http.Client{Transport: transport}))
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	return client, transport
}

func TestAWSCredentialsPrecedence(t *testing.T) {
	// NewClient gets the first key, so the request is signed with the second.
	const signed = "AWS4-HMAC-SHA256 Credential=provider-key-2"
	tests := []struct {
		name      string
		apiKeyEnv string
		cfg       ClientConfig
		wantAuth  string
		wantCalls int
	}{
		{name: "alone", wantAuth: signed, wantCalls: 2},
		{
			name:      "over static keys",
			cfg:       ClientConfig{AWSAccessKey: "static-key", AWSSecretAccessKey: "static-secret", AWSSessionToken: "static-token"},
			wantAuth:  signed,
			wantCalls: 2,
		},
		{name: "over a profile", cfg: ClientConfig{AWSProfile: "process"}, wantAuth: signed, wantCalls: 2},
		{name: "over the API key environment variable", apiKeyEnv: "env-api-key", wantAuth: signed, wantCalls: 2},
		{name: "under an API key", cfg: ClientConfig{APIKey: "my-api-key"}, wantAuth: "Bearer my-api-key"},
		{name: "under SkipAuth", cfg: ClientConfig{SkipAuth: true}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			processRuns := useCredentialProcess(t)
			t.Setenv("ANTHROPIC_AWS_API_KEY", tt.apiKeyEnv)

			provider := &countingProvider{}
			tt.cfg.AWSCredentials = provider
			tt.cfg.AWSRegion = "us-east-1"
			tt.cfg.WorkspaceID = "ws-123"
			client, transport := newRecordedClient(t, tt.cfg)
			sendTestRequest(t, client)

			headers := transport.requests[0].Header
			// What follows a signature's access key ID changes from run to run.
			if got, _, _ := strings.Cut(headers.Get("Authorization"), "/"); got != tt.wantAuth {
				t.Errorf("Authorization starts %q, want %q", got, tt.wantAuth)
			}
			wantToken := ""
			if tt.wantAuth == signed {
				wantToken = "provider-token-2"
			}
			if got := headers.Get("X-Amz-Security-Token"); got != wantToken {
				t.Errorf("X-Amz-Security-Token = %q, want %q", got, wantToken)
			}
			if provider.calls != tt.wantCalls {
				t.Errorf("provider was asked %d times, want %d", provider.calls, tt.wantCalls)
			}
			if got := processRuns(); got != 0 {
				t.Errorf("the default credential chain ran its credential_process %d times, want 0", got)
			}
		})
	}
}

func TestAWSCredentialsAreAskedBeforeEachRequest(t *testing.T) {
	cached := func(p awssdk.CredentialsProvider) awssdk.CredentialsProvider { return awssdk.NewCredentialsCache(p) }
	tests := []struct {
		name     string
		provider countingProvider
		wrap     func(awssdk.CredentialsProvider) awssdk.CredentialsProvider
		wantKeys []string
	}{
		{
			name:     "uncached provider",
			wrap:     func(p awssdk.CredentialsProvider) awssdk.CredentialsProvider { return p },
			wantKeys: []string{"provider-key-2", "provider-key-3"},
		},
		{name: "cached credentials", wrap: cached, wantKeys: []string{"provider-key-1", "provider-key-1"}},
		{
			name:     "cached credentials that have expired",
			provider: countingProvider{expired: true},
			wrap:     cached,
			wantKeys: []string{"provider-key-2", "provider-key-3"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useCredentialProcess(t)

			client, transport := newRecordedClient(t, ClientConfig{
				AWSCredentials: tt.wrap(&tt.provider),
				AWSRegion:      "us-east-1",
				WorkspaceID:    "ws-123",
			})
			if tt.provider.calls != 1 {
				t.Errorf("NewClient asked the provider %d times, want 1", tt.provider.calls)
			}
			sendTestRequest(t, client)
			sendTestRequest(t, client)

			if got := transport.signingKeys(); !slices.Equal(got, tt.wantKeys) {
				t.Errorf("requests were signed with %q, want %q", got, tt.wantKeys)
			}
		})
	}
}

func TestNewClientFailsWhenAWSCredentialsFail(t *testing.T) {
	useCredentialProcess(t)

	provider := &countingProvider{err: errors.New("login failed")}
	transport := &recordingTransport{}
	_, err := NewClient(context.Background(), ClientConfig{
		AWSCredentials: provider,
		AWSRegion:      "us-east-1",
		WorkspaceID:    "ws-123",
	}, option.WithHTTPClient(&http.Client{Transport: transport}))

	if !errors.Is(err, provider.err) {
		t.Errorf("NewClient returned %v, want an error that wraps %q", err, provider.err)
	}
	if provider.calls != 1 {
		t.Errorf("provider was asked %d times, want 1", provider.calls)
	}
	if got := len(transport.requests); got != 0 {
		t.Errorf("%d requests were sent, want 0", got)
	}
}

func TestAWSCredentialsRegion(t *testing.T) {
	tests := []struct {
		name       string
		env        string
		arg        string
		wantRegion string
	}{
		{name: "from the environment", env: "us-west-2", wantRegion: "us-west-2"},
		{name: "from the config", env: "us-west-2", arg: "eu-west-1", wantRegion: "eu-west-1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useCredentialProcess(t)
			t.Setenv("AWS_REGION", tt.env)

			client, transport := newRecordedClient(t, ClientConfig{
				AWSCredentials: &countingProvider{},
				AWSRegion:      tt.arg,
				WorkspaceID:    "ws-123",
			})
			sendTestRequest(t, client)

			r := transport.requests[0]
			if want := "aws-external-anthropic." + tt.wantRegion + ".api.aws"; r.URL.Host != want {
				t.Errorf("request host = %q, want %q", r.URL.Host, want)
			}
			if got, want := credentialScope(r), "/"+tt.wantRegion+"/"+defaultServiceName+"/aws4_request"; !strings.HasSuffix(got, want) {
				t.Errorf("credential scope = %q, want suffix %q", got, want)
			}
		})
	}

	t.Run("missing", func(t *testing.T) {
		useCredentialProcess(t)

		_, err := NewClient(context.Background(), ClientConfig{AWSCredentials: &countingProvider{}, WorkspaceID: "ws-123"})
		if err == nil || !strings.Contains(err.Error(), "no AWS region found") {
			t.Errorf("expected the missing region error, got %v", err)
		}
	})
}

func TestDefaultChainWithoutAWSCredentials(t *testing.T) {
	processRuns := useCredentialProcess(t)

	client, transport := newRecordedClient(t, ClientConfig{AWSRegion: "us-east-1", WorkspaceID: "ws-123"})
	sendTestRequest(t, client)
	sendTestRequest(t, client)

	if got, want := transport.signingKeys(), []string{"process-key", "process-key"}; !slices.Equal(got, want) {
		t.Errorf("requests were signed with %q, want %q", got, want)
	}
	if got := processRuns(); got != 1 {
		t.Errorf("the credential_process ran %d times, want 1", got)
	}
}
