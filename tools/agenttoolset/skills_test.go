package agenttoolset

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"context"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	anthropic "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/securefs"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/stretchr/testify/require"
)

func zipBytes(t *testing.T, entries map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range entries {
		header := &zip.FileHeader{Name: name}
		header.SetMode(0o644)
		switch filepath.Ext(name) {
		case ".sh":
			header.SetMode(0o755)
		case ".link":
			header.SetMode(fs.ModeSymlink | 0o777)
		}
		w, err := zw.CreateHeader(header)
		require.NoError(t, err)
		_, err = w.Write([]byte(body))
		require.NoError(t, err)
	}
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

// SetupSkills must apply the request options it is given (the environment key,
// for self-hosted callers) to its API calls. The skill endpoints are
// environment-scoped: if the per-call options are dropped the request falls
// back to the client's default credentials and fails. This guards the
// regression where SetupSkills ignored its opts and skills were silently never
// downloaded under ANTHROPIC_ENVIRONMENT_KEY.
//
// The caller fetches the session and hands the snapshot in — SetupSkills never
// looks it up — so the skill version get and download are its only requests.
func TestSetupSkills_AppliesRequestOptions(t *testing.T) {
	var mu sync.Mutex
	var skillAuth []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		record := func() {
			mu.Lock()
			defer mu.Unlock()
			skillAuth = append(skillAuth, r.Header.Get("Authorization"))
		}
		switch r.URL.Path {
		case "/v1/sessions/sess_x":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"agent":{"skills":[{"skill_id":"skill_1","version":"1"}]}}`))
		case "/v1/skills/skill_1/versions/1":
			record()
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"1","name":"demo"}`))
		case "/v1/skills/skill_1/versions/1/content":
			record()
			_, _ = w.Write(zipBytes(t, map[string]string{"SKILL.md": "hello"}))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := anthropic.NewClient(
		option.WithBaseURL(srv.URL),
		option.WithAPIKey("client-default-key"),
		option.WithMaxRetries(0),
	)
	session, err := client.Beta.Sessions.Get(context.Background(), "sess_x", anthropic.BetaSessionGetParams{})
	if err != nil {
		t.Fatalf("session lookup returned error: %v", err)
	}

	workdir := t.TempDir()
	env := &AgentToolContext{Workdir: workdir}
	if err := env.SetupSkillsFromSession(context.Background(), client, session,
		option.WithAuthToken("env-key-xyz")); err != nil {
		t.Fatalf("SetupSkills returned error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	want := []string{"Bearer env-key-xyz", "Bearer env-key-xyz"}
	if !slices.Equal(skillAuth, want) {
		t.Errorf("skill request Authorization = %q, want %q (per-call options were dropped)", skillAuth, want)
	}
	// A silently skipped skill would leave the same empty workdir as a dropped
	// option, so assert the download actually landed.
	if _, err := os.Stat(filepath.Join(workdir, "skills", "demo", "SKILL.md")); err != nil {
		t.Errorf("skill was not extracted: %v", err)
	}
}

// Cleanup must remove only the skill directories the setup itself downloaded.
// The skills dir is inside the caller's workdir; skills the caller placed
// there by hand are its content, not ours to delete.
func TestCleanup_RemovesOnlyDownloadedSkills(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/skills/skill_1/versions/1":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"1","name":"demo"}`))
		case "/v1/skills/skill_1/versions/1/content":
			_, _ = w.Write(zipBytes(t, map[string]string{"SKILL.md": "hello"}))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	client := anthropic.NewClient(option.WithBaseURL(srv.URL), option.WithAPIKey("k"), option.WithMaxRetries(0))

	workdir := t.TempDir()
	preSeeded := filepath.Join(workdir, "skills", "my-local-skill")
	if err := os.MkdirAll(preSeeded, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(preSeeded, "file.md"), []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}

	var session anthropic.BetaManagedAgentsSession
	if err := session.UnmarshalJSON([]byte(`{"agent":{"skills":[{"skill_id":"skill_1","version":"1"}]}}`)); err != nil {
		t.Fatal(err)
	}
	env := &AgentToolContext{Workdir: workdir}
	if err := env.SetupSkillsFromSession(context.Background(), client, &session); err != nil {
		t.Fatalf("SetupSkillsFromSession returned error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(workdir, "skills", "demo", "SKILL.md")); err != nil {
		t.Fatalf("skill was not extracted: %v", err)
	}

	if err := env.Cleanup(); err != nil {
		t.Fatalf("Cleanup returned error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(preSeeded, "file.md")); err != nil {
		t.Errorf("Cleanup deleted the caller's own skill: %v", err)
	}
	if _, err := os.Stat(filepath.Join(workdir, "skills", "demo")); !os.IsNotExist(err) {
		t.Errorf("Cleanup left the downloaded skill behind (stat err = %v)", err)
	}
}

// A session with no skills downloads nothing, so Cleanup has nothing to remove
// — caller-placed content under {Workdir}/skills is untouched.
func TestCleanup_NoDownloadsIsANoOp(t *testing.T) {
	workdir := t.TempDir()
	preSeeded := filepath.Join(workdir, "skills", "my-local-skill")
	if err := os.MkdirAll(preSeeded, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(preSeeded, "file.md"), []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}

	client := anthropic.NewClient(option.WithAPIKey("k"), option.WithMaxRetries(0))
	var session anthropic.BetaManagedAgentsSession
	if err := session.UnmarshalJSON([]byte(`{"agent":{"skills":[]}}`)); err != nil {
		t.Fatal(err)
	}
	env := &AgentToolContext{Workdir: workdir}
	if err := env.SetupSkillsFromSession(context.Background(), client, &session); err != nil {
		t.Fatalf("SetupSkillsFromSession returned error: %v", err)
	}
	if err := env.Cleanup(); err != nil {
		t.Fatalf("Cleanup returned error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(preSeeded, "file.md")); err != nil {
		t.Errorf("Cleanup deleted the caller's own skill: %v", err)
	}
}

// The configured skill version may be the alias "latest", which only the
// version retrieve endpoint resolves: SetupSkills retrieves by the configured
// version and downloads by the concrete id that came back.
func TestSetupSkills_DownloadsByResolvedVersionID(t *testing.T) {
	var mu sync.Mutex
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.Path)
		mu.Unlock()
		switch r.URL.Path {
		case "/v1/skills/skill_1/versions/latest":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"skillver_123","name":"demo"}`))
		case "/v1/skills/skill_1/versions/skillver_123/content":
			_, _ = w.Write(zipBytes(t, map[string]string{"SKILL.md": "hello"}))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	client := anthropic.NewClient(option.WithBaseURL(srv.URL), option.WithAPIKey("k"), option.WithMaxRetries(0))

	var session anthropic.BetaManagedAgentsSession
	if err := session.UnmarshalJSON([]byte(`{"agent":{"skills":[{"skill_id":"skill_1","version":"latest"}]}}`)); err != nil {
		t.Fatal(err)
	}
	workdir := t.TempDir()
	env := &AgentToolContext{Workdir: workdir}
	if err := env.SetupSkillsFromSession(context.Background(), client, &session); err != nil {
		t.Fatalf("SetupSkillsFromSession returned error: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	want := []string{"/v1/skills/skill_1/versions/latest", "/v1/skills/skill_1/versions/skillver_123/content"}
	if !slices.Equal(paths, want) {
		t.Errorf("requests = %q, want %q", paths, want)
	}
	if _, err := os.Stat(filepath.Join(workdir, "skills", "demo", "SKILL.md")); err != nil {
		t.Errorf("skill was not extracted: %v", err)
	}
}

// SetupSkills is the back-compat entry point for callers that hold only a
// session id: it fetches the session, applying the same per-call options as the
// skill requests (the session endpoint is environment-scoped too), and then
// does exactly what SetupSkills does.
func TestSetupSkills_FetchesTheSessionWithTheSameOptions(t *testing.T) {
	var mu sync.Mutex
	var auth []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		auth = append(auth, r.URL.Path+" "+r.Header.Get("Authorization"))
		mu.Unlock()
		switch r.URL.Path {
		case "/v1/sessions/sess_x":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"agent":{"skills":[{"skill_id":"skill_1","version":"1"}]}}`))
		case "/v1/skills/skill_1/versions/1":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"1","name":"demo"}`))
		case "/v1/skills/skill_1/versions/1/content":
			_, _ = w.Write(zipBytes(t, map[string]string{"SKILL.md": "hello"}))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := anthropic.NewClient(
		option.WithBaseURL(srv.URL),
		option.WithAPIKey("client-default-key"),
		option.WithMaxRetries(0),
	)
	workdir := t.TempDir()
	env := &AgentToolContext{Workdir: workdir}
	if err := env.SetupSkills(context.Background(), client, "sess_x",
		option.WithAuthToken("env-key-xyz")); err != nil {
		t.Fatalf("SetupSkills returned error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	// The extra session fetch this entry point costs, then the same two skill
	// requests SetupSkills makes — all three carrying the caller's credential.
	want := []string{
		"/v1/sessions/sess_x Bearer env-key-xyz",
		"/v1/skills/skill_1/versions/1 Bearer env-key-xyz",
		"/v1/skills/skill_1/versions/1/content Bearer env-key-xyz",
	}
	if !slices.Equal(auth, want) {
		t.Errorf("requests = %q, want %q", auth, want)
	}
	if _, err := os.Stat(filepath.Join(workdir, "skills", "demo", "SKILL.md")); err != nil {
		t.Errorf("skill was not extracted: %v", err)
	}
}

func TestSetupSkills_DirectoryIsReplacedByTheFirstSkillThatCanBeExtracted(t *testing.T) {
	var session anthropic.BetaManagedAgentsSession
	require.NoError(t, session.UnmarshalJSON([]byte(`{"agent":{"skills":[{"skill_id":"first","version":"1"},{"skill_id":"second","version":"1"}]}}`)))
	for name, c := range map[string]struct {
		earlier                          string
		broken, afterSetup, afterCleanup []string
	}{
		"first is kept":     {"demo/earlier", nil, []string{"demo", "demo/first"}, nil},
		"second is kept":    {"demo/earlier", []string{"first"}, []string{"demo", "demo/second"}, nil},
		"earlier is kept":   {"demo/earlier", []string{"first", "second"}, []string{"demo", "demo/earlier"}, []string{"demo"}},
		"no folder is made": {"", []string{"first", "second"}, nil, nil},
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch id := strings.Split(r.URL.Path, "/")[3]; {
				case !strings.HasSuffix(r.URL.Path, "/content"):
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{"id":"1","name":"demo"}`))
				case slices.Contains(c.broken, id):
					_, _ = w.Write([]byte("broken"))
				default:
					_, _ = w.Write(zipBytes(t, map[string]string{id: ""}))
				}
			}))
			defer srv.Close()
			client := anthropic.NewClient(option.WithBaseURL(srv.URL), option.WithAPIKey("k"), option.WithMaxRetries(0))
			env := &AgentToolContext{Workdir: t.TempDir()}
			require.NoError(t, os.MkdirAll(filepath.Join(env.Workdir, "skills", c.earlier), 0o700))
			skills := os.DirFS(filepath.Join(env.Workdir, "skills"))

			require.NoError(t, env.SetupSkillsFromSession(t.Context(), client, &session))
			folders, _ := fs.Glob(skills, "*")
			files, _ := fs.Glob(skills, "*/*")
			require.NoError(t, env.Cleanup())
			afterCleanup, _ := fs.Glob(skills, "*")

			require.Equal(t, c.afterSetup, slices.Concat(folders, files))
			require.Equal(t, c.afterCleanup, afterCleanup)
		})
	}
}

