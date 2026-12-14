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
# A comment that says the code deliberately does less than it should, and why, is
# the justification of a shortcut the guard exists to refuse: the fix belongs in
# the code, and the comment is where the omission was written down instead.
LAZY = re.compile(
    r"\b(for now|for the moment|temporarily|good enough|usually right|"
    r"usually correct|was too slow|too slow to|was too expensive|could be better|"
    r"not worth it|acceptable because)\b",
    re.IGNORECASE,
)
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

GO_DECL = re.compile(r"^(func|type|var|const)\b")
GO_RECV = re.compile(r"^\([^)]*\)\s*")
GO_NAME = re.compile(r"[A-Za-z_]\w*")
GO_FIELD = re.compile(r"^[A-Za-z_]\w*(\s*,\s*[A-Za-z_]\w*)*\s+\S")
# A test function is exported by Go's naming rule and has no caller outside this
# package's own test binary, so it is not the "caller may rely on it" a doc
# comment exists for. `Testify_*` and `Testifyx` are not test entry points.
GO_TEST = re.compile(r"^(Test|Benchmark|Example|Fuzz)(?![a-z])")
# A package-level var holding a table literal (word list, lookup map, slice of
# pairs). Its meaning is the reason it exists apart from a similar table, which
# neither its name nor its type can carry and no test can assert without
# restating the comment. A scalar var gets no such exemption.
GO_COLLECTION_VAR = re.compile(
    r"^var\s+[A-Za-z_]\w*\s*(?:\[[^\]]*\])?\s*=\s*(?:map\[|\[\])"
)
# Every package-level identifier a comment could name to place itself.
GO_DECL_NAME = re.compile(r"^(?:func|type|var|const)\s+(?:\([^)]*\)\s*)?([A-Za-z_]\w*)",
                           re.MULTILINE)

# A file-purpose comment sits at the top of a Go file, separated from the package
# clause and any declaration, and says why the file exists: the question it
# answers. The package has one doc comment and many files, so this is the only
# place that can be said.
FILE_PURPOSE_LINES = 3
FILE_PURPOSE_CHARS = 300

# An exported function's doc comment may explain its purpose across more lines
# than the generic cap, because a caller deciding whether to use it needs to know
# what it does, what it costs and what it refuses. It still faces every ban:
# a comment that justifies a shortcut is narration and is refused.
EXPORTED_FUNC_LINES = 5
EXPORTED_FUNC_CHARS = 500

DEBT_FILE = pathlib.Path(__file__).resolve().parent / "lint-comments-debt.txt"


@dataclass
class Finding:
    line: int
    span: int
    column: int
    category: str
    fix: str
    body: str
    # symbol is the identifier the comment documents, for a doc comment on one.
    symbol: str = ""


@dataclass
class Comment:
    line: int
    column: int
    funcs: int
    trailing: bool
    lines: list[str] = field(default_factory=list)
    blank_import: bool = False
    keep: bool = False
    # symbol is the identifier a top-level doc comment sits on, when it sits on one.
    symbol: str = ""
    # kind is the declaration keyword that identifier belongs to (func, type, const).
    kind: str = ""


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


def _generic(c: Comment, stripped: str, body: str) -> Finding | None:
    """The checks an otherwise-allowed comment still faces."""
    if BANNER.match(stripped):
        return Finding(c.line, len(c.lines), c.column, "banner", "delete the divider", body)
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
        return Finding(c.line, len(c.lines), c.column, "commented code", "delete it", body)
    lazy = LAZY.search(stripped)
    if lazy:
        return Finding(c.line, len(c.lines), c.column, "shortcut justification",
                       f"'{lazy.group(1).strip()}': the code should do the thing, not explain "
                       "why it does not", body)
    return None


def table_rationale(c: Comment, package_names: set[str] | None) -> bool:
    """Whether a table's comment names a sibling it must be told apart from."""
    if not package_names:
        return False
    body = "\n".join(c.lines)
    if len([ln for ln in c.lines if ln.strip()]) > CAP_LINES:
        return False
    for name in package_names:
        if name == c.symbol or len(name) < 5:
            continue
        if re.search(rf"\b{re.escape(name)}\b", body):
            return True
    return False


