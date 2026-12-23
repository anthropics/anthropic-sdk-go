package bedrock

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream"
	"github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream/eventstreamapi"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/smithy-go/auth/bearer"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/awsauth"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

var DefaultEndpoints = map[string]bool{
	"/v1/messages": true,
}

const countTokensEndpoint = "/v1/messages/count_tokens"

func NewStaticBearerTokenProvider(token string) *bearer.StaticTokenProvider {
	return &bearer.StaticTokenProvider{
		Token: bearer.Token{
			Value:     token,
			CanExpire: false,
		},
	}
}

type eventstreamChunk struct {
	Bytes string `json:"bytes"`
	P     string `json:"p"`
}

// sseTranslatingBody converts an AWS binary EventStream response body into SSE
// wire format (text/event-stream), so that middleware outside the Bedrock
// adaptation and stream consumers observe the same response shape on Bedrock
// as on the first-party API.
type sseTranslatingBody struct {
	eventstream.Decoder

	rc  io.ReadCloser
	buf bytes.Buffer
	err error
}

func (b *sseTranslatingBody) Read(p []byte) (int, error) {
	// Buffered SSE bytes must drain before a translation error surfaces, so
	// events decoded ahead of a malformed frame still reach the consumer.
	for b.buf.Len() == 0 {
		if b.err != nil {
			return 0, b.err
		}

		msg, err := b.Decoder.Decode(b.rc, nil)
		if err != nil {
			b.err = err
			continue
		}
		b.translate(msg)
	}
	return b.buf.Read(p)
}

func (b *sseTranslatingBody) Close() error {
	return b.rc.Close()
}

func (b *sseTranslatingBody) translate(msg eventstream.Message) {
	messageType := msg.Headers.Get(eventstreamapi.MessageTypeHeader)
	if messageType == nil {
		b.err = fmt.Errorf("%s event header not present", eventstreamapi.MessageTypeHeader)
		return
	}

	switch messageType.String() {
	case eventstreamapi.EventMessageType:
		eventType := msg.Headers.Get(eventstreamapi.EventTypeHeader)
		if eventType == nil {
			b.err = fmt.Errorf("%s event header not present", eventstreamapi.EventTypeHeader)
			return
		}

		if eventType.String() == "chunk" {
			chunk := eventstreamChunk{}
			err := json.Unmarshal(msg.Payload, &chunk)
			if err != nil {
				b.err = err
				return
			}
			decoded, err := base64.StdEncoding.DecodeString(chunk.Bytes)
			if err != nil {
				b.err = err
				return
			}
			b.emit(gjson.GetBytes(decoded, "type").String(), decoded)
		}

	case eventstreamapi.ExceptionMessageType:
		// See https://github.com/aws/aws-sdk-go-v2/blob/885de40869f9bcee29ad11d60967aa0f1b571d46/service/iotsitewise/deserializers.go#L15511C1-L15567C2
		exceptionType := msg.Headers.Get(eventstreamapi.ExceptionTypeHeader)
		if exceptionType == nil {
			b.err = fmt.Errorf("%s event header not present", eventstreamapi.ExceptionTypeHeader)
			return
		}

		// See https://github.com/aws/aws-sdk-go-v2/blob/885de40869f9bcee29ad11d60967aa0f1b571d46/aws/protocol/restjson/decoder_util.go#L15-L48k
		var errInfo struct {
			Code    string
			Type    string `json:"__type"`
			Message string
		}
		err := json.Unmarshal(msg.Payload, &errInfo)
		if err != nil && err != io.EOF {
			b.err = fmt.Errorf("received exception %s: parsing exception payload failed: %w", exceptionType.String(), err)
			return
		}

		errorCode := "UnknownError"
		errorMessage := errorCode
		if ev := exceptionType.String(); len(ev) > 0 {
			errorCode = ev
		} else if len(errInfo.Code) > 0 {
			errorCode = errInfo.Code
		} else if len(errInfo.Type) > 0 {
			errorCode = errInfo.Type
		}

		if len(errInfo.Message) > 0 {
			errorMessage = errInfo.Message
		}
		b.emitError(errorCode, errorMessage)

	case eventstreamapi.ErrorMessageType:
		errorCode := "UnknownError"
		errorMessage := errorCode
		if header := msg.Headers.Get(eventstreamapi.ErrorCodeHeader); header != nil {
			errorCode = header.String()
		}
		if header := msg.Headers.Get(eventstreamapi.ErrorMessageHeader); header != nil {
			errorMessage = header.String()
		}
		b.emitError(errorCode, errorMessage)
	}
}

