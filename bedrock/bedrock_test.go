package bedrock

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream"
	"github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream/eventstreamapi"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/smithy-go/auth/bearer"
	"github.com/tidwall/gjson"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

func TestBedrockURLEncoding(t *testing.T) {
	testCases := []struct {
		name            string
		model           string
		omitModel       bool
		stream          bool
		expectedPath    string
		expectedRawPath string
		expectedErr     string
	}{
		{
			name:            "regular model name",
			model:           "claude-3-sonnet",
			stream:          false,
			expectedPath:    "/model/claude-3-sonnet/invoke",
			expectedRawPath: "/model/claude-3-sonnet/invoke",
		},
		{
			name:            "regular model name with streaming",
			model:           "claude-3-sonnet",
			stream:          true,
			expectedPath:    "/model/claude-3-sonnet/invoke-with-response-stream",
			expectedRawPath: "/model/claude-3-sonnet/invoke-with-response-stream",
		},
		{
			name:            "inference profile ARN with slashes",
			model:           "arn:aws:bedrock:us-east-1:947123456126:application-inference-profile/xv9example4b",
			stream:          false,
			expectedPath:    "/model/arn:aws:bedrock:us-east-1:947123456126:application-inference-profile/xv9example4b/invoke",
			expectedRawPath: "/model/arn:aws:bedrock:us-east-1:947123456126:application-inference-profile%2Fxv9example4b/invoke",
		},
		{
			name:            "inference profile ARN with streaming",
			model:           "arn:aws:bedrock:us-east-1:947123456126:application-inference-profile/xv9example4b",
			stream:          true,
			expectedPath:    "/model/arn:aws:bedrock:us-east-1:947123456126:application-inference-profile/xv9example4b/invoke-with-response-stream",
			expectedRawPath: "/model/arn:aws:bedrock:us-east-1:947123456126:application-inference-profile%2Fxv9example4b/invoke-with-response-stream",
		},
		{
			name:            "foundation model ARN with colons",
			model:           "arn:aws:bedrock:us-east-1:123456789012:foundation-model/anthropic.claude-3-sonnet-20240229-v1:0",
			stream:          false,
			expectedPath:    "/model/arn:aws:bedrock:us-east-1:123456789012:foundation-model/anthropic.claude-3-sonnet-20240229-v1:0/invoke",
			expectedRawPath: "/model/arn:aws:bedrock:us-east-1:123456789012:foundation-model%2Fanthropic.claude-3-sonnet-20240229-v1:0/invoke",
		},
		{
			name:            "model ID with a colon",
			model:           "anthropic.claude-sonnet-4-5-20250929-v1:0",
			stream:          false,
			expectedPath:    "/model/anthropic.claude-sonnet-4-5-20250929-v1:0/invoke",
			expectedRawPath: "/model/anthropic.claude-sonnet-4-5-20250929-v1:0/invoke",
		},
		{
			name:            "system-defined inference profile ARN",
			model:           "arn:aws:bedrock:us-east-1:123456789012:inference-profile/us.anthropic.claude-sonnet-4-5-20250929-v1:0",
			stream:          true,
			expectedPath:    "/model/arn:aws:bedrock:us-east-1:123456789012:inference-profile/us.anthropic.claude-sonnet-4-5-20250929-v1:0/invoke-with-response-stream",
			expectedRawPath: "/model/arn:aws:bedrock:us-east-1:123456789012:inference-profile%2Fus.anthropic.claude-sonnet-4-5-20250929-v1:0/invoke-with-response-stream",
		},
		{
			name:            "model name with a space and slashes",
			model:           "x /..",
			stream:          false,
			expectedPath:    "/model/x /../invoke",
			expectedRawPath: "/model/x%20%2F../invoke",
		},
		{
			name:            "model name with a plus sign",
			model:           "a+b",
			stream:          false,
			expectedPath:    "/model/a+b/invoke",
			expectedRawPath: "/model/a+b/invoke",
		},
		{
			name:        "parent directory dot segment",
			model:       "..",
			stream:      false,
			expectedErr: `constructed path "/model/../invoke" contains dot segment ".." which is not allowed`,
		},
		{
			name:        "current directory dot segment with streaming",
			model:       ".",
			stream:      true,
			expectedErr: `constructed path "/model/./invoke-with-response-stream" contains dot segment "." which is not allowed`,
		},
		{
			name:        "parent directory dot segment with parameters",
			model:       "..;x",
			stream:      false,
			expectedErr: `constructed path "/model/..;x/invoke" contains dot segment "..;x" which is not allowed`,
		},
		{
			name:        "current directory dot segment with parameters",
			model:       ".;x",
			stream:      false,
			expectedErr: `constructed path "/model/.;x/invoke" contains dot segment ".;x" which is not allowed`,
		},
		{
			name:        "parent directory dot segment with empty parameters and streaming",
			model:       "..;",
			stream:      true,
			expectedErr: `constructed path "/model/..;/invoke-with-response-stream" contains dot segment "..;" which is not allowed`,
		},
		{
			name:            "model name with a semicolon",
			model:           "a;b",
			stream:          false,
			expectedPath:    "/model/a;b/invoke",
			expectedRawPath: "/model/a;b/invoke",
		},
		{
			name:            "model name with a dot segment after a semicolon",
			model:           "x;..",
			stream:          false,
			expectedPath:    "/model/x;../invoke",
			expectedRawPath: "/model/x;../invoke",
		},
		{
			name:        "empty model",
			model:       "",
			stream:      false,
			expectedErr: "missing required model parameter",
		},
		{
			name:        "model with only parameters",
			model:       ";x",
			stream:      false,
			expectedErr: `constructed path "/model/;x/invoke" contains segment ";x" which starts with ";" and is not allowed`,
		},
		{
			name:        "model with only a semicolon and streaming",
			model:       ";",
			stream:      true,
			expectedErr: `constructed path "/model/;/invoke-with-response-stream" contains segment ";" which starts with ";" and is not allowed`,
		},
		{
			name:        "model with only a named parameter",
			model:       ";a=b",
			stream:      false,
			expectedErr: `constructed path "/model/;a=b/invoke" contains segment ";a=b" which starts with ";" and is not allowed`,
		},
		{
			name:        "no model in the body",
			omitModel:   true,
			stream:      true,
			expectedErr: "missing required model parameter",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create a mock AWS config
			cfg := aws.Config{
				Region: "us-east-1",
				Credentials: credentials.StaticCredentialsProvider{
					Value: aws.Credentials{
						AccessKeyID:     "test-access-key",
						SecretAccessKey: "test-secret-key",
					},
				},
			}

			middleware := bedrockMiddleware(cfg)

			// Create request body
			requestBody := map[string]any{
				"model":  tc.model,
				"stream": tc.stream,
				"messages": []map[string]string{
					{"role": "user", "content": "Hello"},
				},
			}
			if tc.omitModel {
				delete(requestBody, "model")
			}

			bodyBytes, err := json.Marshal(requestBody)
			if err != nil {
				t.Fatalf("Failed to marshal request body: %v", err)
			}

			// Create HTTP request
			req, err := http.NewRequest("POST", "https://bedrock-runtime.us-east-1.amazonaws.com/v1/messages", bytes.NewReader(bodyBytes))
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}
			req.Header.Set("Content-Type", "application/json")

			// Apply middleware
			sent := false
			_, err = middleware(req, func(r *http.Request) (*http.Response, error) {
				sent = true

				// Verify the URL paths are set correctly
				if r.URL.Path != tc.expectedPath {
					t.Errorf("Expected Path %q, got %q", tc.expectedPath, r.URL.Path)
				}

				if r.URL.RawPath != tc.expectedRawPath {
					t.Errorf("Expected RawPath %q, got %q", tc.expectedRawPath, r.URL.RawPath)
				}

				// Verify that the URL string contains the properly encoded path
				urlString := r.URL.String()
				expectedURL := fmt.Sprintf("https://bedrock-runtime.us-east-1.amazonaws.com%s", tc.expectedRawPath)
				if urlString != expectedURL {
					t.Errorf("Expected URL %q, got %q", expectedURL, urlString)
				}

				// Return a dummy response
				return &http.Response{
					StatusCode: 200,
					Body:       http.NoBody,
				}, nil
			})

			if tc.expectedErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.expectedErr) {
					t.Errorf("Expected error containing %q, got %v", tc.expectedErr, err)
				}
				if sent {
					t.Error("Expected no request to be sent")
				}
				return
			}

			if err != nil {
				t.Fatalf("Middleware failed: %v", err)
			}
		})
	}
}

func TestBedrockClientModelInRequestPath(t *testing.T) {
	// An empty wire path means the request is refused.
	for model, wirePath := range map[string]string{
		";x":         "",
		".;x":        "",
		"..;x":       "",
		"../x":       "/model/..%2Fx/",
		"a;b":        "/model/a;b/",
		"a!'()*,;/b": "/model/a!'()*,;%2Fb/",
	} {
		for _, stream := range []bool{false, true} {
			t.Run(fmt.Sprintf("%q, stream %t", model, stream), func(t *testing.T) {
				var sent []string
				client := newUserProfileTestClient(t, func(w http.ResponseWriter, r *http.Request) {
					sent = append(sent, r.RequestURI)
					w.Header().Set("Content-Type", "application/json")
					w.Write([]byte(`{}`))
				})

				params := anthropic.MessageNewParams{
					Model:     anthropic.Model(model),
					MaxTokens: 1,
				}
				var err error
				method := "invoke"
				if stream {
					method = "invoke-with-response-stream"
					events := client.Messages.NewStreaming(context.Background(), params)
					for events.Next() {
					}
					err = events.Err()
				} else {
					_, err = client.Messages.New(context.Background(), params)
				}

				if wirePath == "" {
					if err == nil {
						t.Error("Expected an error")
					}
					if len(sent) != 0 {
						t.Errorf("Expected no request to be sent, got %q", sent)
					}
					return
				}
				if want := []string{wirePath + method}; !slices.Equal(sent, want) {
					t.Errorf("Expected wire paths %q, got %q", want, sent)
				}
			})
		}
	}
}

