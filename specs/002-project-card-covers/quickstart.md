# Quickstart / Validation: Project cards with cover images & click-through

Run/verify guide. Implementation details live in `tasks.md` and the code.

## Prerequisites

- Go 1.27+. From repo root `/Users/dawson/Documents/repos/homepage`.
- Owner-provided cover present: `content/child-of-light.jpg` (will be copied to `static/images/`).

## Run locally

```bash
go run . -dev        # live edit; open http://localhost:8080/projects
go vet ./... && go test ./...
go build -o /tmp/hp . && ls -lh /tmp/hp   # binary includes the embedded cover (~+0.5 MB)
```

## Validation scenarios (map to spec acceptance criteria)

| # | Scenario | Expected (spec ref) |
|---|---|---|
| 1 | On `/projects`, click a non-text part of a card (padding, image) | Navigates to that project's URL (FR-001, SC-001) |
| 2 | Tab to a card, press Enter | Navigates to the project; visible focus ring; screen reader announces the title as the link (FR-002, SC-002) |
| 3 | View the Child of Light card | Shows its cover image, title, description, links to `royalroad.com/fiction/156542/child-of-light` (FR-003, FR-006, SC-003/SC-004) |
| 4 | View the CharacterMap card | Renders cleanly with **no** image and no empty gap, still fully clickable (FR-004, FR-008) |
| 5 | Inspect the cover | Shown full/uncropped, not resized/re-encoded; served from `/static/images/child-of-light.jpg`; ~532 KB; `loading="lazy"` (FR-005, FR-007, SC-005) |
| 6 | Confirm no nested links | The card is one `<a>`; no `<a>` inside it (FR-002) |
| 7 | Resize 400px → wide | Cards/covers stay responsive, no horizontal body scroll; mixed cover/no-cover cards align acceptably |
| 8 | Byte check | `cmp content/child-of-light.jpg static/images/child-of-light.jpg` → identical (Principle VI: copied, not edited) |

## Done =

all scenarios pass · `go test ./...` green · cover displayed as-is · change doc with before/after screenshots prepared (Principle III) · reviewed, then push.