// emitError emits an SSE error event shaped like the first-party API's, so
// stream consumers surface Bedrock stream errors as API errors.
func (b *sseTranslatingBody) emitError(errorType, message string) {
	data, _ := sjson.SetBytes([]byte(`{"type":"error","error":{}}`), "error.type", errorType)
	data, _ = sjson.SetBytes(data, "error.message", message)
	b.emit("error", data)
}

func (b *sseTranslatingBody) emit(eventType string, data []byte) {
	b.buf.WriteString("event: ")
	b.buf.WriteString(eventType)
	b.buf.WriteByte('\n')
	// The SSE format carries one "data:" line per payload line; consumers
	// rejoin multi-line data with '\n'. API event JSON contains no raw
	// newlines, but split defensively to keep the framing valid either way.
	for _, line := range bytes.Split(data, []byte("\n")) {
		b.buf.WriteString("data: ")
		b.buf.Write(line)
		b.buf.WriteByte('\n')
	}
	b.buf.WriteByte('\n')
}

// WithLoadDefaultConfig returns a request option which loads the default config for Amazon and registers
// middleware that intercepts request to the Messages API so that this SDK can be used with Amazon Bedrock.
//
// If you already have an [aws.Config], it is recommended that you instead call [WithConfig] directly.
//
// Register any [option.WithMiddleware] before this option so your middleware
// observes Anthropic-shaped requests and responses; see [WithConfig].
//
// Like [WithConfig], the returned option includes
// [option.WithoutEnvironmentDefaults], so first-party credential sources
// never apply to a client constructed with it. It also reads the base URL from
// the ANTHROPIC_BEDROCK_BASE_URL environment variable, if that is set.
func WithLoadDefaultConfig(ctx context.Context, optFns ...func(*config.LoadOptions) error) option.RequestOption {
	cfg, err := config.LoadDefaultConfig(ctx, optFns...)
	if err != nil {
		panic(err)
	}
	return WithConfig(cfg)
}

// withPlatform names Amazon Bedrock as the gen_ai.provider.name of the
// OpenTelemetry spans, and this package in their instrumentation scope.
var withPlatform = requestconfig.RequestOptionFunc(func(rc *requestconfig.RequestConfig) error {
	rc.OpenTelemetry.ProviderName, rc.OpenTelemetry.Platform = "aws.bedrock", "bedrock"
	return nil
})

