package anthropic_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	"github.com/anthropics/anthropic-sdk-go/v2"
	anthropicaws "github.com/anthropics/anthropic-sdk-go/v2/aws"
	"github.com/anthropics/anthropic-sdk-go/v2/bedrock"
	"github.com/anthropics/anthropic-sdk-go/v2/config"
	"github.com/anthropics/anthropic-sdk-go/v2/foundry"
	"github.com/anthropics/anthropic-sdk-go/v2/googlecloud"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/vertex"
)

// firstPartyMarker is part of every first-party value these tests plant.
const firstPartyMarker = "first-party"

// platform is an integration that sends requests somewhere other than the
// first-party API.
type platform struct {
	name    string
	options func(t *testing.T) []option.RequestOption
	// The credential headers its own configuration puts on a request.
	// authorization is a prefix.
	authorization, apiKey, workspaceID string
}

func platforms() []platform {
	ctx := context.Background()
	const sigV4 = "AWS4-HMAC-SHA256 Credential=platform-access-key/"
	google := &google.Credentials{TokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "google-token"})}

	awsClient := func(cfg anthropicaws.ClientConfig) func(*testing.T) []option.RequestOption {
		return func(t *testing.T) []option.RequestOption {
			cfg.AWSRegion, cfg.WorkspaceID = "us-east-1", "wrkspc_platform"
			client, err := anthropicaws.NewClient(ctx, cfg)
			if err != nil {
				t.Fatal(err)
			}
			return client.Options
		}
	}
	mantleClient := func(cfg bedrock.MantleClientConfig) func(*testing.T) []option.RequestOption {
		return func(t *testing.T) []option.RequestOption {
			cfg.AWSRegion = "us-east-1"
			client, err := bedrock.NewMantleClient(ctx, cfg)
			if err != nil {
				t.Fatal(err)
			}
			return client.Options
		}
	}
	googleCloudClient := func(cfg googlecloud.ClientConfig) func(*testing.T) []option.RequestOption {
		return func(t *testing.T) []option.RequestOption {
			cfg.Project, cfg.WorkspaceID = "project", "wrkspc_platform"
			client, err := googlecloud.NewClient(ctx, cfg)
			if err != nil {
				t.Fatal(err)
			}
			return client.Options
		}
	}
	foundryClient := func(cfg foundry.ClientConfig) func(*testing.T) []option.RequestOption {
		return func(t *testing.T) []option.RequestOption {
			cfg.Resource = "resource"
			client, err := foundry.NewClient(cfg)
			if err != nil {
				t.Fatal(err)
			}
			return client.Options
		}
	}

	return []platform{
		{
			name: "bedrock",
			options: func(*testing.T) []option.RequestOption {
				return []option.RequestOption{bedrock.WithConfig(aws.Config{
					Region:      "us-east-1",
					Credentials: credentials.NewStaticCredentialsProvider("platform-access-key", "secret", ""),
				})}
			},
			authorization: sigV4,
		},
		{
			name: "bedrock bearer token",
			options: func(*testing.T) []option.RequestOption {
				return []option.RequestOption{bedrock.WithConfig(aws.Config{
					Region:                  "us-east-1",
					BearerAuthTokenProvider: bedrock.NewStaticBearerTokenProvider("platform-token"),
					AuthSchemePreference:    []string{"httpBearerAuth"},
				})}
			},
			authorization: "Bearer platform-token",
		},
		{
			name: "vertex",
			options: func(*testing.T) []option.RequestOption {
				return []option.RequestOption{vertex.WithCredentials(ctx, "us-central1", "project", google)}
			},
			authorization: "Bearer google-token",
		},
		{
			name:          "aws API key",
			options:       awsClient(anthropicaws.ClientConfig{APIKey: "platform-key"}),
			authorization: "Bearer platform-key",
			workspaceID:   "wrkspc_platform",
		},
		{
			name:          "aws SigV4",
			options:       awsClient(anthropicaws.ClientConfig{AWSAccessKey: "platform-access-key", AWSSecretAccessKey: "secret"}),
			authorization: sigV4,
			workspaceID:   "wrkspc_platform",
		},
		{
			name:    "aws SkipAuth",
			options: awsClient(anthropicaws.ClientConfig{SkipAuth: true}),
		},
		{
			name:          "mantle API key",
			options:       mantleClient(bedrock.MantleClientConfig{APIKey: "platform-key"}),
			authorization: "Bearer platform-key",
		},
		{
			name:          "mantle SigV4",
			options:       mantleClient(bedrock.MantleClientConfig{AWSAccessKey: "platform-access-key", AWSSecretAccessKey: "secret"}),
			authorization: sigV4,
		},
		{
			name:    "mantle SkipAuth",
			options: mantleClient(bedrock.MantleClientConfig{SkipAuth: true}),
		},
		{
			name:          "googlecloud",
			options:       googleCloudClient(googlecloud.ClientConfig{TokenSource: google.TokenSource}),
			authorization: "Bearer google-token",
		},
		{
			name:    "googlecloud SkipAuth",
			options: googleCloudClient(googlecloud.ClientConfig{SkipAuth: true}),
		},
		{
			name:    "foundry API key",
			options: foundryClient(foundry.ClientConfig{APIKey: "platform-key"}),
			apiKey:  "platform-key",
		},
		{
			name: "foundry Entra ID",
			options: foundryClient(foundry.ClientConfig{
				AzureADTokenProvider: func(context.Context) (string, error) { return "entra-token", nil },
			}),
			authorization: "Bearer entra-token",
		},
	}
}

