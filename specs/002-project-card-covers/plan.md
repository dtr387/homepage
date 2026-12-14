# Implementation Plan: Project cards with cover images & click-through

**Branch**: `002-project-card-covers` | **Date**: 2026-12-14 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `specs/002-project-card-covers/spec.md`

## Summary

Make project cards fully clickable and give them an optional cover image, then add
the "Child of Light" project using the owner-provided cover. Each card becomes a
single block-level link (no nested links), optionally led by a cover image shown
**as-is** (full image, no cropping/resizing — honoring Principle VI). The cover
asset is served from `static/images/` (already embedded via `//go:embed static`).
The only Go change is a one-time `Cover` field on the `Project` struct; everything
else is templates, CSS, content, the image asset, and tests.

## Technical Context

**Language/Version**: Go 1.27 (stdlib `net/http`, `html/template`, `embed`). Python tooling unchanged.

**Primary Dependencies**: None — Go standard library only.

**Storage**: `content/projects.json` (+ optional `cover` field); cover image asset at `static/images/child-of-light.jpg`.

**Testing**: `go test` with `httptest`/`fstest`; extend `main_test.go` (embedded build) to cover the cover-image + card-link behavior.

**Target Platform**: Render container at `dskrybe.com`; modern browsers, phone→desktop.

**Project Type**: Single server-rendered Go web application.

**Performance Goals**: Cover is a 532 KB JPEG, lazy-loaded; no measurable impact.

**Constraints**: Principle VI — the provided cover is used exactly as given: no crop, resize, re-encode, or generation; it is copied byte-for-byte to the served location and displayed at full image (CSS must not visually crop it). Cards must be keyboard-accessible single links with no nested-link markup. Responsive 400px→ultrawide. No new dependencies.

**Scale/Scope**: Personal site; two projects today (CharacterMap coverless, Child of Light with cover).

No NEEDS CLARIFICATION remain (cover asset resolved in the spec).

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

Evaluated against `.specify/memory/constitution.md` **v1.2.0**:

| Principle / Constraint | Status | Notes |
|---|---|---|
| I. Spec-First | ✅ | Spec authored, cover clarified, approved |
| II. Mandatory Review Loop | ✅ (process) | Reviewer + worker agree before push |
| III. Proportional Change Documentation | ✅ (planned) | Moderate/major change → full change doc with before/after screenshots at completion |
| IV. Self-Documenting Code | ✅ (planned) | New `Cover` struct field + any template-data change documented; purpose headers kept |
| V. Preserve Intent | ✅ | No existing function's purpose changes |
| **VI. Provided Materials Used As-Is** | ✅ (critical) | Cover copied unchanged to `static/images/`; displayed full-size (no `object-fit: cover` crop, no resize/re-encode). The system does not edit it |
| Go stdlib-first, no new deps | ✅ | CSS/template/content + one struct field + a static asset |
| Content-as-data | ✅ (note) | Adding the project is pure data (`projects.json`). Adding the one-time `Cover` field is the feature's schema extension, not routine project-adding — consistent with the principle's intent |
| Single embedded binary | ✅ | Image embeds via `//go:embed static` (recursive); ~+0.5 MB |
| Automated tests for every route | ✅ | Routes unchanged; extend tests for cover/link behavior |
| No backend/database | ✅ | File-based |
| PaaS/container deploy | ✅ | Auto-deploy on merge to main |

**Result: PASS** — no violations. Complexity Tracking empty.

## Project Structure

### Documentation (this feature)

```text
specs/002-project-card-covers/
├── plan.md            # this file
├── research.md        # Phase 0
├── data-model.md      # Phase 1
├── quickstart.md      # Phase 1
├── contracts/
│   └── routes.md      # Phase 1 (card markup + asset serving contract)
├── checklists/requirements.md
└── tasks.md           # Phase 2 (/speckit-tasks)
```

### Source Code (repository root)

```text
internal/site/site.go      # add `Cover string` to Project struct (+ purpose note)
internal/site/site_test.go # (optional) extend fstest cases for cover field
main_test.go               # extend embedded test: Child of Light link + cover <img>, CharacterMap coverless, cards are links
templates/home.html        # featured cards → block-level <a class="card"> with optional cover <img>
templates/projects.html    # project cards → block-level <a class="card"> with optional cover <img>; drop inner repo link
static/css/style.css       # .card as link, .card-cover image (full, rounded top), focus-visible, grid alignment
static/images/
└── child-of-light.jpg     # NEW: owner cover, copied byte-for-byte (unedited) from content/child-of-light.jpg
content/projects.json      # add Child of Light (with cover path); CharacterMap stays coverless
```

**Structure Decision**: Keep the single Go web-app structure. Cover images are
served as ordinary static assets from `static/images/` by the existing static
file handler (no new route). The `Project` struct gains one optional field so
`projects.json` can reference a cover; thereafter adding a project with a cover is
pure data.

## Complexity Tracking

> No constitution violations — section intentionally empty.