// WithConfig returns a request option that uses the provided config and registers middleware to
// intercept requests to the Messages API, enabling this SDK to work with Amazon Bedrock.
//
// Authentication is resolved once, in this order:
//  1. If the AWS_BEARER_TOKEN_BEDROCK environment variable is set, its value is sent as a bearer token.
//  2. If cfg.AuthSchemePreference lists "httpBearerAuth" first, cfg.BearerAuthTokenProvider is used.
//  3. If cfg.Credentials is set, requests are signed with AWS SigV4.
//  4. Otherwise cfg.BearerAuthTokenProvider is used, and one of the two must be set.
//
// [config.LoadDefaultConfig] sets cfg.BearerAuthTokenProvider from the SSO token cache for SSO
// profiles; step 3 keeps that token from being sent to Bedrock.
//
// The Bedrock adaptation (URL and body rewriting, request signing, and
// normalization of responses) should run closest to the wire.
// Middleware runs in registration order, so register [option.WithMiddleware]
// before this option:
//
//	client := anthropic.NewClient(
//		option.WithMiddleware(loggingMiddleware),
//		bedrock.WithConfig(cfg),
//	)
//
// Ordered this way, your middleware observes Anthropic-shaped requests
// (POST /v1/messages with model and stream in the body, no AWS signature)
// and SSE-formatted streaming responses — identical to the first-party API.
// Note that mutating the request after the Bedrock middleware has signed it
// invalidates the SigV4 signature, so body- or header-mutating middleware
// must be registered before this option.
//
// Messages.CountTokens and Beta.Messages.CountTokens call Bedrock's CountTokens
// operation, for which AWS asks for the bedrock:CountTokens and
// bedrock:InvokeModel IAM permissions. Bedrock counts only some models, by
// foundation model ID, and answers 400 for the rest, including "us." inference
// profile IDs; AWS counts those on the endpoint that [NewMantleClient] uses.
// Bedrock requires max_tokens, which these methods do not take, so the request
// carries 1024, or one more than the thinking budget if that is larger, unless
// it sets its own with [option.WithJSONSet].
//
// Amazon Bedrock does not serve the User Profiles API, so its methods return an
// error instead of sending a request. A user profile ID on a Messages
// request is sent in the request body. A token counting request leaves it out.
// Amazon Bedrock does not serve the Admin API either, so its methods also return
// an error. A request made with client.Get, client.Post and the like is always
// sent.
//
// The option also serves the resources under client.Beta.Bedrock:
//
//	client := anthropic.NewClient(bedrock.WithConfig(cfg))
//	agent, err := client.Beta.Bedrock.Agents.New(ctx, params)
//
// Their requests go under https://bedrock.{region}.amazonaws.com/anthropic as the
// SDK builds them, and every other request goes to
// https://bedrock-runtime.{region}.amazonaws.com.
//
// If the ANTHROPIC_BEDROCK_BASE_URL environment variable is set, its value
// replaces both URLs. An [option.WithBaseURL] that follows this option takes
// precedence over the variable. Either one gets every request and is used as
// given, so it needs the /anthropic path itself if its server expects one.
//
// If cfg.HTTPClient is set, it is used for Bedrock requests, including its
// proxy and transport settings. An [option.WithHTTPClient] that follows
// this option takes precedence. If cfg.HTTPClient is nil, the existing SDK
// HTTP client is unchanged.
//
// The returned option is an [option.Join] of [option.WithoutEnvironmentDefaults]
// and the Bedrock configuration, so a client constructed with it skips the
// SDK's first-party credential autoload entirely: environment credentials
// and profiles from the shared config store (ANTHROPIC_API_KEY,
// ANTHROPIC_PROFILE, ANTHROPIC_CONFIG_DIR) never apply to Bedrock requests.
// Nor does a credential option listed before this one, or that of a first-party
// client whose method this option is passed to.
func WithConfig(cfg aws.Config) option.RequestOption {
	var credentialErr error

	cfg = resolveAuth(cfg)
	if cfg.BearerAuthTokenProvider == nil && cfg.Credentials == nil {
		credentialErr = fmt.Errorf("expected AWS credentials to be set")
	}

	middleware := bedrockMiddleware(cfg)
	envBaseURL := os.Getenv("ANTHROPIC_BEDROCK_BASE_URL")

	return option.Join(option.WithoutEnvironmentDefaults(), requestconfig.DropCredentials(), withPlatform, requestconfig.WithoutMessageThreads(), requestconfig.RequestOptionFunc(func(rc *requestconfig.RequestConfig) error {
		if credentialErr != nil {
			return credentialErr
		}
		if cfg.HTTPClient != nil {
			if err := rc.Apply(option.WithHTTPClient(cfg.HTTPClient)); err != nil {
				return err
			}
		}
		if err := rc.Apply(option.WithBaseURL(cmp.Or(envBaseURL, fmt.Sprintf("https://bedrock-runtime.%s.amazonaws.com", cfg.Region)))); err != nil {
			return err
		}
		applied := rc.BaseURL
		return rc.Apply(option.WithMiddleware(func(r *http.Request, next option.MiddlewareNext) (*http.Response, error) {
			if err := refusal(rc.OpenTelemetry.SpanRoute); err != nil {
				return nil, err
			}
			// Options that follow this one can still replace the base URL.
			derived := envBaseURL == "" && rc.BaseURL == applied
			if requestconfig.Qualifiers(r)["bedrock"] == "true" && derived {
				controlPlaneURL, err := url.Parse(fmt.Sprintf("https://bedrock.%s.amazonaws.com/anthropic%s", cfg.Region, r.URL.RequestURI()))
				if err != nil {
					return nil, err
				}
				r = r.Clone(r.Context())
				r.URL = controlPlaneURL
			}
			return middleware(r, next)
		}))
	}))
}

