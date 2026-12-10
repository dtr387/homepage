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
			`{{define "content"}}{{range .Projects}}<article>{{.Title}}</article>{{end}}{{end}}`)},
		"404.html": &fstest.MapFile{Data: []byte(
			`{{define "content"}}<h1>Not found</h1>{{end}}`)},
	}

	content := fstest.MapFS{
		"profile.json": &fstest.MapFile{Data: []byte(
			`{"name":"Dawson","tagline":"Engineer","summary":"Hi there.","links":[],"skills":["Go"],"experience":[],"education":[]}`)},
		"projects.json": &fstest.MapFile{Data: []byte(
			`{"projects":[` +
				`{"slug":"charactermap","title":"CharacterMap","description":"d","url":"https://example.com/cm","repo":"dtr387/CharacterMap","tags":["Go"],"status":"active","featured":true},` +
				`{"slug":"other","title":"Other","description":"d2","url":"https://example.com/o","tags":[],"status":"active","featured":false}` +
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
