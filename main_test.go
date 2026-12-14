package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestEmbeddedHomeRenders builds the real app from the embedded templates and
// content and checks that the home page renders the identity brief, exposes the
// #about anchor, shows the real resume content, and carries no placeholder text.
func TestEmbeddedHomeRenders(t *testing.T) {
	h, err := newHandler(false)
	if err != nil {
		t.Fatalf("newHandler: %v", err)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	body := rec.Body.String()

	for _, want := range []string{
		"Dawson Rooney",
		"author, game designer, software developer",
		`id="about"`,
		"Cryptograph Studios",
		"University of Kansas",
		`<a class="card" href=`, // featured cards are whole-card links
	} {
		if !strings.Contains(body, want) {
			t.Errorf("home page missing %q", want)
		}
	}
	if strings.Contains(body, "TODO") {
		t.Errorf("home page contains placeholder TODO text")
	}
}

// TestEmbeddedStatic confirms the embedded static file route serves CSS.
func TestEmbeddedStatic(t *testing.T) {
	h, err := newHandler(false)
	if err != nil {
		t.Fatalf("newHandler: %v", err)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/static/css/style.css", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /static/css/style.css = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/css") {
		t.Errorf("content-type = %q, want to contain text/css", ct)
	}
}

// TestEmbeddedHealthz confirms the health endpoint works from the embedded build.
func TestEmbeddedHealthz(t *testing.T) {
	h, err := newHandler(false)
	if err != nil {
		t.Fatalf("newHandler: %v", err)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "ok" {
		t.Fatalf("GET /healthz = %d %q, want 200 \"ok\"", rec.Code, rec.Body.String())
	}
}

// TestEmbeddedProjectCards checks the whole-card-link + cover-image behavior:
// cards are single links, the Child of Light card shows its cover and links to
// Royal Road, the coverless CharacterMap card has no cover image, the removed
// repo sub-link is gone, and the cover asset is served.
func TestEmbeddedProjectCards(t *testing.T) {
	h, err := newHandler(false)
	if err != nil {
		t.Fatalf("newHandler: %v", err)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/projects", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /projects = %d, want 200", rec.Code)
	}
	body := rec.Body.String()

	if !strings.Contains(body, `<a class="card" href=`) {
		t.Error("project cards are not rendered as single links")
	}
	if !strings.Contains(body, `href="https://www.royalroad.com/fiction/156542/child-of-light"`) {
		t.Error("Child of Light card link missing")
	}
	if !strings.Contains(body, `class="card-cover" src="/static/images/child-of-light.jpg"`) {
		t.Error("Child of Light cover image missing")
	}
	// Only Child of Light has a cover; CharacterMap must stay coverless.
	if n := strings.Count(body, "card-cover"); n != 1 {
		t.Errorf("want exactly 1 cover image on /projects, got %d", n)
	}
	// The old private-repo sub-link must be gone (no nested link in the card).
	if strings.Contains(body, "github.com/dtr387/CharacterMap") {
		t.Error("repo sub-link should have been removed")
	}

	// The cover asset is served by the static handler from the embedded build.
	recA := httptest.NewRecorder()
	h.ServeHTTP(recA, httptest.NewRequest(http.MethodGet, "/static/images/child-of-light.jpg", nil))
	if recA.Code != http.StatusOK {
		t.Errorf("GET cover asset = %d, want 200", recA.Code)
	}
	if ct := recA.Header().Get("Content-Type"); !strings.Contains(ct, "image/jpeg") {
		t.Errorf("cover content-type = %q, want image/jpeg", ct)
	}
}
