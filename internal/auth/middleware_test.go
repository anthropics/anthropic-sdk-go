package auth

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
)

func configFor(t *testing.T, base string) *requestconfig.RequestConfig {
	t.Helper()
	u, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	return &requestconfig.RequestConfig{BaseURL: u}
}

// TestMiddleware_401WithUnreplayableBodyWarns verifies that the 401-retry path
// emits a one-shot warning when it has to give up because the request body
// cannot be replayed (no GetBody). Today this returns the 401 silently.
func TestMiddleware_401WithUnreplayableBodyWarns(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{}`))
	}))
	defer server.Close()

	provider := func(_ context.Context, _ string, _ func(*http.Request) (*http.Response, error)) (*AccessToken, error) {
		return &AccessToken{Token: "tok-1"}, nil
	}
	cache := NewTokenCache(provider, http.DefaultClient.Do)
	mw := NewMiddleware(cache, configFor(t, server.URL))

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, server.URL, io.NopCloser(strings.NewReader("body")))
	req.GetBody = nil // unreplayable

	resetWarnOnceForTest(t)
	var buf syncBuffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	resp, err := mw(req, http.DefaultClient.Do)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	if !strings.Contains(buf.String(), "cannot be replayed") {
		t.Fatalf("expected warning about unreplayable body, got: %q", buf.String())
	}
}

// TestMiddleware_401ForceTokenErrorWarns verifies that when ForceToken itself
// returns an error during the 401 retry, the middleware logs the underlying
// cause instead of silently returning the original 401.
func TestMiddleware_401ForceTokenErrorWarns(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{}`))
	}))
	defer server.Close()

	var callCount int
	forceErr := errors.New("token endpoint unreachable at http://elsewhere")
	provider := func(_ context.Context, _ string, _ func(*http.Request) (*http.Response, error)) (*AccessToken, error) {
		callCount++
		if callCount == 1 {
			return &AccessToken{Token: "tok-1"}, nil
		}
		return nil, forceErr
	}
	cache := NewTokenCache(provider, http.DefaultClient.Do)
	mw := NewMiddleware(cache, configFor(t, server.URL))

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, server.URL, bytes.NewReader([]byte("body")))
	req.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader([]byte("body"))), nil }

	resetWarnOnceForTest(t)
	var buf syncBuffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	resp, err := mw(req, http.DefaultClient.Do)
	if err != nil {
		t.Fatalf("expected nil error from middleware so caller gets the original 401, got %v", err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	out := buf.String()
	if !strings.Contains(out, "token endpoint unreachable") {
		t.Fatalf("expected warning to include underlying error, got: %q", out)
	}
}

func TestMiddleware_ExchangesAtConfiguredBaseURL(t *testing.T) {
	var providerBaseURLs []string
	provider := func(_ context.Context, baseURL string, _ func(*http.Request) (*http.Response, error)) (*AccessToken, error) {
		providerBaseURLs = append(providerBaseURLs, baseURL)
		return &AccessToken{Token: "tok-1"}, nil
	}
	next := func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Request: req}, nil
	}
	mw := NewMiddleware(NewTokenCache(provider, nil), configFor(t, "https://api.example.test/prefix/"))

	req, _ := http.NewRequest(http.MethodGet, "https://API.example.test/prefix/v1/models", nil)
	if _, err := mw(req, next); err != nil {
		t.Fatal(err)
	}
	if got := req.Header.Get("Authorization"); got != "Bearer tok-1" {
		t.Fatalf("same-origin request got Authorization %q, want bearer", got)
	}
	if len(providerBaseURLs) != 1 || providerBaseURLs[0] != "https://api.example.test" {
		t.Fatalf("provider saw base URLs %q, want just the configured origin", providerBaseURLs)
	}

	for _, foreign := range []string{
		"https://attacker.example.test/v1/models",
		"https://api.example.test:8443/v1/models",
		"http://api.example.test/v1/models",
	} {
		req, _ := http.NewRequest(http.MethodGet, foreign, nil)
		if _, err := mw(req, next); err != nil {
			t.Fatalf("%s: %v", foreign, err)
		}
		if got := req.Header.Get("Authorization"); got != "" {
			t.Errorf("%s: Authorization %q attached to a foreign origin", foreign, got)
		}
		if got := req.Header.Get("anthropic-beta"); got != "" {
			t.Errorf("%s: anthropic-beta %q attached to a foreign origin", foreign, got)
		}
	}
	if len(providerBaseURLs) != 1 {
		t.Fatalf("provider was re-invoked for foreign origins: %q", providerBaseURLs)
	}
}

