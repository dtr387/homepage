# Change Document — Project cards with cover images & click-through

**Feature**: `002-project-card-covers` · **Branch**: `002-project-card-covers`
· **Date**: 2026-12-14 · **Type**: Moderate/major change (Constitution Principle III)

## What changed (overall)

Project cards are now **fully clickable** (the whole card is a single link) and
can show an optional **cover image**. Added the **"Child of Light"** project
(fiction on Royal Road) using the owner-provided cover. The cover is used **as-is**
per Principle VI (byte-for-byte copy, displayed full/uncropped). CharacterMap
stays coverless to exercise the no-cover path.

## What changed since the last spec

First implementation of spec 002. Prior state (spec 001): cards were an
`<article>` with only the title linked, no cover image, and the projects page
showed a private-repo sub-link.

## Before / After (mockup)

- **After** (new `/projects` cards, with the real cover embedded): https://claude.ai/artifact/PQjEFChGZNWzWYREauWghU
- Before: coverless `<article>` cards with a title-only link (see the live site prior to this branch).

(Add real browser screenshots at desktop/mobile before final sign-off if a browser is available.)

## Files changed

| File | Change |
|---|---|
| `internal/site/site.go` | `Project` struct gains an optional `Cover string` (`json:"cover"`) field with a purpose comment |
| `tools/_content.py` | Validator's `PROJECT_FIELDS` gains `cover` (keep the Python tooling schema in sync with the Go struct) |
| `templates/home.html` | Featured card → single block-level `<a class="card">` with an optional `{{if .Cover}}` cover `<img>` and a `.card-body` wrapper |
| `templates/projects.html` | Project card → single block-level `<a class="card">` with optional cover `<img>`; **removed** the inner `{{if .Repo}}` sub-link (no nested links) |
| `static/css/style.css` | `.card` as a link (block, `overflow:hidden`, no underline, `:focus-visible` ring); `.card-cover` full-width/natural-height (no crop — Principle VI); `.card-body` padding; `.cards { align-items:start }` |
| `content/projects.json` | Added the Child of Light project (cover + Royal Road URL + tags); CharacterMap unchanged (coverless) |
| `.gitignore` | Ignore the `content/` image drop-zone (`*.png/*.jpg/*.jpeg/*.webp`); served copies live in `static/images/` |
| `main_test.go` | Added `TestEmbeddedProjectCards` (cover `<img>`, card-as-link, coverless CharacterMap, repo sub-link gone, cover asset served) |

## Files created

| File | Purpose |
|---|---|
| `static/images/child-of-light.jpg` | The cover, **byte-for-byte copy** of the owner's `content/child-of-light.jpg` (unedited); tracked in git and embedded via `//go:embed static`, served at `/static/images/child-of-light.jpg` |
| `specs/002-project-card-covers/CHANGES.md` | This change document |

## Methods / functions changed

- `internal/site/site.go` → **`Project`** struct: added `Cover` field (optional). No
  function logic changed; `loadContent`, `Routes`, handlers, and `render` are
  untouched (Principle V preserved).
- `main_test.go` → **`TestEmbeddedProjectCards`** *(new)*.

## Reasoning

Implements spec 002 FR-001…FR-008: whole-card click target (FR-001/FR-002),
optional cover slot with graceful coverless cards (FR-003/FR-004/FR-008), the
cover shown as-is and lazy-loaded (FR-005/FR-007, Principle VI), and the Child of
Light project linking to Royal Road with its cover (FR-006). The `content/`
drop-zone is gitignored so only the served `static/` copy is tracked (analysis
finding I1).

## Verification

- `go vet ./...` clean; `go test ./...` passes (incl. `TestEmbeddedProjectCards`).
- Content validates (`python3 tools/validate.py`).
- Byte-identical cover: `cmp content/child-of-light.jpg static/images/child-of-light.jpg` → identical (Principle VI).
- Live smoke: `/projects` shows two card links (CharacterMap → map.dskrybe.com, Child of Light → Royal Road) with one cover image; cover asset served as `image/jpeg` (544741 bytes); home featured card is a link.

## Notes / follow-ups

- Child of Light description is a factual placeholder ("My fiction, published on
  Royal Road.") because Royal Road blocked an automated synopsis fetch (403) and
  no blurb was supplied. The owner can provide a richer blurb to swap in — not
  fabricated.
- Review pass (reviewer verdict APPROVE, no security issues): added
  `aria-label="{title}"` to each card link for a concise accessible name, added a
  home-featured-card link assertion to `main_test.go`, and corrected the
  accessible-name note in `research.md`/`contracts/routes.md`. The retained `Repo`
  field is intentional (data-only, documented in `data-model.md`).
