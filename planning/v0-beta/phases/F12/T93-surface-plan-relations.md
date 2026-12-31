# T93 — Surface plan relations explicitly as testable claims in the report

**Status**: Done
**Feature**: F12
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T98
**Next**: T94
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: every relation in an approved plan appears in the report as a claim the
evidence confirms, refutes, or cannot reach, with the relation's predicate and
evidence ids visible, rather than being alluded to only in prose. The writer
prompt already says "Every relation is a claim this report has to make or refute",
but a review of a real report found only 2 of 6 predicates surfaced explicitly
and `skeletonGaps` only detects a missing term, not an untested relation. A later
literature-review run left four plan relations untested after rewrite notes named
them, and a follow-up planned a relation whose `why` was an inference from a
reported view rather than a predicate a passage stated.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-25 | created | — | Pending | stub from the confirmed F12 intent | |
| 2026-12-27 | amended | Pending | Pending | later run: untested relations survived rewrite; a why-clause inferred from reported speech must be not_reached unless a passage states the predicate | |
| 2026-12-31 | planned | Pending | Planned | execution plan recorded | |
| 2026-12-31 | completed | Planned | Done | relation dispositions surfaced, persisted and traced | |

## Requirements

- [x] Writer prompt and plan skeleton block require each relation to receive a
      disposition: `confirmed`, `refuted` or `not_reached` (or equivalent),
      stated with the relation's predicate, its `why`, and evidence ids; a
      `not_reached` relation goes to `open_questions` with what would settle it.
- [x] Report/draft schema carries the per-relation result (relation, status,
      evidence ids, short note) in an additive optional field; report assembly,
      storage (jsonb/migration if needed), API payload and export render the
      dispositions when present. Reports without the field keep working.
- [x] `skeletonGaps` detects an unanswered relation (missing disposition), not
      only missing terms, so the review loop can send it back; no false gap when
      evidence genuinely cannot reach a relation recorded as `not_reached`.
- [x] A relation whose `why` restates a reported view, or whose predicate no
      cited passage states, is dispositioned `not_reached` and lands in
      `open_questions` with what would settle it. The writer may not mark it
      `confirmed` from a commentary that only reports another author's view.
- [x] Prompt tests and unit tests: relations block includes relation + why +
      required disposition; assembly keeps dispositions; `skeletonGaps` flags an
      unaddressed relation; `not_reached` lands in open questions; existing
      skeleton tests updated. A fixture relation whose why is reported speech
      and whose passages do not state the predicate is stored as `not_reached`.
- [x] Debug bundle / trace payload records the dispositions so a future evaluation
      can check relation coverage.

## Verification

- `make verify` green; fake model tests and report package tests.
- A fake writer output with a dispositioned relation yields a stored report with
  that relation's status and evidence ids; an omitted relation produces a
  `skeletonGaps` entry.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `harness.mdc` and `security.mdc`. Current hooks: `skeletonBlock` and
  `skeletonGaps` in `backend/research/write.go` / `coverage.go`, prompt
  `backend/prompts/research_write.prompt`, report types in `backend/report/`.
- Keep additive compatibility with existing stored reports and exports.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-31
**Codebase snapshot:** `8800afeb` on branch `v0b-F12-T93-surface-plan-relations`
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F12 (stage-local id)
**Task:** T93
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- Goal: every relation in the approved plan appears in the report as a testable claim
  with a disposition (`confirmed`, `refuted`, `not_reached`), the relation predicate,
  its `why`, and evidence ids; a `not_reached` relation lands in `open_questions`.
- Key files:
  - `backend/report/report.go` — add `RelationDisposition`, `Report.RelationDispositions`,
    `Report.RelationsOmitted`, Markdown/HTML/EPUB rendering, `NumberDisposition`.
  - `backend/report/synthesis.go` — carry `Turn.RelationDispositions` through `Combine`.
  - `backend/research/write.go` — parse `relations` in `writeDraft`/`looseDraft`, carry
    dispositions through `assemble`, append `not_reached` to `open_questions`, track
    `RelationsOmitted` (when the writer used the legacy `relation_status` map without
    evidence ids).
  - `backend/research/relations_coverage.go` (new) — relation disposition validation,
    evidence grounding, open-question fallback.
  - `backend/research/coverage.go` — replace prose-mention check with disposition check.
  - `backend/research/write.go:skeletonBlock` — list relations with predicate + why and
    require a disposition per relation.
  - `backend/prompts/research_write.prompt` — add `relations` to the JSON schema, require
    dispositions, reported-speech rule, and `not_reached` → `open_questions`. Bump
    `metadata.version` `v27` → `v28`.
  - `backend/research/service.go` — trace payloads (`write` assemble, `review_verdict`)
    include `relation_dispositions` and `relations_omitted`; `ReportView` and API
    `GET /v1/research/{id}/report` include `relations` when present.
  - `backend/api/research.go` — render `relations` when present.
  - `backend/database/migrations/00051_research_report_relations.sql`, `queries/research_reports.sql`,
    `make sqlc`, `store/research_reports.go` — persist/read `relation_dispositions` JSONB.
  - `backend/openapi.yaml` — add optional `relations` to the report response schema.
- Invariants: no comment inside a function body; additive schema only (existing reports
  without the field keep working); no paid API in tests (use `scriptModel`); migrations
  additive with `IF NOT EXISTS`/default `'[]'`.

