# Change Document — Standardized project cards & per-project detail pages (003)

**Status**: implemented; reviewed (APPROVE) and review follow-ups applied; ready to push.
**Date**: 2026-12-15.

## Review loop (Principle II)

A reviewer agent reviewed the full diff + spec artifacts (security always). Verdict:
**APPROVE** — no CRITICAL/HIGH; core mechanism, routing, escaping, schema sync, and
constitution alignment all verified. Its MEDIUM/LOW follow-ups were then applied:

- Dev-mode detail page re-resolves `pageData.Project` by slug after a content reload (was
  stale in `-dev`). *(site.go render)*
- `.card-actions` is `pointer-events:none` with the chips `pointer-events:auto`, so clicks on
  the bar's empty gaps fall through to the whole-card link (FR-004). *(style.css)*
- `.card-link` moved first in the card DOM for a more natural tab order. *(_card.html)*
- Added a template-level FR-013 fallback test (url-less project → same-tab detail link, no
  bubble) and made the back-link / card-link test assertions scoped and order-independent.
  *(site_test.go, main_test.go)*
- `validate.py` now checks `credit` shape/URL scheme and `repo` "owner/name" form.

## What changed (overall)

Project cards are now one standardized, uniform-size component, and every project
has its own detail page:

- **Uniform cards**: cover on the left; title, a brief (clamped) blurb, and plain tags on
  the right. All cards in a row are the same height regardless of text length. The "Active"
  status badge is gone.
- **Whole-card link + bubble**: the entire card (including the cover image) is a single
  stretched link to the project's external destination, opened in a **new tab**. A distinct
  **"Project page"** bubble opens that project's internal detail page instead — both are real
  links, keyboard accessible, with no `<a>` nested inside another `<a>` (CSS stretched-link
  pattern, no JavaScript).
- **Detail pages**: `GET /projects/{slug}` renders a verbose page (cover, full description,
  tags, a "Visit project" link, a GitHub link for code projects, and a "← Projects" back
  link). Unknown slugs return the standard 404.
- **GitHub link**: code projects (those with a `repo`) show a GitHub link/chip; CharacterMap
  links to `https://github.com/dtr387/CharacterMap`. Non-code projects show none.
- **Child of Light**: tags are now *Sci-fi / Action / Adventure / Female Lead*; its
  description is the owner-provided "About Fiction" synopsis; and a "Cover art by xanthua"
  credit links to `https://x.com/xanthua` (new tab).

## Before → after (projects card)

```
BEFORE                                  AFTER
┌───────────────────────────┐          ┌───────────────────────────────┐
│ [cover] CharacterMap       │          │ [cover] CharacterMap          │
│         A map of … Built   │          │         A map of character…   │  ← clamped blurb
│         with React…        │          │         [TypeScript][React]…  │
│         active  (badge)    │          │         [GitHub] (Project page)│ ← chip + bubble
│  (whole card = one <a>)    │          │  whole card → map.dskrybe.com ↗ (new tab)
└───────────────────────────┘          └───────────────────────────────┘
                                         bubble → /projects/charactermap (same tab)
```

```
DETAIL PAGE (new)  /projects/child-of-light
┌─────────────────────────────────────────────┐
│ ← Projects                                    │
│ [cover]  Child of Light                       │
│          [Sci-fi][Action][Adventure][Female…] │
│  Io's rather smart when it comes to tinkering…│  ← full synopsis
│  Cover art by xanthua ↗                        │
│  [ Visit project ↗ ]                           │
└─────────────────────────────────────────────┘
```

## Files created

- `templates/_card.html` — the single shared card component (used by home + projects).
  Underscore-prefixed partial; embed uses `all:templates` so it's baked into the binary.
- `templates/project.html` — the per-project detail page.
- `specs/003-standardized-project-cards/*` — spec, plan, research, data-model, contracts,
  quickstart, tasks, and this change document.

## Files changed

- `internal/site/site.go`
  - `Project` struct: removed `Status`; added `About` (verbose detail text) and `Credit`
    (`*Credit`); added the `Credit` type; broadened `Repo`'s documented purpose to also drive
    the visible GitHub link.
  - `pageData`: added `Project *Project` for the detail page.
  - `parseTemplates`: registers `cardHref`, `cardExternal`, `githubURL` funcs and parses
    `_card.html` alongside every page.
  - New functions: `primaryLink` (whole-card href + external flag, incl. the no-URL → detail
    fallback), `githubURL`, `projectBySlug`, `handleProjectDetail`.
  - `Routes`: added `GET /projects/{slug}`.
  - `pages`: added `project.html`.
- `templates/home.html`, `templates/projects.html`: render each project via the shared
  `{{template "card" .}}`; removed the old inline card markup and the status badge.
- `static/css/style.css`: standardized uniform-card sizing (`align-items: stretch` + blurb
  `-webkit-line-clamp`), the stretched-link overlay, `.card-actions`/`.chip`/`.card-bubble`,
  the detail-page layout, and the ≤720px stacking; removed the `.status*` rules.
- `content/projects.json`: migrated to the new schema (no `status`; added `about`, `repo`,
  `credit`; updated Child of Light tags + text).
- `tools/_content.py`: `PROJECT_FIELDS` dropped `status`, added `about`/`credit`.
- `tools/validate.py`: `url` is no longer required (FR-013: a URL-less project links to its
  detail page).
- `tools/add_project.py`: dropped `status`; added an `about` field/prompt.
- `main.go`: `//go:embed all:templates` so the `_card.html` partial is embedded.
- `main_test.go`, `internal/site/site_test.go`: updated for the new markup/schema; added the
  detail-route, `primaryLink`, `githubURL`, tag/content, and no-project-GitHub tests.

## Reasoning / key decisions

- **Stretched-link pattern (no JS)**: a whole-card link with an independent secondary control
  is done with a positioned `<a class="card-link">` overlay and raised action chips, so there
  is no invalid nested link and no JavaScript — consistent with the site's no-JS posture.
- **`repo` drives the GitHub link** (Principle V): rather than add a second GitHub field, the
  existing `repo` ("owner/name") is the single source of truth; its purpose was broadened and
  documented, surfaced for the review loop.
- **Structured `credit`, no raw HTML**: the only link inside a description (xanthua) is a
  structured `{role,name,url}` rendered by the template, so owner content stays data and
  `html/template` escaping stays fully in force.
- **Covers unchanged** (Principle VI): the cover still uses display-only `object-fit`
  fitting; no image content is edited or generated.

## Verification

`go vet ./...`, `go test ./...`, and `python3 tools/validate.py` all pass. Local run confirms
`/projects` cards (stretched link, bubble, GitHub chip, no status), both detail pages
(`200`), the credit + xanthua link, the new tags, and `/projects/nope → 404`.
