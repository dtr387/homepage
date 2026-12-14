# Phase 0 Research: Full-width layout & About me / resume section

No open `NEEDS CLARIFICATION` remained after the spec's clarify session; this
records the technical decisions that shape Phase 1.

## 1. Single-page "About" navigation (scroll, not route)

- **Decision**: Implement "About" as an in-page anchor to a `#about` section on
  the main page. In the shared nav, link to `#about` when on the home page and to
  `/#about` on other pages, chosen in the template via the existing `.Nav` value.
- **Rationale**: The clarified IA is a single main page; an anchor needs no new
  route or handler (keeps Go code and the Constitution's "tested routes" surface
  unchanged). Works without JavaScript.
- **Alternatives considered**: A separate `/about` route (rejected — spec chose
  one page); JS-driven scrolling (rejected — unnecessary; CSS handles it).

## 2. Smooth scroll with reduced-motion fallback

- **Decision**: `html { scroll-behavior: smooth }`, overridden to `auto` under
  `@media (prefers-reduced-motion: reduce)`. Give the resume section
  `scroll-margin-top` so it isn't hidden behind the sticky header.
- **Rationale**: Pure CSS satisfies FR-010/FR-012 and the reduced-motion edge
  case; no JS.
- **Alternatives considered**: JS `scrollIntoView` (rejected — more code, must
  still branch on reduced-motion).

## 3. Spacious landing hero, no resume above the fold

- **Decision**: A hero block sized to roughly a full viewport height using
  `min-height: 100svh` (small-viewport unit, mobile-safe), centered identity
  brief, generous whitespace, blue/white treatment. Resume content starts in the
  next section (`#about`), below the fold.
- **Rationale**: `svh` avoids the mobile URL-bar jump that `vh` causes; meets
  FR-008/SC-006 (only the brief + space visible on first load).
- **Alternatives considered**: Fixed pixel height (rejected — not viewport
  relative); `100vh` (rejected — mobile overflow).

## 4. Option C — use width via layout

- **Decision**: Raise the container width (introduce a wider `--maxw-wide`, ~1200px,
  for grid regions) while keeping a narrower measure (`~70ch`) for prose blocks.
  Lay resume entries as a grid with period/meta in a side column on wide screens,
  stacking on narrow screens; widen the projects card grid. Prose keeps a readable
  max line length.
- **Rationale**: Satisfies "use the full page" (FR-001/FR-011/SC-001) by actively
  filling horizontal space with structure, not empty margins, without harming
  readability.
- **Alternatives considered**: Wider single column (A) — extra width becomes
  margin; full-bleed (B) — harms prose readability. Both rejected per the clarify
  Q2 answer (Option C).

## 5. Blue/white palette (with light + dark)

- **Decision**: Replace the current green accent tokens with a blue accent on a
  white/near-white ground in light mode, and a blue accent on dark ground in dark
  mode. Keep the existing CSS-variable + `prefers-color-scheme` structure; verify
  text/accent contrast meets WCAG AA.
- **Rationale**: Satisfies FR-009/SC-007 while preserving the existing theming
  mechanism (minimal change) and accessibility.
- **Alternatives considered**: Light-only blue/white (rejected — drops existing
  dark-mode support for no benefit).

## 6. Resume content source & data shape

- **Decision**: Populate `content/profile.json` with the owner-provided facts
  (name, roles brief as `tagline`, three `experience` entries, one `education`
  entry). Reuse the existing `Profile`/`Experience`/`Education` structs — **no
  schema change**. Remove all `TODO` placeholders. Skills retained/trimmed per
  owner; nothing placeholder is published.
- **Rationale**: Content-as-data constraint; the existing model already fits the
  provided facts, so adding/editing resume data needs no Go change.
- **Alternatives considered**: New structs/fields (rejected — unnecessary);
  embedding a PDF (rejected — owner removed it).

## 7. Testing approach

- **Decision**: Keep the `internal/site` `fstest`-based unit tests. Extract a
  small testable builder in `main.go` and add `main_test.go` that constructs the
  app from the **embedded** templates/content and asserts `GET /` returns 200,
  contains the identity brief, exposes an `id="about"` anchor, and renders the
  real experience/education content (no `TODO`).
- **Rationale**: Proves the real templates + real content parse and render
  (today's tests only exercise synthetic fixtures), satisfying the "tested
  routes" constraint for the changed presentation.
- **Alternatives considered**: Headless-browser visual test for "above the fold"
  (rejected — out of proportion; covered by the quickstart manual checks + the
  change-doc screenshots required by Constitution Principle III).
