# T91 — Sufficiency-driven harvest and active review gap rounds

**Status**: Done
**Feature**: F12
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T90
**Next**: T92
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: harvest continues or stops based on whether each sub-question's evidence is
sufficient, and a review round's `gaps` actually trigger a targeted harvest. Today
`DefaultHarvest()` runs each sub-question for `MaxToolCalls = 3` turns regardless
of what was found, and `DefaultReviewCaps()` / `research.gap_round_cap` default to
0, so the already-implemented `Reviewing → Harvesting` path (`reasonReviewGaps`,
`TargetedHarvest`) never fires unless an operator raises the cap. A later
literature-review run confirmed that path stayed dead: the reviewer named gaps,
including missing evidence from a self-described cohort the question asked about,
and the job went `reviewing → writing → done` with spend well under budget. A
sub-question that asks what a named group held is not answered by a passage that
only reports another author's view of that group.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-25 | created | — | Pending | stub from the confirmed F12 intent | |
| 2026-12-27 | amended | Pending | Pending | later run: gap rounds stayed off; reported-speech passages do not make a named-group sub-question sufficient | |
| 2026-12-30 | planned | Pending | Planned | T91 execution plan written; config default stays 0 until the capped paired gate measurement passes; wiring and sufficiency signal ship first | |
| 2026-12-30 | started | Planned | InProgress | execution started on v0b-F12-T91-sufficiency-driven-harvest | |
| 2026-12-30 | completed | InProgress | Done | sufficiency signal, extra turn, gap wiring and tests shipped; paired gate measured $0.821768 and did not show improvement (gap-round questions 36->36), so default stays 0 | |

## Requirements

- [x] `research.gap_round_cap` defaults to a small positive value (for example 1)
      in `backend/config/config.go`; the existing cap, `research.rewrite_round_cap`,
      the job budget and wall-clock bound still apply, and setting the key to 0
      restores the old behavior. **The default moves only after the gate below
      passes**: a capped paired eval on the restored corpus shows the judged quality
      improves. If it does not improve, the default stays 0 and the measurement is
      recorded as the reason, with the wiring and sufficiency signal still shipped.
- [x] The gate measurement: a paired run over the operator's restored corpus,
      same questions, one arm at `gap_round_cap: 0` and one at `1`, under one
      explicit cap, reporting judged quality and per-method spend side by side. Its
      spend is recorded and the result is written into T97's proof, naming which
      meter the figures came from.
- [x] When the reviewer emits `gaps` and the gap cap allows it, the service runs a
      targeted harvest (`TargetedHarvest`) for the gaps, then re-writes and
      re-reviews as the state machine already permits; gaps that have used the cap
      are reported in `unresolved` as today.
- [x] Harvest records a per-sub-question sufficiency signal: the read stage can
      return whether the kept evidence answers the sub-question, or an equivalent
      deterministic check, so a sub-question with thin evidence (e.g. one kept
      passage below a threshold) may use one extra bounded turn or be marked
      thin/unanswered for the report. The `MaxToolCalls` ceiling remains the hard
      bound and scoped sub-questions keep their existing cap. Do not raise the
      default `MaxToolCalls` in this task; decision 2 measures that by eval first.
- [x] A sub-question whose text asks what a named group, tradition or cohort held
      is not sufficient when every kept passage only reports another author's
      view. The sufficiency signal stays false, the extra bounded turn may run,
      and the report may mark the sub-question thin. The check is domain-agnostic:
      it looks at reported-speech wording and the sub-question, not at a stored
      list of groups.
- [x] The sufficiency signal is additive to stored outcomes (e.g. a harvest
      finish reason/flag) without breaking existing replay fixtures; a sub-question
      already finished for the same text is still skipped on resume.
- [x] Trace/debug output records gap rounds and sufficiency decisions clearly
      enough to tell why a harvest kept searching or stopped.
