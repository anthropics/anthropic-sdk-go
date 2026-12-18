package vertex

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/option"
	"google.golang.org/api/transport"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	sdkoption "github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// cloudPlatformScope is the OAuth2 scope used when the caller provides none.
// External-account (workload identity federation) credentials fail to mint
// tokens without an explicit scope.
const cloudPlatformScope = "https://www.googleapis.com/auth/cloud-platform"

// WithGoogleAuth returns a request option which loads the [Application Default Credentials] for Google Vertex AI and registers
// middleware that intercepts requests to the Messages API.
//
// Using [NewClient] instead can make your binary smaller.
//
// When no scopes are given, the https://www.googleapis.com/auth/cloud-platform
// scope is used.
//
// If you already have a [*google.Credentials], it is recommended that you instead call [WithCredentials] directly.
//
// Register any [sdkoption.WithMiddleware] before this option so your
// middleware observes Anthropic-shaped requests; see [WithCredentials].
//
// Like [WithCredentials], the returned option includes
// [sdkoption.WithoutEnvironmentDefaults], so first-party credential sources
// never apply to a client constructed with it.
//
// [Application Default Credentials]: https://cloud.google.com/docs/authentication/application-default-credentials
func WithGoogleAuth(ctx context.Context, region string, projectID string, scopes ...string) sdkoption.RequestOption {
	if requestconfig.IsEmptySegment(region) {
		panic("region must be provided")
	}
	if len(scopes) == 0 {
		scopes = []string{cloudPlatformScope}
	}
	creds, err := google.FindDefaultCredentials(ctx, scopes...)
	if err != nil {
		panic(fmt.Errorf("failed to find default credentials: %v", err))
	}
	return WithCredentials(ctx, region, projectID, creds)
}

// WithCredentials returns a request option which uses the provided credentials for Google Vertex AI and registers middleware that
// intercepts requests to the Messages API.
//
// External-account (workload identity federation) credentials must be
// constructed with a scope — typically
// https://www.googleapis.com/auth/cloud-platform — or token minting fails.
//
// The Vertex adaptation (URL and body rewriting, OAuth authorization) should
// run closest to the wire. Middleware runs in registration order, so register
// [sdkoption.WithMiddleware] before this option:
//
//	client := anthropic.NewClient(
//		option.WithMiddleware(loggingMiddleware),
//		vertex.WithCredentials(ctx, region, projectID, creds),
//	)
//
// Ordered this way, your middleware observes Anthropic-shaped requests
// (POST /v1/messages with the model in the body) — identical to the
// first-party API.
//
// A custom [sdkoption.WithHTTPClient] is honored when it is passed before this
// option: its transport is wrapped with OAuth authorization and its other
// settings (Timeout, CheckRedirect, Jar) are preserved. Passed after this
// option, it replaces the Vertex-configured client entirely.
//
// Vertex AI does not serve the User Profiles API, so its methods return an error
// instead of sending a request. A user profile ID on a Messages request is sent
// as usual. Vertex AI does not serve the Admin API either, so its methods also
// return an error. A request made with client.Get, client.Post and the like is
// always sent.
//
// The returned option is an [sdkoption.Join] of
// [sdkoption.WithoutEnvironmentDefaults] and the Vertex configuration, so a
// client constructed with it skips the SDK's first-party credential autoload
// entirely: environment credentials and profiles from the shared config
// store (ANTHROPIC_API_KEY, ANTHROPIC_PROFILE, ANTHROPIC_CONFIG_DIR) never
// apply to Vertex requests. Nor does a credential option listed before this
// one, or that of a first-party client whose method this option is passed to.
func WithCredentials(ctx context.Context, region string, projectID string, creds *google.Credentials) sdkoption.RequestOption {
	platform, err := withPlatform(ctx, region, projectID, creds)
	if err != nil {
		panic(err)
	}
	return sdkoption.Join(platform, sdkoption.WithBaseURL(regionBaseURL(region)))
}

func regionBaseURL(region string) string {
	switch region {
	case "global":
		return "https://aiplatform.googleapis.com/"
	case "us", "eu":
		return fmt.Sprintf("https://aiplatform.%s.rep.googleapis.com/", region)
	default:
		return fmt.Sprintf("https://%s-aiplatform.googleapis.com/", region)
	}
}

func withPlatform(ctx context.Context, region string, projectID string, creds *google.Credentials) (sdkoption.RequestOption, error) {
	defaultClient, _, err := transport.NewHTTPClient(ctx, option.WithTokenSource(creds.TokenSource))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP client: %v", err)
	}
	middleware := vertexMiddleware(region, projectID)

	return sdkoption.Join(sdkoption.WithoutEnvironmentDefaults(), requestconfig.DropCredentials(), requestconfig.WithoutMessageThreads(), requestconfig.RequestOptionFunc(func(rc *requestconfig.RequestConfig) error {
		rc.OpenTelemetry.ProviderName, rc.OpenTelemetry.Platform = "gcp.vertex_ai", "vertex"
		client := defaultClient
		if rc.HTTPClient != nil && rc.HTTPClient != http.DefaultClient {
			client = authorizeClient(rc.HTTPClient, creds)
		}
		return rc.Apply(
			sdkoption.WithMiddleware(func(r *http.Request, next sdkoption.MiddlewareNext) (*http.Response, error) {
				if err := refusal(rc.OpenTelemetry.SpanRoute); err != nil {
					return nil, err
				}
				return middleware(r, next)
			}),
			sdkoption.WithHTTPClient(client),
		)
	})), nil
}