func TestInstallSkill(t *testing.T) {
	for name, c := range map[string]struct {
		archive map[string]string
		want    []string
	}{
		"flat":             {map[string]string{"SKILL.md": "", "d/x": ""}, []string{"SKILL.md", "d", "d/x"}},
		"wrapped":          {map[string]string{"pdf/SKILL.md": "", "pdf/d/x": ""}, []string{"SKILL.md", "d", "d/x"}},
		"dot wrapped":      {map[string]string{"./pdf/SKILL.md": "", "./pdf/d/x": ""}, []string{"SKILL.md", "d", "d/x"}},
		"two roots":        {map[string]string{"a/x": "", "b/y": ""}, []string{"a", "b", "a/x", "b/y"}},
		"links":            {map[string]string{"SKILL.md": "", "passwd.link": "/etc/passwd"}, []string{"SKILL.md"}},
		"parent directory": {map[string]string{"SKILL.md": "", "d/../x": ""}, []string{"old"}},
		"backslashes":      {map[string]string{"SKILL.md": "", `..\..\x`: ""}, []string{"old"}},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.MkdirAll(filepath.Join(dir, "demo", "old"), 0o700))
			trusted, err := securefs.Trust(dir)
			require.NoError(t, err)

			err = installSkill(securefs.RootAt(trusted, securefs.OwnerOnly), "demo", zipBytes(t, c.archive))

			require.Equal(t, slices.Equal(c.want, []string{"old"}), err != nil, err)
			top, _ := fs.Glob(os.DirFS(dir), "demo/*")
			below, _ := fs.Glob(os.DirFS(dir), "demo/*/*")
			var got []string
			for _, path := range slices.Concat(top, below) {
				got = append(got, strings.TrimPrefix(path, "demo/"))
			}
			require.Equal(t, c.want, got)
			entries, err := os.ReadDir(dir)
			require.NoError(t, err)
			require.Len(t, entries, 1)
		})
	}
}