func TestBedrockBetaHeadersReRoutedThroughBody(t *testing.T) {
	// Create a mock AWS config
	cfg := aws.Config{
		Region: "us-east-1",
		Credentials: credentials.StaticCredentialsProvider{
			Value: aws.Credentials{
				AccessKeyID:     "test-access-key",
				SecretAccessKey: "test-secret-key",
			},
		},
	}

	middleware := bedrockMiddleware(cfg)

	// Create HTTP request with beta headers
	type fakeRequest struct {
		Model         string              `json:"model"`
		AnthropicBeta []string            `json:"anthropic_beta,omitempty"`
		Messages      []map[string]string `json:"messages"`
	}
	reqBody := fakeRequest{
		Model: "fake-model",
		Messages: []map[string]string{
			{"role": "user", "content": "Hello"},
		},
	}
	requestBodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		t.Fatalf("Failed to marshal request body: %v", err)
	}

	req, err := http.NewRequest("POST", "https://bedrock-runtime.us-east-1.amazonaws.com/v1/messages", bytes.NewReader(requestBodyBytes))
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Add("anthropic-beta", "beta-feature-1")
	req.Header.Add("anthropic-beta", "beta-feature-2")

	// Apply middleware
	_, err = middleware(req, func(r *http.Request) (*http.Response, error) {
		// Read the modified body
		bodyBytes, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("Failed to read request body: %v", err)
		}
		var modifiedBody fakeRequest
		err = json.Unmarshal(bodyBytes, &modifiedBody)
		if err != nil {
			t.Fatalf("Failed to unmarshal modified body: %v", err)
		}

		// Verify that the anthropic_beta field is present in the body
		expectedBetas := []string{"beta-feature-1", "beta-feature-2"}
		if len(modifiedBody.AnthropicBeta) != len(expectedBetas) {
			t.Fatalf("Expected %d beta features, got %d", len(expectedBetas), len(modifiedBody.AnthropicBeta))
		}
		for i, beta := range expectedBetas {
			if modifiedBody.AnthropicBeta[i] != beta {
				t.Errorf("Expected beta feature %q, got %q", beta, modifiedBody.AnthropicBeta[i])
			}
		}

		// Return a dummy response
		return &http.Response{
			StatusCode: 200,
			Body:       http.NoBody,
		}, nil
	})

	if err != nil {
		t.Fatalf("Middleware failed: %v", err)
	}
}

func TestBedrockBetaHeaderValuesSplitIntoBody(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("AWS_BEARER_TOKEN_BEDROCK", "")

	testCases := []struct {
		name         string
		headerValues []string
	}{
		{name: "separate header lines", headerValues: []string{"a", "b"}},
		{name: "one comma-joined value", headerValues: []string{"a,b"}},
		{name: "one comma-joined value with a space", headerValues: []string{"a, b"}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var wireBetaHeader []string
			var wireBody []byte
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				wireBetaHeader = r.Header.Values("anthropic-beta")
				var err error
				if wireBody, err = io.ReadAll(r.Body); err != nil {
					t.Errorf("Failed to read wire body: %v", err)
				}
				writeMessagesResponse(w)
			}))
			t.Cleanup(server.Close)

			client := anthropic.NewClient(
				option.WithoutEnvironmentDefaults(),
				WithConfig(makeStaticAWSConfig("us-east-1")),
				option.WithBaseURL(server.URL),
			)

			var opts []option.RequestOption
			for _, value := range tc.headerValues {
				opts = append(opts, option.WithHeaderAdd("anthropic-beta", value))
			}
			_, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
				Model:     "claude-3-sonnet",
				MaxTokens: 1,
			}, opts...)
			if err != nil {
				t.Fatalf("Request failed: %v", err)
			}

			if got := gjson.GetBytes(wireBody, "anthropic_beta").Raw; got != `["a","b"]` {
				t.Errorf("Expected anthropic_beta %s in the wire body, got %s", `["a","b"]`, got)
			}
			if len(wireBetaHeader) != 0 {
				t.Errorf("Expected no anthropic-beta header on the wire, got %q", wireBetaHeader)
			}
		})
	}
}

func TestBedrockBearerToken(t *testing.T) {
	token := "test-bearer-token"
	region := "us-west-2"

	cfg := aws.Config{
		Region:                  region,
		BearerAuthTokenProvider: NewStaticBearerTokenProvider(token),
	}
	middleware := bedrockMiddleware(cfg)

	requestBody := map[string]any{
		"model": "claude-3-sonnet",
		"messages": []map[string]string{
			{"role": "user", "content": "Hello"},
		},
	}

	bodyBytes, err := json.Marshal(requestBody)
	if err != nil {
		t.Fatalf("Failed to marshal request body: %v", err)
	}

	req, err := http.NewRequest("POST", "https://bedrock-runtime.us-west-2.amazonaws.com/v1/messages", bytes.NewReader(bodyBytes))
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	_, err = middleware(req, func(r *http.Request) (*http.Response, error) {
		authHeader := r.Header.Get("Authorization")
		expectedAuth := "Bearer " + token
		if authHeader != expectedAuth {
			t.Errorf("Expected Authorization header %q, got %q", expectedAuth, authHeader)
		}

		if r.Header.Get("X-Amz-Date") != "" {
			t.Error("Expected no AWS SigV4 headers when using bearer token")
		}

		return &http.Response{
			StatusCode: 200,
			Body:       http.NoBody,
		}, nil
	})

	if err != nil {
		t.Fatalf("Middleware failed: %v", err)
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestBedrockAuthModeResolution(t *testing.T) {
	const providerToken = "provider-token"
	const envToken = "env-token"

	tests := []struct {
		name         string
		envToken     string
		preference   []string
		credentials  bool
		provider     bool
		wantBearer   string
		wantProvider bool
	}{
		{
			name:        "an SSO token provider beside static credentials signs with SigV4",
			credentials: true,
			provider:    true,
		},
		{
			name:        "the environment token wins over credentials and a provider",
			envToken:    envToken,
			credentials: true,
			provider:    true,
			wantBearer:  envToken,
		},
		{
			name:         "an auth scheme preference led by httpBearerAuth uses the provider",
			preference:   []string{"httpBearerAuth", "sigv4"},
			credentials:  true,
			provider:     true,
			wantBearer:   providerToken,
			wantProvider: true,
		},
		{
			name:         "a provider without credentials uses the provider",
			provider:     true,
			wantBearer:   providerToken,
			wantProvider: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ANTHROPIC_API_KEY", "")
			t.Setenv("AWS_BEARER_TOKEN_BEDROCK", tt.envToken)

			providerCalled := false
			cfg := aws.Config{Region: "us-east-1", AuthSchemePreference: tt.preference}
			if tt.credentials {
				cfg.Credentials = makeStaticAWSConfig("us-east-1").Credentials
			}
			if tt.provider {
				cfg.BearerAuthTokenProvider = bearer.TokenProviderFunc(func(context.Context) (bearer.Token, error) {
					providerCalled = true
					return bearer.Token{Value: providerToken}, nil
				})
			}

			var gotAuth string
			transport := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
				gotAuth = r.Header.Get("Authorization")
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(`{}`)),
					Request:    r,
				}, nil
			})

			client := anthropic.NewClient(
				WithConfig(cfg),
				option.WithHTTPClient(&http.Client{Transport: transport}),
			)
			_, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
				Model:     "claude-3-sonnet",
				MaxTokens: 1,
			})
			if err != nil {
				t.Fatalf("request failed: %v", err)
			}

			if tt.wantBearer != "" {
				if gotAuth != "Bearer "+tt.wantBearer {
					t.Errorf("expected a bearer Authorization header with the expected token, got scheme %q", strings.SplitN(gotAuth, " ", 2)[0])
				}
			} else if !strings.HasPrefix(gotAuth, "AWS4-HMAC-SHA256 ") {
				t.Errorf("expected a SigV4 Authorization header, got scheme %q", strings.SplitN(gotAuth, " ", 2)[0])
			}
			if providerCalled != tt.wantProvider {
				t.Errorf("bearer provider called = %v, want %v", providerCalled, tt.wantProvider)
			}
		})
	}
}

// TestBedrockWithConfigRequiresCredentials verifies that a config with no
// bearer token and no AWS credentials fails with a clear setup error rather
// than a nil-pointer panic on the first request.
func TestBedrockWithConfigRequiresCredentials(t *testing.T) {
	t.Setenv("AWS_BEARER_TOKEN_BEDROCK", "")

	client := anthropic.NewClient(
		option.WithoutEnvironmentDefaults(),
		WithConfig(aws.Config{Region: "us-east-1"}),
	)

	_, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     "claude-3-sonnet",
		MaxTokens: 1,
	})

	if err == nil || !strings.Contains(err.Error(), "expected AWS credentials to be set") {
		t.Fatalf("Expected credentials error, got: %v", err)
	}
}

// --- EventStream → SSE response normalization tests ---

// encodeChunkFrame writes an EventStream "chunk" event frame whose payload
// carries the given Anthropic event JSON, the way Bedrock streams responses.
func encodeChunkFrame(t *testing.T, w io.Writer, eventJSON string) {
	t.Helper()
	payload, err := json.Marshal(eventstreamChunk{Bytes: base64.StdEncoding.EncodeToString([]byte(eventJSON))})
	if err != nil {
		t.Fatalf("Failed to marshal chunk payload: %v", err)
	}
	msg := eventstream.Message{Payload: payload}
	msg.Headers.Set(eventstreamapi.MessageTypeHeader, eventstream.StringValue(eventstreamapi.EventMessageType))
	msg.Headers.Set(eventstreamapi.EventTypeHeader, eventstream.StringValue("chunk"))
	if err := eventstream.NewEncoder().Encode(w, msg); err != nil {
		t.Fatalf("Failed to encode event frame: %v", err)
	}
}

// encodeExceptionFrame writes an EventStream exception frame, the way Bedrock
// reports mid-stream errors such as throttling.
func encodeExceptionFrame(t *testing.T, w io.Writer, exceptionType, message string) {
	t.Helper()
	payload, err := json.Marshal(map[string]string{"message": message})
	if err != nil {
		t.Fatalf("Failed to marshal exception payload: %v", err)
	}
	msg := eventstream.Message{Payload: payload}
	msg.Headers.Set(eventstreamapi.MessageTypeHeader, eventstream.StringValue(eventstreamapi.ExceptionMessageType))
	msg.Headers.Set(eventstreamapi.ExceptionTypeHeader, eventstream.StringValue(exceptionType))
	if err := eventstream.NewEncoder().Encode(w, msg); err != nil {
		t.Fatalf("Failed to encode exception frame: %v", err)
	}
}

// encodeErrorFrame writes an EventStream error frame, which carries its code
// and message in headers rather than the payload.
func encodeErrorFrame(t *testing.T, w io.Writer, code, message string) {
	t.Helper()
	msg := eventstream.Message{}
	msg.Headers.Set(eventstreamapi.MessageTypeHeader, eventstream.StringValue(eventstreamapi.ErrorMessageType))
	msg.Headers.Set(eventstreamapi.ErrorCodeHeader, eventstream.StringValue(code))
	msg.Headers.Set(eventstreamapi.ErrorMessageHeader, eventstream.StringValue(message))
	if err := eventstream.NewEncoder().Encode(w, msg); err != nil {
		t.Fatalf("Failed to encode error frame: %v", err)
	}
}

