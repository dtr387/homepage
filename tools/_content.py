"""Shared helpers for the homepage content tooling.

The site's content lives in two JSON files under ``content/``:

* ``profile.json``  — the resume / about-me data
* ``projects.json`` — the list of linkable projects

These helpers locate, load, and save those files, and define the schema the
validator enforces. Standard library only; no third-party dependencies.
"""

from __future__ import annotations

import json
from pathlib import Path

# Repo root is the parent of this tools/ directory.
ROOT = Path(__file__).resolve().parent.parent
CONTENT = ROOT / "content"
PROFILE = CONTENT / "profile.json"
PROJECTS = CONTENT / "projects.json"

# Allowed keys (keep in sync with the Go structs in internal/site/site.go).
PROJECT_FIELDS = {
    "slug", "title", "description", "about", "url", "cover", "repo", "credit", "tags", "featured",
}
PROFILE_FIELDS = {
    "name", "tagline", "location", "email", "summary", "links",
    "skills", "experience", "education",
}


def load(path: Path) -> dict:
    with path.open(encoding="utf-8") as fh:
        return json.load(fh)


def save(path: Path, data: dict) -> None:
    text = json.dumps(data, indent=2, ensure_ascii=False)
    path.write_text(text + "\n", encoding="utf-8")


def load_projects() -> list[dict]:
    return load(PROJECTS).get("projects", [])


def save_projects(projects: list[dict]) -> None:
    save(PROJECTS, {"projects": projects})
