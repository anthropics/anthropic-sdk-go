package anthropic_test

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"testing/iotest"
	"testing/synctest"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/tracing"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/ssestream"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/embedded"
	"go.opentelemetry.io/otel/trace/noop"
)

type closureTransport struct {
	fn func(req *http.Request) (*http.Response, error)
}

func (t *closureTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return t.fn(req)
}

// unreadBody is a response body that fails the test when it is read.
type unreadBody struct {
	t *testing.T
}

func (b unreadBody) Read([]byte) (int, error) {
	b.t.Error("the body of a response that is retried must not be read")
	return 0, io.EOF
}

func (b unreadBody) Close() error {
	return nil
}

func TestUserAgentHeader(t *testing.T) {
	var userAgent string
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					userAgent = req.Header.Get("User-Agent")
					return &http.Response{
						StatusCode: http.StatusOK,
					}, nil
				},
			},
		}),
	)
	_, _ = client.Messages.New(context.Background(), anthropic.MessageNewParams{
		MaxTokens: 1024,
		Messages: []anthropic.MessageParam{{
			OfUser: &anthropic.UserMessageParam{
				Content: []anthropic.ContentBlockParamUnion{{
					OfText: &anthropic.TextBlockParam{
						Text: "x",
					},
				}},
			},
		}},
		Model: anthropic.ModelClaudeOpus5_5,
	})
	if userAgent != fmt.Sprintf("Anthropic/Go %s", internal.PackageVersion) {
		t.Errorf("Expected User-Agent to be correct, but got: %#v", userAgent)
	}
}

func TestEmptyBaseURLEnvCountsAsUnset(t *testing.T) {
	t.Setenv("ANTHROPIC_BASE_URL", "")
	var requestURL string
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					requestURL = req.URL.String()
					return &http.Response{
						StatusCode: http.StatusOK,
					}, nil
				},
			},
		}),
	)

	_, _ = client.Messages.New(context.Background(), anthropic.MessageNewParams{
		MaxTokens: 1024,
		Messages: []anthropic.MessageParam{{
			OfUser: &anthropic.UserMessageParam{
				Content: []anthropic.ContentBlockParamUnion{{
					OfText: &anthropic.TextBlockParam{
						Text: "x",
					},
				}},
			},
		}},
		Model: anthropic.ModelClaudeOpus5_5,
	})

	if want := "https://api.anthropic.com"; !strings.HasPrefix(requestURL, want) {
		t.Errorf("Expected the request URL to start with %q, got %q", want, requestURL)
	}
}

func TestRetryAfter(t *testing.T) {
	retryCountHeaders := make([]string, 0)
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					retryCountHeaders = append(retryCountHeaders, req.Header.Get("X-Stainless-Retry-Count"))
					return &http.Response{
						StatusCode: http.StatusTooManyRequests,
						Header: http.Header{
							http.CanonicalHeaderKey("Retry-After"): []string{"0.1"},
						},
					}, nil
				},
			},
		}),
	)
	_, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		MaxTokens: 1024,
		Messages: []anthropic.MessageParam{{
			OfUser: &anthropic.UserMessageParam{
				Content: []anthropic.ContentBlockParamUnion{{
					OfText: &anthropic.TextBlockParam{
						Text: "x",
					},
				}},
			},
		}},
		Model: anthropic.ModelClaudeOpus5_5,
	})
	if err == nil {
		t.Error("Expected there to be a cancel error")
	}

	attempts := len(retryCountHeaders)
	if attempts != 3 {
		t.Errorf("Expected %d attempts, got %d", 3, attempts)
	}

	expectedRetryCountHeaders := []string{"0", "1", "2"}
	if !reflect.DeepEqual(retryCountHeaders, expectedRetryCountHeaders) {
		t.Errorf("Expected %v retry count headers, got %v", expectedRetryCountHeaders, retryCountHeaders)
	}
}

func TestDeleteRetryCountHeader(t *testing.T) {
	retryCountHeaders := make([]string, 0)
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					retryCountHeaders = append(retryCountHeaders, req.Header.Get("X-Stainless-Retry-Count"))
					return &http.Response{
						StatusCode: http.StatusTooManyRequests,
						Header: http.Header{
							http.CanonicalHeaderKey("Retry-After"): []string{"0.1"},
						},
					}, nil
				},
			},
		}),
		option.WithHeaderDel("X-Stainless-Retry-Count"),
	)
	_, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		MaxTokens: 1024,
		Messages: []anthropic.MessageParam{{
			OfUser: &anthropic.UserMessageParam{
				Content: []anthropic.ContentBlockParamUnion{{
					OfText: &anthropic.TextBlockParam{
						Text: "x",
					},
				}},
			},
		}},
		Model: anthropic.ModelClaudeOpus5_5,
	})
	if err == nil {
		t.Error("Expected there to be a cancel error")
	}

	expectedRetryCountHeaders := []string{"", "", ""}
	if !reflect.DeepEqual(retryCountHeaders, expectedRetryCountHeaders) {
		t.Errorf("Expected %v retry count headers, got %v", expectedRetryCountHeaders, retryCountHeaders)
	}
}

func TestOverwriteRetryCountHeader(t *testing.T) {
	retryCountHeaders := make([]string, 0)
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					retryCountHeaders = append(retryCountHeaders, req.Header.Get("X-Stainless-Retry-Count"))
					return &http.Response{
						StatusCode: http.StatusTooManyRequests,
						Header: http.Header{
							http.CanonicalHeaderKey("Retry-After"): []string{"0.1"},
						},
					}, nil
				},
			},
		}),
		option.WithHeader("X-Stainless-Retry-Count", "42"),
	)
	_, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		MaxTokens: 1024,
		Messages: []anthropic.MessageParam{{
			OfUser: &anthropic.UserMessageParam{
				Content: []anthropic.ContentBlockParamUnion{{
					OfText: &anthropic.TextBlockParam{
						Text: "x",
					},
				}},
			},
		}},
		Model: anthropic.ModelClaudeOpus5_5,
	})
	if err == nil {
		t.Error("Expected there to be a cancel error")
	}

	expectedRetryCountHeaders := []string{"42", "42", "42"}
	if !reflect.DeepEqual(retryCountHeaders, expectedRetryCountHeaders) {
		t.Errorf("Expected %v retry count headers, got %v", expectedRetryCountHeaders, retryCountHeaders)
	}
}

func TestRetryAfterMs(t *testing.T) {
	attempts := 0
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					attempts++
					return &http.Response{
						StatusCode: http.StatusTooManyRequests,
						Header: http.Header{
							http.CanonicalHeaderKey("Retry-After-Ms"): []string{"100"},
						},
					}, nil
				},
			},
		}),
	)
	_, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		MaxTokens: 1024,
		Messages: []anthropic.MessageParam{{
			OfUser: &anthropic.UserMessageParam{
				Content: []anthropic.ContentBlockParamUnion{{
					OfText: &anthropic.TextBlockParam{
						Text: "x",
					},
				}},
			},
		}},
		Model: anthropic.ModelClaudeOpus5_5,
	})
	if err == nil {
		t.Error("Expected there to be a cancel error")
	}
	if want := 3; attempts != want {
		t.Errorf("Expected %d attempts, got %d", want, attempts)
	}
}

func TestNonJSONErrorBody(t *testing.T) {
	for _, body := range []string{"length limit exceeded", "too large", ""} {
		client := anthropic.NewClient(
			option.WithAPIKey("my-anthropic-api-key"),
			option.WithHTTPClient(&http.Client{
				Transport: &closureTransport{
					fn: func(req *http.Request) (*http.Response, error) {
						return &http.Response{
							StatusCode: http.StatusRequestEntityTooLarge,
							Header: http.Header{
								http.CanonicalHeaderKey("Content-Type"): []string{"text/plain"},
							},
							Body: io.NopCloser(strings.NewReader(body)),
						}, nil
					},
				},
			}),
		)
		_, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
			MaxTokens: 1024,
			Messages: []anthropic.MessageParam{{
				OfUser: &anthropic.UserMessageParam{
					Content: []anthropic.ContentBlockParamUnion{{
						OfText: &anthropic.TextBlockParam{
							Text: "x",
						},
					}},
				},
			}},
			Model: anthropic.ModelClaudeOpus5_5,
		})
		var apiErr *anthropic.Error
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusRequestEntityTooLarge {
			t.Fatalf("Expected a 413 API error, got %v", err)
		}
		if raw := apiErr.RawJSON(); raw != body {
			t.Errorf("Expected raw body %q, got %q", body, raw)
		}
		if want := "413 " + body + " (path: " + apiErr.Request.URL.EscapedPath() + ")"; body != "" && !strings.HasSuffix(err.Error(), want) {
			t.Errorf("Expected error %q to end with %q", err.Error(), want)
		}
	}
}

func TestErrorDumpRedactsSensitiveHeaders(t *testing.T) {
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: http.StatusBadRequest,
						Header: http.Header{
							http.CanonicalHeaderKey("Set-Cookie"): []string{"session=dump-secret-cookie"},
						},
						Body: io.NopCloser(strings.NewReader("dump-body")),
					}, nil
				},
			},
		}),
		option.WithHeader("Authorization", "Bearer dump-secret-token"),
		option.WithHeader("X-Api-Key", "dump-secret-key"),
	)
	_, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		MaxTokens: 1024,
		Messages: []anthropic.MessageParam{{
			OfUser: &anthropic.UserMessageParam{
				Content: []anthropic.ContentBlockParamUnion{{
					OfText: &anthropic.TextBlockParam{
						Text: "x",
					},
				}},
			},
		}},
		Model: anthropic.ModelClaudeOpus5_5,
	})
	var apiErr *anthropic.Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("Expected an API error, got %v", err)
	}
	for _, dump := range []string{string(apiErr.DumpRequest(true)), string(apiErr.DumpResponse(true))} {
		if strings.Contains(dump, "dump-secret") || !strings.Contains(dump, "***") {
			t.Errorf("Expected sensitive headers to be redacted, got:\n%s", dump)
		}
	}
	if dump := string(apiErr.DumpResponse(true)); !strings.Contains(dump, "dump-body") {
		t.Errorf("Expected a second response dump to include the body, got:\n%s", dump)
	}
	if got := apiErr.Request.Header.Get("X-Api-Key"); got != "dump-secret-key" {
		t.Errorf("Expected the request's X-Api-Key header to be unchanged, got %q", got)
	}
}

