# T65 — Automatic beta research telemetry

**Status**: Pending
**Feature**: F09
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T56
**Next**: T66
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no
## Description

Path: with beta testing enabled and telemetry switched on, every research job a beta
tester runs automatically writes one append-only telemetry record of what the job did
and produced — no operator action and no extra model call. When telemetry is off,
nothing extra is written. The record is shaped for an LLM to read and analyse, and
joins to the tester's submitted survey and citation ratings (T57–T59) by
conversation and job id.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-21 | created | — | Pending | stub from the confirmed F09 intent grilling | |

## Requirements

- [ ] A migration adds the automatic telemetry tables, named in the same `beta_`
      family as the feedback tables so the whole beta schema reads as one group:
      `beta_telemetry_runs` (one row per research job: user id, conversation id,
      job id, experiment id and variant when assigned, schema version, created_at,
      JSONB payload) plus normalized child rows where aggregation needs a column
      (`beta_telemetry_calls` for per-stage usage/timing/policy, and
      `beta_telemetry_citations` for the citation/evidence list).
- [ ] `beta.telemetry` is a file-only config key in the `beta:` section alongside
      `beta.feedback` (T56): default `false`, no environment-variable channel.
- [ ] When `beta.telemetry` is on, the research worker writes one telemetry record
      automatically at research job completion; the write is best-effort and never
      fails or blocks the job. Flag-off jobs write nothing.
- [ ] The JSONB payload holds everything an improvement agent needs to judge the
      run without the database: question and method, plan, report markdown and
      structured sections, citations and evidence, job events/trace, prompt versions,
      per-stage token usage with the reasoning-token split, wall timing per stage,
      per-call policy (thinking/temperature) and the experiment variant, reviewer
      findings, and rewrite/review round counts.
- [ ] Telemetry rows are admin/operator-only (same guard as the T60 export), have no
      public route, are tied to the tester's user id, and can be purged by user or
      conversation; this is documented as a route/data decision, not a UI feature.
- [ ] A `tributary-cli` telemetry export writes one self-contained JSONL bundle per
      line under the gitignored `backend/evals/out/beta-telemetry/`, and can backfill
      telemetry from stored rows for jobs that ran before the flag was on.
- [ ] No model call is made by capture, backfill or export.
- [ ] Tests cover flag on/off, the automatic write at job completion, payload shape
      and version, purge by user/conversation, admin-only read and JSONL export;
      `make verify` green.

## Verification

- `make verify` green; integration tests cover the migration round trip, the
  automatic write on job completion, flag-off no-write and purge.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `database.mdc`: goose SQL migrations, `make sqlc` regenerates the store; no
  destructive migration. Keep table names `beta_*` and grouped near the T57 tables.
- Follow `security.mdc` and `private-material.mdc`: corpus text stays under the
  gitignored output paths; admin-only routes registered in the OpenAPI spec.
- `beta.telemetry` is a file-only key like `beta.feedback`; no env channel.
