#!/usr/bin/env python3
"""Refuse a bare decimal literal of five or more digits in Go source.

`go.mdc` asks for `12_000` and `1_500_000`, because a bare `12000` is easy to
misread by a factor of ten and these values are usually byte or token budgets.
No linter in the configured set reads a literal's spelling, so this does.

Usage: lint-numerals.py [--all | PATH...]
Exit 1 on any finding, naming the grouped form to write instead.
"""

from __future__ import annotations

import pathlib
import re
import subprocess
import sys

LITERAL = re.compile(r"(?<![\w_.])(\d{5,})(?![\w_.])")
STRIP = re.compile(r'("(?:\\.|[^"\\])*"|`[^`]*`)')


def grouped(digits: str) -> str:
    out = ""
    for i, ch in enumerate(reversed(digits)):
        if i and i % 3 == 0:
            out = "_" + out
        out = ch + out
    return out


def main(argv: list[str]) -> int:
    if argv and argv[0] != "--all":
        paths = [p for p in argv if p.endswith(".go")]
    else:
        paths = subprocess.run(["git", "ls-files", "*.go"], capture_output=True,
                               text=True, check=True).stdout.split()

    findings = 0
    for rel in paths:
        if rel.endswith("_test.go") or "/sqlc/" in rel:
            continue
        path = pathlib.Path(rel)
        if not path.is_file():
            continue
        for number, line in enumerate(path.read_text(encoding="utf-8").splitlines(), 1):
            if line.lstrip().startswith("//"):
                continue
            code = STRIP.sub("", line)
            for match in LITERAL.finditer(code):
                digits = match.group(1)
                if digits.startswith("0"):
                    continue
                print(f"{rel}:{number}: '{digits}' has no separators: write "
                      f"'{grouped(digits)}'")
                findings += 1

    if findings:
        print(f"\nlint-numerals: {findings} finding(s); see go.mdc")
        return 1
    print("lint-numerals: clean")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