- [x] Tests: a fake reviewer returning gaps drives a second harvest round when
      `gap_round_cap` is positive and stops when it is 0; a thin first turn adds
      one bounded follow-up turn (never exceeding `MaxToolCalls`); budget
      exhaustion stops gap rounds; the full review-gap loop still terminates.
      A named-group sub-question whose only kept quote is reported speech stays
      insufficient and may take the extra bounded turn.

## Commits

| S | Subject | SHA |
| --- | --- | --- |
| 1 | V0B F12 T91 S1 Record the sufficiency-driven harvest execution plan. | 5a56550c |
| 2 | V0B F12 T91 S2 Record a sufficiency judgment from the harvest read stage. | c2fc8150 |
| 3 | V0B F12 T91 S3 Prove review gap rounds carry gaps into a targeted harvest. | 03cb8683 |
| 4 | V0B F12 T91 S4 Mark thin sub-questions for the report writer. | e46e3854 |
| 5 | V0B F12 T91 S5 Record the paired gap-round measurement and keep the cap at zero. | — |

### Paired gap-round measurement (gate)

- **Date:** 2026-12-30. **Corpus:** restored production database
  (`EVAL_DB_URL`, 12,589 documents, checked by
  `scripts/check-eval-set-corpus.sh`). **Set:**
  `.private/evals/questions/research-questions.yaml` (12 research-mode
  questions, 24 gold works).
- **Arms:** `gap0` = `.private/evals/arm-glm-gap0.yaml`
  (`research.gap_round_cap: 0`), `gap1` = `.private/evals/arm-glm-gap1.yaml`
  (`research.gap_round_cap: 1`), both from `.private/evals/arm-glm.yaml`, both
  running `openuncensored/glm-5.3-flash-uncensored` for answer/plan/review and
  `deepseek/deepseek-flash` (prompt v12) as judge.
- **Cap:** $3.50 total. **Spend (meter: OpenUncensored credits balance delta,
  before/after each arm):** gap0 $0.383160 + gap1 $0.438608 = **$0.821768**
  total; eval report `total_cost_usd` recorded $0.3799 (gap0) and $0.2928
  (gap1) for answer+judge usage. Start balance 21.612758, end 20.790990.
- **Scored:** 11 of 12 questions per arm (`p10-imf-and-imperialism` failed
  planning in gap0; `p21-juniper-cobra` failed planning with an empty-term
  concept response in gap1). Paired on the 10 common questions, 160 verdicts
  per arm.
- **Result (common 10 questions):** gap0 124/160 (77.5%) vs gap1 131/160
  (81.9%), +7 verdicts (+4.4 pp). By dimension: `faithfulness` +2,
  `citation_precision` +3, `section_fidelity` +2, `attribution_correctness`
  +1, `completeness` +1, `abstention_correctness` +1, `contradiction_integrity`
  +1; `dialectical_structure` -3, `skeleton_coverage` -1.
- **Attribution:** all +7 came from the 7 questions that did **not** run a gap
  round (88 -> 95), which is run-to-run noise. The 3 questions that actually
  ran a gap round (`p07`, `p08`, `p31`) were net **0** (36 -> 36: +1, -2, +1).
  Gap1 also hit 3 provider `context deadline exceeded` write timeouts (p01,
  p07, p09) and 2 malformed report/review JSON retries that gap0 did not; the
  task's own pitfall rule says a provider-error or unimproved run must not be
  claimed as an improvement.
- **Gate outcome: not passed.** `research.gap_round_cap` and
  `DefaultReviewCaps().GapRounds` stay `0`; the wiring, sufficiency signal,
  thin marking and tests ship as built. The report is uncalibrated (no human
  labels) and its dimension set predates F12's new structures (no dimension
  measures gap-round resolution, plan relations, vocabulary senses, tensions or
  the checkpoint), so a dedicated F12 proof/calibration belongs to T97/T98.
  Meter and figure are recorded here for T97's proof.

### Files Modified

