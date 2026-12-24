package bedrock

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/awsauth"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

const mantleServiceName = "bedrock-mantle"

// MantleClientConfig holds the configuration for creating an Anthropic Bedrock Mantle client.
type MantleClientConfig struct {
	// APIKey is the API key, sent as an Authorization: Bearer header.
	// Takes precedence over AWS credentials. When no AWS auth args are set, falls back
	// to the AWS_BEARER_TOKEN_BEDROCK environment variable (then ANTHROPIC_AWS_API_KEY)
	// before trying SigV4.
	APIKey string

	// AWSAccessKey is the AWS access key ID for SigV4 authentication.
	// Must be paired with AWSSecretAccessKey. When unset, credentials are resolved
	// via the default AWS credential chain (env vars, shared credentials file, IAM roles, etc.).
	AWSAccessKey string

	// AWSSecretAccessKey is the AWS secret access key for SigV4 authentication.
	// When unset, credentials are resolved via the default AWS credential chain
	// (env vars, shared credentials file, IAM roles, etc.).
	AWSSecretAccessKey string

	// AWSSessionToken is the optional AWS session token for temporary credentials.
	// When unset, resolved via the default AWS credential chain if applicable.
	AWSSessionToken string

	// AWSProfile is the AWS named profile for credential resolution via the provider chain.
	AWSProfile string

	// AWSRegion is the AWS region for the base URL and SigV4 signing.
	// Resolved by precedence: MantleClientConfig.AWSRegion > AWS_REGION env var.
	AWSRegion string

	// BaseURL overrides the default base URL.
	// Resolved by precedence: MantleClientConfig.BaseURL > ANTHROPIC_BEDROCK_MANTLE_BASE_URL env >
	// https://bedrock-mantle.{region}.api.aws/anthropic
	BaseURL string

	// SkipAuth skips Mantle-specific authentication (API key and SigV4).
	// This is useful when a gateway or proxy handles authentication on your behalf.
	SkipAuth bool
}

// MantleClient provides access to the Anthropic Bedrock Mantle API.
// Only the Messages API (/v1/messages) and its subpaths are supported.
type MantleClient struct {
	Options  []option.RequestOption
	Messages anthropic.MessageService
	Beta     MantleBetaService
}

// MantleBetaService exposes only the beta resources supported by Bedrock Mantle.
type MantleBetaService struct {
	Options  []option.RequestOption
	Messages anthropic.BetaMessageService
}

// NewMantleClient creates a new Bedrock Mantle client with the given configuration.
// Only the Messages API (/v1/messages) and its subpaths are supported on Bedrock Mantle.
//
// Any additional [option.RequestOption] values are applied after the client's
// internal options (base URL, auth, etc.), so they can be used to set custom
// headers, timeouts, middleware, and other request-level settings. When SigV4
// authentication is in use, the signing middleware runs after any middleware
// registered through these options, so the signature covers their request
// mutations. Note that per-request middleware passed at a method call site
// still runs after signing and must not mutate the request.
//
// Auth is resolved by precedence:
//  1. APIKey arg (Authorization: Bearer header)
//  2. AWSAccessKey + AWSSecretAccessKey args (SigV4)
//  3. AWSProfile arg (SigV4 via provider chain)
//  4. AWS_BEARER_TOKEN_BEDROCK env var, then ANTHROPIC_AWS_API_KEY (Authorization: Bearer header)
//  5. Default AWS credential chain (SigV4)
//
// The client's Options can be passed to anthropic.NewClient or to a method of a
// first-party client. A credential option before them is then not applied, and
// neither is that client's. See anthropic.NewClient.
func NewMantleClient(ctx context.Context, cfg MantleClientConfig, opts ...option.RequestOption) (*MantleClient, error) {
	opts = slices.Concat(opts, []option.RequestOption{option.WithMiddleware(mantleUserProfileMiddleware)})

	// We intentionally do not call anthropic.DefaultClientOptions() here.
	// The Mantle client resolves its own base URL, auth, and workspace ID — the
	// base SDK defaults (ANTHROPIC_API_KEY, ANTHROPIC_BASE_URL) do not apply.
	opts, err := awsauth.CreateClientOptions(ctx, mantleToInternalConfig(cfg), mantleResolveParams(), opts...)
	if err != nil {
		return nil, err
	}
	// Mantle is an endpoint of Amazon Bedrock.
	opts = append(opts, withPlatform, requestconfig.WithoutMessageThreads())

	return &MantleClient{
		Options:  opts,
		Messages: anthropic.NewMessageService(opts...),
		Beta: MantleBetaService{
			Options:  opts,
			Messages: anthropic.NewBetaMessageService(opts...),
		},
	}, nil
}

// Mantle reads the user profile ID from the request body and does not pass the header through.
func mantleUserProfileMiddleware(r *http.Request, next option.MiddlewareNext) (*http.Response, error) {
	profileID := r.Header.Get("anthropic-user-profile-id")
	path := strings.TrimSuffix(r.URL.Path, "/count_tokens")
	if profileID == "" || r.Body == nil || r.Method != http.MethodPost || !strings.HasSuffix(path, "/v1/messages") {
		return next(r)
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	r.Body.Close()

	if gjson.ValidBytes(body) && gjson.ParseBytes(body).IsObject() {
		updated := body
		if !gjson.GetBytes(body, "user_profile_id").Exists() {
			updated, err = sjson.SetBytes(body, "user_profile_id", profileID)
		}
		if err == nil {
			body = updated
			r.Header.Del("anthropic-user-profile-id")
		}
	}

	reader := bytes.NewReader(body)
	r.Body = io.NopCloser(reader)
	r.GetBody = func() (io.ReadCloser, error) {
		_, err := reader.Seek(0, 0)
		return io.NopCloser(reader), err
	}
	r.ContentLength = int64(len(body))

	return next(r)
}

func mantleResolveParams() awsauth.ResolveParams {
	return awsauth.ResolveParams{
		EnvAPIKey:         "AWS_BEARER_TOKEN_BEDROCK",
		EnvAPIKeyFallback: "ANTHROPIC_AWS_API_KEY",
		EnvBaseURL:        "ANTHROPIC_BEDROCK_MANTLE_BASE_URL",
		DeriveBaseURL:     func(region string) string { return fmt.Sprintf("https://bedrock-mantle.%s.api.aws/anthropic", region) },
		ServiceName:       mantleServiceName,
	}
}

func mantleToInternalConfig(cfg MantleClientConfig) awsauth.ClientConfig {
	return awsauth.ClientConfig{
		APIKey:             cfg.APIKey,
		AWSAccessKey:       cfg.AWSAccessKey,
		AWSSecretAccessKey: cfg.AWSSecretAccessKey,
		AWSSessionToken:    cfg.AWSSessionToken,
		AWSProfile:         cfg.AWSProfile,
		AWSRegion:          cfg.AWSRegion,
		BaseURL:            cfg.BaseURL,
		SkipAuth:           cfg.SkipAuth,
	}
}
