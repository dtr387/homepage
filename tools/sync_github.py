#!/usr/bin/env python3
"""Pull live metadata from GitHub for projects that declare a ``repo``.

For each project in ``content/projects.json`` with a ``repo`` ("owner/name"),
fetch the repository's description, primary language, and star count from the
public GitHub API. By default it only prints what it finds; pass ``--write`` to
fill in an *empty* description or tag list from the repo (existing values are
never overwritten).

Set ``GITHUB_TOKEN`` in the environment to raise the API rate limit.

Usage:
    python3 tools/sync_github.py            # report only
    python3 tools/sync_github.py --write    # backfill empty fields
"""

from __future__ import annotations

import argparse
import json
import os
import urllib.error
import urllib.request

from _content import load_projects, save_projects

API = "https://api.github.com/repos/"
# A generic client name on purpose — never leak personal details in the UA.
USER_AGENT = "homepage-sync"


def fetch_repo(repo: str) -> dict | None:
    req = urllib.request.Request(API + repo, headers={
        "User-Agent": USER_AGENT,
        "Accept": "application/vnd.github+json",
    })
    token = os.environ.get("GITHUB_TOKEN")
    if token:
        req.add_header("Authorization", f"Bearer {token}")
    try:
        with urllib.request.urlopen(req, timeout=15) as resp:
            return json.load(resp)
    except urllib.error.HTTPError as exc:
        print(f"  ! {repo}: HTTP {exc.code} {exc.reason}")
    except urllib.error.URLError as exc:
        print(f"  ! {repo}: {exc.reason}")
    return None


def main() -> int:
    parser = argparse.ArgumentParser(description="Sync project metadata from GitHub")
    parser.add_argument("--write", action="store_true",
                        help="backfill empty description/tags from the repo")
    args = parser.parse_args()

    projects = load_projects()
    changed = False

    for proj in projects:
        repo = proj.get("repo")
        if not repo:
            continue
        print(f"{proj.get('title', repo)} ({repo})")
        data = fetch_repo(repo)
        if not data:
            continue

        desc = data.get("description") or ""
        lang = data.get("language") or ""
        stars = data.get("stargazers_count", 0)
        print(f"  description: {desc or '(none)'}")
        print(f"  language:    {lang or '(none)'}   ★ {stars}")

        if args.write:
            if not proj.get("description") and desc:
                proj["description"] = desc
                changed = True
                print("  -> filled empty description")
            if not proj.get("tags") and lang:
                proj["tags"] = [lang]
                changed = True
                print(f"  -> set tags to [{lang}]")

    if args.write and changed:
        save_projects(projects)
        print("\nSaved updates to projects.json. Review, validate, then redeploy.")
    elif args.write:
        print("\nNothing to backfill — all fields already set.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
