#!/usr/bin/env python3
"""Refuse the comment categories in .cursor/rules/comments.mdc.

Usage:
  lint-comments.py --all      every tracked source file
  lint-comments.py --staged   files staged for commit
  lint-comments.py PATH...    named files

A finding names the file, the line, the category and the fix. Exits 1 on any
finding so the hook and `make verify` share one verdict.
"""

from __future__ import annotations

import pathlib
import re
import subprocess
import sys

CAP_CHARS = 240
CAP_LINES = 3
HEADER_LINES = 6
HEADER_CHARS = 600

NARRATION = re.compile(
    r"\b(used to|previously|no longer|had been|turned out|it emerged|"
    r"originally|until now|at one point|we |our |i )",
    re.IGNORECASE,
)
MARKER = re.compile(r"\b(TODO|FIXME|HACK|XXX)\b")
TASK_ID = re.compile(r"\b([FT]\d{2,}|S[1-9]\d*)\b(?![a-z])")
BANNER = re.compile(r"^[-=*_#~]{3,}$")
DIRECTIVE = re.compile(
    r"^(go:build|go:generate|go:embed|go:noinline|go:nosplit|\+goose|"
    r"nolint\b|prettier-ignore|eslint-disable|ts-expect-error|ts-ignore|"
    r"istanbul ignore|language=|!/|sh$|bash$)"
)
COMMENTED_CODE = re.compile(
    r"^(func |if |for |return\b|import |const |let |var |type |package |"
    r"class |def |echo |export )"
)
COMMENTED_CODE_END = re.compile(r"[;{}]\s*$")

SPECS = {
    "go": {"line": "//", "block": ("/*", "*/"), "quotes": "'\"`", "braces": True},
    "ts": {"line": "//", "block": ("/*", "*/"), "quotes": "'\"`", "braces": True},
    "css": {"line": None, "block": ("/*", "*/"), "quotes": "'\"", "braces": True},
    "sql": {"line": "--", "block": ("/*", "*/"), "quotes": "'\"", "braces": False},
    "sh": {"line": "#", "block": None, "quotes": "'\"", "braces": False,
           "header": True, "word_start": True},
    "yaml": {"line": "#", "block": None, "quotes": "'\"", "braces": False,
             "header": True, "word_start": True},
}
SUFFIX = {
    ".go": "go",
    ".ts": "ts",
    ".mjs": "ts",
    ".js": "ts",
    ".vue": "ts",
    ".css": "css",
    ".prompt": "sql",
    ".sql": "sql",
    ".sh": "sh",
    ".yml": "yaml",
    ".yaml": "yaml",
    ".toml": "yaml",
}

SKIP_PARTS = (
    "backend/database/sqlc/",
    "frontend/src/components/ui/",
    "node_modules/",
    "/dist/",
    "samples/",
    "docs/",
    "planning/",
    "tmp/",
    ".private/",
    "backend/evals/out/",
    "test-results/",
    "graphify-out/",
    "docker/compose/data/",
)
SKIP_NAMES = {"package.json", "yarn.lock", "go.sum", "LICENSE"}


def spec_for(path: pathlib.Path) -> dict | None:
    if path.name == "Makefile":
        return {"line": "#", "block": None, "quotes": "'\"", "braces": False,
                "header": True, "word_start": True}
    return SPECS.get(SUFFIX.get(path.suffix, ""))


def skipped(rel: str) -> bool:
    if pathlib.Path(rel).name in SKIP_NAMES:
        return True
    return any(part in rel for part in SKIP_PARTS)