func TestInstallSkillRefusesAnArchiveThatIsNoZipOrHasAFileTwice(t *testing.T) {
	var tarred, twice bytes.Buffer
	tw := tar.NewWriter(&tarred)
	require.NoError(t, tw.WriteHeader(&tar.Header{Name: "SKILL.md", Mode: 0o644}))
	require.NoError(t, tw.Close())
	zw := zip.NewWriter(&twice)
	for range 2 {
		_, err := zw.Create("SKILL.md")
		require.NoError(t, err)
	}
	require.NoError(t, zw.Close())
	for name, archive := range map[string][]byte{"tar": tarred.Bytes(), "twice": twice.Bytes()} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.MkdirAll(filepath.Join(dir, "demo", "old"), 0o700))
			trusted, err := securefs.Trust(dir)
			require.NoError(t, err)

			require.Error(t, installSkill(securefs.RootAt(trusted, securefs.OwnerOnly), "demo", archive))

			require.DirExists(t, filepath.Join(dir, "demo", "old"))
			entries, err := os.ReadDir(dir)
			require.NoError(t, err)
			require.Len(t, entries, 1)
		})
	}
}

func TestInstallSkillKeepsTheExecutableBit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix permission bits")
	}
	dir := t.TempDir()
	trusted, err := securefs.Trust(dir)
	require.NoError(t, err)

	require.NoError(t, installSkill(securefs.RootAt(trusted, securefs.OwnerOnly), "demo", zipBytes(t, map[string]string{"run.sh": "", "x": ""})))

	for name, mode := range map[string]fs.FileMode{"run.sh": 0o700, "x": 0o600} {
		info, err := os.Stat(filepath.Join(dir, "demo", name))
		require.NoError(t, err)
		require.Equal(t, mode, info.Mode())
	}
}

