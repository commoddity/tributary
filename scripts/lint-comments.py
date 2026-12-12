#!/usr/bin/env python3
"""Refuse the comment categories in .cursor/rules/comments.mdc.

Usage:
  lint-comments.py --all      every tracked source file
  lint-comments.py --staged   files staged for commit
  lint-comments.py PATH...    named files

A finding names the file, the line, the category and the fix. Exits 1 on any
finding so the hook and `make verify` share one verdict.

`segments` is the single reader of a comment's text. It walks the whole file
with string state, so a `//` inside a URL in a raw string is not a comment, and
each line is split into code and comment spans together with the function depth
they sit at. `judge` classifies one comment; `scan` groups the runs.
"""

from __future__ import annotations

import pathlib
import re
import subprocess
import sys
from dataclasses import dataclass, field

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
    r"istanbul ignore|language=|!/|sh$|bash$|@vue-ignore|@vite-ignore|"
    r"@ts-|webpackIgnore|name:\s)"
)
COMMENTED_CODE = re.compile(
    r"^(func |if |for |return\b|import |const |let |var |type |package |"
    r"class |def |echo |export )"
)
COMMENTED_CODE_END = re.compile(r"[;{}]\s*$")
TS_FUNC_OPEN = re.compile(r"=>|\bfunction\b")
BLANK_IMPORT = re.compile(r'^_\s+"')
VERSION_TAG = re.compile(r"^v?\d+\.\d+")
PINNED_ACTION = re.compile(r"@[0-9a-f]{40}\s*$")
SPECS = {
    "go": {"line": "//", "block": ("/*", "*/"), "quotes": "'\"`", "braces": True,
           "func_scope": True, "word_start": True},
    "ts": {"line": "//", "block": ("/*", "*/"), "quotes": "'\"`", "braces": True,
           "ts_func_scope": True, "word_start": True},
    "css": {"line": None, "block": ("/*", "*/"), "quotes": "'\"", "braces": False},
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
    "backend/database/migrations/",
    "frontend/src/components/ui/",
    "frontend/src/components/ai-elements/",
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
    "__pycache__",
)
SKIP_NAMES = {"package.json", "yarn.lock", "go.sum", "LICENSE"}


@dataclass
class Finding:
    line: int
    span: int
    column: int
    category: str
    fix: str
    body: str


@dataclass
class Comment:
    line: int
    column: int
    funcs: int
    trailing: bool
    lines: list[str] = field(default_factory=list)
    blank_import: bool = False
    keep: bool = False


def spec_for(path: pathlib.Path) -> dict | None:
    if path.name == "Makefile":
        return {"line": "#", "block": None, "quotes": "'\"", "braces": False,
                "header": True, "word_start": True}
    return SPECS.get(SUFFIX.get(path.suffix, ""))


def skipped(rel: str) -> bool:
    if pathlib.Path(rel).name in SKIP_NAMES:
        return True
    return any(part in rel for part in SKIP_PARTS)


def opener_is_func(statement: str, ts_mode: bool) -> bool:
    """Whether the brace this statement opens belongs to a function body."""
    compact = "".join(statement.split())
    if ts_mode:
        return bool(TS_FUNC_OPEN.search(compact))
    return "func" in compact


