# Phase 1 Contract: HTTP surface & navigation/anchor

This is a server-rendered web app. Its "contract" is the set of routes it serves
and the in-page navigation behavior. Routes are **unchanged** by this feature;
the nav/anchor behavior is new.

## HTTP routes (unchanged)

| Method | Path | Response |
|---|---|---|
| GET | `/` | 200 HTML — landing hero + `#about` resume section + featured projects |
| GET | `/projects` | 200 HTML — projects card grid (wider, Option C) |
| GET | `/healthz` | 200 `text/plain` — `ok` |
| GET | `/static/...` | 200 — embedded CSS/assets |
| GET | (anything else) | 404 HTML — themed not-found page |

No new routes. No resume-document endpoint (the PDF is not published).

## Page composition contract — `GET /`

Document order (top to bottom):
1. **Header/nav** (sticky): brand = name; links = "About", "Projects", plus
   professional `links`.
2. **Hero** (`min-height: 100svh`): identity brief only — name + roles. **No
   resume content.** Dominant blue/white. Contains the "About" control.
3. **`#about` resume section**: experience + education (and optional summary/
   skills), in Option C layout. Target of the "About" anchor;
   `scroll-margin-top` accounts for the sticky header.
4. **Featured projects** section.
5. **Footer**.

## Navigation / anchor contract (new)

| Context | "About" control target | Behavior |
|---|---|---|
| On `/` (home) | `#about` | Smooth-scroll to the resume section |
| On other pages (e.g. `/projects`) | `/#about` | Navigate home, then anchor to the resume section |

- The target choice is made in the shared `base.html` template using the existing
  `.Nav` value (`"home"` vs other); no handler/route change.
- Smooth scrolling is CSS `scroll-behavior: smooth`, disabled under
  `prefers-reduced-motion: reduce`.
- The `#about` element must exist on `/` so the anchor always resolves.

## Acceptance mapping

| Requirement | Verified by |
|---|---|
| FR-002 / FR-010 / FR-012 / SC-002 / SC-008 | "About" control scrolls to `#about` on `/`, and `/#about` from `/projects` |
| FR-008 / SC-006 | Hero fills first screen; no resume content above the fold |
| FR-001 / FR-011 / SC-001 | Wider container + grid on `/` and `/projects` |
| FR-003 / FR-004 / SC-003 / SC-005 | `#about` renders real experience/education, no `TODO` |
| FR-005 | No document route; no contact PII in output |
| FR-006 / SC-004 | 200px… 400px → ultrawide, no horizontal body scroll |
| FR-009 / SC-007 | Blue/white dominant; nav surfaces the resume section |
