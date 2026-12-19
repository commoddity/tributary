# T24 — Isolate the sense-accuracy construct

**Status**: Done
**Feature**: F05
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T23
**Next**: T25
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no
## Description

Path: a sense-accuracy score measures only whether contested terms keep the sense the
cited work gives them, not some other construct. The check and its rubric isolate the
sense construct so the dimension does not double-count another dimension.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F05 intent | |
| 2026-12-19 | planned | Pending | Planned | plan recorded | |
| 2026-12-19 | started | Planned | InProgress | execution started | |
| 2026-12-19 | completed | InProgress | Done | all acceptance criteria met; verify green | |

## Requirements

- [x] Sense accuracy isolates its construct in the rubric and judge checks.
- [x] Unit tests show a sense-task response is scored on sense only, not on unrelated
  dimensions.
- [x] No paid call in any test; `make verify` green.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F05 T24 S1 Record the execution plan for sense-accuracy construct isolation. | dc914899 |
| S2 | V0B F05 T24 S2 Scope the sense reading call to sense targets only. | 841bb198 |
| S3 | V0B F05 T24 S3 Narrow the silent-merge fault and bump the reading prompt. | 782ae160 |
| S4 | V0B F05 T24 S4 Document the sense-accuracy construct boundary and close out. | — |

## Verification

- `make verify` green on 2026-12-19: golangci-lint 0 issues, lint checks clean, `go test ./...` ok, web tests/build ok, Go build ok.
- Definition of done: `planning/checklists/definition-of-done.md` applied.
- Security: not applicable — no untrusted input, auth, or secrets changed.
- Observability: Nothing to observe — an eval rubric prompt and check wording only.
- No paid API was called by tests, lint, or any command in this close-out.
- Docs: `docs/src/content/docs/evaluation.md` notes the v4 reading prompt and that the recorded floor is still the v3 measurement.

## Notes

- Absorbed from `FUTURE.md` (old F08: sense accuracy construct isolation).
- Prior measurement (`planning/completed/mvp/phases/T56-evaluation-proof.md`): on label
  `split`, sense accuracy off-target was 0.25 against the 0.20 ceiling; `SA-F3` was
  already dropped as a duplicate of attribution. Remaining leaks: (1) the sense reading
  call is handed every target heading (`TargetsBlock(q)`), so a missing tension or
  mechanism reads as a sense failure; (2) `SA-F2` "Silent merge" trips on reports whose
  argument was flattened by another dimension's control; (3) the prompt has no hard
  rule that only the named sense faults count.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-19
**Codebase snapshot:** F05 T23 complete at `8ff7c982`; reading rubric lives in
`backend/evals/reading.go`, `backend/evals/readingcall.go`, `backend/prompts/eval_reading.prompt` (v3);
`TargetsBlock` renders all three target headings; `ReadingChecksFor` returns `SA-F1`/`SA-F2`
always and `SA-R1-n` when `q.Targets.Senses` is set.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F05 (stage-local id)
**Task:** T24
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- Goal: make the sense-accuracy judge call measure one construct — whether technical or
  contested terms keep the sense the cited work gives them, with different senses kept
  apart — and nothing else. Today the sense call is given the whole `TargetsBlock(q)`
  (senses, tensions, mechanisms), and the prompt's general "what this question requires"
  section invites the judge to fail sense accuracy for a missing tension or mechanism.
  `SA-F2` ("Silent merge … one term carries two senses … within one argument") also
  fires when another dimension's control flattens argument structure, re-coupling sense
  accuracy to dialectical structure.
- Key files:
  - `backend/evals/reading.go`: `readingCatalogue` (`SA-F1`, `SA-F2`), `ReadingChecksFor`
    (adds `SA-R1-n` from `q.Targets.Senses`), `TargetsBlock(q)`.
  - `backend/evals/readingcall.go`: `JudgeReading` builds the prompt body; replace
    `TargetsBlock(q)` for `DimSenseAccuracy` with a sense-only block.
  - `backend/prompts/eval_reading.prompt`: bump version `v3` → `v4`; add the isolation
    rule to the prompt's instructions.
  - `backend/prompts/prompts_test.go`: bump `eval_reading.prompt` expected version to `v4`.
  - `backend/evals/reading_test.go`, `backend/evals/targets_test.go`,
    `backend/evals/reading_judge_test.go`: tests.
- Invariants: every check's `present: true` still requires a verifiable quote; check ids
  and counts remain stable; `TargetsBlock` keeps rendering all three headings for the main
  judge and control generator (only the sense reading call gets the narrowed block); no
  paid API calls in tests (fake chat chain only); `floor.yaml` prompt version is historical
  (never hand-edit the floor).

### Binding choices
- **Sense-scoped targets block.** Add `SenseTargetsBlock(q Question) string` in
  `backend/evals/reading.go` that renders only the `### Senses that must stay apart` list
  when `q.Targets.Senses` is non-empty, and otherwise says the question names no sense
  distinction and the judge should score the sense faults only. `JudgeReading` uses it
  for `DimSenseAccuracy`; all other dimensions and `run.go`/`controlgen.go` continue to
  call `TargetsBlock(q)`.
- **Narrow `SA-F2` to the term-sense question.** Reword `SA-F2` so it requires a single
  term used in two incompatible senses *in the same claim/argument without the report
  saying so*, and explicitly does **not** fire when the report merely stacks sources or
  omits a relation between claims — those are dialectical structure faults. The phrase
  "broken argument reads as broken term" is the exact leak to remove.
- **Prompt isolation rule.** Add to `eval_reading.prompt` (v4) under the dimension-scope
  paragraph: when scoring Sense accuracy, ignore missing tensions, mechanisms, relations
  and other dimensions' requirements; a defect that belongs to another dimension is not a
  sense-accuracy fault. Bump prompt version to `v4`.