func TestSkillsWithSubagentsTracksTheGeneratedTypes(t *testing.T) {
	read := []string{
		".Multiagent<Coordinator|Multiagent20261001>.Agents<Advisor|Agent>.Skills",
		".Multiagent<Coordinator|Multiagent20261001>.Subagents<Disabled|Enabled>.PredefinedAgents.Skills",
		".Multiagent<Coordinator|Multiagent20261001>.Workflows<Disabled|Enabled>.PredefinedAgents.Skills",
		".Skills",
	}

	var generated []string
	var walk func(typ reflect.Type, path string, parents []reflect.Type)
	walk = func(typ reflect.Type, path string, parents []reflect.Type) {
		for slices.Contains([]reflect.Kind{reflect.Slice, reflect.Map, reflect.Pointer}, typ.Kind()) {
			typ = typ.Elem()
		}
		if typ.Kind() != reflect.Struct || slices.Contains(parents, typ) {
			return
		}
		var variants []string
		for i := range typ.NumMethod() {
			if variant, ok := strings.CutPrefix(typ.Method(i).Name, "As"); ok && variant != "Any" {
				variants = append(variants, variant)
			}
		}
		if len(variants) > 0 {
			path += "<" + strings.Join(variants, "|") + ">"
		}
		for _, field := range reflect.VisibleFields(typ) {
			isSetting := field.Type.Name() == "BetaManagedAgentsMCPSkillsUnion"
			if strings.Contains(field.Name, "Skill") && !isSetting {
				generated = append(generated, path+"."+field.Name)
			} else if field.Tag.Get("json") != "-" {
				walk(field.Type, path+"."+field.Name, append(slices.Clip(parents), typ))
			}
		}
	}
	walk(reflect.TypeFor[anthropic.BetaManagedAgentsSessionAgent](), "", nil)

	slices.Sort(generated)
	if !slices.Equal(generated, read) {
		t.Errorf("update skillsWithSubagents and this test: a session's agent has skills in %v, and it reads %v", generated, read)
	}
}