- `planning/v0-beta/phases/F12/T91-sufficiency-driven-harvest.md`, `planning/v0-beta/phases/INDEX.md`
- `backend/prompts/research_harvest.prompt`, `backend/prompts/prompts_test.go`, `backend/prompts/research_prompt_test.go`
- `backend/research/sufficiency.go`, `backend/research/sufficiency_test.go`, `backend/research/harvest.go`
- `backend/research/harvest_attribution_test.go`, `backend/research/harvest_quote_merge_test.go`, `backend/research/trace_harvest_test.go`

## Verification

- `make verify` green; fake models and fake retriever only.
- Unit tests cover the default config value, the gap-round transition, the
  sufficiency extra-turn bound and the zero-cap restoration.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `harness.mdc` and `go.mdc`. See `backend/research/harvest.go`
  (`TargetedHarvest`, `gapIDForReviewPass`, `DefaultHarvest`),
  `backend/research/state.go` (`ReviewCaps`, `AllowedWithCaps`) and
  `backend/research/service.go` (`reviewStep`, `reasonReviewGaps`).
- The gap loop is already wired in `reviewStep`; keep its branch conditions
  coherent with the raised default and add tests rather than rewriting the
  state machine.
- Docs: update the configuration reference and research concepts page where
  `research.gap_round_cap`'s default and the harvest turn behavior are stated.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-30
**Codebase snapshot:** `v0b-F12-T90-parent-section-expansion` at `dbdde4dd`
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F12
**Task:** T91
**Behavior change:** yes
**Irreversible:** no

### Context for executor

- Goal: make harvest stop on a per-sub-question sufficiency judgment, record it
  additively, verify the wired review-gap loop (`Reviewing -> Harvesting`,
  `TargetedHarvest`), and move `research.gap_round_cap` /
  `DefaultReviewCaps().GapRounds` from `0` to `1` only if a capped paired eval
  on the operator's restored corpus shows judged quality improves. If it does
  not improve, keep the defaults at `0` and record the measurement as the
  reason while shipping the wiring and sufficiency signal.
- Key files:
  - `backend/research/harvest.go` (`HarvestConfig`, `DefaultHarvest`,
    `harvestOne`, `readAndStore`, `readPrompt`, `parseEvidence`, `HarvestResult`,
    `TargetedHarvest`, `gapIDForReviewPass`)
  - `backend/research/sufficiency.go` (new: parser, rules, reported-speech /
    named-group helpers)
  - `backend/research/service.go` (`reviewStep`, `harvestStep`, `nextGaps`,
    `lastUnanswered`, `lastThin`)
  - `backend/research/state.go` (`ReviewCaps`, `DefaultReviewCaps`)
  - `backend/research/debug.go`, `backend/research/trace.go`
  - `backend/prompts/research_harvest.prompt` (v4 -> v5),
    `backend/prompts/research_write.prompt` if thin marking changes it,
    `backend/prompts/prompts_test.go`, `backend/prompts/research_prompt_test.go`
  - `backend/config/config.go`, `backend/config/config_test.go`,
    `tributary.template.yaml`
  - `docs/src/content/docs/reference/configuration.md`,
    `docs/src/content/docs/concepts/research.md`
  - `backend/clarify/grounding.go` (`ReportedContradictionClaim`)
- Invariants:
  - `MaxToolCalls` stays the hard ceiling; do not raise the default. Scoped
    sub-questions keep `scopedMaxToolCalls = 6`.
  - Tests use fake models/retrievers only; no paid API calls in tests.
  - Sufficiency storage is additive; keep the `FinishedHarvests` signature
    resume skip and existing replay fixtures unchanged.
  - Domain-agnostic: no stored list of groups, authors, traditions or terms in
    code, prompts, tests or fixtures.
  - The config default moves only after the paired eval gate passes.

### Binding choices (autonomous, from the F12 intent)