func TestErrorPrintsRequestOnlyIfPresent(t *testing.T) {
	for name, test := range map[string]struct {
		request *http.Request
		want    string
	}{
		"no request":          {nil, "anthropic: 429 status code (no body)"},
		"request":             {httptest.NewRequest(http.MethodPost, "https://example.com/cards", nil), "anthropic: 429 status code (no body) (path: /cards)"},
		"request with no URL": {&http.Request{}, "anthropic: 429 status code (no body)"},
	} {
		t.Run(name, func(t *testing.T) {
			apiErr := &anthropic.Error{StatusCode: http.StatusTooManyRequests, Request: test.request}

			got := apiErr.Error()

			if got != test.want {
				t.Errorf("Expected error %q, got %q", test.want, got)
			}
		})
	}
}

func TestErrorWithoutRequestOrResponseDumpsNothing(t *testing.T) {
	apiErr := &anthropic.Error{StatusCode: http.StatusTooManyRequests}

	request, response := apiErr.DumpRequest(true), apiErr.DumpResponse(true)

	if len(request) != 0 || len(response) != 0 {
		t.Errorf("Expected empty dumps, got request %q and response %q", request, response)
	}
}

func TestErrorNamesTheRequestThatWasSent(t *testing.T) {
	for name, responseHasRequest := range map[string]bool{
		"response with its request":    true,
		"response without its request": false,
	} {
		t.Run(name, func(t *testing.T) {
			client := anthropic.NewClient(
				option.WithAPIKey("my-anthropic-api-key"),
				option.WithHTTPClient(&http.Client{
					Transport: &closureTransport{
						fn: func(req *http.Request) (*http.Response, error) {
							res := &http.Response{StatusCode: http.StatusBadRequest}
							if responseHasRequest {
								res.Request = req
							}
							return res, nil
						},
					},
				}),
				option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
					req.Method = http.MethodPatch
					req.URL.Scheme, req.URL.Host, req.URL.Path = "http", "sent.example.com", "/sent"
					req.URL.RawQuery = "token=sent-secret"
					req.Header.Set("X-Sent-Token", "sent-secret")
					return next(req)
				}),
			)
			_, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
				MaxTokens: 1024,
				Messages: []anthropic.MessageParam{{
					OfUser: &anthropic.UserMessageParam{
						Content: []anthropic.ContentBlockParamUnion{{
							OfText: &anthropic.TextBlockParam{
								Text: "x",
							},
						}},
					},
				}},
				Model: anthropic.ModelClaudeOpus5_5,
			})
			var apiErr *anthropic.Error
			if !errors.As(err, &apiErr) {
				t.Fatalf("Expected an API error, got %v", err)
			}
			sent, u := "PATCH http://sent.example.com/sent", apiErr.Request.URL
			if got := apiErr.Request.Method + " " + u.Scheme + "://" + u.Host + u.Path; (got == sent) != responseHasRequest {
				t.Errorf("Expected %q only if the response has its request, got %q", sent, got)
			}
			for _, text := range []string{err.Error(), string(apiErr.DumpRequest(true))} {
				if strings.Contains(text, "/sent") != responseHasRequest {
					t.Errorf("Expected the path that was sent only if the response has its request, got:\n%s", text)
				}
				if strings.Contains(text, "sent-secret") {
					t.Errorf("Expected no query or header that a middleware added, got:\n%s", text)
				}
			}
		})
	}
}

func TestContextCancel(t *testing.T) {
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					<-req.Context().Done()
					return nil, req.Context().Err()
				},
			},
		}),
	)
	cancelCtx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := client.Messages.New(cancelCtx, anthropic.MessageNewParams{
		MaxTokens: 1024,
		Messages: []anthropic.MessageParam{{
			OfUser: &anthropic.UserMessageParam{
				Content: []anthropic.ContentBlockParamUnion{{
					OfText: &anthropic.TextBlockParam{
						Text: "x",
					},
				}},
			},
		}},
		Model: anthropic.ModelClaudeOpus5_5,
	})
	if err == nil {
		t.Error("Expected there to be a cancel error")
	}
}

func TestContextCancelDelay(t *testing.T) {
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					<-req.Context().Done()
					return nil, req.Context().Err()
				},
			},
		}),
	)
	cancelCtx, cancel := context.WithTimeout(context.Background(), 2*time.Millisecond)
	defer cancel()
	_, err := client.Messages.New(cancelCtx, anthropic.MessageNewParams{
		MaxTokens: 1024,
		Messages: []anthropic.MessageParam{{
			OfUser: &anthropic.UserMessageParam{
				Content: []anthropic.ContentBlockParamUnion{{
					OfText: &anthropic.TextBlockParam{
						Text: "x",
					},
				}},
			},
		}},
		Model: anthropic.ModelClaudeOpus5_5,
	})
	if err == nil {
		t.Error("expected there to be a cancel error")
	}
}

func TestRequestTimeoutRetried(t *testing.T) {
	attempts := 0
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					attempts++
					<-req.Context().Done()
					return nil, req.Context().Err()
				},
			},
		}),
	)
	_, err := client.Messages.New(
		context.Background(),
		anthropic.MessageNewParams{
			MaxTokens: 1024,
			Messages: []anthropic.MessageParam{{
				OfUser: &anthropic.UserMessageParam{
					Content: []anthropic.ContentBlockParamUnion{{
						OfText: &anthropic.TextBlockParam{
							Text: "x",
						},
					}},
				},
			}},
			Model: anthropic.ModelClaudeOpus5_5,
		},
		option.WithRequestTimeout((10 * time.Millisecond)),
		option.WithMaxRetries(1),
	)
	if err != context.DeadlineExceeded {
		t.Errorf("expected context.DeadlineExceeded itself after exhausting retries, got: %v", err)
	}
	if want := 2; attempts != want {
		t.Errorf("Expected %d attempts, got %d", want, attempts)
	}
}

func TestRequestTimeoutNotRetriedAfterContextDone(t *testing.T) {
	attempts := 0
	cancelCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					attempts++
					cancel()
					<-req.Context().Done()
					return nil, req.Context().Err()
				},
			},
		}),
	)
	_, err := client.Messages.New(
		cancelCtx,
		anthropic.MessageNewParams{
			MaxTokens: 1024,
			Messages: []anthropic.MessageParam{{
				OfUser: &anthropic.UserMessageParam{
					Content: []anthropic.ContentBlockParamUnion{{
						OfText: &anthropic.TextBlockParam{
							Text: "x",
						},
					}},
				},
			}},
			Model: anthropic.ModelClaudeOpus5_5,
		},
		option.WithRequestTimeout(time.Second),
	)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled, got: %v", err)
	}
	if want := 1; attempts != want {
		t.Errorf("Expected %d attempts, got %d", want, attempts)
	}
}

func TestResponseBodyReadErrorRetried(t *testing.T) {
	var body []byte
	attempts := 0
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					attempts++
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(iotest.ErrReader(io.ErrUnexpectedEOF)),
					}, nil
				},
			},
		}),
	)
	_, err := client.Messages.New(
		context.Background(),
		anthropic.MessageNewParams{
			MaxTokens: 1024,
			Messages: []anthropic.MessageParam{{
				OfUser: &anthropic.UserMessageParam{
					Content: []anthropic.ContentBlockParamUnion{{
						OfText: &anthropic.TextBlockParam{
							Text: "x",
						},
					}},
				},
			}},
			Model: anthropic.ModelClaudeOpus5_5,
		},
		option.WithResponseBodyInto(&body),
		option.WithMaxRetries(1),
	)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected io.ErrUnexpectedEOF after exhausting retries, got: %v", err)
	}
	if want := 2; attempts != want {
		t.Errorf("Expected %d attempts, got %d", want, attempts)
	}
}

func TestRetriedResponseBodyNotRead(t *testing.T) {
	attempts := 0
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					attempts++
					if attempts == 1 {
						return &http.Response{
							StatusCode: http.StatusInternalServerError,
							Header: http.Header{
								http.CanonicalHeaderKey("Retry-After-Ms"): []string{"1"},
							},
							Body: unreadBody{t},
						}, nil
					}
					return &http.Response{
						StatusCode: http.StatusBadRequest,
						Body:       http.NoBody,
					}, nil
				},
			},
		}),
	)
	_, err := client.Messages.New(
		context.Background(),
		anthropic.MessageNewParams{
			MaxTokens: 1024,
			Messages: []anthropic.MessageParam{{
				OfUser: &anthropic.UserMessageParam{
					Content: []anthropic.ContentBlockParamUnion{{
						OfText: &anthropic.TextBlockParam{
							Text: "x",
						},
					}},
				},
			}},
			Model: anthropic.ModelClaudeOpus5_5,
		},
		option.WithMaxRetries(1),
	)
	if err == nil {
		t.Error("expected the error of the last response")
	}
	if want := 2; attempts != want {
		t.Errorf("Expected %d attempts, got %d", want, attempts)
	}
}