// resolveAuth returns cfg with BearerAuthTokenProvider set only when requests
// should carry a bearer token; a nil provider means SigV4 with cfg.Credentials.
func resolveAuth(cfg aws.Config) aws.Config {
	prefersBearer := len(cfg.AuthSchemePreference) > 0 && cfg.AuthSchemePreference[0] == "httpBearerAuth"

	token := os.Getenv("AWS_BEARER_TOKEN_BEDROCK")

	switch {
	case token != "":
		cfg.BearerAuthTokenProvider = NewStaticBearerTokenProvider(token)
	case prefersBearer && cfg.BearerAuthTokenProvider != nil:
	case cfg.Credentials != nil:
		cfg.BearerAuthTokenProvider = nil
	}
	return cfg
}

// refusal is the error of an SDK method whose API Amazon Bedrock does not serve.
// Only the request of an SDK method has a route.
func refusal(route string) error {
	if strings.HasPrefix(route, "/v1/user_profiles") {
		return errors.New("bedrock: Amazon Bedrock does not serve the User Profiles API; manage user profiles with a first-party client")
	}
	if strings.HasPrefix(route, "/v1/organizations/") {
		return errors.New("bedrock: Amazon Bedrock does not serve the Admin API; manage your organization with a first-party client")
	}
	return nil
}