def segments(text: str, spec: dict) -> list[Comment]:
    """Split the file into comments, with the function depth each sits at."""
    line_marker = spec["line"]
    block = spec["block"]
    quotes = spec["quotes"]
    ts_mode = spec.get("ts_func_scope", False)
    word_start = spec.get("word_start", False)
    func_scope = spec.get("func_scope", False) or ts_mode

    comments: list[Comment] = []
    depth = 0
    func_at_depth: list[bool] = []
    funcs_open = 0
    statement = ""

    cur: Comment | None = None
    cur_has_code = False
    state = None
    quote = ""
    block_body: list[str] = []

    i = 0
    line = 1
    line_start = 0
    n = len(text)

    def end_line() -> None:
        nonlocal cur, cur_has_code, statement
        if cur is not None:
            comments.append(cur)
        cur = None
        cur_has_code = False
        statement = ""

    while i < n:
        ch = text[i]
        col = i - line_start + 1

        if state == "line":
            if ch == "\n":
                state = None
                end_line()
                line += 1
                line_start = i + 1
                i += 1
                continue
            if cur is not None:
                cur.lines[-1] += ch
            i += 1
            continue

        if state == "block":
            if block and text.startswith(block[1], i):
                state = None
                if cur is not None:
                    cur.lines = block_body
                    comments.append(cur)
                    cur = None
                i += len(block[1])
                continue
            if ch == "\n":
                block_body.append("")
                line += 1
                line_start = i + 1
                i += 1
                continue
            block_body[-1] += ch
            i += 1
            continue

        if state == "string":
            if ch == "\\" and quote != "`":
                if text.startswith("\\\n", i):
                    line += 1
                    line_start = i + 2
                    statement = ""
                i += 2
                continue
            if ch == quote:
                state = None
            if ch == "\n":
                line += 1
                line_start = i + 1
                statement = ""
            i += 1
            continue

        if block and text.startswith(block[0], i):
            cur = Comment(line, col, funcs_open, cur_has_code, [""])
            block_body = [""]
            state = "block"
            i += len(block[0])
            continue
        if line_marker and text.startswith(line_marker, i):
            if word_start and i > 0 and not text[i - 1].isspace():
                statement = (statement + ch)[-400:]
                cur_has_code = True
                i += 1
                continue
            if cur is not None and not cur_has_code and cur.line + len(cur.lines) == line:
                cur.lines.append("")
            else:
                if cur is not None:
                    comments.append(cur)
                prefix = text[line_start:i].strip()
                cur = Comment(line, col, funcs_open, cur_has_code, [""],
                              bool(BLANK_IMPORT.match(prefix)),
                              bool(PINNED_ACTION.search(prefix)))
            i += len(line_marker)
            state = "line"
            continue
        if ch in quotes:
            state = "string"
            quote = ch
            cur_has_code = True
            i += 1
            continue
        if ch == "\n":
            end_line()
            line += 1
            line_start = i + 1
            i += 1
            continue
        if ch == "{":
            func_at_depth.append(opener_is_func(statement, ts_mode))
            if func_at_depth[-1]:
                funcs_open += 1
            depth += 1
            statement = ""
            cur_has_code = True
        elif ch == "}":
            depth = max(0, depth - 1)
            if func_at_depth and func_at_depth.pop():
                funcs_open = max(0, funcs_open - 1)
            statement = ""
            cur_has_code = True
        elif ch == ";":
            statement = ""
            cur_has_code = True
        elif not ch.isspace():
            statement = (statement + ch)[-400:]
            cur_has_code = True
        i += 1

    if cur is not None:
        comments.append(cur)

    if not func_scope:
        for c in comments:
            c.funcs = 0
    return comments


def judge(c: Comment, header_ok: bool) -> Finding | None:
    body = "\n".join(c.lines)
    stripped = body.strip()
    if DIRECTIVE.match(stripped) or c.blank_import:
        return None
    if c.keep and VERSION_TAG.match(stripped):
        return None
    if c.trailing:
        return Finding(c.line, len(c.lines), c.column, "trailing",
                       "move it out of the statement, or delete it", body)
    if c.funcs > 0:
        return Finding(c.line, len(c.lines), c.column, "in-body",
                       "extract a named function or introduce a constant", body)
    parts = [ln.strip() for ln in c.lines if ln.strip()]
    if header_ok and len(parts) <= HEADER_LINES and len(stripped) <= HEADER_CHARS:
        return None
    if len(parts) > CAP_LINES or len(stripped) > CAP_CHARS:
        return Finding(c.line, len(c.lines), c.column, "too long",
                       f"{len(parts)} lines, {len(stripped)} chars; cap is "
                       f"{CAP_LINES} lines and {CAP_CHARS} chars", body)
    if BANNER.match(stripped):
        return Finding(c.line, len(c.lines), c.column, "banner", "delete the divider",
                       body)
    marker = MARKER.search(stripped)
    if marker:
        return Finding(c.line, len(c.lines), c.column, "marker",
                       f"'{marker.group(1)}': finish the work or raise it where it can "
                       "be tracked", body)
    task = TASK_ID.search(stripped)
    if task:
        return Finding(c.line, len(c.lines), c.column, "task id",
                       f"'{task.group(1)}': delete it, git holds when it happened", body)
    narration = NARRATION.search(stripped)
    if narration:
        return Finding(c.line, len(c.lines), c.column, "narration",
                       f"'{narration.group(1).strip()}': reports history; delete it or "
                       "state the rule it enforces", body)
    if COMMENTED_CODE.match(stripped) or COMMENTED_CODE_END.search(stripped):
        return Finding(c.line, len(c.lines), c.column, "commented code", "delete it",
                       body)
    return None


def scan(text: str, spec: dict) -> list[Finding]:
    """Return every comment outside the policy, grouping consecutive lines."""
    findings: list[Finding] = []
    header_open = spec.get("header", False)
    run: Comment | None = None

    def flush() -> None:
        nonlocal run, header_open
        if run is None:
            return
        result = judge(run, header_open and run.line == 1)
        if run.line == 1:
            header_open = False
        if run.trailing:
            header_open = True
        if result is not None:
            findings.append(result)
        run = None
    for c in segments(text, spec):
        if c.trailing:
            flush()
            result = judge(c, False)
            if result is not None:
                findings.append(result)
            continue
        if (run is not None and run.line + len(run.lines) == c.line
                and run.funcs == c.funcs):
            run.lines.extend(c.lines)
            continue
        flush()
        run = c
    flush()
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
        for f in scan(text, spec):
            print(f"{rel}:{f.line}: {f.category}: {f.fix}")
            total += 1

    if total:
        print(f"\nlint-comments: {total} comment(s) outside the policy in "
              ".cursor/rules/comments.mdc")
        return 1
    print("lint-comments: clean")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
