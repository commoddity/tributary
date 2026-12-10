#!/usr/bin/env python3
"""Convert the operator's private question draft into an eval set.

The draft is a Markdown document with ids that came from an earlier snapshot of the
corpus. Ids drift; titles do not, so this resolves each gold item by title against
the live database and reports anything it cannot match. Unmatched items are dropped
with a warning rather than guessed at: a gold item invented to make a number look
right is worse than a smaller set.

Usage:
  python3 scripts/private-eval-set.py --input <draft.md> --out <set.yaml> \
      [--database development]

Output goes where --out says. It is the operator's own material, so the caller must
point it outside tracked files or under backend/evals/out/.
"""
import argparse
import json
import re
import subprocess
import sys

COMPOSE = ["docker", "compose", "-f", "docker/compose/compose.yaml"]

KIND_MAP = {
    "lookup": "lookup",
    "multi-hop": "multi_hop",
    "multi_hop": "multi_hop",
    "temporal": "temporal",
    "comparative": "comparative",
    "explanatory-theory": "theory",
    "theory": "theory",
    "attribution": "attribution",
    "unanswerable": "unanswerable",
}

CLASS_MAP = {
    "work_in_corpus": "work_in_corpus",
    "work_absent": "work_absent",
    "general": "general",
}


def psql(database, sql):
    out = subprocess.run(
        COMPOSE + ["exec", "-T", "db", "psql", "-U", "tributary", "-d", database,
                   "-tAF", "\x1f", "-c", sql],
        capture_output=True, text=True,
    )
    if out.returncode != 0:
        raise SystemExit(f"psql failed: {out.stderr.strip()}")
    rows = []
    for line in out.stdout.splitlines():
        if line.strip():
            rows.append(line.split("\x1f"))
    return rows


def normalise(title):
    """Lowercase, strip punctuation and collapse whitespace.

    Titles in the draft are shortened with an ellipsis and carry a quoted form in the
    corpus, so exact comparison would miss almost everything.
    """
    t = title.lower()
    t = t.replace("\u2019", "'").replace("\u2018", "'")
    t = t.replace("\u201c", '"').replace("\u201d", '"')
    t = t.replace("\u2026", "...")
    t = re.sub(r"[^a-z0-9 ]+", " ", t)
    return re.sub(r"\s+", " ", t).strip()


def load_titles(database):
    """Every document's external id and title, keyed by normalised title."""
    rows = psql(database, "SELECT external_id, title FROM documents")
    exact = {}
    for external_id, title in rows:
        exact.setdefault(normalise(title), []).append((external_id, title))
    return exact


def resolve(gold_titles, titles):
    """Resolve a question's gold titles to external ids.

    A unique exact match wins. A shortened title (trailing ellipsis) falls back to a
    unique prefix match. Anything ambiguous is left unresolved rather than guessed:
    scoping a question to the wrong work is worse than leaving it unscoped.
    """
    found, missing = [], []
    for title in gold_titles:
        key = normalise(title)
        if key.endswith("..."):
            key = key[:-3].strip()
        hits = titles.get(key)
        if hits is None and key:
            prefix = [v for k, v in titles.items() if k.startswith(key)]
            flat = [item for group in prefix for item in group]
            hits = flat if len(flat) == 1 else None
        if not hits:
            missing.append(title)
            continue
        # A title held more than once (a twin) counts once; either is a valid hit.
        found.append(hits[0][0])
    return found, missing


QUESTION = re.compile(r"^(\d+)\.\s+\*\*(E\d+)\*\*\s+\"(.*?)\"\s*$")
FIELD = re.compile(r"^\s+-\s+(Kind|Types|Difficulty|Gold|Good answer):\s*(.*)$")
GOLD_ITEM = re.compile(r"`([^`]+)`\s+([a-z_-]+),\s+\"(.+?)\"")


def parse_draft(text):
    questions, current = [], None
    for line in text.splitlines():
        m = QUESTION.match(line.strip())
        if m:
            if current:
                questions.append(current)
            current = {"number": m.group(1), "id": m.group(2), "question": m.group(3),
                       "kind": "lookup", "gold": [], "notes": ""}
            continue
        if current is None:
            continue
        f = FIELD.match(line)
        if not f:
            continue
        name, value = f.group(1), f.group(2).strip()
        if name == "Kind":
            current["kind"] = value.split("·")[0].strip().lower()
        elif name == "Gold":
            current["gold"] = [g[2] for g in GOLD_ITEM.findall(value)]
        elif name == "Good answer":
            current["notes"] = value
        elif name == "Types" and value:
            current["content_types"] = [value.split("·")[0].strip()]
    if current:
        questions.append(current)
    # Continuation lines of a wrapped "Good answer" belong to it.
    return questions


def yaml_quote(s):
    return '"' + s.replace("\\", "\\\\").replace('"', '\\"') + '"'


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--input", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--database", default="development")
    ap.add_argument("--name", default="private-corpus")
    args = ap.parse_args()

    with open(args.input, encoding="utf-8") as fh:
        questions = parse_draft(fh.read())
    if not questions:
        raise SystemExit("no questions parsed; check the draft format")

    titles = load_titles(args.database)
    total_gold = resolved = 0
    lines = [
        "# Generated from the operator's private draft. Not for publication.",
        f"name: {args.name}",
        f"description: {yaml_quote('Private question set over the operator corpus.')}",
        "questions:",
    ]
    for q in questions:
        kind = KIND_MAP.get(q["kind"], "lookup")
        unknown = any(k in q["question"].lower() for k in ("unanswerable",))
        ids, missing = resolve(q["gold"], titles)
        total_gold += len(q["gold"])
        resolved += len(ids)

        # A question with no resolvable gold and a kind that needs it becomes
        # unanswerable rather than a retrieval question scoring zero by accident.
        if not ids:
            kind = "unanswerable"
            cls = "general"
        elif len(ids) > 1:
            cls = "general"
        else:
            cls = "work_in_corpus"
        if unknown:
            kind, cls = "unanswerable", "general"

        lines.append(f"  - id: {q['id'].lower()}")
        lines.append(f"    question: {yaml_quote(q['question'])}")
        lines.append(f"    kind: {kind}")
        lines.append(f"    class: {cls}")
        lines.append("    mode: grounded")
        lines.append(f"    difficulty: medium")
        if ids:
            lines.append("    gold:")
            for external_id in ids:
                lines.append(f"      - provider: corpus")
                lines.append(f"        external_id: {yaml_quote(external_id)}")
        notes = q["notes"] or q["question"]
        lines.append(f"    notes: {yaml_quote(notes)}")
        if missing:
            print(f"  {q['id']}: unresolved gold ({len(missing)}): "
                  + "; ".join(t[:48] for t in missing), file=sys.stderr)

    with open(args.out, "w", encoding="utf-8") as fh:
        fh.write("\n".join(lines) + "\n")

    print(f"questions: {len(questions)}")
    print(f"gold items: {resolved}/{total_gold} resolved against '{args.database}'")
    print(f"written: {args.out}")


if __name__ == "__main__":
    main()