func TestCutOffErrorBodyKeepsStatus(t *testing.T) {
	attempts := 0
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					attempts++
					return &http.Response{
						StatusCode: http.StatusBadRequest,
						Body:       io.NopCloser(iotest.ErrReader(io.ErrUnexpectedEOF)),
					}, nil
				},
			},
		}),
	)
	_, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		MaxTokens: 1024,
		Messages: []anthropic.MessageParam{{
			OfUser: &anthropic.UserMessageParam{
				Content: []anthropic.ContentBlockParamUnion{{
					OfText: &anthropic.TextBlockParam{
						Text: "x",
					},
				}},
			},
		}},
		Model: anthropic.ModelClaudeOpus5_5,
	})
	var apiErr *anthropic.Error
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("expected an Error with status 400, got: %#v", err)
	}
	if want := 1; attempts != want {
		t.Errorf("Expected %d attempts, got %d", want, attempts)
	}
}

func TestResponseBodyReadErrorKeepsResponse(t *testing.T) {
	var body []byte
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(iotest.ErrReader(io.ErrUnexpectedEOF)),
					}, nil
				},
			},
		}),
	)
	var res *http.Response
	_, err := client.Messages.New(
		context.Background(),
		anthropic.MessageNewParams{
			MaxTokens: 1024,
			Messages: []anthropic.MessageParam{{
				OfUser: &anthropic.UserMessageParam{
					Content: []anthropic.ContentBlockParamUnion{{
						OfText: &anthropic.TextBlockParam{
							Text: "x",
						},
					}},
				},
			}},
			Model: anthropic.ModelClaudeOpus5_5,
		},
		option.WithResponseBodyInto(&body),
		option.WithMaxRetries(1),
		option.WithResponseInto(&res),
	)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected io.ErrUnexpectedEOF, got: %v", err)
	}
	if res == nil || res.StatusCode != http.StatusOK {
		t.Errorf("expected the response that was received, got: %v", res)
	}
}

func TestResponseBodyReadErrorNotRetriedWhenToldNotTo(t *testing.T) {
	var body []byte
	attempts := 0
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					attempts++
					return &http.Response{
						StatusCode: http.StatusOK,
						Header: http.Header{
							http.CanonicalHeaderKey("X-Should-Retry"): []string{"false"},
						},
						Body: io.NopCloser(iotest.ErrReader(io.ErrUnexpectedEOF)),
					}, nil
				},
			},
		}),
	)
	_, err := client.Messages.New(
		context.Background(),
		anthropic.MessageNewParams{
			MaxTokens: 1024,
			Messages: []anthropic.MessageParam{{
				OfUser: &anthropic.UserMessageParam{
					Content: []anthropic.ContentBlockParamUnion{{
						OfText: &anthropic.TextBlockParam{
							Text: "x",
						},
					}},
				},
			}},
			Model: anthropic.ModelClaudeOpus5_5,
		},
		option.WithResponseBodyInto(&body),
		option.WithMaxRetries(2),
	)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected io.ErrUnexpectedEOF, got: %v", err)
	}
	if want := 1; attempts != want {
		t.Errorf("Expected %d attempts, got %d", want, attempts)
	}
}

func TestConnectionFailureNamesHostAndKeepsCause(t *testing.T) {
	for name, test := range map[string]struct {
		cause   error
		timeout bool
	}{
		"network":                  {cause: &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}},
		"timeout":                  {cause: &net.OpError{Op: "dial", Net: "tcp", Err: os.ErrDeadlineExceeded}, timeout: true},
		"certificate":              {cause: &tls.CertificateVerificationError{Err: errors.New("unknown authority")}},
		"closed connection":        {cause: io.EOF},
		"closed HTTP/2 connection": {cause: io.ErrUnexpectedEOF},
	} {
		t.Run(name, func(t *testing.T) {
			client := anthropic.NewClient(
				option.WithAPIKey("my-anthropic-api-key"),
				option.WithBaseURL("https://user:password@example.com:8443"),
				option.WithHTTPClient(&http.Client{
					Transport: &closureTransport{
						fn: func(req *http.Request) (*http.Response, error) {
							return nil, test.cause
						},
					},
				}),
			)

			_, err := client.Messages.New(
				context.Background(),
				anthropic.MessageNewParams{
					MaxTokens: 1024,
					Messages: []anthropic.MessageParam{{
						OfUser: &anthropic.UserMessageParam{
							Content: []anthropic.ContentBlockParamUnion{{
								OfText: &anthropic.TextBlockParam{
									Text: "x",
								},
							}},
						},
					}},
					Model: anthropic.ModelClaudeOpus5_5,
				},
				option.WithMaxRetries(0),
			)

			if want := "anthropic: connection to example.com:8443 failed: " + test.cause.Error(); err == nil || err.Error() != want {
				t.Errorf("Expected error %q, got %q", want, err)
			}
			var urlErr *url.Error
			if !errors.As(err, &urlErr) || !errors.Is(err, test.cause) {
				t.Errorf("Expected a *url.Error and %T in the chain of %#v", test.cause, err)
			}
			if netErr, ok := err.(net.Error); !ok || netErr.Timeout() != test.timeout {
				t.Errorf("Expected a net.Error with Timeout() == %t, got %#v", test.timeout, err)
			}
		})
	}
}

func TestConnectionFailureNamesHostThatFailed(t *testing.T) {
	for name, test := range map[string]struct {
		middleware []option.Middleware
		host       string
	}{
		"redirect to another host": {host: "other.example.com:9443"},
		"middleware that changes the host": {
			middleware: []option.Middleware{func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
				req.URL.Host = "other.example.com:9443"
				return next(req)
			}},
			host: "other.example.com:9443",
		},
		"error without a URL": {
			middleware: []option.Middleware{func(*http.Request, option.MiddlewareNext) (*http.Response, error) {
				return nil, &url.Error{Op: "Get", Err: io.EOF}
			}},
			host: "example.com:8443",
		},
	} {
		t.Run(name, func(t *testing.T) {
			client := anthropic.NewClient(
				option.WithAPIKey("my-anthropic-api-key"),
				option.WithBaseURL("https://user:password@example.com:8443"),
				option.WithHTTPClient(&http.Client{
					Transport: &closureTransport{
						fn: func(req *http.Request) (*http.Response, error) {
							if req.URL.Host == "example.com:8443" {
								return &http.Response{
									StatusCode: http.StatusFound,
									Header:     http.Header{"Location": []string{"https://user:password@other.example.com:9443/path?query"}},
									Body:       http.NoBody,
								}, nil
							}
							return nil, io.EOF
						},
					},
				}),
				option.WithMiddleware(test.middleware...),
			)

			_, err := client.Messages.New(
				context.Background(),
				anthropic.MessageNewParams{
					MaxTokens: 1024,
					Messages: []anthropic.MessageParam{{
						OfUser: &anthropic.UserMessageParam{
							Content: []anthropic.ContentBlockParamUnion{{
								OfText: &anthropic.TextBlockParam{
									Text: "x",
								},
							}},
						},
					}},
					Model: anthropic.ModelClaudeOpus5_5,
				},
				option.WithMaxRetries(0),
			)

			if want := "anthropic: connection to " + test.host + " failed: EOF"; err == nil || err.Error() != want {
				t.Errorf("Expected error %q, got %q", want, err)
			}
		})
	}
}

func TestOtherHTTPClientErrorsAreNotWrapped(t *testing.T) {
	for name, cause := range map[string]error{
		"error of a custom transport":        errors.New("transport failed"),
		"network error inside another error": fmt.Errorf("transport failed: %w", &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}),
	} {
		t.Run(name, func(t *testing.T) {
			client := anthropic.NewClient(
				option.WithAPIKey("my-anthropic-api-key"),
				option.WithBaseURL("https://user:password@example.com:8443"),
				option.WithHTTPClient(&http.Client{
					Transport: &closureTransport{
						fn: func(req *http.Request) (*http.Response, error) {
							return nil, cause
						},
					},
				}),
			)

			_, err := client.Messages.New(
				context.Background(),
				anthropic.MessageNewParams{
					MaxTokens: 1024,
					Messages: []anthropic.MessageParam{{
						OfUser: &anthropic.UserMessageParam{
							Content: []anthropic.ContentBlockParamUnion{{
								OfText: &anthropic.TextBlockParam{
									Text: "x",
								},
							}},
						},
					}},
					Model: anthropic.ModelClaudeOpus5_5,
				},
				option.WithMaxRetries(0),
			)

			if _, ok := err.(*url.Error); !ok {
				t.Errorf("Expected the *url.Error of the HTTP client, got %#v", err)
			}
		})
	}
}

// doerFunc is an HTTP client that is not an *http.Client, which a request keeps in a
// field of its own.
type doerFunc func(req *http.Request) (*http.Response, error)

func (f doerFunc) Do(req *http.Request) (*http.Response, error) { return f(req) }

// The request for the next page of a list is a clone of the request for the page before it.
func TestClonedRequestKeepsCustomHTTPClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("request did not go through the custom HTTP client: %s", r.URL)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	requests := 0
	cfg, err := requestconfig.NewRequestConfig(
		context.Background(),
		http.MethodGet,
		"cards",
		nil,
		nil,
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithBaseURL(server.URL),
		option.WithMaxRetries(0),
		option.WithHTTPClient(doerFunc(func(req *http.Request) (*http.Response, error) {
			requests++
			return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Request: req}, nil
		})),
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, cfg := range []*requestconfig.RequestConfig{cfg, cfg.Clone(context.Background())} {
		if err := cfg.Execute(); err != nil {
			t.Fatal(err)
		}
	}
	if requests != 2 {
		t.Errorf("the custom HTTP client got %d requests, want 2", requests)
	}
}

