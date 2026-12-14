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
