#!/usr/bin/env python3
"""Refuse the two architecture rules no Go linter expresses.

  1. Only backend/config reads the environment.
  2. Only backend/database/store imports backend/database/sqlc.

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

ENV_OWNER = "backend/config"
SQLC_OWNER = "backend/database/store"


def go_files(paths: list[str]) -> list[str]:
    return [p for p in paths if p.endswith(".go") and p.startswith("backend/")]


def tracked() -> list[str]:
    return subprocess.run(["git", "ls-files"], capture_output=True, text=True,
                          check=True).stdout.split()


def main(argv: list[str]) -> int:
    paths = go_files(tracked() if (not argv or argv[0] == "--all") else argv)
    findings = 0

    for rel in paths:
        if rel.endswith("_test.go"):
            continue
        path = pathlib.Path(rel)
        if not path.is_file():
            continue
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

    if findings:
        print(f"\nlint-boundaries: {findings} finding(s)")
        return 1
    print("lint-boundaries: clean")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