func TestEveryAttemptHasTheQualifiers(t *testing.T) {
	qualifiers := map[string]string{"variant": "b"}
	var got []map[string]string
	cfg, err := requestconfig.NewRequestConfig(
		context.Background(),
		http.MethodGet,
		"cards",
		nil,
		nil,
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithBaseURL("http://localhost"),
		option.WithMaxRetries(1),
		option.WithHTTPClient(doerFunc(func(req *http.Request) (*http.Response, error) {
			got = append(got, requestconfig.Qualifiers(req))
			return &http.Response{
				StatusCode: http.StatusTooManyRequests,
				Header:     http.Header{"Retry-After-Ms": []string{"1"}},
				Body:       http.NoBody,
				Request:    req,
			}, nil
		})),
		requestconfig.WithQualifiers(qualifiers),
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, cfg := range []*requestconfig.RequestConfig{cfg, cfg.Clone(context.Background())} {
		if err := cfg.Execute(); err == nil {
			t.Fatal("Expected there to be an error")
		}
	}
	want := []map[string]string{qualifiers, qualifiers, qualifiers, qualifiers}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Expected %v qualifiers, got %v", want, got)
	}
}

func TestEachRequestOfAnOuterMiddlewareHasItsOwnRetriesAndTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg, err := requestconfig.NewRequestConfig(
			context.Background(),
			http.MethodGet,
			"cards",
			nil,
			nil,
			option.WithAPIKey("my-anthropic-api-key"),
			option.WithBaseURL("http://localhost"),
			option.WithMaxRetries(1),
			option.WithRequestTimeout(time.Minute),
		)
		if err != nil {
			t.Fatal(err)
		}
		attempts := 0
		cfg.Middlewares = append(cfg.Middlewares, func(req *http.Request, _ option.MiddlewareNext) (*http.Response, error) {
			attempts++
			if attempts%2 == 1 {
				<-req.Context().Done()
				return nil, req.Context().Err()
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("ok"))}, nil
		})
		cfg.OuterMiddleware = func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
			if _, err := next(req); err != nil {
				return nil, err
			}
			return next(req)
		}
		cfg = cfg.Clone(context.Background())
		var got string
		cfg.ResponseBodyInto = &got

		err = cfg.Execute()

		if err != nil || got != "ok" || attempts != 4 {
			t.Errorf("got %q and the error %v after %d attempts, want ok after 4", got, err, attempts)
		}
	})
}

func newConservativeRetriesRequest(baseURL string, httpClient *http.Client, opts ...option.RequestOption) (*requestconfig.RequestConfig, error) {
	var res any
	opts = append(
		opts,
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithBaseURL(baseURL),
		option.WithHTTPClient(httpClient),
		requestconfig.WithConservativeRetries(),
	)
	return requestconfig.NewRequestConfig(context.Background(), http.MethodPost, "cards", nil, &res, opts...)
}

func sendWithConservativeRetries(baseURL string, httpClient *http.Client, opts ...option.RequestOption) error {
	cfg, err := newConservativeRetriesRequest(baseURL, httpClient, opts...)
	if err != nil {
		return err
	}
	return cfg.Execute()
}

func TestConservativeRetriesResendOnlyOnRateLimit(t *testing.T) {
	for _, c := range []struct {
		status      int
		shouldRetry string
		attempts    int
	}{
		{http.StatusRequestTimeout, "", 1},
		{http.StatusConflict, "", 1},
		{http.StatusInternalServerError, "", 1},
		{http.StatusServiceUnavailable, "", 1},
		{http.StatusInternalServerError, "true", 1},
		{http.StatusServiceUnavailable, "true", 1},
		{http.StatusGatewayTimeout, "true", 1},
		{529, "true", 1},
		{http.StatusTooManyRequests, "", 3},
		{http.StatusTooManyRequests, "true", 3},
		{http.StatusTooManyRequests, "false", 1},
	} {
		attempts := 0
		httpClient := &http.Client{Transport: &closureTransport{fn: func(req *http.Request) (*http.Response, error) {
			attempts++
			header := http.Header{"Retry-After-Ms": {"1"}, "X-Should-Retry": {c.shouldRetry}}
			return &http.Response{StatusCode: c.status, Header: header}, nil
		}}}

		err := sendWithConservativeRetries("http://localhost", httpClient)

		if err == nil {
			t.Errorf("status %d: expected an error", c.status)
		}
		if attempts != c.attempts {
			t.Errorf("status %d, x-should-retry %q: got %d attempts, want %d", c.status, c.shouldRetry, attempts, c.attempts)
		}
	}
}

func TestClonedRequestKeepsConservativeRetries(t *testing.T) {
	attempts := 0
	httpClient := &http.Client{Transport: &closureTransport{fn: func(req *http.Request) (*http.Response, error) {
		attempts++
		return &http.Response{StatusCode: http.StatusInternalServerError, Header: http.Header{"Retry-After-Ms": {"1"}}}, nil
	}}}
	cfg, err := newConservativeRetriesRequest("http://localhost", httpClient)
	if err != nil {
		t.Fatal(err)
	}

	err = cfg.Clone(context.Background()).Execute()

	if err == nil {
		t.Error("expected an error")
	}
	if attempts != 1 {
		t.Errorf("got %d attempts, want 1", attempts)
	}
}

func TestConservativeRetriesResendWhatWasNeverSent(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("the request must not reach the server")
	}))
	defer server.Close()

	for name, dial := range map[string]func(ctx context.Context, network, addr string) (net.Conn, error){
		"dial": func(context.Context, string, string) (net.Conn, error) {
			return nil, errors.New("connection refused")
		},
		"TLS handshake": (&net.Dialer{}).DialContext,
	} {
		var dials atomic.Int32
		httpClient := &http.Client{Transport: &http.Transport{
			DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				dials.Add(1)
				return dial(ctx, network, addr)
			},
		}}

		err := sendWithConservativeRetries(server.URL, httpClient, option.WithMaxRetries(1))

		if err == nil {
			t.Errorf("%s: expected an error", name)
		}
		if got := dials.Load(); got != 2 {
			t.Errorf("%s: got %d dials, want 2", name, got)
		}
	}
}

func TestConservativeRetriesDoNotResendWhatMayHaveBeenSent(t *testing.T) {
	for name, c := range map[string]struct {
		handler http.HandlerFunc
		opts    []option.RequestOption
	}{
		"connection dropped before a response": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				panic(http.ErrAbortHandler)
			},
		},
		"connection dropped part-way through the body": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Length", "100")
				_, _ = w.Write([]byte("{"))
				w.(http.Flusher).Flush()
				panic(http.ErrAbortHandler)
			},
		},
		"attempt timed out after it connected": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				<-r.Context().Done()
			},
			opts: []option.RequestOption{option.WithRequestTimeout(100 * time.Millisecond)},
		},
	} {
		for _, http2 := range []bool{false, true} {
			var attempts atomic.Int32
			server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				attempts.Add(1)
				c.handler(w, r)
			}))
			server.EnableHTTP2 = http2
			server.StartTLS()

			err := sendWithConservativeRetries(server.URL, server.Client(), c.opts...)

			server.CloseClientConnections()
			server.Close()
			if err == nil {
				t.Errorf("%s, HTTP/2 %v: expected an error", name, http2)
			}
			if got := attempts.Load(); got != 1 {
				t.Errorf("%s, HTTP/2 %v: got %d attempts, want 1", name, http2, got)
			}
		}
	}
}

func TestConservativeRetriesDoNotResendWithOtherTransports(t *testing.T) {
	attempts := 0
	httpClient := &http.Client{Transport: &closureTransport{fn: func(req *http.Request) (*http.Response, error) {
		attempts++
		return nil, errors.New("connection refused")
	}}}

	err := sendWithConservativeRetries("http://localhost", httpClient)

	if err == nil {
		t.Error("expected an error")
	}
	if attempts != 1 {
		t.Errorf("got %d attempts, want 1", attempts)
	}
}

// fakeTracerProvider makes spans that keep their status and whether they ended. The
// method of the provider, of its tracer or of its spans that panicIn names panics.
type fakeTracerProvider struct {
	embedded.TracerProvider
	panicIn string
	// sampling is empty for spans that record, "drop" for spans that do not and
	// have a valid context, as a sampler that drops them makes them, and "invalid"
	// for spans that do not record and have no valid context.
	sampling string
	spans    []*fakeSpan
}

func (p *fakeTracerProvider) fail(method string) {
	if p.panicIn == method {
		panic(method + " failed")
	}
}

func (p *fakeTracerProvider) Tracer(string, ...trace.TracerOption) trace.Tracer {
	p.fail("Tracer")
	return fakeTracer{provider: p}
}

type fakeTracer struct {
	embedded.Tracer
	provider *fakeTracerProvider
}

func (t fakeTracer) Start(ctx context.Context, _ string, _ ...trace.SpanStartOption) (context.Context, trace.Span) {
	t.provider.fail("Start")
	s := &fakeSpan{provider: t.provider}
	t.provider.spans = append(t.provider.spans, s)
	return trace.ContextWithSpan(ctx, s), s
}

type fakeSpan struct {
	noop.Span
	provider *fakeTracerProvider
	status   codes.Code
	ended    bool
}

func (s *fakeSpan) IsRecording() bool { return !s.ended && s.provider.sampling == "" }

func (s *fakeSpan) SpanContext() trace.SpanContext {
	config := trace.SpanContextConfig{TraceID: trace.TraceID{1}, SpanID: trace.SpanID{1}, TraceFlags: trace.FlagsSampled}
	switch s.provider.sampling {
	case "drop":
		config.TraceFlags = 0
	case "invalid":
		config = trace.SpanContextConfig{}
	}
	return trace.NewSpanContext(config)
}

func (s *fakeSpan) SetAttributes(...attribute.KeyValue) { s.provider.fail("SetAttributes") }

func (s *fakeSpan) SetStatus(code codes.Code, _ string) {
	s.provider.fail("SetStatus")
	s.status = code
}

func (s *fakeSpan) End(...trace.SpanEndOption) { s.ended = true }

func (s *fakeSpan) TracerProvider() trace.TracerProvider { return s.provider }

// fakePropagator counts how often the SDK has it write a trace context: traceparent
// for a span, and baggage with or without one.
type fakePropagator struct {
	injects int
	panics  bool
}