// authorizeClient returns a shallow copy of client whose transport attaches
// OAuth authorization from creds; the caller's client is not mutated. Only
// authorization is layered on — a user-supplied transport is otherwise used
// as-is.
func authorizeClient(client *http.Client, creds *google.Credentials) *http.Client {
	base := client.Transport
	if base == nil {
		base = http.DefaultTransport
	}
	if authed, ok := base.(*oauth2.Transport); ok && authed.Source == creds.TokenSource {
		// Already wrapped by an earlier apply of this option.
		return client
	}
	wrapped := *client
	wrapped.Transport = &oauth2.Transport{Base: base, Source: creds.TokenSource}
	return &wrapped
}

// refusal is the error of an SDK method whose API Vertex AI does not serve.
// Only the request of an SDK method has a route.
func refusal(route string) error {
	if strings.HasPrefix(route, "/v1/user_profiles") {
		return errors.New("vertex: Vertex AI does not serve the User Profiles API; manage user profiles with a first-party client")
	}
	if strings.HasPrefix(route, "/v1/organizations/") {
		return errors.New("vertex: Vertex AI does not serve the Admin API; manage your organization with a first-party client")
	}
	return nil
}

func vertexMiddleware(region, projectID string) sdkoption.Middleware {
	// Go keeps RawPath only while it decodes to Path.
	publisherPath := fmt.Sprintf("/v1/projects/%s/locations/%s/publishers/anthropic", projectID, region)
	publisherRawPath := fmt.Sprintf("/v1/projects/%s/locations/%s/publishers/anthropic", requestconfig.EscapePathSegment(projectID), requestconfig.EscapePathSegment(region))
	modelsPath, modelsRawPath := publisherPath+"/models/", publisherRawPath+"/models/"
	var pathErr error
	if projectID == "" {
		pathErr = errors.New("no projectId was given and it could not be resolved from credentials")
	} else if region == "" {
		pathErr = errors.New("vertex: missing required region parameter")
	} else if err := requestconfig.ValidateRequestPath(modelsRawPath); err != nil {
		pathErr = fmt.Errorf("vertex: %v", err)
	}

	return func(r *http.Request, next sdkoption.MiddlewareNext) (*http.Response, error) {
		// Vertex takes the API version from the body.
		version := r.Header.Get("anthropic-version")
		r.Header.Del("anthropic-version")

		if r.Body != nil {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				return nil, err
			}
			r.Body.Close()

			// Raw (non-JSON) bodies must reach the wire byte-for-byte; only a
			// JSON body carries fields to inject or strip.
			isJSON := gjson.ValidBytes(body)

			if isJSON && version != "" && !gjson.GetBytes(body, "anthropic_version").Exists() {
				body, _ = sjson.SetBytes(body, "anthropic_version", version)
			}

			if isJSON && r.URL.Path == "/v1/messages" && r.Method == http.MethodPost {
				if pathErr != nil {
					return nil, pathErr
				}

				model := gjson.GetBytes(body, "model").String()
				stream := gjson.GetBytes(body, "stream").Bool()

				body, _ = sjson.DeleteBytes(body, "model")

				specifier := "rawPredict"
				if stream {
					specifier = "streamRawPredict"
				}

				if model == "" {
					return nil, errors.New("vertex: missing required model parameter")
				}
				// The specifier keeps a model of ".." from being a dot segment, but not "..;x".
				// The model's ";" is escaped: a server that drops ";" and the rest of a segment would drop the specifier.
				rawPath := modelsRawPath + url.PathEscape(model) + ":" + specifier
				if err := requestconfig.ValidateRequestPath(rawPath); err != nil {
					return nil, fmt.Errorf("vertex: %v", err)
				}

				r.URL.Path = modelsPath + model + ":" + specifier
				r.URL.RawPath = rawPath
			}

			if isJSON && r.URL.Path == "/v1/messages/count_tokens" && r.Method == http.MethodPost {
				if pathErr != nil {
					return nil, pathErr
				}

				r.URL.Path = modelsPath + "count-tokens:rawPredict"
				r.URL.RawPath = modelsRawPath + "count-tokens:rawPredict"
			}

			reader := bytes.NewReader(body)
			r.Body = io.NopCloser(reader)
			r.GetBody = func() (io.ReadCloser, error) {
				_, err := reader.Seek(0, 0)
				return io.NopCloser(reader), err
			}
			r.ContentLength = int64(len(body))
		}

		return next(r)
	}
}
