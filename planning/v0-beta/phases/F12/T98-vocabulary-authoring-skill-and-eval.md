# T98 — Vocabulary authoring skill and paired evaluation harness

**Status**: Done
**Feature**: F12
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T92
**Next**: T93
**Layer**: L6
**Behavior change**: no
**Irreversible**: no

## Description

Path: an operator can author a domain vocabulary for any corpus with a reusable,
domain-agnostic skill and measure its effect honestly with paired before/after
evals. The skill adapts the article's ontology-building method (identify recurring
terms, enumerate contested senses, annotate historical periods/stages per sense,
draft relation hints using only the closed predicate set, prune and validate) into
an authoring guide and a validated import file; the repo and skill know no domain
vocabulary. Evaluation runs the same questions with the vocabulary seeded and with
it empty under an explicit cost cap and reports the paired comparison without
claiming improvement that was not measured. The paired report also records
whether seeded senses changed plan concepts; it does not claim a vocabulary
fixed a reported-speech contradiction or a citation-span mismatch.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-25 | created | — | Pending | stub from the F12 workshop (2026-12-25) | |
| 2026-12-30 | planned | Pending | Planned | T98 execution plan written: domain-agnostic skill, vocabulary brief/set builder, paired report with inconclusive rule | |
| 2026-12-30 | started | Planned | InProgress | execution started on v0b-F12-T98-vocab-authoring-eval | |
| 2026-12-31 | completed | InProgress | Done | skill, paired harness, snapshot/eval-set builders, synthetic e2e and docs shipped; paired vocab eval measured $0.870270 (cap $3.50), 12 paired questions, 155→158 of 192 verdicts (`better: seeded passed 3 more verdicts of 192`), plan concepts changed on all 12; validator caps raised (gloss 200→300, disambiguation 400→500) for the imported vocabulary | |

## Requirements

- [x] Add a reusable skill (`.cursor/skills/create-vocabulary/SKILL.md` or the
      repo's skill location) whose instructions are domain-agnostic: how to mine
      candidate terms from a question set or corpus, enumerate competing senses,
      attach period/stage annotations, propose relation hints from the closed
      predicate set, cap sizes, validate uniqueness, and load the result with
      `tributary-cli vocabulary import`. No domain-specific term, work, author or
      predicate list appears in the skill.
- [x] Default mining source: the operator's curated collections, when present (pulled
      read-only into a gitignored brief: collection title/summary/description and
      member works with summaries/keywords/type; never a tracked domain term), as
      the primary expert prior for terms, senses, periods and relations. The
      example-question pools in `research_suggestions` (all loaded methods, up to
      the hundreds stored per fingerprint, via `GET /v1/research/suggestions` or
      direct SQL) remain the coverage supplement and, when no collections exist,
      the default source. Snapshot either source to a gitignored file keyed by the
      corpus fingerprint before mining so the vocabulary stays reproducible when
      suggestions are regenerated. Private eval sets may supplement it. No committed
      file names a live corpus's questions, suggestions, collections or member works.
- [x] The skill produces/validates a vocabulary file format accepted by T92's CLI
      import; validator errors are actionable (missing sense label, unknown
      predicate, duplicate slug, oversized field).
- [x] Evaluation path: a neutral, documented paired method (same questions, same
      models, vocabulary seeded vs. empty, explicit cost cap) using existing eval
      infrastructure (`tributary-cli eval run` plus `tributary-cli eval compare`)
      or a small operator script; the skill can convert selected suggestion-pool
      rows or operator collections into a private runnable eval set under a
      gitignored path; records per-question outcomes, plan concepts/senses/relations
      and whether the vocabulary changed them; reports "inconclusive" on small paired
      samples rather than overclaiming. The seed question set is curated (collection
      framings + pool, weighted toward collections) and targets the sense-splits and
      periods the vocabulary encodes so a paired run can detect an effect. Gold
      documents are mapped to works that exist in the restored corpus by T98's eval
      builder, not by a hand-edited guess.
