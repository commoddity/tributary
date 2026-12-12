#!/usr/bin/env python3
"""Refuse an environment override for a setting that belongs in the config file.

`backend/config` applies environment variables after the YAML, so an env var
always wins. A setting with both channels therefore has a second, invisible
source of truth: a compose `${VAR:-false}` shadows a file that says `true`.

Sections in FILE_ONLY are fixed behaviour, not deployment wiring: a debug
switch, a prompt, a retrieval default. Whether a section is deployment-variable
is the judgment; this list is where it is made, once, in a diff a reviewer sees.

Usage: lint-config-channels.py [--all | --selftest]
Exit 1 on any finding, naming the variable and the section that refuses it.
"""

from __future__ import annotations

import pathlib
import re
import sys

FILE_ONLY = {"debug"}

CONFIG = pathlib.Path("backend/config/config.go")
COMPOSE_DIR = pathlib.Path("docker/compose")

ENV_ENTRY = re.compile(r'"(TRIBUTARY_[A-Z0-9_]+)"\s*:\s*"([a-z0-9_.]+)"')
COMPOSE_VAR = re.compile(r"^\s+(TRIBUTARY_[A-Z0-9_]+)\s*:", re.MULTILINE)


def section_of(var: str) -> str:
    """section_of reads the section from SECTION__KEY, lowercased."""
    rest = var.removeprefix("TRIBUTARY_")
    return rest.split("__", 1)[0].lower()


def find(env_keys: dict[str, str], compose: list[tuple[str, str]]) -> list[str]:
    """find returns one line per variable that a file-only section refuses."""
    findings: list[str] = []
    for var, key in sorted(env_keys.items()):
        if key.split(".", 1)[0] in FILE_ONLY:
            findings.append(
                f"{CONFIG}: {var} maps to {key}: {key.split('.', 1)[0]!r} is "
                "fixed behaviour, so it is set in the config file only and "
                f"removed from {CONFIG.name}'s envKeys"
            )
    for where, var in sorted(compose):
        if section_of(var) in FILE_ONLY:
            findings.append(
                f"{where}: {var}: a compose default always overrides the YAML, "
                f"so {section_of(var)!r} settings are never passed to the container"
            )
    return findings


def read_env_keys(text: str) -> dict[str, str]:
    start = text.find("var envKeys = map[string]string{")
    if start < 0:
        return {}
    end = text.find("\n}", start)
    return dict(ENV_ENTRY.findall(text[start:end]))


def read_compose(directory: pathlib.Path) -> list[tuple[str, str]]:
    out: list[tuple[str, str]] = []
    for path in sorted(directory.glob("*.yaml")):
        for var in COMPOSE_VAR.findall(path.read_text(encoding="utf-8")):
            out.append((str(path), var))
    return out


def selftest() -> int:
    cases = [
        ("an env key under a file-only section", {"TRIBUTARY_DEBUG__RESEARCH_EXPORT": "debug.research_export"}, [], 1),
        ("an env key for deployment wiring", {"TRIBUTARY_HTTP__LISTEN": "http.listen"}, [], 0),
        ("a compose default for a file-only section", {}, [("compose.yaml", "TRIBUTARY_DEBUG__RESEARCH_EXPORT")], 1),
        ("a compose default for deployment wiring", {}, [("compose.yaml", "TRIBUTARY_HTTP__LISTEN")], 0),
        ("a credential in a file-only section", {}, [("compose.yaml", "TRIBUTARY_DEBUG__API_KEY")], 1),
    ]
    failed = 0
    for name, env_keys, compose, want in cases:
        got = len(find(env_keys, compose))
        if got != want:
            print(f"FAIL {name}: {got} finding(s), want {want}", file=sys.stderr)
            failed += 1
    if failed:
        print(f"lint-config-channels: selftest failed on {failed} case(s)", file=sys.stderr)
        return 1
    print(f"lint-config-channels: selftest clean ({len(cases)} cases)")
    return 0


def main(argv: list[str]) -> int:
    if argv and argv[0] == "--selftest":
        return selftest()
    if not CONFIG.is_file():
        print(f"lint-config-channels: {CONFIG} not found", file=sys.stderr)
        return 2
    findings = find(read_env_keys(CONFIG.read_text(encoding="utf-8")), read_compose(COMPOSE_DIR))
    if findings:
        for line in findings:
            print(line)
        print(f"\nlint-config-channels: {len(findings)} finding(s)")
        return 1
    print("lint-config-channels: clean")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
