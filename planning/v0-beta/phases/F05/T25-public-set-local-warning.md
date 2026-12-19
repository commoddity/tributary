# T25 — Produce public-set results locally with a gold-document warning

**Status**: Done
**Feature**: F05
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T24
**Next**: T26
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no
## Description

Path: the public eval set runs locally even when the gold documents are absent, with a
warning that names the missing gold rather than a silent zero or refusal.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F05 intent | |
| 2026-12-19 | planned | Pending | Planned | plan recorded | |
| 2026-12-19 | completed | Planned | Done | all acceptance criteria met; verify green | |

## Requirements

- [x] Public-set results can be produced locally when gold documents are absent, with a
      warning naming the missing gold documents.
- [x] The warning is distinct from a scoring zero and does not silently pass or fail a
      metric.
- [x] Unit tests cover the absent-gold path with fakes; no paid call in any test.
- [x] `make verify` green.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F05 T25 S1 Record the execution plan for the local public-set gold warning. | 99f857b7 |
| S2 | V0B F05 T25 S2 Warn about absent gold in eval runs and reports. | 7c8f7d31 |
| S3 | V0B F05 T25 S3 Record close-out for the local public-set gold warning. | — |

## Verification

- `make verify` green on 2026-12-19: golangci-lint 0 issues, lint checks clean, `go test ./...` ok, web build ok, Go build ok.
- Definition of done: `planning/checklists/definition-of-done.md` applied.
- Security: not applicable — no untrusted input, auth, or secrets changed.
- Observability: the warning is printed to stderr and recorded in `report.json`/`report.md`.
- No paid API was called by tests, lint, or any command in this close-out.
- Docs: `docs/src/content/docs/evaluation.md` Known limits updated.

## Notes

- Absorbed from `FUTURE.md` (old F08: local public-set execution and gold-document
  warning).
- Reality check 2026-12-19: `resolveGold` in `backend/cli/eval.go` currently returns an
  error on the first absent gold document, which makes `RetrievalRunner.Run` record that
  question in `Failure`/`NotScoredIDs` and skip it; a judged `eval run` does not resolve
  gold at all, so it scores a public-set question silently against whatever corpus the
  database holds. `retrievalOf` in the comparison path silently skips questions with no
  resolvable gold. `Report` has no warnings field. A public-set path must therefore warn
  and still run instead of refusing.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-19
**Codebase snapshot:** F05 T24 complete at `864df6ff`; `backend/evals/retrieval.go`
`RetrievalRunner.Run` resolves gold through `RetrievalOptions.Resolve`; `backend/cli/eval.go`
`resolveGold` fails on missing documents; `backend/evals/report.go` `Report` renders
`report.md`/`report.json`; `backend/cli/eval.go` `evalRun` and `evalCompare` write those
reports.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F05 (stage-local id)
**Task:** T25
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- Goal: a public-set run (`backend/evals/sample/questions.yaml`) can run locally when
  the sample gold documents are not in the database, and the run and its report clearly
  warn which gold documents are missing. The warning must be a distinct signal, not a
  scoring zero and not a refusal.
- Key files:
  - `backend/evals/retrieval.go` — `RetrievalReport` (add `MissingGold`/`Warnings`),
    `RetrievalRunner.Run` (collect missing gold keys instead of only failing the
    question).
  - `backend/cli/eval.go` — `resolveGold` (return a warning/error only if the resolver
    fails outright, not for an absent key), `evalScoreRetrieval` (print the warning and
    pass it to the report), `evalRun` and `evalCompare` (collect absent gold for judged
    runs using the same resolver and attach warnings to the report), `retrievalOf`
    (report missing gold rather than silently skipping).
  - `backend/evals/report.go` — `Report` `Warnings []string` JSON field and Markdown
    warning section near the top.
  - `backend/evals/retrieval_test.go`, `backend/evals/report_metrics_test.go` or a new
    `backend/evals/gold_warning_test.go` — fakes-only tests.
  - `backend/cli/eval_gold_test.go` (new) — pure resolver/warning tests with a fake
    gold lookup or store interface (do not open a DB).
  - `docs/src/content/docs/evaluation.md` — replace the "public-set numbers cannot be
    produced locally yet" limit with the warning behaviour.
