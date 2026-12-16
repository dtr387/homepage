package site

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func testSite(t *testing.T) *Site {
	t.Helper()

	templates := fstest.MapFS{
		"base.html": &fstest.MapFile{Data: []byte(
			`<!doctype html><title>{{block "title" .}}{{.Profile.Name}}{{end}}</title>` +
				`<body>{{block "content" .}}{{end}}<footer>{{year}}</footer></body>`)},
		"home.html": &fstest.MapFile{Data: []byte(
			`{{define "title"}}{{.Profile.Name}} — home{{end}}` +
				`{{define "content"}}<h1>{{.Profile.Name}}</h1><p>{{.Profile.Summary}}</p>` +
				`{{range .Featured}}<a href="{{.URL}}">{{.Title}}</a>{{end}}{{end}}`)},
		"projects.html": &fstest.MapFile{Data: []byte(
			`{{define "content"}}<div class="cards">{{range .Projects}}{{template "card" .}}{{end}}</div>{{end}}`)},
		"project.html": &fstest.MapFile{Data: []byte(
			`{{define "content"}}<h1>{{.Project.Title}}</h1>{{if githubURL .Project.Repo}}<a href="{{githubURL .Project.Repo}}">GitHub</a>{{end}}{{end}}`)},
		"_card.html": &fstest.MapFile{Data: []byte(
			`{{define "card"}}<article class="card">` +
				`<a class="card-link" href="{{cardHref .}}"{{if cardExternal .}} target="_blank" rel="noopener noreferrer"{{end}}>{{.Title}}</a>` +
				`{{if cardExternal .}}<a class="card-bubble" href="/projects/{{.Slug}}">Project page</a>{{end}}` +
				`</article>{{end}}`)},
		"404.html": &fstest.MapFile{Data: []byte(
			`{{define "content"}}<h1>Not found</h1>{{end}}`)},
	}

	content := fstest.MapFS{
		"profile.json": &fstest.MapFile{Data: []byte(
			`{"name":"Dawson","tagline":"Engineer","summary":"Hi there.","links":[],"skills":["Go"],"experience":[],"education":[]}`)},
		"projects.json": &fstest.MapFile{Data: []byte(
			`{"projects":[` +
				`{"slug":"charactermap","title":"CharacterMap","description":"d","url":"https://example.com/cm","repo":"dtr387/CharacterMap","tags":["Go"],"featured":true},` +
				`{"slug":"other","title":"Other","description":"d2","url":"https://example.com/o","tags":[],"featured":false},` +
				`{"slug":"draft","title":"Draft","description":"d3","tags":[],"featured":false}` +
				`]}`)},
	}

	s, err := New(Options{Templates: templates, Static: fstest.MapFS{}, Content: content})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return s
}

func do(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHome(t *testing.T) {
	h := testSite(t).Routes()
	rec := do(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{"Dawson", "Hi there.", "CharacterMap"} {
		if !strings.Contains(body, want) {
			t.Errorf("home body missing %q", want)
		}
	}
	// Non-featured project must NOT appear on the home page.
	if strings.Contains(body, "Other") {
		t.Errorf("home page should only show featured projects")
	}
}

func TestProjects(t *testing.T) {
	h := testSite(t).Routes()
	rec := do(t, h, "/projects")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{"CharacterMap", "Other"} {
		if !strings.Contains(body, want) {
			t.Errorf("projects body missing %q", want)
		}
	}
}

func TestHealthz(t *testing.T) {
	rec := do(t, testSite(t).Routes(), "/healthz")
	if rec.Code != http.StatusOK || rec.Body.String() != "ok" {
		t.Fatalf("healthz = %d %q", rec.Code, rec.Body.String())
	}
}

func TestNotFound(t *testing.T) {
	rec := do(t, testSite(t).Routes(), "/does-not-exist")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Not found") {
		t.Errorf("404 body missing marker")
	}
}

func TestSecurityHeaders(t *testing.T) {
	rec := do(t, testSite(t).Routes(), "/")
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q", got)
	}
}

// TestProjectDetail covers the per-project detail route: a known slug renders
// the project's detail page, and an unknown slug returns the 404 page (FR-006/FR-014).
func TestProjectDetail(t *testing.T) {
	h := testSite(t).Routes()

	rec := do(t, h, "/projects/charactermap")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /projects/charactermap = %d, want 200", rec.Code)
	}
	if body := rec.Body.String(); !strings.Contains(body, "CharacterMap") ||
		!strings.Contains(body, "https://github.com/dtr387/CharacterMap") {
		t.Errorf("detail page missing title or GitHub link: %q", body)
	}

	rec = do(t, h, "/projects/nope")
	if rec.Code != http.StatusNotFound {
		t.Errorf("GET /projects/nope = %d, want 404", rec.Code)
	}
}

// TestCardFallbackNoURL checks the FR-013 fallback at the template level: a
// project with no external URL renders a whole-card link to its own detail page
// (same tab) and shows no "Project page" bubble.
func TestCardFallbackNoURL(t *testing.T) {
	body := do(t, testSite(t).Routes(), "/projects").Body.String()
	if !strings.Contains(body, `<a class="card-link" href="/projects/draft">`) {
		t.Error("url-less project card should link same-tab to its detail page")
	}
	if strings.Contains(body, `card-bubble" href="/projects/draft"`) {
		t.Error("url-less project should not render a Project page bubble")
	}
	// an external project still opens in a new tab and has a bubble
	if !strings.Contains(body, `href="https://example.com/cm" target="_blank" rel="noopener noreferrer"`) {
		t.Error("external project card should open in a new tab")
	}
	if !strings.Contains(body, `card-bubble" href="/projects/charactermap"`) {
		t.Error("external project should render a Project page bubble")
	}
}

// TestPrimaryLink checks the whole-card destination logic: an external project
// links out; a project with no URL falls back to its own detail page (FR-013).
func TestPrimaryLink(t *testing.T) {
	if href, ext := primaryLink(Project{Slug: "cm", URL: "https://example.com/cm"}); href != "https://example.com/cm" || !ext {
		t.Errorf("external: got (%q, %v), want (\"https://example.com/cm\", true)", href, ext)
	}
	if href, ext := primaryLink(Project{Slug: "cm"}); href != "/projects/cm" || ext {
		t.Errorf("fallback: got (%q, %v), want (\"/projects/cm\", false)", href, ext)
	}
}

// TestGithubURL checks the repo→URL helper, including the empty (no repo) case.
func TestGithubURL(t *testing.T) {
	if got := githubURL("dtr387/CharacterMap"); got != "https://github.com/dtr387/CharacterMap" {
		t.Errorf("githubURL = %q", got)
	}
	if got := githubURL(""); got != "" {
		t.Errorf("githubURL(\"\") = %q, want empty", got)
	}
}

func TestRejectsUnknownFields(t *testing.T) {
	content := fstest.MapFS{
		"profile.json":  &fstest.MapFile{Data: []byte(`{"name":"x","bogus":true}`)},
		"projects.json": &fstest.MapFile{Data: []byte(`{"projects":[]}`)},
	}
	err := readJSON(content, "profile.json", &Profile{})
	if err == nil {
		t.Fatal("expected error for unknown field, got nil")
	}
}

var _ fs.FS = fstest.MapFS{}
