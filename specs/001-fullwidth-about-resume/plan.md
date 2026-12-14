# Implementation Plan: Full-width layout & About me / resume section

**Branch**: `001-fullwidth-about-resume` | **Date**: 2026-12-14 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `specs/001-fullwidth-about-resume/spec.md`

## Summary

Rework the existing single-page Go site into three coordinated changes: (1) a
spacious **blue/white landing hero** that shows only the identity brief
("Dawson Rooney, author, game designer, software developer") above the fold —
no resume content; (2) a **resume section lower on the main page** (work
experience + education, sourced from `content/profile.json`) reached by an
"About" navigation control that smooth-scrolls to it; and (3) a **wider,
multi-column/grid layout** site-wide (Option C) that actively uses horizontal
space while keeping prose readable. No resume PDF is published. The work is
almost entirely templates + CSS + content (JSON), with a small template-only nav
change and an added smoke test — no new dependencies and no new routes.

## Technical Context

**Language/Version**: Go 1.27 (standard library: `net/http`, `html/template`,
`embed`). Python 3.14 tooling unchanged.

**Primary Dependencies**: None — Go standard library only (per constitution).

**Storage**: File-based JSON content (`content/profile.json`,
`content/projects.json`), embedded via `go:embed`. No database.

**Testing**: `go test` with `net/http/httptest` and `testing/fstest`; add a
package-`main` smoke test that builds the app from the embedded assets.

**Target Platform**: Linux container on Render, served over HTTPS at
`dskrybe.com`; modern browsers from ~400px phone width to ultrawide desktop.

**Project Type**: Single server-rendered Go web application.

**Performance Goals**: Server render well under ~50ms; no runtime data fetching.
Not a performance-sensitive workload.

**Constraints**: Responsive 400px → ultrawide with no horizontal body scroll;
in-page smooth scroll must honor `prefers-reduced-motion`; blue/white dominant
palette with light/dark support; no new third-party dependencies; no `TODO`
placeholder text published.

**Scale/Scope**: Personal site, a handful of pages, low traffic.

No NEEDS CLARIFICATION remain (resolved in the spec's Clarifications session).

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

Evaluated against `.specify/memory/constitution.md` v1.1.0:

| Principle / Constraint | Status | Notes |
|---|---|---|
| I. Spec-First | ✅ | Spec authored + clarified before this plan |
| II. Mandatory Review Loop | ✅ (process) | Implementation branch gets ≥1 review pass; reviewer + worker agree before push |
| III. Proportional Change Documentation | ✅ (planned) | This is a **major change** → full change doc with **screenshots/mockups** required at completion (before-/after- of landing, resume section, wide + mobile) |
| IV. Self-Documenting Code | ✅ (planned) | Any Go edits carry/keep purpose headers; headers read before editing |
| V. Preserve Intent | ✅ (planned) | No function's documented purpose is being changed; routing/handlers keep their current contracts |
| Go stdlib-first, no new deps | ✅ | CSS/template/content + tiny template logic only |
| Content-as-data | ✅ | Resume content stays in `profile.json`; no code change needed to edit it |
| Single self-contained binary (`go:embed`) | ✅ | Unchanged |
| Automated tests for every route | ✅ | Routes unchanged (home, projects, healthz, 404) + existing tests retained + new real-template smoke test |
| No backend/database | ✅ | File-based content only |
| PaaS/container deploy | ✅ | Unaffected; auto-deploys on push to `main` after merge |

**Result: PASS** — no violations. Complexity Tracking left empty.

## Project Structure

### Documentation (this feature)

```text
specs/001-fullwidth-about-resume/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/
│   └── routes.md        # Phase 1 output (HTTP + nav/anchor contract)
├── checklists/
│   └── requirements.md  # From /speckit-specify + /speckit-clarify
└── tasks.md             # Phase 2 output (/speckit-tasks — NOT created here)
```

### Source Code (repository root)

```text
main.go                      # entry; embed + routing (add a testable server builder)
main_test.go                 # NEW: smoke test that builds app from embedded assets
internal/site/
├── site.go                  # structs, content load, templates, routes (minimal/no change)
└── site_test.go             # existing unit tests (unchanged)
templates/
├── base.html                # nav: "About" becomes an in-page anchor (#about or /#about)
├── home.html                # restructure: spacious hero (brief only) + #about resume section
├── projects.html            # inherits wider grid layout
└── 404.html                 # inherits theme
static/css/
└── style.css                # blue/white palette; wider container; Option C grid; hero; smooth scroll
content/
├── profile.json             # real resume data (name, roles, experience, education); remove TODOs
├── projects.json            # unchanged
└── (portrait png)           # out of scope
```

**Structure Decision**: Keep the existing single Go web-app structure. The
feature is delivered mostly through the presentation layer (`templates/`,
`static/css/style.css`) and content (`content/profile.json`). Go code change is
limited to extracting a testable server builder in `main.go` for the smoke test;
`internal/site` needs at most no change (the "About" anchor is handled in the
template using the existing `.Nav` value). No new routes, no new dependencies.

## Complexity Tracking

> No constitution violations — section intentionally empty.
