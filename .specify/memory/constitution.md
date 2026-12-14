<!--
SYNC IMPACT REPORT
Version change: 1.1.0 → 1.2.0
Bump rationale: Added Principle VI (Provided Materials Are Used As-Is) — the system
  never generates images and never edits owner-provided materials; unsuitable
  assets are reported, not altered. MINOR: a new principle added; none removed or
  redefined. (Prior 1.1.0 refined Principle III to proportional documentation.)
Principles defined:
  - I. Spec-First Development (NON-NEGOTIABLE)
  - II. Mandatory Review Loop
  - III. Proportional Change Documentation (NON-NEGOTIABLE)
  - IV. Self-Documenting Code
  - V. Preserve Intent — Ask Before Repurposing
  - VI. Provided Materials Are Used As-Is (NON-NEGOTIABLE)
Added sections: Core Principles; Technical Constraints; Development Workflow; Governance
Removed sections: none
Templates reviewed for consistency:
  - .specify/templates/plan-template.md ✅ aligned (generic "Constitution Check" gate reads these principles dynamically)
  - .specify/templates/spec-template.md ✅ aligned (no mandatory section added or removed)
  - .specify/templates/tasks-template.md ✅ aligned (task categories unaffected)
  - .claude/skills/speckit-*/SKILL.md ✅ aligned (agent-generic references only)
Runtime guidance:
  - README.md ✅ no principle references to update
Deferred TODOs: none
-->

# homepage Constitution

The non-negotiable principles governing how the `homepage` project is built.
All Spec Kit artifacts (spec, plan, tasks) and any implementation MUST conform
to these. Where day-to-day detail is needed, it lives in individual specs, not
here; this document changes rarely and deliberately.

## Core Principles

### I. Spec-First Development (NON-NEGOTIABLE)

No implementation without an approved spec. Every change begins as a spec
authored through the Spec Kit flow (`/speckit-specify`, refined with
`/speckit-clarify`, then `/speckit-plan` and `/speckit-tasks`). Ambiguity is
resolved in the spec during authoring — not during implementation. Work
implements only what the approved spec covers; if a spec is unclear, incomplete,
or would need to grow in scope, stop and raise it rather than improvise.

Rationale: deciding what and why before how keeps changes intentional,
reviewable, and free of scope creep.

### II. Mandatory Review Loop

Every spec and its implementation undergo **at least one review pass** before
anything is pushed. If the reviewer leaves notes, the work goes through
additional passes until those notes are resolved. The reviewer and the
implementing (worker) agent MUST agree on the changes and the final product
before review passes to a push. A push MUST NOT happen over unresolved reviewer
notes or without that explicit agreement.

Rationale: a second set of eyes and mutual agreement catch defects and
misunderstandings while they are cheap to fix.

### III. Proportional Change Documentation (NON-NEGOTIABLE)

Every feature, at completion, MUST include a written description of the overall
finished set of changes and of what changed since the last spec. The depth of
that documentation scales with the size of the change:

- **Completed projects or major changes** MUST ship a full human-readable change
  document including: a description of the changes; mockups or screenshots
  showing the result; the files that were changed; the methods or functions that
  were changed; any files that were created; and the reasoning behind the changes
  and the purpose of each new file.
- **Small changes** MUST still describe what was done at completion, but may do so
  more lightly — a concise summary of what changed and why, without the full
  mockup/screenshot and file-and-method inventory.

A feature is not complete until its completion description exists; a major change
or completed project is not complete until its full document exists.

Rationale: a durable record of what changed and why makes the project reviewable
and safe to revisit, while scaling documentation effort to the change keeps small
work moving.

### IV. Self-Documenting Code

Documentation is critical, not optional. Every method/function MUST carry a
header comment describing its purpose. Before changing any function, its purpose
header MUST be read and understood first. Headers are kept accurate as code
evolves — stale documentation is treated as a defect.

Rationale: the stated purpose of code is the contract everyone relies on;
reading it before editing prevents silent behavioral drift.

### V. Preserve Intent — Ask Before Repurposing

If a change would alter the purpose of an existing function beyond what its
header describes, the concern MUST be raised and confirmed before proceeding.
Changing a function's established purpose is a deliberate, approved act — never
an incidental side effect of implementing something else.

Rationale: callers depend on documented intent; repurposing silently breaks
assumptions elsewhere in the system.

### VI. Provided Materials Are Used As-Is (NON-NEGOTIABLE)

The system MUST NOT generate images, and MUST NOT edit materials the owner
provides — no cropping, resizing, retouching, recoloring, format conversion, or
any other alteration of a provided image or asset. Provided materials are
displayed or used exactly as given. If a provided asset is unsuitable (for
example, too large, wrong aspect ratio, or wrong format), the system MUST report
that to the owner and let them replace or resize it — it never alters the asset
itself.

Rationale: the owner controls their own creative and visual materials; automated
generation or editing risks misrepresenting or degrading them without consent.

## Technical Constraints

These reflect how `homepage` is built today; changing them is a constitutional
amendment, not an implementation detail.

- **Languages**: Go for the web application; Python for build-time tooling.
  The Go standard library is preferred — any third-party dependency MUST be
  justified in the spec/plan that introduces it.
- **Content as data**: resume and project content live in `content/*.json`.
  Adding or editing a project MUST NOT require changes to Go code or templates.
- **Single self-contained artifact**: templates, static assets, and content are
  embedded via `go:embed`; the deployable artifact is one binary / container
  image, with no runtime file dependencies.
- **No backend database**: content is file-based and versioned in the repo.
- **Automated tests**: every HTTP route/handler has an automated test.
  `go vet ./...` and `go test ./...` MUST pass before a change enters review.
- **Deployment**: containerized to a PaaS (e.g. Fly.io / Render); updates ship
  by redeploy, not by manual server edits.

## Development Workflow

1. **Specify** — author the feature with `/speckit-specify` (clarify with
   `/speckit-clarify`); finalize and approve the spec before any code.
2. **Plan & tasks** — `/speckit-plan` and `/speckit-tasks` produce the design
   and task breakdown, which MUST conform to this constitution. The plan's
   Constitution Check gate verifies compliance before and after design.
3. **Implement** — the worker agent implements the approved tasks on a feature
   branch, with per-function purpose headers (Principle IV).
4. **Review** — the review loop runs (Principle II): at least one pass, more if
   the reviewer has notes, until reviewer and worker agree on the final product.
5. **Document** — prepare the completion description (Principle III): a full
   change document with mockups/screenshots for a major change or completed
   project, or a lighter summary for a small change — always covering the overall
   finished changes and what changed since the last spec.
6. **Push** — only after agreement in review and with the change document in
   hand. Review gates the push.

## Governance

This constitution supersedes ad-hoc practice. When principles and any other
document disagree, this document governs until deliberately reconciled.

- **Amendments** require explicit approval from the project owner and a version
  bump per the policy below. Amendments that affect the Spec Kit templates are
  propagated in the same change.
- **Versioning policy** (semantic versioning):
  - MAJOR — backward-incompatible governance/principle removals or redefinitions.
  - MINOR — a new principle/section added, or materially expanded guidance.
  - PATCH — clarifications, wording, or non-semantic refinements.
- **Compliance review** — every `/speckit-plan` runs the Constitution Check gate,
  and every review pass (Principle II) verifies the work conforms to these
  principles. Violations are either fixed or explicitly justified in the plan's
  Complexity Tracking before a push.

**Version**: 1.2.0 | **Ratified**: 2026-12-12 | **Last Amended**: 2026-12-14
