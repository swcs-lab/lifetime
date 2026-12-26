#!/usr/bin/env python3
"""Generate categorized release notes and Docker Hub overview (README + Changelog)."""

from __future__ import annotations

import argparse
import re
import subprocess
from datetime import datetime, timezone
from pathlib import Path

ROOMS: list[tuple[str, tuple[str, ...]]] = [
    ("✨ Features", ("feat",)),
    ("🐛 Bug Fixes", ("fix",)),
    ("🎨 UI & Styling", ("style", "ui")),
    ("♻️ Refactoring", ("refactor",)),
    ("⚡ Performance", ("perf",)),
    ("📚 Documentation", ("docs",)),
    ("🔧 Maintenance & Build", ("chore", "build", "ci", "test")),
]

CONVENTIONAL_RE = re.compile(r"^(?P<type>[a-zA-Z]+)(?:\((?P<scope>[^)]+)\))?!?:\s*(?P<desc>.+)$")
DOCKERHUB_MAX_LEN = 24500


def run_git(args: list[str]) -> str:
    res = subprocess.run(["git", *args], capture_output=True, text=True, check=True)
    return res.stdout.strip()


def get_commits(prev_tag: str | None) -> list[tuple[str, str]]:
    rev_range = f"{prev_tag}..HEAD" if prev_tag else "HEAD"
    raw = run_git(["log", rev_range, "--no-merges", "--pretty=format:%h\t%s"])
    commits: list[tuple[str, str]] = []
    for line in raw.splitlines():
        if "\t" not in line:
            continue
        sha, subject = line.split("\t", 1)
        subject = subject.strip()
        if not subject or subject.lower().startswith("chore(release)"):
            continue
        commits.append((sha.strip(), subject))
    return commits


def categorize_commits(commits: list[tuple[str, str]]) -> dict[str, list[str]]:
    buckets: dict[str, list[str]] = {room: [] for room, _ in ROOMS}
    other_room = "🔧 Maintenance & Build"

    for sha, subject in commits:
        match = CONVENTIONAL_RE.match(subject)
        if match:
            ctype = match.group("type").lower()
            scope = match.group("scope")
            desc = match.group("desc").strip()
            entry = f"- **{scope}**: {desc} (`{sha}`)" if scope else f"- {desc} (`{sha}`)"

            placed = False
            for room, prefixes in ROOMS:
                if ctype in prefixes:
                    buckets[room].append(entry)
                    placed = True
                    break
            if not placed:
                buckets[other_room].append(entry)
        else:
            buckets[other_room].append(f"- {subject} (`{sha}`)")

    return {room: items for room, items in buckets.items() if items}


def build_release_notes(version: str, prev_tag: str | None, buckets: dict[str, list[str]]) -> str:
    date_str = datetime.now(timezone.utc).strftime("%Y-%m-%d")
    lines = [f"## Lifetime {version} ({date_str})", ""]
    if prev_tag:
        lines.append(f"Changes since `{prev_tag}`:")
    else:
        lines.append("Initial release:")
    lines.append("")

    if not buckets:
        lines.append("- Maintenance and build updates.")
    else:
        for room, items in buckets.items():
            lines.append(f"### {room}")
            lines.extend(items)
            lines.append("")

    return "\n".join(lines).rstrip() + "\n"


RAW_BASE_URL = "https://raw.githubusercontent.com/swcs-lab/lifetime/main"
RELATIVE_MD_IMG_RE = re.compile(r"(!\[[^\]]*\]\()(?!(?:https?:|data:|//|#))\.?/?([^)\s]+)(\))")
RELATIVE_HTML_IMG_RE = re.compile(r'(<img\b[^>]*\bsrc=["\'])(?!(?:https?:|data:|//|#))\.?/?([^"\']+)(["\'])', re.IGNORECASE)


def rewrite_relative_images(markdown: str) -> str:
    markdown = RELATIVE_MD_IMG_RE.sub(rf"\1{RAW_BASE_URL}/\2\3", markdown)
    markdown = RELATIVE_HTML_IMG_RE.sub(rf"\1{RAW_BASE_URL}/\2\3", markdown)
    return markdown


def build_dockerhub_overview(readme_path: Path, release_notes: str) -> str:
    readme = readme_path.read_text(encoding="utf-8").strip() if readme_path.exists() else "# Lifetime"
    readme = rewrite_relative_images(readme)
    section = f"{readme}\n\n---\n\n## Changelog\n\n{release_notes}".strip() + "\n"
    if len(section) > DOCKERHUB_MAX_LEN:
        budget = DOCKERHUB_MAX_LEN - len(release_notes) - 40
        trimmed_readme = readme[: max(0, budget)].rstrip() + "\n\n*(README truncated for Docker Hub limit)*"
        section = f"{trimmed_readme}\n\n---\n\n## Changelog\n\n{release_notes}".strip() + "\n"
    return section


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--version", required=True, help="Target integer release tag (e.g. v1)")
    parser.add_argument("--prev-tag", default="", help="Previous release tag if any")
    parser.add_argument("--readme", default="README.md", help="Path to README.md")
    parser.add_argument("--out-release", default="release_notes.md", help="Output release notes path")
    parser.add_argument("--out-docker", default="dockerhub_overview.md", help="Output Docker Hub overview path")
    args = parser.parse_args()

    prev = args.prev_tag.strip() or None
    commits = get_commits(prev)
    buckets = categorize_commits(commits)
    release_notes = build_release_notes(args.version, prev, buckets)
    docker_overview = build_dockerhub_overview(Path(args.readme), release_notes)

    Path(args.out_release).write_text(release_notes, encoding="utf-8")
    Path(args.out_docker).write_text(docker_overview, encoding="utf-8")


if __name__ == "__main__":
    main()
