package googlecloud

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/oauth2"
)

// --- resolveConfig ---

func TestResolveLeavesDerivedBaseURLUnset(t *testing.T) {
	clearEnv(t)
	rc, err := resolveConfig(ClientConfig{
		Project:     "my-project",
		Location:    "us-central1",
		WorkspaceID: "wrkspc_123",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rc.BaseURL != "" {
		t.Errorf("base URL = %q, want empty (derived per request)", rc.BaseURL)
	}
}

func TestResolveLocationDefaultsToGlobal(t *testing.T) {
	clearEnv(t)
	rc, err := resolveConfig(ClientConfig{
		Project:     "my-project",
		WorkspaceID: "wrkspc_123",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rc.Location != "global" {
		t.Errorf("location = %q, want default %q", rc.Location, "global")
	}
}

func TestResolveExplicitBaseURLNeedsNoLocation(t *testing.T) {
	clearEnv(t)
	rc, err := resolveConfig(ClientConfig{
		BaseURL:     "https://proxy.example.com",
		WorkspaceID: "wrkspc_123",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rc.BaseURL != "https://proxy.example.com" {
		t.Errorf("base URL = %q, want explicit value", rc.BaseURL)
	}
}

func TestResolveBaseURLFromEnvOverridesDerivation(t *testing.T) {
	clearEnv(t)
	t.Setenv(envBaseURL, "https://env.example.com")
	rc, err := resolveConfig(ClientConfig{
		Project:     "my-project",
		Location:    "us-central1",
		WorkspaceID: "wrkspc_123",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rc.BaseURL != "https://env.example.com" {
		t.Errorf("base URL = %q, want env value", rc.BaseURL)
	}
}

func TestResolveLocationFromEnv(t *testing.T) {
	clearEnv(t)
	t.Setenv(envLocation, "europe-west4")
	rc, err := resolveConfig(ClientConfig{
		Project:     "my-project",
		WorkspaceID: "wrkspc_123",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rc.Location != "europe-west4" {
		t.Errorf("location = %q, want env value", rc.Location)
	}
}

func TestResolveProjectFromGoogleCloudProjectEnv(t *testing.T) {
	clearEnv(t)
	t.Setenv("GOOGLE_CLOUD_PROJECT", "gcp-env-project")
	rc, err := resolveConfig(ClientConfig{
		Location:    "us-central1",
		WorkspaceID: "wrkspc_123",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rc.Project != "gcp-env-project" {
		t.Errorf("project = %q, want GOOGLE_CLOUD_PROJECT value", rc.Project)
	}
}

func TestResolveAnthropicProjectEnvBeatsGoogleCloudProject(t *testing.T) {
	clearEnv(t)
	t.Setenv(envProject, "anthropic-env-project")
	t.Setenv("GOOGLE_CLOUD_PROJECT", "gcp-env-project")
	rc, err := resolveConfig(ClientConfig{
		Location:    "us-central1",
		WorkspaceID: "wrkspc_123",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rc.Project != "anthropic-env-project" {
		t.Errorf("project = %q, want %s value (precedence over GOOGLE_CLOUD_PROJECT)", rc.Project, envProject)
	}
}

func TestResolveExplicitConfigOverridesEnv(t *testing.T) {
	t.Setenv(envProject, "env-project")
	t.Setenv(envLocation, "env-location")
	t.Setenv(envWorkspaceID, "env-workspace")
	t.Setenv(envBaseURL, "")
	t.Setenv("GOOGLE_CLOUD_PROJECT", "gcp-env-project")
	rc, err := resolveConfig(ClientConfig{
		Project:     "explicit-project",
		Location:    "us-central1",
		WorkspaceID: "explicit-workspace",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rc.Project != "explicit-project" {
		t.Errorf("project = %q, want explicit", rc.Project)
	}
	if rc.Location != "us-central1" {
		t.Errorf("location = %q, want explicit", rc.Location)
	}
	if rc.WorkspaceID != "explicit-workspace" {
		t.Errorf("workspace = %q, want explicit", rc.WorkspaceID)
	}
}

func TestResolveWorkspaceFromEnv(t *testing.T) {
	clearEnv(t)
	t.Setenv(envWorkspaceID, "env-workspace")
	rc, err := resolveConfig(ClientConfig{
		BaseURL: "https://proxy.example.com",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rc.WorkspaceID != "env-workspace" {
		t.Errorf("workspace = %q, want env value", rc.WorkspaceID)
	}
}

func TestResolveNeedsNoWorkspace(t *testing.T) {
	clearEnv(t)
	for name, cfg := range map[string]ClientConfig{
		"explicit base URL":              {BaseURL: "https://proxy.example.com"},
		"derived base URL":               {Project: "my-project"},
		"derived base URL with SkipAuth": {Project: "my-project", SkipAuth: true},
	} {
		t.Run(name, func(t *testing.T) {
			rc, err := resolveConfig(cfg)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if rc.WorkspaceID != "" {
				t.Errorf("workspace = %q, want empty", rc.WorkspaceID)
			}
		})
	}
}

func TestResolveSkipAuthWithExplicitBaseURLNeedsNoWorkspace(t *testing.T) {
	clearEnv(t)
	_, err := resolveConfig(ClientConfig{
		BaseURL:  "https://proxy.example.com",
		SkipAuth: true,
	})
	if err != nil {
		t.Fatalf("unexpected error with SkipAuth: %v", err)
	}
}

func TestResolveSkipAuthAndTokenSourceMutuallyExclusive(t *testing.T) {
	clearEnv(t)
	_, err := resolveConfig(ClientConfig{
		BaseURL:     "https://proxy.example.com",
		SkipAuth:    true,
		TokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "tok"}),
	})
	if err == nil {
		t.Fatal("expected error when SkipAuth and TokenSource are both set")
	}
}

func TestResolveEmptyEnvTreatedAsUnset(t *testing.T) {
	// An exported-but-empty env var is the unset case, not "use empty string".
	t.Setenv(envProject, "")
	t.Setenv(envLocation, "")
	t.Setenv(envWorkspaceID, "")
	t.Setenv(envBaseURL, "")
	t.Setenv("GOOGLE_CLOUD_PROJECT", "")

	t.Run("workspace not satisfied by empty env", func(t *testing.T) {
		rc, err := resolveConfig(ClientConfig{BaseURL: "https://proxy.example.com"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if rc.WorkspaceID != "" {
			t.Errorf("WorkspaceID = %q, want empty (env was empty)", rc.WorkspaceID)
		}
	})
	t.Run("project not satisfied by empty env", func(t *testing.T) {
		rc, err := resolveConfig(ClientConfig{WorkspaceID: "wrkspc_123", BaseURL: "https://proxy.example.com"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if rc.Project != "" {
			t.Errorf("Project = %q, want empty (env was empty)", rc.Project)
		}
	})
	t.Run("base URL not satisfied by empty env", func(t *testing.T) {
		rc, err := resolveConfig(ClientConfig{Project: "p", Location: "us-central1", WorkspaceID: "wrkspc_123"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if rc.BaseURL != "" {
			t.Errorf("BaseURL = %q, want empty (empty env must not short-circuit derivation)", rc.BaseURL)
		}
	})
}

// --- ADC fallback ---

// adcFixture is a minimal service-account credentials file. The private key is
// never parsed: google.FindDefaultCredentials only reads the JSON and stores
// the bytes on the jwt.Config; key parsing happens at Token() time, which this
// test never reaches. Asserting only construction-time behavior keeps the test
// hermetic — exercising Token() would call the Google token endpoint.
const adcFixture = `{
  "type": "service_account",
  "project_id": "adc-project",
  "private_key_id": "k",
  "private_key": "-----BEGIN PRIVATE KEY-----\nZmFrZQ==\n-----END PRIVATE KEY-----\n",
  "client_email": "test@adc-project.iam.gserviceaccount.com",
  "client_id": "1",
  "token_uri": "https://oauth2.googleapis.com/token"
}`

func TestADCFallbackBackfillsProject(t *testing.T) {
	clearEnv(t)
	path := filepath.Join(t.TempDir(), "adc.json")
	if err := os.WriteFile(path, []byte(adcFixture), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", path)

	// No Project, no BaseURL, no TokenSource: createClientOptions must fall back
	// to ADC, read project_id from the fixture, and derive the base URL from it.
	// A failure to consult ADC would surface as the "no project found" error.
	_, err := createClientOptions(context.Background(), ClientConfig{
		Location:    "us-central1",
		WorkspaceID: "wrkspc_123",
	})
	if err != nil {
		t.Fatalf("createClientOptions with ADC fixture failed: %v", err)
	}
}

func TestADCFallbackInvalidCredentialsSurfacesError(t *testing.T) {
	clearEnv(t)
	path := filepath.Join(t.TempDir(), "adc.json")
	if err := os.WriteFile(path, []byte("not-json"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", path)

	_, err := createClientOptions(context.Background(), ClientConfig{
		Location:    "us-central1",
		WorkspaceID: "wrkspc_123",
	})
	if err == nil {
		t.Fatal("expected ADC load error when GOOGLE_APPLICATION_CREDENTIALS is invalid")
	}
}

// --- isOrganizationPath ---

func TestIsOrganizationPath(t *testing.T) {
	for path, want := range map[string]bool{
		"v1/organizations/workspaces":        true,
		"/v1/organizations/workspaces":       true,
		"v1/organizations/me":                true,
		"v1/organizations/workspaces/w/keys": true,
		"v1/organizations":                   false,
		"v1/organizationsettings":            false,
		"v1/user_profiles":                   true,
		"/v1/user_profiles":                  true,
		"v1/user_profiles/x":                 true,
		"v1/user_profiles/x/action_urls":     true,
		"v1/user_profilesx":                  false,
		"v1/messages":                        false,
		"v1/compliance/review/cases":         true,
		"/v1/compliance/review/cases":        true,
		"v1/compliance/review/cases/x":       true,
		"v1/compliance/review/notices":       true,
		"v1/compliance/review/items/x":       true,
		"v1/compliance/review":               true,
		"v1/compliance/reviews/x":            true,
		"v1/compliance/activities":           true,
		"v1/compliance":                      false,
		"v1/compliances/x":                   false,
		"v1/files/v1/organizations/x":        false,
		"v1/files/v1/user_profiles/x":        false,
	} {
		if got := isOrganizationPath(path); got != want {
			t.Errorf("isOrganizationPath(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestEveryGeneratedRouteFamilyIsAssignedAnEndpoint(t *testing.T) {
	organizationFamilies := []string{"compliance", "organizations", "user_profiles"}
	workspaceFamilies := []string{
		"agents",
		"deployment_runs",
		"deployments",
		"dreams",
		"environments",
		"files",
		"memory_stores",
		"messages",
		"models",
		"sessions",
		"skills",
		"tunnels",
		"vaults",
	}

	generated := generatedRequestPathsByFamily(t)

	if generated["messages"] == nil || generated["compliance"] == nil {
		t.Fatalf("generatedRequestPathsByFamily found only the route families %v, so it no longer reads the generated services' request paths", slices.Sorted(maps.Keys(generated)))
	}
	for _, family := range slices.Sorted(maps.Keys(generated)) {
		t.Run(family, func(t *testing.T) {
			organization := slices.Contains(organizationFamilies, family)
			if organization == slices.Contains(workspaceFamilies, family) {
				t.Fatalf("/v1/%s must be in exactly one of organizationFamilies and workspaceFamilies. "+
					"Find out whether Google Cloud serves it at the organization endpoint or the workspace endpoint. "+
					"If it is the organization endpoint, add it to the google_cloud client's organization host in the SDK generator's config. "+
					"Then add it to the matching list in the generator's template of this test.", family)
			}
			for _, path := range generated[family] {
				if got := isOrganizationPath(path); got != organization {
					t.Errorf("isOrganizationPath(%q) = %v, want %v: the SDK generator's config and the lists in this test disagree on /v1/%s", path, got, organization, family)
				}
			}
		})
	}
}

// generatedRequestPathsByFamily returns the request paths in the service files
// of the module root, keyed by the path segment that follows v1/.
func generatedRequestPathsByFamily(t *testing.T) map[string][]string {
	t.Helper()
	files, err := filepath.Glob("../*.go")
	if err != nil {
		t.Fatal(err)
	}

	paths := map[string][]string{}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(parsed, func(node ast.Node) bool {
			literal, ok := node.(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				return true
			}
			path, _ := strconv.Unquote(literal.Value)
			if rest, ok := strings.CutPrefix(path, "v1/"); ok {
				family, _, _ := strings.Cut(rest, "/")
				paths[family] = append(paths[family], path)
			}
			return true
		})
	}
	return paths
}

// --- bearerMiddleware ---

func TestBearerMiddlewareSetsAuthHeader(t *testing.T) {
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "test-token"})
	mw := bearerMiddleware(ts)

	req, _ := http.NewRequest("POST", "https://example.com/v1/messages", nil)
	var got string
	_, err := mw(req, func(r *http.Request) (*http.Response, error) {
		got = r.Header.Get("Authorization")
		return &http.Response{StatusCode: 200, Body: http.NoBody}, nil
	})
	if err != nil {
		t.Fatalf("middleware error: %v", err)
	}
	if got != "Bearer test-token" {
		t.Errorf("Authorization = %q, want %q", got, "Bearer test-token")
	}
}

func TestBearerMiddlewareDoesNotOverrideExistingAuth(t *testing.T) {
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "test-token"})
	mw := bearerMiddleware(ts)

	req, _ := http.NewRequest("POST", "https://example.com/v1/messages", nil)
	req.Header.Set("Authorization", "Bearer preexisting")
	var got string
	_, err := mw(req, func(r *http.Request) (*http.Response, error) {
		got = r.Header.Get("Authorization")
		return &http.Response{StatusCode: 200, Body: http.NoBody}, nil
	})
	if err != nil {
		t.Fatalf("middleware error: %v", err)
	}
	if got != "Bearer preexisting" {
		t.Errorf("Authorization = %q, want preexisting value untouched", got)
	}
}

func TestBearerMiddlewareDoesNotBufferBody(t *testing.T) {
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "test-token"})
	mw := bearerMiddleware(ts)

	// A request with a nil GetBody must reach next untouched: the bearer middleware
	// has no reason to read or reset the body (unlike SigV4).
	req, _ := http.NewRequest("POST", "https://example.com/v1/messages", http.NoBody)
	req.GetBody = nil
	_, err := mw(req, func(r *http.Request) (*http.Response, error) {
		if r.GetBody != nil {
			t.Error("bearer middleware should not set GetBody")
		}
		return &http.Response{StatusCode: 200, Body: http.NoBody}, nil
	})
	if err != nil {
		t.Fatalf("middleware error: %v", err)
	}
}
