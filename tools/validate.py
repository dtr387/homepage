#!/usr/bin/env python3
"""Validate the homepage content files.

Checks that ``content/profile.json`` and ``content/projects.json`` parse, carry
the required fields, use only known keys, and have unique project slugs with
plausible URLs. Exits non-zero on any error so it can gate a deploy / CI.

Usage:
    python3 tools/validate.py
"""

from __future__ import annotations

import re
import sys
from urllib.parse import urlparse

from _content import (
    PROFILE,
    PROFILE_FIELDS,
    PROJECT_FIELDS,
    PROJECTS,
    load,
    load_projects,
)

REQUIRED_PROJECT = ("slug", "title", "description")  # url optional: no-url projects link to their detail page (FR-013)
OK_URL_SCHEMES = {"http", "https", "mailto"}


def _check_url(where: str, url: str, errors: list[str]) -> None:
    parsed = urlparse(url)
    if parsed.scheme not in OK_URL_SCHEMES:
        errors.append(f"{where}: url {url!r} has unexpected scheme {parsed.scheme!r}")
    elif parsed.scheme in {"http", "https"} and not parsed.netloc:
        errors.append(f"{where}: url {url!r} is missing a host")


def validate_profile(errors: list[str]) -> None:
    try:
        profile = load(PROFILE)
    except (OSError, ValueError) as exc:
        errors.append(f"profile.json: cannot load ({exc})")
        return
    if not isinstance(profile, dict):
        errors.append("profile.json: top level must be an object")
        return
    unknown = set(profile) - PROFILE_FIELDS
    if unknown:
        errors.append(f"profile.json: unknown field(s): {', '.join(sorted(unknown))}")
    if not profile.get("name"):
        errors.append("profile.json: 'name' is required")
    for i, link in enumerate(profile.get("links", []) or []):
        if not link.get("label") or not link.get("url"):
            errors.append(f"profile.json: links[{i}] needs both 'label' and 'url'")
        elif link.get("url"):
            _check_url(f"profile.json links[{i}]", link["url"], errors)


def validate_projects(errors: list[str]) -> None:
    try:
        projects = load_projects()
    except (OSError, ValueError) as exc:
        errors.append(f"projects.json: cannot load ({exc})")
        return
    slugs: dict[str, int] = {}
    for i, proj in enumerate(projects):
        where = f"projects[{i}]"
        if not isinstance(proj, dict):
            errors.append(f"{where}: must be an object")
            continue
        unknown = set(proj) - PROJECT_FIELDS
        if unknown:
            errors.append(f"{where}: unknown field(s): {', '.join(sorted(unknown))}")
        for field in REQUIRED_PROJECT:
            if not proj.get(field):
                errors.append(f"{where}: '{field}' is required")
        if proj.get("url"):
            _check_url(where, proj["url"], errors)
        credit = proj.get("credit")
        if credit is not None:
            if not isinstance(credit, dict) or not all(credit.get(k) for k in ("role", "name", "url")):
                errors.append(f"{where}: credit must have non-empty 'role', 'name', and 'url'")
            elif credit.get("url"):
                _check_url(f"{where} credit", credit["url"], errors)
        repo = proj.get("repo")
        if repo and not re.fullmatch(r"[^/\s]+/[^/\s]+", repo):
            errors.append(f"{where}: repo {repo!r} should be in 'owner/name' form")
        slug = proj.get("slug")
        if slug:
            if slug in slugs:
                errors.append(f"{where}: duplicate slug {slug!r} (also projects[{slugs[slug]}])")
            slugs[slug] = i
    print(f"Checked {len(projects)} project(s).")


def main() -> int:
    errors: list[str] = []
    validate_profile(errors)
    validate_projects(errors)
    if errors:
        print(f"\n{len(errors)} problem(s) found:", file=sys.stderr)
        for e in errors:
            print(f"  - {e}", file=sys.stderr)
        return 1
    print("Content OK ✓")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
