# T92 — Operator-curated, persistent, period-aware concept vocabulary

**Status**: Done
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
| 2026-12-30 | planned | Pending | Planned | T92 execution plan written: three-table neutral vocabulary, store matching, CLI import, config toggle, planner prompt reference block | |
| 2026-12-30 | started | Planned | InProgress | execution started on v0b-F12-T92-curated-vocabulary | |
| 2026-12-30 | completed | InProgress | Done | three-table vocabulary schema, store matching, CLI import, config toggle and planner seeding shipped with neutral fixtures; live CLI import against the test DB returned 2 terms, 1 relation | |

## Commits

| S | Subject | SHA |
| --- | --- | --- |
| 1 | V0B F12 T92 S1 Record the curated vocabulary execution plan. | 60a13b27 |
| 2 | V0B F12 T92 S2 Add the vocabulary schema, queries and store. | 34b8720f |
| 3 | V0B F12 T92 S3 Add the vocabulary import CLI command. | d9bded13 |
| 4 | V0B F12 T92 S4 Add the vocabulary config toggle and prompt reference block. | 0ee8fa72 |
| 5 | V0B F12 T92 S5 Prove vocabulary candidates seed the planner prompt. | 59276996 |
| 6 | V0B F12 T92 S6 Prove the vocabulary workflow end to end and close the task. | — |

## Requirements

- [x] Database schema (three tables): `vocabulary_terms` (slug unique, term, kind
      `concept`|`period`|`actor`|`place`|`work`), `vocabulary_senses` (term FK with
      cascade, label, gloss, sense sentence, optional period/stage annotation,
      optional disambiguation note; unique per term+label), and
      `vocabulary_relations` (from-term FK, predicate from the existing closed set
      in `backend/research/plan.go` `Relations`, to-term FK, why; unique per triple).
      Migration with down file; queries + `make sqlc`; no domain rows seeded by
      migration.
- [x] Store/package API to list, look up and match vocabulary entries by a
      question's text (neutral matching: exact term match, token/BM25 or trigram
      over term and sense text, no hard-coded domain terms); bounded candidate
      count.
- [x] Operator loading path: `tributary-cli vocabulary import` from JSON/YAML/JSONL
      with validation (sense label uniqueness per term, predicate whitelist, length
      caps, idempotent upsert by slug); config toggle to enable/disable vocabulary
      seeding; disabled/empty behaves exactly as today.