### Steps
1. Write failing unit tests in `backend/report/` and `backend/research/` for the new
   behavior: disposition parsing/status normalization, grounding to stored evidence,
   `not_reached` → `open_questions`, `skeletonGaps` on a missing disposition, reported
   speech default, trace/API payload — → verify: the new tests fail for the intended
   reason.
2. Add `RelationDisposition` to `backend/report/report.go` and render it in Markdown,
   HTML, EPUB; carry it through `Combine`. → verify: report package tests pass.
3. Extend `writeDraft`/`looseDraft`, `assemble`, `skeletonBlock`, `coverage.go` and the
   writer prompt; add `relations_coverage.go`. → verify: research unit tests pass.
4. Add migration `00051_research_report_relations.sql`, update queries, run `make sqlc`,
   update `store/research_reports.go` and store integration round-trip test. → verify:
   `go build ./...` and `make sqlc` produces no diff; store unit test covers JSON mapping.
5. Update `backend/api/research.go` report payload, `service.go` trace payloads,
   `backend/openapi.yaml`, and `ReportView` builder. → verify: api tests pass.
6. Run `make verify` and fix failures. → verify: `make verify` green.

### Tests to add
- `backend/report/`: report with dispositions renders the relation status, predicate and
  evidence numbers; report without dispositions renders unchanged; `Combine` keeps
  dispositions.
- `backend/research/`: fake writer output with dispositioned relations yields a stored
  report with status and evidence ids (chunk ids grounded to stored evidence); omitted
  relation produces a `skeletonGaps` entry; a `not_reached` relation lands in
  `open_questions`; a fixture relation whose `why` is reported speech and passages do not
  state the predicate is stored as `not_reached`; legacy `relations` in prose only no
  longer satisfies `skeletonGaps`.
- `backend/api/`: `GET /v1/research/{id}/report` includes `relations` when present.
- `backend/database/store/`: integration round-trip of dispositions (//go:build integration).

### Commit subjects
1. `V0B F12 T93 S1 Record the T93 execution plan.`
2. `V0B F12 T93 S2 Carry relation dispositions in the report model and renderings.`
3. `V0B F12 T93 S3 Require a disposition per relation in the writer and gap check.`
4. `V0B F12 T93 S4 Persist relation dispositions on stored research reports.`
5. `V0B F12 T93 S5 Expose relation dispositions in the report payload and trace.`

### Verify commands
- `make verify`
- `make test-integration` (store migration round trip)

### Risks / pitfalls
- `skeletonGaps` previously accepted a report mentioning both terms; that behavior is now
  replaced by the disposition requirement, so existing skeleton tests must be updated to
  supply dispositions.
- A writer that returns relations with no matching plan relation, or an invalid status,
  must be dropped rather than failing the report.
- Evidence ids in dispositions are chunk ids; convert to footnote numbers through the
  report citer and drop ids not in the job's evidence.
- Reported-speech heuristic must not flag a direct predicate claim; use the existing
  `clarify.ReportedContradictionClaim` plus the reported-view phrase matcher.

### Pause points
- none

### Out of scope
- Reviewer tension pass (T94), post-harvest checkpoint (T95), evidence clip (T96).
- Frontend rendering of relation dispositions beyond the API payload.

## Verification

- `make verify` green on 2026-12-31 (lint, tests, build, private/fixture scans).
- New unit tests: `backend/report/relations_test.go`,
  `backend/research/relations_coverage_test.go`, `backend/api/research_test.go`;
  existing skeleton tests updated in `coverage_test.go` and `claims_f12_test.go`.
- Store round-trip test `TestSaveReportRoundTripsRelationDispositions` added
  (`//go:build integration`), to run under `make test-integration`.

## Learnings

A relation's disposition has to be grounded in the job's evidence at assembly
time: the writer's chunk ids are mapped to footnote numbers and ids outside the
job's evidence are dropped, so an ungrounded "confirmed" cannot survive. The
reported-speech rule is mechanical and runs in code, not the prompt: a
`why` restating another author's view stays `not_reached` unless a cited
passage carries the predicate word itself. `skeletonGaps` keyed on concept terms
or ids so the writer's answer and the plan agree, and a `not_reached` relation
is never a gap — it only becomes an open question.

## Manual test

1. Create a research job with the `literature-review` method whose plan has at
   least one relation, and let it finish.
2. `GET /v1/research/{id}/report` and check the `relations` array carries one
   entry per plan relation with `from`, `to`, `predicate`, `status`
   (`confirmed`/`refuted`/`not_reached`), `evidence` footnote numbers and `note`.
3. Check a `not_reached` entry also appears in `open_questions` with what would
   settle it.
4. Export the report as Markdown/HTML/EPUB and confirm a `Plan relations` section
   lists each disposition when present; an older report without the field still
   renders unchanged.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | `V0B F12 T93 S1 Record the T93 execution plan.` | 94d783cd |
| S2 | `V0B F12 T93 S2 Carry relation dispositions in the report model and renderings.` | 1aab781f |
| S3 | `V0B F12 T93 S3 Require a disposition per relation in the writer and gap check.` | 92e8dc9a |
| S4 | `V0B F12 T93 S4 Persist relation dispositions on stored research reports.` | 7cc0968f |
| S5 | `V0B F12 T93 S5 Expose relation dispositions in the report payload and trace.` | e9866183 |
| S6 | `V0B F12 T93 S6 Record close-out for the plan relation dispositions.` | — |

