#!/usr/bin/env python3
"""Print a timing breakdown for one or more research debug bundles."""

import argparse
import json
import sys
from collections import defaultdict


def ms_label(value: int) -> str:
    if value is None:
        return "0ms"
    seconds = value / 1000.0
    if seconds >= 60:
        return f"{seconds/60:.1f}m ({value}ms)"
    return f"{seconds:.2f}s ({value}ms)"


def summarize_events(trace, label):
    spans = []
    for row in trace:
        started = row.get("started_at") or row.get("at")
        finished = row.get("finished_at") or started
        duration = row.get("duration_ms")
        if duration is None:
            duration = 0
        spans.append({
            "id": row.get("id"),
            "stage": row.get("stage", ""),
            "kind": row.get("kind", ""),
            "sub_question_id": row.get("sub_question_id", ""),
            "turn": row.get("turn", 0),
            "started_at": started,
            "finished_at": finished,
            "duration_ms": int(duration),
        })

    stages = defaultdict(lambda: {"count": 0, "total_ms": 0, "max_ms": 0})
    kinds = defaultdict(lambda: {"count": 0, "total_ms": 0, "max_ms": 0})
    for sp in spans:
        st = stages[sp["stage"]]
        st["count"] += 1
        st["total_ms"] += sp["duration_ms"]
        st["max_ms"] = max(st["max_ms"], sp["duration_ms"])
        kk = kinds[(sp["stage"], sp["kind"])]
        kk["count"] += 1
        kk["total_ms"] += sp["duration_ms"]
        kk["max_ms"] = max(kk["max_ms"], sp["duration_ms"])

    print(f"=== {label} ===")
    if not spans:
        print("no trace rows\n")
        return

    print(f"span sum: {ms_label(sum(sp['duration_ms'] for sp in spans))}")
    print("\nBy stage:")
    for stage, data in sorted(stages.items(), key=lambda item: -item[1]["total_ms"]):
        avg = data["total_ms"] // data["count"]
        print(f"  {stage:16s} n={data['count']:3d} total={ms_label(data['total_ms'])} avg={ms_label(avg)} max={ms_label(data['max_ms'])}")

    print("\nBy kind:")
    for (stage, kind), data in sorted(kinds.items(), key=lambda item: -item[1]["total_ms"]):
        avg = data["total_ms"] // data["count"]
        print(f"  {stage}/{kind:16s} n={data['count']:3d} total={ms_label(data['total_ms'])} avg={ms_label(avg)} max={ms_label(data['max_ms'])}")

    print("\nSlowest spans:")
    for sp in sorted(spans, key=lambda item: -item["duration_ms"])[:10]:
        sub = f" sub={sp['sub_question_id']}" if sp["sub_question_id"] else ""
        print(f"  #{sp['id']} {sp['stage']}/{sp['kind']}{sub} turn={sp['turn']} -> {ms_label(sp['duration_ms'])}")

    print("\nGaps between spans (sorted by duration):")
    gap_list = []
    per_start = sorted(spans, key=lambda item: (item["started_at"] or "", item["id"] or 0))
    for i in range(1, len(per_start)):
        from datetime import datetime
        try:
            prev_end = datetime.fromisoformat(per_start[i-1]["finished_at"])
            cur_start = datetime.fromisoformat(per_start[i]["started_at"])
        except Exception:
            continue
        gap_ms = int((cur_start - prev_end).total_seconds() * 1000)
        if gap_ms > 0:
            gap_list.append((gap_ms, per_start[i-1], per_start[i]))
    for gap_ms, prev, cur in sorted(gap_list, key=lambda item: -item[0])[:10]:
        print(f"  {ms_label(gap_ms)} from #{prev['id']} ({prev['stage']}/{prev['kind']}) to #{cur['id']} ({cur['stage']}/{cur['kind']})")

    first_start = min((sp["started_at"] for sp in spans if sp["started_at"]), default=None)
    last_finish = max((sp["finished_at"] for sp in spans if sp["finished_at"]), default=None)
    if first_start and last_finish:
        from datetime import datetime
        try:
            wall = int((datetime.fromisoformat(last_finish) - datetime.fromisoformat(first_start)).total_seconds() * 1000)
            print(f"\nwall time: {ms_label(wall)}")
        except Exception:
            pass
    print()


def load_bundle(path):
    with open(path, "r", encoding="utf-8") as handle:
        return json.load(handle)


def show_bundle(bundle):
    meta = bundle.get("meta", {})
    if meta.get("timing"):
        t = meta["timing"]
        print("=== Overall meta.timing ===")
        print(f"total={ms_label(t.get('total_ms'))} wall={ms_label(t.get('wall_ms'))} "
              f"critical_path={ms_label(t.get('critical_path_ms'))} idle={ms_label(t.get('idle_ms'))}\n")
    for job in bundle.get("jobs", []):
        trace = job.get("trace", [])
        label = f"job {job.get('id')} ({job.get('method')})"
        summarize_events(trace, label)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("bundles", nargs="+", help="debug bundle JSON paths")
    args = parser.parse_args()
    for path in args.bundles:
        bundle = load_bundle(path)
        show_bundle(bundle)


if __name__ == "__main__":
    try:
        main()
    except FileNotFoundError as exc:
        print(f"file not found: {exc}", file=sys.stderr)
        sys.exit(2)
