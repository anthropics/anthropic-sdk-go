package vertex

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	sdkoption "github.com/anthropics/anthropic-sdk-go/v2/option"
)

func TestBaseURLForRegion(t *testing.T) {
	testCases := []struct {
		name        string
		region      string
		expectedURL string
	}{
		{
			name:        "global region",
			region:      "global",
			expectedURL: "https://aiplatform.googleapis.com/",
		},
		{
			name:        "us region",
			region:      "us",
			expectedURL: "https://aiplatform.us.rep.googleapis.com/",
		},
		{
			name:        "specific region",
			region:      "us-central1",
			expectedURL: "https://us-central1-aiplatform.googleapis.com/",
		},
		{
			name:        "eu region",
			region:      "eu",
			expectedURL: "https://aiplatform.eu.rep.googleapis.com/",
		},
		{
			name:        "specific european region",
			region:      "europe-west1",
			expectedURL: "https://europe-west1-aiplatform.googleapis.com/",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			creds := &google.Credentials{
				TokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "fake"}),
			}
			opt := WithCredentials(context.Background(), tc.region, "test-project", creds)

			cfg := &requestconfig.RequestConfig{Request: httptest.NewRequest(http.MethodPost, "/v1/messages", nil)}
			if err := opt.Apply(cfg); err != nil {
				t.Fatalf("Failed to apply option: %v", err)
			}

			if cfg.BaseURL.String() != tc.expectedURL {
				t.Errorf("Expected base URL %q, got %q", tc.expectedURL, cfg.BaseURL.String())
			}
		})
	}
}

func TestVertexURLEncoding(t *testing.T) {
	testCases := []struct {
		name         string
		model        string
		stream       bool
		expectedPath string
	}{
		{
			name:         "model name with version",
			model:        "claude-sonnet-4-5@20250929",
			expectedPath: "/v1/projects/test-project/locations/us-central1/publishers/anthropic/models/claude-sonnet-4-5@20250929:rawPredict",
		},
		{
			name:         "model name with slashes",
			model:        "../../x",
			expectedPath: "/v1/projects/test-project/locations/us-central1/publishers/anthropic/models/..%2F..%2Fx:rawPredict",
		},
		{
			name:         "model name with a semicolon",
			model:        "a;b",
			expectedPath: "/v1/projects/test-project/locations/us-central1/publishers/anthropic/models/a%3Bb:rawPredict",
		},
		{
			name:         "model name with a semicolon and streaming",
			model:        "a;b",
			stream:       true,
			expectedPath: "/v1/projects/test-project/locations/us-central1/publishers/anthropic/models/a%3Bb:streamRawPredict",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var wirePath string
			client := newUserProfileTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				wirePath = r.RequestURI
				w.Header().Set("Content-Type", "application/json")
				w.Write([]byte(`{}`))
			})

			params := anthropic.MessageNewParams{
				Model:     anthropic.Model(tc.model),
				MaxTokens: 1,
			}
			var err error
			if tc.stream {
				events := client.Messages.NewStreaming(context.Background(), params)
				for events.Next() {
				}
				err = events.Err()
			} else {
				_, err = client.Messages.New(context.Background(), params)
			}
			if err != nil {
				t.Fatalf("Request failed: %v", err)
			}

			if wirePath != tc.expectedPath {
				t.Errorf("Expected wire path %q, got %q", tc.expectedPath, wirePath)
			}
		})
	}
}

func TestVertexRefusesEmptyModel(t *testing.T) {
	for name, opt := range map[string]sdkoption.RequestOption{
		"empty model":          sdkoption.WithJSONSet("model", ""),
		"null model":           sdkoption.WithJSONSet("model", nil),
		"no model in the body": sdkoption.WithJSONDel("model"),
	} {
		for _, stream := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, stream %t", name, stream), func(t *testing.T) {
				var wirePath string
				client := newUserProfileTestClient(t, func(w http.ResponseWriter, r *http.Request) {
					wirePath = r.RequestURI
					w.Header().Set("Content-Type", "application/json")
					w.Write([]byte(`{}`))
				})

				params := anthropic.MessageNewParams{
					MaxTokens: 1,
				}
				var err error
				if stream {
					events := client.Messages.NewStreaming(context.Background(), params, opt)
					for events.Next() {
					}
					err = events.Err()
				} else {
					_, err = client.Messages.New(context.Background(), params, opt)
				}

				if want := "vertex: missing required model parameter"; err == nil || !strings.Contains(err.Error(), want) {
					t.Errorf("Expected error containing %q, got %v", want, err)
				}
				if wirePath != "" {
					t.Errorf("Expected no request to be sent, got %q", wirePath)
				}
			})
		}
	}
}