- Invariants: no paid API in tests, lint or any non-operator command; missing gold keys
  are named with their provider/external id; a question with no resolvable gold is not
  scored as 0.000 and is not silently passed; `Report` JSON stays deterministic; existing
  retrieval and comparison tests keep passing; no private corpus names.

### Binding choices
- **Absent gold is a warning, never a run failure.** `RetrievalOptions.Resolve` may
  return resolved refs for the keys it found; absent keys are collected by the runner.
  The runner records `MissingGold []string` on `RetrievalReport`, adds a warning string
  naming each missing key and the question id, leaves the question `Scored: false` with
  `Failure` set to a "gold document is absent" explanation, still runs retrieval for
  diagnostic results, and computes scores only over questions whose gold is fully
  present. `resolveGold` in the CLI returns only found refs (and still errors on a
  non-`pgx.ErrNoRows` failure) instead of refusing a missing document.
- **Warnings are first-class report data.** Add `Warnings []string` to `evals.Report`
  (`json:"warnings,omitempty"`). `Markdown()` prints a bold warning block after the run
  config when non-empty. Judged runs fill it with one warning per missing gold key found
  by resolving the set's gold keys against the store; retrieval-only runs copy the
  retrieval report's warnings.
- **No silent zero or refusal.** A completed run with missing gold still writes the
  report and exits 0; the CLI prints a warning line to stderr and the report names the
  missing documents. A question with any absent gold is excluded from the scored
  denominator (not counted as a zero) and named in the warning.
- **Public set is the motivating case but the rule is general.** Any set whose gold keys
  are absent from the local database gets the same warning; no special-case for
  `backend/evals/sample`. `IsPublicSet` and `Publishable` remain unchanged (a warning
  does not make a report publishable; human calibration still gates it).

### Steps
1. Add a failing test in `backend/evals/retrieval_test.go`:
   `TestRetrieveOnly_warnsAboutAbsentGoldWithoutZeroing` — a set with one question whose
   gold is present and one whose gold key is absent; a resolver returns only the present
   key; expect `Run` succeeds, `report.Scores.ScoredCount == 1`, the present question is
   scored, the absent question has `Scored == false` and a `Failure` naming its gold key,
   `report.MissingGold` contains the key, and `report.Warnings` names the key and the
   question id. Add a second test:
   `TestRetrieveOnly_absentGoldIsNotAZero` — all gold absent → `ScoredCount == 0`, not a
   0.0 recall row, and no `Scored == true`.
   → verify: both fail before the implementation for the expected reason (missing fields
   and `resolveGold` refusal).
2. Implement `MissingGold []string` and `Warnings []string` on `RetrievalReport` in
   `backend/evals/retrieval.go`, collect absent gold keys in `RetrievalRunner.Run`,
   record per-question `Failure` `"gold document <provider>/<externalID> is absent"` and
   `Scored: false` without marking the whole run failed. Change `resolveGold` in
   `backend/cli/eval.go` to skip missing keys and return found refs; print a stderr
   warning in `evalScoreRetrieval` when `len(report.MissingGold) > 0`. → verify: the two
   new tests and existing `retrieval_test.go` pass.
3. Add a failing test in `backend/evals/gold_warning_test.go` (or `report_metrics_test.go`):
   `TestReportMarkdown_warnsAboutMissingGold` builds a `Report{Warnings: []string{"gold
   sample/pg-1 for q1 is absent from the local database"}}` and expects a bold warning
   block in `Markdown()`; `TestReportJSON_carriesWarnings` round-trips `Warnings`.
   → verify: fails before the `Report.Warnings` field exists.
