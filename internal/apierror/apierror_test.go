package apierror_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/apierror"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

func TestErrorMessage(t *testing.T) {
	for name, test := range map[string]struct {
		body   string
		header http.Header
		want   string
	}{
		"message": {
			body:   `{"error":{"message":"Something went wrong.","details":{"error_code":"example_error_code_in_body","retry_after":3},"type":"example_type_in_body"},"request_id":"example_request_id_in_body"}`,
			header: http.Header{http.CanonicalHeaderKey("request-id"): {"example_request_id_in_header"}},
			want:   "anthropic: 400 Something went wrong. (error_code: example_error_code_in_body, request_id: example_request_id_in_header, path: /foo, type: example_type_in_body)\n\n{\n  \"error_code\": \"example_error_code_in_body\",\n  \"retry_after\": 3\n}",
		},
		"message alone": {
			body:   `{"error":{"message":"Something went wrong."}}`,
			header: http.Header{},
			want:   "anthropic: 400 Something went wrong. (path: /foo)",
		},
		"message with values only in the body": {
			body:   `{"error":{"message":"Something went wrong.","details":{"error_code":"example_error_code_in_body"},"type":"example_type_in_body"},"request_id":"example_request_id_in_body"}`,
			header: http.Header{},
			want:   "anthropic: 400 Something went wrong. (error_code: example_error_code_in_body, request_id: example_request_id_in_body, path: /foo, type: example_type_in_body)",
		},
		"message with values only in headers": {
			body:   `{"error":{"message":"Something went wrong."}}`,
			header: http.Header{http.CanonicalHeaderKey("request-id"): {"example_request_id_in_header"}},
			want:   "anthropic: 400 Something went wrong. (request_id: example_request_id_in_header, path: /foo)",
		},
		"message with values that are numbers": {
			body:   `{"error":{"message":"Something went wrong.","details":{"error_code":5},"type":5},"request_id":5}`,
			header: http.Header{},
			want:   "anthropic: 400 Something went wrong. (path: /foo)",
		},
		"message with empty values": {
			body:   `{"error":{"message":"Something went wrong.","details":{"error_code":""},"type":""},"request_id":""}`,
			header: http.Header{},
			want:   "anthropic: 400 Something went wrong. (path: /foo)",
		},
		"message that is a number": {
			body:   `{"error":{"message":5,"details":{"error_code":"example_error_code_in_body","retry_after":3},"type":"example_type_in_body"},"request_id":"example_request_id_in_body"}`,
			header: http.Header{http.CanonicalHeaderKey("request-id"): {"example_request_id_in_header"}},
			want:   `anthropic: 400 {"error":{"message":5,"details":{"error_code":"example_error_code_in_body","retry_after":3},"type":"example_type_in_body"},"request_id":"example_request_id_in_body"} (error_code: example_error_code_in_body, request_id: example_request_id_in_header, path: /foo, type: example_type_in_body)`,
		},
		"empty message": {
			body:   `{"error":{"message":"","details":{"error_code":"example_error_code_in_body"},"type":"example_type_in_body"},"request_id":"example_request_id_in_body"}`,
			header: http.Header{http.CanonicalHeaderKey("request-id"): {"example_request_id_in_header"}},
			want:   `anthropic: 400 {"error":{"message":"","details":{"error_code":"example_error_code_in_body"},"type":"example_type_in_body"},"request_id":"example_request_id_in_body"} (error_code: example_error_code_in_body, request_id: example_request_id_in_header, path: /foo, type: example_type_in_body)`,
		},
		"details with the code last": {
			body:   `{"error":{"message":"Something went wrong.","details":{"retry_after":3,"error_code":"example_error_code_in_body"},"type":"example_type_in_body"},"request_id":"example_request_id_in_body"}`,
			header: http.Header{},
			want:   "anthropic: 400 Something went wrong. (error_code: example_error_code_in_body, request_id: example_request_id_in_body, path: /foo, type: example_type_in_body)\n\n{\n  \"retry_after\": 3,\n  \"error_code\": \"example_error_code_in_body\"\n}",
		},
		"details with nested values": {
			body:   `{"error":{"message":"Something went wrong.","details":{"error_code":"example_error_code_in_body","docs":"https://example.com/docs?a=1&b=2","limits":[{"max":3,"strict":true},null]},"type":"example_type_in_body"},"request_id":"example_request_id_in_body"}`,
			header: http.Header{},
			want:   "anthropic: 400 Something went wrong. (error_code: example_error_code_in_body, request_id: example_request_id_in_body, path: /foo, type: example_type_in_body)\n\n{\n  \"error_code\": \"example_error_code_in_body\",\n  \"docs\": \"https://example.com/docs?a=1&b=2\",\n  \"limits\": [\n    {\n      \"max\": 3,\n      \"strict\": true\n    },\n    null\n  ]\n}",
		},
		"details without the code": {
			body:   `{"error":{"message":"Something went wrong.","details":{"retry_after":3}}}`,
			header: http.Header{},
			want:   "anthropic: 400 Something went wrong. (path: /foo)\n\n{\n  \"retry_after\": 3\n}",
		},
		"empty details": {
			body:   `{"error":{"message":"Something went wrong.","details":{}}}`,
			header: http.Header{},
			want:   "anthropic: 400 Something went wrong. (path: /foo)",
		},
		"details that are null": {
			body:   `{"error":{"message":"Something went wrong.","details":null}}`,
			header: http.Header{},
			want:   "anthropic: 400 Something went wrong. (path: /foo)",
		},
		"details that are a string": {
			body:   `{"error":{"message":"Something went wrong.","details":"oops"}}`,
			header: http.Header{},
			want:   "anthropic: 400 Something went wrong. (path: /foo)\n\n\"oops\"",
		},
		"details that are an array": {
			body:   `{"error":{"message":"Something went wrong.","details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"IAM_PERMISSION_DENIED"}]}}`,
			header: http.Header{},
			want:   "anthropic: 400 Something went wrong. (path: /foo)\n\n[\n  {\n    \"@type\": \"type.googleapis.com/google.rpc.ErrorInfo\",\n    \"reason\": \"IAM_PERMISSION_DENIED\"\n  }\n]",
		},
		"array of errors": {
			body:   `[{"error":{"message":"Something went wrong."}}]`,
			header: http.Header{http.CanonicalHeaderKey("request-id"): {"example_request_id_in_header"}},
			want:   `anthropic: 400 [{"error":{"message":"Something went wrong."}}] (request_id: example_request_id_in_header, path: /foo)`,
		},
		"top-level message": {
			body:   `{"message":"Something went wrong."}`,
			header: http.Header{http.CanonicalHeaderKey("request-id"): {"example_request_id_in_header"}},
			want:   `anthropic: 400 {"message":"Something went wrong."} (request_id: example_request_id_in_header, path: /foo)`,
		},
		"capitalized Message": {
			body:   `{"Message":"Something went wrong."}`,
			header: http.Header{http.CanonicalHeaderKey("request-id"): {"example_request_id_in_header"}},
			want:   `anthropic: 400 {"Message":"Something went wrong."} (request_id: example_request_id_in_header, path: /foo)`,
		},
		"plain text": {
			body:   "Something went wrong.",
			header: http.Header{http.CanonicalHeaderKey("request-id"): {"example_request_id_in_header"}},
			want:   "anthropic: 400 Something went wrong. (request_id: example_request_id_in_header, path: /foo)",
		},
		"JSON null": {
			body:   "null",
			header: http.Header{http.CanonicalHeaderKey("request-id"): {"example_request_id_in_header"}},
			want:   "anthropic: 400 null (request_id: example_request_id_in_header, path: /foo)",
		},
		"empty body": {
			body:   "",
			header: http.Header{http.CanonicalHeaderKey("request-id"): {"example_request_id_in_header"}},
			want:   "anthropic: 400 status code (no body) (request_id: example_request_id_in_header, path: /foo)",
		},
	} {
		t.Run(name, func(t *testing.T) {
			client := anthropic.NewClient(
				option.WithAPIKey("my-anthropic-api-key"),
				option.WithBaseURL("https://example.com"),
				option.WithMiddleware(func(req *http.Request, _ option.MiddlewareNext) (*http.Response, error) {
					return &http.Response{StatusCode: 400, Header: test.header, Request: req, Body: io.NopCloser(strings.NewReader(test.body))}, nil
				}),
			)

			err := client.Get(context.Background(), "/foo?bar=baz#qux", nil, nil)

			if err == nil || err.Error() != test.want {
				t.Errorf("Expected error %q, got %q", test.want, err)
			}
		})
	}
}

