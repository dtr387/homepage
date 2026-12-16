# Quickstart: Validate standardized cards & detail pages

Validation guide for feature 003. Run from the repo root
(`/Users/dawson/Documents/repos/homepage`).

## Prerequisites

- Go 1.22+ and Python 3 installed.
- Owner-provided content already captured in the spec (Dependencies): CharacterMap repo,
  xanthua URL, Child of Light "About Fiction" text.

## Automated gates (must pass before review)

```sh
python3 tools/validate.py     # content schema (no "status"; new fields accepted)
go vet ./...
go test ./...
```

Expected: content OK; vet clean; all tests pass, including the new detail-route and
card-markup tests.

## Run locally

```sh
go run .                      # serves on :8080 (or $PORT)
```

## Scenario checks (map to spec user stories)

### US1 — standardized, uniform cards
1. Open `http://localhost:8080/projects`. Confirm: every card is the same size regardless of
   text length; cover on the left; title + brief blurb + plain tags on the right; **no
   "Active" badge** anywhere.
2. Click the cover image, then (reload) click an empty part of a card → both open the
   project's external destination in a **new tab**; the homepage tab stays open.
   ```sh
   curl -s localhost:8080/projects | grep -i 'aria-label'      # card primary links present
   curl -s localhost:8080/projects | grep -ic 'status-active'  # expect 0
   ```

### US2 — detail pages via the bubble
3. On a card, click the **"project page" bubble** → the project's detail page
   (`/projects/<slug>`) opens in the **same tab**, and the external destination does NOT also
   open.
4. On the detail page confirm: title, cover, full description, tags, a live-project link
   (new tab), a GitHub link for code projects (new tab), and a "← Projects" link back.
   ```sh
   curl -s -o /dev/null -w "%{http_code}\n" localhost:8080/projects/charactermap   # 200
   curl -s -o /dev/null -w "%{http_code}\n" localhost:8080/projects/child-of-light # 200
   curl -s -o /dev/null -w "%{http_code}\n" localhost:8080/projects/nope           # 404
   ```
5. Keyboard: Tab through a card and confirm the card link and the bubble are both reachable
   and separately activatable (Enter), with no trapped/duplicate navigation.

### US3 — tags, GitHub link, Child of Light content
6. CharacterMap shows a **GitHub** link that opens `https://github.com/dtr387/CharacterMap`.
   ```sh
   curl -s localhost:8080/projects/charactermap | grep -i 'github.com/dtr387/CharacterMap'
   ```
7. Child of Light shows exactly the tags **Sci-fi / Action / Adventure / Female Lead**, its
   description matches the owner-provided "About Fiction" synopsis, and a **"Cover art by
   xanthua"** credit links to `https://x.com/xanthua` (new tab).
   ```sh
   curl -s localhost:8080/projects/child-of-light | grep -i 'x.com/xanthua'
   curl -s localhost:8080/projects/child-of-light | grep -i 'Female Lead'
   ```

## Visual / responsive check

- Desktop: cards uniform; detail pages readable. Phone (~400px): cards remain usable (cover
  stacks per the existing responsive rule); detail pages reflow.
- Light and dark themes both legible.

## Deploy verification (after push)

- Confirm `https://dskrybe.com/projects`, a detail page (e.g.
  `https://dskrybe.com/projects/child-of-light`), and the GitHub/xanthua links are live and
  correct (background curl poll as in prior features).
