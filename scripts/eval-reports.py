#!/usr/bin/env python3
"""Pull finished research reports out of the database as one readable document.

A run's report.json carries scores. The reports themselves live in `research_reports`, keyed by
job. This reads them back so a person can read what the judge scored — which is the only evidence
about whether a report is any use, and the one thing a rubric percentage cannot tell you.

It selects a spread rather than the best three: three reports that all scored 15/15 say less about
the system than one strong, one middling and one weak.

Usage:
  python3 scripts/eval-reports.py --jobs FILE --out FILE [--limit 3]
  python3 scripts/eval-reports.py --since '2026-12-08 21:00' --out FILE [--limit 3]

`--jobs` reads one job id per line. `--since` takes every eval job created after that time.
"""
import argparse
import os
import subprocess
import sys

DSN = ["-h", "127.0.0.1", "-U", "tributary", "-d", "development", "-tAF", "\x1f"]


def psql(sql, raw=False):
    env = {"PGPASSWORD": "tributary", "PATH": "/usr/bin:/bin:/usr/local/bin"}
    out = subprocess.run(
        ["psql", *DSN, "-c", sql] if not raw else ["psql", *DSN[:-2], "-tA", "-c", sql],
        capture_output=True,
        text=True,
        env=env,
    )
    if out.returncode != 0:
        sys.exit(out.stderr.strip())
    return out.stdout if raw else [
        line.split("\x1f") for line in out.stdout.splitlines() if line.strip()
    ]


def reports_for(job_ids):
    """Return (job_id, question, markdown, score) for jobs that have a report.

    The markdown is fetched one job at a time. It contains newlines, so a result set of several
    rows cannot be split on lines without shredding it into fragments — the same defect that made
    a document look absent to an earlier version of the eval validator.
    """
    if not job_ids:
        return []
    quoted = ",".join("'%s'" % j.replace("'", "''") for j in job_ids)
    meta = psql(f"""
        SELECT j.id, j.question, j.state
        FROM research_jobs j
        JOIN research_reports r ON r.job_id = j.id
        WHERE j.id IN ({quoted})
        ORDER BY j.created_at
    """)
    out = []
    for row in meta:
        job_id, question, state = row[0], row[1], row[2]
        body = psql(
            "SELECT markdown FROM research_reports WHERE job_id = '%s' "
            "ORDER BY revision DESC LIMIT 1" % job_id.replace("'", "''"),
            raw=True,
        )
        if body.strip():
            out.append((job_id, question, body, state))
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--jobs", help="file with one job id per line")
    ap.add_argument("--since", help="take eval jobs created after this timestamp")
    ap.add_argument("--out", required=True)
    ap.add_argument("--limit", type=int, default=3)
    args = ap.parse_args()

    jobs = []
    if args.jobs:
        with open(args.jobs) as fh:
            jobs = [line.strip() for line in fh if line.strip()]
    elif args.since:
        rows = psql(
            "SELECT id FROM research_jobs "
            f"WHERE owner_subject LIKE 'eval-%' AND created_at > '{args.since}' "
            "ORDER BY created_at"
        )
        jobs = [row[0] for row in rows]
    else:
        sys.exit("give --jobs or --since")

    found = reports_for(jobs)
    if not found:
        sys.exit("no reports found for those jobs")

    # Evenly spaced picks: one weak, one middling, one strong rather than the extremes, so a
    # single outlier does not decide the sample.
    picks = []
    if len(found) <= args.limit:
        picks = found
    else:
        for i in range(args.limit):
            idx = i * (len(found) - 1) // (args.limit - 1) if args.limit > 1 else len(found) // 2
            if found[idx] not in picks:
                picks.append(found[idx])

    parts = [
        "# Reports to read\n",
        "These are reports the system wrote, in full. Read them as a reader, not as a scorer: "
        "the question is whether you would use one.\n",
        f"Reports: **{len(picks)}** of {len(found)} in this run.\n",
    ]
    for i, (job_id, question, markdown, state) in enumerate(picks, 1):
        parts.append("\n---\n")
        parts.append(f"\n## {i}. {question.strip()}\n")
        parts.append(f"\n*Job {job_id}, state {state}.*\n")
        parts.append("\n````markdown\n" + markdown.rstrip() + "\n````\n")

    body = "".join(parts)
    os.makedirs(os.path.dirname(os.path.abspath(args.out)), exist_ok=True)
    with open(args.out, "w") as fh:
        fh.write(body)
    print(f"reports: {args.out} ({len(picks)} of {len(found)})")


if __name__ == "__main__":
    main()
