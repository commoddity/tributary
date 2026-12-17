# T14 — Add the simple-retrieval method and its skill document

**Status**: Done
**Feature**: F04
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T13
**Next**: T15
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Path: `simple-retrieval` exists as a fourth research method in the catalog, with a
versioned skill document and its own requirement/scope metadata, without adding any
plan or review step to its flow.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-17 | created | — | Pending | stub from the confirmed F04 intent | |
| 2026-12-17 | planned | Pending | Planned | execution plan filled on v0b-F04-T14-simple-retrieval-method-catalog | |
| 2026-12-17 | started | Planned | InProgress | execution began on the task branch | |
| 2026-12-17 | completed | InProgress | Done | all acceptance criteria met; verify green | |

## Requirements

- [x] `simple-retrieval` is a shipped method in the method catalog and listed in
      `GET /v1/research/methods` with a description and when-to-use sentence.
- [x] Its skill document declares no plan requirement and no works/date controls
      (it honors kinds and `news_mode` only).
- [x] The method is recognized by the method-shape and suggestion plumbing without
      changing the existing three methods' behaviour.
- [x] Unit tests for catalog loading and method summary; no paid API call in any test.
- [x] `make verify` green.

## Verification

- `make verify` green (twice: before S2, S3 and S4; all green in a clean shell after clearing leaked `TRIBUTARY_*` env vars).
- Definition of done: `planning/checklists/definition-of-done.md`.
- security: not applicable (no auth, untrusted input, secrets or irreversible change).
- observability: Nothing to observe — catalog and mapping change only; no new long-running path or log line.
- Docs: `docs/src/content/docs/reference/method-documents.md` and `configuration.md` updated from three to four shipped methods.
- OpenAPI: no HTTP routes changed.

## Files Modified

- `backend/skills/examples/simple-retrieval.md`
- `backend/skills/load_test.go`, `backend/skills/requirements_test.go`, `backend/skills/sections_test.go`
- `backend/research/method_shape.go`, `backend/research/method_shape_test.go`
- `backend/research/suggestions.go`, `backend/research/suggestions_test.go`
- `backend/research/method_summaries_test.go`
- `backend/stack/research_service.go`, `backend/stack/research_methods_test.go`
- `docs/src/content/docs/reference/method-documents.md`, `docs/src/content/docs/reference/configuration.md`
- `frontend/src/lib/method-label.ts`
- `planning/v0-beta/phases/INDEX.md`

## Learnings

- The shipped catalog is embedded (`backend/skills/examples/*.md`); adding a file updates `catalog.List()` and therefore `GET /v1/research/methods` once `NewResearchService` reads the catalog. Tests that pin `EmbeddedCount()` and iterate the shipped names must all be updated together.
- A method's declaration is entirely front matter: omitting `works` and `requires` gives no works control and no date requirement, which is what Simple Retrieval needs.
- The suggestion prompt switch accepts `simple-retrieval`, but `suggestionMethods` deliberately stays at three until T17 adds the prompt file and migration.
- The shell may retain `TRIBUTARY_*` env vars from earlier operator sessions; clear them before running `make verify` or CLI tests can read them and fail.

## Manual test

Nothing to test — this task only changes the method catalog and metadata; the method's catalog entry is visible via `GET /v1/research/methods` once a server is running, but a live invocation needs the pipeline added in the following task.

## Notes

- Part of the new F04 Simple Retrieval feature; see `planning/v0-beta/intents/F04.md`.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-17
**Codebase snapshot:** T13 closed on the task branch `v0b-F04-T14-simple-retrieval-method-catalog` (merged `origin/main` at `87faa1c3`). `backend/skills/examples/*.md` embeds three method docs (build-a-timeline, compare-sources, literature-review), loaded by `skills.Load` and embedded in the binary. `stack.NewResearchService` lists method names from the catalog. `research.Service.MethodSummaries` emits `name`, `description`, `when_to_use`, optional `works_mode`, `needs_range`, `requirement` from front matter. `research.shapeFor` gives `compare-sources` (work sections, every work read), `build-a-timeline` (period sections), and defaults everyone else to `sub_question` sections. `research.suggestions` switches on three slugs (`literature-review`, `compare-sources`, `build-a-timeline`), has `suggestionMethods` (three) and `EnsurePool` fills missing pools; `IsSuggestionMethod` is not exposed. Frontend `METHOD_ORDER` and `METHOD_HUES` are in `frontend/src/lib/method-label.ts`; its comment says "three shipped methods", so update the comment to four.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F04 (stage-local id)
**Task:** T14
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Add the fourth shipped method `simple-retrieval` as a catalog entry and wire its slug through method-shape and suggestion plumbing without touching the three existing methods' behaviour. The catalog is the source of truth for `GET /v1/research/methods` (via `stack.NewResearchService` reading `catalog.List()`, which sorts by name) and the UI's method list; the UI's own order is `METHOD_ORDER`, which T18 changes.