def scan(text: str, spec: dict) -> list[tuple[int, str, str]]:
    """Return (line, category, fix) for every comment outside the policy."""
    findings: list[tuple[int, str, str]] = []
    line_marker = spec["line"]
    block = spec["block"]
    quotes = spec["quotes"]
    braces = spec["braces"]

    depth = 0
    in_block = False
    block_lines: list[str] = []
    block_start = 0
    block_depth = 0
    block_trailing = False

    run_start = 0
    run_depth = 0
    run_lines: list[str] = []

    seen_code = False
    header_open = spec.get("header", False)
    word_start = spec.get("word_start", False)

    def judge(start: int, body: str, at_depth: int, trailing: bool) -> None:
        stripped = body.strip()
        if DIRECTIVE.match(stripped):
            return
        if trailing:
            findings.append((start, "trailing",
                             "move it out of the statement, or delete it"))
            return
        if braces and at_depth > 0:
            findings.append((start, "in-body",
                             "extract a named function or introduce a constant"))
            return
        parts = [ln.strip() for ln in body.splitlines() if ln.strip()]
        if len(parts) > CAP_LINES or len(stripped) > CAP_CHARS:
            findings.append((start, "too long",
                             f"{len(parts)} lines, {len(stripped)} chars; cap is "
                             f"{CAP_LINES} lines and {CAP_CHARS} chars"))
            return
        if BANNER.match(stripped):
            findings.append((start, "banner", "delete the divider"))
            return
        marker = MARKER.search(stripped)
        if marker:
            findings.append((start, "marker",
                             f"'{marker.group(1)}': finish the work or raise it where "
                             "it can be tracked"))
            return
        task = TASK_ID.search(stripped)
        if task:
            findings.append((start, "task id",
                             f"'{task.group(1)}': delete it, git holds when it happened"))
            return
        narration = NARRATION.search(stripped)
        if narration:
            findings.append((start, "narration",
                             f"'{narration.group(1).strip()}': reports history; delete "
                             "it or state the rule it enforces"))
            return
        if COMMENTED_CODE.match(stripped) or COMMENTED_CODE_END.search(stripped):
            findings.append((start, "commented code", "delete it"))

    def judge_run() -> None:
        nonlocal run_lines, header_open
        if not run_lines:
            return
        body = "\n".join(run_lines)
        run_lines = []
        if header_open:
            header_open = False
            lines = [ln.strip() for ln in body.splitlines() if ln.strip()]
            if len(lines) <= HEADER_LINES and len(body.strip()) <= HEADER_CHARS:
                return
        judge(run_start, body, run_depth, False)

    for number, raw in enumerate(text.splitlines(), 1):
        i = 0
        line_has_code = False
        opened_here = False
        trailing: list[str] = []

        if not raw.strip() and not in_block:
            judge_run()
            continue

        while i < len(raw):
            if in_block:
                end = raw.find(block[1], i) if block else -1
                if end == -1:
                    block_lines.append(raw[i:])
                    i = len(raw)
                    continue
                block_lines.append(raw[i:end])
                in_block = False
                judge(block_start, "\n".join(block_lines), block_depth, block_trailing)
                block_lines = []
                i = end + len(block[1])
                opened_here = False
                continue
            if block and raw.startswith(block[0], i):
                judge_run()
                block_start = number
                block_depth = depth
                block_trailing = line_has_code or opened_here
                in_block = True
                opened_here = True
                block_lines = []
                i += len(block[0])
                continue
            if line_marker and raw.startswith(line_marker, i):
                if word_start and i > 0 and not raw[i - 1].isspace():
                    line_has_code = True
                    i += 1
                    continue
                body = raw[i + len(line_marker):]
                if line_has_code:
                    trailing.append(body)
                else:
                    if not run_lines or run_depth != depth:
                        judge_run()
                        run_start = number
                        run_depth = depth
                    run_lines.append(body)
                i = len(raw)
                continue
            ch = raw[i]
            if ch in quotes:
                close = raw.find(ch, i + 1)
                if close == -1:
                    line_has_code = True
                    break
                i = close + 1
                line_has_code = True
                continue
            if ch == "{":
                depth += 1
            elif ch == "}":
                depth = max(0, depth - 1)
            if not ch.isspace():
                line_has_code = True
            i += 1

        if line_has_code:
            seen_code = True
            header_open = False
            judge_run()
        for body in trailing:
            judge(number, body, depth, True)

    judge_run()
    if in_block and block_lines:
        judge(block_start, "\n".join(block_lines), block_depth, block_trailing)
    return findings


def tracked() -> list[str]:
    return subprocess.run(["git", "ls-files"], capture_output=True, text=True,
                          check=True).stdout.split()


def staged() -> list[str]:
    return subprocess.run(
        ["git", "diff", "--cached", "--name-only", "--diff-filter=ACMR"],
        capture_output=True, text=True, check=True).stdout.split()


def main(argv: list[str]) -> int:
    if argv and argv[0] == "--all":
        paths = tracked()
    elif argv and argv[0] == "--staged":
        paths = staged()
    elif argv:
        paths = argv
    else:
        print("usage: lint-comments.py --all|--staged|PATH...", file=sys.stderr)
        return 2

    total = 0
    for rel in paths:
        if skipped(rel):
            continue
        path = pathlib.Path(rel)
        spec = spec_for(path)
        if spec is None or not path.is_file():
            continue
        try:
            text = path.read_text(encoding="utf-8")
        except UnicodeDecodeError:
            continue
        for line, category, fix in scan(text, spec):
            print(f"{rel}:{line}: {category}: {fix}")
            total += 1

    if total:
        print(f"\nlint-comments: {total} comment(s) outside the policy in "
              ".cursor/rules/comments.mdc")
        return 1
    print("lint-comments: clean")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
