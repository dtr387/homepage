---

description: "Task list for Full-width layout & About me / resume section"
---

# Tasks: Full-width layout & About me / resume section

**Input**: Design documents from `specs/001-fullwidth-about-resume/`

**Prerequisites**: plan.md ✅, spec.md ✅, research.md ✅, data-model.md ✅, contracts/ ✅

**Tests**: One smoke test is included (T015) — required by the constitution's
"every HTTP route has a test" constraint and called for in the plan. No broader
test suite is generated.

**Organization**: Tasks are grouped by user story (US1, US2, US3) from the spec.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependency on an incomplete task)
- **[Story]**: Which user story the task serves

> ⚠️ **Same-file caution**: `templates/home.html` and `static/css/style.css` are
> each touched by multiple stories. The stories are independently *testable*, but
> edits to those two files MUST be sequenced (not run in parallel) to avoid
> conflicts. `[P]` is therefore used sparingly below.

---

## Phase 1: Setup

**Purpose**: Prepare the working branch and confirm a green baseline.

- [X] T001 Create and switch to feature branch `001-fullwidth-about-resume` (`git checkout -b 001-fullwidth-about-resume`) and confirm with `git branch --show-current` (constitution: never work on `main`)
- [X] T002 Confirm a clean baseline: run `go vet ./...` and `go test ./...` from repo root and verify they pass before making changes

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Shared theme, layout scaffolding, and nav behavior that every story builds on.

**⚠️ CRITICAL**: No user story work begins until this phase is complete.

- [X] T003 Replace the green accent palette with a blue/white palette (light + dark CSS variables) in `static/css/style.css`, and verify text/accent contrast meets WCAG AA (FR-009)
- [X] T004 Add layout scaffolding to `static/css/style.css`: a wider container token (e.g. `--maxw-wide` ≈1200px) alongside a readable prose measure (≈70ch), plus global `scroll-behavior: smooth` with a `@media (prefers-reduced-motion: reduce)` fallback to `auto` (FR-001, FR-006, FR-010)
- [X] T005 [P] Update `templates/base.html` nav so the "About" control is an in-page anchor — `#about` when `.Nav == "home"`, otherwise `/#about` — keeping the Projects link, professional links, and active-state handling (FR-002, FR-010)

**Checkpoint**: Theme + layout tokens + nav anchor ready — story work can begin.

---

## Phase 3: User Story 1 - Readable resume summary (Priority: P1) 🎯 MVP

**Goal**: Visitors can read a structured summary (work experience + education) directly on the main page, reached via the "About" control.

**Independent Test**: Use "About" (or scroll) to reach `#about`; confirm the real experience (Cryptograph Studios, TFL, Epic) and education (University of Kansas, Computer Science) render clearly with no `TODO` text.

- [X] T006 [P] [US1] Populate `content/profile.json` with real data — `name` "Dawson Rooney"; `tagline` "author, game designer, software developer"; `experience` = [Cryptograph Studios / Game Design Contractor / 2026–Present], [TFL / Software Developer II (SDII) / 2025–2026], [Epic / Software Developer / 2023–2025]; `education` = [University of Kansas / Computer Science]; keep or trim `skills`; leave `email` empty; remove ALL `TODO` placeholders (FR-003, FR-004, FR-005, SC-005)
- [X] T007 [US1] In `templates/home.html`, add a resume section with `id="about"` rendering the summary/skills, experience, and education from the profile; ensure no placeholder text renders (FR-003, FR-007)
- [X] T008 [US1] Style the resume section in `static/css/style.css`, including `scroll-margin-top` so the `#about` anchor clears the sticky header (FR-003, FR-010)

**Checkpoint**: Resume summary is readable on the page and reachable via "About".

---

## Phase 4: User Story 2 - Spacious landing hero (Priority: P1)

**Goal**: The first screen shows only the identity brief and generous whitespace in a blue/white theme — no resume content above the fold.

**Independent Test**: Load `/` on a desktop window; confirm only the brief "Dawson Rooney — author, game designer, software developer" and open space are visible above the fold, and an "About" control moves the visitor to the resume section.

- [X] T009 [US2] Restructure the hero in `templates/home.html` to show only the identity brief (name + roles) and the "About" control; remove all resume content from the hero (FR-008, FR-002)
- [X] T010 [US2] Style the hero in `static/css/style.css`: `min-height: 100svh`, generous whitespace, centered brief, blue/white treatment (FR-008, FR-009, SC-006)

