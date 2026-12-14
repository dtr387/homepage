---

description: "Task list for Project cards with cover images & click-through"
---

# Tasks: Project cards with cover images & click-through

**Input**: Design documents from `specs/002-project-card-covers/`

**Prerequisites**: plan.md ✅, spec.md ✅, research.md ✅, data-model.md ✅, contracts/ ✅

**Tests**: One embedded-build test extension (T013) — required by the constitution's tested-routes constraint and the plan. No broader suite.

**Organization**: Grouped by user story (US1 click-through, US2 cover image, US3 Child of Light).

## Format: `[ID] [P?] [Story] Description`

- **[P]**: parallelizable (different files, no dependency on an incomplete task)

> ⚠️ **Same-file caution**: `templates/home.html`, `templates/projects.html`, and
> `static/css/style.css` are each touched by US1 and US2. Sequence edits to a
> given file; `[P]` is only used across genuinely different files.

---

## Phase 1: Setup

- [X] T001 Create and switch to feature branch `002-project-card-covers` (`git checkout -b 002-project-card-covers`) and confirm with `git branch --show-current` (constitution: never work on `main`)
- [X] T002 Confirm a clean baseline: run `go vet ./...` and `go test ./...` from repo root and verify they pass

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: The schema change every cover-bearing project depends on.

- [X] T003 Add an optional `Cover string` field with `json:"cover"` and a purpose-header comment to the `Project` struct in `internal/site/site.go` (empty = no cover; decoder uses `DisallowUnknownFields`, so the field must exist before `projects.json` may use it)

**Checkpoint**: `projects.json` can carry a `cover` field; story work can begin.

---

## Phase 3: User Story 1 - Whole-card click-through (Priority: P1) 🎯 MVP

**Goal**: Clicking anywhere on a project card opens the project; keyboard-accessible; no nested links.

**Independent Test**: On `/projects`, click a non-text area of a card → navigates; Tab + Enter → navigates with a visible focus ring.

- [X] T004 [US1] Convert the featured project card in `templates/home.html` to a single block-level link `<a class="card" href="{{.URL}}">…</a>` with the title as plain text (no nested `<a>`)
- [X] T005 [P] [US1] Convert the project card in `templates/projects.html` to a single block-level `<a class="card" href="{{.URL}}">…</a>`, and remove the inner `{{if .Repo}}…<a>…</a>` sub-link so no link nests inside the card
- [X] T006 [US1] Update `.card` styling in `static/css/style.css` for link use: no underline, preserve the card look and hover, and add a clear `:focus-visible` ring

**Checkpoint**: Every card is a single accessible click target.

---

## Phase 4: User Story 2 - Cover image on cards (Priority: P1)

**Goal**: Cards show a cover image when the project has one; coverless cards stay clean.

**Independent Test**: A project with `cover` shows the image in its card; a project without (CharacterMap) shows a clean card with no image/gap.

- [X] T007 [US2] In `templates/home.html`, add an optional cover `<img class="card-cover" src="{{.Cover}}" alt="" loading="lazy">` rendered only `{{if .Cover}}` at the top of the card
- [X] T008 [P] [US2] Add the same optional cover `<img>` block to the card in `templates/projects.html`
- [X] T009 [US2] Style `.card-cover` in `static/css/style.css`: `width:100%; height:auto; display:block` (no `object-fit`/crop — Principle VI), rounded top corners to match the card; confirm coverless cards are unaffected

**Checkpoint**: Mixed cover/coverless cards render correctly.

---

## Phase 5: User Story 3 - Add "Child of Light" (Priority: P2)

**Goal**: A Child of Light card appears with its cover and links to Royal Road.

**Independent Test**: The Child of Light card is present, shows its cover, and opens `royalroad.com/fiction/156542/child-of-light`.

- [X] T010 [P] [US3] Copy `content/child-of-light.jpg` byte-for-byte to `static/images/child-of-light.jpg` (create the `static/images/` dir); do NOT resize/convert/edit it (Principle VI)
- [X] T011 [P] [US3] Obtain the Child of Light description and genre tags — use the owner's blurb if given, else the official synopsis/genres from the Royal Road page; do not fabricate
- [X] T012 [US3] Add the Child of Light project to `content/projects.json` (`url` = Royal Road link, `cover` = `/static/images/child-of-light.jpg`, tags, `status` active, `featured` false), then run `python3 tools/validate.py`

**Checkpoint**: All three stories independently functional.

---

## Phase 6: Polish & Cross-Cutting Concerns

- [X] T013 Extend `main_test.go` (embedded build): `/projects` contains the Child of Light link and a `card-cover` `<img>` with the cover `src`; the CharacterMap card has no `<img>`; cards render as `<a ... class="card"` links; assert no `<a` nested inside a card link
- [X] T014 Run `go vet ./...` and `go test ./...`, then walk the `quickstart.md` scenarios in the running app (click anywhere, keyboard focus, cover shown as-is, coverless clean, responsive 400px→wide)
- [X] T015 Verify the served cover is unedited: `cmp content/child-of-light.jpg static/images/child-of-light.jpg` returns identical (Principle VI)
- [X] T016 Prepare the Principle III change document with before/after screenshots (projects page with covers, Child of Light card, a coverless card, mobile), listing files/functions changed and reasoning

---

## Dependencies & Execution Order

- **Setup (T001–T002)** → **Foundational (T003)** → stories.
- **US1 (T004–T006)**, **US2 (T007–T009)**: both P1; they edit the same card templates + `style.css`, so run **sequentially** (US1 then US2), not in parallel.
- **US3 (T010–T012)**: depends on US2 (cover rendering) and the asset; T010/T011 can run in parallel (different file / research), T012 after.
- **Polish (T013–T016)**: after the stories; T015 after T010; T016 last.

### Parallel opportunities
- T004 (`home.html`) ∥ T005 (`projects.html`); T007 ∥ T008 (different files) — but order per-file vs US1 edits.
- T010 (copy asset) ∥ T011 (get description).

---

## Implementation Strategy

### MVP (User Story 1)
Setup → Foundational → US1 (whole-card clickable). Shippable on its own.

### Incremental delivery
US1 (clickable) → US2 (covers) → US3 (Child of Light) → Polish (test, byte-check, screenshots) → review loop → push.

## Notes
- No new dependencies; Go stdlib + CSS + one struct field + a static asset.
- Principle VI: the cover is copied unedited and displayed full/uncropped.
- Moderate/major change → full change doc with before/after screenshots (T016) before the push.
- Need from owner: the Child of Light description/tags (T011) — or I pull the official synopsis from Royal Road.