// applyStreamingMiddleware runs bedrockMiddleware over a fake streaming
// request, with the wire responding with the given EventStream body, and
// returns the response the middleware produced.
func applyStreamingMiddleware(t *testing.T, frames *bytes.Buffer) *http.Response {
	t.Helper()
	middleware := bedrockMiddleware(makeStaticAWSConfig("us-east-1"))

	body := `{"model": "claude-3-sonnet", "stream": true, "messages": [{"role": "user", "content": "Hello"}]}`
	req, err := http.NewRequest("POST", "https://bedrock-runtime.us-east-1.amazonaws.com/v1/messages", strings.NewReader(body))
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	res, err := middleware(req, func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: 200,
			Header:     http.Header{"Content-Type": []string{"application/vnd.amazon.eventstream"}},
			Body:       io.NopCloser(frames),
		}, nil
	})
	if err != nil {
		t.Fatalf("Middleware failed: %v", err)
	}
	return res
}

func TestBedrockStreamingResponseNormalizedToSSE(t *testing.T) {
	messageStartJSON := `{"type":"message_start","message":{"id":"msg_test"}}`
	deltaJSON := `{"type":"content_block_delta","delta":{"type":"text_delta","text":"Hi"}}`
	frames := &bytes.Buffer{}
	encodeChunkFrame(t, frames, messageStartJSON)
	encodeChunkFrame(t, frames, deltaJSON)

	res := applyStreamingMiddleware(t, frames)

	if got := res.Header.Get("Content-Type"); got != "text/event-stream" {
		t.Errorf("Expected Content-Type %q, got %q", "text/event-stream", got)
	}
	sse, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("Failed to read normalized body: %v", err)
	}
	expected := "event: message_start\ndata: " + messageStartJSON + "\n\n" +
		"event: content_block_delta\ndata: " + deltaJSON + "\n\n"
	if string(sse) != expected {
		t.Errorf("Expected SSE body %q, got %q", expected, string(sse))
	}
}

func TestBedrockStreamingErrorFramesNormalizedToSSEError(t *testing.T) {
	messageStartJSON := `{"type":"message_start","message":{"id":"msg_test"}}`
	tests := map[string]struct {
		encode    func(t *testing.T, w io.Writer)
		errorJSON string
	}{
		"exception frame": {
			encode: func(t *testing.T, w io.Writer) {
				encodeExceptionFrame(t, w, "throttlingException", "Too many requests")
			},
			errorJSON: `{"type":"error","error":{"type":"throttlingException","message":"Too many requests"}}`,
		},
		"error frame": {
			encode: func(t *testing.T, w io.Writer) {
				encodeErrorFrame(t, w, "InternalFailure", "Something went wrong")
			},
			errorJSON: `{"type":"error","error":{"type":"InternalFailure","message":"Something went wrong"}}`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			frames := &bytes.Buffer{}
			encodeChunkFrame(t, frames, messageStartJSON)
			tt.encode(t, frames)

			res := applyStreamingMiddleware(t, frames)

			sse, err := io.ReadAll(res.Body)
			if err != nil {
				t.Fatalf("Failed to read normalized body: %v", err)
			}
			expected := "event: message_start\ndata: " + messageStartJSON + "\n\n" +
				"event: error\ndata: " + tt.errorJSON + "\n\n"
			if string(sse) != expected {
				t.Errorf("Expected SSE body %q, got %q", expected, string(sse))
			}
		})
	}
}

func TestBedrockStreamingMalformedFrameSurfacesAsBodyError(t *testing.T) {
	messageStartJSON := `{"type":"message_start","message":{"id":"msg_test"}}`
	frames := &bytes.Buffer{}
	encodeChunkFrame(t, frames, messageStartJSON)
	if err := eventstream.NewEncoder().Encode(frames, eventstream.Message{}); err != nil {
		t.Fatalf("Failed to encode frame: %v", err)
	}

	res := applyStreamingMiddleware(t, frames)

	sse, err := io.ReadAll(res.Body)
	if err == nil {
		t.Fatal("Expected an error reading a stream containing a malformed frame")
	}
	expectedSSE := "event: message_start\ndata: " + messageStartJSON + "\n\n"
	if string(sse) != expectedSSE {
		t.Errorf("Expected SSE body %q before the error, got %q", expectedSSE, string(sse))
	}
}

// --- Middleware ordering tests ---

// TestBedrockUserMiddlewareObservesAnthropicShape verifies the documented
// ordering: middleware registered before the Bedrock option observes the
// Anthropic-shaped, unsigned request, while the wire receives the rewritten,
// signed Bedrock request.
func TestBedrockUserMiddlewareObservesAnthropicShape(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("AWS_BEARER_TOKEN_BEDROCK", "")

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
		writeMessagesResponse(w)
	}))
	t.Cleanup(server.Close)

	var observedPath, observedAuth, observedVersion string
	var observedBody map[string]any
	spy := func(r *http.Request, next option.MiddlewareNext) (*http.Response, error) {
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

	client := anthropic.NewClient(
		option.WithoutEnvironmentDefaults(),
		option.WithMiddleware(spy),
		WithConfig(makeStaticAWSConfig("us-east-1")),
		option.WithBaseURL(server.URL),
	)

	_, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     "claude-3-sonnet",
		MaxTokens: 1,
	})
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}

	// The spy (outside the Bedrock adaptation) sees the Anthropic shape.
	if observedPath != "/v1/messages" {
		t.Errorf("Expected middleware to observe path %q, got %q", "/v1/messages", observedPath)
	}
	if observedBody["model"] != "claude-3-sonnet" {
		t.Errorf("Expected middleware to observe model in body, got %v", observedBody["model"])
	}
	if observedAuth != "" {
		t.Errorf("Expected middleware to observe no Authorization header, got %q", observedAuth)
	}

	// The wire sees the rewritten, signed Bedrock shape.
	if wirePath != "/model/claude-3-sonnet/invoke" {
		t.Errorf("Expected wire path %q, got %q", "/model/claude-3-sonnet/invoke", wirePath)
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
	if !strings.HasPrefix(wireAuth, "AWS4-HMAC-SHA256") {
		t.Errorf("Expected SigV4 Authorization on the wire, got %q", wireAuth)
	}
}

func TestBedrockBodyAPIVersion(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("AWS_BEARER_TOKEN_BEDROCK", "")

	tests := map[string]struct {
		option option.RequestOption
		want   any
	}{
		"a header the caller set":     {option.WithHeader("anthropic-version", "2030-01-01"), "2030-01-01"},
		"a header the caller removed": {option.WithHeaderDel("anthropic-version"), nil},
		"a body value the caller set": {option.WithJSONSet("anthropic_version", "2030-01-02"), "2030-01-02"},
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
				writeMessagesResponse(w)
			}))
			t.Cleanup(server.Close)

			client := anthropic.NewClient(
				option.WithoutEnvironmentDefaults(),
				WithConfig(makeStaticAWSConfig("us-east-1")),
				option.WithBaseURL(server.URL),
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

// TestBedrockStreamingEndToEnd verifies that an EventStream wire response
// decodes into the same stream events a first-party SSE response would.
func TestBedrockStreamingEndToEnd(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("AWS_BEARER_TOKEN_BEDROCK", "")

	eventJSONs := []string{
		`{"type":"message_start","message":{"id":"msg_test","type":"message","role":"assistant","content":[],"model":"claude-3-sonnet","usage":{"input_tokens":1,"output_tokens":1}}}`,
		`{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`,
		`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Hi"}}`,
		`{"type":"content_block_stop","index":0}`,
		`{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":2}}`,
		`{"type":"message_stop"}`,
	}
	frames := &bytes.Buffer{}
	for _, eventJSON := range eventJSONs {
		encodeChunkFrame(t, frames, eventJSON)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/vnd.amazon.eventstream")
		w.Write(frames.Bytes())
	}))
	t.Cleanup(server.Close)

	client := anthropic.NewClient(
		option.WithoutEnvironmentDefaults(),
		WithConfig(makeStaticAWSConfig("us-east-1")),
		option.WithBaseURL(server.URL),
	)

	stream := client.Messages.NewStreaming(context.Background(), anthropic.MessageNewParams{
		Model:     "claude-3-sonnet",
		MaxTokens: 1,
	})

	var gotTypes []string
	for stream.Next() {
		gotTypes = append(gotTypes, string(stream.Current().Type))
	}
	if err := stream.Err(); err != nil {
		t.Fatalf("Expected no stream error, got: %v", err)
	}

	expectedTypes := []string{
		"message_start", "content_block_start", "content_block_delta",
		"content_block_stop", "message_delta", "message_stop",
	}
	if len(gotTypes) != len(expectedTypes) {
		t.Fatalf("Expected %d events %v, got %d: %v", len(expectedTypes), expectedTypes, len(gotTypes), gotTypes)
	}
	for i, expected := range expectedTypes {
		if gotTypes[i] != expected {
			t.Errorf("Expected event %d to be %q, got %q", i, expected, gotTypes[i])
		}
	}
}

// TestBedrockStreamingExceptionEndToEnd verifies that a mid-stream Bedrock
// exception surfaces the same API error a first-party SSE error event would,
// after the events that preceded it.
func TestBedrockStreamingExceptionEndToEnd(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("AWS_BEARER_TOKEN_BEDROCK", "")

	frames := &bytes.Buffer{}
	encodeChunkFrame(t, frames, `{"type":"message_start","message":{"id":"msg_test","type":"message","role":"assistant","content":[],"model":"claude-3-sonnet","usage":{"input_tokens":1,"output_tokens":1}}}`)
	encodeExceptionFrame(t, frames, "throttlingException", "Too many requests")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/vnd.amazon.eventstream")
		w.Write(frames.Bytes())
	}))
	t.Cleanup(server.Close)

	client := anthropic.NewClient(
		option.WithoutEnvironmentDefaults(),
		WithConfig(makeStaticAWSConfig("us-east-1")),
		option.WithBaseURL(server.URL),
		option.WithMaxRetries(0),
	)

	stream := client.Messages.NewStreaming(context.Background(), anthropic.MessageNewParams{
		Model:     "claude-3-sonnet",
		MaxTokens: 1,
	})

	var gotTypes []string
	for stream.Next() {
		gotTypes = append(gotTypes, string(stream.Current().Type))
	}
	if len(gotTypes) != 1 || gotTypes[0] != "message_start" {
		t.Errorf("Expected events [message_start] before the error, got %v", gotTypes)
	}

	var apiErr *anthropic.Error
	if !errors.As(stream.Err(), &apiErr) {
		t.Fatalf("Expected *anthropic.Error, got %T: %v", stream.Err(), stream.Err())
	}
	if errorType := gjson.Get(apiErr.RawJSON(), "error.type").String(); errorType != "throttlingException" {
		t.Errorf("Expected error type %q, got %q", "throttlingException", errorType)
	}
	if message := gjson.Get(apiErr.RawJSON(), "error.message").String(); message != "Too many requests" {
		t.Errorf("Expected error message %q, got %q", "Too many requests", message)
	}
}

