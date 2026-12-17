# T17 — Generate the simple-retrieval example question pool

**Status**: Done
**Feature**: F04
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T16
**Next**: T18
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the suggestion pipeline generates a 100-question example pool for
`simple-retrieval`, drawn from the corpus, stored with the same top-up and
near-duplicate rules as the other methods.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-17 | created | — | Pending | stub from the confirmed F04 intent | |
| 2026-12-17 | planned | Pending | Planned | execution plan filled on v0b-F04-T17-simple-retrieval-examples | |
| 2026-12-17 | started | Planned | InProgress | execution began on the task branch | |
| 2026-12-17 | completed | InProgress | Done | `make verify` green; store integration test passed on ephemeral ParadeDB | |

## Requirements

- [ ] The suggestion `CHECK` constraint allows `simple-retrieval` (new migration
      and store query).
- [ ] A versioned suggestion prompt exists for simple-retrieval and the generator
      reaches 100 questions with the existing top-up and near-duplicate filtering.
- [ ] `GET /v1/research/suggestions` returns the simple-retrieval pool alongside the
      other three.
- [ ] Unit tests with a fake model cover generation, top-up and dedupe; no paid API
      call in any test.
- [ ] `make verify` green.

## Verification

- `make verify` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- `research_suggestions_method` constraint currently lists the three old methods.


## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-17
**Codebase snapshot:** T16 closed on `748fa482` (`v0b-F04-T16-simple-retrieval-followup`), branch `v0b-F04-T17-simple-retrieval-examples`. `research_suggestions_method` CHECK in `00022_suggestion_method.sql` lists three methods; `suggestionPromptFile` already maps `simple-retrieval` to `research_suggestions_simple.prompt` (the file does not exist yet); `suggestionMethods` in `suggestions.go` has three methods; `plainSuggestions` provides top-up, dedupe, `fitsBubble`, and optional naming caps; `EnsurePool` fills missing methods from the fingerprint.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F04 (stage-local id)
**Task:** T17
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Add the simple-retrieval example pool through the existing suggestion pipeline. The migration must extend the CHECK constraint to allow `simple-retrieval` without a destructive rewrite. Add `backend/prompts/research_suggestions_simple.prompt` (versioned Dotprompt, version v1) whose questions fit Simple Retrieval's direct-answer output: each question is answerable from books and articles, is short enough for the example bubble (`fitsBubble` at 180 runes; the prompt should ask for <= 120 characters), names no work or writer (the answer lists works; questions are about the subject, not a named source), avoids duplicating the survey/timeline wording, and asks for a distinct set of 100 questions across the corpus topics. The existing `plainSuggestions` path should generate it: top-up rounds, near-duplicate rejection, clean/dedupe, `cleanQuestions` cap, and facet brief. Do not add special comparison pairing or naming-cap behavior unless a test proves it needed; simple-retrieval's prompt handles its own rules. Add `simple-retrieval` to `suggestionMethods` so `EnsurePool` and `GET /v1/research/suggestions` include it, and handle the "what the library holds" facet brief exactly as the survey/timeline path does.

Key decisions:
- Use `plainSuggestions(ctx, d, text, suggestionFacetLines(facets), facets, false)` for simple retrieval (no naming cap; prompt owns the rules). Passing `capNames=false` keeps it independent of survey's naming limits.
- Add a migration `00029_suggestions_simple_retrieval.sql` (next number after `00028_user_provider_keys.sql`): drop `research_suggestions_method` and re-add it with `('literature-review', 'compare-sources', 'build-a-timeline', 'simple-retrieval')`. Do not edit `00022`; `00022` is historical. Write the Down to restore the three-method constraint after deleting any simple-retrieval rows? Migration down must be reversible without dropping existing other-method rows: delete rows where method='simple-retrieval' then restore the constraint. Use `-- +goose Up` / `-- +goose Down` comments.
- Update `backend/database/store/suggestions_method_integration_test.go` to include `simple-retrieval` in the allowed-method loop; ensure the rejecting test still uses an unknown method.
- Add `simple-retrieval` to `suggestionMethods` in `backend/research/suggestions.go` (one slice, with the prompt file).
- `prompts.Loader` embeds all `*.prompt`; `prompts_test.go` `TestEveryPromptCarriesAVersion` will verify it. Do not change an existing prompt version.
- Add unit tests in `backend/research/suggestions_test.go` or a new `simple_suggestions_test.go`: `GenerateSuggestions` for `simple-retrieval` uses the simple prompt (contains a distinctive phrase from `research_suggestions_simple.prompt`), caps at `SuggestionPoolSize`, rejects empty answer, and top-up calls carry the existing questions and refuse a rephrasing. Extend `TestEnsurePoolFillsOnlyTheMethodsThatAreMissing` to expect the simple pool is filled as well (or add a focused test that after `EnsurePool` the store has simple-retrieval when prompt is present). Also test `GET /v1/research/suggestions` includes `simple-retrieval` when the store returns it (API existing handler already returns every map key; confirm with an API or store test if needed).
- Integration migration test: existing `TestSuggestionMethodRejectsAMethodTheCheckDoesNotName` runs on migrated DB; extending its allowed list proves the new migration. No paid API calls in any test.

Key files:
- `backend/database/migrations/00029_suggestions_simple_retrieval.sql` (new)
- `backend/database/store/suggestions_method_integration_test.go`
- `backend/prompts/research_suggestions_simple.prompt` (new)
- `backend/research/suggestions.go`
- `backend/research/suggestions_test.go` or new `backend/research/simple_suggestions_test.go`
- `planning/v0-beta/phases/F04/T17-simple-retrieval-examples.md`, `planning/v0-beta/phases/INDEX.md`

