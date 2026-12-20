#!/usr/bin/env python3
"""Prove the pre-write comment guard denies a bad comment and allows a good one.

Run by `make lint-guard`. Feeds synthetic Cursor hook payloads (preToolUse on
Write and StrReplace, postToolUse after a successful edit) to
.cursor/hooks/comment-guard.sh and checks the JSON verdict each returns.
"""

from __future__ import annotations

import json
import pathlib
import subprocess
import sys

ROOT = pathlib.Path(__file__).resolve().parent.parent
GUARD = ROOT / ".cursor" / "hooks" / "comment-guard.sh"


def run(payload: dict) -> dict:
    proc = subprocess.run(
        [str(GUARD)],
        input=json.dumps(payload),
        text=True,
        capture_output=True,
        cwd=ROOT,
    )
    try:
        return json.loads(proc.stdout) if proc.stdout.strip() else {}
    except json.JSONDecodeError:
        return {}


def main() -> int:
    tmp = ROOT / "backend" / "guard_probe.go"
    tmp.write_text("package probe\n", encoding="utf-8")
    failed = 0
    try:
        good = {
            "hook_event_name": "preToolUse",
            "tool_name": "Write",
            "tool_input": {
                "file_path": str(tmp),
                "contents": "package probe\n\n// maxItems is the cap the planner may spend on a preview query.\nconst maxItems = 40\n",
            },
        }
        in_body = {
            "hook_event_name": "preToolUse",
            "tool_name": "Write",
            "tool_input": {
                "file_path": str(tmp),
                "contents": "package probe\n\nfunc f() {\n\t// this loop walks every item\n\t_ = 1\n}\n",
            },
        }
        narrating = {
            "hook_event_name": "preToolUse",
            "tool_name": "StrReplace",
            "tool_input": {
                "file_path": str(tmp),
                "old_string": "package probe\n",
                "new_string": "package probe\n\n// Previously this used a map.\nvar names = map[string]bool{}\n",
            },
        }
        post = {
            "hook_event_name": "postToolUse",
            "tool_name": "Write",
            "tool_input": {"file_path": str(tmp)},
            "tool_output": "{}",
        }

        if run(good).get("permission") != "allow":
            print(f"FAIL good comment was not allowed: {run(good)}", file=sys.stderr)
            failed += 1
        if run(in_body).get("permission") != "deny":
            print(f"FAIL in-body comment was not denied: {run(in_body)}", file=sys.stderr)
            failed += 1
        if run(narrating).get("permission") != "deny":
            print(f"FAIL narrating comment was not denied: {run(narrating)}", file=sys.stderr)
            failed += 1
        tmp.write_text("package probe\n\nfunc f() {\n\t// walks every item\n}\n", encoding="utf-8")
        if not run(post).get("additional_context"):
            print(f"FAIL postToolUse did not inject context: {run(post)}", file=sys.stderr)
            failed += 1
    finally:
        try:
            tmp.unlink()
        except OSError:
            pass
    if failed:
        print("lint-guard: comment-guard does not refuse what it must", file=sys.stderr)
        return 1
    print("lint-guard: comment guard clean")
    return 0


if __name__ == "__main__":
    sys.exit(main())
