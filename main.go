// Command homepage serves Dawson Rooney's personal site: a spacious landing
// hero plus an in-page resume/about section and a modular project index. All
// assets (templates, static files, JSON content) are embedded into the binary
// for production, so the deployable artifact is a single self-contained
// executable. Pass -dev to read those files from disk instead, which enables
// live editing without recompiling.
package main

import (
	"embed"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/dtr387/homepage/internal/site"
)

// all: so the _card.html partial (underscore-prefixed, otherwise skipped by
// embed) is included.
//go:embed all:templates
var templatesFS embed.FS

//go:embed static
var staticFS embed.FS

// Only the JSON content is embedded — other files in content/ (e.g. large
// images) are intentionally excluded from the binary.
//
//go:embed content/*.json
var contentFS embed.FS

func main() {
	dev := flag.Bool("dev", false, "read templates/static/content from disk (live editing, no rebuild)")
	addr := flag.String("addr", defaultAddr(), "address to listen on, e.g. :8080")
	flag.Parse()

	handler, err := newHandler(*dev)
	if err != nil {
		log.Fatalf("homepage: init failed: %v", err)
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	log.Printf("homepage: listening on %s (dev=%v)", *addr, *dev)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("homepage: %v", err)
	}
}

// newHandler builds the site's HTTP handler from the chosen asset source
// (embedded assets in production, on-disk in dev). It is kept separate from
// main so tests can construct the real app from the embedded assets without
// starting a server.
func newHandler(dev bool) (http.Handler, error) {
	templates, static, content := assets(dev)
	app, err := site.New(site.Options{
		Dev:       dev,
		Templates: templates,
		Static:    static,
		Content:   content,
	})
	if err != nil {
		return nil, err
	}
	return app.Routes(), nil
}

// assets returns the three filesystems the site reads from. In dev mode they
// point at the working directory so edits are picked up live; otherwise they
// are the embedded copies baked into the binary.
func assets(dev bool) (templates, static, content fs.FS) {
	if dev {
		return os.DirFS("templates"), os.DirFS("static"), os.DirFS("content")
	}
	return mustSub(templatesFS, "templates"), mustSub(staticFS, "static"), mustSub(contentFS, "content")
}

func mustSub(f fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(f, dir)
	if err != nil {
		log.Fatalf("homepage: embed sub %q: %v", dir, err)
	}
	return sub
}

// defaultAddr honors the PORT env var that most PaaS hosts (Fly, Render) inject.
func defaultAddr() string {
	if p := os.Getenv("PORT"); p != "" {
		return ":" + p
	}
	return ":8080"
}
