// Config resolution and bearer-token auth for the Anthropic Google Cloud client.

package googlecloud

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// Environment variables consulted as fallbacks for the corresponding
// [ClientConfig] fields.
const (
	envProject     = "ANTHROPIC_GOOGLE_CLOUD_PROJECT"
	envLocation    = "ANTHROPIC_GOOGLE_CLOUD_LOCATION"
	envWorkspaceID = "ANTHROPIC_GOOGLE_CLOUD_WORKSPACE_ID"
	envBaseURL     = "ANTHROPIC_GOOGLE_CLOUD_BASE_URL"
)

// cloudPlatformScope is the OAuth2 scope required to call the gateway.
const cloudPlatformScope = "https://www.googleapis.com/auth/cloud-platform"

// locationURLTemplate is the gateway URL of a location, which both base URLs
// extend. %[1]s is the project, %[2]s the location.
const locationURLTemplate = "https://claude.googleapis.com/v1/projects/%[1]s/locations/%[2]s"

// baseURLTemplate is the gateway base URL; override via BaseURL if needed.
// %[3]s is the workspace ID. Both base URLs end in "/": option.WithBaseURL adds
// a missing one to the decoded path only, and Go then drops the escaped path.
const baseURLTemplate = locationURLTemplate + "/workspaces/%[3]s/invoke/"

// organizationBaseURLTemplate is the gateway base URL of organization-level
// routes, which are served outside any workspace.
const organizationBaseURLTemplate = locationURLTemplate + "/claudeOrganization/invoke/"

// organizationPathPrefix is the path prefix of organization-level routes.
const organizationPathPrefix = "/v1/organizations/"

// userProfilesPath is the root of the User Profiles routes, which are
// organization-level too.
const userProfilesPath = "/v1/user_profiles"

// compliancePathPrefix is the path prefix of the Compliance API's routes, which
// are organization-level too.
const compliancePathPrefix = "/v1/compliance/"

// defaultLocation is the location used when none is configured; the gateway
// should always be addressed via the global region.
const defaultLocation = "global"

// resolveConfig applies environment-variable fallbacks. It does not touch the
// network; ADC-based project backfill happens in createClientOptions. Location
// defaults to "global" when not configured.
func resolveConfig(cfg ClientConfig) (ClientConfig, error) {
	cfg.Project = firstNonEmpty(cfg.Project, os.Getenv(envProject), os.Getenv("GOOGLE_CLOUD_PROJECT"))
	cfg.Location = firstNonEmpty(cfg.Location, os.Getenv(envLocation), defaultLocation)
	cfg.BaseURL = firstNonEmpty(cfg.BaseURL, os.Getenv(envBaseURL))
	cfg.WorkspaceID = firstNonEmpty(cfg.WorkspaceID, os.Getenv(envWorkspaceID))

	if cfg.SkipAuth && cfg.TokenSource != nil {
		return cfg, fmt.Errorf("googlecloud: SkipAuth and TokenSource are mutually exclusive; set one or the other")
	}

	return cfg, nil
}

