# Feature Specification: Standardized project cards & per-project detail pages

**Feature Branch**: `003-standardized-project-cards`

**Created**: 2026-12-15

**Status**: Draft

**Input**: User description: "Project cards should be standardized. They should have space for an image on the left, a title on the right with a description as well as some brief tags on what was used to build them or describing the project. 'Active' tag should not exist. Clicking the picture or the card should take the user to the associated page if available. For code projects replace the 'Active' tab with a 'github' tab to link to the github. For Child of Light replace 'Fiction' and 'Royal Road' with 'Sci-fi' 'Action' 'Adventure' 'Female Lead' and replace the description with the 'About Fiction' section of the linked page including the hyperlink to xanthua's twitter. Cards should be uniform in size — each project links to its own page on the homepage website where a fuller description and other information live, keeping the cards small and clean and giving a place to link GitHub and talk about the project. Add a project-page bubble on the card: the entire card links to the actual project, but clicking the bubble opens the more verbose project page."

## Clarifications

### Session 2026-12-15

- Q: When opening a project's external destination (live project, GitHub, Royal Road), new tab or same tab? → A: New tab — external destinations open in a new browser tab; internal navigation (detail pages, projects index) stays in the same tab.
- Q: How are the brief (card) and full (detail-page) descriptions modeled? → A: Separate fields — each project has a short card blurb AND a separate fuller description used on its detail page.
- Q: What does the CharacterMap "GitHub" tag link to? → A: A public GitHub repository URL, owner-provided (to be supplied before implementation — see Dependencies).
- Q: xanthua's Twitter/X link for the Child of Light description? → A: `https://x.com/xanthua`, shown as a "Cover art by xanthua" credit line beneath the description (xanthua links to the X profile). Owner also provided the CharacterMap repo URL and the verbatim About Fiction text (see Dependencies).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Standardized, uniform project cards (Priority: P1)

A visitor browsing the projects index sees a clean, consistent grid: every card is the
same size regardless of how much text a project has. Each card has the cover image on
the left and, on the right, the project title, a brief description, and a few short tags
describing what the project is or what it was built with. There is no "Active" badge.
Clicking anywhere on the card — including the image — opens the project's actual
destination (its live site or external page).

**Why this priority**: The uniform, standardized card is the core visual change and
makes the whole index feel intentional; it stands on its own even before detail pages
exist.

**Independent Test**: View the projects index with projects of differing text lengths and
confirm all cards render at the same size, each with image-left / title+description+tags-
right, no "Active" badge, and that clicking the card or the image navigates to the
project's destination.

**Acceptance Scenarios**:

1. **Given** several projects whose descriptions differ in length, **When** the index is
   shown, **Then** every card occupies the same footprint (uniform size), with no card
   stretched taller or shorter than the others.
2. **Given** a project card, **When** the visitor clicks the image or any non-interactive
   part of the card, **Then** they are taken to the project's actual destination.
3. **Given** any card, **When** it is shown, **Then** no "Active" (status) badge appears
   anywhere on it.
4. **Given** a card with a long description, **When** it is shown, **Then** the card text
   is kept brief (clamped) so the card stays small and clean, with the full text available
   on the project's detail page (User Story 2).

---

### User Story 2 - Per-project detail pages reached via a card "bubble" (Priority: P2)

Each project has its own page on the homepage site with a fuller description and more
information (links to the live project and, for code projects, its GitHub repository).
On each card there is a distinct "project page" bubble control. The whole card still links
to the project's actual destination, but activating the bubble instead opens that
project's detail page — without also triggering the card's main destination.

**Why this priority**: Detail pages are what let the cards stay small and clean, and give
a home for deeper descriptions and the GitHub link; they depend on the standardized card
(US1) being in place.

**Independent Test**: On a card, click the bubble and confirm it opens the project's
detail page (not the external destination); click elsewhere on the card and confirm it
opens the external destination; confirm the detail page shows the project's full
description and relevant links; confirm both work by keyboard.

**Acceptance Scenarios**:

1. **Given** a project card, **When** the visitor activates the "project page" bubble,
   **Then** the project's detail page opens and the card's external destination does NOT
   also open.
2. **Given** a project card, **When** the visitor activates the card (not the bubble),
   **Then** the project's actual destination opens.
3. **Given** a project detail page, **When** it is shown, **Then** it presents the
   project's title, cover image, full/verbose description, tags, a link to the live
   project (when one exists), and a link to its GitHub repository (for code projects), plus
   a way back to the projects index.
4. **Given** a keyboard or screen-reader user, **When** they move through a card, **Then**
   they can reach both the card's destination and the bubble as separate, clearly-labelled
   controls (no invalid nested-link markup).
5. **Given** a request for a detail page whose project does not exist, **When** the page is
   requested, **Then** the site responds with its standard not-found page.

