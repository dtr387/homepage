# Tasks: Standardized project cards & per-project detail pages

**Feature**: `003-standardized-project-cards` | **Spec**: [spec.md](./spec.md) |
**Plan**: [plan.md](./plan.md)

Tests are included because the project constitution requires an automated test for every
HTTP route/handler and `go vet ./...` + `go test ./...` to pass before review. This revision
folds in the `/speckit-analyze` findings (G1: test the URL-less card→detail fallback; C2:
test the no-GitHub case; C1: confirm covers stay display-only).

Absolute repo root: `/Users/dawson/Documents/repos/homepage`. Paths below are repo-relative.

## Phase 1: Setup

- [X] T001 Confirm a green baseline before changes: run `go vet ./...`, `go test ./...`, and `python3 tools/validate.py` from the repo root and note all pass.

## Phase 2: Foundational (blocking prerequisites for all user stories)

- [X] T002 In `internal/site/site.go`, update the `Project` struct: remove the `Status` field; add `About string \`json:"about"\`` and `Credit *Credit \`json:"credit"\``; add a new `Credit struct { Role, Name, URL string }` with a purpose header; update the `Repo` field comment to note it also drives the visible GitHub link (`https://github.com/{repo}`). Keep type/field purpose headers accurate (Principle IV/V).
- [X] T003 In `internal/site/site.go`, add `Project *Project` to `pageData` (the single project shown on a detail page; nil elsewhere).
- [X] T004 [P] In `tools/_content.py`, update `PROJECT_FIELDS`: remove `"status"`; add `"about"` and `"credit"`; ensure a `credit` object with `role`/`name`/`url` validates and unknown keys still reject.
- [X] T005 Migrate `content/projects.json` to the new schema (depends on T002 so it parses under `DisallowUnknownFields`): remove `"status"` from both projects; CharacterMap → add `"repo": "dtr387/CharacterMap"` and `"about"` (default = current description), keep tags `["TypeScript","React","Three.js"]`; Child of Light → `"tags": ["Sci-fi","Action","Adventure","Female Lead"]`, `"description"` = short teaser (first sentence of the synopsis, verbatim), `"about"` = owner-provided "About Fiction" synopsis verbatim (spec Dependencies), `"credit": {"role":"Cover art","name":"xanthua","url":"https://x.com/xanthua"}`.
- [X] T006 Run `python3 tools/validate.py` and confirm the migrated content validates.

## Phase 3: User Story 1 — Standardized, uniform cards (Priority: P1) 🎯 MVP

**Goal**: One uniform-size card component (cover left; title + brief blurb + plain tags
right; no "Active"); clicking the card or image opens the external destination in a new tab,
falling back to the detail page when there is no external URL.

**Independent test**: On `/projects` with varied text lengths, all cards are the same size,
no "Active" badge, and clicking the image/card opens the external destination in a new tab.

- [X] T007 [US1] In `internal/site/site.go`, add a `primaryLink(p Project) (href string, external bool)` helper (external `URL` when set ⇒ external=true; else `/projects/{slug}` ⇒ external=false) and register it (plus a `githubURL` placeholder reused in US3) as template funcs in `parseTemplates`. Purpose header required. (Makes FR-004/FR-013 logic unit-testable.)
- [X] T008 [US1] Create `templates/_card.html` — the shared standardized card: a `position:relative` `<article class="card">` with the cover (`<span class="card-cover"><img ...></span>`), a `.card-body` (`<h3>` title, clamped `<p class="card-blurb">` = `Description`, plain `<ul class="tags">`). Whole-card primary link = one stretched `<a class="card-link">` using `primaryLink` (external ⇒ `target="_blank" rel="noopener noreferrer"`; `aria-label="{{.Title}}"`). No status badge, no nested `<a>`.
- [X] T009 [US1] Refactor `templates/projects.html` to render each project via `{{template "card" .}}`; remove the inline status badge and old card markup.
- [X] T010 [US1] Refactor the featured section in `templates/home.html` to render each featured project via the same `{{template "card" .}}`.
- [X] T011 [US1] In `internal/site/site.go`, include `_card.html` in the `ParseFS` call in `parseTemplates` so the `card` partial is available to every page.
- [X] T012 [US1] In `static/css/style.css`, add uniform-card sizing (`.cards { align-items: stretch }` + `-webkit-line-clamp` on `.card-blurb`) and the stretched-link pattern (`.card { position: relative }`, `.card-link::after { position:absolute; inset:0 }`); remove the unused `.status`/`.status-active` rules.
- [X] T013 [US1] In `main_test.go`: (a) unit-test `primaryLink` for an external project (href=URL, external=true) **and a URL-less project (href=`/projects/{slug}`, external=false) — covers FR-013/analyze-G1**; (b) `/projects` and home featured render the shared card; (c) body contains no `status-active`; (d) the card primary link has an `aria-label` and, for external destinations, `target="_blank"` + `rel="noopener noreferrer"`; (e) no nested `<a>`.

**Checkpoint**: US1 is independently shippable — standardized, uniform, status-free cards.

## Phase 4: User Story 2 — Detail pages via the card bubble (Priority: P2)

**Goal**: Each project has a `/projects/{slug}` detail page; a distinct card bubble opens it
without triggering the card's external destination.

**Independent test**: Clicking a card's bubble opens its detail page (not the external
site); the detail page shows the full description and links; unknown slug → 404.

