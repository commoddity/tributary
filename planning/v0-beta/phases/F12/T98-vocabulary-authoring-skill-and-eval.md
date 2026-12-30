# T98 — Vocabulary authoring skill and paired evaluation harness

**Status**: Pending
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

## Requirements

- [ ] Add a reusable skill (`.cursor/skills/create-vocabulary/SKILL.md` or the
      repo's skill location) whose instructions are domain-agnostic: how to mine
      candidate terms from a question set or corpus, enumerate competing senses,
      attach period/stage annotations, propose relation hints from the closed
      predicate set, cap sizes, validate uniqueness, and load the result with
      `tributary-cli vocabulary import`. No domain-specific term, work, author or
      predicate list appears in the skill.
- [ ] Default mining source: the operator's curated collections, when present (pulled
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
- [ ] The skill produces/validates a vocabulary file format accepted by T92's CLI
      import; validator errors are actionable (missing sense label, unknown
      predicate, duplicate slug, oversized field).
- [ ] Evaluation path: a neutral, documented paired method (same questions, same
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
- [ ] Tests: skill file content checks (closed predicate set referenced, no domain
      terms), validator tests for the vocabulary file, eval-pair reporting tests
      with fake runners (paired results, inconclusive on small/overlapping
      samples); fixture/private-term scans green.
- [ ] A neutral synthetic vocabulary fixture and a fake end-to-end import → plan
      → plan-prompt test prove the documented workflow without paid calls.
- [ ] Manual before/after paired eval on the operator's corpus with a real domain
      vocabulary kept outside tracked files (explicit cap), with results recorded
      in the manual test; the tracked repo contains only the neutral harness and
      generic documentation.

## Verification

- `make verify` green; skill/validator/eval-report tests; fixture/private scans
  clean.
- Manual paired run recorded under an explicit cap; the report states the measured
  difference or inconclusiveness honestly.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `harness.mdc`, `evals.mdc` and `private-material.mdc`. The real domain
  vocabulary lives outside tracked files (operator notes/DB); only neutral
  synthetic fixtures are committed.
- Workshop decision 4 and 5 in `planning/v0-beta/intents/F12.md`.
- Evals are manual with an explicit cost cap; no test calls a paid API.