---

### User Story 3 - Tag & link standardization, incl. Child of Light content (Priority: P3)

Tags are cleaned up across projects: the "Active" status is gone; code projects show a
"GitHub" tag that links to their repository; and the Child of Light project shows the tags
"Sci-fi", "Action", "Adventure", and "Female Lead" (replacing "Fiction" and "Royal Road"),
with its description replaced by the text from the "About Fiction" section of its Royal
Road page, including the working hyperlink to xanthua's Twitter/X.

**Why this priority**: These are content/metadata refinements layered on top of the new
card and detail-page structure; valuable but not blocking the structural work.

**Independent Test**: Confirm no project shows "Active"; confirm a code project (e.g.
CharacterMap) shows a "GitHub" tag that opens its repository; confirm Child of Light shows
exactly the four new tags and a description matching the source "About Fiction" text with a
working link to xanthua's Twitter/X.

**Acceptance Scenarios**:

1. **Given** any project, **When** its tags are shown, **Then** none of them is "Active".
2. **Given** a code project with a repository, **When** its card/detail page is shown,
   **Then** a "GitHub" tag/link is present and opens the repository.
3. **Given** the Child of Light project, **When** its tags are shown, **Then** they are
   exactly "Sci-fi", "Action", "Adventure", and "Female Lead".
4. **Given** the Child of Light project, **When** its description is shown, **Then** it
   matches the "About Fiction" text from its Royal Road page and contains a working
   hyperlink to xanthua's Twitter/X.

---

### Edge Cases

- **No external destination for a project**: the whole card (and image) falls back to
  opening that project's own detail page, and the bubble is redundant (hidden or still
  pointing at the same detail page).
- **Non-code project (e.g. Child of Light)**: no "GitHub" tag is shown.
- **Code project without a usable/public repository URL**: the "GitHub" tag is omitted for
  that project rather than linking somewhere broken.
- **Long description**: clamped on the card; shown in full on the detail page.
- **Missing cover image**: the card still renders cleanly with no broken image or gap
  (existing behavior preserved) and stays the same uniform size.
- **Bubble activation**: must navigate only to the detail page — never also open the card's
  external destination (no double navigation), including for keyboard activation.
- **External links** (live project, GitHub, xanthua's Twitter/X): open correctly and are
  clearly the external destinations they claim to be.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Project cards MUST use one standardized layout: cover image on the left;
  title, a brief description, and short tags on the right.
- **FR-002**: All project cards MUST be uniform in size regardless of each project's
  content length (a longer description MUST NOT make its card larger than the others).
- **FR-003**: The "Active" status badge MUST be removed from the card and MUST NOT appear
  anywhere in the projects experience.
- **FR-004**: Activating a card — including clicking its cover image — MUST navigate to the
  project's actual destination when one is available.
- **FR-005**: Each card MUST display short tags describing the project or what it was built
  with, plus a brief card description; card text MUST be kept brief so cards stay small and
  clean, with the fuller description shown on the detail page (FR-006).
- **FR-006**: Each project MUST have its own detail page on the homepage site presenting a
  fuller description and additional information (links to the live project and, for code
  projects, the GitHub repository), plus a way back to the projects index.
- **FR-007**: Each card MUST include a distinct "project page" bubble control that, when
  activated, opens that project's detail page.
- **FR-008**: Activating the "project page" bubble MUST open the detail page WITHOUT also
  triggering the card's external destination (the two targets are independent).
- **FR-009**: The card's two targets (external destination via the card/image, and the
  detail page via the bubble) MUST both be keyboard accessible and exposed to assistive
  technology as separate, clearly-labelled controls, with no invalid nested-link markup.
- **FR-010**: For code projects, a "GitHub" tag/link MUST be provided (replacing the former
  "Active" badge) that opens the project's GitHub repository; it MUST be omitted for
  projects without a usable repository and for non-code projects.
- **FR-011**: The Child of Light project's tags MUST be exactly "Sci-fi", "Action",
  "Adventure", and "Female Lead" (replacing "Fiction" and "Royal Road").
- **FR-012**: The Child of Light project's description MUST be replaced with the text from
  the "About Fiction" section of its Royal Road page, including a working hyperlink to
  xanthua's Twitter/X account.
- **FR-013**: When a project has no external destination, activating the card MUST fall
  back to opening that project's detail page.
- **FR-014**: A request for a detail page of a non-existent project MUST return the site's
  standard not-found response.
- **FR-015**: Cover images MUST continue to be displayed as provided (no editing of image
  content; display-time fitting only), per constitution Principle VI.
- **FR-016**: External destinations (a project's live site, its GitHub repository, Royal
  Road, and xanthua's Twitter/X) MUST open in a new browser tab, opened safely (no access
  back to the opener). Internal navigation (project detail pages and the projects index)
  MUST open in the same tab.
