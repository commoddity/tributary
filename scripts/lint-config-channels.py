#!/usr/bin/env python3
"""Refuse a non-secret setting that reaches the process through the environment.

The config file is the only channel for a non-secret setting. The environment
carries credentials and the config path, nothing else: a compose
`${VAR:-default}` silently overrides a YAML file that says something different,
and the value has two homes that can disagree.

SECRET is the allow-list, and each entry names why the value cannot be in the
file. Anything else is refused, so a new setting is file-only by default.

Usage: lint-config-channels.py [--all | --selftest]
Exit 1 on any finding, naming the variable and where its value belongs.
"""

from __future__ import annotations

import pathlib
import re
import sys

SECRET = {
    "TRIBUTARY_CONFIG": "the config path, which the process cannot read from a file it has not opened yet",
    "TRIBUTARY_DB__URL": "a connection URL with a password",
    "TRIBUTARY_AUTH__DEV_TOKEN": "a token",
    "TRIBUTARY_AUTH__PUSH_TOKEN": "a token",
    "TRIBUTARY_AUTH__EXPORT_TOKEN": "a token",
    "TRIBUTARY_AUTH__CLIENT_SECRET": "a client secret",
    "TRIBUTARY_EMBED__API_KEY": "an API key",
    "TRIBUTARY_EMBED__LOCAL_API_KEY": "an API key",
    "TRIBUTARY_EMBED__BULK_API_KEY": "an API key",
    "TRIBUTARY_RERANK__API_KEY": "an API key",
    "TRIBUTARY_IDENTITY__MANAGEMENT_CLIENT_SECRET": "a client secret",
    "TRIBUTARY_IDENTITY__EVAL_CLIENT_SECRET": "a client secret",
    "TRIBUTARY_WEB_AUTH__CLIENT_SECRET": "a client secret",
    "TRIBUTARY_KEYS__ENCRYPTION_KEY": "a key-encryption secret",
}

MODEL_KEY = re.compile(r"^TRIBUTARY_MODELS__[A-Z0-9_]+_API_KEY$")
ENV_ENTRY = re.compile(r'"(TRIBUTARY_[A-Z0-9_]+)"\s*:')
COMPOSE_VAR = re.compile(r"^\s+(TRIBUTARY_[A-Z0-9_]+)\s*:", re.MULTILINE)

CONFIG = pathlib.Path("backend/config/config.go")
COMPOSE_DIR = pathlib.Path("docker/compose")


def secret(var: str) -> bool:
    return var in SECRET or bool(MODEL_KEY.match(var))


def find(env_keys: list[str], compose: list[tuple[str, str]]) -> list[str]:
    findings: list[str] = []
    for var in sorted(set(env_keys)):
        if not secret(var):
            findings.append(
                f"{CONFIG}: {var} maps an environment variable to a config key: "
                "a non-secret setting is set in the config file only, so delete "
                "this entry and read the key from the file"
            )
    for where, var in sorted(compose):
        if not secret(var):
            findings.append(
                f"{where}: {var}: a compose default always overrides the YAML, "
                "so a non-secret setting is never passed to the container; put it "
                "in a mounted YAML overlay instead"
            )
    return findings


def read_env_keys(text: str) -> list[str]:
    start = text.find("func applyEnvironment(")
    if start < 0:
        return []
    end = text.find("\n\treturn nil\n}", start)
    body = text[start:end] if end >= 0 else text[start:]
    return sorted(set(re.findall(r'case "(TRIBUTARY_[A-Z0-9_]+)"', body)))


def read_compose(directory: pathlib.Path) -> list[tuple[str, str]]:
    """read_compose returns the variables set on the `tributary` service only.

    The rule is about the Go process, which reads exactly one config file. A
    sibling service's variable (the Vite dev server's API origin) is not a
    setting of that process and is out of scope.
    """
    out: list[tuple[str, str]] = []
    for path in sorted(directory.glob("*.yaml")):
        service = ""
        for line in path.read_text(encoding="utf-8").splitlines():
            top = re.match(r"^  ([a-z][a-z0-9_-]*):\s*$", line)
            if top:
                service = top.group(1)
                continue
            if service != "tributary":
                continue
            for var in COMPOSE_VAR.findall(line):
                out.append((str(path), var))
    return out


def selftest() -> int:
    cases = [
        ("an env key for a non-secret setting", ["TRIBUTARY_DEBUG__RESEARCH_EXPORT"], [], 1),
        ("an env key for a secret", ["TRIBUTARY_EMBED__API_KEY"], [], 0),
        ("a compose default for a non-secret setting", [], [("c.yaml", "TRIBUTARY_HTTP__LISTEN")], 1),
        ("a compose secret", [], [("c.yaml", "TRIBUTARY_EMBED__API_KEY")], 0),
        ("a model API key", ["TRIBUTARY_MODELS__DEEPSEEK_API_KEY"], [], 0),
        ("the key encryption secret", ["TRIBUTARY_KEYS__ENCRYPTION_KEY"], [], 0),
        ("the eval client secret", ["TRIBUTARY_IDENTITY__EVAL_CLIENT_SECRET"], [], 0),
        ("the config path", [], [("c.yaml", "TRIBUTARY_CONFIG")], 0),
        ("a novel non-secret key", ["TRIBUTARY_WHATEVER__THING"], [], 1),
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
