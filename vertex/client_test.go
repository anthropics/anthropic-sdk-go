package vertex

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

func TestNewClientSendsTheSameRequestsAsWithCredentials(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "from-environment")
	t.Setenv("ANTHROPIC_BASE_URL", "https://first-party.example.com")
	ctx := context.Background()
	creds := &google.Credentials{TokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "token"})}

	var sent []string
	recorder := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		dump, err := httputil.DumpRequest(r, true)
		sent = append(sent, r.URL.String()+"\n"+string(dump))
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"application/json"}},
			Body:       io.NopCloser(strings.NewReader("{}")),
		}, err
	})
	send := func(messages anthropic.MessageService, beta anthropic.BetaMessageService) []string {
		sent = nil
		if _, err := messages.New(ctx, anthropic.MessageNewParams{Model: "model", MaxTokens: 1}); err != nil {
			t.Fatal(err)
		}
		if _, err := beta.New(ctx, anthropic.BetaMessageNewParams{Model: "model", MaxTokens: 1}); err != nil {
			t.Fatal(err)
		}
		return sent
	}
	opts := option.Join(option.WithHTTPClient(&http.Client{Transport: recorder}), option.WithAPIKey("from-option"))

	full := anthropic.NewClient(opts, WithCredentials(ctx, "us-east5", "project", creds))
	client, err := NewClient(ctx, ClientConfig{Region: "us-east5", ProjectID: "project", Credentials: creds}, opts)
	if err != nil {
		t.Fatal(err)
	}

	if got, want := send(client.Messages, client.Beta.Messages), send(full.Messages, full.Beta.Messages); !slices.Equal(got, want) {
		t.Errorf("sent %q, want %q", got, want)
	}
}

func TestNewClientUsesDefaultCredentialsAfterItsContextEnds(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/token" {
			fmt.Fprint(w, `{"access_token":"token"}`)
			return
		}
		if got := r.Header.Get("Authorization"); got != "Bearer token" {
			t.Errorf("Authorization = %q", got)
		}
		fmt.Fprint(w, "{}")
	}))
	t.Cleanup(server.Close)
	file := filepath.Join(t.TempDir(), "credentials.json")
	if err := os.WriteFile(file, fmt.Appendf(nil, `{"type":"authorized_user","refresh_token":"refresh","token_uri":"%s/token"}`, server.URL), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", file)

	ctx, cancel := context.WithCancel(context.Background())
	client, err := NewClient(ctx, ClientConfig{Region: "global", ProjectID: "project"}, option.WithBaseURL(server.URL))
	cancel()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{Model: "model", MaxTokens: 1}); err != nil {
		t.Error(err)
	}
}

func TestNewClientReportsWhatIsMissing(t *testing.T) {
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", filepath.Join(t.TempDir(), "missing.json"))

	for missing, cfg := range map[string]ClientConfig{
		"Region":              {ProjectID: "project"},
		"ProjectID":           {Region: "global"},
		"default credentials": {Region: "global", ProjectID: "project"},
	} {
		if _, err := NewClient(context.Background(), cfg); err == nil || !strings.Contains(err.Error(), missing) {
			t.Errorf("without %s, got error %v", missing, err)
		}
	}
}