- **FR-017**: Each project MUST have two distinct description fields: a brief card
  description (shown on the card) and a separate fuller description (shown on its detail
  page). The fuller description MAY contain links (e.g., Child of Light's xanthua
  Twitter/X link).

### Key Entities *(include if feature involves data)*

- **Project**: a portfolio item. Attributes relevant here: title; slug (stable identifier
  used for its detail-page address); cover image; a brief card description; a fuller
  detail-page description that may contain links (e.g., Child of Light's link to xanthua's
  Twitter/X); external destination URL (the "actual project", optional); GitHub repository
  URL (optional, for code projects); and tags. The "status/Active" attribute is retired
  from display. (Whether a project is "code" is derivable from having a GitHub repository.)
- **Tag**: a short label on a project. Most are plain text; some are links (the "GitHub"
  tag links to the repository). Child of Light's tags are plain: Sci-fi, Action, Adventure,
  Female Lead.
- **Project detail page**: a page per project at a stable, slug-based address, presenting
  the project's title, cover, verbose description (with any embedded links), tags, external
  project link, GitHub link (code projects), and a link back to the projects index.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: On the projects index, 100% of cards render at the same size, independent of
  each project's description length.
- **SC-002**: Clicking anywhere on a card, including the image, reaches the project's
  destination in a single action.
- **SC-003**: Every card exposes a distinct "project page" control that opens the project's
  detail page in one action and never also opens the external destination.
- **SC-004**: Every project has a reachable detail page showing its full description and its
  relevant links (live project and, for code projects, GitHub).
- **SC-005**: No "Active" status appears anywhere in the projects experience.
- **SC-006**: Child of Light shows exactly the four tags Sci-fi / Action / Adventure /
  Female Lead, and its description matches the source "About Fiction" text and contains a
  working link to xanthua's Twitter/X.
- **SC-007**: Each code project shows a GitHub link that opens its repository; non-code
  projects show none.
- **SC-008**: Keyboard-only and screen-reader users can reach both the card destination and
  the detail-page bubble as separate, labelled controls on every card.

## Assumptions

- **Card vs. bubble navigation**: the whole card (and its image) links to the project's
  external "actual project" destination; the separate "project page" bubble links to the
  internal, slug-based detail page. When a project has no external destination, the card
  falls back to the detail page.
- **"Code project" determination**: a project is treated as a code project (and thus shows
  a GitHub tag) when it has a GitHub repository URL; fiction/other projects have none.
- **Card description is brief; detail page is verbose**: each project has a short
  description for the card and a fuller description for its detail page; long card text is
  clamped so cards stay uniform and clean.
- **Detail page content**: title, cover image, verbose description (with any embedded
  links), tags, a link to the live project (when present), a GitHub link (code projects),
  and a link back to the projects index. No comments, analytics, or dynamic data are
  introduced.
- **Content remains file-based**: project content continues to live in versioned content
  files; adding/editing a project does not require code changes (per constitution).
- **Featured projects on the home page** continue to use the same standardized card; the
  home page is in scope only insofar as it reuses the card.
- **Cover images** are owner-provided and used as-is (Principle VI).

## Dependencies

All content inputs flagged during clarification have now been **provided by the owner**:

- **CharacterMap GitHub repository (RESOLVED)**: `https://github.com/dtr387/CharacterMap`
  (public). CharacterMap's "GitHub" tag links here (FR-010). Any other code project added
  later follows the same rule — a public repository URL is provided, otherwise its GitHub
  tag is omitted.
- **xanthua Twitter/X (RESOLVED)**: `https://x.com/xanthua`. The Child of Light description
  links to this (FR-012, FR-016 new-tab).
- **Child of Light "About Fiction" description (RESOLVED, verbatim — used as-is, not
  fabricated)**:

  > Io's rather smart when it comes to tinkering with electronics, or solving complex
  > equations. Until her sudden and impromptu departure from her previous home, the barren
  > planet creatively named Earth-3, she was multiple years ahead of her peers in all of her
  > studies, though she was only average when it came to athletics. A mishap during her
  > travels takes her to a magical world like that of one of her virtual reality games.
  > Actually, she's pretty sure it is a video game, but everything feels so real she's not
  > sure how it's possible. When she accidentally releases a dark god, that's when she really
  > starts to wonder if there's any way she can log out. A sprinkle of chaos, a dash of
  > delusion, one tablespoon of bad luck and two cups of an adventure the likes of which she
  > never thought possible makes something that Io would like to call a disast—her life.

  **xanthua credit (RESOLVED):** the description is followed by a credit line
  `Cover art by xanthua`, where "xanthua" links to `https://x.com/xanthua` (opens in a new
  tab per FR-016).