// TestBedrockClientIgnoresConfigStore is a regression test for the
// first-party credential chain leaking into Bedrock clients: a client
// constructed with static AWS credentials must never consult the shared
// config store (ANTHROPIC_CONFIG_DIR), so no store-derived value — the
// resolvable profile's workspace id or its access token — may reach the
// wire. Authorization must stay a SigV4 signature from the static AWS
// credentials.
func TestBedrockClientIgnoresConfigStore(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("ANTHROPIC_AUTH_TOKEN", "")
	unsetEnv(t, "ANTHROPIC_PROFILE")
	unsetEnv(t, "ANTHROPIC_FEDERATION_RULE_ID")
	unsetEnv(t, "ANTHROPIC_ORGANIZATION_ID")
	unsetEnv(t, "ANTHROPIC_IDENTITY_TOKEN")
	unsetEnv(t, "ANTHROPIC_IDENTITY_TOKEN_FILE")
	unsetEnv(t, "ANTHROPIC_WORKSPACE_ID")
	t.Setenv("AWS_BEARER_TOKEN_BEDROCK", "")
	writeFakeConfigStore(t)

	var wireHeaders http.Header
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wireHeaders = r.Header.Clone()
		writeMessagesResponse(w)
	}))
	t.Cleanup(server.Close)

	client := anthropic.NewClient(
		WithConfig(makeStaticAWSConfig("us-east-1")),
		option.WithBaseURL(server.URL),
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
	if auth := wireHeaders.Get("Authorization"); !strings.HasPrefix(auth, "AWS4-HMAC-SHA256 Credential=test-access-key/") {
		t.Errorf("Expected SigV4 Authorization from the static AWS credentials, got %q", auth)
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

// TestBedrockNonJSONBodyPassesThroughUntouched verifies that a raw,
// non-JSON request body reaches the wire byte-for-byte and is still
// SigV4-signed, rather than being replaced by injected JSON fields.
func TestBedrockNonJSONBodyPassesThroughUntouched(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("AWS_BEARER_TOKEN_BEDROCK", "")

	payload := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0x00, 0x01, 0x02, 0xff}

	var wireBody []byte
	var wireAuth, wireContentType string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wireAuth = r.Header.Get("Authorization")
		wireContentType = r.Header.Get("Content-Type")
		var err error
		if wireBody, err = io.ReadAll(r.Body); err != nil {
			t.Errorf("Failed to read wire body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{}`))
	}))
	t.Cleanup(server.Close)

	client := anthropic.NewClient(
		option.WithoutEnvironmentDefaults(),
		WithConfig(makeStaticAWSConfig("us-east-1")),
		option.WithBaseURL(server.URL),
	)

	var res map[string]any
	err := client.Post(context.Background(), "/model/anthropic.claude-sonnet-4-5-20250929-v1:0/invoke", nil, &res,
		option.WithRequestBody("application/octet-stream", bytes.NewReader(payload)),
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
	if !strings.HasPrefix(wireAuth, "AWS4-HMAC-SHA256") {
		t.Errorf("Expected SigV4 Authorization on the wire, got %q", wireAuth)
	}
}

func TestBedrockTextCompletionsPathNotRewritten(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("AWS_BEARER_TOKEN_BEDROCK", "")

	var wirePath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wirePath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{}`))
	}))
	t.Cleanup(server.Close)

	client := anthropic.NewClient(
		option.WithoutEnvironmentDefaults(),
		WithConfig(makeStaticAWSConfig("us-east-1")),
		option.WithBaseURL(server.URL),
	)

	var res map[string]any
	err := client.Post(context.Background(), "/v1/complete", map[string]any{"model": "claude-3-sonnet"}, &res)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}

	if wirePath != "/v1/complete" {
		t.Errorf("Expected wire path %q, got %q", "/v1/complete", wirePath)
	}
}

func newUserProfileTestClient(t *testing.T, handler http.HandlerFunc) anthropic.Client {
	t.Helper()
	t.Setenv("AWS_BEARER_TOKEN_BEDROCK", "")

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	return anthropic.NewClient(
		WithConfig(makeStaticAWSConfig("us-east-1")),
		option.WithBaseURL(server.URL),
		option.WithMaxRetries(0),
	)
}

func TestBedrockRejectsUserProfilesAPI(t *testing.T) {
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
				t.Errorf("expected the User Profiles API error, got %v", err)
			}
			if requests != 0 {
				t.Errorf("expected no request to be sent, got %d", requests)
			}
		})
	}
}

func TestBedrockRejectsAdminAPI(t *testing.T) {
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

func TestBedrockSendsAnyRawRequest(t *testing.T) {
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

func TestBedrockSendsUserProfileIDInBody(t *testing.T) {
	var gotHeader string
	var gotBody []byte
	client := newUserProfileTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotBody, _ = io.ReadAll(r.Body)
		gotHeader = r.Header.Get("anthropic-user-profile-id")
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{}`))
	})

	_, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:         "claude-sonnet-4-6-20250514",
		MaxTokens:     1,
		UserProfileID: anthropic.String("uprof_1"),
	})
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if got := gjson.GetBytes(gotBody, "user_profile_id").String(); got != "uprof_1" {
		t.Errorf("body user_profile_id = %q, want %q; body: %s", got, "uprof_1", gotBody)
	}
	if gotHeader != "" {
		t.Errorf("anthropic-user-profile-id = %q, want no header", gotHeader)
	}
}

func TestBedrockOmitsUnsetUserProfileID(t *testing.T) {
	var gotBody []byte
	client := newUserProfileTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{}`))
	})

	_, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     "claude-sonnet-4-6-20250514",
		MaxTokens: 1,
	})
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if gjson.GetBytes(gotBody, "user_profile_id").Exists() {
		t.Errorf("expected no user_profile_id in the body, got %s", gotBody)
	}
}

// --- CountTokens tests ---

const countableModel = "anthropic.claude-haiku-4-5-20251001-v1:0"

func countTokensParams() anthropic.MessageCountTokensParams {
	return anthropic.MessageCountTokensParams{Model: countableModel}
}

type receivedRequest struct {
	Path    string
	URI     string
	Headers http.Header
	Body    []byte
}

// newCountTokensTestClient returns a Bedrock client whose requests go to handler,
// and the requests that handler received. The options in outer come before the
// Bedrock option.
func newCountTokensTestClient(t *testing.T, cfg aws.Config, handler http.HandlerFunc, outer ...option.RequestOption) (anthropic.Client, *[]receivedRequest) {
	t.Helper()
	t.Setenv("AWS_BEARER_TOKEN_BEDROCK", "")

	var requests []receivedRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("failed to read wire body: %v", err)
		}
		requests = append(requests, receivedRequest{Path: r.URL.Path, URI: r.RequestURI, Headers: r.Header.Clone(), Body: body})
		handler(w, r)
	}))
	t.Cleanup(server.Close)

	return anthropic.NewClient(append(outer, WithConfig(cfg), option.WithBaseURL(server.URL))...), &requests
}

func respondJSON(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		io.WriteString(w, body)
	}
}

// countedInvokeBody returns the InvokeModel body that a CountTokens request
// body holds, and fails the test if it holds anything else.
func countedInvokeBody(t *testing.T, countTokensBody []byte) []byte {
	t.Helper()
	var request struct {
		Input struct {
			InvokeModel struct {
				Body string `json:"body"`
			} `json:"invokeModel"`
		} `json:"input"`
	}
	decoder := json.NewDecoder(bytes.NewReader(countTokensBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		t.Fatalf("not a CountTokens request body: %v; body: %s", err, countTokensBody)
	}
	invokeBody, err := base64.StdEncoding.DecodeString(request.Input.InvokeModel.Body)
	if err != nil {
		t.Fatalf("input.invokeModel.body is not base64: %v", err)
	}
	return invokeBody
}

// sortedJSON returns data with its object keys sorted and its whitespace removed.
func sortedJSON(t *testing.T, data string) string {
	t.Helper()
	var value any
	if err := json.Unmarshal([]byte(data), &value); err != nil {
		t.Fatalf("failed to decode %s: %v", data, err)
	}
	sorted, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("failed to encode %v: %v", value, err)
	}
	return string(sorted)
}

func TestBedrockCountTokensCallsBedrockCountTokens(t *testing.T) {
	ctx := context.Background()
	body := []option.RequestOption{
		option.WithHeader("anthropic-version", "2030-01-01"),
		option.WithJSONSet("system", "Réponds en français."),
		option.WithJSONSet("messages", []map[string]string{{"role": "user", "content": "héllo 世界 🙂"}}),
		option.WithJSONSet("tools", []map[string]string{{"name": "get_weather"}}),
	}

	tests := []struct {
		name           string
		send           func(client anthropic.Client) (int64, error)
		wantInvokeBody string
	}{
		{
			name: "messages",
			send: func(client anthropic.Client) (int64, error) {
				count, err := client.Messages.CountTokens(ctx, countTokensParams(), body...)
				if err != nil {
					return 0, err
				}
				return count.InputTokens, nil
			},
			wantInvokeBody: `{
				"anthropic_version": "2030-01-01",
				"max_tokens": 1024,
				"system": "Réponds en français.",
				"messages": [{"role": "user", "content": "héllo 世界 🙂"}],
				"tools": [{"name": "get_weather"}]
			}`,
		},
		{
			name: "beta messages",
			send: func(client anthropic.Client) (int64, error) {
				betas := option.WithHeader("anthropic-beta", "beta-feature-1,beta-feature-2")
				count, err := client.Beta.Messages.CountTokens(ctx, anthropic.BetaMessageCountTokensParams{Model: countableModel}, append(body, betas)...)
				if err != nil {
					return 0, err
				}
				return count.InputTokens, nil
			},
			wantInvokeBody: `{
				"anthropic_version": "2030-01-01",
				"anthropic_beta": ["beta-feature-1", "beta-feature-2"],
				"max_tokens": 1024,
				"system": "Réponds en français.",
				"messages": [{"role": "user", "content": "héllo 世界 🙂"}],
				"tools": [{"name": "get_weather"}]
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, requests := newCountTokensTestClient(t, makeStaticAWSConfig("us-east-1"), respondJSON(http.StatusOK, `{"inputTokens":42}`))

			inputTokens, err := tt.send(client)

			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			if inputTokens != 42 {
				t.Errorf("InputTokens = %d, want 42", inputTokens)
			}
			if len(*requests) != 1 {
				t.Fatalf("got %d requests, want 1", len(*requests))
			}
			wire := (*requests)[0]
			if want := "/model/anthropic.claude-haiku-4-5-20251001-v1:0/count-tokens"; wire.Path != want {
				t.Errorf("path = %q, want %q", wire.Path, want)
			}
			if got, want := sortedJSON(t, string(countedInvokeBody(t, wire.Body))), sortedJSON(t, tt.wantInvokeBody); got != want {
				t.Errorf("InvokeModel body differs:\n got: %s\nwant: %s", got, want)
			}
			for _, name := range []string{"anthropic-version", "anthropic-beta"} {
				if got := wire.Headers.Values(name); len(got) != 0 {
					t.Errorf("expected no %s header on the wire, got %q", name, got)
				}
			}
		})
	}
}