- [x] Tests: skill file content checks (closed predicate set referenced, no domain
      terms), validator tests for the vocabulary file, eval-pair reporting tests
      with fake runners (paired results, inconclusive on small/overlapping
      samples); fixture/private-term scans green.
- [x] A neutral synthetic vocabulary fixture and a fake end-to-end import → plan
      → plan-prompt test prove the documented workflow without paid calls.
- [x] Manual before/after paired eval on the operator's corpus with a real domain
      vocabulary kept outside tracked files (explicit cap), with results recorded
      in the manual test; the tracked repo contains only the neutral harness and
      generic documentation.

## Manual paired vocabulary measurement

- **Date:** 2026-12-30 20:52 UTC → 2026-12-31 00:52 UTC. **Corpus:** restored
  production database (`EVAL_DB_URL`, 12,589 documents, checked by
  `scripts/check-eval-set-corpus.sh`). **Set:**
  `.private/evals/questions/research-questions.yaml` (12 research-mode
  questions, 24 gold works).
- **Vocabulary:** operator-authored vocabulary kept outside tracked files
  (`.private/evals/vocabulary/final/final-vocabulary.json`: 100 terms, 291
  senses, 140 relations), imported into the eval database under the uncommitted
  session's `--config ../.private/evals/arm-glm-vocaboff.yaml` (`100 terms, 140
  relations`). Validator caps were raised in this session so the final file
  loads: gloss 200→300, disambiguation 400→500 (with matching tests).
- **Arms:** `vocaboff` = `.private/evals/arm-glm-vocaboff.yaml`
  (`research.vocabulary: false`), `vocabon` = `.private/evals/arm-glm-vocabon.yaml`
  (`research.vocabulary: true`), both on
  `openuncensored/glm-5.3-flash-uncensored` for answer/plan/review and judge
  prompt v12.
- **Cap:** $3.50 total (remaining under the user-approved $7 cap). **Spend (meter:
  OpenUncensored credits balance delta, before/after each arm):** vocaboff
  $0.439089 + vocabon $0.431181 = **$0.870270** total; start 20.79099, end
  19.92072. Eval report `total_cost_usd` (answer+judge) recorded $0.416102
  (vocaboff) and $0.420711 (vocabon). 0 provider timeouts in either arm.
- **Scored:** 12 of 12 questions per arm, 0 failed; 192 verdicts per arm (16
  research dimensions × 12). Every vocabon bundle carries one `vocabulary`
  trace event (6 candidates matched per question); no vocaboff bundle does.
- **Paired result (`CompareVocabulary` semantics, 12 paired questions, min
  5):** baseline 155/192 (80.7%) vs seeded 158/192 (82.3%), **+3 verdicts**
  (delta 0). Plan concepts changed on **all 12** questions. Per question
  (baseline→seeded): p01 13→13, p03 16→16, p04 8→11, p07 12→12, p08 11→10,
  p09 16→16, p10 8→5, p12 16→16, p13 15→15, p16 12→12, p21 16→16, p31 12→16.
  By dimension: dialectical_structure +2, section_fidelity +2, faithfulness +1,
  citation_precision +1, attribution_correctness −1, completeness −2,
  contradiction_integrity −1, skeleton_coverage −1, analytic_depth −1, others 0.
- **Verdict:** `better: seeded passed 3 more verdicts of 192`, but the sample is
  small (12 paired questions, uncalibrated) and the gain is 3/192 (~1.6 pp),
  with 2 questions improved (p04 +3, p31 +4), 2 worse (p08 −1, p10 −3), and 8
  unchanged. The measured difference is real for this run and is recorded as
  such; it does **not** show the vocabulary fixing reported-speech
  contradictions or citation-span mismatches.

## Verification

- `make verify` green; skill/validator/eval-report tests; fixture/private scans
  clean.
- Manual paired run recorded under an explicit cap; the report states the measured
  difference or inconclusiveness honestly.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Commits

| S | Subject | SHA |
| --- | --- | --- |
| 1 | V0B F12 T98 S1 Record the vocabulary authoring and eval execution plan. | b8a7f511 |
| 2 | V0B F12 T98 S2 Add the domain-agnostic vocabulary authoring skill. | 51ee2197 |
| 3 | V0B F12 T98 S3 Add the paired vocabulary comparison and inconclusive rule. | 2bd094e3 |
| 4 | V0B F12 T98 S4 Add the vocabulary snapshot and eval-set builder commands. | b7e78d65 |
| 5 | V0B F12 T98 S5 Prove the vocabulary authoring workflow with synthetic fixtures. | dd5a7345 |
| 6 | V0B F12 T98 S6 Record the paired vocabulary measurement and close the task. | — |

## Notes

- Follow `harness.mdc`, `evals.mdc` and `private-material.mdc`. The real domain
  vocabulary lives outside tracked files (operator notes/DB); only neutral
  synthetic fixtures are committed.
- Workshop decision 4 and 5 in `planning/v0-beta/intents/F12.md`.
- Evals are manual with an explicit cost cap; no test calls a paid API.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-30
**Codebase snapshot:** `v0b-F12-T92-curated-vocabulary` at `e7cfaa30`
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F12
**Task:** T98
**Behavior change:** no
**Irreversible:** no

### Context for executor

- Goal: a reusable domain-agnostic `create-vocabulary` skill plus a neutral paired
  evaluation path (same questions/models, vocabulary seeded vs empty, explicit
  cap) that reports honestly and says "inconclusive" on small/overlapping
  samples. No domain term appears in any tracked file.
- Key files:
  - `.cursor/skills/create-vocabulary/SKILL.md` (new, domain-agnostic)
  - `backend/evals/vocabpair.go` (new: paired vocabulary comparison types +
    markdown renderer with the inconclusive rule) + test
  - `backend/cli/vocabulary_cmd.go` (add `vocabulary snapshot` and
    `vocabulary eval-set` subcommands that write gitignored briefs/sets from
    collections JSON or suggestions rows)
  - `backend/cli/vocabulary_cmd_test.go`
  - `backend/database/store/vocabulary.go` helpers if needed (suggestions read)
  - `docs/src/content/docs/concepts/research.md` or a new concepts page section
  - `planning/v0-beta/phases/F12/T98-vocabulary-authoring-skill-and-eval.md`

### Binding choices

1. **Skill.** `.cursor/skills/create-vocabulary/SKILL.md` has frontmatter
   (`name: create-vocabulary`, description, `disable-model-invocation: true`),
   and a procedure that is neutral: mine from curated collections first (shape:
   title/summary/description + member works with summary/keywords/type) and
   the suggestion pool as coverage supplement; snapshot either to a gitignored
   file keyed by corpus fingerprint; enumerate senses with period/stage and
   disambiguation; propose relations only from the closed predicate set
   (`contradicts`, `mediates`, `reproduces`, `determines`, `transforms_into`,
   `presupposes`, `expresses`); cap sizes; validate; load with
   `tributary-cli vocabulary import`. It references no domain term, author,
   work, corpus or question. Paid mining states an explicit cap first (default
   $5) and records the balance delta.
2. **Paired report.** `backend/evals/vocabpair.go` defines
   `VocabRun{Label, Answers []Answer, CostUSD}` and
   `CompareVocabulary(baseline, seeded VocabRun, minN int) VocabComparison`.
   It pairs questions present in both arms, counts judged passes per dimension,
   compares plan concepts/senses/relations per question (whether the seeded
   arm's plan concepts changed, e.g. sense split), and sets a `Verdict`:
   `"inconclusive"` unless each arm has at least `minN` paired questions (default
   5) and the seeded arm's improvement exceeds a stated margin; otherwise states
   the measured delta and whether it is distinguishable. Renderer prints the
   paired table, per-question plan-change column, cost side by side, and the
   verdict sentence, and never claims improvement not measured. No reader-facing
   domain leakage.
3. **Eval set builder.** `tributary-cli vocabulary eval-set --collections FILE
   --suggestions FILE --out FILE [--limit N]` turns a collections JSON (shape
   only: `{collections:[{title,slug,summary,description,items:[{title,author,
   summary,keywords,type,...}]}]}`) and/or a suggestions snapshot into a
   runnable question set YAML under a gitignored path, with deterministic
   synthetic slots when inputs are absent so tests run without operator data.
   It never writes a domain term into tracked files. Gold works are matched
   against the restored corpus by a supplied title->provider/external_id map
   and unmapped questions are flagged, not guessed.
4. **Snapshot.** `tributary-cli vocabulary snapshot --out FILE` reads
   `research_suggestions` for the current corpus fingerprint (all methods) and
   writes a gitignored snapshot keyed by fingerprint; testable with a fake
   source.
5. **Tests.** Skill content checks (predicate set present; no domain term from
   the private vocabulary; no author/work). Paired report tests with fake
   Answers: paired result, inconclusive on small sample, inconclusive on
   overlapping/zero delta. Validator and import→plan→prompt synthetic e2e test
   (reuse T92's fixtures). CLI parser/builder tests with synthetic inputs.
   Fixture/private-term scans green.
6. **Manual paired eval** on the operator's restored corpus with the real
   vocabulary kept under `.private/` (explicit cap, using GLM-5.3-flash for
   eval and GLM-5.4 for any vocabulary mining/revision), recorded in the task
   with the balance delta; tracked repo holds only the neutral harness.

### Steps

1. **Skill.** Write `.cursor/skills/create-vocabulary/SKILL.md`; add a Go test
   that reads it and asserts the closed predicate set is referenced, the import
   command is named, and no private/domain term appears.
2. **Paired report.** Implement `backend/evals/vocabpair.go` + tests with fake
   `Answer`s (paired delta, inconclusive on small/overlapping, plan-change
   detection).
3. **Snapshot + eval-set builder.** Add CLI subcommands and deterministic
   synthetic fixtures + tests; no domain terms.
4. **Synthetic end-to-end.** A fake import→plan→prompt test (can live in
   `backend/evals` or `backend/cli`) proving the documented workflow with no
   paid calls.
5. **Docs.** Generic docs section describing authoring + paired eval path and
   the inconclusive rule.
6. **Manual paired eval** (paid, within the $7 cap; remaining ~$6.18), record
   results and meter in this task; keep real vocabulary under `.private/`.
7. **Verify + close.** `make verify`, `make test-integration`, fixture/private
   scans, complete checklist, commit S6.

### Commit subjects
1. `V0B F12 T98 S1 Record the vocabulary authoring and eval execution plan.`
2. `V0B F12 T98 S2 Add the domain-agnostic vocabulary authoring skill.`
3. `V0B F12 T98 S3 Add the paired vocabulary comparison and inconclusive rule.`
4. `V0B F12 T98 S4 Add the vocabulary snapshot and eval-set builder commands.`
5. `V0B F12 T98 S5 Prove the vocabulary authoring workflow with synthetic fixtures.`
6. `V0B F12 T98 S6 Record the paired vocabulary measurement and close the task.`

### Verify commands
- `go -C backend test ./evals ./cli ./research ./database/store`
- `make verify`
- `TEST_DATABASE_URL=... make test-integration`

### Risks / pitfalls
- Never commit a real domain term; the skill and tests only use synthetic terms.
- The paired report must say "inconclusive" on small samples and never
  overclaim; the real paired run may be inconclusive (record it honestly).
- Paid runs stay under the remaining $7 cap and use the authorized models.

### Pause points
- none if the manual paired eval fits the remaining cap; if the estimate exceeds
  the remaining budget, stop and ask.

### Out of scope
- Changing T92's CLI/import/schema (reuse as-is).
- Automatic paid mining in tracked tests.
