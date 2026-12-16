# Phase 1 Contract: HTTP routes

The site exposes HTML routes via Go 1.22 `ServeMux` method+pattern routing. This feature
adds one route and changes the markup of two existing ones. All responses are
server-rendered HTML with the existing security headers (`X-Content-Type-Options: nosniff`,
`X-Frame-Options: DENY`, `Referrer-Policy: strict-origin-when-cross-origin`).

## Existing routes (behavior changes noted)

### `GET /` (home)
- 200, renders `home.html`. Featured projects now render through the **shared standardized
  card** component. No "Active" badge. Whole card → external destination (new tab); bubble →
  `/projects/{slug}`.

### `GET /projects` (index)
- 200, renders `projects.html`. All project cards use the shared standardized card: uniform
  size, cover left, title + brief blurb + plain tags right, GitHub chip for code projects,
  a "project page" bubble, no "Active" badge.
- Card activation (including the image) → the project's external destination in a **new
  tab**; the bubble → the detail page in the **same tab**; the two never both fire.

### `GET /static/...`
- Unchanged (embedded static file server; `Cache-Control: public, max-age=3600` in prod).

### `GET /healthz`
- Unchanged (`200 "ok"`).

## New route

### `GET /projects/{slug}` (project detail) — NEW
- **Purpose**: the verbose per-project page reached via the card bubble.
- **200** when `{slug}` matches a project: renders `project.html` with that project —
  title, cover, full `about` text, plain tags, a link to the live project (external, new
  tab) when `url` is set, a GitHub link (external, new tab) when `repo` is set, the cover
  credit (e.g. "Cover art by xanthua", external, new tab) when `credit` is set, and a
  "← Projects" link back to `/projects` (same tab).
- **404** when `{slug}` matches no project: renders the standard `404.html` with status
  `404` (FR-014).
- `Nav` = "projects" so the Projects nav item is marked current.

## Routing precedence

```
GET /static/            -> static file server
GET /healthz            -> health check
GET /projects/{slug}    -> handleProjectDetail   (NEW; more specific than /projects)
GET /projects           -> handleProjects        (exact "/projects")
GET /{$}                -> handleHome             (exact "/")
GET /                   -> handleNotFound         (catch-all 404)
```

`/projects/` (trailing slash, empty slug) does not match `{slug}` and falls through to the
catch-all → 404. Non-GET methods to these paths get ServeMux's default 405/404 behavior
(unchanged).

## Link behavior contract (applies to card + detail)

| Link | Destination | Target | rel |
|------|-------------|--------|-----|
| Card primary (whole card + image) | external `url`, else `/projects/{slug}` | `_blank` only when external | `noopener noreferrer` when external |
| Card bubble "project page" | `/projects/{slug}` | same tab | — |
| GitHub chip | `https://github.com/{repo}` | `_blank` | `noopener noreferrer` |
| Live-project link (detail) | external `url` | `_blank` | `noopener noreferrer` |
| Cover credit (detail) | `credit.url` | `_blank` | `noopener noreferrer` |
| Back to projects (detail) | `/projects` | same tab | — |

**Accessibility**: the card primary link carries an `aria-label` of the project title; the
bubble and GitHub chip have their own visible/labelled text; no `<a>` is nested inside
another `<a>` (sibling links in one positioned container via the stretched-link pattern).
