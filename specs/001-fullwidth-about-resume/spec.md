# Feature Specification: Full-width layout & About me / resume section

**Feature Branch**: `001-fullwidth-about-resume`

**Created**: 2026-12-13

**Status**: Draft

**Input**: User description: "First, I'd like the website to use a larger amount of the page. Right now there's only a small amount in the center horizontally, let's try and use the full page. I've added a pdf of my resume to the content folder, create an 'About me' page with my resume on it as well as a summary of resume content in an easily readable page view."

## Clarifications

### Session 2026-12-14

- Q: How should the new About/resume content relate to the existing home page? → A: Keep the resume summary on the **main page** (lower down), not on a separate page; the primary nav "About" control scrolls the visitor down to that section. The first screen (hero) shows **no resume information** — instead a spacious blue/white landing with generous empty space and a brief identity line: "Dawson Rooney, author, game designer, software developer".
- Q: How should the content below the hero use the extra page width? → A: Option C — use the width via layout (a wider container plus multi-column/grid structure, e.g. a wider project-card grid and resume entries with dates/meta alongside content), while keeping each text block within a readable line length.
- Decision (scope change): The resume **document (PDF) will NOT be published** — the owner removed it from the content folder. The resume section instead shows only owner-provided professional facts (see Key Entities), which become the source of truth. No view/download of a resume document.
- Provided resume facts (source of truth): Identity brief "Dawson Rooney — author, game designer, software developer"; Education: University of Kansas, Computer Science graduate; Experience: Epic — Software Developer (2023–2025), TFL — Software Developer II (SDII) (2025–2026), Cryptograph Studios — Game Design Contractor (2026–Present).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Read an easy-to-scan resume summary (Priority: P1)

A visitor wants to quickly understand who the owner is and their professional
background. Using the "About" navigation control (or by scrolling), they reach a
clean, structured summary on the main page — work experience and education (and
a short identity brief) — laid out for fast reading directly on the page.

**Why this priority**: Making the owner's background legible at a glance is the
core value of the feature, and it works even if the layout and landing work are
not yet done.

**Independent Test**: Reach the resume summary section on the main page and
confirm the experience and education are readable as structured on-page content
and match the facts the owner provided.

**Acceptance Scenarios**:

1. **Given** a visitor on the main page, **When** they select "About" in the
   navigation, **Then** the page moves to the resume summary section (experience
   and education).
2. **Given** the resume summary section, **When** the visitor reads it, **Then**
   they can understand the owner's background at a glance.
3. **Given** the resume summary section, **When** it is published, **Then** its
   content matches the owner-provided facts (no contradictory or placeholder text).

---

### User Story 2 - A spacious landing that introduces the owner (Priority: P1)

A first-time visitor sees, above the fold, a clean and uncluttered landing:
generous open space in a blue/white theme and a short identity brief — "Dawson
Rooney, author, game designer, software developer" — with no resume detail
competing for attention. A clear "About" control lets them move down to the
resume when they are ready.

**Why this priority**: The first screen is the visitor's first impression and
frames everything else; the owner specifically wants a spacious, branded landing
rather than resume detail up front.

**Independent Test**: Load the main page on a typical desktop viewport and
confirm the first screen shows only the identity brief and open space (no resume
content), in a blue/white theme, with a control that moves to the resume.

**Acceptance Scenarios**:

1. **Given** a first-time visitor, **When** the main page loads, **Then** the
   first screen shows the identity brief and ample empty space, with no resume
   information visible.
2. **Given** the landing, **When** the visitor selects the "About" control,
   **Then** the resume section is brought into view on the same page.
3. **Given** the landing, **When** viewed, **Then** the dominant colors are blue
   and white.

---

### User Story 3 - A site that uses more of the page width (Priority: P3)

A visitor on a wide screen sees the site make active use of the available
horizontal space — via a wider container and multi-column/grid layout — rather
than a narrow column of content floating in the center, while each block of text
stays comfortably readable.

**Why this priority**: A visual/layout improvement that raises polish across the
whole site; valuable but not blocking the resume content itself.

**Independent Test**: View each page on a wide desktop screen and confirm content
actively fills more of the width (grids/columns, not just wide empty margins)
while remaining readable; view on a phone and confirm it still reads well.

**Acceptance Scenarios**:

1. **Given** a wide desktop screen, **When** the visitor views any page, **Then**
   the content uses materially more horizontal space than today's narrow column,
   via multi-column/grid layout rather than empty margin.
2. **Given** a phone-width screen, **When** the visitor views any page, **Then**
   the content remains readable with no horizontal scrolling of the page body.
3. **Given** very long lines of prose, **When** displayed on a very wide screen,
   **Then** line length stays within a comfortable reading range.

---

### Edge Cases

