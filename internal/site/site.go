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
// content/projects.json. URL may point at a subpage or an external repo.
type Project struct {
	Slug        string   `json:"slug"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	URL         string   `json:"url"`
	Cover       string   `json:"cover"` // optional cover image path, e.g. /static/images/foo.jpg; empty = no cover
	Repo        string   `json:"repo"`  // optional "owner/name" for GitHub metadata sync
	Tags        []string `json:"tags"`
	Status      string   `json:"status"`
	Featured    bool     `json:"featured"`
}

// pageData is the value passed to every template execution.
type pageData struct {
	Nav      string // which nav item is active: "home" | "projects"
	Profile  Profile
	Projects []Project
	Featured []Project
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
var pages = []string{"home.html", "projects.html", "404.html"}

func (s *Site) parseTemplates() error {
	funcs := template.FuncMap{
		"year": func() int { return time.Now().Year() },
	}
	tpls := make(map[string]*template.Template, len(pages))
	for _, p := range pages {
		t, err := template.New("base.html").Funcs(funcs).ParseFS(s.opts.Templates, "base.html", p)
		if err != nil {
			return fmt.Errorf("parse template %q: %w", p, err)
		}
		tpls[p] = t
	}
	s.tpls = tpls
	return nil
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
