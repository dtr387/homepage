# Quickstart / Validation: Full-width layout & About me / resume section

How to run the site and validate this feature end-to-end. Implementation details
live in `tasks.md` (Phase 2) and the code; this is a run/verify guide.

## Prerequisites

- Go 1.27+ (already installed).
- From repo root `/Users/dawson/Documents/repos/homepage`.

## Run locally

```bash
go run . -dev          # dev mode: reads templates/static/content from disk (live edit)
# open http://localhost:8080
```

```bash
go vet ./... && go test ./...   # must pass before review (constitution)
go build -o /tmp/homepage .     # production build sanity
```

## Validation scenarios (map to spec acceptance criteria)

Run these in a browser against `http://localhost:8080`.

| # | Scenario | Expected (spec ref) |
|---|---|---|
| 1 | Load `/` on a desktop window | First screen shows **only** the brief "Dawson Rooney — author, game designer, software developer" and open space; **no** experience/education visible (FR-008, SC-006) |
| 2 | Click **About** in the nav on `/` | Page smooth-scrolls down to the resume section (`#about`) (FR-002, FR-010, SC-002/SC-008) |
| 3 | Read the resume section | Experience (Cryptograph Studios, TFL, Epic) + education (University of Kansas, Computer Science) render clearly; **no `TODO`** text (FR-003, FR-004, SC-003/SC-005) |
| 4 | Resize to a wide (~1440px) window | Content fills more width via grid/columns, not empty margins; prose stays readable (FR-001, FR-011, SC-001) |
| 5 | Resize to ~400px (phone) | Layout stacks; readable; **no horizontal scroll** of the body (FR-006, SC-004) |
| 6 | From `/projects`, click **About** | Navigates to `/#about` and lands on the resume section (FR-002) |
| 7 | Inspect colors | Blue + white dominate the landing and site (FR-009, SC-007) |
| 8 | OS "reduce motion" on, click About | Jump is instant (no animated scroll) (FR-010 edge case) |
| 9 | Confirm no resume document | No link to a PDF; no `/static/*.pdf`; no contact email/phone/address in output (FR-005) |

## Post-run (to see it live on the real app)

Optionally use the `run` skill, or build + run the binary and spot-check, then
capture **before/after screenshots** (desktop landing, resume section, wide, and
mobile) for the Constitution Principle III change document before pushing.

## Done = all 9 scenarios pass + `go test ./...` green + change doc with screenshots prepared.