func TestVertexProjectAndRegionURLEncoding(t *testing.T) {
	testCases := []struct {
		name         string
		projectID    string
		region       string
		model        string
		countTokens  bool
		expectedPath string
		expectedErr  string
	}{
		{
			name:         "ordinary project and region",
			projectID:    "my-proj-123",
			region:       "us-east5",
			model:        "claude-sonnet-4-5@20250929",
			expectedPath: "/v1/projects/my-proj-123/locations/us-east5/publishers/anthropic/models/claude-sonnet-4-5@20250929:rawPredict",
		},
		{
			name:         "domain-scoped project",
			projectID:    "example.com:my-proj",
			region:       "us-east5",
			model:        "claude-sonnet-4-5@20250929",
			expectedPath: "/v1/projects/example.com:my-proj/locations/us-east5/publishers/anthropic/models/claude-sonnet-4-5@20250929:rawPredict",
		},
		{
			name:         "project with a slash",
			projectID:    "a/b",
			region:       "us-east5",
			model:        "claude-sonnet-4-5@20250929",
			expectedPath: "/v1/projects/a%2Fb/locations/us-east5/publishers/anthropic/models/claude-sonnet-4-5@20250929:rawPredict",
		},
		{
			name:         "project with a slash counting tokens",
			projectID:    "a/b",
			region:       "us-east5",
			model:        "claude-sonnet-4-5@20250929",
			countTokens:  true,
			expectedPath: "/v1/projects/a%2Fb/locations/us-east5/publishers/anthropic/models/count-tokens:rawPredict",
		},
		{
			name:         "project with a space keeps the model escaped",
			projectID:    "my proj",
			region:       "us-east5",
			model:        "../../x",
			expectedPath: "/v1/projects/my%20proj/locations/us-east5/publishers/anthropic/models/..%2F..%2Fx:rawPredict",
		},
		{
			name:         "parent segments inside each value",
			projectID:    "../x",
			region:       "../y",
			model:        "../z",
			expectedPath: "/v1/projects/..%2Fx/locations/..%2Fy/publishers/anthropic/models/..%2Fz:rawPredict",
		},
		{
			name:        "project dot segment",
			projectID:   "..",
			region:      "us-east5",
			model:       "claude-sonnet-4-5@20250929",
			expectedErr: `contains dot segment ".." which is not allowed`,
		},
		{
			name:        "region dot segment",
			projectID:   "my-proj-123",
			region:      "..",
			model:       "claude-sonnet-4-5@20250929",
			expectedErr: `contains dot segment ".." which is not allowed`,
		},
		{
			name:        "region dot segment counting tokens",
			projectID:   "my-proj-123",
			region:      ".",
			model:       "claude-sonnet-4-5@20250929",
			countTokens: true,
			expectedErr: `contains dot segment "." which is not allowed`,
		},
		{
			name:        "project dot segment with parameters",
			projectID:   "..;x",
			region:      "us-east5",
			model:       "claude-sonnet-4-5@20250929",
			expectedErr: `contains dot segment "..;x" which is not allowed`,
		},
		{
			name:        "region dot segment with parameters",
			projectID:   "my-proj-123",
			region:      ".;x",
			model:       "claude-sonnet-4-5@20250929",
			expectedErr: `contains dot segment ".;x" which is not allowed`,
		},
		{
			name:        "region dot segment with empty parameters counting tokens",
			projectID:   "my-proj-123",
			region:      "..;",
			model:       "claude-sonnet-4-5@20250929",
			countTokens: true,
			expectedErr: `contains dot segment "..;" which is not allowed`,
		},
		{
			name:        "model dot segment with parameters",
			projectID:   "my-proj-123",
			region:      "us-east5",
			model:       "..;x",
			expectedErr: `contains dot segment "..%3Bx:rawPredict" which is not allowed`,
		},
		{
			name:         "model of two dots is not a dot segment",
			projectID:    "my-proj-123",
			region:       "us-east5",
			model:        "..",
			expectedPath: "/v1/projects/my-proj-123/locations/us-east5/publishers/anthropic/models/..:rawPredict",
		},
		{
			name:        "project with only parameters",
			projectID:   ";x",
			region:      "us-east5",
			model:       "claude-sonnet-4-5@20250929",
			expectedErr: `contains segment ";x" which starts with ";" and is not allowed`,
		},
		{
			name:        "project with only a semicolon counting tokens",
			projectID:   ";",
			region:      "us-east5",
			model:       "claude-sonnet-4-5@20250929",
			countTokens: true,
			expectedErr: `contains segment ";" which starts with ";" and is not allowed`,
		},
		{
			name:        "region with only parameters",
			projectID:   "my-proj-123",
			region:      ";x",
			model:       "claude-sonnet-4-5@20250929",
			expectedErr: `contains segment ";x" which starts with ";" and is not allowed`,
		},
		{
			name:        "region with only parameters counting tokens",
			projectID:   "my-proj-123",
			region:      ";x",
			model:       "claude-sonnet-4-5@20250929",
			countTokens: true,
			expectedErr: `contains segment ";x" which starts with ";" and is not allowed`,
		},
		{
			name:        "region with only a semicolon",
			projectID:   "my-proj-123",
			region:      ";",
			model:       "claude-sonnet-4-5@20250929",
			expectedErr: `contains segment ";" which starts with ";" and is not allowed`,
		},
		{
			name:        "region with only a semicolon counting tokens",
			projectID:   "my-proj-123",
			region:      ";",
			model:       "claude-sonnet-4-5@20250929",
			countTokens: true,
			expectedErr: `contains segment ";" which starts with ";" and is not allowed`,
		},
		{
			name:        "empty project",
			projectID:   "",
			region:      "us-east5",
			model:       "claude-sonnet-4-5@20250929",
			expectedErr: "no projectId was given and it could not be resolved from credentials",
		},
		{
			name:        "empty project counting tokens",
			projectID:   "",
			region:      "us-east5",
			model:       "claude-sonnet-4-5@20250929",
			countTokens: true,
			expectedErr: "no projectId was given and it could not be resolved from credentials",
		},
		{
			name:        "empty region",
			projectID:   "my-proj-123",
			region:      "",
			model:       "claude-sonnet-4-5@20250929",
			expectedErr: "vertex: missing required region parameter",
		},
		{
			name:        "empty region counting tokens",
			projectID:   "my-proj-123",
			region:      "",
			model:       "claude-sonnet-4-5@20250929",
			countTokens: true,
			expectedErr: "vertex: missing required region parameter",
		},
		{
			name:        "model with only parameters",
			projectID:   "my-proj-123",
			region:      "us-east5",
			model:       ";x",
			expectedErr: `contains segment "%3Bx:rawPredict" which starts with ";" and is not allowed`,
		},
		{
			name:        "model with only a named parameter",
			projectID:   "my-proj-123",
			region:      "us-east5",
			model:       ";a=b",
			expectedErr: `contains segment "%3Ba=b:rawPredict" which starts with ";" and is not allowed`,
		},
		{
			name:         "a semicolon is escaped in the model only",
			projectID:    "a;b",
			region:       "a;b",
			model:        "a;b",
			expectedPath: "/v1/projects/a;b/locations/a;b/publishers/anthropic/models/a%3Bb:rawPredict",
		},
		{
			name:         "semicolons elsewhere",
			projectID:    "a;b",
			region:       "x;..",
			model:        "...;x",
			expectedPath: "/v1/projects/a;b/locations/x;../publishers/anthropic/models/...%3Bx:rawPredict",
		},
		{
			name:         "semicolons elsewhere counting tokens",
			projectID:    "a;b",
			region:       "x;..",
			model:        "claude-sonnet-4-5@20250929",
			countTokens:  true,
			expectedPath: "/v1/projects/a;b/locations/x;../publishers/anthropic/models/count-tokens:rawPredict",
		},
		{
			name:         "the other characters that are sent as they are, except in the model",
			projectID:    "a!'()*,;/b",
			region:       "c!'()*,;/d",
			model:        "e!'()*,;/f",
			expectedPath: "/v1/projects/a!'()*,;%2Fb/locations/c!'()*,;%2Fd/publishers/anthropic/models/e%21%27%28%29%2A%2C%3B%2Ff:rawPredict",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ANTHROPIC_API_KEY", "")

			var wirePath string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				wirePath = r.RequestURI
				w.Header().Set("Content-Type", "application/json")
				w.Write([]byte(`{}`))
			}))
			defer server.Close()

			creds := &google.Credentials{
				TokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "fake"}),
			}
			client := anthropic.NewClient(
				WithCredentials(context.Background(), tc.region, tc.projectID, creds),
				sdkoption.WithBaseURL(server.URL),
				sdkoption.WithMaxRetries(0),
			)

			var err error
			if tc.countTokens {
				_, err = client.Messages.CountTokens(context.Background(), anthropic.MessageCountTokensParams{
					Model: anthropic.Model(tc.model),
				})
			} else {
				_, err = client.Messages.New(context.Background(), anthropic.MessageNewParams{
					Model:     anthropic.Model(tc.model),
					MaxTokens: 1,
				})
			}

			if tc.expectedErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.expectedErr) {
					t.Errorf("Expected error containing %q, got %v", tc.expectedErr, err)
				}
				if wirePath != "" {
					t.Errorf("Expected no request to be sent, got %q", wirePath)
				}
				return
			}

			if err != nil {
				t.Fatalf("Request failed: %v", err)
			}
			if wirePath != tc.expectedPath {
				t.Errorf("Expected wire path %q, got %q", tc.expectedPath, wirePath)
			}
		})
	}
}

