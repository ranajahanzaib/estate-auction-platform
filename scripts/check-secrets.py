#!/usr/bin/env python3
"""Scan repository files for common credential formats without printing values."""
import argparse
import math
import re
import subprocess
import sys
from collections import Counter
from pathlib import Path

PATTERNS = {
    "private key": re.compile(r"-----BEGIN (?:[A-Z ]+ )?PRIVATE KEY-----"),
    "Stripe key": re.compile(r"\b(?:sk|rk)_(?:live|test)_[A-Za-z0-9]{12,}|\bwhsec_[A-Za-z0-9]{12,}"),
    "GitHub token": re.compile(r"\b(?:gh[pousr]_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,})"),
    "cloud key": re.compile(r"\b(?:AKIA|ASIA)[A-Z0-9]{16}\b|\bAIza[0-9A-Za-z_-]{35}"),
    "Slack token": re.compile(r"\bxox[baprs]-[A-Za-z0-9-]{12,}"),
    "credential URL": re.compile(r"(?i)\b(?:postgres(?:ql)?|redis|https?)://[^\s/:@]+:[^\s/@]+@"),
}
ASSIGNMENT = re.compile(
    r'''(?i)(?:password|secret|api[_-]?key|access[_-]?token)\s*[:=]\s*["']([A-Za-z0-9_+/=-]{20,})["']'''
)
ENV_ASSIGNMENT = re.compile(r"(?i)^\s*(?:export\s+)?[A-Z0-9_]*(?:PASSWORD|SECRET|API_KEY|ACCESS_TOKEN)\s*=\s*([A-Za-z0-9_+/=-]{20,})\s*$")
IGNORED_DIRS = {".git", "node_modules", ".next", "coverage", "test-results", "playwright-report", ".cache", "__pycache__"}


def entropy(value):
    return -sum((n / len(value)) * math.log2(n / len(value)) for n in Counter(value).values())


def inspect(name, data):
    if b"\0" in data[:8192]:
        return []
    text = data.decode("utf-8", errors="replace")
    hits = []
    for number, line in enumerate(text.splitlines(), 1):
        for label, pattern in PATTERNS.items():
            if pattern.search(line):
                hits.append(f"{name}:{number}: {label}")
        if any(entropy(m.group(1)) >= 3.5 for m in ASSIGNMENT.finditer(line)) or (ENV_ASSIGNMENT.search(line) and entropy(ENV_ASSIGNMENT.search(line).group(1)) >= 3.5):
            hits.append(f"{name}:{number}: high-entropy credential assignment")
    return hits


def git(*args):
    return subprocess.check_output(["git", *args])


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--history", action="store_true", help="also scan reachable Git blobs")
    parser.add_argument("--include-ignored", action="store_true", help="also scan local ignored files")
    args = parser.parse_args()
    paths = {Path(p) for p in git("ls-files", "-co", "--exclude-standard", "-z").decode().split("\0") if p}
    if args.include_ignored:
        import os
        for root, dirs, files in os.walk("."):
            dirs[:] = [d for d in dirs if d not in IGNORED_DIRS]
            paths.update(Path(root, f) for f in files)
    hits = []
    for path in sorted(paths):
        if path.is_file() and not path.is_symlink():
            hits.extend(inspect(str(path), path.read_bytes()))
    if args.history:
        for entry in git("rev-list", "--objects", "--all").decode().splitlines():
            oid, _, name = entry.partition(" ")
            if git("cat-file", "-t", oid).strip() != b"blob":
                continue
            if int(git("cat-file", "-s", oid)) > 10 * 1024 * 1024:
                continue
            hits.extend(inspect(f"history:{name or oid}", git("cat-file", "blob", oid)))
    if hits:
        print("\n".join(hits), file=sys.stderr)
        return 1
    print("No supported credential patterns found.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
