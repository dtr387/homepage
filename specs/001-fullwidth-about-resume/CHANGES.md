# Change Document — Full-width layout & About me / resume section

**Feature**: `001-fullwidth-about-resume` · **Branch**: `001-fullwidth-about-resume`
· **Date**: 2026-12-14 · **Type**: Major change (per Constitution Principle III)

## What changed (overall)

The single-page site was redesigned so the first screen is a **spacious
blue/white landing hero** showing only the identity brief ("Dawson Rooney —
author, game designer, software developer") with no resume content. An **"About"
control scroll-jumps** to an in-page **`#about` resume section** (work experience
+ education + skills), and the whole site now uses a **wider, multi-column
layout** (Option C) instead of a narrow 760px centered column. No resume
document (PDF) is published; resume content comes from `content/profile.json`.

## What changed since the last spec

This is the first implementation of spec 001; "since last spec" = the previously
live site (green accent, 760px column, resume-style content on the landing page,
tagline "Software Engineer").

## Before / After (mockups)

- **Before** (previous live design): https://claude.ai/artifact/7uf9qjJkL2uzCphb95KoBz
- **After** (this redesign): https://claude.ai/artifact/5UroxTvCN3FeocStJtcjsu

Both adapt to light/dark. The "After" mockup is the real rendered HTML + the new
stylesheet. (Add real browser screenshots at desktop/mobile if a browser is
available before final sign-off.)

## Files changed

| File | Change |
|---|---|
| `content/profile.json` | Real resume data: name "Dawson Rooney", tagline roles, 3 experience entries (Cryptograph Studios, TFL, Epic), education (University of Kansas, Computer Science); all `TODO` placeholders removed; `email` left empty |
| `templates/base.html` | "About" nav is now an in-page anchor (`#about` on home, `/#about` elsewhere); header made sticky; footer wrapped in `.container`; `main` no longer forces a container (sections own their width) |
| `templates/home.html` | Restructured into: spacious hero (brief only) → `#about` resume section (experience / education / skills) → featured projects |
| `templates/projects.html` | Section wrapped in `.container` (since `main` no longer does) |
| `templates/404.html` | Uses the new hero layout/classes |
| `static/css/style.css` | Full restyle: blue/white palette (light + dark); wider container (`--maxw-wide` 1180px) + prose measure; sticky header; smooth scroll with `prefers-reduced-motion` fallback; `100svh` hero; Option C resume grid; wider cards grid; responsive stacking at ≤720px |
| `main.go` | Extracted `newHandler`; narrowed the content embed to `content/*.json` |

## Files created

| File | Purpose |
|---|---|
| `main_test.go` | Smoke test that builds the app from the **embedded** assets and asserts `GET /` renders the identity brief, the `#about` anchor, real experience/education, and no `TODO`; `GET /healthz` returns `ok` |
| `specs/001-fullwidth-about-resume/CHANGES.md` | This change document |

## Methods / functions changed

- `main.go` → **`newHandler(dev bool) (http.Handler, error)`** *(new)* — builds the
  site handler from the chosen asset source (embedded vs on-disk) so tests can
  construct the real app without starting a server.
- `main.go` → **`main()`** — now delegates handler construction to `newHandler`.
- `main.go` → content embed directive changed from `//go:embed content` to
  `//go:embed content/*.json` so the large `content/*.png` portrait is **not**
  baked into the binary (kept the build at ~12 MB instead of ~44 MB).
- `internal/site/site.go` — **unchanged**; routes, handlers, and render keep their
  existing documented behavior (Constitution Principle V: no repurposing).

## Reasoning

Implements spec 001 FR-001…FR-011: a branded, spacious first impression
(FR-008/FR-009), resume reachable in-page via a scroll control
(FR-002/FR-010/FR-012), real structured resume content with no placeholders
(FR-003/FR-004), no published document or contact PII (FR-005), and active use of
page width via grid layout while staying readable and responsive
(FR-001/FR-006/FR-011).

## Verification

- `go vet ./...` clean; `go test ./...` passes (incl. new `main_test.go`).
- Live smoke: `/` 200 (brief + `#about` + real roles/education, no `TODO`),
  `/projects` 200, `/healthz` `ok`, unknown path 404.
- No `.pdf` references; no email/phone/address PII in content; no PDF file present.
- Quickstart scenarios walked locally; reduced-motion + 400px mobile behavior via CSS.
