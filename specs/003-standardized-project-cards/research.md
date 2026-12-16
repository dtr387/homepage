# Phase 0 Research: Standardized project cards & detail pages

All spec ambiguities were resolved during `/speckit-clarify` (see spec Clarifications), so
there are no open `NEEDS CLARIFICATION` items. This records the technical decisions that
shape Phase 1.

## 1. Whole-card link + independent secondary action (no nested `<a>`, no JS)

- **Decision**: Use the "stretched link" pattern. The card is a `position: relative`
  container (an `<article>`, not an `<a>`). The primary destination is a single `<a>` whose
  `::after` is `position: absolute; inset: 0`, making the entire card surface (including the
  cover image) clickable. The "project page" bubble and the GitHub chip are separate `<a>`
  elements given `position: relative; z-index: 1` so they sit above the stretched overlay
  and remain independently clickable/focusable.
- **Rationale**: Satisfies FR-001/004/007/008/009 — whole card (and image) opens the
  external destination, the bubble opens the detail page, neither triggers the other, both
  are real links (keyboard accessible, announced), and there is **no `<a>` nested inside an
  `<a>`** (the sibling links live in one positioned container). Works with zero JavaScript,
  matching the site's no-JS posture.
- **Alternatives considered**: (a) Wrapping the whole card in `<a>` and nesting the bubble
  `<a>` inside — invalid HTML, rejected. (b) A JS click handler on the card with
  `stopPropagation` on the bubble — adds JS and breaks middle-click/keyboard semantics,
  rejected.

## 2. Uniform card size with variable content

- **Decision**: Give every card the same height via the grid (`.cards { align-items:
  stretch }`) and clamp the card blurb to a fixed number of lines
  (`-webkit-line-clamp` with the standard `display:-webkit-box` + `line-clamp` fallback),
  so a longer blurb never makes a card taller. The cover panel keeps the fixed-width,
  text-height, `object-fit: cover` behavior from feature 002.
- **Rationale**: FR-002/SC-001 — all cards render at the same size regardless of content.
  Clamping keeps cards "small and clean"; the full text lives on the detail page.
- **Alternatives considered**: Hard-coded pixel height on the card (brittle across themes/
  font sizes) — rejected in favor of equal-height rows + line-clamp.

## 3. External links open in a new tab, safely

- **Decision**: External destinations (card primary link, GitHub chip, Royal Road, xanthua
  credit) use `target="_blank"` with `rel="noopener noreferrer"`. Internal navigation
  (detail pages, back-to-projects) uses no target (same tab).
- **Rationale**: FR-016 + security — `noopener` prevents the opened page from accessing
  `window.opener`; `noreferrer` avoids leaking the referrer. Keeps the homepage open behind
  external jumps.

## 4. Rendering the verbose description and the xanthua credit (no raw HTML)

- **Decision**: Model the verbose detail text as a plain-text `about` string rendered inside
  `<p>` (auto-escaped). Model the credit as a small structured object
  `credit: { role, name, url }` rendered as `{role} by <a href=url>{name}</a>` → "Cover art
  by xanthua". No `template.HTML` / raw-HTML injection anywhere.
- **Rationale**: FR-012 + Principle-aligned safety — owner content stays data, not markup;
  `html/template` escaping remains fully in force. The only link inside the description is
  the structured credit, so we never need to embed HTML in JSON.
- **Alternatives considered**: Storing `about` as an HTML snippet and rendering via
  `template.HTML` — unnecessary attack surface and harder to validate; rejected.

## 5. Per-project detail route

- **Decision**: Add `GET /projects/{slug}` using Go 1.22 pattern routing;
  `handleProjectDetail` reads `r.PathValue("slug")`, finds the matching project, and renders
  `project.html`; an unknown slug renders the existing 404 page with a 404 status. `GET
  /projects` (index) and `GET /{$}` (home) are unaffected; `GET /` remains the catch-all.
- **Rationale**: FR-006/FR-014. Pattern routing gives a clean slug segment without a
  router dependency, consistent with the existing `ServeMux` approach.
- **Alternatives considered**: Query param (`/projects?slug=`) — uglier URLs, rejected.
  Static per-project files — breaks the content-as-data constraint, rejected.

## 6. "Code project" detection and the GitHub link

- **Decision**: A project is a code project when its `repo` ("owner/name") field is set; the
  GitHub link/chip is rendered as `https://github.com/{repo}`. The `repo` field's purpose is
  broadened from "metadata sync only" to also driving the visible link (documented Principle
  V expansion). Projects without `repo` show no GitHub chip.
- **Rationale**: FR-010 — reuses one existing field as the single source of truth for the
  repo, avoiding a redundant second GitHub field. CharacterMap sets
  `repo: "dtr387/CharacterMap"`.
- **Alternatives considered**: A separate `github` full-URL field alongside `repo` — two
  fields naming the same repo, redundant and divergence-prone; rejected.

## 7. Removing the "Active" status

- **Decision**: Remove the `status` field from the `Project` struct, from
  `content/projects.json`, and from `PROJECT_FIELDS` in `tools/_content.py`; remove the
  status badge from the card markup and its CSS. Because the Go decoder uses
  `DisallowUnknownFields`, the struct and JSON must change together.
- **Rationale**: FR-003/SC-005 — the status conveyed nothing for this site.
- **Alternatives considered**: Keeping the field but hiding it — leaves dead data and schema
  cruft; rejected.

## 8. Card blurb vs. detail "about" content (per clarification: separate fields)

- **Decision**: `description` stays the brief **card blurb**; a new `about` holds the verbose
  **detail-page** text (falling back to `description` if `about` is empty). Child of Light's
  `about` is the owner-provided synopsis; its card blurb is a short teaser (the synopsis's
  first sentence, used verbatim — not newly written). CharacterMap's `about` defaults to its
  current description (owner can enrich later); its blurb is that same short line.
- **Rationale**: FR-005/FR-017 + the clarified "separate brief + full" decision. Using an
  existing sentence as the blurb avoids fabricating copy.
