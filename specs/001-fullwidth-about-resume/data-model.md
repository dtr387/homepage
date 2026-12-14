# Phase 1 Data Model: Full-width layout & About me / resume section

No schema changes. The existing Go structs in `internal/site/site.go` already
model everything this feature needs; the work is populating `content/profile.json`
and presenting it. Documented here for completeness.

## Entities (existing)

### Profile (`content/profile.json`)
| Field | Type | Notes for this feature |
|---|---|---|
| `name` | string | Rendered in hero + nav brand → **"Dawson Rooney"** |
| `tagline` | string | The identity brief roles → **"author, game designer, software developer"** |
| `location` | string | Optional; may stay empty |
| `email` | string | Left empty — no personal contact published (FR-005) |
| `summary` | string | Optional short intro; **no `TODO`** — empty or a real sentence |
| `links` | `[]Link` | Professional links only; LinkedIn may be added later only if requested |
| `skills` | `[]string` | Optional; retained/trimmed by owner; no placeholder |
| `experience` | `[]Experience` | The three provided roles (below) |
| `education` | `[]Education` | University of Kansas, Computer Science |

### Experience
| Field | Type | Values to populate |
|---|---|---|
| `role` | string | "Software Developer" / "Software Developer II" / "Game Design Contractor" |
| `org` | string | "Epic" / "TFL" / "Cryptograph Studios" |
| `period` | string | "2023–2025" / "2025–2026" / "2026–Present" |
| `details` | `[]string` | Optional bullet highlights; omit if none (no placeholder) |

Provided entries (source of truth, newest first recommended):
1. Cryptograph Studios — Game Design Contractor — 2026–Present
2. TFL — Software Developer II (SDII) — 2025–2026
3. Epic — Software Developer — 2023–2025

### Education
| Field | Type | Values |
|---|---|---|
| `credential` | string | "Computer Science" (graduate) |
| `org` | string | "University of Kansas" |
| `period` | string | Optional (graduation year) — omit if unknown |

### Link
| Field | Type | Notes |
|---|---|---|
| `label` | string | e.g., "GitHub" |
| `url` | string | Professional URL |

### Project (`content/projects.json`) — unchanged
`slug`, `title`, `description`, `url`, `repo`, `tags`, `status`, `featured`.
Rendered in the wider card grid (Option C). Out of scope to change here.

## Validation rules (from requirements)

- No `TODO`/placeholder text may appear in any published field (FR-004, SC-005).
- Published resume content must match the provided facts (FR-004).
- No personal contact details (email/phone/address) are published (FR-005);
  `email` stays empty and no such values appear in `links`.
- All fields render responsively; long text wraps within readable measure (FR-006).