The skill document declares no `requires` block and no `works` mode (no "Include specific sources" works control, no date range). It has Plan, Harvest and Write headings so `skills.Sections` has instructions for every stage, but its body describes the direct retrieval flow for T15 (no plan card, no review). The method's prose must not name a plan or review step as a required stage; keep it short and generic (no private corpus specifics). The description and when_to_use sentences feed `GET /v1/research/methods`.

Key files:
- `backend/skills/examples/simple-retrieval.md` (new)
- `backend/research/method_shape.go`, `backend/research/method_shape_test.go`
- `backend/research/suggestions.go` (constant + switch arm only; T17 adds the prompt and pool wiring)
- `backend/skills/load_test.go`, `backend/skills/requirements_test.go`, `backend/skills/sections_test.go`, `backend/research/method_summaries_test.go`
- `backend/stack/research_service.go` (fallback slice; `catalog.List()` already supersedes it when embedded files load)
- `frontend/src/lib/method-label.ts` comment only in T14 (order/hue tokens are T18)

Invariants:
- No test calls a paid API; unit tests use fakes.
- Do not change existing three methods' behaviour, requirements, shapes, or prompts.
- No private-term specifics in tracked files (`scripts/check-private-terms.sh`).
- Follow `go.mdc` (table-driven tests, `t.Run`) and `comments.mdc` (doc comment starts with identifier, no narration).

### Steps

1. Add `backend/skills/examples/simple-retrieval.md` with front matter:
   - `name: simple-retrieval`
   - `description:` one sentence a person can scan, e.g. "Find the books and articles that best answer a question, with a short explanation for each."
   - `when_to_use:` e.g. "A reader wants the most relevant works on a topic quickly, without a multi-stage research plan."
   - no `works`, no `requires`, no `glossary`.
   - body with `## Plan` (note no plan is drafted for this method; keep the stage instruction for the shared planner), `## Harvest` (retrieve the strongest matching works and passages from the query; keep only works whose passages answer the question), `## Write` (one short paragraph per kept work explaining how or why it answers the question, with citations).
   → verify: `skills.Load(nil)` loads `simple-retrieval` with non-empty body/description/when_to_use and empty `Requires` and `WorksMode`.
2. Update tests that assert the shipped catalog count and membership:
   - `backend/skills/load_test.go`: `TestLoadEmbeddedExamples` now expects four embedded methods including `simple-retrieval`; `TestLogLoadedCountsSources` expects `"embedded":4`.
   - `backend/skills/requirements_test.go`: add assertion that `simple-retrieval` has no requirement (`Requires.Empty()`) and `WorksMode == ""`.
   - `backend/skills/sections_test.go`: add `simple-retrieval` to `TestABodyOnlyShippedMethodStillSplits` loop (asserts Plan/Write sections non-empty).
   → verify: `go -C backend test ./skills/` fails before the example file exists and passes after step 1.
3. Update `frontend/src/lib/method-label.ts` doc comments from "three shipped methods" to "four shipped methods" (no behaviour change yet; T18 changes `METHOD_ORDER`/`METHOD_HUES`).
   → verify: no test change needed; `make verify` stays green.
4. Update `backend/research/method_shape.go`: add `methodSimpleRetrieval = "simple-retrieval"` constant (or in `suggestions.go` with the other method constants; put it in `method_shape.go` near `shapeFor` and reuse in `suggestions.go` — one constant per package). `shapeFor` for `simple-retrieval` returns default `methodShape{sectionKey: sectionKindSubQuestion}` (explicit case so the test names it). Existing three unchanged.
   → verify: `go -C backend test ./research/ -run TestShapeFor` passes with a new case for `methodSimpleRetrieval`.
5. Update `backend/research/suggestions.go` switch `suggestionPromptFile`: add `case methodSimpleRetrieval: return simpleSuggestionsPrompt, nil` where `simpleSuggestionsPrompt = "research_suggestions_simple.prompt"`; keep the existing three branches unchanged. Do not add the prompt file or `suggestionMethods` entry yet (T17). Ensure `GenerateSuggestions` for unknown methods still errors with the same message.
   → verify: `go -C backend test ./research/` compiles and existing suggestion tests pass; add a small test that `suggestionPromptFile(methodSimpleRetrieval)` returns the prompt file name and an unknown method errors.