// createClientOptions resolves configuration and returns the request options that
// configure an Anthropic client for the Google Cloud gateway: the base URL
// (explicit, or derived per request) and a Google bearer-token middleware.
func createClientOptions(ctx context.Context, cfg ClientConfig) ([]option.RequestOption, error) {
	resolved, err := resolveConfig(cfg)
	if err != nil {
		return nil, err
	}

	// Resolve credentials first: ADC also yields a project we can use to backfill
	// both an unset Project and the derived base URLs.
	var ts oauth2.TokenSource
	if !resolved.SkipAuth {
		ts = resolved.TokenSource
		if ts == nil {
			creds, err := google.FindDefaultCredentials(ctx, cloudPlatformScope)
			if err != nil {
				return nil, fmt.Errorf("googlecloud: failed to load Google application default credentials: %w", err)
			}
			ts = creds.TokenSource
			if resolved.Project == "" {
				resolved.Project = creds.ProjectID
			}
		}
		// Guarantee the per-request caching the middleware relies on, regardless of
		// what the caller passed (ADC's source already caches; a naive caller source
		// would otherwise be hit on every request and retry).
		ts = oauth2.ReuseTokenSource(nil, ts)
	}

	var baseURL option.RequestOption
	switch {
	case resolved.BaseURL != "":
		baseURL = option.WithBaseURL(resolved.BaseURL)
	case resolved.Project != "":
		// Like a missing workspace ID, one with only ";" parameters is refused
		// by the routes that need it, not here.
		workspaceID := resolved.WorkspaceID
		if requestconfig.IsEmptySegment(workspaceID) {
			workspaceID = ""
		}
		if err := requestconfig.ValidateRequestPath(deriveBaseURL(resolved.Project, resolved.Location, workspaceID)); err != nil {
			return nil, fmt.Errorf("googlecloud: %v", err)
		}
		baseURL = withDerivedBaseURL(resolved.Project, resolved.Location, resolved.WorkspaceID)
	default:
		return nil, fmt.Errorf("googlecloud: no project found; set Project, set the %s environment variable, or configure application default credentials with a project", envProject)
	}

	opts := []option.RequestOption{requestconfig.DropCredentials(), baseURL, requestconfig.WithOpenTelemetryPlatform("googlecloud")}

	if resolved.SkipAuth {
		return opts, nil
	}

	opts = append(opts, option.WithMiddleware(bearerMiddleware(ts)))
	return opts, nil
}

// bearerMiddleware attaches a Google OAuth2 access token to each request as
// Authorization: Bearer, only if the header is not already set. The token source
// caches and refreshes internally, so this is cheap per request. Unlike SigV4, a
// bearer token does not depend on the request body, so the body is never read or
// buffered here — streaming and multipart uploads pass through untouched.
func bearerMiddleware(ts oauth2.TokenSource) option.Middleware {
	return func(r *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		if r.Header.Get("Authorization") == "" {
			tok, err := ts.Token()
			if err != nil {
				return nil, fmt.Errorf("googlecloud: failed to fetch Google access token: %w", err)
			}
			tok.SetAuthHeader(r)
		}
		return next(r)
	}
}

// withDerivedBaseURL picks the base URL of each request by its path: the
// organization endpoint for organization-level routes, the workspace endpoint
// for every other route. A base URL set by a later option takes every route.
func withDerivedBaseURL(project, location, workspaceID string) option.RequestOption {
	organization := option.WithBaseURL(fmt.Sprintf(organizationBaseURLTemplate, requestconfig.EscapePathSegment(project), requestconfig.EscapePathSegment(location)))
	workspaceURL := deriveBaseURL(project, location, workspaceID)
	workspace := option.WithBaseURL(workspaceURL)
	workspaceErr := requestconfig.ValidateRequestPath(workspaceURL)
	if workspaceID == "" {
		workspaceErr = fmt.Errorf("no workspace ID found; set WorkspaceID or the %s environment variable", envWorkspaceID)
	}

	return requestconfig.RequestOptionFunc(func(r *requestconfig.RequestConfig) error {
		if isOrganizationPath(r.Request.URL.Path) {
			return r.Apply(organization)
		}
		if err := r.Apply(workspace); err != nil {
			return err
		}
		if workspaceErr == nil {
			return nil
		}

		// Options that follow this one can still replace the base URL, so the
		// workspace ID is refused from a middleware, which runs after all of
		// them and before the request is sent.
		derived := r.BaseURL
		return r.Apply(option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
			if r.BaseURL == derived {
				return nil, fmt.Errorf("googlecloud: %v", workspaceErr)
			}
			return next(req)
		}))
	})
}

// isOrganizationPath reports whether path is an organization-level route.
// Request paths are relative to the base URL, so they carry no leading slash.
func isOrganizationPath(path string) bool {
	path = "/" + strings.TrimLeft(path, "/")
	return strings.HasPrefix(path, organizationPathPrefix) ||
		strings.HasPrefix(path, compliancePathPrefix) ||
		path == userProfilesPath ||
		strings.HasPrefix(path, userProfilesPath+"/")
}

func deriveBaseURL(project, location, workspaceID string) string {
	return fmt.Sprintf(baseURLTemplate, requestconfig.EscapePathSegment(project), requestconfig.EscapePathSegment(location), requestconfig.EscapePathSegment(workspaceID))
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