func TestBedrockCountTokensMaxTokens(t *testing.T) {
	thinking := func(budget int) option.RequestOption {
		return option.WithJSONSet("thinking", map[string]any{"type": "enabled", "budget_tokens": budget})
	}

	tests := []struct {
		name string
		opts []option.RequestOption
		want int64
	}{
		{name: "no thinking", want: 1024},
		{name: "adaptive thinking", opts: []option.RequestOption{option.WithJSONSet("thinking", map[string]any{"type": "adaptive"})}, want: 1024},
		{name: "a thinking budget below the default", opts: []option.RequestOption{thinking(512)}, want: 1024},
		{name: "a thinking budget equal to the default", opts: []option.RequestOption{thinking(1024)}, want: 1025},
		{name: "a thinking budget above the default", opts: []option.RequestOption{thinking(2048)}, want: 2049},
		{name: "a value the caller set", opts: []option.RequestOption{thinking(2048), option.WithJSONSet("max_tokens", 5)}, want: 5},
		{name: "a null the caller set", opts: []option.RequestOption{option.WithJSONSet("max_tokens", nil)}, want: 1024},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, requests := newCountTokensTestClient(t, makeStaticAWSConfig("us-east-1"), respondJSON(http.StatusOK, `{"inputTokens":42}`))

			_, err := client.Messages.CountTokens(context.Background(), countTokensParams(), tt.opts...)

			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			invokeBody := countedInvokeBody(t, (*requests)[0].Body)
			if got := gjson.GetBytes(invokeBody, "max_tokens"); got.Type != gjson.Number || got.Int() != tt.want {
				t.Errorf("max_tokens = %s, want %d", got.Raw, tt.want)
			}
		})
	}
}

func TestBedrockCountTokensBodyAPIVersionWinsOverTheHeader(t *testing.T) {
	client, requests := newCountTokensTestClient(t, makeStaticAWSConfig("us-east-1"), respondJSON(http.StatusOK, `{"inputTokens":42}`))

	_, err := client.Messages.CountTokens(context.Background(), countTokensParams(),
		option.WithHeader("anthropic-version", "2030-01-01"),
		option.WithJSONSet("anthropic_version", "2030-01-02"),
	)

	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	invokeBody := countedInvokeBody(t, (*requests)[0].Body)
	if got, want := gjson.GetBytes(invokeBody, "anthropic_version").String(), "2030-01-02"; got != want {
		t.Errorf("anthropic_version = %q, want %q", got, want)
	}
}

func TestBedrockCountTokensEscapesModelLikeInvoke(t *testing.T) {
	ctx := context.Background()
	const model = "arn:aws:bedrock:us-east-1:947123456126:application-inference-profile/xv9example4b"
	client, requests := newCountTokensTestClient(t, makeStaticAWSConfig("us-east-1"), respondJSON(http.StatusOK, `{}`))

	_, invokeErr := client.Messages.New(ctx, anthropic.MessageNewParams{Model: model, MaxTokens: 1})
	_, countErr := client.Messages.CountTokens(ctx, anthropic.MessageCountTokensParams{Model: model})

	if invokeErr != nil || countErr != nil {
		t.Fatalf("requests failed: %v, %v", invokeErr, countErr)
	}
	invokeModel, _ := strings.CutSuffix((*requests)[0].URI, "/invoke")
	countModel, isCount := strings.CutSuffix((*requests)[1].URI, "/count-tokens")
	if !isCount || countModel != invokeModel {
		t.Errorf("request URI = %q, want %q", (*requests)[1].URI, invokeModel+"/count-tokens")
	}
}

func TestBedrockCountTokensModelInRequestPath(t *testing.T) {
	// An empty wire path means the request is refused.
	for model, wirePath := range map[string]string{
		countableModel:                       "/model/anthropic.claude-haiku-4-5-20251001-v1:0/count-tokens",
		"foundation-model/" + countableModel: "/model/foundation-model%2Fanthropic.claude-haiku-4-5-20251001-v1:0/count-tokens",
		"../x":                               "/model/..%2Fx/count-tokens",
		"a;b":                                "/model/a;b/count-tokens",
		"":                                   "",
		".":                                  "",
		"..":                                 "",
		"..;x":                               "",
		";x":                                 "",
	} {
		t.Run(fmt.Sprintf("%q", model), func(t *testing.T) {
			client, requests := newCountTokensTestClient(t, makeStaticAWSConfig("us-east-1"), respondJSON(http.StatusOK, `{"inputTokens":42}`), option.WithMaxRetries(0))

			params := countTokensParams()
			params.Model = anthropic.Model(model)

			_, err := client.Messages.CountTokens(context.Background(), params)

			if wirePath == "" {
				if err == nil {
					t.Error("expected an error")
				}
				if len(*requests) != 0 {
					t.Errorf("expected no request to be sent, got %q", (*requests)[0].URI)
				}
				return
			}
			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			if got := (*requests)[0].URI; got != wirePath {
				t.Errorf("request URI = %q, want %q", got, wirePath)
			}
		})
	}
}

func TestBedrockOnlyCountTokensLeavesOutTheUserProfileID(t *testing.T) {
	ctx := context.Background()
	profileID := anthropic.String("uprof_1")
	profileHeader := option.WithHeader("anthropic-user-profile-id", "uprof_1")

	tests := []struct {
		name       string
		outer      []option.RequestOption
		send       func(client anthropic.Client) error
		wantMethod string
		want       string // the InvokeModel body's user_profile_id; "" when the field must be absent
	}{
		{
			name: "messages",
			send: func(client anthropic.Client) error {
				_, err := client.Messages.New(ctx, anthropic.MessageNewParams{
					Model: countableModel, MaxTokens: 1, UserProfileID: profileID,
				})
				return err
			},
			wantMethod: "invoke",
			want:       "uprof_1",
		},
		{
			name: "streaming",
			send: func(client anthropic.Client) error {
				events := client.Messages.NewStreaming(ctx, anthropic.MessageNewParams{
					Model: countableModel, MaxTokens: 1, UserProfileID: profileID,
				})
				for events.Next() {
				}
				return events.Err()
			},
			wantMethod: "invoke-with-response-stream",
			want:       "uprof_1",
		},
		{
			name: "count tokens",
			send: func(client anthropic.Client) error {
				params := countTokensParams()
				params.UserProfileID = profileID
				_, err := client.Messages.CountTokens(ctx, params)
				return err
			},
			wantMethod: "count-tokens",
		},
		{
			name: "beta count tokens",
			send: func(client anthropic.Client) error {
				_, err := client.Beta.Messages.CountTokens(ctx, anthropic.BetaMessageCountTokensParams{
					Model:         countableModel,
					UserProfileID: profileID,
				})
				return err
			},
			wantMethod: "count-tokens",
		},
		{
			name: "count tokens with a request header",
			send: func(client anthropic.Client) error {
				_, err := client.Messages.CountTokens(ctx, countTokensParams(), profileHeader)
				return err
			},
			wantMethod: "count-tokens",
		},
		{
			name:  "count tokens with a client header",
			outer: []option.RequestOption{profileHeader},
			send: func(client anthropic.Client) error {
				_, err := client.Messages.CountTokens(ctx, countTokensParams())
				return err
			},
			wantMethod: "count-tokens",
		},
		{
			name: "count tokens with an ID the caller put in the body",
			send: func(client anthropic.Client) error {
				_, err := client.Messages.CountTokens(ctx, countTokensParams(), option.WithJSONSet("user_profile_id", "uprof_caller"))
				return err
			},
			wantMethod: "count-tokens",
			want:       "uprof_caller",
		},
		{
			name: "count tokens with one ID in the body and another in the header",
			send: func(client anthropic.Client) error {
				params := countTokensParams()
				params.UserProfileID = profileID
				_, err := client.Messages.CountTokens(ctx, params, option.WithJSONSet("user_profile_id", "uprof_caller"))
				return err
			},
			wantMethod: "count-tokens",
			want:       "uprof_caller",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, requests := newCountTokensTestClient(t, makeStaticAWSConfig("us-east-1"), respondJSON(http.StatusOK, `{"inputTokens":42}`), tt.outer...)

			if err := tt.send(client); err != nil {
				t.Fatalf("request failed: %v", err)
			}

			if len(*requests) != 1 {
				t.Fatalf("got %d requests, want 1", len(*requests))
			}
			wire := (*requests)[0]
			if want := "/model/" + countableModel + "/" + tt.wantMethod; wire.Path != want {
				t.Errorf("path = %q, want %q", wire.Path, want)
			}
			if got := wire.Headers.Values("anthropic-user-profile-id"); len(got) != 0 {
				t.Errorf("expected no anthropic-user-profile-id header on the wire, got %q", got)
			}
			invokeBody := wire.Body
			if tt.wantMethod == "count-tokens" {
				invokeBody = countedInvokeBody(t, wire.Body)
			}
			field := gjson.GetBytes(invokeBody, "user_profile_id")
			if field.Exists() != (tt.want != "") || field.String() != tt.want {
				t.Errorf("user_profile_id = %s, want %q; body: %s", field.Raw, tt.want, invokeBody)
			}
		})
	}
}