func TestVertexRefusesValuesWithNoNameBeforeSemicolon(t *testing.T) {
	const ordinaryModel = "claude-sonnet-4-5@20250929"

	calls := map[string]func(client anthropic.Client, model string) error{
		"new": func(client anthropic.Client, model string) error {
			_, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
				Model:     anthropic.Model(model),
				MaxTokens: 1,
			})
			return err
		},
		"stream": func(client anthropic.Client, model string) error {
			events := client.Messages.NewStreaming(context.Background(), anthropic.MessageNewParams{
				Model:     anthropic.Model(model),
				MaxTokens: 1,
			})
			for events.Next() {
			}
			return events.Err()
		},
		"count tokens": func(client anthropic.Client, model string) error {
			_, err := client.Messages.CountTokens(context.Background(), anthropic.MessageCountTokensParams{
				Model: anthropic.Model(model),
			})
			return err
		},
	}

	for _, value := range []string{";x", ".;x", "..;x"} {
		for name, tc := range map[string]struct {
			projectID, region, model string
			calls                    []string
		}{
			"project": {value, "us-east5", ordinaryModel, []string{"new", "stream", "count tokens"}},
			"region":  {"my-proj-123", value, ordinaryModel, []string{"new", "stream", "count tokens"}},
			// The count tokens path does not hold the model.
			"model": {"my-proj-123", "us-east5", value, []string{"new", "stream"}},
		} {
			for _, call := range tc.calls {
				t.Run(fmt.Sprintf("%s %q, %s", name, value, call), func(t *testing.T) {
					t.Setenv("ANTHROPIC_API_KEY", "")

					var sent []string
					server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						sent = append(sent, r.RequestURI)
						w.Header().Set("Content-Type", "application/json")
						w.Write([]byte(`{}`))
					}))
					defer server.Close()

					creds := &google.Credentials{
						TokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "fake"}),
					}
					client := anthropic.NewClient(
						WithCredentials(context.Background(), tc.region, tc.projectID, creds),
						sdkoption.WithBaseURL(server.URL),
						sdkoption.WithMaxRetries(0),
					)

					if err := calls[call](client, tc.model); err == nil {
						t.Error("Expected an error")
					}
					if len(sent) != 0 {
						t.Errorf("Expected no request to be sent, got %q", sent)
					}
				})
			}
		}
	}
}

