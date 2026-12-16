# Implementation Plan: Standardized project cards & per-project detail pages

**Branch**: `003-standardized-project-cards` | **Date**: 2026-12-15 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `specs/003-standardized-project-cards/spec.md`

## Summary

Standardize the project cards into one uniform-size component (cover left; title, brief
blurb, and short tags right), remove the "Active" status, and make the whole card (and its
image) a single link to the project's external destination that opens in a new tab. Add a
distinct "project page" bubble on each card that opens a new per-project detail page
(`/projects/{slug}`) in the same tab, carrying the verbose description and links. For code
projects, show a GitHub link (driven by the existing `repo` field); for Child of Light,
replace its tags and description with the owner-provided content and a "Cover art by
xanthua" credit. Implementation stays within the current stack (Go stdlib + `html/template`
+ `go:embed`, content in `content/projects.json`); the only new runtime surface is one
route and one template.

## Technical Context

**Language/Version**: Go 1.22+ (uses method+pattern `ServeMux` routing); Python 3 for
build-time content tooling.

**Primary Dependencies**: Go standard library only (`net/http`, `html/template`,
`embed`). No third-party dependencies added.

**Storage**: File-based content in `content/*.json`, embedded via `go:embed`. No database.

**Testing**: `go test ./...` (httptest against the embedded handler) and `go vet ./...`;
Python `tools/validate.py` for content schema.

**Target Platform**: Linux container on Render; single self-contained binary.

**Project Type**: Server-rendered web application (single project; no frontend/backend
split).

**Performance Goals**: Static server-rendered pages; no measurable regression (sub-10ms
render as today). No new network calls at request time.

**Constraints**: No client-side framework; progressive-enhancement only. Whole-card
click-through plus an independent secondary action must work **without JavaScript** and
with no invalid nested-link markup. Cover images used as-is (Principle VI).

**Scale/Scope**: A handful of projects (2 today), static. Detail pages are generated per
project from JSON. Reuses one card component across the home (featured) and projects pages.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **I. Spec-First (NON-NEGOTIABLE)**: Approved spec + clarifications exist; this plan
  implements only what the spec covers. ✅
- **II. Mandatory Review Loop**: A reviewer pass runs before any push; worker+reviewer must
  agree. ✅ (process)
- **III. Proportional Change Documentation (NON-NEGOTIABLE)**: This is a major change →
  ships a full change document (description, before/after mockups, files/functions changed,
  new files, reasoning) at completion. ✅ (planned)
- **IV. Self-Documenting Code**: New handler (`handleProjectDetail`), template helpers, and
  the new template get purpose headers; changed functions keep accurate headers. ✅
- **V. Preserve Intent — Ask Before Repurposing**: The `repo` field (today "owner/name for
  GitHub metadata sync") is **broadened** to also drive the visible GitHub link. This is a
  deliberate, documented expansion of the same concept (it still identifies the repo), noted
  here for review rather than done silently. `Description` keeps its meaning (the brief card
  text); the verbose text goes in a new `about` field — no repurposing. ✅
- **VI. Provided Materials (NON-NEGOTIABLE)**: Covers remain used as-is (display-time fit
  only); no image generation/editing. New-tab external links don't touch images. ✅
- **Technical constraints**: Go stdlib only; content stays in JSON (after this feature,
  adding a project still needs no code change — the schema simply gains optional fields now);
  single embedded artifact; every route has a test (the new detail route included); `go vet`
  + `go test` gate before review; deploy by redeploy. ✅

**Result: PASS** (no violations; Complexity Tracking not required). The `repo` broadening in
Principle V is surfaced for the review loop to confirm.

## Project Structure

### Documentation (this feature)

```text
specs/003-standardized-project-cards/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/
│   └── routes.md        # Phase 1 output (HTTP route contracts)
├── checklists/
│   └── requirements.md  # from /speckit-specify
└── tasks.md             # /speckit-tasks output (not created here)
```

### Source Code (repository root)

```text
internal/site/
└── site.go              # Project struct (add about, credit; drop status; repo drives
                         #   GitHub link), pageData (add Project), Routes (+GET
                         #   /projects/{slug}), handleProjectDetail, template helpers

templates/
├── base.html            # defines shared {{template "card" .}} partial (or _card.html)
├── _card.html           # NEW: the one standardized card component (used by home+projects)
├── home.html            # featured section uses the shared card
├── projects.html        # index uses the shared card
├── project.html         # NEW: per-project detail page
└── 404.html             # reused for unknown slugs

static/css/
└── style.css            # uniform card sizing, stretched-link + bubble, GitHub chip,
                         #   detail-page styles

content/
└── projects.json        # drop "status"; add "about"/"credit"/"repo"; update CoL + CharacterMap

tools/
└── _content.py          # PROJECT_FIELDS: drop "status", add "about","credit"

main_test.go             # tests for the new card markup, bubble, detail route, 404, content
```

**Structure Decision**: Single Go web app (existing layout). Routing and rendering live in
`internal/site/site.go`; a new `templates/project.html` renders the detail page and a shared
`_card.html` (parsed alongside each page) standardizes the card across home and projects.

## Complexity Tracking

> No constitution violations requiring justification. (The `repo`-field broadening is a
> documented Principle V expansion, confirmed in review — not a complexity exception.)
