# T97 — F12 proof

**Status**: Done
**Feature**: F12
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T96
**Next**: —
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: the F12 pipeline enhancements are proved together on a local
literature-review run (or replay with fakes where model calls would be paid):
expanded passages reach harvest and writer, gap rounds fire on review gaps,
sufficiency extends thin harvests, a seeded vocabulary produces a split-sense
plan, relations appear with dispositions, the reviewer returns missed tensions,
the post-harvest checkpoint gates writing, and the evidence block is no longer
clipped at 2,000 characters. The proof also covers the later-run defects folded
into this feature: a reported-speech side is not stored as a contradiction, a
later narrower harvest quote does not erase an earlier span, the citation
highlight covers the passage the writer read, literature-review reports do not
repeat one marker on consecutive sentences, a false contradiction is refused,
and coverage shows kept quotes and harvest notes. End state `make verify-all`
green.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-25 | created | — | Pending | stub from the confirmed F12 intent | |
| 2026-12-27 | amended | Pending | Pending | proof includes later-run contradiction, quote, highlight, marker and coverage findings | |
| 2026-12-31 | planned | Pending | Planned | execution plan recorded | |
| 2026-12-31 | started | Planned | InProgress | execution began | |
| 2026-12-31 | completed | InProgress | Done | F12 proof tests, docs, migration down check and verify-all green | |

## Requirements

- [x] End-to-end or replay proof covering each F12 task with fake models and a
      fake retriever: parent text appears in read and writer prompts; a review gap
      triggers a targeted harvest round under the default config; a thin
      sub-question gets one bounded extra turn; a synthetic vocabulary seeds
      concepts/senses/relations; relations carry confirmed/refuted/not_reached
      dispositions; reviewer tensions route to rewrite or harvest; the
      post-harvest checkpoint, turned on for the proof, blocks writing until
      approved; a >2,000-char passage renders unclipped. The same proof shows a
      reported-speech contradiction side dropped, two harvest quotes from one
      chunk kept, the citation quote equal to the writer passage, no repeated
      literature-review marker on consecutive sentences, a both-can-be-true pair
      refused, and coverage carrying kept quotes and harvest notes. Follow-up
      jobs still skip the post-harvest gate.
- [x] Config defaults and docs updated (`research.gap_round_cap`, checkpoint key,
      vocabulary key if any) in `docs/src/content/docs/reference/configuration.md`
      and the research concepts page; `tributary.template.yaml` reflects new keys.
- [x] OpenAPI updated for additive fields/endpoints; `TestRoutesMatchSpec` green.
- [x] Run the version-guarded migration path (`make db-migrate` or equivalent)
      and `make sqlc-check`; migration down path verified on a scratch DB.
- [x] Confirm fixture-term/private-term scans pass and no domain vocabulary exists
      in tracked files.
- [x] `make verify-all` green.

## Verification

- `make verify-all` green; manual proof recorded.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `harness.mdc`, `security.mdc` and `database.mdc`; close-out applies
  `planning/checklists/definition-of-done.md`.
- F12 is independent of F09/F10/F11; its proof does not require a public VPS.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-31
**Codebase snapshot:** `811aaa2a` on branch `v0b-F12-T97-f12-proof`
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F12 (stage-local id)
**Task:** T97
**Behavior change:** no
**Irreversible:** no