func TestWithGoogleAuthRefusesEmptyRegion(t *testing.T) {
	for _, region := range []string{"", ";x", ";"} {
		t.Run(region, func(t *testing.T) {
			defer func() {
				if got := recover(); got != "region must be provided" {
					t.Errorf("WithGoogleAuth panicked with %v, want %q", got, "region must be provided")
				}
			}()
			// No credentials can be found, so a region that is let through panics with another value.
			t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", filepath.Join(t.TempDir(), "missing.json"))
			WithGoogleAuth(context.Background(), region, "my-proj-123")
		})
	}
}

// TestVertexUserMiddlewareObservesAnthropicShape verifies the documented
// ordering: middleware registered before the Vertex option observes the
// Anthropic-shaped request, while the wire receives the rewritten Vertex
// request with OAuth authorization.
func TestVertexUserMiddlewareObservesAnthropicShape(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")

	var wirePath, wireAuth string
	var wireVersion []string
	var wireBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wirePath = r.URL.Path
		wireAuth = r.Header.Get("Authorization")
		wireVersion = r.Header.Values("anthropic-version")
		if err := json.NewDecoder(r.Body).Decode(&wireBody); err != nil {
			t.Errorf("Failed to decode wire body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"id": "msg_test", "type": "message", "role": "assistant",
			"content": []map[string]any{{"type": "text", "text": "hi"}},
			"model":   "claude-3-sonnet", "stop_reason": "end_turn",
			"usage": map[string]any{"input_tokens": 1, "output_tokens": 1},
		})
	}))
	t.Cleanup(server.Close)

	var observedPath, observedAuth, observedVersion string
	var observedBody map[string]any
	spy := func(r *http.Request, next sdkoption.MiddlewareNext) (*http.Response, error) {
		observedPath = r.URL.Path
		observedAuth = r.Header.Get("Authorization")
		observedVersion = r.Header.Get("anthropic-version")
		body, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(body, &observedBody); err != nil {
			return nil, err
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		return next(r)
	}

	creds := &google.Credentials{
		TokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "fake"}),
	}
	client := anthropic.NewClient(
		sdkoption.WithoutEnvironmentDefaults(),
		sdkoption.WithMiddleware(spy),
		WithCredentials(context.Background(), "us-central1", "test-project", creds),
		sdkoption.WithBaseURL(server.URL),
	)

	_, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     "claude-3-sonnet",
		MaxTokens: 1,
	})
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}

	// The spy (outside the Vertex adaptation) sees the Anthropic shape,
	// before OAuth authorization is attached at the transport.
	if observedPath != "/v1/messages" {
		t.Errorf("Expected middleware to observe path %q, got %q", "/v1/messages", observedPath)
	}
	if observedBody["model"] != "claude-3-sonnet" {
		t.Errorf("Expected middleware to observe model in body, got %v", observedBody["model"])
	}
	if observedAuth != "" {
		t.Errorf("Expected middleware to observe no Authorization header, got %q", observedAuth)
	}

	// The wire sees the rewritten, authorized Vertex shape.
	expectedWirePath := "/v1/projects/test-project/locations/us-central1/publishers/anthropic/models/claude-3-sonnet:rawPredict"
	if wirePath != expectedWirePath {
		t.Errorf("Expected wire path %q, got %q", expectedWirePath, wirePath)
	}
	if _, ok := wireBody["model"]; ok {
		t.Error("Expected model to be removed from the wire body")
	}
	if wireBody["anthropic_version"] != observedVersion {
		t.Errorf("Expected anthropic_version %q on the wire, got %v", observedVersion, wireBody["anthropic_version"])
	}
	if len(wireVersion) != 0 {
		t.Errorf("Expected no anthropic-version header on the wire, got %q", wireVersion)
	}
	if wireAuth != "Bearer fake" {
		t.Errorf("Expected OAuth Authorization on the wire, got %q", wireAuth)
	}
}

