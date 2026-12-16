// Package site implements the homepage web application: content loading from
// JSON, HTML template rendering, and HTTP routing. It has no third-party
// dependencies — everything is Go's standard library.
package site

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"time"
)

// Options configures a Site. The three filesystems let the caller choose
// between embedded assets (production) and on-disk assets (dev/live editing).
type Options struct {
	Dev       bool
	Templates fs.FS
	Static    fs.FS
	Content   fs.FS
}

// Site holds loaded content and parsed templates, and serves HTTP requests.
type Site struct {
	opts     Options
	profile  Profile
	projects []Project
	tpls     map[string]*template.Template
}

// Profile is the "about me" / resume data, loaded from content/profile.json.
type Profile struct {
	Name       string       `json:"name"`
	Tagline    string       `json:"tagline"`
	Location   string       `json:"location"`
	Email      string       `json:"email"`
	Summary    string       `json:"summary"`
	Links      []Link       `json:"links"`
	Skills     []string     `json:"skills"`
	Experience []Experience `json:"experience"`
	Education  []Education  `json:"education"`
}

// Link is a labeled external URL (GitHub, email, etc.).
type Link struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// Experience is a single resume work entry.
type Experience struct {
	Role    string   `json:"role"`
	Org     string   `json:"org"`
	Period  string   `json:"period"`
	Details []string `json:"details"`
}

// Education is a single resume education entry.
type Education struct {
	Credential string `json:"credential"`
	Org        string `json:"org"`
	Period     string `json:"period"`
}

// Project is one linkable project in the index, loaded from
// content/projects.json. Description is the brief card blurb; About is the
// fuller detail-page text. URL is the external "actual project" destination.
type Project struct {
	Slug        string   `json:"slug"`
	Title       string   `json:"title"`
	Description string   `json:"description"` // brief card blurb
	About       string   `json:"about"`       // verbose detail-page text; falls back to Description when empty
	URL         string   `json:"url"`         // external destination; empty => the card links to the detail page instead
	Cover       string   `json:"cover"`       // optional cover image path, e.g. /static/images/foo.jpg; empty = no cover
	Repo        string   `json:"repo"`        // optional "owner/name"; identifies the GitHub repo — drives the visible GitHub link and metadata sync
	Credit      *Credit  `json:"credit"`      // optional attribution (e.g. cover art); nil = none
	Tags        []string `json:"tags"`
	Featured    bool     `json:"featured"`
}