**Checkpoint**: Landing is a clean, branded first impression; resume sits below it.

---

## Phase 5: User Story 3 - Use more of the page width (Priority: P3)

**Goal**: Content actively fills the horizontal space via multi-column/grid layout (Option C), staying readable from phone to ultrawide.

**Independent Test**: On a ~1440px window, content uses grids/columns rather than empty margins; at ~400px it stacks with no horizontal body scroll.

- [X] T011 [US3] Apply Option C grid to the resume section in `static/css/style.css` (period/meta in a side column on wide screens, stacking on narrow screens) (FR-011, SC-001)
- [X] T012 [US3] Widen the projects card grid to use the wider container in `templates/projects.html` + `static/css/style.css` (FR-011, FR-001)
- [X] T013 [US3] Verify and tune responsiveness from ~400px to ultrawide in `static/css/style.css`: no horizontal body scroll, prose line-length cap holds (FR-006, SC-004)

**Checkpoint**: All three stories independently functional.

---

## Phase 6: Polish & Cross-Cutting Concerns

- [X] T014 Extract a testable server/app builder in `main.go` (a function that returns the `http.Handler` built from the embedded assets) with a purpose-header comment; preserve existing runtime behavior (Constitution IV)
- [X] T015 [P] Add `main_test.go` smoke test building the app from the embedded assets: `GET /` → 200 containing the identity brief and an `id="about"`, rendering real experience/education with no "TODO"; `GET /healthz` → `ok` (Constitution tested-routes; SC-005, SC-006)
- [X] T016 Run `go vet ./...` and `go test ./...`, then walk the `quickstart.md` scenarios in the running app (reduced-motion scroll, 400px mobile, wide desktop, blue/white, About scroll)
- [X] T017 Confirm no resume PDF or contact PII is referenced anywhere: grep the repo for `.pdf` and for email/phone/address patterns; confirm none are served or linked (FR-005)
- [X] T018 Prepare the Principle III change document with before/after screenshots (desktop landing, resume section, wide desktop, mobile), listing files and functions changed and the reasoning, for the feature push

---

## Dependencies & Execution Order

### Phase dependencies

- **Setup (Phase 1)**: no dependencies — start immediately.
- **Foundational (Phase 2)**: after Setup — **blocks all stories**.
- **User Stories (Phase 3–5)**: each depends on Foundational. They are
  independently testable but share `home.html`/`style.css`, so implement them
  **sequentially** (P1 → P1 → P3) rather than in parallel.
- **Polish (Phase 6)**: after the stories you intend to ship.

### Within/ across stories

- T003 → T004 (same file `style.css`, sequential). T005 may run alongside them ([P], different file).
- US1: T006 (profile.json, [P]) can run anytime after Setup; T007 then T008.
- US2: T009 then T010 (hero markup before hero styling).
- US3: T011, T012, T013 (all touch `style.css`; sequence them).
- Polish: T014 → T015 (test needs the builder); T016 after all code tasks; T017, T018 last.

### Parallel opportunities

Limited by shared files. Genuinely parallelizable:

- **T005** (`base.html`) alongside **T003/T004** (`style.css`).
- **T006** (`content/profile.json`) alongside any Foundational task.
- **T015** (`main_test.go`) alongside **T017** once **T014** is done.

---

## Implementation Strategy

### MVP first (User Story 1)

1. Phase 1 (Setup) → Phase 2 (Foundational).
2. Phase 3 (US1): real resume content readable on the page via "About".
3. **STOP & VALIDATE** US1 independently (quickstart scenarios 2–3).
4. This alone is a shippable improvement (real background, no `TODO`).

### Incremental delivery

1. Setup + Foundational → foundation ready.
2. US1 → validate → (optionally ship).
3. US2 (spacious hero) → validate.
4. US3 (Option C width) → validate.
5. Polish (test, verify, screenshots) → review loop → push.

---

## Notes

- Single developer/agent expected; the review loop (Constitution II) runs before the push.
- Content lives in `content/profile.json` (Content-as-data) — no Go change to edit resume data.
- No new dependencies; Go standard library only.
- This is a **major change** → the Principle III change document with
  before/after screenshots (T018) is required before the feature push.
- Commit after each task or logical group; keep the branch reviewable.