func TestMiddleware_KeepsEveryBetaValue(t *testing.T) {
	provider := func(_ context.Context, _ string, _ func(*http.Request) (*http.Response, error)) (*AccessToken, error) {
		return &AccessToken{Token: "tok-1"}, nil
	}
	var sent []string
	next := func(req *http.Request) (*http.Response, error) {
		sent = req.Header.Values("anthropic-beta")
		return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Request: req}, nil
	}

	for _, tc := range []struct {
		name   string
		values []string
		want   string
	}{
		{"no beta header", nil, OAuthAPIBetaHeader},
		{"several header lines", []string{"a", "b, c"}, "a,b,c," + OAuthAPIBetaHeader},
		{"oauth beta already present", []string{"a", OAuthAPIBetaHeader + ",b"}, "a," + OAuthAPIBetaHeader + ",b"},
		{"duplicate values", []string{"a,b", "b"}, "a,b," + OAuthAPIBetaHeader},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mw := NewMiddleware(NewTokenCache(provider, nil), configFor(t, "https://api.example.test"))
			req, _ := http.NewRequest(http.MethodGet, "https://api.example.test/v1/models", nil)
			for _, value := range tc.values {
				req.Header.Add("anthropic-beta", value)
			}
			if _, err := mw(req, next); err != nil {
				t.Fatal(err)
			}
			if len(sent) != 1 || sent[0] != tc.want {
				t.Fatalf("sent anthropic-beta %q, want exactly [%q]", sent, tc.want)
			}
		})
	}
}

func TestMiddleware_UnresolvedBaseURLFails(t *testing.T) {
	provider := func(_ context.Context, _ string, _ func(*http.Request) (*http.Response, error)) (*AccessToken, error) {
		t.Fatal("provider must not be invoked without a configured base URL")
		return nil, nil
	}
	mw := NewMiddleware(NewTokenCache(provider, nil), &requestconfig.RequestConfig{})
	req, _ := http.NewRequest(http.MethodGet, "https://api.example.test/v1/models", nil)
	_, err := mw(req, func(*http.Request) (*http.Response, error) {
		t.Fatal("request must not be sent")
		return nil, nil
	})
	if err == nil || !strings.Contains(err.Error(), "base URL is not set") {
		t.Fatalf("got %v, want base URL error", err)
	}
}

type countingTransport struct{ calls int }

func (c *countingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	c.calls++
	return http.DefaultTransport.RoundTrip(req)
}

type doerFunc func(*http.Request) (*http.Response, error)

func (f doerFunc) Do(req *http.Request) (*http.Response, error) { return f(req) }

func TestTokenRequestHandler(t *testing.T) {
	replayed := 0
	elsewhere := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { replayed++ }))
	defer elsewhere.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, elsewhere.URL+r.URL.Path, http.StatusTemporaryRedirect)
	}))
	defer server.Close()

	t.Run("does not follow a redirect, and keeps the client's transport", func(t *testing.T) {
		transport := &countingTransport{}
		client := &http.Client{Transport: transport}
		handler := TokenRequestHandler(&requestconfig.RequestConfig{HTTPClient: client})

		req, _ := http.NewRequest(http.MethodPost, server.URL+"/v1/oauth/token", strings.NewReader(`{"refresh_token":"rt"}`))
		resp, err := handler(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusTemporaryRedirect {
			t.Fatalf("status = %d, want the 307 surfaced", resp.StatusCode)
		}
		if replayed != 0 {
			t.Fatalf("the body was replayed to the redirect target %d time(s)", replayed)
		}
		if transport.calls != 1 {
			t.Fatalf("the client's transport saw %d request(s), want 1", transport.calls)
		}
		if client.CheckRedirect != nil {
			t.Fatal("the caller's client was modified")
		}
	})

	t.Run("a custom doer is used as it is", func(t *testing.T) {
		called := false
		handler := TokenRequestHandler(&requestconfig.RequestConfig{
			HTTPClient: http.DefaultClient,
			CustomHTTPDoer: doerFunc(func(req *http.Request) (*http.Response, error) {
				called = true
				return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Request: req}, nil
			}),
		})
		req, _ := http.NewRequest(http.MethodPost, server.URL, nil)
		if _, err := handler(req); err != nil || !called {
			t.Fatalf("custom doer not used: called=%v err=%v", called, err)
		}
	})
}