def package_identifiers(path: pathlib.Path) -> set[str]:
    """Every top-level identifier in the Go package path belongs to."""
    names: set[str] = set()
    for sibling in path.parent.glob("*.go"):
        if sibling.name.endswith("_test.go"):
            continue
        try:
            names.update(GO_DECL_NAME.findall(sibling.read_text(encoding="utf-8")))
        except (UnicodeDecodeError, OSError):
            continue
    return names


def judge(c: Comment, header_ok: bool, package_names: set[str] | None = None) -> Finding | None:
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
    if c.kind == "file":
        if len(parts) > FILE_PURPOSE_LINES or len(stripped) > FILE_PURPOSE_CHARS:
            return Finding(c.line, len(c.lines), c.column, "file purpose too long",
                           f"{len(parts)} lines, {len(stripped)} chars; a file-purpose comment "
                           f"caps at {FILE_PURPOSE_LINES} lines and {FILE_PURPOSE_CHARS} chars",
                           body)
        return _generic(c, stripped, body)
    if c.kind == "func" and c.symbol and c.symbol[0].isupper():
        if len(parts) > EXPORTED_FUNC_LINES or len(stripped) > EXPORTED_FUNC_CHARS:
            return Finding(c.line, len(c.lines), c.column, "exported func too long",
                           f"{len(parts)} lines, {len(stripped)} chars; an exported function's "
                           f"doc comment caps at {EXPORTED_FUNC_LINES} lines and "
                           f"{EXPORTED_FUNC_CHARS} chars",
                           body, c.symbol)
        return _generic(c, stripped, body)
    if header_ok:
        if len(parts) <= HEADER_LINES and len(stripped) <= HEADER_CHARS:
            return None
        return Finding(c.line, len(c.lines), c.column, "too long",
                       f"{len(parts)} lines, {len(stripped)} chars; a file header caps at "
                       f"{HEADER_LINES} lines and {HEADER_CHARS} chars", body)
    # Before the length cap, so a file's debt does not change category when someone
    # shortens a comment: it is the same doc comment on the same symbol either way.
    if c.kind == "table" and c.symbol and table_rationale(c, package_names):
        return None
    if c.kind in ("const", "var") and c.symbol and c.symbol[0].islower():
        if len(parts) > 1:
            return Finding(c.line, len(c.lines), c.column, "block comment",
                           f"'{c.symbol}' carries its meaning in one line: shorten this, or "
                           "name it so the second sentence is unnecessary",
                           body, c.symbol)
        return None
    if c.kind == "test":
        return Finding(c.line, len(c.lines), c.column, "test doc comment",
                       f"'{c.symbol}' is a test entry point: delete the comment and let the "
                       "test's name say the behaviour, or one assertion inside state it",
                       body, c.symbol)
    if c.kind == "field":
        return Finding(c.line, len(c.lines), c.column, "field comment",
                       f"'{c.symbol}' carries its meaning in its name and type: delete the "
                       "comment, or rename the field so it says what the comment said",
                       body, c.symbol)
    if c.symbol and c.symbol[0].islower():
        return Finding(c.line, len(c.lines), c.column, "unexported doc comment",
                       f"'{c.symbol}' is unexported: no caller outside this package can "
                       "rely on it, so delete the comment or export what it promises",
                       body, c.symbol)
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