func bedrockMiddleware(cfg aws.Config) option.Middleware {
	return func(r *http.Request, next option.MiddlewareNext) (res *http.Response, err error) {
		// The runtime takes the API version and the betas from the body.
		runtime := requestconfig.Qualifiers(r)["bedrock"] != "true"

		var version string
		if runtime {
			version = r.Header.Get("anthropic-version")
			r.Header.Del("anthropic-version")
		}

		var body []byte
		var countsTokens bool
		if r.Body != nil {
			body, err = io.ReadAll(r.Body)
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

			// pull the betas off of the header (if set) and put them in the body
			if betaHeader := r.Header.Values("anthropic-beta"); runtime && isJSON && len(betaHeader) > 0 {
				r.Header.Del("anthropic-beta")
				var betas []string
				for _, value := range betaHeader {
					for _, beta := range strings.Split(value, ",") {
						if beta = strings.TrimSpace(beta); beta != "" {
							betas = append(betas, beta)
						}
					}
				}
				if len(betas) > 0 {
					body, err = sjson.SetBytes(body, "anthropic_beta", betas)
					if err != nil {
						return nil, err
					}
				}
			}

			if endpoint, ok := matchEndpoint(r.URL.EscapedPath()); ok && isJSON && r.Method == http.MethodPost {
				countsTokens = endpoint == countTokensEndpoint

				model := gjson.GetBytes(body, "model").String()
				stream := gjson.GetBytes(body, "stream").Bool()

				body, _ = sjson.DeleteBytes(body, "model")
				body, _ = sjson.DeleteBytes(body, "stream")

				if profileID := r.Header.Get("anthropic-user-profile-id"); profileID != "" {
					// CountTokens refuses the field.
					if !countsTokens && !gjson.GetBytes(body, "user_profile_id").Exists() {
						body, err = sjson.SetBytes(body, "user_profile_id", profileID)
						if err != nil {
							return nil, err
						}
					}
					r.Header.Del("anthropic-user-profile-id")
				}

				var method string
				if countsTokens {
					method = "count-tokens"
					body = countTokensBody(body)
				} else if stream {
					method = "invoke-with-response-stream"
				} else {
					method = "invoke"
				}

				// An empty segment changes which URL is requested, as a dot segment does.
				if model == "" {
					return nil, errors.New("bedrock: missing required model parameter")
				}
				rawPath := fmt.Sprintf("/model/%s/%s", requestconfig.EscapePathSegment(model), method)
				if err := requestconfig.ValidateRequestPath(rawPath); err != nil {
					return nil, fmt.Errorf("bedrock: %v", err)
				}

				rawPath = strings.TrimSuffix(r.URL.EscapedPath(), endpoint) + rawPath
				r.URL.Path, err = url.PathUnescape(rawPath)
				if err != nil {
					return nil, err
				}
				// Go ignores a RawPath that does not decode to Path.
				r.URL.RawPath = rawPath
			}

			reader := bytes.NewReader(body)
			r.Body = io.NopCloser(reader)
			r.GetBody = func() (io.ReadCloser, error) {
				_, err := reader.Seek(0, 0)
				return io.NopCloser(reader), err
			}
			r.ContentLength = int64(len(body))
		}

		// WithConfig resolves the auth mode: a provider here means bearer.
		if cfg.BearerAuthTokenProvider != nil {
			token, err := cfg.BearerAuthTokenProvider.RetrieveBearerToken(r.Context())
			if err != nil {
				return nil, err
			}
			r.Header.Set("Authorization", "Bearer "+token.Value)
		} else {
			ctx := r.Context()
			credentials, err := cfg.Credentials.Retrieve(ctx)
			if err != nil {
				return nil, err
			}

			hash := sha256.Sum256(body)
			err = awsauth.SignHTTP(ctx, credentials, r, hex.EncodeToString(hash[:]), "bedrock", cfg.Region, time.Now())
			if err != nil {
				return nil, err
			}
		}

		res, err = next(r)
		if err != nil || res == nil {
			return res, err
		}

		// Normalize streaming responses to the SSE format the first-party API
		// uses, so layers above this middleware never see AWS EventStream.
		// Error responses stay untranslated: the SDK's error path reads the
		// raw body to build an error carrying the status and request ID.
		if mediaType, _, _ := mime.ParseMediaType(res.Header.Get("Content-Type")); res.StatusCode < 400 && mediaType == "application/vnd.amazon.eventstream" {
			res.Body = &sseTranslatingBody{rc: res.Body}
			res.Header.Set("Content-Type", "text/event-stream")
			res.Header.Del("Content-Length")
			res.ContentLength = -1
		}

		if countsTokens && res.StatusCode < 400 {
			if err := adaptCountTokensResponse(res); err != nil {
				return nil, err
			}
		}

		return res, nil
	}
}

// countTokensBody wraps an InvokeModel body for CountTokens.
func countTokensBody(body []byte) []byte {
	// CountTokens params have no max_tokens, but Bedrock answers 400 when the body
	// has none, or one that does not exceed the thinking budget.
	if gjson.GetBytes(body, "max_tokens").Type == gjson.Null {
		body, _ = sjson.SetBytes(body, "max_tokens", max(1024, gjson.GetBytes(body, "thinking.budget_tokens").Int()+1))
	}
	body, _ = sjson.SetBytes(nil, "input.invokeModel.body", base64.StdEncoding.EncodeToString(body))
	return body
}

// adaptCountTokensResponse renames the result's inputTokens to input_tokens.
func adaptCountTokensResponse(res *http.Response) error {
	count, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil {
		return err
	}

	if inputTokens := gjson.GetBytes(count, "inputTokens"); inputTokens.Exists() {
		count, _ = sjson.SetRawBytes(count, "input_tokens", []byte(inputTokens.Raw))
		count, _ = sjson.DeleteBytes(count, "inputTokens")
	}

	res.Body = io.NopCloser(bytes.NewReader(count))
	res.Header.Set("Content-Length", strconv.Itoa(len(count)))
	res.ContentLength = int64(len(count))
	return nil
}

func matchEndpoint(escapedPath string) (string, bool) {
	if strings.HasSuffix(escapedPath, countTokensEndpoint) {
		return countTokensEndpoint, true
	}
	for endpoint, enabled := range DefaultEndpoints {
		if enabled && strings.HasSuffix(escapedPath, endpoint) {
			return endpoint, true
		}
	}
	return "", false
}