- How does the wider, multi-column layout behave at extreme widths (ultra-wide
  monitors) and at small phone widths? Readability and column stacking must hold
  at both ends.
- What is shown before any resume content has been finalized? The page must not
  publish placeholder ("TODO") text publicly.
- Smooth scrolling triggered by the "About" control MUST respect the visitor's
  reduced-motion preference (no forced animation), and must behave sensibly if
  the page is shorter than one screen.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The site MUST present its content using more of the available
  horizontal space on larger viewports, rather than a single narrow centered
  column, while keeping text readable.
- **FR-002**: The resume summary MUST live as a section on the main page (not a
  separate page). The primary navigation MUST provide an "About" control on every
  page that moves the visitor to that section.
- **FR-003**: The main page MUST present a readable, structured resume summary
  including at least work experience and education; it MAY include a short
  identity/professional summary and skills when the owner supplies them.
- **FR-004**: The published resume content MUST accurately reflect the facts the
  owner has provided (the source of truth recorded in Clarifications / Key
  Entities); no contradictory or placeholder content may be published.
- **FR-005**: The resume document (PDF) MUST NOT be published, and the published
  resume content MUST NOT expose personal contact details (no email, phone, or
  address). A professional link (e.g., LinkedIn) MAY be added later only if the
  owner requests it.
- **FR-006**: All layout changes MUST remain responsive and readable from phone
  width (~400px) up to large desktop widths, with no horizontal scrolling of the
  page body.
- **FR-007**: Navigation MUST clearly surface the resume section and MUST NOT
  present a dead or placeholder resume view to visitors.
- **FR-008**: The first screen (above the fold on a typical desktop viewport)
  MUST present a spacious landing with generous empty space and MUST NOT display
  resume information; it MUST show the identity brief "Dawson Rooney, author,
  game designer, software developer".
- **FR-009**: The site MUST use a blue-and-white color theme as its dominant
  palette.
- **FR-010**: Selecting the "About" navigation control MUST move the visitor to
  the resume section on the same page (e.g., smooth in-page scroll), respecting
  reduced-motion preferences.
- **FR-011**: The wider layout MUST actively use horizontal space through
  multi-column/grid structure (e.g., a wider project-card grid; resume entries
  with dates/meta set alongside their content), while keeping each text block
  within a readable line length.

### Key Entities *(include if data involved)*

- **Resume summary content**: The structured, human-readable professional
  information shown in the resume section, provided directly by the owner and
  serving as the source of truth:
  - **Identity brief**: "Dawson Rooney — author, game designer, software developer"
  - **Education**: University of Kansas — Computer Science graduate
  - **Experience**:
    - Epic — Software Developer (2023–2025)
    - TFL — Software Developer II (SDII) (2025–2026)
    - Cryptograph Studios — Game Design Contractor (2026–Present)
  - **Skills** (optional): to be supplied/confirmed by the owner.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: On a ~1440px-wide screen, the main content occupies a materially
  larger share of the page width than today (today it is capped at ~760px), using
  multi-column/grid layout rather than empty margin, while prose line length
  stays within a comfortable reading range.
- **SC-002**: A visitor can reach the resume section from any page in a single
  action (the "About" control).
- **SC-003**: A visitor can understand the owner's professional background from
  the on-page summary alone.
- **SC-004**: Every page remains usable and readable at 400px width with no
  horizontal scrolling of the page body.
- **SC-005**: 100% of the published resume content is consistent with the
  owner-provided facts, with zero placeholder ("TODO") text visible to visitors.
- **SC-006**: On first load (typical desktop viewport), the visitor sees only the
  identity brief and open space above the fold — zero resume content is visible
  until they scroll or use the "About" control.
- **SC-007**: Blue and white are the dominant colors of the landing and the site.

## Assumptions

- There is no separate About page: the resume summary lives on the main page
  below a spacious landing hero, and the primary navigation's "About" control
  scrolls the visitor to that section.
- No resume document is published; the resume section is built entirely from the
  owner-provided facts recorded above, which are the source of truth and are
  verified for accuracy before publishing (per the project constitution).
- The identity brief ("Dawson Rooney, author, game designer, software developer")
  and the blue/white theme are intended to be public — the owner's explicit choice.
- Light/dark theming is retained, with the palette shifted to blue/white (blue
  accents) unless specified otherwise.
- The wider layout applies site-wide (main page and projects), using
  multi-column/grid structure (Option C) with a readability cap retained for long
  prose so line length stays comfortable on very wide screens.
- Existing `content/profile.json` skills may be retained or updated by the owner;
  no placeholder/`TODO` content is published.
- The large portrait image present in the content folder is out of scope unless
  explicitly requested.
- Content remains file-based; no backend or database is introduced.