func TestVertexBodyAPIVersion(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")

	tests := map[string]struct {
		option sdkoption.RequestOption
		want   any
	}{
		"a header the caller set":     {sdkoption.WithHeader("anthropic-version", "2030-01-01"), "2030-01-01"},
		"a header the caller removed": {sdkoption.WithHeaderDel("anthropic-version"), nil},
		"a body value the caller set": {sdkoption.WithJSONSet("anthropic_version", "2030-01-02"), "2030-01-02"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			var wireVersion []string
			var wireBody map[string]any
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				wireVersion = r.Header.Values("anthropic-version")
				if err := json.NewDecoder(r.Body).Decode(&wireBody); err != nil {
					t.Errorf("Failed to decode wire body: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]any{
					"id": "msg_test", "type": "message", "role": "assistant",
					"content": []map[string]any{{"type": "text", "text": "hi"}},
					"model":   "claude-3-sonnet", "stop_reason": "end_turn",
					"usage": map[string]any{"input_tokens": 1, "output_tokens": 1},
				})
			}))
			t.Cleanup(server.Close)

			creds := &google.Credentials{
				TokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "fake"}),
			}
			client := anthropic.NewClient(
				sdkoption.WithoutEnvironmentDefaults(),
				WithCredentials(context.Background(), "us-central1", "test-project", creds),
				sdkoption.WithBaseURL(server.URL),
				test.option,
			)

			_, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
				Model:     "claude-3-sonnet",
				MaxTokens: 1,
			})
			if err != nil {
				t.Fatalf("Request failed: %v", err)
			}

			if wireBody["anthropic_version"] != test.want {
				t.Errorf("Expected anthropic_version %v on the wire, got %v", test.want, wireBody["anthropic_version"])
			}
			if len(wireVersion) != 0 {
				t.Errorf("Expected no anthropic-version header on the wire, got %q", wireVersion)
			}
		})
	}
}