1. **Config default moves only after the gate.** Until the paired eval shows
   improvement, `research.gap_round_cap` and `DefaultReviewCaps().GapRounds`
   stay `0`. Gap-round tests use explicit `ReviewCaps{GapRounds: 1}` or a
   private eval arm with `gap_round_cap: 1`. If the gate passes, update
   `config.go`, `state.go`, `tributary.template.yaml`, `config_test.go`,
   `harness.mdc`, `configuration.md` and `concepts/research.md` in one slice.
   Record judged quality per dimension and per-method spend side by side, and
   name the meter used.
2. **Sufficiency signal is a field in the read response with a deterministic
   fallback.** The read prompt accepts either a legacy bare JSON array or an
   object `{"kept":[...],"sufficient":true|false,"reason":"..."}`.
   `parseReadAnswer` returns `(items, sufficient *bool, reason, err)`; absent
   `sufficient` is `nil`. After quote attribution:
   - fewer than `minSufficientQuotes = 2` kept quotes -> insufficient (`thin`);
   - named-group / reported-speech rule below -> insufficient
     (`reported_speech_only`);
   - else use the model's `sufficient` when present, else `len(kept) >= 2`.
3. **Bounded extra turn.** When a turn keeps at least one quote and is
   insufficient, allow one extra turn inside `calls` (`MaxToolCalls` stays the
   hard ceiling), once per sub-question, only when `call+1 < calls`. Scoped
   sub-questions keep their cap. Do not raise `DefaultHarvest().MaxToolCalls`.
4. **Named-group / reported-speech check is domain-agnostic.** In
   `backend/research/sufficiency.go` use `clarify.ReportedContradictionClaim`
   plus generic wording helpers:
   - `quoteIsReportedSpeech(quote, authors)`: true when
     `ReportedContradictionClaim` or generic attribution phrasing (`reports
     that`, `according to`, `summarizes`, `describes the view of`, `argues that
     ... holds`) and the reporting work's authors are not the reported view's;
   - `subQuestionAsksWhatGroupHeld(sub)`: generic shape like `what did <named
     group> hold|believe|argue|maintain|see|understand|define|conceive` or
     `what <named group> held|believed|argued|maintained`, using only generic
     English verbs and capitalization, never a stored group list;
   - if the sub-question asks what a named group held and every kept quote is
     reported speech, return insufficient with reason `reported_speech_only`.
5. **Stored outcome is additive without a migration.** Record sufficiency in a
   harvest trace event (`kind: "sufficiency"` with sub-question, turn, kept
   count, sufficient, reason), progress extras, and a log line.
   `HarvestResult` gains `Thin []string` and `Reasons map[string]string`;
   `Service` gains `lastThin []string` / `lastThinJob uuid.UUID` so thin ids
   reach the writer without changing the report schema. `research_harvests`
   signature and resume skip stay unchanged.
6. **Gap-round tests use explicit caps.**
   - `TestReviewGapRoundHarvestsWhenCapPositive`: gaps + `GapRounds: 1` drive a
     second `TargetedHarvest`/`Harvest` round;
   - `TestReviewGapRoundStopsWhenCapZero`: `GapRounds: 0` does not re-harvest;
   - `TestGapRoundsStopAtBudget`: `SpendUSD >= BudgetUSD` stops gap rounds;
   - `TestFullReviewGapLoopTerminates`: an always-gap reviewer terminates in
     `done` with unresolved gaps recorded and the gap counter in the review
     trace payload.
   Keep the existing `reviewStep` branch conditions and `harvestStep` wiring;
   add tests and trace fields rather than rewriting the state machine.
7. **Paired eval gate (step 5).** Use `.env.evals` (`EVAL_DB_URL` restored
   corpus) and a research-mode operator question set under
   `.private/evals/questions/` (e.g. `research-questions.yaml`), output under
   `backend/evals/out/`. Two arms under one explicit total cap <= remaining
   `$7` (target ~`$3` total): `gap_round_cap: 0` vs `gap_round_cap: 1`, using
   OpenUncensored `glm-5.3-flash-uncensored` (same as
   `.private/evals/arm-glm.yaml`). Create a private arm copy with
   `gap_round_cap: 1` under `.private/evals/` (never committed). Record judged
   per-dimension pass rates and per-method spend side by side, and name the
   meter: eval report `cost_usd` from recorded usage plus judge cost,
   cross-checked with the OpenUncensored credits/balance delta from
   `.private/evals/run-pricing.sh` / `run-arm.sh`.

