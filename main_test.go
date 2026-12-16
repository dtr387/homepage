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
		`<a class="card-link" href=`, // featured cards are whole-card (stretched) links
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

// TestEmbeddedProjectCards checks the standardized card on /projects: whole-card
// stretched link opening the external destination in a new tab, the "project
// page" bubble to the detail page, the GitHub chip for the code project, covers
// shown, no "Active" badge, and the cover assets served.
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

	// Cards are an <article> with a stretched primary link (no nested <a>).
	if !strings.Contains(body, `<article class="card">`) {
		t.Error("project cards are not rendered as standardized <article> cards")
	}
	if !strings.Contains(body, `class="card-link" href="https://www.royalroad.com/fiction/156542/child-of-light"`) {
		t.Error("Child of Light whole-card link missing")
	}
	// external card links open in a new tab, safely
	if !strings.Contains(body, `rel="noopener noreferrer"`) {
		t.Error("external links should carry rel=\"noopener noreferrer\"")
	}
	// The "project page" bubble opens each project's detail page.
	for _, slug := range []string{"charactermap", "child-of-light"} {
		if !strings.Contains(body, `<a class="card-bubble" href="/projects/`+slug+`">`) {
			t.Errorf("project page bubble for %q missing", slug)
		}
	}
	// Code project shows a GitHub chip; no "Active" status anywhere.
	if !strings.Contains(body, `class="chip chip-github" href="https://github.com/dtr387/CharacterMap"`) {
		t.Error("CharacterMap GitHub chip missing")
	}
	if strings.Contains(body, "status-active") {
		t.Error("the removed Active status badge is still present")
	}
	// Both covers present.
	if n := strings.Count(body, "card-cover"); n != 2 {
		t.Errorf("want exactly 2 cover images on /projects, got %d", n)
	}

	// The cover assets are served by the static handler from the embedded build.
	for _, asset := range []string{
		"/static/images/child-of-light.jpg",
		"/static/images/charactermap.jpg",
	} {
		recA := httptest.NewRecorder()
		h.ServeHTTP(recA, httptest.NewRequest(http.MethodGet, asset, nil))
		if recA.Code != http.StatusOK {
			t.Errorf("GET %s = %d, want 200", asset, recA.Code)
		}
		if ct := recA.Header().Get("Content-Type"); !strings.Contains(ct, "image/jpeg") {
			t.Errorf("%s content-type = %q, want image/jpeg", asset, ct)
		}
	}
}

// TestEmbeddedProjectDetail covers the detail route: each project's page renders
// with its verbose text and a back link; an unknown slug returns 404.
func TestEmbeddedProjectDetail(t *testing.T) {
	h, err := newHandler(false)
	if err != nil {
		t.Fatalf("newHandler: %v", err)
	}

	cm := getBody(t, h, "/projects/charactermap")
	if cm.Code != http.StatusOK {
		t.Fatalf("GET /projects/charactermap = %d, want 200", cm.Code)
	}
	for _, want := range []string{
		"CharacterMap",
		"Built with React, Three.js, and TypeScript.", // the verbose About text
		`class="back-link" href="/projects"`,          // back link (scoped, not the nav link)
		"https://github.com/dtr387/CharacterMap",      // GitHub link
	} {
		if !strings.Contains(cm.body, want) {
			t.Errorf("charactermap detail missing %q", want)
		}
	}

	col := getBody(t, h, "/projects/child-of-light")
	if col.Code != http.StatusOK {
		t.Fatalf("GET /projects/child-of-light = %d, want 200", col.Code)
	}
	for _, want := range []string{
		"releases a dark god",                       // from the owner's synopsis
		"Cover art by",                              // credit label
		`href="https://x.com/xanthua"`,              // xanthua link
	} {
		if !strings.Contains(col.body, want) {
			t.Errorf("child-of-light detail missing %q", want)
		}
	}

	nf := getBody(t, h, "/projects/nope")
	if nf.Code != http.StatusNotFound {
		t.Errorf("GET /projects/nope = %d, want 404", nf.Code)
	}
}

// TestEmbeddedTagsAndContent checks the tag/content changes: Child of Light's
// new tags (and not the old ones), no GitHub link on the fiction, and the
// GitHub link present for the code project.
func TestEmbeddedTagsAndContent(t *testing.T) {
	h, err := newHandler(false)
	if err != nil {
		t.Fatalf("newHandler: %v", err)
	}
	col := getBody(t, h, "/projects/child-of-light")

	for _, want := range []string{"Sci-fi", "Action", "Adventure", "Female Lead"} {
		if !strings.Contains(col.body, want) {
			t.Errorf("child-of-light missing tag %q", want)
		}
	}
	for _, gone := range []string{">Fiction<", ">Royal Road<"} {
		if strings.Contains(col.body, gone) {
			t.Errorf("child-of-light still shows retired tag %q", gone)
		}
	}
	// A non-code project shows no project GitHub link (chip or button). The
	// site-wide nav GitHub profile link is unclassed, so "-github" is unique to
	// a project's own GitHub control.
	if strings.Contains(col.body, "-github") {
		t.Error("child-of-light (non-code) should have no project GitHub link")
	}
}

// bodyRecorder bundles an HTTP status with the response body for brevity.
type bodyRecorder struct {
	Code int
	body string
}

// getBody issues a GET and returns the status + body.
func getBody(t *testing.T, h http.Handler, path string) bodyRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return bodyRecorder{Code: rec.Code, body: rec.Body.String()}
}