6. Update `backend/research/method_summaries_test.go` (and/or add a new test) so `TestMethodSummariesCarryTheDeclaration` includes `simple-retrieval` in `MethodNames` and asserts it carries `description` and `when_to_use` and no `works_mode`, `needs_range`, or `requirement`. Because `Service.MethodSummaries` iterates `MethodNames`, include `simple-retrieval` in the fixture slice; also add a test that a `Service` built from `skills.Load(nil)` has `MethodNames` containing `simple-retrieval` when stack wires it (or extend the existing `TestNewResearchServiceRefusesABadMethodDirectory` stack test to assert `catalog.List()` includes it).
   → verify: `go -C backend test ./research/ ./skills/ ./stack/` passes.
7. Update `backend/stack/research_service.go` fallback `methods := []string{...}` list to include `simple-retrieval` (ordering by name from catalog already includes it; keep fallback consistent for when catalog is empty).
   → verify: `go -C backend test ./stack/` passes.
8. Check docs pages that state three methods (`docs/src/content/docs/reference/method-documents.md`, `configuration.md`) and update them to four (or defer docs to T19? — task requires `make verify` and docs are part of repo facts; update the shipped-methods list and "three" wording now so no page states a false fact).
   → verify: `make verify` green.

### Tests to add

- `backend/skills/load_test.go`: shipped catalog includes `simple-retrieval`; count 4.
- `backend/skills/requirements_test.go`: `simple-retrieval` declares no requirement and no works mode; description/when_to_use non-empty.
- `backend/skills/sections_test.go`: `simple-retrieval` has non-empty Plan and Write sections.
- `backend/research/method_shape_test.go`: `shapeFor(methodSimpleRetrieval)` returns `sub_question` and not `everyWorkRead`.
- `backend/research/suggestions_test.go` (or `suggestions_method_test.go`): `suggestionPromptFile` accepts `simple-retrieval` and returns `research_suggestions_simple.prompt`; an unknown method still errors.
- `backend/research/method_summaries_test.go`: `MethodSummaries` for `simple-retrieval` includes `name`, `description`, `when_to_use`, and omits `works_mode`/`requirement`/`needs_range`.

### Commit subjects

1. `V0B F04 T14 S1 Add the simple-retrieval method document to the catalog.`
2. `V0B F04 T14 S2 Recognise simple-retrieval in the method shape and suggestion plumbing.`
3. `V0B F04 T14 S3 Summarise the simple-retrieval method and update the shipped-method docs.`

### Verify commands

- `make verify`

### Risks / pitfalls

- Existing tests pin the embedded count at 3 and iterate the three names; update all of them together or `make verify` fails.
- `skills.Load` sorts by name; `catalog.List()` order is alphabetical, not `METHOD_ORDER`; UI ordering is separate (T18).
- Do not add `simple-retrieval` to `suggestionMethods`/`EnsurePool` in this task; `EnsurePool` tests expect 2 fillable methods when Works is nil (compare excluded), and T17 changes the suggestion pipeline with the prompt and migration. However, adding `simple-retrieval` to `suggestions.go` switch is harmless since no prompt exists yet; only call it if `GenerateSuggestions` is invoked for it, which T17 covers. If a test calls `EnsurePool` and the new method is in `suggestionMethods`, it would fail without `research_suggestions_simple.prompt`; so keep `suggestionMethods` at three in T14.
- `suggestionPromptFile` returning a missing prompt file is fine at this stage because no code calls it until T17; do not add a test that reads the prompt until T17.

### Pause points

- none

### Out of scope

- Running the method's pipeline (T15), follow-up handling (T16), suggestion prompt/pool and migration (T17), UI order/hue/panel/rendering (T18), proof (T19).

## Commits

| S | Subject | SHA |
| --- | --- | --- |
| 1 | `V0B F04 T14 S1 Record the F03 close-out and the Simple Retrieval plan.` | 1f62c499 |
| 2 | `V0B F04 T14 S2 Add the simple-retrieval method document to the catalog.` | 77eb1ae3 |
| 3 | `V0B F04 T14 S3 Recognise simple-retrieval in the method shape and suggestion plumbing.` | 1a26c803 |
| 4 | `V0B F04 T14 S4 Document the four shipped methods.` | 11b7b298 |
| 5 | `V0B F04 T14 S5 Record close-out for the simple-retrieval catalog entry.` | — |