- [x] The authoring skill and paired evaluation harness are T98 (depends on this task's loader and schema).
- [x] Planning integration: when the question matches vocabulary entries, the
      planner prompt receives them as optional reference material (term, senses,
      period annotations, relation hints) and may copy, split by sense or ignore
      them; seeded concepts follow the same normalization and limits as drafted
      ones (8 ideas / 6 relations, editable and removable by the reader); a
      vocabulary sense split yields two plan concepts (existing term+sense
      uniqueness).
- [x] The planner prompt tells the model that a matching vocabulary sense is a
      candidate, not a finding: do not invent a beneficiary cohort the question
      names unless a vocabulary sense or the question itself supplies it, and do
      not copy a reported view into a concept gloss as if the cited work asserted
      it. With no vocabulary rows the planner behaves as today.
- [x] Neutral fixture only: a synthetic term with two incompatible senses reaches
      the plan prompt; the planner may emit two concepts. No domain term, author
      or work appears in the fixture, prompt or test.
- [x] The plan and report record that concepts came from the vocabulary or were
      model-drafted only where useful for editing/debugging; no reader-facing
      domain leakage beyond the plan itself.
- [x] Tests: migration/queries integration test (`//go:build integration`) with
      neutral synthetic entries; store matching test; planner test proving seeded
      terms/senses/relations reach the plan prompt and normalization keeps limits;
      disabled/empty path unchanged; fixture-term scan stays green (synthetic
      non-domain terms only).

## Verification

- `make verify` green; DB integration test for vocabulary; fixture-terms green.
- [x] A local manual or integration check: load a small neutral vocabulary, run a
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

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-30
**Codebase snapshot:** `v0b-F12-T91-sufficiency-driven-harvest` at `14cf03c4`
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F12
**Task:** T92
**Behavior change:** yes
**Irreversible:** no

### Context for executor

- Goal: an operator can store a domain-agnostic vocabulary (terms -> senses ->
  relations, with period/stage annotations and the closed relation predicate
  set) in Postgres, load it with `tributary-cli vocabulary import`, toggle
  seeding with a config key, and a new plan seeded from bounded matching
  candidates receives them in the planner prompt as optional reference
  material. Empty/disabled must behave exactly as today.
- Neutrality is absolute: no domain vocabulary, author, work, period or term in
  tracked code, prompts, migrations, schemas or fixtures. Tests use synthetic,
  non-domain terms only (e.g. an invented "zephyr" with two senses).
- Key files:
  - `backend/database/migrations/00050_vocabulary.sql` (new; three tables with
    down file; no seeded rows)
  - `backend/database/queries/vocabulary.sql` (new; upsert/list/match)
  - `backend/database/store/vocabulary.go` (new: types, import/upsert,
    matching, candidate bounding) + integration test
  - `backend/cli/vocabulary_cmd.go` (new: `vocabulary import` subcommand),
    `backend/cli/root.go` (register it under the `corpus` group)
  - `backend/config/config.go` (`research.vocabulary` bool toggle, default
    false), `tributary.template.yaml`, `backend/config/config_test.go`
  - `backend/research/planner.go` (`DraftPlanScoped` gains a vocabulary
    parameter or a `Vocabulary` candidate slice; planner prompt block),
    `backend/research/service.go` (`planStep` matches when enabled),
    `backend/research/vocabulary.go` (new: candidate struct, prompt block)
  - `backend/prompts/research_plan.prompt` (bump version, vocabulary block
    wording) + prompt version pins
  - `backend/stack/research_service.go` (wire vocabulary matcher/toggle)
  - docs: `docs/src/content/docs/reference/configuration.md` and
    `docs/src/content/docs/concepts/research.md`

### Binding choices

1. **Schema (three tables, neutral).** `vocabulary_terms` (id bigserial PK,
   slug text unique not null, term text not null, kind text not null CHECK in
   concept/period/actor/place/work), `vocabulary_senses` (id bigserial PK,
   term_id bigint FK -> vocabulary_terms ON DELETE CASCADE, label text not
   null, gloss text not null default '', sense text not null default '',
   period text not null default '', disambiguation text not null default '',
   UNIQUE(term_id, label)), `vocabulary_relations` (id bigserial PK, from_term_id
   bigint FK -> vocabulary_terms ON DELETE CASCADE, predicate text not null,
   to_term_id bigint FK -> vocabulary_terms ON DELETE CASCADE, why text not null
   default '', UNIQUE(from_term_id, predicate, to_term_id), CHECK predicate in
   the closed set from `backend/research/plan.go` `Relations`). Indexes on
   slug, term, and relation endpoints. No rows seeded by migration. Down drops
   relations, senses, terms in that order.
2. **Store API.** `VocabularyTerm{Slug, Term, Kind, Senses}`,
   `VocabularySense{Label, Gloss, Sense, Period, Disambiguation}`,
   `VocabularyRelation{From, Predicate, To, Why}`. `ImportVocabulary(ctx,
   doc)` validates then upserts idempotently by slug inside one transaction
   (replace a slug's senses/relations when re-imported), returns counts.
   `MatchVocabulary(ctx, question, limit)` returns bounded candidates: exact
   term-slug/term match plus a neutral pg_trgm similarity (or token overlap)
   over term and sense text; limit default 6 (bounded), no hard-coded terms.
3. **CLI import.** `tributary-cli vocabulary import <path>` reads JSON, YAML or
   JSONL (detect JSONL if every non-empty line is a JSON object with `slug`),
   accepting either the vocabulary document (`{terms:[...], relations:[...]}`)
   or the hidden `final-vocabulary.json` shape (`terms` and `relations` arrays
   where relations use `from`/`predicate`/`to`/`why`). Validation: non-empty
   slug/term, kind in the enum, sense label unique per term, predicate in the
   closed set, length caps (slug 80, term 120, label 160, gloss 200, sense
   1200, period 300, disambiguation 400, why 400 runes), relations reference
   terms present in the file or already stored. Idempotent by slug.
4. **Config toggle.** `research.vocabulary` bool, default `false`; when false or
   no rows match, the planner prompt and plan are byte-for-byte what they were
   before (no vocabulary block appended).
5. **Planning integration.** `Service.planStep` calls the matcher (wrapped as a
   small interface so fake tests inject candidates) when enabled; matching
   candidates are passed to `DraftPlanScoped` and rendered as a compact optional
   reference block in the planner prompt (term, kind, each sense with label,
   gloss, sense, period, disambiguation; relation hints with predicate and
   why). The block header states: these are candidates to copy, split by sense
   or ignore; do not invent a beneficiary cohort the question names unless a
   vocabulary sense or the question itself supplies it; do not copy a reported
   view into a concept gloss as if the cited work asserted it. Normalization
   and limits (8 ideas / 6 relations / term+sense uniqueness) stay as-is; a
   vocabulary sense split yields two concepts. Trace/debug records whether
   candidates were injected and how many (additive; no schema change).
6. **No reader-facing vocabulary leakage**: the plan stores concepts as it does
   today; only an additive `concept.source` (or trace payload) may mark
   `vocabulary` vs `model` for editing/debugging, omitted from reader prose.
   Prefer a trace payload (`plan` trace event `vocabulary` count/terms) to
   touching the plan JSON schema; no domain leakage.

### Steps

1. **Schema + queries + sqlc (test first).** Write
   `00050_vocabulary.sql` (up/down, no seeds), `queries/vocabulary.sql`
   (UpsertVocabularyTerm, UpsertVocabularySense, DeleteVocabularySenses,
   UpsertVocabularyRelation, ListVocabularyTerms, GetVocabularyTermBySlug,
   MatchVocabularyTerms). Run `make sqlc`; prove idempotency (second generate
   no diff) and no drift. Add a migration/queries integration test with neutral
   synthetic entries (`//go:build integration`).
   -> verify: `make sqlc-check`; `TEST_DATABASE_URL=... go -C backend test
   ./database/migrations -run TestTarget`; integration test passes.
2. **Store vocabulary package + matching test.** `backend/database/store/
   vocabulary.go` with types, `ImportVocabulary` (transactional, idempotent,
   validated), `MatchVocabulary` (bounded, neutral exact + trigram/token match).
   Unit test with a fake querier for validation/idempotency logic; integration
   test for round-trip and matching with synthetic terms (`zephyr` with two
   senses). Ensure no domain terms.
   -> verify: `go -C backend test ./database/store ./database/migrations`;
   integration green against `TEST_DATABASE_URL`.
3. **CLI `vocabulary import`.** `tributary-cli vocabulary import <path>`
   (JSON/YAML/JSONL) with validation errors naming the offending field, and
   idempotent upsert via the store. Register under the `corpus` group. Unit
   tests for parsers/validation (no DB) and a CLI test with a synthetic JSONL.
   -> verify: `go -C backend test ./cli`; `tributary-cli vocabulary import
   --help`.
4. **Config toggle + docs.** Add `research.vocabulary` bool (default false) to
   `config.go`, template, `config_test.go`, `configuration.md`; define the
   vocabulary struct and prompt-block formatter in
   `backend/research/vocabulary.go`; no behavior change yet. Update
   `concepts/research.md` with the vocabulary section.
   -> verify: `go -C backend test ./config ./research`.
5. **Planner integration.** `DraftPlanScoped` accepts candidate vocabulary
   (new parameter or options struct), appends the optional reference block when
   non-empty, and the prompt instructs candidate-not-finding plus the
   beneficiary-cohort/reported-view rules. `planStep` matches only when enabled.
   Bump `research_plan.prompt` version and pin it; update prompt tests. Add
   tests: seeded synthetic term with two incompatible senses reaches the plan
   prompt; prompt can emit two concepts; limits/normalization unchanged;
   disabled/empty prompt identical to before; trace records candidate count.
   -> verify: `go -C backend test ./research ./prompts`; `make verify`.
6. **End-to-end fake test + proof of local check.** A test that builds the
   planning step with a fake model, a fake matcher returning the synthetic
   vocabulary, and asserts the prompt carries candidates and a two-sense split
   survives `Normalize`; plus a local manual/integration check recorded in the
   task with the restored DB (`EVAL_DB_URL` or test DB) and a small synthetic
   vocabulary loaded through the CLI (no domain rows).
   -> verify: `make verify`; integration/DB check green; fixture-term and
   private-term scans green.
7. **Suite and close.** `make verify`; `make test-integration` with
   `TEST_DATABASE_URL`; complete checklist and commit S6.
   -> verify: `make verify` green; `make verify-all` before the proof PR.

### Commit subjects
1. `V0B F12 T92 S1 Add the vocabulary schema and queries.`
2. `V0B F12 T92 S2 Add the vocabulary store and neutral question matching.`
3. `V0B F12 T92 S3 Add the vocabulary import CLI command.`
4. `V0B F12 T92 S4 Add the vocabulary config toggle and prompt reference block.`
5. `V0B F12 T92 S5 Seed the planner prompt from matching vocabulary candidates.`
6. `V0B F12 T92 S6 Prove the vocabulary workflow end to end and close the task.`

### Verify commands
- `go -C backend test ./database/store ./database/migrations ./config ./cli ./research ./prompts`
- `make sqlc-check`
- `make verify`
- `TEST_DATABASE_URL='postgres://tributary:tributary@127.0.0.1:5433/test_evals?sslmode=disable' make test-integration`

### Risks / pitfalls
- Never commit a domain term; the operator's `.private/evals/vocabulary/final`
  is the real vocabulary and stays untracked. Tests use synthetic terms.
- `make sqlc` must regenerate cleanly; commit generated files with the queries.
- The planner prompt must stay valid when the vocabulary block is empty, so
  existing prompt-version tests and replay fixtures do not change semantics.
- The config toggle defaults false; disabled path must be byte-identical.
- CLI import must accept both the plain document and the final vocabulary
  shape without hard-coding any term.

### Pause points
- none (no paid run in T92; the vocabulary paired eval belongs to T98)

### Out of scope
- T98 authoring skill and paired vocabulary eval harness.
- Automatic vocabulary editing or corpus-derived ontology mining.
- A reader-facing UI for the vocabulary; existing plan edit surface only.