func (p *fakePropagator) Inject(ctx context.Context, carrier propagation.TextMapCarrier) {
	p.injects++
	if p.panics {
		panic("Inject failed")
	}
	propagation.TraceContext{}.Inject(ctx, carrier)
	carrier.Set("baggage", "tenant=acme")
}

func (p *fakePropagator) Extract(ctx context.Context, _ propagation.TextMapCarrier) context.Context {
	return ctx
}

func (p *fakePropagator) Fields() []string { return []string{"traceparent", "baggage"} }

func usePropagator(t *testing.T, p *fakePropagator) {
	previous := otel.GetTextMapPropagator()
	t.Cleanup(func() { otel.SetTextMapPropagator(previous) })
	otel.SetTextMapPropagator(p)
}

// tracedAPI serves a card and the events of a card, after it has failed as many requests as
// failures says, and keeps the trace-context headers of each request.
type tracedAPI struct {
	failures     int
	traceHeaders [][]string
}

func (a *tracedAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.traceHeaders = append(a.traceHeaders, []string{r.Header.Get("traceparent"), r.Header.Get("baggage")})
	if a.failures > 0 {
		a.failures--
		w.Header().Set("Retry-After-Ms", "1")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if r.URL.Path == "/cards/card_1/events" {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "event: card\ndata: {\"message\":\"a\"}\n\nevent: card\ndata: {\"message\":\"b\"}\n\n")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, "{\"token\":\"card_1\"}")
}

func newTracedAPIClient(t *testing.T, a *tracedAPI, opts ...option.RequestOption) anthropic.Client {
	t.Setenv("ANTHROPIC_OPEN_TELEMETRY", "")
	server := httptest.NewServer(a)
	t.Cleanup(server.Close)
	return anthropic.NewClient(append([]option.RequestOption{
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithBaseURL(server.URL),
		option.WithMaxRetries(1),
	}, opts...)...)
}

// getCard gets the card the way an SDK method does, which names the span of its call.
func getCard(client anthropic.Client, opts ...option.RequestOption) error {
	var card struct {
		Token string `json:"token"`
	}
	err := client.Get(context.Background(), "cards/card_1", nil, &card, append(opts, requestconfig.WithSpan("cards.retrieve", "/cards/{card_id}"))...)
	if err == nil && card.Token != "card_1" {
		err = fmt.Errorf("the call returned the card %q", card.Token)
	}
	return err
}

func TestTraceContextPropagation(t *testing.T) {
	const withSpan = "00-01000000000000000000000000000000-0100000000000000-01"
	tests := []struct {
		name string
		// env is the value of the variable, which is as good as unset when it is empty.
		env        string
		opts       []option.RequestOption
		noProvider bool
		want       bool
	}{
		{name: "on by default", want: true},
		{name: "off by the option", opts: []option.RequestOption{option.WithOpenTelemetryPropagation(false)}},
		{name: "off by the variable in any case", env: "FALSE"},
		{name: "only false turns it off", env: "0", want: true},
		{name: "the option wins over the variable", env: "false", opts: []option.RequestOption{option.WithOpenTelemetryPropagation(true)}, want: true},
		{name: "on without a tracer provider", noProvider: true, want: true},
		{name: "off without a tracer provider", noProvider: true, opts: []option.RequestOption{option.WithOpenTelemetryPropagation(false)}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("ANTHROPIC_OPEN_TELEMETRY_PROPAGATION", test.env)
			headers := &fakePropagator{}
			usePropagator(t, headers)
			spans := &fakeTracerProvider{}
			if !test.noProvider {
				test.opts = append(test.opts, option.WithTracerProvider(spans))
			}
			// The first attempt fails, so that the call makes a second one.
			server := &tracedAPI{failures: 1}
			client := newTracedAPIClient(t, server, test.opts...)

			if err := getCard(client); err != nil {
				t.Fatal(err)
			}

			want := []string{"", ""}
			if test.want {
				want[1] = "tenant=acme"
				if !test.noProvider {
					want[0] = withSpan
				}
			}
			if !slices.EqualFunc(server.traceHeaders, [][]string{want, want}, slices.Equal[[]string]) {
				t.Errorf("the attempts had the trace-context headers %q, want %q twice", server.traceHeaders, want)
			}
			if !test.want && headers.injects != 0 {
				t.Errorf("the SDK called the propagator %d times, want 0", headers.injects)
			}
			if test.noProvider {
				return
			}
			if len(spans.spans) != 1 || !spans.spans[0].ended || spans.spans[0].status != codes.Ok {
				t.Errorf("the call has the spans %+v, want one that ended with status Ok", spans.spans)
			}
		})
	}
}

// spanTransport keeps the span that the context of each request holds, which is the
// one that the application's HTTP instrumentation parents its spans to.
type spanTransport struct{ spans []trace.Span }

func (t *spanTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	t.spans = append(t.spans, trace.SpanFromContext(req.Context()))
	return http.DefaultTransport.RoundTrip(req)
}

// With the propagation off, the context of a span that a sampler dropped still
// reaches the application's HTTP instrumentation, in the context of each attempt.
func TestTraceContextPropagationOffKeepsDroppedSpan(t *testing.T) {
	tests := []struct {
		name        string
		sampling    string
		propagation bool
		// wantSpan is whether the context of each attempt holds the span of the call.
		wantSpan        bool
		wantTraceparent string
	}{
		{name: "a dropped span is in the context and not in the headers", sampling: "drop", wantSpan: true},
		{name: "a span without a valid context is in neither", sampling: "invalid"},
		{name: "with the propagation on a dropped span is in both", sampling: "drop", propagation: true, wantSpan: true, wantTraceparent: "00-01000000000000000000000000000000-0100000000000000-00"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			headers := &fakePropagator{}
			usePropagator(t, headers)
			spans := &fakeTracerProvider{sampling: test.sampling}
			seen := &spanTransport{}
			// The first attempt fails, so that the call makes a second one.
			server := &tracedAPI{failures: 1}
			client := newTracedAPIClient(t, server,
				option.WithTracerProvider(spans),
				option.WithOpenTelemetryPropagation(test.propagation),
				option.WithHTTPClient(&http.Client{Transport: seen}),
			)

			if err := getCard(client); err != nil {
				t.Fatal(err)
			}

			if len(spans.spans) != 1 || len(seen.spans) != 2 || len(server.traceHeaders) != 2 {
				t.Fatalf("the call started %d spans and made %d attempts, want 1 and 2", len(spans.spans), len(seen.spans))
			}
			for attempt, inContext := range seen.spans {
				if got := inContext == trace.Span(spans.spans[0]); got != test.wantSpan {
					t.Errorf("attempt %d: the context holds the span of the call: %t, want %t", attempt, got, test.wantSpan)
				}
				if got := inContext.SpanContext(); test.wantSpan && (!got.IsValid() || got.IsSampled()) {
					t.Errorf("attempt %d: the context holds the span context %+v, want a valid one that is not sampled", attempt, got)
				}
				if got := server.traceHeaders[attempt][0]; got != test.wantTraceparent {
					t.Errorf("attempt %d: traceparent is %q, want %q", attempt, got, test.wantTraceparent)
				}
			}
			if !test.propagation && headers.injects != 0 {
				t.Errorf("the SDK called the propagator %d times, want 0", headers.injects)
			}
		})
	}
}

