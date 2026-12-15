# Feature Specification: Project cards with cover images & click-through

**Feature Branch**: `002-project-card-covers`

**Created**: 2026-12-14

**Status**: Draft

**Input**: User description: "Project cards should have space for a cover image, the card themselves should take the user to the page on click. Add a project for my fiction 'Child of Light' https://www.royalroad.com/fiction/156542/child-of-light and use the new image in the content folder for the cover photo. If it is too large let me know and I will resize it. Add to constitution no image generation no image editing for provided materials."

> Note: the request also asks to amend the project constitution ("no image
> generation, no image editing for provided materials"). That is a governance
> change handled outside this spec; it is reflected here only as an assumption/
> dependency that governs how cover images are handled (used as-is, never edited).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Click anywhere on a project card to open it (Priority: P1)

A visitor browsing projects wants to open a project without hunting for a small
link. Clicking anywhere on a project card takes them to that project's
destination.

**Why this priority**: The whole-card click target is the core interaction
change and improves every project card immediately.

**Independent Test**: On the projects page and the home featured section, click a
non-text area of a card and confirm it navigates to the project's URL; confirm it
also works via keyboard.

**Acceptance Scenarios**:

1. **Given** a project card, **When** the visitor clicks anywhere on it (not only
   the title), **Then** they are taken to the project's destination.
2. **Given** a project card, **When** a keyboard user focuses it and activates it,
   **Then** they are taken to the project's destination, and assistive technology
   conveys the destination.

---

### User Story 2 - Project cards show a cover image (Priority: P1)

A visitor sees a cover image on project cards that have one, making the index more
visual; cards without a cover still look clean.

**Why this priority**: Cover art is the headline visual change requested and is
what makes the new project shine.

**Independent Test**: View a project that has a cover and confirm the image shows
in the card; view a project without a cover (e.g. CharacterMap) and confirm the
card renders cleanly with no broken or empty image area.

**Acceptance Scenarios**:

1. **Given** a project with a cover image, **When** its card is shown, **Then** the
   cover image is displayed within the card.
2. **Given** a project without a cover image, **When** its card is shown, **Then**
   the card renders cleanly with no broken image or empty gap.
3. **Given** a provided cover image, **When** it is displayed, **Then** it is shown
   as-is (not cropped, edited, or generated).

---

### User Story 3 - Add the "Child of Light" project (Priority: P2)

A visitor can find the owner's fiction "Child of Light" as a project card that
shows its cover and links to the Royal Road page.

**Why this priority**: Delivers the specific new project, but depends on US1/US2
being in place and on the cover asset being provided.

**Independent Test**: Confirm a "Child of Light" card appears, shows its cover, and
clicking it opens https://www.royalroad.com/fiction/156542/child-of-light.

**Acceptance Scenarios**:

1. **Given** the projects index, **When** the visitor views it, **Then** a "Child of
   Light" card is present.
2. **Given** the "Child of Light" card, **When** the visitor clicks it, **Then** the
   Royal Road fiction page opens.
3. **Given** the owner has provided a suitable cover image, **When** the card shows,
   **Then** that cover is displayed.

---

### Edge Cases

- A card's cover image fails to load or is missing → the card must not show a
  broken image; it degrades to the no-cover clean layout.
- A provided cover image is too large or otherwise unsuitable → the system reports
  this to the owner for them to resize/replace; it never edits the image itself.
- Nested interactive elements: a card is a single click target, so it must not
  produce invalid or conflicting links (e.g. a link inside a link).
- Cards mix projects with and without covers → the layout stays consistent.
- External destinations (e.g. Royal Road) open correctly from the card.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Each project card MUST be clickable as a whole — activating any
  non-interactive part of the card navigates to the project's destination URL.
- **FR-002**: Whole-card activation MUST be keyboard accessible and MUST expose the
  destination to assistive technology (the card behaves as a single link/control,
  with no invalid nested-link markup).
- **FR-003**: Project cards MUST provide space to display a cover image for
  projects that have one.
- **FR-004**: When a project has no cover image, its card MUST render cleanly with
  no broken image and no empty image gap.
- **FR-005**: The system MUST NOT edit a provided cover image's content, swap it
  for a different image, or generate one, and MUST NOT modify the source file. It
  MAY fit the image to its container in presentation code (sizing, scaling,
  `object-fit`, positioning) so it fits the card without breaking styling — per
  constitution v1.3.0, Principle VI. (Amended 2026-12-14: display-time fitting is
  allowed; earlier wording forbade all cropping.)
- **FR-006**: A "Child of Light" project MUST be added that links to
  https://www.royalroad.com/fiction/156542/child-of-light and displays its cover
  image, provided by the owner as `content/child-of-light.jpg` (1146×1771, ~532 KB),
  used as-is per Principle VI.
- **FR-007**: Cover images MUST be served at a size appropriate for web display so
  they do not degrade page load; oversized source images are flagged to the owner
  for resizing, not auto-resized.
- **FR-008**: Existing project cards without a cover (e.g., CharacterMap) MUST
  continue to work and remain fully clickable.

### Key Entities *(include if data involved)*

- **Project**: gains an optional **cover image** reference (a project may or may
  not have one). Existing fields (title, description, destination URL, tags,
  status, featured) are unchanged in meaning.
- **Cover image asset**: an owner-provided image file for a project, displayed
  as-is; stored in a location that is version-controlled and served by the site,
  at web-appropriate dimensions.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Clicking anywhere on a project card opens the project in a single
  action.
- **SC-002**: Every project card is reachable and activatable by keyboard, and its
  destination is announced by assistive technology.
- **SC-003**: Projects with a cover show it on their card; projects without a cover
  show a clean card with no broken image — verified across a mixed set.
- **SC-004**: The "Child of Light" card is present and opens the correct Royal Road
  URL.
- **SC-005**: Cover images do not noticeably slow page load (no oversized image is
  shipped); any provided image exceeding a web-appropriate size is reported to the
  owner instead of being altered.

## Assumptions

- Cover images are optional per project; only projects with a provided cover show
  one. CharacterMap currently has none and stays coverless.
- Per the owner's new governance rule (no image generation, no editing of provided
  materials — being added to the constitution), the system uses provided images
  exactly as given and reports unsuitable ones rather than editing them.
- The owner has provided the "Child of Light" cover at web-appropriate size
  (`content/child-of-light.jpg`, 1146×1771, ~532 KB), used as-is per Principle VI.
- "Child of Light" is added to the projects list; whether it is also featured on
  the home page is the owner's choice — defaulted to not featured (appears on the
  projects page) unless the owner says otherwise.
- The "Child of Light" description and tags are supplied by the owner or taken from
  the source page; they are not fabricated.
- Cover image assets will live in a tracked, served location (today `content/*.png`
  is gitignored and only JSON content is embedded — the exact asset location is an
  implementation detail for planning).
- Content remains file-based; no backend or database is introduced.