// clearPlatformCredentialEnv unsets what the clients in these tests read from the
// environment, and points the profile store at an empty directory.
func clearPlatformCredentialEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_BASE_URL", "ANTHROPIC_PROFILE",
		"ANTHROPIC_FEDERATION_RULE_ID", "ANTHROPIC_ORGANIZATION_ID", "ANTHROPIC_IDENTITY_TOKEN",
		"ANTHROPIC_IDENTITY_TOKEN_FILE", "ANTHROPIC_WORKSPACE_ID", "ANTHROPIC_CUSTOM_HEADERS",
		"ANTHROPIC_AWS_API_KEY", "ANTHROPIC_AWS_WORKSPACE_ID", "ANTHROPIC_AWS_BASE_URL",
		"ANTHROPIC_BEDROCK_BASE_URL", "ANTHROPIC_BEDROCK_MANTLE_BASE_URL", "AWS_BEARER_TOKEN_BEDROCK",
		"ANTHROPIC_GOOGLE_CLOUD_BASE_URL", "ANTHROPIC_FOUNDRY_API_KEY", "ANTHROPIC_FOUNDRY_BASE_URL",
		"ANTHROPIC_FOUNDRY_RESOURCE",
	} {
		t.Setenv(key, "")
		os.Unsetenv(key)
	}
	t.Setenv("ANTHROPIC_CONFIG_DIR", t.TempDir())
}

// saveFirstPartyProfile saves a profile that has a workspace under name, and returns it.
func saveFirstPartyProfile(t *testing.T, name string) *config.Config {
	t.Helper()
	profile := &config.Config{
		AuthenticationInfo: &config.AuthenticationInfo{Type: config.AuthenticationTypeUserOAuth, UserOAuth: &config.UserOAuth{}},
		WorkspaceID:        "wrkspc_first-party",
	}
	if err := config.SaveProfile(config.DefaultDir(), name, profile); err != nil {
		t.Fatal(err)
	}
	profile, err := config.LoadProfile(config.DefaultDir(), name)
	if err != nil {
		t.Fatal(err)
	}
	if err := config.WriteCredentials(profile.AuthenticationInfo.CredentialsPath, config.Credentials{AccessToken: "first-party-profile-token"}); err != nil {
		t.Fatal(err)
	}
	return profile
}