Invariants:
- No paid API calls; fake model only.
- Do not edit `00022` or generated sqlc output (no query change is expected for this migration; only CHECK).
- Keep existing three methods' suggestion behavior unchanged; `EnsurePool` now fills one additional method.
- Comment policy: no doc comments on unexported identifiers; no comments inside function bodies.
- No private-term specifics; stage named paths only.

### Steps

1. **Write the failing tests first.** Add a simple suggestion test file with: `GenerateSuggestions` for `simple-retrieval` returns the simple prompt content, dedupes/caps at 100, top-up includes prior questions and drops a near-duplicate, and rejects empty output. Add or update a test that `suggestionMethods` includes `simple-retrieval` and `EnsurePool` generates its pool when missing (existing test's write count changes). → verify: `go -C backend test ./research/ -run 'TestSimpleSuggestions|TestEnsurePool'` fails because the prompt file/entry are absent.
2. **Add the prompt and wire the method.** Create `backend/prompts/research_suggestions_simple.prompt` with `metadata.version: v1` and a clear 100-question direct-retrieval prompt (no work names, short questions, varied topics, same JSON shape as plain suggestions). Add `simpleRetrievalMethod` to `suggestionMethods`. Ensure `GenerateSuggestions` dispatches to `plainSuggestions` with `capNames=false` for this method. → verify: `go -C backend test ./research/` passes the new unit tests and existing suggestion tests.
3. **Add the CHECK migration.** Add `00029_suggestions_simple_retrieval.sql` with the Up/Down constraint swap. Update `suggestions_method_integration_test.go` allowed methods to include `simple-retrieval`. Run the store integration test against an ephemeral ParadeDB (or `make test-integration` against a test DB) and confirm the constraint accepts all four shipped methods and rejects unknown ones. → verify: `go -C backend test ./database/store/ -tags integration -run TestSuggestionMethod` passes on migrated ephemeral DB.
4. **Verify and close out.** Run `make verify`, update this task file and INDEX in `/task-3-complete`.
   → verify: `make verify` green.

### Tests to add
- `backend/research/simple_suggestions_test.go`: simple prompt dispatch, 100 cap, top-up context/refusal of rephrasing, empty-output error, `EnsurePool` fills simple pool.
- `backend/database/store/suggestions_method_integration_test.go`: allow `simple-retrieval`.

### Commit subjects
1. `V0B F04 T17 S1 Add the simple-retrieval example prompt and pool wiring.`
2. `V0B F04 T17 S2 Allow simple-retrieval in the suggestion method check.`
3. `V0B F04 T17 S3 Verify and close out the simple-retrieval example pool.`

### Verify commands
- `make verify`
- `go -C backend test ./database/store/ -tags integration -run TestSuggestionMethod` against ephemeral ParadeDB

### Risks / pitfalls
- `TestEnsurePoolGeneratesOnlyWhenTheCorpusChanged` currently expects `p.writes == 2`; adding a fourth suggestion method changes it to 3 for fillable plain methods (compare excluded without Works). Update that assertion and the `len(p.byFingerprint["f2"]) == 2` expectation alongside `suggestionMethods`; inspect all tests that assume three methods.
- Migration numbering: next file is `00029`; `migrations_test.go` expects `Target() == len(names)`, so no separate test edit needed.
- Do not run SQL against the live local stack DB; use the isolated ephemeral container for migration/store integration tests.
- The `simple-retrieval` prompt must not include private terms or work names; keep it neutral.

### Pause points
- none

### Out of scope
- UI method order/hue/setup panel (T18), proof (T19), eval arm (F05).

## Commits

| S | Subject | SHA |
| --- | --- | --- |
| 1 | `V0B F04 T17 S1 Add the simple-retrieval example prompt and pool wiring.` | `e790dbde` |

## Execution log

- 2026-12-17: Wrote `backend/prompts/research_suggestions_simple.prompt` (v1), added `simpleRetrievalMethod` to `suggestionMethods`, and wired it through the existing `plainSuggestions` pipeline. Added `backend/research/simple_suggestions_test.go` covering prompt dispatch, top-up with rephrasing refusal, the `SuggestionPoolSize` cap, and `EnsurePool` filling the simple pool. Updated `EnsurePool` write-count expectations for the fourth method. `make verify` green.
- 2026-12-17: Added `00029_suggestions_simple_retrieval.sql` extending the `research_suggestions_method` CHECK to allow `simple-retrieval`, with a Down that removes simple-retrieval rows before restoring the three-method constraint. Extended `TestSuggestionMethodRejectsAMethodTheCheckDoesNotName` to accept all four shipped methods; passed on an ephemeral ParadeDB container at `127.0.0.1:55432` (torn down after).

## Learnings

- `EnsurePoolProposal` writes every fillable method per corpus fingerprint; adding a fourth plain method changes the expected write counts in the existing suggestion tests even though `compare-sources` is still skipped without `Works`.
- The `research_suggestions_method` CHECK is a named constraint from `00022`, so a later migration can swap it in place without touching `00022`; the Down must delete `simple-retrieval` rows before restoring the narrower constraint.
- `suggestionPromptFile` in `suggestions.go` already returned `research_suggestions_simple.prompt` from T14; T17 only needed the prompt file, the `suggestionMethods` entry, and the constraint migration.

## Verification

- `make verify`: green.
- `TEST_DATABASE_URL=postgres://tributary:tributary@127.0.0.1:55432/test_evals?sslmode=disable go -C backend test ./database/store/ -tags integration -run TestSuggestionMethod -v`: passed on an ephemeral ParadeDB container (removed afterwards); the live local stack DB was not used.
