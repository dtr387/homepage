# Phase 1 Data Model: Project cards with cover images & click-through

One additive schema change (an optional `Cover` field on `Project`). Everything
else is presentation.

## Entity: Project (`content/projects.json`)

| Field | Type | Change | Notes |
|---|---|---|---|
| `slug` | string | — | unique id |
| `title` | string | — | shown as card heading (plain text inside the card link) |
| `description` | string | — | one or two sentences |
| `url` | string | — | the card's whole-click destination |
| `cover` | string | **NEW (optional)** | path to the cover image, e.g. `/static/images/child-of-light.jpg`; empty/absent = no cover |
| `repo` | string | — (deprecated in UI) | still allowed in data, but no longer rendered as a sub-link inside the card |
| `tags` | []string | — | shown as chips inside the card |
| `status` | string | — | e.g. `active` |
| `featured` | bool | — | surfaces on the home page |

Go struct (`internal/site/site.go`): add `Cover string \`json:"cover"\`` with a
purpose comment. The decoder uses `DisallowUnknownFields`, so the field must exist
before `projects.json` may use it.

**Validation / rules**
- `cover` is optional; when empty, the card renders with no image area (FR-004).
- When present, `cover` is a path to a served static asset; the image is displayed
  as-is, never cropped or resized (FR-005, Principle VI).
- Adding a project with a cover is pure data once the field exists (content-as-data).

## Entity: Cover image asset

| Property | Value |
|---|---|
| Source (owner-provided) | `content/child-of-light.jpg` (1146×1771, ~532 KB, JPEG) |
| Served copy | `static/images/child-of-light.jpg` — byte-for-byte copy (unedited), embedded via `//go:embed static`, served at `/static/images/child-of-light.jpg` |
| Display | full image, natural aspect, `loading="lazy"`, rounded top corners; no crop/resize |

## New project record (to add)

```jsonc
{
  "slug": "child-of-light",
  "title": "Child of Light",
  "description": "<owner blurb or official Royal Road synopsis — not fabricated>",
  "url": "https://www.royalroad.com/fiction/156542/child-of-light",
  "cover": "/static/images/child-of-light.jpg",
  "tags": ["Fiction", "<genre(s) from source>"],
  "status": "active",
  "featured": false
}
```

CharacterMap stays unchanged (no `cover`), proving the coverless path.