func TestTelemetryPanicsStayOutOfTheCall(t *testing.T) {
	handled := 0
	previous := otel.GetErrorHandler()
	t.Cleanup(func() { otel.SetErrorHandler(previous) })
	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(error) { handled++ }))
	// check runs call, which makes one API call that has spans as their provider p
	// makes them, and fails the test unless the panic reached the error handler
	// only, and every span that started ended.
	check := func(t *testing.T, p *fakeTracerProvider, wantSpans int, call func() error) {
		t.Helper()
		before := handled
		if err := call(); err != nil {
			t.Errorf("the call failed: %v", err)
		}
		if handled == before {
			t.Error("the OpenTelemetry error handler did not get the panic")
		}
		if len(p.spans) != wantSpans {
			t.Errorf("the call started %d spans, want %d", len(p.spans), wantSpans)
		}
		for _, s := range p.spans {
			if !s.ended {
				t.Error("the span of the call did not end")
			}
		}
	}

	// What the application gives the SDK: a tracer provider and a propagator.
	for method, wantSpans := range map[string]int{"Tracer": 0, "Start": 0, "SetAttributes": 1, "SetStatus": 1, "Inject": 1} {
		t.Run(method+" of the application", func(t *testing.T) {
			t.Setenv("ANTHROPIC_OPEN_TELEMETRY_PROPAGATION", "")
			usePropagator(t, &fakePropagator{panics: method == "Inject"})
			p := &fakeTracerProvider{panicIn: method}
			client := newTracedAPIClient(t, &tracedAPI{}, option.WithTracerProvider(p))
			check(t, p, wantSpans, func() error { return getCard(client) })
		})
	}

	// What an SDK method records of its own.
	failed := func(hook string) { panic(hook + " failed") }
	recorders := map[string]requestconfig.SpanRecorder{
		"StartAttributes": {StartAttributes: func(http.Header) []attribute.KeyValue { failed("StartAttributes"); return nil }},
		"RecordRequest":   {RecordRequest: func(*tracing.APICall) { failed("RecordRequest") }},
		"RecordResult":    {RecordResult: func(*tracing.APICall, error) { failed("RecordResult") }},
	}
	for hook, recorder := range recorders {
		t.Run(hook+" of the method", func(t *testing.T) {
			p := &fakeTracerProvider{}
			client := newTracedAPIClient(t, &tracedAPI{}, option.WithTracerProvider(p))
			check(t, p, 1, func() error { return getCard(client, requestconfig.WithSpanRecorder("cards.retrieve", recorder)) })
			if len(p.spans) == 1 && p.spans[0].status != codes.Ok {
				t.Errorf("the span has the status %v, want Ok", p.spans[0].status)
			}
		})
	}
	t.Run("the request attributes of the method", func(t *testing.T) {
		p := &fakeTracerProvider{}
		client := newTracedAPIClient(t, &tracedAPI{}, option.WithTracerProvider(p))
		attrs := func() []attribute.KeyValue { failed("the request attributes"); return nil }
		check(t, p, 1, func() error { return getCard(client, requestconfig.WithSpanRequestAttributes(attrs)) })
	})
	observers := map[string]func(*tracing.APICall) tracing.StreamObserver{
		"StreamObserver": func(*tracing.APICall) tracing.StreamObserver {
			failed("StreamObserver")
			return tracing.StreamObserver{}
		},
		"OnEvent": func(*tracing.APICall) tracing.StreamObserver {
			return tracing.StreamObserver{OnEvent: func(ssestream.Event) { failed("OnEvent") }}
		},
		"OnDecoded": func(*tracing.APICall) tracing.StreamObserver {
			return tracing.StreamObserver{OnDecoded: func(ssestream.Event, any) { failed("OnDecoded") }}
		},
		// The stream ends without its last event, so it is incomplete.
		"OnIncomplete": func(*tracing.APICall) tracing.StreamObserver {
			return tracing.StreamObserver{LastEvent: "never sent", OnIncomplete: func() { failed("OnIncomplete") }}
		},
	}
	for hook, observer := range observers {
		t.Run(hook+" of the method", func(t *testing.T) {
			p := &fakeTracerProvider{}
			client := newTracedAPIClient(t, &tracedAPI{}, option.WithTracerProvider(p))
			recorder := requestconfig.SpanRecorder{StreamObserver: observer}
			check(t, p, 1, func() error {
				// A streaming method of the SDK makes its stream from the raw response.
				var raw *http.Response
				err := client.Get(context.Background(), "cards/card_1/events", nil, &raw, requestconfig.WithSpanRecorder("cards.stream", recorder))
				stream := ssestream.NewStream[struct {
					Message string `json:"message"`
				}](ssestream.NewDecoder(raw), err)
				var messages []string
				for stream.Next() {
					messages = append(messages, stream.Current().Message)
				}
				if err := stream.Err(); err != nil {
					return err
				}
				if !slices.Equal(messages, []string{"a", "b"}) {
					return fmt.Errorf("the stream had the messages %q", messages)
				}
				return nil
			})
			wantStatus := codes.Unset
			if hook == "OnIncomplete" {
				wantStatus = codes.Error
			}
			if len(p.spans) == 1 && p.spans[0].status != wantStatus {
				t.Errorf("the span has the status %v, want %v", p.spans[0].status, wantStatus)
			}
		})
	}
}

func TestContextDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		testTimeout := time.After(3 * time.Second)
		testDone := make(chan struct{})

		deadline := time.Now().Add(100 * time.Millisecond)
		deadlineCtx, cancel := context.WithDeadline(context.Background(), deadline)
		defer cancel()

		go func() {
			client := anthropic.NewClient(
				option.WithAPIKey("my-anthropic-api-key"),
				option.WithHTTPClient(&http.Client{
					Transport: &closureTransport{
						fn: func(req *http.Request) (*http.Response, error) {
							<-req.Context().Done()
							return nil, req.Context().Err()
						},
					},
				}),
			)
			_, err := client.Messages.New(deadlineCtx, anthropic.MessageNewParams{
				MaxTokens: 1024,
				Messages: []anthropic.MessageParam{{
					OfUser: &anthropic.UserMessageParam{
						Content: []anthropic.ContentBlockParamUnion{{
							OfText: &anthropic.TextBlockParam{
								Text: "x",
							},
						}},
					},
				}},
				Model: anthropic.ModelClaudeOpus5_5,
			})
			if err == nil {
				t.Error("expected there to be a deadline error")
			}
			close(testDone)
		}()

		select {
		case <-testTimeout:
			t.Fatal("client didn't finish in time")
		case <-testDone:
			if diff := time.Since(deadline); diff != 0 {
				t.Fatalf("client returned %s after the context deadline, want 0s", diff)
			}
		}
	})
}

func TestContextDeadlineStreaming(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		testTimeout := time.After(3 * time.Second)
		testDone := make(chan struct{})

		deadline := time.Now().Add(100 * time.Millisecond)
		deadlineCtx, cancel := context.WithDeadline(context.Background(), deadline)
		defer cancel()

		go func() {
			client := anthropic.NewClient(
				option.WithAPIKey("my-anthropic-api-key"),
				option.WithHTTPClient(&http.Client{
					Transport: &closureTransport{
						fn: func(req *http.Request) (*http.Response, error) {
							return &http.Response{
								StatusCode: 200,
								Status:     "200 OK",
								Body: io.NopCloser(
									io.Reader(readerFunc(func([]byte) (int, error) {
										<-req.Context().Done()
										return 0, req.Context().Err()
									})),
								),
							}, nil
						},
					},
				}),
			)
			stream := client.Messages.NewStreaming(deadlineCtx, anthropic.MessageNewParams{
				MaxTokens: 1024,
				Messages: []anthropic.MessageParam{{
					OfUser: &anthropic.UserMessageParam{
						Content: []anthropic.ContentBlockParamUnion{{
							OfText: &anthropic.TextBlockParam{
								Text: "x",
							},
						}},
					},
				}},
				Model: anthropic.ModelClaudeOpus5_5,
			})
			for stream.Next() {
				_ = stream.Current()
			}
			if stream.Err() == nil {
				t.Error("expected there to be a deadline error")
			}
			close(testDone)
		}()

		select {
		case <-testTimeout:
			t.Fatal("client didn't finish in time")
		case <-testDone:
			if diff := time.Since(deadline); diff != 0 {
				t.Fatalf("client returned %s after the context deadline, want 0s", diff)
			}
		}
	})
}

func TestContextDeadlineStreamingWithRequestTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		testTimeout := time.After(3 * time.Second)
		testDone := make(chan struct{})
		deadline := time.Now().Add(100 * time.Millisecond)

		go func() {
			client := anthropic.NewClient(
				option.WithAPIKey("my-anthropic-api-key"),
				option.WithHTTPClient(&http.Client{
					Transport: &closureTransport{
						fn: func(req *http.Request) (*http.Response, error) {
							return &http.Response{
								StatusCode: 200,
								Status:     "200 OK",
								Body: io.NopCloser(
									io.Reader(readerFunc(func([]byte) (int, error) {
										<-req.Context().Done()
										return 0, req.Context().Err()
									})),
								),
							}, nil
						},
					},
				}),
			)
			stream := client.Messages.NewStreaming(
				context.Background(),
				anthropic.MessageNewParams{
					MaxTokens: 1024,
					Messages: []anthropic.MessageParam{{
						OfUser: &anthropic.UserMessageParam{
							Content: []anthropic.ContentBlockParamUnion{{
								OfText: &anthropic.TextBlockParam{
									Text: "x",
								},
							}},
						},
					}},
					Model: anthropic.ModelClaudeOpus5_5,
				},
				option.WithRequestTimeout((100 * time.Millisecond)),
			)
			for stream.Next() {
				_ = stream.Current()
			}
			if stream.Err() == nil {
				t.Error("expected there to be a deadline error")
			}
			close(testDone)
		}()

		select {
		case <-testTimeout:
			t.Fatal("client didn't finish in time")
		case <-testDone:
			if diff := time.Since(deadline); diff != 0 {
				t.Fatalf("client returned %s after the context deadline, want 0s", diff)
			}
		}
	})
}

func TestStreamIdleTimeout(t *testing.T) {
	for _, test := range []struct {
		timeout     time.Duration
		cancelAfter time.Duration
		wantErr     error
		wantAfter   time.Duration
	}{
		{time.Minute, time.Hour, context.DeadlineExceeded, time.Minute},
		{time.Minute, time.Second, context.Canceled, time.Second},
		{0, time.Hour, context.Canceled, time.Hour},
	} {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			time.AfterFunc(test.cancelAfter, cancel)

			start := time.Now()
			client := anthropic.NewClient(
				option.WithAPIKey("my-anthropic-api-key"),
				option.WithHTTPClient(doerFunc(func(req *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: http.StatusOK,
						Request:    req,
						Body: readerFunc(func(p []byte) (int, error) {
							<-req.Context().Done()
							return 0, req.Context().Err()
						}),
					}, nil
				})),
			)

			stream := client.Messages.NewStreaming(
				ctx,
				anthropic.MessageNewParams{
					MaxTokens: 1024,
					Messages: []anthropic.MessageParam{{
						OfUser: &anthropic.UserMessageParam{
							Content: []anthropic.ContentBlockParamUnion{{
								OfText: &anthropic.TextBlockParam{
									Text: "x",
								},
							}},
						},
					}},
					Model: anthropic.ModelClaudeOpus5_5,
				},
				option.WithStreamIdleTimeout(test.timeout),
			)
			for stream.Next() {
			}
			if err, after := stream.Err(), time.Since(start); !errors.Is(err, test.wantErr) || after != test.wantAfter {
				t.Errorf("stream ended with %v after %s, want %v after %s", err, after, test.wantErr, test.wantAfter)
			}
		})
	}
}

func TestDefaultStreamIdleTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := context.Background()
		start := time.Now()
		client := anthropic.NewClient(
			option.WithAPIKey("my-anthropic-api-key"),
			option.WithHTTPClient(doerFunc(func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Request:    req,
					Body: readerFunc(func(p []byte) (int, error) {
						<-req.Context().Done()
						return 0, req.Context().Err()
					}),
				}, nil
			})),
		)

		stream := client.Messages.NewStreaming(ctx, anthropic.MessageNewParams{
			MaxTokens: 1024,
			Messages: []anthropic.MessageParam{{
				OfUser: &anthropic.UserMessageParam{
					Content: []anthropic.ContentBlockParamUnion{{
						OfText: &anthropic.TextBlockParam{
							Text: "x",
						},
					}},
				},
			}},
			Model: anthropic.ModelClaudeOpus5_5,
		})
		for stream.Next() {
		}
		if err, after := stream.Err(), time.Since(start); !errors.Is(err, context.DeadlineExceeded) || after != 5*time.Minute {
			t.Errorf("stream ended with %v after %s", err, after)
		}
	})
}

func TestStreamIdleTimeoutLimitsOnlyWaitsForData(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := context.Background()
		reads := 0
		client := anthropic.NewClient(
			option.WithAPIKey("my-anthropic-api-key"),
			option.WithHTTPClient(doerFunc(func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Request:    req,
					Body: readerFunc(func(p []byte) (int, error) {
						if reads++; reads > 3 {
							return 0, io.EOF
						}
						select {
						case <-req.Context().Done():
							return 0, req.Context().Err()
						case <-time.After(59 * time.Second):
							return copy(p, ": ping\n\n"), nil
						}
					}),
				}, nil
			})),
		)

		stream := client.Messages.NewStreaming(
			ctx,
			anthropic.MessageNewParams{
				MaxTokens: 1024,
				Messages: []anthropic.MessageParam{{
					OfUser: &anthropic.UserMessageParam{
						Content: []anthropic.ContentBlockParamUnion{{
							OfText: &anthropic.TextBlockParam{
								Text: "x",
							},
						}},
					},
				}},
				Model: anthropic.ModelClaudeOpus5_5,
			},
			option.WithStreamIdleTimeout(time.Minute),
		)
		time.Sleep(time.Hour)
		for stream.Next() {
		}
		if err := stream.Err(); err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
	})
}

func TestStreamIdleTimeoutKeepsRequestOfError(t *testing.T) {
	ctx := context.Background()
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(doerFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Request:    req,
				Body: readerFunc(func(p []byte) (int, error) {
					return copy(p, "event: error\ndata: {}\n\n"), io.EOF
				}),
			}, nil
		})),
	)

	stream := client.Messages.NewStreaming(
		ctx,
		anthropic.MessageNewParams{
			MaxTokens: 1024,
			Messages: []anthropic.MessageParam{{
				OfUser: &anthropic.UserMessageParam{
					Content: []anthropic.ContentBlockParamUnion{{
						OfText: &anthropic.TextBlockParam{
							Text: "x",
						},
					}},
				},
			}},
			Model: anthropic.ModelClaudeOpus5_5,
		},
		option.WithStreamIdleTimeout(time.Minute),
	)
	for stream.Next() {
	}
	var apiErr *anthropic.Error
	if !errors.As(stream.Err(), &apiErr) {
		t.Fatalf("Expected an API error, got %v", stream.Err())
	}
	if len(apiErr.DumpRequest(true)) == 0 {
		t.Error("Expected a dump of the request")
	}
}

func TestStreamErrorHasNoTrailingNewline(t *testing.T) {
	data := `{"message":"overloaded"}`
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: http.StatusOK,
						Request:    req,
						Body:       io.NopCloser(strings.NewReader("event: error\ndata: " + data + "\n\n")),
					}, nil
				},
			},
		}),
	)

	stream := client.Messages.NewStreaming(context.Background(), anthropic.MessageNewParams{
		MaxTokens: 1024,
		Messages: []anthropic.MessageParam{{
			OfUser: &anthropic.UserMessageParam{
				Content: []anthropic.ContentBlockParamUnion{{
					OfText: &anthropic.TextBlockParam{
						Text: "x",
					},
				}},
			},
		}},
		Model: anthropic.ModelClaudeOpus5_5,
	})
	for stream.Next() {
	}

	err := stream.Err()
	if err == nil {
		t.Fatal("Expected the error event to end the stream with an error")
	}
	if got := err.Error(); !strings.Contains(got, data) || strings.Contains(got, "\n") {
		t.Errorf("Expected the error to have %q and no newline, got %q", data, got)
	}
}

type readerFunc func([]byte) (int, error)

func (f readerFunc) Read(p []byte) (int, error) { return f(p) }
func (f readerFunc) Close() error               { return nil }

const bodyEvent = "{}\n"

// bodyServer answers a request with one event and leaves the response open. A request whose
// connection goes away is reported on gone.
type bodyServer struct {
	*httptest.Server
	t    *testing.T
	opts []option.RequestOption
	gone chan struct{}
}

func newBodyServer(t *testing.T, http2 bool, opts ...option.RequestOption) *bodyServer {
	s := &bodyServer{t: t, opts: opts, gone: make(chan struct{}, 1)}
	s.Server = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, bodyEvent)
		w.(http.Flusher).Flush()
		<-r.Context().Done()
		s.gone <- struct{}{}
	}))
	s.EnableHTTP2 = http2
	s.StartTLS()
	t.Cleanup(func() {
		s.CloseClientConnections()
		s.Close()
	})
	return s
}

// get makes a request whose response goes into res.
func (s *bodyServer) get(res any, opts ...option.RequestOption) {
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithBaseURL(s.URL),
		option.WithHTTPClient(s.Client()),
	)
	if err := client.Get(context.Background(), "events", nil, res, append(opts, s.opts...)...); err != nil {
		s.t.Fatal(err)
	}
}

func eachBodyServer(t *testing.T, test func(t *testing.T, s *bodyServer)) {
	for name, http2 := range map[string]bool{"HTTP/1.1": false, "HTTP/2": true} {
		t.Run(name, func(t *testing.T) {
			test(t, newBodyServer(t, http2))
		})
		t.Run(name+" with a request timeout", func(t *testing.T) {
			test(t, newBodyServer(t, http2, option.WithRequestTimeout(time.Minute)))
		})
	}
}

func TestResponseBodyIsClosedIfNothingTakesTheResponse(t *testing.T) {
	eachBodyServer(t, func(t *testing.T, s *bodyServer) {
		s.get(nil)
		select {
		case <-s.gone:
		case <-time.After(5 * time.Second):
			t.Fatal("the body was not closed")
		}
	})
}

func TestResponseBodyStaysOpenForWhatTakesTheResponse(t *testing.T) {
	for name, get := range map[string]func(s *bodyServer, res **http.Response){
		"a raw destination": func(s *bodyServer, res **http.Response) {
			s.get(res)
		},
		"WithResponseInto": func(s *bodyServer, res **http.Response) {
			s.get(nil, option.WithResponseInto(res))
		},
	} {
		t.Run(name, func(t *testing.T) {
			eachBodyServer(t, func(t *testing.T, s *bodyServer) {
				var res *http.Response
				get(s, &res)
				defer res.Body.Close()
				if _, err := io.ReadFull(res.Body, make([]byte, len(bodyEvent))); err != nil {
					t.Fatalf("the body could not be read: %v", err)
				}
			})
		})
	}
}

func TestJSONLStreamEndsWithAnErrorIfTheConnectionDrops(t *testing.T) {
	for name, test := range map[string]struct {
		lastLine     string
		missingBytes int
		lines        int
		err          error
	}{
		"dropped between lines":           {"", 1, 2, io.ErrUnexpectedEOF},
		"dropped within a line":           {"{\"", 1, 2, io.ErrUnexpectedEOF},
		"dropped before a line's newline": {"{}", 1, 2, io.ErrUnexpectedEOF},
		"whole without a last newline":    {"{}", 0, 3, nil},
	} {
		t.Run(name, func(t *testing.T) {
			body := "{}\n{}\n" + test.lastLine
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				// The server drops the connection of a response that is shorter than its Content-Length.
				w.Header().Set("Content-Length", strconv.Itoa(len(body)+test.missingBytes))
				_, _ = io.WriteString(w, body)
			}))
			defer server.Close()
			client := anthropic.NewClient(
				option.WithAPIKey("my-anthropic-api-key"),
				option.WithBaseURL(server.URL),
			)

			stream := client.Messages.Batches.ResultsStreaming(
				context.Background(),
				"message_batch_id",
				anthropic.MessageBatchResultsParams{},
			)
			lines := 0
			for stream.Next() {
				lines++
			}

			if lines != test.lines {
				t.Errorf("Expected %d lines, got %d", test.lines, lines)
			}
			if err := stream.Err(); !errors.Is(err, test.err) {
				t.Errorf("Expected the error %v, got %v", test.err, err)
			}
			if got := requests.Load(); got != 1 {
				t.Errorf("Expected 1 request, got %d", got)
			}
		})
	}
}

func TestBaseURLParseErrorLeavesOutPasswords(t *testing.T) {
	for name, test := range map[string]struct {
		baseURL string
		quoted  bool
	}{
		"password with a slash": {"http://user:fake/pass@localhost/", false},
		"no password":           {"http://localhost:fake/", true},
	} {
		t.Run(name, func(t *testing.T) {
			client := anthropic.NewClient(
				option.WithAPIKey("my-anthropic-api-key"),
				option.WithBaseURL(test.baseURL),
			)

			err := client.Get(context.Background(), "path", nil, nil)

			if err == nil || strings.Contains(err.Error(), "fake") != test.quoted {
				t.Errorf("Expected an error that quotes \"fake\": %t, got %v", test.quoted, err)
			}
		})
	}
}