// TestWithGoogleAuthDefaultsCloudPlatformScope drives the workload-identity
// (external_account) flow against a local STS endpoint: without an explicit
// scope from the caller, the token exchange must request cloud-platform —
// external-account credentials fail to mint tokens with no scope at all.
func TestWithGoogleAuthDefaultsCloudPlatformScope(t *testing.T) {
	scopes := make(chan string, 1)
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The STS exchange is the only POST; the probe GET must not report.
		if r.Method != http.MethodPost {
			return
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("Failed to parse token request form: %v", err)
		}
		scopes <- r.Form.Get("scope")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"tok","issued_token_type":"urn:ietf:params:oauth:token-type:access_token","token_type":"Bearer","expires_in":3600}`))
	}))
	t.Cleanup(tokenServer.Close)

	dir := t.TempDir()
	subjectTokenFile := filepath.Join(dir, "subject-token")
	if err := os.WriteFile(subjectTokenFile, []byte("subject-token"), 0600); err != nil {
		t.Fatal(err)
	}
	credFile := filepath.Join(dir, "creds.json")
	credJSON := fmt.Sprintf(`{
		"type": "external_account",
		"audience": "//iam.googleapis.com/projects/1/locations/global/workloadIdentityPools/pool/providers/provider",
		"subject_token_type": "urn:ietf:params:oauth:token-type:jwt",
		"token_url": %q,
		"credential_source": {"file": %q}
	}`, tokenServer.URL, subjectTokenFile)
	if err := os.WriteFile(credFile, []byte(credJSON), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", credFile)

	rc := requestconfig.RequestConfig{Request: httptest.NewRequest(http.MethodPost, "/v1/messages", nil)}
	if err := rc.Apply(WithGoogleAuth(context.Background(), "us-east5", "proj")); err != nil {
		t.Fatalf("Expected option to apply, got: %v", err)
	}

	// Any request through the option's HTTP client first performs the token
	// exchange; the probe target just needs to answer.
	req, _ := http.NewRequest(http.MethodGet, tokenServer.URL+"/probe", nil)
	resp, err := rc.HTTPClient.Do(req)
	if err != nil {
		t.Fatalf("Expected the probe request to complete, got: %v", err)
	}
	resp.Body.Close()

	select {
	case got := <-scopes:
		if got != cloudPlatformScope {
			t.Errorf("Expected default scope %q in the token exchange, got %q", cloudPlatformScope, got)
		}
	default:
		t.Fatal("Expected a token exchange to hit the local STS endpoint")
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// TestWithCredentialsPreservesUserHTTPClient is the regression test for a
// user-supplied [sdkoption.WithHTTPClient] being replaced by the Vertex
// option: the custom transport must carry the request, with OAuth
// authorization layered on top and the Vertex URL rewrite still applied.
func TestWithCredentialsPreservesUserHTTPClient(t *testing.T) {
	const cannedMessage = `{"id":"msg_test","type":"message","role":"assistant",` +
		`"content":[{"type":"text","text":"hi"}],"model":"claude-sonnet-4-5","stop_reason":"end_turn",` +
		`"usage":{"input_tokens":1,"output_tokens":1}}`

	// Only reachable if the user-supplied transport is bypassed.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("Expected the request to go through the user-supplied transport, but it reached the wire directly")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(cannedMessage))
	}))
	t.Cleanup(server.Close)

	var called bool
	var gotAuth, gotURL string
	recorder := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		called = true
		gotAuth = r.Header.Get("Authorization")
		gotURL = r.URL.String()
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(cannedMessage)),
			Request:    r,
		}, nil
	})
	userClient := &http.Client{Transport: recorder, Timeout: 7 * time.Second}

	creds := &google.Credentials{
		TokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "test-token"}),
	}
	client := anthropic.NewClient(
		sdkoption.WithoutEnvironmentDefaults(),
		sdkoption.WithHTTPClient(userClient),
		WithCredentials(context.Background(), "us-east5", "proj", creds),
		sdkoption.WithBaseURL(server.URL),
	)

	_, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     "claude-sonnet-4-5",
		MaxTokens: 1,
	})
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}

	if !called {
		t.Fatal("Expected the user-supplied transport to carry the request")
	}
	if gotAuth != "Bearer test-token" {
		t.Errorf("Expected OAuth Authorization %q on the wire, got %q", "Bearer test-token", gotAuth)
	}
	expectedURL := server.URL + "/v1/projects/proj/locations/us-east5/publishers/anthropic/models/claude-sonnet-4-5:rawPredict"
	if gotURL != expectedURL {
		t.Errorf("Expected wire URL %q, got %q", expectedURL, gotURL)
	}

	// The applied client keeps the user's settings and the user's client is
	// left untouched.
	rc := requestconfig.RequestConfig{HTTPClient: userClient, Request: httptest.NewRequest(http.MethodPost, "/v1/messages", nil)}
	if err := rc.Apply(WithCredentials(context.Background(), "us-east5", "proj", creds)); err != nil {
		t.Fatalf("Failed to apply option: %v", err)
	}
	if rc.HTTPClient == userClient {
		t.Error("Expected a wrapped copy of the user client, got the same pointer")
	}
	if rc.HTTPClient.Timeout != 7*time.Second {
		t.Errorf("Expected Timeout %v to be preserved, got %v", 7*time.Second, rc.HTTPClient.Timeout)
	}
	if _, ok := userClient.Transport.(roundTripperFunc); !ok {
		t.Errorf("Expected the user client's transport to be left unmodified, got %T", userClient.Transport)
	}
}

// TestWithCredentialsInstallsGoogleClientByDefault verifies that without a
// user-supplied client the option still installs its own authorized client.
func TestWithCredentialsInstallsGoogleClientByDefault(t *testing.T) {
	creds := &google.Credentials{
		TokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "test-token"}),
	}
	for _, tc := range []struct {
		name   string
		client *http.Client
	}{
		{name: "nil client", client: nil},
		{name: "http.DefaultClient", client: http.DefaultClient},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rc := requestconfig.RequestConfig{HTTPClient: tc.client, Request: httptest.NewRequest(http.MethodPost, "/v1/messages", nil)}
			if err := rc.Apply(WithCredentials(context.Background(), "us-east5", "proj", creds)); err != nil {
				t.Fatalf("Failed to apply option: %v", err)
			}
			if rc.HTTPClient == nil || rc.HTTPClient == http.DefaultClient {
				t.Errorf("Expected an authorized Google client to be installed, got %v", rc.HTTPClient)
			}
		})
	}
}

// TestVertexClientIgnoresConfigStore is a regression test for the
// first-party credential chain leaking into Vertex clients: a client
// constructed with static Google credentials must never consult the shared
// config store (ANTHROPIC_CONFIG_DIR), so no store-derived value — the
// resolvable profile's workspace id or its access token — may reach the
// wire. Authorization must stay the static OAuth token.
func TestVertexClientIgnoresConfigStore(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("ANTHROPIC_AUTH_TOKEN", "")
	unsetEnv(t, "ANTHROPIC_PROFILE")
	unsetEnv(t, "ANTHROPIC_FEDERATION_RULE_ID")
	unsetEnv(t, "ANTHROPIC_ORGANIZATION_ID")
	unsetEnv(t, "ANTHROPIC_IDENTITY_TOKEN")
	unsetEnv(t, "ANTHROPIC_IDENTITY_TOKEN_FILE")
	unsetEnv(t, "ANTHROPIC_WORKSPACE_ID")
	writeFakeConfigStore(t)

	var wireHeaders http.Header
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wireHeaders = r.Header.Clone()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"id": "msg_test", "type": "message", "role": "assistant",
			"content": []map[string]any{{"type": "text", "text": "hi"}},
			"model":   "claude-3-sonnet", "stop_reason": "end_turn",
			"usage": map[string]any{"input_tokens": 1, "output_tokens": 1},
		})
	}))
	t.Cleanup(server.Close)

	creds := &google.Credentials{
		TokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "fake-vertex-access-token"}),
	}
	client := anthropic.NewClient(
		WithCredentials(context.Background(), "us-central1", "test-project", creds),
		sdkoption.WithBaseURL(server.URL),
	)
	_, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     "claude-3-sonnet",
		MaxTokens: 1,
	})
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}

	if got, ok := wireHeaders[http.CanonicalHeaderKey("anthropic-workspace-id")]; ok {
		t.Errorf("Expected no anthropic-workspace-id header, got %q", got)
	}
	if got := wireHeaders.Get("X-Api-Key"); got != "" {
		t.Errorf("Expected no X-Api-Key header, got %q", got)
	}
	if auth := wireHeaders.Get("Authorization"); auth != "Bearer fake-vertex-access-token" {
		t.Errorf("Expected the static OAuth Authorization on the wire, got %q", auth)
	}
}

// writeFakeConfigStore points ANTHROPIC_CONFIG_DIR at a temp config store
// holding a resolvable default profile with a workspace id, so a client
// that (incorrectly) walks the first-party credential chain would pick it
// up. Values are deliberately fake.
func writeFakeConfigStore(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "configs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "credentials"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "configs", "default.json"), []byte(`{
		"authentication": {"type": "user_oauth"},
		"workspace_id": "wrkspc_fake_store_value"
	}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "credentials", "default.json"),
		[]byte(`{"type":"oauth_token","access_token":"fake-store-access-token"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ANTHROPIC_CONFIG_DIR", dir)
}

// unsetEnv unsets an env var for the duration of the test, restoring the
// original value afterwards (t.Setenv registers the restore).
func unsetEnv(t *testing.T, key string) {
	t.Helper()
	t.Setenv(key, "")
	os.Unsetenv(key)
}

// TestVertexNonJSONBodyPassesThroughUntouched verifies that a raw, non-JSON
// request body reaches the wire byte-for-byte rather than being replaced by
// injected JSON fields.
func TestVertexNonJSONBodyPassesThroughUntouched(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")

	payload := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0x00, 0x01, 0x02, 0xff}

	var wireBody []byte
	var wireContentType string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wireContentType = r.Header.Get("Content-Type")
		var err error
		if wireBody, err = io.ReadAll(r.Body); err != nil {
			t.Errorf("Failed to read wire body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{}`))
	}))
	t.Cleanup(server.Close)

	creds := &google.Credentials{
		TokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "fake"}),
	}
	client := anthropic.NewClient(
		sdkoption.WithoutEnvironmentDefaults(),
		WithCredentials(context.Background(), "us-central1", "test-project", creds),
		sdkoption.WithBaseURL(server.URL),
	)

	var res map[string]any
	err := client.Post(context.Background(), "/v1/projects/test-project/locations/us-central1/publishers/anthropic/models/claude-3-sonnet:rawPredict", nil, &res,
		sdkoption.WithRequestBody("application/octet-stream", bytes.NewReader(payload)),
	)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}

	if !bytes.Equal(wireBody, payload) {
		t.Errorf("Expected wire body %x, got %x (%q)", payload, wireBody, wireBody)
	}
	if wireContentType != "application/octet-stream" {
		t.Errorf("Expected Content-Type %q on the wire, got %q", "application/octet-stream", wireContentType)
	}
}