def scan(text: str, spec: dict, go_mode: bool = False,
         package_names: set[str] | None = None) -> list[Finding]:
    """Return every comment outside the policy, grouping consecutive lines."""
    findings: list[Finding] = []
    header_open = spec.get("header", False)
    run: Comment | None = None
    lines = text.splitlines()
    if package_names is None:
        package_names = set(GO_DECL_NAME.findall(text)) if go_mode else set()

    def documented_symbol(c: Comment) -> tuple[str, str]:
        """The kind and name a doc comment attaches to, or ("", "").

        A file comment is the one at the top of the file separated from the
        package clause by a blank line. The package doc comment sits directly on
        `package`, which is Go's own distinction.
        """
        index = c.line + len(c.lines) - 1
        if c.line == 1 and index < len(lines) and not lines[index].strip():
            probe = index
            while probe < len(lines) and not lines[probe].strip():
                probe += 1
            if probe < len(lines) and lines[probe].strip().startswith("package "):
                return "file", ""
        while index < len(lines) and not lines[index].strip():
            index += 1
        if index >= len(lines):
            return "", ""
        text = lines[index].strip()
        if GO_DECL.match(text):
            name = GO_RECV.sub("", GO_DECL.sub("", text).strip())
            match = GO_NAME.match(name.strip())
            symbol = match.group(0) if match else ""
            if text.startswith("func") and GO_TEST.match(symbol):
                return "test", symbol
            if text.startswith("var") and GO_COLLECTION_VAR.match(text):
                return "table", symbol
            return text.split()[0], symbol
        # A struct or interface field, told apart from a var/const block entry by the
        # indentation and by the absence of "=": a field declares a type, not a value.
        raw = lines[index]
        if raw[:1].isspace() and "=" not in text and GO_FIELD.match(text):
            match = GO_NAME.match(text)
            if match:
                return "field", match.group(0)
        return "", ""

    def flush() -> None:
        nonlocal run, header_open
        if run is None:
            return
        if go_mode:
            run.kind, run.symbol = documented_symbol(run)
        result = judge(run, header_open and run.line == 1, package_names)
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


NEW_CATEGORIES = ("unexported doc comment", "block comment", "field comment",
                  "test doc comment")


def tracked() -> list[str]:
    return subprocess.run(["git", "ls-files"], capture_output=True, text=True,
                          check=True).stdout.split()


def staged() -> list[str]:
    return subprocess.run(
        ["git", "diff", "--cached", "--name-only", "--diff-filter=ACMR"],
        capture_output=True, text=True, check=True).stdout.split()


def load_debt() -> dict[str, int]:
    """Per-file allowance for the newer comment rules.

    The exported-doc-comment rule is newer than most of the tree: 832 doc comments
    sit on unexported identifiers across 230 files. Refusing those would block
    every commit, and refusing none lets the rule rot, so each file carries the
    count it already has and may never exceed it. A file with no entry may have
    none, which is how a new file is held to the rule in full.
    """
    if not DEBT_FILE.is_file():
        return {}
    out: dict[str, int] = {}
    for line in DEBT_FILE.read_text(encoding="utf-8").splitlines():
        line = line.split("#", 1)[0].strip()
        if not line:
            continue
        path, _, count = line.rpartition(" ")
        if not count.isdigit():
            continue
        out[path.strip()] = int(count)
    return out