// Credit is an attribution shown with a project (e.g. its cover art). It is
// rendered as "<Role> by <Name>" where Name links to URL.
type Credit struct {
	Role string `json:"role"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

// pageData is the value passed to every template execution.
type pageData struct {
	Nav      string // which nav item is active: "home" | "projects"
	Profile  Profile
	Projects []Project
	Featured []Project
	Project  *Project // the single project shown on a detail page; nil elsewhere
}

// New loads content, parses templates, and returns a ready Site.
func New(opts Options) (*Site, error) {
	s := &Site{opts: opts}
	if err := s.loadContent(); err != nil {
		return nil, err
	}
	if err := s.parseTemplates(); err != nil {
		return nil, err
	}
	return s, nil
}

// pages are the template files that each extend base.html.
var pages = []string{"home.html", "projects.html", "project.html", "404.html"}

func (s *Site) parseTemplates() error {
	funcs := template.FuncMap{
		"year":         func() int { return time.Now().Year() },
		"cardHref":     func(p Project) string { h, _ := primaryLink(p); return h },
		"cardExternal": func(p Project) bool { _, ext := primaryLink(p); return ext },
		"githubURL":    githubURL,
	}
	tpls := make(map[string]*template.Template, len(pages))
	for _, p := range pages {
		// _card.html defines the shared {{template "card" .}} partial used by
		// the home and projects pages.
		t, err := template.New("base.html").Funcs(funcs).ParseFS(s.opts.Templates, "base.html", "_card.html", p)
		if err != nil {
			return fmt.Errorf("parse template %q: %w", p, err)
		}
		tpls[p] = t
	}
	s.tpls = tpls
	return nil
}

// primaryLink returns a project card's whole-card destination and whether it is
// an external link. A project with an external URL links out (external=true); a
// project without one links to its own detail page (external=false). Drives the
// new-tab decision and the FR-013 fallback.
func primaryLink(p Project) (href string, external bool) {
	if p.URL != "" {
		return p.URL, true
	}
	return "/projects/" + p.Slug, false
}

// githubURL builds the public GitHub repository URL from a "owner/name" repo
// reference, or returns "" when none is set (so no GitHub link is shown).
func githubURL(repo string) string {
	if repo == "" {
		return ""
	}
	return "https://github.com/" + repo
}

// projectBySlug returns the project with the given slug, if present.
func (s *Site) projectBySlug(slug string) (*Project, bool) {
	for i := range s.projects {
		if s.projects[i].Slug == slug {
			return &s.projects[i], true
		}
	}
	return nil, false
}

func (s *Site) loadContent() error {
	if err := readJSON(s.opts.Content, "profile.json", &s.profile); err != nil {
		return err
	}
	var wrapper struct {
		Projects []Project `json:"projects"`
	}
	if err := readJSON(s.opts.Content, "projects.json", &wrapper); err != nil {
		return err
	}
	s.projects = wrapper.Projects
	return nil
}

func readJSON(fsys fs.FS, name string, dst any) error {
	b, err := fs.ReadFile(fsys, name)
	if err != nil {
		return fmt.Errorf("read %q: %w", name, err)
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("parse %q: %w", name, err)
	}
	return nil
}

func (s *Site) featured() []Project {
	var out []Project
	for _, p := range s.projects {
		if p.Featured {
			out = append(out, p)
		}
	}
	return out
}

// Routes builds the HTTP handler. Uses Go 1.22+ method+pattern routing.
func (s *Site) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.Handle("GET /static/", http.StripPrefix("/static/", s.staticHandler()))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /projects/{slug}", s.handleProjectDetail)
	mux.HandleFunc("GET /projects", s.handleProjects)
	mux.HandleFunc("GET /{$}", s.handleHome)  // exactly "/"
	mux.HandleFunc("GET /", s.handleNotFound) // everything else

	return securityHeaders(logRequests(mux))
}

func (s *Site) staticHandler() http.Handler {
	fileServer := http.FileServerFS(s.opts.Static)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.opts.Dev {
			w.Header().Set("Cache-Control", "public, max-age=3600")
		}
		fileServer.ServeHTTP(w, r)
	})
}

func (s *Site) handleHome(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "home.html", http.StatusOK, pageData{
		Nav:      "home",
		Profile:  s.profile,
		Featured: s.featured(),
	})
}

func (s *Site) handleProjects(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "projects.html", http.StatusOK, pageData{
		Nav:      "projects",
		Profile:  s.profile,
		Projects: s.projects,
	})
}

// handleProjectDetail renders a single project's verbose detail page, or the
// standard 404 page (status 404) when the slug matches no project. (FR-006/FR-014)
func (s *Site) handleProjectDetail(w http.ResponseWriter, r *http.Request) {
	p, ok := s.projectBySlug(r.PathValue("slug"))
	if !ok {
		s.handleNotFound(w, r)
		return
	}
	s.render(w, r, "project.html", http.StatusOK, pageData{
		Nav:     "projects",
		Profile: s.profile,
		Project: p,
	})
}

func (s *Site) handleNotFound(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "404.html", http.StatusNotFound, pageData{Profile: s.profile})
}

// render executes a page template into a buffer first, so a template error
// surfaces as a clean 500 rather than a half-written response. In dev mode it
// reparses templates and reloads content on every request for live editing.
func (s *Site) render(w http.ResponseWriter, _ *http.Request, page string, status int, data pageData) {
	if s.opts.Dev {
		if err := s.loadContent(); err != nil {
			log.Printf("homepage: dev reload content: %v", err)
		} else {
			// refresh the profile/projects captured in data
			data.Profile = s.profile
			if data.Nav == "projects" {
				data.Projects = s.projects
			}
			if data.Nav == "home" {
				data.Featured = s.featured()
			}
			// a detail page holds a pointer into the pre-reload slice; re-resolve
			// it by slug so dev edits to that project show immediately
			if data.Project != nil {
				if p, ok := s.projectBySlug(data.Project.Slug); ok {
					data.Project = p
				}
			}
		}
		if err := s.parseTemplates(); err != nil {
			log.Printf("homepage: dev reparse templates: %v", err)
		}
	}

	t, ok := s.tpls[page]
	if !ok {
		http.Error(w, "internal error", http.StatusInternalServerError)
		log.Printf("homepage: unknown template %q", page)
		return
	}

	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "base.html", data); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		log.Printf("homepage: render %q: %v", page, err)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

// --- middleware ---

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Printf("%s %s -> %d (%s)", r.Method, r.URL.Path, rec.status, time.Since(start).Round(time.Microsecond))
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}
