# Phase 1 Data Model: Standardized project cards & detail pages

Content stays file-based in `content/projects.json`, decoded into Go structs in
`internal/site/site.go` with `DisallowUnknownFields` (so the JSON schema and the struct must
stay in lockstep, and `tools/_content.py` `PROJECT_FIELDS` must match).

## Entity: Project (changed)

| Field | JSON key | Type | Required | Notes / change |
|-------|----------|------|----------|----------------|
| Slug | `slug` | string | yes | Stable id; also the detail-page address segment (`/projects/{slug}`). Must be URL-safe and unique. |
| Title | `title` | string | yes | Unchanged. |
| Description | `description` | string | yes | **Now explicitly the brief card blurb** (meaning preserved). Kept short; clamped on the card. |
| About | `about` | string | no | **NEW.** Verbose detail-page text (plain text, auto-escaped). Falls back to `description` when empty. |
| URL | `url` | string | no | External "actual project" destination (live site / Royal Road). Opens in a new tab. When empty, the card links to the detail page instead (FR-013). |
| Cover | `cover` | string | no | Unchanged; `/static/images/...`. Used as-is (Principle VI). |
| Repo | `repo` | string | no | `"owner/name"`. **Purpose broadened:** identifies the GitHub repo AND drives the visible GitHub link (`https://github.com/{repo}`). Presence ⇒ "code project" ⇒ GitHub chip shown (FR-010). |
| Credit | `credit` | object | no | **NEW.** Cover-art/attribution credit: `{ role, name, url }`. Rendered "`{role} by `[`{name}`]`({url})`". For Child of Light: `{ "role": "Cover art", "name": "xanthua", "url": "https://x.com/xanthua" }`. |
| Tags | `tags` | []string | no | Plain descriptive labels. CharacterMap: `["TypeScript","React","Three.js"]`; Child of Light: `["Sci-fi","Action","Adventure","Female Lead"]`. |
| Featured | `featured` | bool | no | Unchanged; drives the home-page featured section. |
| ~~Status~~ | ~~`status`~~ | — | — | **REMOVED** from struct, JSON, and validator (FR-003). |

### Nested entity: Credit (new)

| Field | JSON key | Type | Required | Notes |
|-------|----------|------|----------|-------|
| Role | `role` | string | yes (if credit present) | e.g. "Cover art". |
| Name | `name` | string | yes (if credit present) | Link anchor text, e.g. "xanthua". |
| URL | `url` | string | yes (if credit present) | External profile; opens in a new tab with `rel="noopener noreferrer"`. |

### Validation rules

- `slug`, `title`, `description` required and non-empty; `slug` unique and URL-safe.
- Unknown JSON keys rejected (Go `DisallowUnknownFields` + Python `PROJECT_FIELDS`).
- `credit`, when present, must have `role`, `name`, `url`.
- A project with no `url` renders its card linking to its own detail page (no broken link).
- A project with no `repo` shows no GitHub chip.

## View model: pageData (changed)

`pageData` gains an optional single-project field for the detail page:

| Field | Type | Used by | Notes |
|-------|------|---------|-------|
| Nav | string | all | "home" \| "projects" (detail pages use "projects"). |
| Profile | Profile | all | Unchanged. |
| Projects | []Project | projects index | Unchanged. |
| Featured | []Project | home | Unchanged. |
| Project | *Project | **NEW** — detail page | The single project being shown; nil elsewhere. |

## Derived values (computed in template helpers, not stored)

- **Card primary href**: `url` if set, else `/projects/{slug}` (internal).
- **Card primary target**: `_blank` + `rel="noopener noreferrer"` when the href is the
  external `url`; no target when it falls back to the internal detail page.
- **GitHub href**: `https://github.com/{repo}` when `repo` is set.
- **Is code project**: `repo != ""`.

## Content changes (applied at implementation)

```jsonc
// charactermap
{
  "slug": "charactermap",
  "title": "CharacterMap",
  "description": "A map of character interactions, biases, personal views and descriptions.",
  "about": "<fuller description — defaults to the current description; owner may enrich>",
  "url": "https://map.dskrybe.com",
  "cover": "/static/images/charactermap.jpg",
  "repo": "dtr387/CharacterMap",
  "tags": ["TypeScript", "React", "Three.js"],
  "featured": true
}

// child-of-light
{
  "slug": "child-of-light",
  "title": "Child of Light",
  "description": "<short teaser — first sentence of the synopsis, verbatim>",
  "about": "<owner-provided 'About Fiction' synopsis, verbatim — see spec Dependencies>",
  "url": "https://www.royalroad.com/fiction/156542/child-of-light",
  "cover": "/static/images/child-of-light.jpg",
  "credit": { "role": "Cover art", "name": "xanthua", "url": "https://x.com/xanthua" },
  "tags": ["Sci-fi", "Action", "Adventure", "Female Lead"],
  "featured": false
}
```