- [X] T014 [US2] In `internal/site/site.go`, add a `projectBySlug(slug string) (*Project, bool)` helper (purpose header).
- [X] T015 [US2] In `internal/site/site.go`, add `handleProjectDetail` and register `mux.HandleFunc("GET /projects/{slug}", s.handleProjectDetail)` in `Routes()`; read `r.PathValue("slug")`, look up via `projectBySlug`, render `project.html` (Nav "projects", `Project` set) or the 404 page at status 404 when not found. Purpose header.
- [X] T016 [US2] Create `templates/project.html` (title, cover, full `About` with fallback to `Description`, plain tags, live-project link when `URL` set [`_blank`/noopener], GitHub link when `Repo` set [`_blank`/noopener], cover credit when `Credit` set, "← Projects" same-tab back link); add `"project.html"` to the `pages` list in `internal/site/site.go`.
- [X] T017 [US2] In `templates/_card.html`, add the "project page" bubble: a separate `<a class="card-bubble" href="/projects/{{.Slug}}">` (same tab) with `position:relative; z-index:1` above the stretched link; omit it when the primary link already falls back to the detail page (no `URL`).
- [X] T018 [US2] In `static/css/style.css`, style `.card-bubble` (above the overlay) and add the detail-page layout styles.
- [X] T019 [US2] In `main_test.go`, add tests: `GET /projects/charactermap` and `GET /projects/child-of-light` return 200 with the project's `About` and the back link; `GET /projects/nope` returns 404; each external-URL card contains a `card-bubble` linking `/projects/{slug}` distinct from the card primary link.

**Checkpoint**: US2 adds detail pages + the bubble on top of US1.

## Phase 5: User Story 3 — Tags, GitHub link & Child of Light content (Priority: P3)

**Goal**: GitHub link for code projects; Child of Light shows the new tags, the owner's
"About Fiction" text, and a "Cover art by xanthua" credit.

**Independent test**: No "Active" anywhere; CharacterMap shows a GitHub link to its repo;
Child of Light shows exactly the four new tags and the credit link (and no GitHub link).

- [X] T020 [US3] In `internal/site/site.go`, implement the `githubURL` helper (`https://github.com/{repo}`) and render a GitHub link/chip on the card (`templates/_card.html`, `z-index:1`) and detail page (`templates/project.html`) when `Repo` is set, `target="_blank" rel="noopener noreferrer"`.
- [X] T021 [US3] In `templates/project.html`, render the cover credit when `Credit` is set as `{{.Credit.Role}} by <a href="{{.Credit.URL}}" target="_blank" rel="noopener noreferrer">{{.Credit.Name}}</a>` → "Cover art by xanthua".
- [X] T022 [US3] Verify the Child of Light content from T005 renders end-to-end (tags, synopsis as `About`, credit); adjust rendering (not content) if needed.
- [X] T023 [US3] In `main_test.go`, add tests: CharacterMap card and detail link to `https://github.com/dtr387/CharacterMap`; Child of Light tags are exactly the four new ones (neither "Fiction" nor "Royal Road" appears); **Child of Light shows NO `github.com` link — covers SC-007/analyze-C2**; the detail page contains "Cover art by" and `https://x.com/xanthua`.

**Checkpoint**: All three user stories complete.

## Phase 6: Polish & Cross-Cutting Concerns

- [X] T024 In `static/css/style.css`, responsive + theme pass: cards still stack the cover on top at ≤720px, detail pages reflow at phone width, both themes legible, **and the cover still uses display-only `object-fit` fitting (Principle VI / analyze-C1) — no image-content change**.
- [X] T025 Run the full gate from repo root: `go vet ./...`, `go test ./...`, `python3 tools/validate.py` — all green; run `go run .` and walk the `quickstart.md` scenario checks.
- [X] T026 Write the completion change document at `specs/003-standardized-project-cards/CHANGES.md` (major change, Principle III): finished-change description, before/after mockups, files changed, functions/methods changed, new files, and reasoning (incl. the `repo`-field broadening and the no-JS stretched-link decision).
- [X] T027 Run the mandatory review loop (Principle II) — reviewer over the diff + speckit artifacts (security always) until reviewer and worker agree — then commit and push to `main`, and verify live on dskrybe.com per the `quickstart.md` deploy checks.

## Dependencies & Execution Order

- **Setup (T001)** → **Foundational (T002–T006)** → **US1 (T007–T013)** → **US2 (T014–T019)** → **US3 (T020–T023)** → **Polish (T024–T027)**.
- Within Foundational: **T004** (Python) is `[P]` with **T002/T003** (Go); **T005** depends on **T002**; **T006** depends on **T004+T005**.
- US2 depends on US1 (shares `_card.html`, the card CSS, and `primaryLink`). US3 depends on US1 (card) + US2 (detail page) for where the GitHub link/credit render.
- Each story phase is an independently testable increment; US1 alone is a viable MVP.

## Parallel Opportunities

- **T004** (`tools/_content.py`) runs in parallel with **T002/T003** (`internal/site/site.go`).
- Within US1, after **T008** (card partial) and **T011** (parse wiring): **T009** (projects.html) and **T010** (home.html) touch different files and can run in parallel.
- Test tasks (**T013**, **T019**, **T023**) all edit `main_test.go` → sequential with each other.

## Implementation Strategy

- **MVP = US1**: ship standardized, uniform, status-free cards first.
- Then layer **US2** (detail pages + bubble) and **US3** (GitHub link + Child of Light
  content), keeping `go vet` + `go test` + `validate.py` green at each checkpoint.
- Close with Polish: completion change document (Principle III) and the review loop + push +
  live verification (Principle II).
