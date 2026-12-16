#!/usr/bin/env python3
"""Add a project to the homepage index.

Appends an entry to ``content/projects.json``. Run with flags for a one-liner,
or with no flags for an interactive prompt. Refuses to create a duplicate slug.

Examples:
    python3 tools/add_project.py \\
        --slug wordgame --title "Project Words" \\
        --description "A word game." --url https://github.com/dtr387/words \\
        --repo dtr387/words --tags Go,Python --featured

    python3 tools/add_project.py        # interactive
"""

from __future__ import annotations

import argparse
import re

from _content import load_projects, save_projects


def slugify(text: str) -> str:
    return re.sub(r"[^a-z0-9]+", "-", text.lower()).strip("-")


def build_from_args(args: argparse.Namespace) -> dict:
    title = args.title
    slug = args.slug or slugify(title)
    tags = [t.strip() for t in (args.tags or "").split(",") if t.strip()]
    return {
        "slug": slug,
        "title": title,
        "description": args.description or "",
        "about": args.about or "",
        "url": args.url or "",
        "repo": args.repo or "",
        "tags": tags,
        "featured": bool(args.featured),
    }


def build_interactive() -> dict:
    print("Add a project (press Enter to skip optional fields)\n")
    title = input("Title*: ").strip()
    while not title:
        title = input("Title* (required): ").strip()
    slug = input(f"Slug [{slugify(title)}]: ").strip() or slugify(title)
    description = input("Description (brief card blurb): ").strip()
    about = input("About (fuller detail-page text, optional): ").strip()
    url = input("URL (subpage or repo link): ").strip()
    repo = input("GitHub repo (owner/name, optional): ").strip()
    tags_raw = input("Tags (comma separated): ").strip()
    featured = input("Featured on home page? [y/N]: ").strip().lower().startswith("y")
    return {
        "slug": slug,
        "title": title,
        "description": description,
        "about": about,
        "url": url,
        "repo": repo,
        "tags": [t.strip() for t in tags_raw.split(",") if t.strip()],
        "featured": featured,
    }


def main() -> int:
    parser = argparse.ArgumentParser(description="Add a project to projects.json")
    parser.add_argument("--slug")
    parser.add_argument("--title")
    parser.add_argument("--description", help="brief card blurb")
    parser.add_argument("--about", help="fuller detail-page text")
    parser.add_argument("--url")
    parser.add_argument("--repo", help="GitHub repo as owner/name")
    parser.add_argument("--tags", help="comma-separated")
    parser.add_argument("--featured", action="store_true")
    args = parser.parse_args()

    project = build_from_args(args) if args.title else build_interactive()

    projects = load_projects()
    if any(p.get("slug") == project["slug"] for p in projects):
        print(f"Error: a project with slug {project['slug']!r} already exists.")
        return 1

    projects.append(project)
    save_projects(projects)
    print(f"Added {project['title']!r} (slug: {project['slug']}).")
    print("Run `python3 tools/validate.py` to double-check, then redeploy.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
