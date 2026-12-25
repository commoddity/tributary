#!/usr/bin/env python3
"""Refuse a comment `make lint-comments` refuses, before it is written."""

from __future__ import annotations

import importlib.util
import json
import pathlib
import sys

ROOT = pathlib.Path(__file__).resolve().parent.parent.parent


def load_lint():
    spec = importlib.util.spec_from_file_location(
        "lint_comments", ROOT / "scripts" / "lint-comments.py"
    )
    mod = importlib.util.module_from_spec(spec)
    sys.modules["lint_comments"] = mod
    spec.loader.exec_module(mod)
    return mod


def candidate_text(tool_input: dict, current: str) -> str | None:
    if "contents" in tool_input:
        return tool_input["contents"]
    if "content" in tool_input:
        return tool_input["content"]
    edits = tool_input.get("edits")
    if isinstance(edits, list) and edits:
        text = current
        for e in edits:
            if not isinstance(e, dict):
                return None
            old, new = e.get("old_string", ""), e.get("new_string", "")
            if old not in text:
                return None
            text = text.replace(old, new, 1)
        return text
    old, new = tool_input.get("old_string"), tool_input.get("new_string")
    if old is not None and new is not None:
        if old not in current:
            return None
        return current.replace(old, new, 1)
    return None


def findings_for(lint, rel_path: str, text: str) -> list[str]:
    path = pathlib.Path(rel_path)
    if lint.skipped(rel_path):
        return []
    spec = lint.spec_for(path)
    if spec is None:
        return []
    debt = lint.load_debt().get(rel_path, 0)
    seen = 0
    go_mode = path.suffix == ".go"
    names = lint.package_identifiers(ROOT / rel_path) if go_mode else set()
    out = []
    for f in lint.scan(text, spec, go_mode=go_mode, package_names=names):
        if f.category in lint.NEW_CATEGORIES:
            seen += 1
            if seen <= debt:
                continue
        out.append(f"{rel_path}:{f.line}: {f.category}: {f.fix}")
    return out


DISK_EVENTS = {"postToolUse", "afterFileEdit"}


def allow(event: str) -> int:
    if event in DISK_EVENTS:
        print("{}")
    else:
        print(json.dumps({"permission": "allow"}))
    return 0


def main() -> int:
    event = ""
    try:
        data = json.load(sys.stdin)
        event = str(data.get("hook_event_name", ""))
        tool_input = data.get("tool_input") or {}
        if not isinstance(tool_input, dict):
            tool_input = {}
        raw_path = (
            tool_input.get("file_path")
            or tool_input.get("path")
            or data.get("file_path")
            or data.get("path")
            or ""
        )
        if not raw_path:
            return allow(event)
        p = pathlib.Path(raw_path)
        if not p.is_absolute():
            p = ROOT / p
        try:
            rel = p.resolve().relative_to(ROOT.resolve()).as_posix()
        except Exception:
            rel = pathlib.Path(raw_path).name
        try:
            current = p.read_text(encoding="utf-8") if p.is_file() else ""
        except Exception:
            current = ""
        lint = load_lint()
        if event in DISK_EVENTS:
            candidate = current
        else:
            candidate = candidate_text(tool_input, current)
        findings = [] if candidate is None else findings_for(lint, rel, candidate)
        if not findings:
            return allow(event)
        message = (
            "COMMENT POLICY: this edit adds a comment make lint-comments refuses "
            "(.cursor/rules/comments.mdc). A comment cannot justify a shortcut, "
            "narrate history, sit inside a function body, or trail code. Encode "
            "the constraint in a name, constant, or test, then edit again:\n"
            + "\n".join(findings[:20])
        )
        if event in DISK_EVENTS:
            print(json.dumps({"additional_context": message}))
        else:
            print(json.dumps({
                "permission": "deny",
                "user_message": "Blocked: comment policy violation in the proposed edit.",
                "agent_message": message,
            }))
        return 0
    except Exception:
        return allow(event)


if __name__ == "__main__":
    sys.exit(main())