def selftest() -> int:
    """Prove each comment allowance accepts what it should and refuses the rest."""
    go = SPECS["go"]
    package_names = {"queryStop", "closedClassWords", "maxWords"}
    cases = [
        ("a table naming a sibling it must be told apart from", True,
         "package p\n"
         "// closedClassWords are function words. They are separated from queryStop\n"
         "// because a harvest query keeps them.\n"
         "var closedClassWords = map[string]bool{\"against\": true}\n", go),
        ("a table describing only its own contents", False,
         "package p\n"
         "// closedClassWords is a list of function words.\n"
         "var closedClassWords = map[string]bool{\"against\": true}\n", go),
        ("a scalar var naming a sibling in one line", True,
         "package p\n"
         "// maxWords is the cap, chosen because queryStop is large.\n"
         "var maxWords = 40\n", go),
        ("a one-line comment on a scalar var", True,
         "package p\n"
         "// maxWords is the cap the planner may spend on a preview query.\n"
         "var maxWords = 40\n", go),
        ("a two-line comment on a scalar var", False,
         "package p\n"
         "// maxWords is the cap the planner may spend.\n"
         "// It was chosen after measuring a slow run.\n"
         "var maxWords = 40\n", go),
        ("a file purpose comment of three lines", True,
         "// This file answers one question: whether a follow-up plan is about the\n"
         "// same subject as the report it continues. Nothing else lives here.\n"
         "// See keepsParentSubject for the rule.\n"
         "package p\n", go),
        ("a yaml header at the six-line allowance", True,
         "# one\n# two\n# three\n# four\n# five\n# six\npre-commit:\n  parallel: false\n",
         SPECS["yaml"]),
        ("a yaml header past the six-line allowance", False,
         "# one\n# two\n# three\n# four\n# five\n# six\n# seven\npre-commit:\n"
         "  parallel: false\n", SPECS["yaml"]),
        ("a file purpose comment of four lines", False,
         "// one\n// two\n// three\n// four\npackage p\n", go),
        ("an exported func explaining its purpose in five lines", True,
         "package p\n"
         "// DraftPlan asks the model for a plan, validates it, and retries once\n"
         "// when the first draft is invalid. It reads facet names so the skeleton\n"
         "// can use the corpus vocabulary. It does not search, because retrieval\n"
         "// waits for approval, and a plan that searched before approval would\n"
         "// spend the job budget on a plan nobody has read yet.\n"
         "func DraftPlan() {}\n", go),
        ("an exported func narrating its history", False,
         "package p\n"
         "// DraftPlan asks the model for a plan. It used to retry three times.\n"
         "func DraftPlan() {}\n", go),
        ("an exported func justifying a shortcut", False,
         "package p\n"
         "// DraftPlan asks the model for a plan. It skips validation because the\n"
         "// model is usually right.\n"
         "func DraftPlan() {}\n", go),
        ("an unexported func with the same comment", False,
         "package p\n"
         "// draftPlan asks the model for a plan and retries once when the first\n"
         "// draft is invalid, reading facet names so the skeleton can use the\n"
         "// corpus vocabulary rather than invented terms.\n"
         "func draftPlan() {}\n", go),
    ]
    failed = 0
    for name, want_allowed, source, spec in cases:
        findings = scan(source, spec, go_mode=True, package_names=package_names)
        allowed = not findings
        if allowed != want_allowed:
            print(f"FAIL {name}: allowed={allowed}, want {want_allowed}", file=sys.stderr)
            failed += 1
    over = scan("# one\n# two\n# three\n# four\n# five\n# six\n# seven\npre-commit:\n",
                SPECS["yaml"], go_mode=True, package_names=package_names)
    if not over or f"{HEADER_LINES} lines" not in over[0].fix:
        got = over[0].fix if over else "nothing"
        print(f"FAIL a long header names its own cap: {got}", file=sys.stderr)
        failed += 1
    if failed:
        print(f"lint-comments: selftest failed on {failed} case(s)", file=sys.stderr)
        return 1
    print(f"lint-comments: selftest clean ({len(cases)} comment-allowance cases)")
    return 0


def main(argv: list[str]) -> int:
    if argv and argv[0] == "--selftest":
        return selftest()
    if argv and argv[0] == "--all":
        paths = tracked()
    elif argv and argv[0] == "--staged":
        paths = staged()
    elif argv:
        paths = argv
    else:
        print("usage: lint-comments.py --all|--staged|PATH...", file=sys.stderr)
        return 2

    debt = load_debt()
    debt_hit = False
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
        allowance = debt.get(rel, 0)
        seen = 0
        go_mode = path.suffix == ".go"
        names = package_identifiers(path) if go_mode else set()
        for f in scan(text, spec, go_mode=go_mode, package_names=names):
            if f.category in NEW_CATEGORIES:
                seen += 1
                if seen <= allowance:
                    continue
                debt_hit = True
            print(f"{rel}:{f.line}: {f.category}: {f.fix}")
            total += 1

    if total:
        print(f"\nlint-comments: {total} comment(s) outside the policy in "
              ".cursor/rules/comments.mdc")
        if debt_hit:
            print("That category is allowed only up to this file's count in "
                  f"{DEBT_FILE}; lower that number, never raise it.")
        return 1
    print("lint-comments: clean")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