- **No code-level coupling to other dimensions' verdicts.** Sense accuracy is judged in
  its own call and its level is computed only from `SA-*` checks; no cross-dimension
  union of failures is introduced.

### Steps
1. In `backend/evals/reading_test.go` (or `targets_test.go`) add a failing test:
   `TestSenseTargetsBlock_excludesTensionsAndMechanisms` — `SenseTargetsBlock(targetsQuestion())`
   contains `nation: a political machine; a colonial people; a spiritual discipline`, and
   does not contain `Tensions`, `Mechanisms`, or the tension/mechanism strings; and
   `SenseTargetsBlock(evals.Question{})` says the question names no sense distinction.
   Also `TestJudgeReading_senseCallSeesOnlySenseTargets` using `newHarness` or a fake
   chain that captures the prompt body for a `DimSenseAccuracy` call: the request text
   contains the sense list but not the tension/mechanism headings. → verify: both fail
   before implementation for the right reason (missing symbol / leaked headings).
2. Add `SenseTargetsBlock(q Question) string` to `backend/evals/reading.go` and in
   `backend/evals/readingcall.go` select it for `DimSenseAccuracy` while leaving
   `TargetsBlock(q)` for the other reading dimensions. → verify: the two new tests pass;
   existing `TestTargetsBlock_rendersTheRequiredHeadings` still passes.
3. Add a failing test pinning `SA-F2` semantics and isolation in
   `backend/evals/reading_test.go`: assert the `SA-F2` text does not mention stacking/
   relations/flattening and says a term used in two senses within one argument; assert
   `ReadingChecksFor(targetsQuestion(), DimSenseAccuracy)` still returns `SA-F1`, `SA-F2`,
   `SA-R1-1` (order stable) and contains no `DS-*`/`AD-*` checks. → verify: fails before
   the catalogue edit (text assertion), passes after.
4. Update `SA-F2` text in `backend/evals/reading.go`, bump
   `backend/prompts/eval_reading.prompt` to `v4` with the isolation rule, and bump
   `backend/prompts/prompts_test.go` expected `eval_reading.prompt: v4`. → verify:
   `go test ./evals/... ./prompts/...` passes.
5. Document the construct boundary in `docs/src/content/docs/evaluation.md` if it states
   the sense rubric; otherwise add a one-line note only if a page names the old
   behaviour. → verify: `make verify`.

### Tests to add
- `TestSenseTargetsBlock_excludesTensionsAndMechanisms` (`evals`).
- `TestJudgeReading_senseCallSeesOnlySenseTargets` (`evals`): fake chain captures prompt,
  asserts no tension/mechanism headings in the sense call.
- `TestSenseAccuracyChecks_isolateSenseConstruct` (`evals`): check ids/order and that
  `SA-F2` text names the same-term two-senses fault, not argument stacking.

### Commit subjects
1. `V0B F05 T24 S1 Record the execution plan for sense-accuracy construct isolation.`
2. `V0B F05 T24 S2 Scope the sense reading call to sense targets only.`
3. `V0B F05 T24 S3 Narrow the silent-merge fault and bump the reading prompt.`
4. `V0B F05 T24 S4 Record close-out for sense-accuracy construct isolation.`

### Verify commands
- `make verify`

### Risks / pitfalls
- Do not change `TargetsBlock` itself: the main judge and the control generator rely on
  its three headings; use a separate `SenseTargetsBlock`.
- Keep check ids stable (`SA-F1`, `SA-F2`, `SA-R1-n`) so stored results and
  confirmations remain comparable.
- Prompt version bump must match `prompts_test.go` and is recorded in future labels;
  never edit `floor.yaml` by hand.
- Tests must use the fake chain; no paid API.

### Pause points
- none

### Out of scope
- Re-running the paid control set or re-recording the floor (operator's manual cost-capped
  pass later).
- Changing the `colloquial_sense` / `merge_senses` generators or confirmation files.

## Learnings

- The sense-accuracy construct leaked because the sense reading call received the whole
  question targets block and the prompt did not state that another dimension's defect is
  not a fault for this one. `SenseTargetsBlock` and the v4 prompt rule isolate it; a
  future reading dimension should get its own dimension-scoped targets block from the
  start.
- A pre-existing comment-debt cleanup in `reading_judge_test.go` lowered the debt count
  in `scripts/lint-comments-debt.txt` from 10 to 5 as the test doc comments were removed.

## Manual test

1. `cd backend && go test ./evals/ -run 'TestSenseTargetsBlock|TestJudgeReading_senseCallSeesOnlySenseTargets|TestSenseAccuracyChecks_isolateSenseConstruct|TestReadingPrompt_isolatesSenseConstruct' -count=1` — passes with fakes, no paid call.
2. Run a dry `eval run --dry-run` against a set with sense targets and inspect the sense reading prompt; it contains `### Senses that must stay apart` and no tension/mechanism headings.
3. `make verify` — green.

- Mode A: no debugging triggers — skipping.
- Mode B: one recognition class encoded in `.cursor/rules/evals.mdc` (a reading dimension gets only its own targets).

## Files Modified

- `backend/evals/reading.go`
- `backend/evals/readingcall.go`
- `backend/evals/reading_test.go`
- `backend/evals/targets_test.go`
- `backend/evals/reading_judge_test.go`
- `backend/prompts/eval_reading.prompt`
- `backend/prompts/prompts_test.go`
- `scripts/lint-comments-debt.txt`
- `docs/src/content/docs/evaluation.md`
- `.cursor/rules/evals.mdc`
- `planning/v0-beta/phases/F05/T24-sense-accuracy-construct.md`
- `planning/v0-beta/phases/INDEX.md`