func TestBedrockCountTokensSignatureCoversTheWrappedBody(t *testing.T) {
	t.Setenv("AWS_BEARER_TOKEN_BEDROCK", "")
	cfg := makeStaticAWSConfig("us-east-1")
	var sentBody []byte
	var sentAuth, signedAsSent string
	transport := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		var err error
		if sentBody, err = io.ReadAll(r.Body); err != nil {
			return nil, err
		}
		sentAuth, signedAsSent = r.Header.Get("Authorization"), sigV4Authorization(t, cfg, r, sentBody)
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{"inputTokens":42}`)),
			Request:    r,
		}, nil
	})
	client := anthropic.NewClient(WithConfig(cfg), option.WithHTTPClient(&http.Client{Transport: transport}))

	_, err := client.Messages.CountTokens(context.Background(), countTokensParams())

	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	countedInvokeBody(t, sentBody)
	if sentAuth != signedAsSent {
		t.Errorf("signature does not cover the request as sent:\n sent: %s\n want: %s", sentAuth, signedAsSent)
	}
}

func TestBedrockCountTokensBearerToken(t *testing.T) {
	cfg := aws.Config{Region: "us-east-1", BearerAuthTokenProvider: NewStaticBearerTokenProvider("test-bearer-token")}
	client, requests := newCountTokensTestClient(t, cfg, respondJSON(http.StatusOK, `{"inputTokens":42}`))

	_, err := client.Messages.CountTokens(context.Background(), countTokensParams())

	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	wire := (*requests)[0]
	countedInvokeBody(t, wire.Body)
	if got, want := wire.Headers.Get("Authorization"), "Bearer test-bearer-token"; got != want {
		t.Errorf("Authorization = %q, want %q", got, want)
	}
	if got := wire.Headers.Get("X-Amz-Date"); got != "" {
		t.Errorf("expected no SigV4 headers with a bearer token, got X-Amz-Date %q", got)
	}
}

// Bedrock decides which models it can count, so the model goes out as given and
// its refusal comes back as the API error.
func TestBedrockCountTokensLeavesUncountableModelsToBedrock(t *testing.T) {
	const refusal = `{"message":"The provided model doesn't support counting tokens."}`
	client, requests := newCountTokensTestClient(t, makeStaticAWSConfig("us-east-1"), respondJSON(http.StatusBadRequest, refusal))

	_, err := client.Messages.CountTokens(context.Background(), anthropic.MessageCountTokensParams{
		Model: "us." + countableModel,
	})

	var apiErr *anthropic.Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *anthropic.Error, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, http.StatusBadRequest)
	}
	if got := apiErr.RawJSON(); got != refusal {
		t.Errorf("RawJSON() = %s, want %s", got, refusal)
	}
	if got, want := (*requests)[0].Path, "/model/us.anthropic.claude-haiku-4-5-20251001-v1:0/count-tokens"; got != want {
		t.Errorf("path = %q, want %q", got, want)
	}
}

func TestBedrockCountTokensRetrySendsTheSameBody(t *testing.T) {
	attempts := 0
	client, requests := newCountTokensTestClient(t, makeStaticAWSConfig("us-east-1"), func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts == 1 {
			w.Header().Set("Retry-After-Ms", "0")
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		respondJSON(http.StatusOK, `{"inputTokens":42}`)(w, r)
	})

	count, err := client.Messages.CountTokens(context.Background(), countTokensParams())

	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if count.InputTokens != 42 {
		t.Errorf("InputTokens = %d, want 42", count.InputTokens)
	}
	if len(*requests) != 2 {
		t.Fatalf("got %d requests, want 2", len(*requests))
	}
	first, second := (*requests)[0], (*requests)[1]
	if invokeBody := countedInvokeBody(t, second.Body); !gjson.GetBytes(invokeBody, "max_tokens").Exists() {
		t.Errorf("expected the retry to hold the InvokeModel body, got %s", invokeBody)
	}
	if !bytes.Equal(first.Body, second.Body) {
		t.Errorf("bodies differ:\n first: %s\nsecond: %s", first.Body, second.Body)
	}
	if first.URI != second.URI {
		t.Errorf("request URIs differ: %q, then %q", first.URI, second.URI)
	}
}

func TestBedrockCountTokensResponse(t *testing.T) {
	tests := []struct {
		name     string
		response string
		want     string
	}{
		{name: "renames inputTokens", response: `{"inputTokens":42}`, want: `{"input_tokens":42}`},
		{name: "keeps other fields", response: `{"inputTokens":42,"other":"kept"}`, want: `{"input_tokens":42,"other":"kept"}`},
		{name: "leaves a first-party body alone", response: `{"input_tokens":42}`, want: `{"input_tokens":42}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, _ := newCountTokensTestClient(t, makeStaticAWSConfig("us-east-1"), respondJSON(http.StatusOK, tt.response))

			count, err := client.Messages.CountTokens(context.Background(), countTokensParams())

			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			if count.InputTokens != 42 {
				t.Errorf("InputTokens = %d, want 42", count.InputTokens)
			}
			if got := sortedJSON(t, count.RawJSON()); got != tt.want {
				t.Errorf("RawJSON() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestBedrockCountTokensLeavesOtherRequestsAlone(t *testing.T) {
	ctx := context.Background()
	version := option.WithHeader("anthropic-version", "2030-01-01")

	tests := []struct {
		name     string
		send     func(client anthropic.Client, response *[]byte) error
		wantURI  string
		wantBody string
	}{
		{
			name: "a Messages request",
			send: func(client anthropic.Client, response *[]byte) error {
				return client.Post(ctx, "v1/messages", anthropic.MessageNewParams{Model: countableModel, MaxTokens: 1}, response, version)
			},
			wantURI:  "/model/" + countableModel + "/invoke",
			wantBody: `{"max_tokens":1,"anthropic_version":"2030-01-01"}`,
		},
		{
			name: "a control plane request with an ID that decodes to the token counting path",
			send: func(client anthropic.Client, response *[]byte) error {
				controlPlane := requestconfig.WithQualifiers(map[string]string{"bedrock": "true"})
				return client.Post(ctx, "v1/agents/x%2Fv1%2Fmessages%2Fcount_tokens", anthropic.BetaAgentUpdateParams{Name: anthropic.String("support")}, response, version, controlPlane)
			},
			wantURI:  "/v1/agents/x%2Fv1%2Fmessages%2Fcount_tokens",
			wantBody: `{"name":"support"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, requests := newCountTokensTestClient(t, makeStaticAWSConfig("us-east-1"), respondJSON(http.StatusOK, `{"inputTokens":42}`))

			var response []byte
			err := tt.send(client, &response)

			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			wire := (*requests)[0]
			if wire.URI != tt.wantURI {
				t.Errorf("request URI = %q, want %q", wire.URI, tt.wantURI)
			}
			if got := string(wire.Body); got != tt.wantBody {
				t.Errorf("body = %s, want %s", got, tt.wantBody)
			}
			if got, want := string(response), `{"inputTokens":42}`; got != want {
				t.Errorf("response = %s, want %s", got, want)
			}
		})
	}
}

func TestBedrockCountTokensUserMiddlewareObservesAnthropicShape(t *testing.T) {
	var observedPath string
	var observedRequest, observedResponse []byte
	var observedContentLength int64
	spy := func(r *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		observedPath = r.URL.Path
		var err error
		if observedRequest, err = io.ReadAll(r.Body); err != nil {
			return nil, err
		}
		r.Body = io.NopCloser(bytes.NewReader(observedRequest))

		res, err := next(r)
		if err != nil {
			return nil, err
		}

		observedContentLength = res.ContentLength
		if observedResponse, err = io.ReadAll(res.Body); err != nil {
			return nil, err
		}
		res.Body = io.NopCloser(bytes.NewReader(observedResponse))
		return res, nil
	}
	client, _ := newCountTokensTestClient(t, makeStaticAWSConfig("us-east-1"), respondJSON(http.StatusOK, `{"inputTokens":42}`), option.WithMiddleware(spy))

	_, err := client.Messages.CountTokens(context.Background(), countTokensParams())

	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if want := "/v1/messages/count_tokens"; observedPath != want {
		t.Errorf("middleware observed path %q, want %q", observedPath, want)
	}
	if got := gjson.GetBytes(observedRequest, "model").String(); got != countableModel {
		t.Errorf("middleware observed model %q in the body, want %q", got, countableModel)
	}
	if want := `{"input_tokens":42}`; string(observedResponse) != want {
		t.Errorf("middleware observed response %s, want %s", observedResponse, want)
	}
	if want := int64(len(observedResponse)); observedContentLength != want {
		t.Errorf("middleware observed ContentLength %d, want %d", observedContentLength, want)
	}
}

func TestBedrockServiceRequests(t *testing.T) {
	t.Setenv("AWS_BEARER_TOKEN_BEDROCK", "")
	ctx := context.Background()
	sigV4 := makeStaticAWSConfig("us-east-1")

	type wireRequest struct{ url, version, betas, body string }
	updateBedrockAgent := func(opts ...option.RequestOption) error {
		client := anthropic.NewClient(opts...)
		_, err := client.Beta.Bedrock.Agents.Update(ctx, "agent_1", anthropic.BetaBedrockAgentUpdateParams{Name: anthropic.String("support")})
		return err
	}

	newMessage := func(opts ...option.RequestOption) error {
		client := anthropic.NewClient(opts...)
		_, err := client.Messages.New(ctx, anthropic.MessageNewParams{Model: "claude-3-sonnet", MaxTokens: 1})
		return err
	}

	updateBedrockAgentNamedLikeMessages := func(opts ...option.RequestOption) error {
		client := anthropic.NewClient(opts...)
		_, err := client.Beta.Bedrock.Agents.Update(ctx, "x/v1/messages", anthropic.BetaBedrockAgentUpdateParams{Name: anthropic.String("support")})
		return err
	}

	streamMessage := func(opts ...option.RequestOption) error {
		client := anthropic.NewClient(opts...)
		stream := client.Messages.NewStreaming(ctx, anthropic.MessageNewParams{Model: "claude-3-sonnet", MaxTokens: 1})
		for stream.Next() {
		}
		return stream.Err()
	}

	countTokens := func(opts ...option.RequestOption) error {
		client := anthropic.NewClient(opts...)
		_, err := client.Messages.CountTokens(ctx, anthropic.MessageCountTokensParams{Model: countableModel})
		return err
	}
	countTokensBody := fmt.Sprintf(`{"input":{"invokeModel":{"body":%q}}}`, base64.StdEncoding.EncodeToString([]byte(`{"anthropic_version":"2030-01-01","max_tokens":1024}`)))

	tests := []struct {
		name       string
		cfg        aws.Config
		envBaseURL string
		opts       []option.RequestOption
		send       func(opts ...option.RequestOption) error
		want       wireRequest
		wantAuth   string
	}{
		{
			name: "goes to the control plane under /anthropic, signed with SigV4",
			cfg:  sigV4,
			send: updateBedrockAgent,
			want: wireRequest{"https://bedrock.us-east-1.amazonaws.com/anthropic/v1/agents/agent_1", "2030-01-01", "managed-agents-2026-04-01", `{"name":"support"}`},
		},
		{
			name:     "goes to the control plane with a bearer token",
			cfg:      aws.Config{Region: "us-east-1", BearerAuthTokenProvider: NewStaticBearerTokenProvider("test-token")},
			send:     updateBedrockAgent,
			want:     wireRequest{"https://bedrock.us-east-1.amazonaws.com/anthropic/v1/agents/agent_1", "2030-01-01", "managed-agents-2026-04-01", `{"name":"support"}`},
			wantAuth: "Bearer test-token",
		},
		{
			name: "keeps an escaped path under /anthropic",
			cfg:  sigV4,
			send: func(opts ...option.RequestOption) error {
				client := anthropic.NewClient(opts...)
				_, err := client.Beta.Bedrock.Agents.Update(ctx, "agent/1", anthropic.BetaBedrockAgentUpdateParams{Name: anthropic.String("support")})
				return err
			},
			want: wireRequest{"https://bedrock.us-east-1.amazonaws.com/anthropic/v1/agents/agent%2F1", "2030-01-01", "managed-agents-2026-04-01", `{"name":"support"}`},
		},
		{
			name: "keeps the query",
			cfg:  sigV4,
			send: func(opts ...option.RequestOption) error {
				client := anthropic.NewClient(opts...)
				_, err := client.Beta.Bedrock.Agents.Get(ctx, "agent_1", anthropic.BetaBedrockAgentGetParams{Version: anthropic.Int(2)})
				return err
			},
			want: wireRequest{"https://bedrock.us-east-1.amazonaws.com/anthropic/v1/agents/agent_1?version=2", "2030-01-01", "managed-agents-2026-04-01", ""},
		},
		{
			name: "goes to a base URL that follows the option, even the runtime's",
			cfg:  sigV4,
			opts: []option.RequestOption{option.WithBaseURL("https://bedrock-runtime.us-east-1.amazonaws.com")},
			send: updateBedrockAgent,
			want: wireRequest{"https://bedrock-runtime.us-east-1.amazonaws.com/v1/agents/agent_1", "2030-01-01", "managed-agents-2026-04-01", `{"name":"support"}`},
		},
		{
			name: "uses a following base URL that ends in /anthropic as given",
			cfg:  sigV4,
			opts: []option.RequestOption{option.WithBaseURL("https://bedrock.us-east-1.amazonaws.com/anthropic")},
			send: updateBedrockAgent,
			want: wireRequest{"https://bedrock.us-east-1.amazonaws.com/anthropic/v1/agents/agent_1", "2030-01-01", "managed-agents-2026-04-01", `{"name":"support"}`},
		},
		{
			name: "a first-party request still goes to the runtime, adapted",
			cfg:  sigV4,
			send: func(opts ...option.RequestOption) error {
				client := anthropic.NewClient(opts...)
				_, err := client.Beta.Agents.Update(ctx, "agent_1", anthropic.BetaAgentUpdateParams{Name: anthropic.String("support")})
				return err
			},
			want: wireRequest{"https://bedrock-runtime.us-east-1.amazonaws.com/v1/agents/agent_1", "", "", `{"name":"support","anthropic_version":"2030-01-01","anthropic_beta":["managed-agents-2026-04-01"]}`},
		},
		{
			name: "a Messages request still goes to the runtime without the prefix",
			cfg:  sigV4,
			send: newMessage,
			want: wireRequest{"https://bedrock-runtime.us-east-1.amazonaws.com/model/claude-3-sonnet/invoke", "", "", `{"max_tokens":1,"anthropic_version":"2030-01-01"}`},
		},
		{
			name: "a token counting request goes to the runtime without the prefix",
			cfg:  sigV4,
			send: countTokens,
			want: wireRequest{"https://bedrock-runtime.us-east-1.amazonaws.com/model/" + countableModel + "/count-tokens", "", "", countTokensBody},
		},
		{
			name:       "goes to ANTHROPIC_BEDROCK_BASE_URL as given",
			cfg:        sigV4,
			envBaseURL: "https://bedrock.example.com",
			send:       updateBedrockAgent,
			want:       wireRequest{"https://bedrock.example.com/v1/agents/agent_1", "2030-01-01", "managed-agents-2026-04-01", `{"name":"support"}`},
		},
		{
			name:       "goes to ANTHROPIC_BEDROCK_BASE_URL with a bearer token",
			cfg:        aws.Config{Region: "us-east-1", BearerAuthTokenProvider: NewStaticBearerTokenProvider("test-token")},
			envBaseURL: "https://bedrock.example.com",
			send:       updateBedrockAgent,
			want:       wireRequest{"https://bedrock.example.com/v1/agents/agent_1", "2030-01-01", "managed-agents-2026-04-01", `{"name":"support"}`},
			wantAuth:   "Bearer test-token",
		},
		{
			name:       "keeps the path of ANTHROPIC_BEDROCK_BASE_URL",
			cfg:        sigV4,
			envBaseURL: "https://bedrock.example.com/anthropic",
			send:       updateBedrockAgent,
			want:       wireRequest{"https://bedrock.example.com/anthropic/v1/agents/agent_1", "2030-01-01", "managed-agents-2026-04-01", `{"name":"support"}`},
		},
		{
			name:       "goes to ANTHROPIC_BEDROCK_BASE_URL, even the runtime's",
			cfg:        sigV4,
			envBaseURL: "https://bedrock-runtime.us-east-1.amazonaws.com",
			send:       updateBedrockAgent,
			want:       wireRequest{"https://bedrock-runtime.us-east-1.amazonaws.com/v1/agents/agent_1", "2030-01-01", "managed-agents-2026-04-01", `{"name":"support"}`},
		},
		{
			name:       "a Messages request goes to ANTHROPIC_BEDROCK_BASE_URL",
			cfg:        sigV4,
			envBaseURL: "https://bedrock.example.com",
			send:       newMessage,
			want:       wireRequest{"https://bedrock.example.com/model/claude-3-sonnet/invoke", "", "", `{"max_tokens":1,"anthropic_version":"2030-01-01"}`},
		},
		{
			name:       "a base URL that follows the option wins over ANTHROPIC_BEDROCK_BASE_URL",
			cfg:        sigV4,
			envBaseURL: "https://bedrock.example.com",
			opts:       []option.RequestOption{option.WithBaseURL("https://proxy.example.com")},
			send:       updateBedrockAgent,
			want:       wireRequest{"https://proxy.example.com/v1/agents/agent_1", "2030-01-01", "managed-agents-2026-04-01", `{"name":"support"}`},
		},
		{
			name:       "a base URL that follows the option wins over ANTHROPIC_BEDROCK_BASE_URL for a Messages request",
			cfg:        sigV4,
			envBaseURL: "https://bedrock.example.com",
			opts:       []option.RequestOption{option.WithBaseURL("https://proxy.example.com")},
			send:       newMessage,
			want:       wireRequest{"https://proxy.example.com/model/claude-3-sonnet/invoke", "", "", `{"max_tokens":1,"anthropic_version":"2030-01-01"}`},
		},
		{
			name:       "a Messages request keeps the path of ANTHROPIC_BEDROCK_BASE_URL",
			cfg:        sigV4,
			envBaseURL: "https://bedrock.example.com/prefix",
			send:       newMessage,
			want:       wireRequest{"https://bedrock.example.com/prefix/model/claude-3-sonnet/invoke", "", "", `{"max_tokens":1,"anthropic_version":"2030-01-01"}`},
		},
		{
			name:       "a streaming Messages request keeps the path of ANTHROPIC_BEDROCK_BASE_URL",
			cfg:        sigV4,
			envBaseURL: "https://bedrock.example.com/prefix",
			send:       streamMessage,
			want:       wireRequest{"https://bedrock.example.com/prefix/model/claude-3-sonnet/invoke-with-response-stream", "", "", `{"max_tokens":1,"anthropic_version":"2030-01-01"}`},
		},
		{
			name: "a Messages request keeps the path of a base URL that follows the option",
			cfg:  sigV4,
			opts: []option.RequestOption{option.WithBaseURL("https://proxy.example.com/prefix")},
			send: newMessage,
			want: wireRequest{"https://proxy.example.com/prefix/model/claude-3-sonnet/invoke", "", "", `{"max_tokens":1,"anthropic_version":"2030-01-01"}`},
		},
		{
			name: "a Messages request keeps an escaped base URL path and escapes the model",
			cfg:  sigV4,
			opts: []option.RequestOption{option.WithBaseURL("https://proxy.example.com/a%2Fb/")},
			send: func(opts ...option.RequestOption) error {
				client := anthropic.NewClient(opts...)
				_, err := client.Messages.New(ctx, anthropic.MessageNewParams{Model: "profile/claude", MaxTokens: 1})
				return err
			},
			want: wireRequest{"https://proxy.example.com/a%2Fb/model/profile%2Fclaude/invoke", "", "", `{"max_tokens":1,"anthropic_version":"2030-01-01"}`},
		},
		{
			name:       "a token counting request keeps the path of ANTHROPIC_BEDROCK_BASE_URL",
			cfg:        sigV4,
			envBaseURL: "https://bedrock.example.com/prefix",
			send:       countTokens,
			want:       wireRequest{"https://bedrock.example.com/prefix/model/" + countableModel + "/count-tokens", "", "", countTokensBody},
		},
		{
			name: "a token counting request keeps the path of a base URL that follows the option",
			cfg:  sigV4,
			opts: []option.RequestOption{option.WithBaseURL("https://proxy.example.com/prefix")},
			send: countTokens,
			want: wireRequest{"https://proxy.example.com/prefix/model/" + countableModel + "/count-tokens", "", "", countTokensBody},
		},
		{
			name: "a token counting request keeps an escaped base URL path and escapes the model",
			cfg:  sigV4,
			opts: []option.RequestOption{option.WithBaseURL("https://proxy.example.com/a%2Fb/")},
			send: func(opts ...option.RequestOption) error {
				client := anthropic.NewClient(opts...)
				_, err := client.Messages.CountTokens(ctx, anthropic.MessageCountTokensParams{Model: "profile/claude"})
				return err
			},
			want: wireRequest{"https://proxy.example.com/a%2Fb/model/profile%2Fclaude/count-tokens", "", "", countTokensBody},
		},
		{
			name: "an ID that decodes to the Messages path is not a Messages request",
			cfg:  sigV4,
			send: updateBedrockAgentNamedLikeMessages,
			want: wireRequest{"https://bedrock.us-east-1.amazonaws.com/anthropic/v1/agents/x%2Fv1%2Fmessages", "2030-01-01", "managed-agents-2026-04-01", `{"name":"support"}`},
		},
		{
			name:       "an ID that decodes to the Messages path is not a Messages request under a base URL with a path",
			cfg:        sigV4,
			envBaseURL: "https://bedrock.example.com/prefix",
			send:       updateBedrockAgentNamedLikeMessages,
			want:       wireRequest{"https://bedrock.example.com/prefix/v1/agents/x%2Fv1%2Fmessages", "2030-01-01", "managed-agents-2026-04-01", `{"name":"support"}`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ANTHROPIC_BEDROCK_BASE_URL", tt.envBaseURL)
			var got wireRequest
			var gotAuth, signedAsSent string
			transport := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
				var body []byte
				if r.Body != nil {
					body, _ = io.ReadAll(r.Body)
				}
				got = wireRequest{r.URL.String(), r.Header.Get("anthropic-version"), r.Header.Get("anthropic-beta"), string(body)}
				gotAuth, signedAsSent = r.Header.Get("Authorization"), sigV4Authorization(t, sigV4, r, body)
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(`{}`)),
					Request:    r,
				}, nil
			})

			opts := append([]option.RequestOption{
				WithConfig(tt.cfg),
				option.WithHTTPClient(&http.Client{Transport: transport}),
				option.WithHeader("anthropic-version", "2030-01-01"),
			}, tt.opts...)

			err := tt.send(opts...)

			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			if got != tt.want {
				t.Errorf("request = %+v, want %+v", got, tt.want)
			}
			wantAuth := tt.wantAuth
			if wantAuth == "" {
				wantAuth = signedAsSent
			}
			if gotAuth != wantAuth {
				t.Errorf("Authorization = %q, want %q", gotAuth, wantAuth)
			}
		})
	}
}

func TestBedrockAWSConfigHTTPClient(t *testing.T) {
	t.Setenv("AWS_BEARER_TOKEN_BEDROCK", "")
	t.Setenv("AWS_CONFIG_FILE", t.TempDir()+"/config")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", t.TempDir()+"/credentials")
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")
	t.Setenv("ANTHROPIC_BEDROCK_BASE_URL", "")

	tests := []struct {
		name     string
		load     bool
		useProxy bool
		override bool
	}{
		{name: "WithConfig uses configured proxy", useProxy: true},
		{name: "WithLoadDefaultConfig uses configured proxy", load: true, useProxy: true},
		{name: "nil AWS HTTP client preserves SDK client"},
		{name: "later SDK HTTP client overrides AWS client", useProxy: true, override: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var directRequests, proxyRequests atomic.Int32
			respond := func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/model/claude-3-sonnet/invoke" {
					t.Errorf("unexpected request path: %q", r.URL.Path)
				}
				if !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 ") {
					t.Error("request was not signed with SigV4")
				}
				writeMessagesResponse(w)
			}
			origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				directRequests.Add(1)
				respond(w, r)
			}))
			t.Cleanup(origin.Close)
			proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				proxyRequests.Add(1)
				respond(w, r)
			}))
			t.Cleanup(proxy.Close)
			proxyURL, err := url.Parse(proxy.URL)
			if err != nil {
				t.Fatal(err)
			}
			transport := &http.Transport{Proxy: http.ProxyURL(proxyURL)}
			t.Cleanup(transport.CloseIdleConnections)
			proxyClient := &http.Client{Transport: transport}
			cfg := makeStaticAWSConfig("us-east-1")
			var bedrockOption option.RequestOption
			if tt.load {
				bedrockOption = WithLoadDefaultConfig(
					context.Background(),
					config.WithRegion(cfg.Region),
					config.WithCredentialsProvider(cfg.Credentials),
					config.WithHTTPClient(proxyClient),
				)
			} else {
				if tt.useProxy {
					cfg.HTTPClient = proxyClient
				}
				bedrockOption = WithConfig(cfg)
			}

			opts := []option.RequestOption{
				option.WithHTTPClient(origin.Client()),
				bedrockOption,
				option.WithBaseURL(origin.URL),
				option.WithMaxRetries(0),
			}
			if tt.override {
				opts = append(opts, option.WithHTTPClient(origin.Client()))
			}
			client := anthropic.NewClient(opts...)
			_, err = client.Messages.New(context.Background(), anthropic.MessageNewParams{
				Model:     "claude-3-sonnet",
				MaxTokens: 1,
			})
			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			var wantProxy, wantDirect int32 = 0, 1
			if tt.useProxy && !tt.override {
				wantProxy, wantDirect = 1, 0
			}
			if proxyRequests.Load() != wantProxy || directRequests.Load() != wantDirect {
				t.Errorf("proxy requests = %d, direct requests = %d; want %d, %d",
					proxyRequests.Load(), directRequests.Load(), wantProxy, wantDirect)
			}
		})
	}
}

func TestWithLoadDefaultConfigReadsTheBaseURLFromTheEnvironment(t *testing.T) {
	t.Setenv("AWS_BEARER_TOKEN_BEDROCK", "")
	t.Setenv("AWS_ACCESS_KEY_ID", "test-access-key")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test-secret-key")
	t.Setenv("AWS_REGION", "us-east-1")
	t.Setenv("AWS_CONFIG_FILE", t.TempDir()+"/config")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", t.TempDir()+"/credentials")
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")
	t.Setenv("ANTHROPIC_BEDROCK_BASE_URL", "https://bedrock.example.com")
	var gotURL string
	transport := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		gotURL = r.URL.String()
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{}`)),
			Request:    r,
		}, nil
	})
	client := anthropic.NewClient(WithLoadDefaultConfig(context.Background()), option.WithHTTPClient(&http.Client{Transport: transport}))

	_, err := client.Beta.Bedrock.Agents.Get(context.Background(), "agent_1", anthropic.BetaBedrockAgentGetParams{})
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}

	if want := "https://bedrock.example.com/v1/agents/agent_1"; gotURL != want {
		t.Errorf("URL = %q, want %q", gotURL, want)
	}
}