func TestHeaderParamsStayOutOfTheCallersOptions(t *testing.T) {
	client := anthropic.NewClient(
		option.WithAPIKey("my-anthropic-api-key"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					return &http.Response{StatusCode: http.StatusOK}, nil
				},
			},
		}),
	)
	opts := make([]option.RequestOption, 0, 1)

	_, _ = client.Messages.New(
		context.Background(),
		anthropic.MessageNewParams{
			MaxTokens: 1024,
			Messages: []anthropic.MessageParam{{
				OfUser: &anthropic.UserMessageParam{
					Content: []anthropic.ContentBlockParamUnion{{
						OfText: &anthropic.TextBlockParam{
							Text: "x",
						},
					}},
				},
			}},
			Model:         anthropic.ModelClaudeOpus5_5,
			UserProfileID: anthropic.String("anthropic-user-profile-id"),
		},
		opts...,
	)

	if opts[:1][0] != nil {
		t.Error("the call wrote to the spare capacity of the caller's options")
	}
}

type replayableReader interface {
	io.Reader
	Len() int
}

func newRequestBodyReader(t *testing.T, kind, contents string, offset int) replayableReader {
	t.Helper()
	var body replayableReader
	switch kind {
	case "bytes.Reader":
		body = bytes.NewReader([]byte(contents))
	case "strings.Reader":
		body = strings.NewReader(contents)
	case "bytes.Buffer":
		body = bytes.NewBufferString(contents)
	default:
		t.Fatalf("unknown reader kind: %s", kind)
	}
	if _, err := io.CopyN(io.Discard, body, int64(offset)); err != nil {
		t.Fatal(err)
	}
	return body
}

func readAndCloseRequestBody(t *testing.T, body io.ReadCloser) string {
	t.Helper()
	if body == nil {
		t.Fatal("request body is nil")
	}
	contents, err := io.ReadAll(body)
	if err != nil {
		t.Fatal(err)
	}
	if err := body.Close(); err != nil {
		t.Fatal(err)
	}
	return string(contents)
}

func TestRequestBodyReaders(t *testing.T) {
	const contents = "discard:payload"
	for _, kind := range []string{"bytes.Reader", "strings.Reader", "bytes.Buffer"} {
		for _, test := range []struct {
			name     string
			contents string
			offset   int
		}{
			{"unread", contents, 0},
			{"partially_read", contents, len("discard:")},
			{"exhausted", contents, len(contents)},
			{"empty", "", 0},
		} {
			for _, input := range []string{"params", "option"} {
				t.Run(kind+"/"+test.name+"/"+input, func(t *testing.T) {
					body := newRequestBodyReader(t, kind, test.contents, test.offset)
					oracle, err := http.NewRequestWithContext(context.Background(), http.MethodPost, "https://example.com/custom",
						newRequestBodyReader(t, kind, test.contents, test.offset))
					if err != nil {
						t.Fatal(err)
					}
					want := readAndCloseRequestBody(t, oracle.Body)
					wantRemaining := len(want)
					wantContentType := "application/json"
					var params any = body
					opts := []option.RequestOption{option.WithHeader("X-Custom", "reader-value")}
					if input == "option" {
						params = nil
						wantContentType = "application/octet-stream"
						opts = append(opts, option.WithRequestBody(wantContentType, body))
					}
					attempts := 0
					client := anthropic.NewClient(
						option.WithoutEnvironmentDefaults(),
						option.WithAPIKey("fake-api-key"),
						option.WithBaseURL("https://example.com"),
						option.WithMaxRetries(0),
						option.WithHTTPClient(doerFunc(func(req *http.Request) (*http.Response, error) {
							attempts++
							if req.Method != http.MethodPost || req.URL.String() != "https://example.com/custom" {
								t.Errorf("unexpected request: %s %s", req.Method, req.URL)
							}
							if req.Header.Get("Content-Type") != wantContentType || req.Header.Get("X-Custom") != "reader-value" {
								t.Errorf("request headers were not preserved: %v", req.Header)
							}
							if req.ContentLength != oracle.ContentLength {
								t.Errorf("ContentLength = %d, want %d", req.ContentLength, oracle.ContentLength)
							}
							if kind != "bytes.Buffer" && (req.Body == http.NoBody) != (oracle.Body == http.NoBody) {
								t.Error("empty reader Body does not match net/http's NoBody semantics")
							}
							if body.Len() != wantRemaining {
								t.Errorf("preparing the request changed the original reader: Len() = %d, want %d", body.Len(), wantRemaining)
							}
							if got := readAndCloseRequestBody(t, req.Body); got != want {
								t.Errorf("Body = %q, want %q", got, want)
							}
							wantSourceRemaining := 0
							if kind == "bytes.Buffer" {
								// Keep the SDK's existing buffer-copy behavior.
								wantSourceRemaining = wantRemaining
							}
							if body.Len() != wantSourceRemaining {
								t.Errorf("original reader after sending: Len() = %d, want %d", body.Len(), wantSourceRemaining)
							}
							if req.GetBody == nil {
								t.Error("request body cannot be replayed")
								return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
							}
							first, err := req.GetBody()
							if err != nil {
								t.Fatal(err)
							}
							second, err := req.GetBody()
							if err != nil {
								t.Fatal(err)
							}
							if body.Len() != wantSourceRemaining {
								t.Errorf("GetBody rewound the original reader: Len() = %d, want %d", body.Len(), wantSourceRemaining)
							}
							prefix := make([]byte, min(1, len(want)))
							if _, err := io.ReadFull(first, prefix); err != nil {
								t.Fatal(err)
							}
							if string(prefix) != want[:len(prefix)] {
								t.Errorf("first GetBody prefix = %q, want %q", prefix, want[:len(prefix)])
							}
							if got := readAndCloseRequestBody(t, second); got != want {
								t.Errorf("second GetBody = %q, want %q", got, want)
							}
							if got := readAndCloseRequestBody(t, first); got != want[len(prefix):] {
								t.Errorf("first GetBody remainder = %q, want %q", got, want[len(prefix):])
							}
							if body.Len() != wantSourceRemaining {
								t.Errorf("reading GetBody changed the original reader: Len() = %d, want %d", body.Len(), wantSourceRemaining)
							}
							return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
						})),
					)
					if err := client.Post(context.Background(), "/custom", params, nil, opts...); err != nil {
						t.Fatal(err)
					}
					if attempts != 1 {
						t.Errorf("attempts = %d, want 1", attempts)
					}
				})
			}
		}
	}
}

func TestRequestBodyReadersRetry(t *testing.T) {
	const contents = "discard:payload"
	for _, kind := range []string{"bytes.Reader", "strings.Reader", "bytes.Buffer"} {
		for _, test := range []struct {
			name     string
			contents string
			offset   int
		}{
			{"unread", contents, 0},
			{"partially_read", contents, len("discard:")},
			{"exhausted", contents, len(contents)},
			{"empty", "", 0},
		} {
			for _, input := range []string{"params", "option"} {
				t.Run(kind+"/"+test.name+"/"+input, func(t *testing.T) {
					body := newRequestBodyReader(t, kind, test.contents, test.offset)
					want := test.contents[test.offset:]
					var params any = body
					var opts []option.RequestOption
					if input == "option" {
						params = nil
						opts = append(opts, option.WithRequestBody("application/octet-stream", body))
					}
					attempts := 0
					client := anthropic.NewClient(
						option.WithoutEnvironmentDefaults(),
						option.WithAPIKey("fake-api-key"),
						option.WithBaseURL("https://example.com"),
						option.WithMaxRetries(2),
						option.WithHTTPClient(doerFunc(func(req *http.Request) (*http.Response, error) {
							if got := req.Header.Get("X-Stainless-Retry-Count"); got != strconv.Itoa(attempts) {
								t.Errorf("retry count = %q, want %d", got, attempts)
							}
							attempts++
							if req.ContentLength != int64(len(want)) {
								t.Errorf("attempt %d ContentLength = %d, want %d", attempts, req.ContentLength, len(want))
							}
							if got := readAndCloseRequestBody(t, req.Body); got != want {
								t.Errorf("attempt %d Body = %q, want %q", attempts, got, want)
							}
							status := http.StatusTooManyRequests
							if attempts == 3 {
								status = http.StatusOK
							}
							return &http.Response{
								StatusCode: status,
								Header:     http.Header{"Retry-After": []string{"0"}},
								Body:       http.NoBody,
							}, nil
						})),
					)
					if err := client.Post(context.Background(), "/custom", params, nil, opts...); err != nil {
						t.Errorf("Post failed: %v", err)
					}
					if attempts != 3 {
						t.Errorf("attempts = %d, want 3", attempts)
					}
					wantRemaining := 0
					if kind == "bytes.Buffer" {
						wantRemaining = len(want)
					}
					if body.Len() != wantRemaining {
						t.Errorf("original reader after retries: Len() = %d, want %d", body.Len(), wantRemaining)
					}
				})
			}
		}
	}
}

func TestUnreplayableRequestBodyIsNotRetried(t *testing.T) {
	for _, input := range []string{"params", "option"} {
		t.Run(input, func(t *testing.T) {
			body := struct{ io.Reader }{strings.NewReader("payload")}
			var params any = body
			var opts []option.RequestOption
			if input == "option" {
				params = nil
				opts = append(opts, option.WithRequestBody("application/octet-stream", body))
			}
			attempts := 0
			client := anthropic.NewClient(
				option.WithoutEnvironmentDefaults(),
				option.WithAPIKey("fake-api-key"),
				option.WithBaseURL("https://example.com"),
				option.WithMaxRetries(2),
				option.WithHTTPClient(doerFunc(func(req *http.Request) (*http.Response, error) {
					attempts++
					if req.GetBody != nil {
						t.Error("unknown reader was made replayable")
					}
					if got := readAndCloseRequestBody(t, req.Body); got != "payload" {
						t.Errorf("Body = %q, want payload", got)
					}
					return &http.Response{StatusCode: http.StatusTooManyRequests, Body: http.NoBody}, nil
				})),
			)
			if err := client.Post(context.Background(), "/custom", params, nil, opts...); err == nil {
				t.Error("expected the unretried 429 error")
			}
			if attempts != 1 {
				t.Errorf("attempts = %d, want 1", attempts)
			}
		})
	}
}