// TestPlatformsNeverGetFirstPartyCredentials configures a first-party credential
// ahead of each platform's options. The request that reaches the platform carries
// only what the platform's own configuration puts on it.
func TestPlatformsNeverGetFirstPartyCredentials(t *testing.T) {
	type options = []option.RequestOption

	fromEnv := func(env ...string) func(*testing.T) options {
		return func(t *testing.T) options {
			for i := 0; i < len(env); i += 2 {
				t.Setenv(env[i], env[i+1])
			}
			return nil
		}
	}

	// Each sets up the environment a credential comes from, and returns the
	// options that give it to a client.
	credentials := []struct {
		name  string
		setUp func(t *testing.T) options
	}{
		{"ANTHROPIC_API_KEY", fromEnv("ANTHROPIC_API_KEY", "first-party-key")},
		{"ANTHROPIC_AUTH_TOKEN", fromEnv("ANTHROPIC_AUTH_TOKEN", "first-party-token")},
		{"ANTHROPIC_PROFILE", func(t *testing.T) options {
			saveFirstPartyProfile(t, "work")
			t.Setenv("ANTHROPIC_PROFILE", "work")
			return nil
		}},
		{"ANTHROPIC_PROFILE that cannot be loaded", fromEnv("ANTHROPIC_PROFILE", "first-party-missing")},
		{"federation from the environment", fromEnv(
			"ANTHROPIC_FEDERATION_RULE_ID", "fdrl_first-party",
			"ANTHROPIC_ORGANIZATION_ID", "org_first-party",
			"ANTHROPIC_IDENTITY_TOKEN", "first-party-identity-token",
		)},
		{"default profile", func(t *testing.T) options { saveFirstPartyProfile(t, "default"); return nil }},
		{"WithAPIKey", func(*testing.T) options { return options{option.WithAPIKey("first-party-key")} }},
		{"WithAuthToken", func(*testing.T) options { return options{option.WithAuthToken("first-party-token")} }},
		{"WithConfig", func(t *testing.T) options { return options{option.WithConfig(saveFirstPartyProfile(t, "work"))} }},
		{"WithProfile", func(t *testing.T) options {
			saveFirstPartyProfile(t, "work")
			return options{option.WithProfile("work")}
		}},
		{"WithFederationTokenProvider", func(*testing.T) options {
			return options{option.WithFederationTokenProvider(
				func(context.Context) (string, error) { return "first-party-identity-token", nil },
				option.FederationOptions{FederationRuleID: "fdrl_first-party", OrganizationID: "org_first-party"},
			)}
		}},
	}

	placements := []struct {
		name   string
		client func(credential, platform options) (anthropic.Client, options)
	}{
		{"one NewClient call", func(credential, platform options) (anthropic.Client, options) {
			return anthropic.NewClient(slices.Concat(credential, platform)...), nil
		}},
		{"platform options on a method", func(credential, platform options) (anthropic.Client, options) {
			return anthropic.NewClient(credential...), platform
		}},
		{"client built from another's options", func(credential, platform options) (anthropic.Client, options) {
			return anthropic.NewClient(slices.Concat(anthropic.NewClient(credential...).Options, platform)...), nil
		}},
	}

	for _, platform := range platforms() {
		for _, credential := range credentials {
			for _, placement := range placements {
				t.Run(platform.name+"/"+credential.name+"/"+placement.name, func(t *testing.T) {
					clearPlatformCredentialEnv(t)

					var requests []*http.Request
					server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						body, _ := io.ReadAll(r.Body)
						// Bedrock moves the anthropic-beta header into the body.
						if strings.Contains(string(body), firstPartyMarker) || strings.Contains(string(body), "anthropic_beta") {
							t.Errorf("%s got a first-party value in its body: %s", r.URL.Path, body)
						}
						requests = append(requests, r)
						w.Header().Set("Content-Type", "application/json")
						io.WriteString(w, messageJSON)
					}))
					t.Cleanup(server.Close)

					client, opts := placement.client(credential.setUp(t), slices.Concat(platform.options(t), options{
						option.WithBaseURL(server.URL),
						option.WithMaxRetries(0),
					}))
					_, err := client.Messages.New(context.Background(), messageParams(), opts...)

					for _, r := range requests {
						for name, values := range r.Header {
							if strings.Contains(strings.Join(values, ","), firstPartyMarker) {
								t.Errorf("%s got a first-party value in %s: %q", r.URL.Path, name, values)
							}
						}
					}
					if err != nil {
						t.Fatalf("request failed: %v", err)
					}
					if len(requests) != 1 {
						t.Fatalf("sent %d requests, want 1", len(requests))
					}
					header := requests[0].Header
					if got := header.Get("Authorization"); !strings.HasPrefix(got, platform.authorization) || (platform.authorization == "" && got != "") {
						t.Errorf("Authorization = %q, want prefix %q", got, platform.authorization)
					}
					if got := header.Get("X-Api-Key"); got != platform.apiKey {
						t.Errorf("X-Api-Key = %q, want %q", got, platform.apiKey)
					}
					if got := header.Get("anthropic-workspace-id"); got != platform.workspaceID {
						t.Errorf("anthropic-workspace-id = %q, want %q", got, platform.workspaceID)
					}
					if got := header.Get("anthropic-beta"); got != "" {
						t.Errorf("anthropic-beta = %q, want none", got)
					}
				})
			}
		}
	}
}

// TestPlatformsNeedNoFirstPartyCredential verifies that a client built from a
// platform's options works in an environment that has no first-party credential.
func TestPlatformsNeedNoFirstPartyCredential(t *testing.T) {
	for _, platform := range platforms() {
		t.Run(platform.name, func(t *testing.T) {
			clearPlatformCredentialEnv(t)
			transport := respond(http.StatusOK, "application/json", messageJSON)

			client := anthropic.NewClient(slices.Concat(platform.options(t), []option.RequestOption{
				option.WithHTTPClient(&http.Client{Transport: transport}),
			})...)
			if _, err := client.Messages.New(context.Background(), messageParams()); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// TestCredentialOptionAfterAPlatformsOptionsIsApplied verifies that a caller can
// still swap one request's bearer credential, as the environments helpers do.
func TestCredentialOptionAfterAPlatformsOptionsIsApplied(t *testing.T) {
	for _, platform := range platforms() {
		// These set Authorization after every option has applied.
		if strings.HasPrefix(platform.authorization, "AWS4") || strings.HasPrefix(platform.name, "bedrock") || platform.name == "vertex" {
			continue
		}
		t.Run(platform.name, func(t *testing.T) {
			clearPlatformCredentialEnv(t)
			var header http.Header
			transport := &closureTransport{fn: func(r *http.Request) (*http.Response, error) {
				header = r.Header.Clone()
				return respond(http.StatusOK, "application/json", messageJSON).fn(r)
			}}

			client := anthropic.NewClient(platform.options(t)...)
			_, err := client.Messages.New(context.Background(), messageParams(),
				option.WithHTTPClient(&http.Client{Transport: transport}), option.WithAuthToken("request-token"))
			if err != nil {
				t.Fatal(err)
			}
			if got := header.Get("Authorization"); got != "Bearer request-token" {
				t.Errorf("Authorization = %q, want %q", got, "Bearer request-token")
			}
			if got := header.Get("anthropic-workspace-id"); got != platform.workspaceID {
				t.Errorf("anthropic-workspace-id = %q, want %q", got, platform.workspaceID)
			}
		})
	}
}