func TestBedrockServiceStreamIsReadAsServerSentEvents(t *testing.T) {
	t.Setenv("AWS_BEARER_TOKEN_BEDROCK", "")
	unsetEnv(t, "ANTHROPIC_BEDROCK_BASE_URL")
	var gotURL string
	transport := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		gotURL = r.URL.String()
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
			Body:       io.NopCloser(strings.NewReader("event: session.status_running\ndata: {\"type\": \"session.status_running\", \"id\": \"sevt_1\"}\n\n")),
			Request:    r,
		}, nil
	})
	client := anthropic.NewClient(WithConfig(makeStaticAWSConfig("us-east-1")), option.WithHTTPClient(&http.Client{Transport: transport}))

	stream := client.Beta.Bedrock.Sessions.Events.StreamEvents(context.Background(), "sesn_1", anthropic.BetaBedrockSessionEventStreamParams{})
	var gotIDs []string
	for stream.Next() {
		gotIDs = append(gotIDs, stream.Current().ID)
	}

	if err := stream.Err(); err != nil {
		t.Fatalf("stream failed: %v", err)
	}
	if want := "https://bedrock.us-east-1.amazonaws.com/anthropic/v1/sessions/sesn_1/events/stream"; gotURL != want {
		t.Errorf("URL = %q, want %q", gotURL, want)
	}
	if len(gotIDs) != 1 || gotIDs[0] != "sevt_1" {
		t.Errorf("event IDs = %q, want [\"sevt_1\"]", gotIDs)
	}
}

