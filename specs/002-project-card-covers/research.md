# Phase 0 Research: Project cards with cover images & click-through

No open `NEEDS CLARIFICATION` after the spec. Technical decisions below.

## 1. Whole-card click target

- **Decision**: Render each card as a single block-level link: `<a class="card" href="{{.URL}}">…</a>` wrapping the cover, title (plain text, not a nested `<a>`), description, and tags.
- **Rationale**: One real link = the entire card is clickable and keyboard-focusable/activatable for free, with the title text as its accessible name; no invalid nested-link markup (FR-001/FR-002). Works without JavaScript.
- **Alternatives considered**: "Stretched link" (`position: relative` card + title `<a>` with an absolutely-positioned `::after`) — more CSS, needed only when a card must keep *other* interactive children; our cards have none now (the project-page repo sub-link is removed). Keeping only the title linked — rejected, fails FR-001.
- **Follow-on**: Remove the `{{if .Repo}}…<a>…</a>` sub-link from the projects card template so no link can nest inside the card link.

## 2. Displaying the cover "as-is" (Principle VI)

- **Decision**: Show the cover full-width at its natural aspect: `.card-cover img { width: 100%; height: auto; display: block; }`, rounded to match the card's top corners, `loading="lazy"`. No `object-fit: cover`, no fixed crop box, no resizing.
- **Rationale**: Principle VI forbids editing provided materials. `object-fit: cover` would *visually crop* the image; a fixed aspect box would letterbox/crop. Natural display shows the whole cover unaltered. Cards in the grid may differ in height — acceptable with CSS grid auto rows.
- **Alternatives considered**: `object-fit: cover` in a 3:2 banner (rejected — crops a 2:3 book cover badly and conflicts with "as-is"); `contain` with fixed height (rejected — adds letterbox bars, still constrains).

## 3. Serving & embedding the cover image

- **Decision**: Place the served copy at `static/images/child-of-light.jpg`; reference it as `/static/images/child-of-light.jpg`. The existing static handler serves it; `//go:embed static` (recursive) bakes it into the binary.
- **Rationale**: Reuses the current static-file route with zero routing changes; the file is tracked in git (`static/` is not ignored, unlike `content/*.png`) and embedded for the single-binary deploy. Copying the file does not alter its bytes (Principle VI respected).
- **Alternatives considered**: Serving from `content/` via a new route + widening the content embed (rejected — more code; the content embed is intentionally JSON-only). Leaving the image in `content/` as `.jpg` (works for git but is **not** embedded/served, so rejected).

## 4. Project schema: optional cover field

- **Decision**: Add `Cover string json:"cover"` to the `Project` struct; empty when a project has no cover. Templates render the `<img>` only when `Cover` is non-empty.
- **Rationale**: Minimal, backward-compatible (CharacterMap simply omits it). Required because the JSON decoder uses `DisallowUnknownFields`, so the field must exist before `projects.json` can carry it. One-time schema extension; afterward covers are pure data.
- **Alternatives considered**: Deriving a cover by slug convention (rejected — implicit, surprising); a separate covers manifest (rejected — over-engineered).

## 5. "Child of Light" description & tags (no fabrication)

- **Decision**: Use the owner's blurb if provided; otherwise take the official synopsis/genres from the Royal Road page at implementation time (text, which Principle VI does not restrict). Do not invent plot or genre details.
- **Rationale**: Accuracy (Constitution Principle IV) — published content must reflect the real work, not guesses.
- **Alternatives considered**: Writing a plausible-sounding description from the title (rejected — fabrication).

## 6. Accessibility of the linked card

- **Decision**: Because the card link wraps the whole body, set an explicit `aria-label="{title}"` on the `<a>` so its accessible name is just the title (otherwise the name would be the concatenation of title + status + description + tags); the cover `<img>` uses `alt=""` (decorative). Add a visible `:focus-visible` ring on `.card`.
- **Rationale**: One clear, non-redundant link name; keyboard users get an obvious focus indicator (FR-002).
- **Alternatives considered**: `alt="{{.Title}} cover"` (rejected — duplicates the title inside the same link).