### Context for executor
- Goal: prove every F12 task together with fake models, a fake retriever and
  synthetic non-domain fixtures (no paid calls), and bring the config/docs/OpenAPI
  and migration checks for F12 to green so `make verify-all` passes. The proof is a
  consolidated unit/replay test `backend/research/f12_proof_test.go` that walks
  the pipeline on one synthetic job with fakes and asserts each F12 property:
  1. Parent-section expansion: the expanded parent text reaches the harvest read
     prompt and the writer prompt (and the reviewer prompt), and the stored
     citation quote equals the expanded passage the writer read.
  2. Sufficiency-driven harvest: a thin sub-question records sufficiency and
     gets one bounded extra turn; a review gap triggers a targeted harvest round
     when the gap cap is raised (default `0` stays as measured in T91).
  3. Vocabulary: a synthetic vocabulary entry seeds concepts/senses/relations in
     the planner prompt only when `research.vocabulary` is on; disabled changes
     nothing.
  4. Relations: the report carries confirmed/refuted/not_reached dispositions
     with evidence ids; unreached relation lands in open questions.
  5. Tension pass: reviewer tensions route to rewrite (fixable) or harvest
     (needs new evidence); a reported-speech side is dropped at assembly and
     named unsupported on review; a same-work intra-passage tension stays prose
     or a tension entry, never a stored contradiction.
  6. Post-harvest checkpoint: with `research.post_harvest_checkpoint` on, the
     job pauses in `awaiting_review` with checkpoint `post_harvest` before any
     write model call; approving writes; off writes immediately; follow-ups and
     simple retrieval skip the gate. Coverage payload carries kept quotes and
     harvest notes.
  7. Evidence clip removed: a >2,000-char expanded passage renders unclipped in
     the writer and reviewer prompts, and the stored citation quote is that
     unclipped passage.
  8. Contradiction/harvest-quote/marker invariants: a later narrower harvest
     quote does not erase an earlier span; literature-review reports do not
     repeat one marker on consecutive sentences; a pair that can both be true is
     refused as a contradiction.
- Key files:
  - `backend/research/f12_proof_test.go` (new): consolidated proof test(s) using
    existing helpers (`samplePlan`, `requestModel`, `reportMem`, `scriptModel`,
    `fakeRetriever`/harvest test doubles — inspect `harvest_test.go`,
    `sufficiency_test.go`, `checkpoint_test.go`, `vocabulary_test.go`,
    `tension_test.go`, `relations_coverage_test.go`, `evidence_budget_test.go`,
    `write_expand_test.go`, `harvest_quote_merge_test.go`,
    `contradiction_marker_test.go` for their helpers and reuse them).
  - `tributary.template.yaml`: add `post_harvest_checkpoint: false` under `research`.
  - `docs/src/content/docs/reference/configuration.md`: add
    `research.post_harvest_checkpoint` row (`false`) and sentence to the Research
    table/prose.
  - `docs/src/content/docs/concepts/research.md`: describe the configurable
    post-harvest checkpoint (off by default; reuses `awaiting_review` with a
    `post_harvest` phase; shows per-sub-question coverage with kept quotes and
    harvest notes; approve writes, stop/edit returns to the plan; follow-ups and
    simple retrieval skip it). Also confirm the relations, tension pass,
    vocabulary and unclipped evidence text already present in this page match
    the code (lines 129-143, 67).
  - `backend/openapi.yaml`: confirm additive fields (`checkpoint`, `coverage`,
    `relations`) match the API; `TestRoutesMatchSpec` stays green.
  - `backend/database/migrations/00050..00052`: confirm all have Up/Down and
    `make sqlc-check` is green; verify the down path on a scratch DB (below).
- Invariants: no paid API calls; no comment in a function body; no domain
  vocabulary in tracked files; fixture/private-term scans green; no deployment
  file in this repo.

### Steps
1. Add `post_harvest_checkpoint: false` to `tributary.template.yaml`, the config
   reference row/sentence in `docs/src/content/docs/reference/configuration.md`,
   and the post-harvest checkpoint paragraph in
   `docs/src/content/docs/concepts/research.md`. → verify:
   `grep -n post_harvest_checkpoint tributary.template.yaml docs/src/content/docs/reference/configuration.md`
   finds both, and `make lint-comments` / docs build stay green.
2. Confirm `backend/openapi.yaml` exposes `checkpoint`, `coverage` and
   `relations` additively (already present at lines ~78-88, 247-327); run
   `go -C backend test ./api -run TestRoutesMatchSpec` → verify: green.
3. Write `backend/research/f12_proof_test.go` covering proof points 1-8 above
   using fakes only. Start with the assertions, keep each scenario in its own
   `TestF12...` function and reuse existing test doubles. → verify:
   `go -C backend test ./research -run TestF12 -v` passes and each assertion
   exercises a real path (not a mock of itself).
4. Run `make sqlc-check` and verify migration down path on a scratch database
   built from `TEST_DATABASE_URL` (create a scratch DB, apply up, apply down for
   00052/00051/00050, drop scratch DB; do not point at production). → verify:
   `make sqlc-check` green and down migration drops the added tables/columns.
