#!/usr/bin/env python3
"""Refuse a browser spec that needs the live stack but is not listed.

`frontend/e2e/` is collected wholesale, so a spec needing Compose fails in CI on
a refused connection, and one creating real research jobs spends budget on every
pull request. The list of live specs in playwright.config.ts is the decision;
this refuses a spec that reaches the network without joining it.

Usage: lint-e2e-live.py   (no arguments; reads the tracked tree)
"""

from __future__ import annotations

import pathlib
import re
import subprocess
import sys

CONFIG = pathlib.Path("frontend/playwright.config.ts")
SPEC_DIR = pathlib.Path("frontend/e2e")

# A spec that drives the real stack names one of these.
LIVE_MARKERS = re.compile(
    r"TRIBUTARY_E2E_LIVE|/v1/research|research/clarify|/mcp\b|signInWithPassword"
)

# A spec that stubs the whole API answers every request itself, so it drives nothing.
STUBBED_API = re.compile(r"route\(\s*['\"]\*\*/v1/\*\*['\"]")


def main() -> int:
    if not CONFIG.is_file() or not SPEC_DIR.is_dir():
        print("lint-e2e-live: no browser suite, nothing to check")
        return 0

    config = CONFIG.read_text(encoding="utf-8")
    listed = set(re.findall(r"\*\*/([A-Za-z0-9._-]+\.spec\.ts)", config))

    findings = 0
    specs = sorted(SPEC_DIR.rglob("*.spec.ts"))
    for spec in specs:
        rel = spec.relative_to(SPEC_DIR).as_posix()
        text = spec.read_text(encoding="utf-8")
        if spec.name in listed:
            continue
        if spec.name == "playback.spec.ts":
            continue
        if STUBBED_API.search(text):
            continue
        if LIVE_MARKERS.search(text):
            print(f"{spec}: drives the live stack but is not in the testIgnore "
                  "list in frontend/playwright.config.ts: add it behind "
                  "TRIBUTARY_E2E_LIVE, or stub the API the spec reads")
            findings += 1

    for name in sorted(listed):
        if not (SPEC_DIR / name).is_file() and not list(SPEC_DIR.rglob(name)):
            print(f"{CONFIG}: lists {name} but no such spec exists: remove the "
                  "entry so the list stays true")
            findings += 1

    if findings:
        print(f"\nlint-e2e-live: {findings} finding(s)")
        return 1
    print(f"lint-e2e-live: clean ({len(specs)} specs, {len(listed)} live)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
