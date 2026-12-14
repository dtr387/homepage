# Phase 1 Contract: card markup & cover-asset serving

Routes are **unchanged**. This feature changes card markup and adds a static
image asset served by the existing handler.

## HTTP routes (unchanged)

| Method | Path | Response |
|---|---|---|
| GET | `/` | 200 HTML — hero + `#about` + featured project cards |
| GET | `/projects` | 200 HTML — all project cards |
| GET | `/static/images/child-of-light.jpg` | 200 `image/jpeg` — cover asset (via existing static handler) |
| GET | `/static/...` | 200 — other embedded assets |
| GET | `/healthz` | 200 `ok` |
| GET | (other) | 404 |

No new routes; covers ride the existing `/static/` file server.

## Card markup contract (new)

Each project card is a single block-level link:

```
<a class="card" href="{project.url}" aria-label="{project.title}">
  {if project.cover}<img class="card-cover" src="{project.cover}" alt="" loading="lazy">{/if}
  <h3>{project.title}</h3>
  {if project.status}<span class="status status-{status}">{status}</span>{/if}
  <p>{project.description}</p>
  {if project.tags}<ul class="tags">…</ul>{/if}
</a>
```

- The `<a>` is the whole click target (FR-001); it is keyboard-focusable and
  activatable by default (FR-002); its accessible name is the title, set via `aria-label`.
- The cover `<img>` is rendered only when `cover` is non-empty (FR-003/FR-004),
  with `alt=""` (decorative) and `loading="lazy"`.
- **No interactive element is nested inside the card link** — the former
  `repo` sub-link is removed from the card (FR-002, no nested links).
- Applies to both the home featured cards and the projects-page cards.

## Acceptance mapping

| Requirement | Verified by |
|---|---|
| FR-001 / SC-001 | clicking anywhere on a `.card` link navigates to `url` |
| FR-002 / SC-002 | card is a single `<a>`, keyboard-focusable, named by title, no nested links; `:focus-visible` ring |
| FR-003 / SC-003 | card renders `<img class="card-cover">` when `cover` set |
| FR-004 / FR-008 / SC-003 | coverless card (CharacterMap) renders cleanly, no `<img>`, still a link |
| FR-005 / FR-007 / SC-005 | cover shown full/as-is (no crop/resize), lazy-loaded; served copy is a byte-identical ~532 KB JPEG |
| FR-006 / SC-004 | Child of Light card present, links to the Royal Road URL, shows its cover |
