package requestconfig

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"testing/synctest"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/apierror"
	"github.com/anthropics/anthropic-sdk-go/v2/shared"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRetryAfterHTTPDates(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const delay = time.Minute
		at := time.Now().UTC().Add(delay)
		for _, header := range []string{
			at.Format(http.TimeFormat),
			at.In(time.FixedZone("GMT", 0)).Format(time.RFC850),
			at.Format(time.ANSIC),
			at.Format(time.RFC1123), // Previously accepted UTC suffix.
		} {
			response := &http.Response{Header: http.Header{"Retry-After": {header}}}
			assert.Equal(t, delay, retryDelay(response, 0), "Retry-After: %s", header)
		}
	})
}

// mockBaseURL is a helper function to create a URL for testing
func mockBaseURL(server *httptest.Server) *url.URL {
	u, _ := url.Parse(server.URL)
	return u
}

// TestErrorWithRequestID tests that RequestID is properly extracted from response headers
// and included in the Error struct when API errors occur
func TestErrorWithRequestID(t *testing.T) {
	// Create a test server that simulates an API returning an error with request-id
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set the request-id header - using the same header name as in the code
		w.Header().Set("request-id", "req_123456789")
		w.Header().Set("anthropic-workspace-id", "wrkspc_123")
		// Return a 400 error with error JSON
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":{"type":"invalid_request_error","message":"Invalid request"}}`))
	}))
	defer server.Close()

	// Create a request to the test server
	req, err := http.NewRequest("GET", "/test", nil)
	require.NoError(t, err, "Failed to create request")

	// Create a RequestConfig with proper BaseURL
	cfg := &RequestConfig{
		Context:    context.Background(),
		Request:    req,
		BaseURL:    mockBaseURL(server),
		HTTPClient: http.DefaultClient,
	}

	// Execute the request, which should return an error
	err = cfg.Execute()
	require.Error(t, err, "Expected an error, but got nil")

	// The error should be of type *apierror.Error
	apiErr, ok := err.(*apierror.Error)
	require.True(t, ok, "Expected error of type *apierror.Error, got %T", err)

	// Verify that RequestID field was properly set from the header
	expectedRequestID := "req_123456789"
	assert.Equal(t, expectedRequestID, apiErr.RequestID, "Expected RequestID to be %s, got %s", expectedRequestID, apiErr.RequestID)
	assert.Equal(t, "wrkspc_123", apiErr.WorkspaceID)

	assert.Equal(t, "anthropic: 400 Invalid request (request_id: req_123456789, path: /test, type: invalid_request_error)", apiErr.Error())
}

func TestErrorType(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("request-id", "req_test123")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"type":"error","error":{"type":"invalid_request_error","message":"Bad request"}}`))
	}))
	defer server.Close()

	req, err := http.NewRequest("GET", "/test", nil)
	require.NoError(t, err)

	cfg := &RequestConfig{
		Context:    context.Background(),
		Request:    req,
		BaseURL:    mockBaseURL(server),
		HTTPClient: http.DefaultClient,
	}
	err = cfg.Execute()
	require.Error(t, err)

	apiErr, ok := err.(*apierror.Error)
	require.True(t, ok, "Expected *apierror.Error, got %T", err)
	assert.Equal(t, shared.ErrorTypeInvalidRequestError, apiErr.Type())
	assert.Equal(t, 400, apiErr.StatusCode)
	assert.Equal(t, "req_test123", apiErr.RequestID)
}

func TestErrorTypeAbsent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"message":"Internal error"}`))
	}))
	defer server.Close()

	req, err := http.NewRequest("GET", "/test", nil)
	require.NoError(t, err)

	cfg := &RequestConfig{
		Context:    context.Background(),
		Request:    req,
		BaseURL:    mockBaseURL(server),
		HTTPClient: http.DefaultClient,
	}
	err = cfg.Execute()
	require.Error(t, err)

	apiErr, ok := err.(*apierror.Error)
	require.True(t, ok, "Expected *apierror.Error, got %T", err)
	assert.Equal(t, shared.ErrorType(""), apiErr.Type())
	assert.Equal(t, 500, apiErr.StatusCode)
}
