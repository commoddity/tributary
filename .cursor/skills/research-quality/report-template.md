# Research-quality review report

> Tracked template. Copy this file to
> `backend/evals/out/research-quality/<run-id>/review.md` and replace every
> `{{placeholder}}`. Never commit a filled copy: it carries live corpus findings.

## Session

- **Run id**: {{run_id}}
- **Date**: {{date}}
- **Operator**: {{operator}}
- **Harness**: {{harness_version}}
- **Methods**: {{methods}}
- **Question source**: {{question_source}}

## Cost cap

- **Confirmed cap (USD)**: {{cost_cap_usd}}
- **Spent (USD)**: {{spent_usd}}
- **Per-job cap (research.job_budget_usd)**: {{job_budget_usd}}
- **Skipped at cap**: {{skipped_questions}}

## Questions

| Question | Pool id | Method | Harness |
| --- | --- | --- | --- |
| {{question}} | {{pool_id}} | {{method}} | {{harness_version}} |

## Beta-feedback intake

Fill only when exported bundles under `backend/evals/out/beta-feedback/` were read.
Cluster repeated patterns separately from one-off opinions; label every point
`confirmed`, `debatable` or `unsupported` after checking it against the cited
passage and evidence.

| Bundle id | Source method | Tester point | Checked against passage | Label | Cluster / one-off |
| --- | --- | --- | --- | --- | --- |
| {{bundle_id}} | {{source_method}} | {{tester_point}} | {{passage_check}} | {{label}} | {{cluster_kind}} |

## Timing breakdown

Profile the slowest parts of each research turn from the debug bundle trace
timestamps and rollups. Run the timing script for every slow bundle:

```bash
python3 .cursor/skills/research-quality/scripts/timing_report.py <bundle.json>
```

Record the overall wall time, critical-path duration, idle gaps, per-stage
totals and the slowest spans with the stage/kind that owned them.

| Job | Method | Wall (ms) | Critical path (ms) | Idle (ms) | Slowest stage / kind | Evidence |
| --- | --- | --- | --- | --- | --- | --- |
| {{job_id}} | {{method}} | {{wall_ms}} | {{critical_path_ms}} | {{idle_ms}} | {{slowest_span}} | {{timing_evidence}} |

## Performance evidence

Every pass fills this section:
- **Postgres / ParadeDB**: always. Record the bottleneck (or state `none — no
  bottleneck found`), the evidence, and the before/after measurement.
- **Go API (pprof)**: only when the pass ran in **API mode** (`--api-url`). Record
  the profile summary and any allocation, goroutine or lock finding (or `none —
  no bottleneck found`).

Concrete host values stay on the operator's machine; this report lives under the
gitignored output path. When API-mode eval drove the load, quote the run's
`timing.json` per-job wall-clock and state transitions alongside the profile
evidence.

| Surface | Bottleneck | Evidence (profile / `EXPLAIN ANALYZE` / stats) | Before | After | Status |
| --- | --- | --- | --- | --- | --- |
| {{surface}} | {{bottleneck}} | {{evidence}} | {{before}} | {{after}} | {{performance_status}} |

## Findings

### Finding {{finding_id}}

- **Question / pool id / method**: {{question}} / {{pool_id}} / {{method}}
- **Class**: {{finding_class}}
- **Evidence**: {{finding_evidence}}
- **Approval status**: {{approval_status}}

Finding classes:

- `failing_check` — a judged rubric dimension failed.
- `unsupported_claim` — a claim has no passage that states it.
- `uncited_claim` — a factual sentence carries no citation marker.
- `inconsistency` — sections or methods contradict each other.
- `shape_coverage_error` — missing/empty sections, synthesis, works, or a partial report.
- `unanswered_subquestion_or_work` — a sub-question or work went unanswered.
- `citation_support_failure` — a cited passage does not support its sentence.
- `slow_stage` — a stage, kind, idle gap, or repeated turn is disproportionately
  slow relative to the wall-clock time it consumes.

## Before/after comparison

Fill when a question was re-run after a harness change. Record the prior run and
the current run side by side, matching on exact question text, pool id and
method.

| Question | Pool id | Method | Run | Harness | Failing checks | Unsupported | Unanswered | Status |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| {{question}} | {{pool_id}} | {{method}} | {{run_id}} | {{harness_version}} | {{failing_checks}} | {{unsupported}} | {{unanswered}} | {{approval_status}} |

Then record:

- **Regressions**: for each re-run question, any dimension that passed in the previous run and fails now, with class `regression`.
- **Confirmed fixed**: each prior finding whose check now passes, or `unconfirmed` if no scored answer existed.

## Approval gate

Human approval is the only gate between a finding and a fix. Every finding
starts as `pending`. A finding becomes `approved` or `rejected` only by an
explicit human decision; nothing is fixed automatically. Approved findings move
to a separate fix slice with tests, and the same question is re-run afterwards
to fill the **Before/after comparison** section.

| Finding | Class | Status | Approved fix |
| --- | --- | --- | --- |
| {{finding_id}} | {{finding_class}} | {{approval_status}} | {{approved_fix}} |

Status values: `pending`, `approved`, `rejected`.
