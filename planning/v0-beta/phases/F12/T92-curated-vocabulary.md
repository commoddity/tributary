# T92 — Operator-curated, persistent, period-aware concept vocabulary

**Status**: Pending
**Feature**: F12
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T91
**Next**: T98
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Path: an operator can store a domain-agnostic vocabulary of concepts, senses and
relation hints in the database, and a new plan can be seeded from it so recurring
terms arrive with their distinct senses, historical period/stage annotations and
possible relations instead of being re-invented per question. The repository must
remain completely agnostic to vocabulary contents: nothing about any domain's
terminology lives in code, prompts, schemas or fixtures. A later literature-review
run planned a beneficiary concept the corpus could not name, then a follow-up
copied a reported view into a glossary definition of the contested term. Sense
splits the evidence already used in open questions — one term, several
incompatible accounts — are the candidates a vocabulary is meant to seed.
Workshoped 2026-12-25:
three tables (terms → senses → relations), prompt-reference seeding of bounded
matching candidates, CLI import plus config toggle, and a reusable
`create-vocabulary` authoring skill with paired before/after evals on the
operator's corpus.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-25 | created | — | Pending | stub from the confirmed F12 intent; workshop pending | |
| 2026-12-27 | amended | Pending | Pending | later run: invented beneficiary concept and a glossary that copied a reported view; seeding still optional and domain-agnostic | |

## Requirements

- [ ] Database schema (three tables): `vocabulary_terms` (slug unique, term, kind
      `concept`|`period`|`actor`|`place`|`work`), `vocabulary_senses` (term FK with
      cascade, label, gloss, sense sentence, optional period/stage annotation,
      optional disambiguation note; unique per term+label), and
      `vocabulary_relations` (from-term FK, predicate from the existing closed set
      in `backend/research/plan.go` `Relations`, to-term FK, why; unique per triple).
      Migration with down file; queries + `make sqlc`; no domain rows seeded by
      migration.
- [ ] Store/package API to list, look up and match vocabulary entries by a
      question's text (neutral matching: exact term match, token/BM25 or trigram
      over term and sense text, no hard-coded domain terms); bounded candidate
      count.
- [ ] Operator loading path: `tributary-cli vocabulary import` from JSON/YAML/JSONL
      with validation (sense label uniqueness per term, predicate whitelist, length
      caps, idempotent upsert by slug); config toggle to enable/disable vocabulary
      seeding; disabled/empty behaves exactly as today.
- [ ] The authoring skill and paired evaluation harness are T98 (depends on this task's loader and schema).
- [ ] Planning integration: when the question matches vocabulary entries, the
      planner prompt receives them as optional reference material (term, senses,
      period annotations, relation hints) and may copy, split by sense or ignore
      them; seeded concepts follow the same normalization and limits as drafted
      ones (8 ideas / 6 relations, editable and removable by the reader); a
      vocabulary sense split yields two plan concepts (existing term+sense
      uniqueness).
- [ ] The planner prompt tells the model that a matching vocabulary sense is a
      candidate, not a finding: do not invent a beneficiary cohort the question
      names unless a vocabulary sense or the question itself supplies it, and do
      not copy a reported view into a concept gloss as if the cited work asserted
      it. With no vocabulary rows the planner behaves as today.
- [ ] Neutral fixture only: a synthetic term with two incompatible senses reaches
      the plan prompt; the planner may emit two concepts. No domain term, author
      or work appears in the fixture, prompt or test.
- [ ] The plan and report record that concepts came from the vocabulary or were
      model-drafted only where useful for editing/debugging; no reader-facing
      domain leakage beyond the plan itself.
- [ ] Tests: migration/queries integration test (`//go:build integration`) with
      neutral synthetic entries; store matching test; planner test proving seeded
      terms/senses/relations reach the plan prompt and normalization keeps limits;
      disabled/empty path unchanged; fixture-term scan stays green (synthetic
      non-domain terms only).

## Verification

- `make verify` green; DB integration test for vocabulary; fixture-terms green.
- [ ] A local manual or integration check: load a small neutral vocabulary, run a
  matching question's planning step with a fake model and see the vocabulary
  candidates in the plan prompt and a sense split survive normalization.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `database.mdc`, `harness.mdc` and `security.mdc`.
- Workshop decisions are in "Vocabulary assignment (workshoped 2026-12-25)" in
  `planning/v0-beta/intents/F12.md`.
- Schema and matching must be neutral: no vocabulary content in tracked files,
  prompts, schemas or tests beyond small synthetic fixtures.
- The authoring skill is operator tooling; its instructions describe a general
  ontology-building method, not any domain's vocabulary.