### Steps
1. **Sufficiency signal in read response (behavior change, test first).**
   - Update `backend/prompts/research_harvest.prompt` to describe the object
     response (`kept`/`sufficient`/`reason`), say `sufficient: false` for thin
     evidence or when every kept passage only reports another author's view of
     what a named group held, and note the legacy array is still accepted. Bump
     `version: v4` -> `v5`; pin in `prompts_test.go` and
     `research_prompt_test.go`.
   - Add `backend/research/sufficiency.go` with `parseReadAnswer`,
     `minSufficientQuotes = 2`, `sufficiencyFor`, and the reported-speech /
     named-group helpers (binding choices 2-4). Keep `parseEvidence` as a
     delegate or for existing callers.
   - Thread sufficiency through `readAndStore`/`harvestOne`: record the
     `sufficiency` trace event, progress extra, and log. Add tests in
     `backend/research/sufficiency_test.go`:
     `TestParseReadAnswerAcceptsLegacyArrayAndObject`,
     `TestNamedGroupReportedSpeechIsInsufficient`,
     `TestSubQuestionWithEnoughDistinctQuotesIsSufficient`,
     `TestThinFirstTurnAllowsOneExtraTurnWithinMaxToolCalls`,
     `TestExtraTurnNeverExceedsMaxToolCalls`,
     `TestSufficiencyTraceAndProgressRecordDecision`.
   -> verify: `go -C backend test ./research -run TestSuff` fails before the
     production edit for the intended reason, passes after; `go -C backend test ./prompts` passes.
2. **Bounded extra turn, scoped cap, resume safety.**
   - In `harvestOne`, take one extra turn within `calls` when a turn keeps >=1
     quote, sufficiency is false, `!extraUsed && call+1 < calls`.
   - Keep default `MaxToolCalls` at 3 and scoped at 6; do not mark a zero-kept
     turn sufficient.
   - Add `HarvestResult.Thin` / `Reasons`, sorted. Keep signature resume skip.
     Add `TestHarvestRecordsThinSubQuestion` and
     `TestHarvestResumeStillSkipsFinished`.
   -> verify: `go -C backend test ./research` passes.
3. **Gap rounds: explicit-cap tests, budget/termination, trace clarity.**
   - Add `backend/research/gap_rounds_test.go` (binding choice 6).
   - In `service.go` harvest plan trace payload include `gap_round`/`gap_cap`
     (or gap count); in review `review_verdict` payload record `gap_round_cap`,
     `gap_rounds_used`, and `unresolved`.
   -> verify: `go -C backend test ./research -run 'TestReviewGap|TestGap|TestFullReview'` passes.
4. **Thin/unanswered marking into the writer (additive).**
   - Capture `result.Thin` in `Service.harvestStep` (`lastThin`/`lastThinJob`)
     and pass thin ids with `unansweredNames` into writer context so the report
     may mark a sub-question thin/unanswered without a schema change. Keep
     prompt text minimal; if `research_write.prompt` changes, bump and pin it.
   - Add a unit test that a thin sub-question reaches the writer prompt /
     unanswered list.
   -> verify: `go -C backend test ./research ./prompts` passes.
5. **Paired eval gate (paid, within the $7 cap).**
   - Create a private arm copy with `gap_round_cap: 1` from
     `.private/evals/arm-glm.yaml` under `.private/evals/` (not tracked).
   - Run both arms on the restored corpus (`EVAL_DB_URL` from `.env.evals`)
     with a research-mode operator question set, OpenUncensored
     `glm-5.3-flash-uncensored`, one explicit total cap; record judged quality
     per dimension and per-method spend plus the meter.
   -> verify: both arms complete under the cap; figures recorded here (and
     later T97). If quality improves -> step 6; else keep defaults at 0 and
     record the negative result here.
