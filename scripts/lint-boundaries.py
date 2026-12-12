#!/usr/bin/env python3
"""Refuse the three architecture rules no Go linter expresses.

  1. Only backend/config reads the environment.
  2. Only backend/database/store imports backend/database/sqlc.
  3. A package's sentinel errors live in its errors.go.

Usage: lint-boundaries.py [--all | PATH...]
Exit 1 on any finding, naming the file, the line and the package that owns the
allowed path.
"""

from __future__ import annotations

import pathlib
import re
import subprocess
import sys

ENV = re.compile(r"\bos\.(Getenv|LookupEnv|Environ|Setenv|Unsetenv)\(")
SQLC = re.compile(r'"github\.com/commoddity/tributary/backend/database/sqlc"')
SENTINEL = re.compile(r"^\s*(?:var\s+)?Err[A-Za-z0-9_]*\s*=\s*(?:errors\.New|fmt\.Errorf)")

ENV_OWNER = "backend/config"
SQLC_OWNER = "backend/database/store"
ERRORS_FILE = "errors.go"

# Sentinel errors declared before the rule, per file. The sweep that moves them to
# errors.go lowers these; nothing may raise one.
DEBT_FILE = pathlib.Path(__file__).resolve().parent / "lint-errors-debt.txt"


def go_files(paths: list[str]) -> list[str]:
    return [p for p in paths if p.endswith(".go") and p.startswith("backend/")]


def tracked() -> list[str]:
    return subprocess.run(["git", "ls-files"], capture_output=True, text=True,
                          check=True).stdout.split()


def load_debt() -> dict[str, int]:
    """Per-file allowance for sentinel errors declared before the rule."""
    if not DEBT_FILE.is_file():
        return {}
    out: dict[str, int] = {}
    for line in DEBT_FILE.read_text(encoding="utf-8").splitlines():
        line = line.split("#", 1)[0].strip()
        if not line:
            continue
        path, _, count = line.rpartition(" ")
        if count.isdigit():
            out[path.strip()] = int(count)
    return out


def main(argv: list[str]) -> int:
    paths = go_files(tracked() if (not argv or argv[0] == "--all") else argv)
    debt = load_debt()
    findings = 0

    for rel in paths:
        if rel.endswith("_test.go"):
            continue
        path = pathlib.Path(rel)
        if not path.is_file():
            continue
        stray = 0
        allowance = debt.get(rel, 0)
        for number, line in enumerate(path.read_text(encoding="utf-8").splitlines(), 1):
            if not rel.startswith(ENV_OWNER) and ENV.search(line):
                print(f"{rel}:{number}: environment read outside {ENV_OWNER}: "
                      "flow the value through config, which is the one package "
                      "that reads the environment")
                findings += 1
            if SQLC.search(line) and not rel.startswith(SQLC_OWNER):
                print(f"{rel}:{number}: database/sqlc imported outside {SQLC_OWNER}: "
                      "call the store method instead, or add the read to "
                      "backend/database/queries and regenerate")
                findings += 1
            if SENTINEL.match(line) and not rel.endswith("/" + ERRORS_FILE):
                stray += 1
                if stray <= allowance:
                    continue
                print(f"{rel}:{number}: sentinel error outside {ERRORS_FILE}: "
                      "move it to the package's " + ERRORS_FILE + ", where a "
                      "caller branches on it and a reader looks for it")
                findings += 1

    if findings:
        print(f"\nlint-boundaries: {findings} finding(s)")
        return 1
    print("lint-boundaries: clean")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