func TestErrorMessageHasPathAsSent(t *testing.T) {
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithBaseURL("https://example.com"),
		option.WithMiddleware(func(req *http.Request, _ option.MiddlewareNext) (*http.Response, error) {
			return &http.Response{StatusCode: 400, Header: http.Header{http.CanonicalHeaderKey("request-id"): {"example_request_id_in_header"}}, Request: req, Body: io.NopCloser(strings.NewReader(`{"error":{"message":"Something went wrong.","details":{"error_code":"example_error_code_in_body","retry_after":3},"type":"example_type_in_body"},"request_id":"example_request_id_in_body"}`))}, nil
		}),
	)
	want := "anthropic: 400 Something went wrong. (error_code: example_error_code_in_body, request_id: example_request_id_in_header, path: /foo/bar%2Fbaz%20qux%0Aquux, type: example_type_in_body)\n\n{\n  \"error_code\": \"example_error_code_in_body\",\n  \"retry_after\": 3\n}"

	err := client.Get(context.Background(), "/foo/"+url.PathEscape("bar/baz qux\nquux"), nil, nil)

	if err == nil || err.Error() != want {
		t.Errorf("Expected error %q, got %q", want, err)
	}
}

func TestErrorMessageHasNoStatusBelow400(t *testing.T) {
	apiErr := &apierror.Error{StatusCode: http.StatusOK, Request: httptest.NewRequest(http.MethodGet, "https://example.com/foo", nil), RequestID: "example_request_id_in_header"}
	if err := apiErr.UnmarshalJSON([]byte(`{"error":{"message":"Something went wrong.","details":{"error_code":"example_error_code_in_body","retry_after":3},"type":"example_type_in_body"},"request_id":"example_request_id_in_body"}`)); err != nil {
		t.Fatal(err)
	}
	want := "anthropic: Something went wrong. (error_code: example_error_code_in_body, request_id: example_request_id_in_header, path: /foo, type: example_type_in_body)\n\n{\n  \"error_code\": \"example_error_code_in_body\",\n  \"retry_after\": 3\n}"

	got := apiErr.Error()

	if got != want {
		t.Errorf("Expected error %q, got %q", want, got)
	}
}