func TestBedrockServiceRequestSentTwiceKeepsOnePrefix(t *testing.T) {
	t.Setenv("AWS_BEARER_TOKEN_BEDROCK", "")
	unsetEnv(t, "ANTHROPIC_BEDROCK_BASE_URL")
	var gotURLs []string
	transport := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		gotURLs = append(gotURLs, r.URL.String())
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{}`)),
			Request:    r,
		}, nil
	})
	sendTwice := option.WithMiddleware(func(r *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		if _, err := next(r); err != nil {
			return nil, err
		}
		return next(r)
	})
	client := anthropic.NewClient(sendTwice, WithConfig(makeStaticAWSConfig("us-east-1")), option.WithHTTPClient(&http.Client{Transport: transport}))

	_, err := client.Beta.Bedrock.Agents.Get(context.Background(), "agent_1", anthropic.BetaBedrockAgentGetParams{})
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}

	want := "https://bedrock.us-east-1.amazonaws.com/anthropic/v1/agents/agent_1"
	if len(gotURLs) != 2 || gotURLs[0] != want || gotURLs[1] != want {
		t.Errorf("URLs = %q, want %q twice", gotURLs, want)
	}
}

func TestBedrockServiceRequestLeavesTheCallersRequestUnchanged(t *testing.T) {
	t.Setenv("AWS_BEARER_TOKEN_BEDROCK", "")
	unsetEnv(t, "ANTHROPIC_BEDROCK_BASE_URL")
	var sentURL, callersURL, callersAuth string
	transport := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		sentURL = r.URL.String()
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{}`)),
			Request:    r,
		}, nil
	})
	readAfterNext := option.WithMiddleware(func(r *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		res, err := next(r)
		callersURL, callersAuth = r.URL.String(), r.Header.Get("Authorization")
		return res, err
	})
	client := anthropic.NewClient(readAfterNext, WithConfig(makeStaticAWSConfig("us-east-1")), option.WithHTTPClient(&http.Client{Transport: transport}))

	_, err := client.Beta.Bedrock.Agents.Get(context.Background(), "agent_1", anthropic.BetaBedrockAgentGetParams{})
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}

	if want := "https://bedrock.us-east-1.amazonaws.com/anthropic/v1/agents/agent_1"; sentURL != want {
		t.Errorf("sent URL = %q, want %q", sentURL, want)
	}
	if want := "https://bedrock-runtime.us-east-1.amazonaws.com/v1/agents/agent_1"; callersURL != want {
		t.Errorf("caller's URL = %q, want %q", callersURL, want)
	}
	if callersAuth != "" {
		t.Errorf("caller's Authorization = %q, want none", callersAuth)
	}
}

func TestBedrockSignsEachRequestWithItsOwnSecret(t *testing.T) {
	t.Setenv("AWS_BEARER_TOKEN_BEDROCK", "")
	var secret string
	cfg := aws.Config{Region: "us-east-1", Credentials: aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
		return aws.Credentials{AccessKeyID: "same-key", SecretAccessKey: secret}, nil
	})}
	var sent *http.Request
	transport := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		sent = r
		return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Request: r}, nil
	})
	client := anthropic.NewClient(WithConfig(cfg), option.WithHTTPClient(&http.Client{Transport: transport}))

	for _, secret = range []string{"first-secret", "second-secret"} {
		if err := client.Get(context.Background(), "path", nil, nil); err != nil {
			t.Fatalf("request failed: %v", err)
		}
		if got, want := sent.Header.Get("Authorization"), sigV4Authorization(t, cfg, sent, nil); got != want {
			t.Errorf("with %s, Authorization = %q, want %q", secret, got, want)
		}
	}
}

// sigV4Authorization returns the Authorization header that signing r as it is,
// at the time in its X-Amz-Date header, gives.
func sigV4Authorization(t *testing.T, cfg aws.Config, r *http.Request, body []byte) string {
	t.Helper()
	signingTime, _ := time.Parse("20060102T150405Z", r.Header.Get("X-Amz-Date"))
	credentials, err := cfg.Credentials.Retrieve(r.Context())
	if err != nil {
		t.Fatalf("failed to retrieve credentials: %v", err)
	}
	hash := sha256.Sum256(body)
	signed := r.Clone(r.Context())
	if err := v4.NewSigner().SignHTTP(r.Context(), credentials, signed, hex.EncodeToString(hash[:]), "bedrock", cfg.Region, signingTime); err != nil {
		t.Fatalf("failed to sign: %v", err)
	}
	return signed.Header.Get("Authorization")
}
