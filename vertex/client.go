package vertex

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"golang.org/x/oauth2/google"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// ClientConfig holds the configuration for creating a Vertex AI client.
type ClientConfig struct {
	// Region is the Google Cloud region, such as "global" or "us-east5". Required.
	Region string

	// ProjectID is the Google Cloud project ID. Required.
	ProjectID string

	// Credentials overrides Application Default Credentials.
	Credentials *google.Credentials
}

// Client provides access to the Messages API on Vertex AI.
// Storing it instead of an [anthropic.Client] keeps the other services out of your binary.
type Client struct {
	Options  []option.RequestOption
	Messages anthropic.MessageService
	Beta     BetaService
}

// BetaService exposes only the beta resources supported by Vertex AI.
type BetaService struct {
	Options  []option.RequestOption
	Messages anthropic.BetaMessageService
}

// NewClient creates a new Vertex AI client with the given configuration.
//
// In opts:
//   - Middleware sees each request before it is rewritten for Vertex AI.
//   - A base URL replaces the region's. It must not have a path.
//   - An *http.Client is wrapped with OAuth authorization. Other HTTP clients are not used.
//
// First-party credentials, from opts or the environment, are not applied.
func NewClient(ctx context.Context, cfg ClientConfig, opts ...option.RequestOption) (*Client, error) {
	if requestconfig.IsEmptySegment(cfg.Region) {
		return nil, errors.New("vertex: ClientConfig.Region is required")
	}
	if cfg.ProjectID == "" {
		return nil, errors.New("vertex: ClientConfig.ProjectID is required")
	}
	if cfg.Credentials == nil {
		// The credentials keep this context to refresh their token.
		creds, err := google.FindDefaultCredentials(context.WithoutCancel(ctx), cloudPlatformScope)
		if err != nil {
			return nil, fmt.Errorf("vertex: failed to find default credentials: %w", err)
		}
		cfg.Credentials = creds
	}
	platform, err := withPlatform(ctx, cfg.Region, cfg.ProjectID, cfg.Credentials)
	if err != nil {
		return nil, fmt.Errorf("vertex: %w", err)
	}

	opts = slices.Concat(
		[]option.RequestOption{option.WithBaseURL(regionBaseURL(cfg.Region))},
		opts,
		[]option.RequestOption{platform},
	)
	client := anthropic.NewClient(opts...)

	return &Client{
		Options:  opts,
		Messages: client.Messages,
		Beta: BetaService{
			Options:  opts,
			Messages: client.Beta.Messages,
		},
	}, nil
}
