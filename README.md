# homepage

My personal website: a resume / about-me page plus a modular index of projects
that links out to live subpages and GitHub repos. Written in Go (the web
server) with Python tooling for content management.

## How it works

- A single Go binary serves everything. Templates, CSS, and content are
  **embedded** into the binary with `go:embed`, so deploying is just shipping
  one executable (or a tiny container).
- Content is data, not code. The site reads two JSON files:
  - [`content/profile.json`](content/profile.json) — your resume / about-me.
  - [`content/projects.json`](content/projects.json) — the projects to link.
- **Adding a project = edit `projects.json` (or run the Python tool) + redeploy.**
  No template or Go changes needed.

```
main.go                 entry point: flags, embedding, HTTP server
internal/site/          content loading, templates, routing, middleware (Go)
content/*.json          the editable content  ← you change these
templates/*.html        html/template views (base + home + projects + 404)
static/css/style.css    responsive styling, light + dark
tools/*.py              Python: validate, add_project, sync_github
Dockerfile              multi-stage build → distroless image
fly.toml / render.yaml  deploy configs
```

## Run locally

```bash
# production mode (serves the embedded assets)
go run .

# dev mode — reads content/templates/static from disk, so edits show on reload
go run . -dev
```

Then open http://localhost:8080. Override the port with `-addr :3000` or the
`PORT` env var.

```bash
go test ./...        # run the tests
go build -o homepage # produce the binary
```

## Editing content

1. **About me / resume:** edit [`content/profile.json`](content/profile.json).
   Replace the `TODO:` placeholders.
2. **Projects:** edit [`content/projects.json`](content/projects.json), or:

```bash
python3 tools/add_project.py --title "Project Words" \
    --description "A word game." \
    --url https://github.com/dtr387/words --repo dtr387/words \
    --tags Go,Python --featured

python3 tools/add_project.py          # interactive prompt
python3 tools/validate.py             # check everything parses & is complete
python3 tools/sync_github.py          # show live GitHub metadata for repos
python3 tools/sync_github.py --write  # backfill empty description/tags
```

The Python tools use the standard library only — no `pip install` needed.

## Project fields

Each entry in `projects.json`:

| field         | required | notes                                            |
|---------------|----------|--------------------------------------------------|
| `slug`        | ✓        | unique id                                        |
| `title`       | ✓        | shown as the card heading                        |
| `description` | ✓        | one or two sentences                             |
| `url`         | ✓        | where the card links (subpage or repo)           |
| `repo`        |          | `owner/name` — enables GitHub metadata sync      |
| `tags`        |          | list of strings                                  |
| `status`      |          | e.g. `active`                                    |
| `featured`    |          | `true` surfaces it on the home page              |

## Deploy

The repo builds to a container via the `Dockerfile`. Two easy, low/no-cost
hosts (pick one):

### Fly.io
```bash
fly launch      # creates the app, confirms region, uses fly.toml
fly deploy      # ship updates (run this after editing content)
```

### Render
Connect the repo in the Render dashboard (Docker runtime) or use the
`render.yaml` Blueprint. `autoDeploy` ships on every push to the default branch.

## Custom domain

Once it's live on the host's subdomain, attach a domain:

- Register one (Cloudflare Registrar is at-cost with free DNS; Namecheap/Porkbun
  are also fine).
- Add the domain in the host dashboard (`fly certs add yourdomain.com`, or
  Render's Custom Domains) and point DNS at the target it gives you.
- TLS certificates are issued automatically by both hosts.

## Adding a new subpage project

Two paths, both modular:

1. **External/standalone project** (like CharacterMap): deploy it on its own and
   add a card pointing at its URL — nothing else to do here.
2. **Served under this site** (e.g. `/projects/foo`): add a route and handler in
   `internal/site/site.go` and a template; the existing structure is built to
   grow this way.