4. Add `Warnings []string` to `evals.Report`, render it in `Markdown()` after the run
   config, and add a helper in `backend/evals` (or `backend/cli/eval.go`)
   `MissingGoldWarnings(set evals.Set, found map[string]evals.DocumentRef) []string`
   returning one warning per absent gold key. Wire judged `evalRun` and `evalCompare` to
   resolve the set's gold keys against `d.st` and attach warnings. Add fakes-only CLI
   tests in `backend/cli/eval_gold_test.go` using a small fake resolver/store seam (no
   database): one with every gold present → no warnings, one with a missing key →
   warning naming the key. → verify: all new tests pass; `go test ./evals/... ./cli/...`
   passes.
5. Update `docs/src/content/docs/evaluation.md` Known limits: replace the
   "cannot be produced locally yet" bullet with the warning behaviour, and note the
   report prints the missing gold names. → verify: `make verify`.

### Tests to add
- `TestRetrieveOnly_warnsAboutAbsentGoldWithoutZeroing` (`evals`).
- `TestRetrieveOnly_absentGoldIsNotAZero` (`evals`).
- `TestReportMarkdown_warnsAboutMissingGold` (`evals`).
- `TestReportJSON_carriesWarnings` (`evals`).
- `TestGoldWarnings_namesEachMissingKey` (`cli` or `evals`) with fakes.

### Commit subjects
1. `V0B F05 T25 S1 Warn about absent gold when scoring retrieval.`
2. `V0B F05 T25 S2 Carry gold warnings into eval reports.`
3. `V0B F05 T25 S3 Document the local public-set gold warning.`

### Verify commands
- `make verify`

### Risks / pitfalls
- Do not make an absent gold key a fatal `resolveGold` error: that is the current
  behaviour that blocks local public-set runs.
- Do not count an unscored question as a zero in `ScoreQuestions`/`retrievalOf`; keep
  it out of the denominator and name it.
- Existing `TestRetrieveOnly_*` tests use `emptyResolve`; they must still pass (no gold
  found is a warning, not an error).
- Keep `Report` JSON deterministic (warnings in set order).
- No paid API calls in tests; no DB in unit tests.

### Pause points
- none

### Out of scope
- Pushing the sample corpus (`make samples-push`) or providing the push token.
- Making the public report publishable without human calibration.
- Judging missing-gold questions against the operator's corpus as if they were valid.

## Learnings

- `resolveGold` treated an absent gold document as a fatal error, which made a local
  public-set retrieval run fail the question instead of warning; skipping `pgx.ErrNoRows`
  and recording `MissingGold`/`Warnings` on the retrieval report and `Report` makes the
  absent-gold path visible without a silent zero or a refusal.
- A retrieval question with any absent gold stays out of the scored denominator and its
  `Failure` names the missing key; the report's warnings block names each absent
  document.

## Manual test

1. `cd backend && go test ./evals/ -run 'TestRetrieveOnly_warnsAboutAbsentGold|TestRetrieveOnly_absentGoldIsNotAZero|TestReportMarkdown_warnsAboutMissingGold|TestReportJSON_carriesWarnings|TestMissingGoldWarnings' -count=1` — passes with fakes, no paid call.
2. `cd backend && go test ./cli/ -run TestGoldWarnings -count=1` — passes.
3. Run `tributary-cli eval run --set backend/evals/sample/questions.yaml --retrieval-only` against a local database without the sample corpus; it completes, prints warning lines naming the missing sample gold keys on stderr, and `report.md` carries a **Warnings** block.
4. `make verify` — green.

- Mode A: no debugging triggers — skipping.
- Mode B: no new recognition class beyond the above.

## Files Modified

- `backend/evals/retrieval.go`
- `backend/evals/retrieval_test.go`
- `backend/evals/report.go`
- `backend/cli/eval.go`
- `backend/cli/eval_gold_test.go`
- `docs/src/content/docs/evaluation.md`
- `planning/v0-beta/phases/F05/T25-public-set-local-warning.md`
- `planning/v0-beta/phases/INDEX.md`