func newUserProfileTestClient(t *testing.T, handler http.HandlerFunc) anthropic.Client {
	t.Helper()
	t.Setenv("ANTHROPIC_API_KEY", "")

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	creds := &google.Credentials{
		TokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "fake"}),
	}
	return anthropic.NewClient(
		WithCredentials(context.Background(), "us-central1", "test-project", creds),
		sdkoption.WithBaseURL(server.URL),
		sdkoption.WithMaxRetries(0),
	)
}

func TestUserProfileIDHeader(t *testing.T) {
	ctx := context.Background()
	const model = "claude-3-sonnet"

	tests := []struct {
		name     string
		send     func(client anthropic.Client) error
		wantPath string
	}{
		{
			name: "messages",
			send: func(client anthropic.Client) error {
				_, err := client.Messages.New(ctx, anthropic.MessageNewParams{
					Model: model, MaxTokens: 1, UserProfileID: anthropic.String("uprof_1"),
				})
				return err
			},
			wantPath: "/v1/projects/test-project/locations/us-central1/publishers/anthropic/models/claude-3-sonnet:rawPredict",
		},
		{
			name: "beta messages",
			send: func(client anthropic.Client) error {
				_, err := client.Beta.Messages.New(ctx, anthropic.BetaMessageNewParams{
					Model: model, MaxTokens: 1, UserProfileID: anthropic.String("uprof_1"),
				})
				return err
			},
			wantPath: "/v1/projects/test-project/locations/us-central1/publishers/anthropic/models/claude-3-sonnet:rawPredict",
		},
		{
			name: "count tokens",
			send: func(client anthropic.Client) error {
				_, err := client.Messages.CountTokens(ctx, anthropic.MessageCountTokensParams{
					Model: model, UserProfileID: anthropic.String("uprof_1"),
				})
				return err
			},
			wantPath: "/v1/projects/test-project/locations/us-central1/publishers/anthropic/models/count-tokens:rawPredict",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotPath, gotHeader, gotBody string
			client := newUserProfileTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				gotPath, gotHeader, gotBody = r.URL.Path, r.Header.Get("anthropic-user-profile-id"), string(body)
				w.Header().Set("Content-Type", "application/json")
				w.Write([]byte(`{}`))
			})

			if err := tt.send(client); err != nil {
				t.Fatalf("request failed: %v", err)
			}
			if gotPath != tt.wantPath {
				t.Errorf("path = %q, want %q", gotPath, tt.wantPath)
			}
			if gotHeader != "uprof_1" {
				t.Errorf("anthropic-user-profile-id = %q, want %q", gotHeader, "uprof_1")
			}
			if strings.Contains(gotBody, "user_profile_id") {
				t.Errorf("expected no user_profile_id in the body, got %s", gotBody)
			}
		})
	}
}