5. Run `make verify-all` (verify + integration + e2e). → verify: green; if the
   environment lacks the browser/DB for e2e, report the exact failure rather
   than skipping silently.
6. Record the F12 proof in the task close-out and note measured prompt-growth
   figures from T96/T90 tests (no paid calls). → verify: `make verify` green.

### Tests to add
- `TestF12Proof_pipelineProperties` (or several `TestF12...` cases) covering:
  expanded text in harvest/writer/reviewer prompts; stored citation quote equals
  writer passage; sufficiency bounded extra turn; gap round when cap raised;
  synthetic vocabulary seeds the plan only when enabled; relation dispositions
  and unreached open question; reviewer tension routing; reported-speech
  contradiction side dropped; later narrower harvest quote does not overwrite
  an earlier span; no repeated literature-review marker on consecutive
  sentences; both-can-be-true pair refused; post-harvest checkpoint on pauses
  and approves to writing, off writes immediately, follow-up skips the gate;
  >2,000-char passage renders unclipped and citation quote equals it; coverage
  payload carries kept quotes and harvest notes.

### Commit subjects
1. `V0B F12 T97 S1 Record the T97 execution plan.`
2. `V0B F12 T97 S2 Document the post-harvest checkpoint and sync config and template.`
3. `V0B F12 T97 S3 Prove the F12 pipeline properties with fakes.`
4. `V0B F12 T97 S4 Record close-out for the F12 proof.`

### Verify commands
- `make verify`
- `make verify-all`
- `make sqlc-check`
- `go -C backend test ./research -run TestF12 -v`
- `go -C backend test ./api -run TestRoutesMatchSpec`

### Risks / pitfalls
- `make verify-all` includes the browser e2e suite; if it is unavailable in the
  session environment, record the blocker rather than marking the task Done on a
  partial run, and escalate if it is a hard blocker.
- Scratch migration down check must use a throwaway database, never a production
  database (see `local-workspace-split.mdc`).
- Keep all fixtures synthetic and non-domain; run the fixture-term and
  private-term scans.

### Pause points
- none

### Out of scope
- T121-T124 clarification budget, quality measurement, disagreement shape and
  clarification proof (third pull request).

## Close-out notes

- Added `backend/research/f12_proof_test.go` with `TestF12Proof_*` cases using
  fake models, a fake retriever and synthetic fixtures only: parent expansion in
  harvest read, writer and reviewer prompts; stored citation quote equals the
  unclipped passage; synthetic vocabulary seeding and sense split; earlier
  wider harvest quote kept after a narrower later quote; post-harvest checkpoint
  pause and coverage (kept quotes, harvest notes) with follow-up and
  simple-retrieval exclusions; relation `not_reached` disposition and open
  question; tension needing evidence routed to harvest; reported-speech
  contradiction side dropped; repeated literature-review marker deduped;
  sufficiency reporting and gap round.
- Config/docs/template synced for `research.post_harvest_checkpoint`: added to
  `tributary.template.yaml`, the Research table and prose in
  `docs/src/content/docs/reference/configuration.md`, and the concepts page
  `docs/src/content/docs/concepts/research.md`.
- `backend/openapi.yaml` already carries additive `checkpoint`, `coverage` and
  `relations`; `TestRoutesMatchSpec` green.
- `make sqlc-check` green (regenerated output and ERD match). Migration down path
  verified on a throwaway database: applied all 52 migrations, rolled back
  00050-00052 (`DownTo(49)`), and confirmed `vocabulary_terms`,
  `research_jobs.checkpoint` and `research_reports.relation_dispositions` were
  removed, then dropped the scratch DB.
- Fixed `backend/database/store/research_turns_integration_test.go` which
  referenced an undefined `integrationStore(t, ctx)`; it now uses the shared
  `testStore` with `allowUsage` like the rest of the package.
- `make verify-all` green: `verify`, `test-integration` (with
  `TEST_DATABASE_URL` pointing at the loopback `test_evals` database) and the 38
  browser e2e tests all passed. Fixture-term and private-term scans clean.
- Prompt growth measured without paid calls in T96/T90 tests; output budgets
  unchanged.