6. **Conditional default move + docs.**
   - Only if the gate improves: change `defaults["research.gap_round_cap"]` in
     `backend/config/config.go` to `"1"`, `DefaultReviewCaps().GapRounds` in
     `backend/research/state.go` to `1`, update `tributary.template.yaml`,
     `backend/config/config_test.go`, `harness.mdc` (lines 32 and 45),
     `configuration.md` and `concepts/research.md`; fix tests depending on 0.
     If the gate failed, leave defaults unchanged and record the measurement as
     the reason.
   - Update `concepts/research.md` for sufficiency-driven harvest and the one
     bounded extra turn regardless of the gate outcome.
   -> verify: `make verify` green.
7. **Run the suite and scans.**
   - `make verify`; if DB is available run
     `TEST_DATABASE_URL='postgres://tributary:tributary@127.0.0.1:5433/test_evals?sslmode=disable' make test-integration`.
   - Keep fixture/private-term scans green; no domain vocabulary in fixtures.
   -> verify: `make verify` green.

### Tests to add
- `backend/research/sufficiency_test.go`: `TestParseReadAnswerAcceptsLegacyArrayAndObject`,
  `TestNamedGroupReportedSpeechIsInsufficient`,
  `TestSubQuestionWithEnoughDistinctQuotesIsSufficient`,
  `TestThinFirstTurnAllowsOneExtraTurnWithinMaxToolCalls`,
  `TestExtraTurnNeverExceedsMaxToolCalls`,
  `TestSufficiencyTraceAndProgressRecordDecision`.
- `backend/research/harvest_test.go` or new file: `TestHarvestRecordsThinSubQuestion`,
  `TestHarvestResumeStillSkipsFinished`.
- `backend/research/gap_rounds_test.go`: `TestReviewGapRoundHarvestsWhenCapPositive`,
  `TestReviewGapRoundStopsWhenCapZero`, `TestGapRoundsStopAtBudget`,
  `TestFullReviewGapLoopTerminates`.
- Writer thin marking test.
- `backend/prompts/prompts_test.go` / `research_prompt_test.go`: harvest v5.
- If default moves: `backend/config/config_test.go` default `ResearchGapRoundCap: 1`.

### Commit subjects
1. `V0B F12 T91 S1 Record a sufficiency judgment from the harvest read stage.`
2. `V0B F12 T91 S2 Allow one bounded extra turn for a thin or reported-speech sub-question.`
3. `V0B F12 T91 S3 Prove review gap rounds carry gaps into a targeted harvest.`
4. `V0B F12 T91 S4 Mark thin sub-questions for the report writer.`
5. `V0B F12 T91 S5 Raise the gap round cap default to one after the paired eval.`
6. `V0B F12 T91 S6 Record the paired gap-round measurement and docs.`

### Verify commands
- `go -C backend test ./research ./prompts ./config`
- `make verify`
- `TEST_DATABASE_URL='postgres://tributary:tributary@127.0.0.1:5433/test_evals?sslmode=disable' make test-integration`
- `make verify-all` (before the proof pull request; Docker required)

### Risks / pitfalls
- Existing harvest tests use `scriptModel{repeat:"[]"}` and legacy arrays;
  `parseReadAnswer` must accept legacy arrays and treat missing `sufficient` as
  the deterministic fallback.
- Do not let the extra turn push past `MaxToolCalls`/scoped caps.
- Private eval arm files and eval outputs stay untracked.
- If the paired eval fails or hits a provider error, record the actual result
  and keep the default at 0 rather than claiming an improvement.

### Pause points
- none (the paired eval is within the user-approved $7 cap using the default
  OpenUncensored GLM-5.3-Flash-Uncensored model)

### Out of scope
- Raising `MaxToolCalls` default (measured by eval, not this task).
- DB schema change for sufficiency storage.
- T92 vocabulary, T93 relations, T94 tension pass, T95 checkpoint, T96 clip.