func TestAnyRawRequestIsSent(t *testing.T) {
	for _, path := range []string{"/v1/organizations/me", "/v1/user_profiles", "/v1/widgets"} {
		var sent string
		client := newUserProfileTestClient(t, func(w http.ResponseWriter, r *http.Request) { sent = r.URL.Path })

		if err := client.Get(context.Background(), path, nil, nil); err != nil {
			t.Errorf("GET %s failed: %v", path, err)
		}
		if sent != path {
			t.Errorf("sent to %q, want %q", sent, path)
		}
	}
}

func TestUserProfilesAPIIsRejected(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		send func(client anthropic.Client) error
	}{
		{
			name: "create",
			send: func(client anthropic.Client) error {
				_, err := client.UserProfiles.New(ctx, anthropic.UserProfileNewParams{Name: anthropic.String("Example")})
				return err
			},
		},
		{
			name: "get",
			send: func(client anthropic.Client) error {
				_, err := client.UserProfiles.Get(ctx, "uprof_1", anthropic.UserProfileGetParams{})
				return err
			},
		},
		{
			name: "update",
			send: func(client anthropic.Client) error {
				_, err := client.UserProfiles.Update(ctx, "uprof_1", anthropic.UserProfileUpdateParams{Name: anthropic.String("Example")})
				return err
			},
		},
		{
			name: "list",
			send: func(client anthropic.Client) error {
				_, err := client.UserProfiles.List(ctx, anthropic.UserProfileListParams{})
				return err
			},
		},
		{
			name: "delete",
			send: func(client anthropic.Client) error {
				_, err := client.UserProfiles.Delete(ctx, "uprof_1", anthropic.UserProfileDeleteParams{})
				return err
			},
		},
		{
			name: "action URLs",
			send: func(client anthropic.Client) error {
				_, err := client.UserProfiles.ActionURLs.New(ctx, "uprof_1", anthropic.UserProfileActionURLNewParams{
					Action: anthropic.UserProfileActionUnionParam{OfEnrollEndUser: &anthropic.UserProfileEnrollEndUserActionParam{}},
				})
				return err
			},
		},
		{
			name: "beta create",
			send: func(client anthropic.Client) error {
				_, err := client.Beta.UserProfiles.New(ctx, anthropic.BetaUserProfileNewParams{})
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requests := 0
			client := newUserProfileTestClient(t, func(http.ResponseWriter, *http.Request) { requests++ })

			err := tt.send(client)
			if err == nil || !strings.Contains(err.Error(), "does not serve the User Profiles API") {
				t.Errorf("expected the User Profiles error, got %v", err)
			}
			if requests != 0 {
				t.Errorf("expected no request to be sent, got %d", requests)
			}
		})
	}
}

func TestAdminAPIIsRejected(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		send func(client anthropic.Client) error
	}{
		{
			name: "list users",
			send: func(client anthropic.Client) error {
				_, err := client.Organization.Users.List(ctx, anthropic.OrganizationUserListParams{})
				return err
			},
		},
		{
			name: "beta get data controls",
			send: func(client anthropic.Client) error {
				_, err := client.Beta.Organization.Providers.Google.Projects.DataControls.Get(ctx, "123456789012", anthropic.BetaOrganizationProviderGoogleProjectDataControlGetParams{})
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requests := 0
			client := newUserProfileTestClient(t, func(http.ResponseWriter, *http.Request) { requests++ })

			err := tt.send(client)
			if err == nil || !strings.Contains(err.Error(), "does not serve the Admin API") {
				t.Errorf("expected the Admin API error, got %v", err)
			}
			if requests != 0 {
				t.Errorf("expected no request to be sent, got %d", requests)
			}
		})
	}
}
