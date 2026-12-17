# T15 — Run direct retrieval, the light judge and the cited answer

**Status**: Done
**Feature**: F04
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T14
**Next**: T16
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a question in `simple-retrieval` skips the plan card and review loop; the
first response retrieves the matching works, a light judge drops candidates whose
passages do not answer the question, and one structured generation call writes the
intro and per-work paragraphs with verified citations.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-17 | created | — | Pending | stub from the confirmed F04 intent | |
| 2026-12-17 | planned | Pending | Planned | execution plan filled on v0b-F04-T15-simple-retrieval-pipeline | |
| 2026-12-17 | started | Planned | InProgress | execution began on the task branch | |
| 2026-12-17 | completed | InProgress | Done | all acceptance criteria met; verify green; isolated ParadeDB integration pass | |

## Requirements

- [x] The simple-retrieval run retrieves works and keeps at most five per kind
      (Books, Articles) after the judge filters weak or irrelevant candidates.
- [x] A light judge evaluates the query and candidate passages and rejects candidates
      that do not actually answer the question; an empty judge result returns a
      "corpus does not cover this" response with no list.
- [x] One structured generation call produces a short how/why paragraph per kept
      work, with citations in the existing format verified against the passages.
- [x] Scope ceiling (kinds, `news_mode`) is honored; usage and spend are recorded in
      the same ledger and subject budgets.
- [x] The existing three methods' plan/review flow is unchanged.
- [x] Integration test against an isolated ParadeDB with fake models for the full
      payload; no paid API call in any test.
- [x] `make verify` green.

## Learnings

- The direct `planning` → `done` edge is gated on `method == simple-retrieval`, so the other three methods keep their plan/review loop untouched.
- The engine's budget-exhausted `BudgetRoute` would send a direct method to `writing`, which no transition allows; guard `directDone` before routing on budget.
- `search.Search` validates `Limit <= 20` unless `MaxPerDocument` is set; candidate retrieval keeps `Limit` at 20 and dedupes by document and title before judging.
- Under the execution environment, `TestSimpleRetrievalPath` needs an ephemeral ParadeDB on a non-default port; the live local stack database must not be touched.

## Verification

- `make verify` green (lint-comments, golangci-lint, go test ./..., web lint/build, fixture-term and private-term scans).
- `TEST_DATABASE_URL=postgres://tributary:tributary@127.0.0.1:55432/test_evals?sslmode=disable go -C backend test -tags integration ./research/ -run TestSimpleRetrievalPath -count=1` passed against a fresh ephemeral `paradedb` container (removed after the run).
- Definition of done: `planning/checklists/definition-of-done.md`.
- security: not applicable (no auth, secrets, or new endpoints; adds direct model calls scoped to the job owner's usage recorder).
- observability: the existing engine trace/usage recorder wraps the planning step; spend and evidence are recorded the same as any method.

## Files Modified

- `backend/research/state.go`, `backend/research/state_test.go`
- `backend/research/engine.go`, `backend/research/engine_test.go`
- `backend/research/service.go`
- `backend/research/simple.go`
- `backend/research/simple_test.go`
- `backend/research/simple_integration_test.go`
- `backend/prompts/research_judge_simple.prompt`
- `backend/prompts/research_write_simple.prompt`
- `planning/v0-beta/phases/INDEX.md`, this task file

## Manual test

Nothing to test — the method is callable via the existing research start path, but end-to-end UI/list rendering arrives in T18; the unit and integration tests prove the direct pipeline.

## Notes

- Payload has an intro plus Books and/or Articles lists; each entry carries a title
  link, explanation, and citations.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-17
**Codebase snapshot:** F04 T14 closed on `v0b-F04-T15-simple-retrieval-pipeline` (`f794c5a7`, which is T14's close-out commit). `simple-retrieval` is already in the embedded catalog (`backend/skills/examples/simple-retrieval.md`), `shapeFor` returns `sub_question`, and `suggestionPromptFile` already maps it to `research_suggestions_simple.prompt` (the file itself is T17). The engine (`backend/research/engine.go`) owns one `Step` per state and calls `Allowed` before committing a transition. `Transitions` in `state.go` has no edge from `planning` to `done`. `store.ResearchJob` and `report.Report` already carry the per-work block and source types (`report.Section` with `Kind`, `report.Block` with `Text`/`Footnotes`, `report.Source` with `DocumentID`, `DeepLink`, `SourceLink`, `Locator`). `Service.start` always calls `RunJob(ctx, "planner", job.ID)` and expects `AwaitingReview` or an error.

**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F04 (stage-local id)
**Task:** T15
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Goal: a `simple-retrieval` question skips the plan card, approval, harvest and review loop and returns the answer on the first response. The planning step dispatches on `job.Method`; for `simple-retrieval` it runs the direct pipeline: retrieve works within the job's scope, run a light judge over the candidate passages, emit a single structured generation for the intro and per-work paragraphs, verify citations with the existing `citer`/`placeMarkers`/`rewriteIDs` helpers, store the report and its `research_report` conversation turn, and transition `planning` → `done`.

Key decisions that bind T16 and later tasks:
- **Transition:** add `DirectOnly bool` to `research.Transition` and `{From: Planning, To: Done, DirectOnly: true}` to `Transitions`. Change `Allowed` to also take `method` (or add `AllowedFor(method, from, to, reviewRounds, followUp)` and keep `Allowed` calling it with `""`). `DirectOnly` edges are allowed only when `method == simpleRetrievalMethod`. Existing callers (`engine.go` and tests) use the method-aware form; `Allowed` remains as a wrapper so existing tests stay truthful.
- **Dispatch:** in `Service.planStep`, if `job.Method == simpleRetrievalMethod`, call `s.simpleRetrievalStep(ctx, job)` and return its `StepResult`. `simpleRetrievalStep` returns `StepResult{Next: Done, EvidenceDelta: len(keptRows)}`. All `simple-retrieval` logic lives in a new `backend/research/simple.go`.
- **Retrieval:** `search.SearchRequest{Query: job.Question, ProseOnly: true, Limit: simpleCandidateLimit, Kinds: effectiveKinds(job.Scope), ExcludeNews: newsExcluded(job.Scope), NewsOnly: newsOnly(job.Scope), PublishedAfter: job.Scope.PublishedAfter, PublishedBefore: job.Scope.PublishedBefore}` through `s.Harvest.Retriever`. `effectiveKinds` intersects `job.Scope.Kinds` with the simple-retrieval output kinds (`article`, `book`); when `job.Scope.Kinds` is empty (tests that skip `SetScope`) it uses `[]string{"article", "book"}`. `Limit` must be within `search.Validate`'s `maxAPIResults` (20); collisions per document are fine because we group hits by document and keep the strongest passage.
- **Judge:** one `model.GenerateRequest` with `Role: model.RoleUtility`, `ReasoningEffort: model.ReasoningEffortLow`, `AllowShort: true`, prompt file `backend/prompts/research_judge_simple.prompt` with front matter `version: v1`. The response JSON is `{"keep": [{"chunk_id": <int64>, "why": "..."}]}`. The judge may only name chunk ids from the supplied candidates; any work with no accepted candidate is dropped. After filtering, cap kept works to `simpleMaxPerKind` (5) per kind (`book`, `article`), preferring the highest `Score` order.
- **Writing:** one `GenerateRequest` with `Role: model.RoleChat`, `AllowShort: true`, `MaxTokens: writeTokens(len(prompt))`, prompt file `backend/prompts/research_write_simple.prompt` with front matter `version: v1`. Response JSON: `{"intro": "...[id]...", "works": [{"chunk_id": <int64>, "text": "...[id]..."}]}`. The cited chunk id identifies the kept work. `placeMarkers` + `rewriteIDs` verify every marker against the kept evidence rows and number footnotes in order. An unknown marker is deleted. A kept work whose paragraph has no valid citation after verification is dropped from the answer. The intro is stored as `report.Report.Summary`.
- **Empty result:** if the judge keeps no work, or the writer returns no citable paragraph, write a report with `Summary: "The corpus does not cover this question."`, no sections, no sources, and transition to `done`.
- **Persistence:** call `s.Writer.Store.SaveReport(ctx, job.ID, 1, rep, writeVersion, "")`, then `s.reportTurn(ctx, job, rep)`. No `research_plan` or `research_progress` turn is written; the only conversation turn for the job is the `research_report` (T16 will add follow-up context and separate turns).
- **Payload shape:** reuse `reportPayload` unchanged so T18 renders the answer from the existing payload. Each kept work is a `report.Section{ID: title, Title: title, Kind: "work", Blocks: []}` where ID/Title use the work's title and the single block carries the explanation with verified footnote markers. `reportPayload.Sections` and `Method: simpleRetrievalMethod` are enough for T18 to group into Books and Articles by looking up the citation kind; T18 may add a kind field if needed, but T15 does not change the payload struct.
- **Scope/usage:** `Kinds`, `ExcludeNews`/`NewsOnly`, and date bounds come from `job.Scope`; the engine already wraps the step with `usage.WithRecorder(model.WithSubject(stepCtx, job.Owner), calls)` and commits `SpendDelta` through `FinishResearchJob`, so no extra ledger code is needed. A step error fails the job as with any other step.
- **Tracing:** optional but cheap: record a `planning` trace event with candidates/kept counts when `s.Trace` is set.

Key files:
- `backend/research/state.go`, `backend/research/engine.go`
- `backend/research/service.go` (`planStep` dispatch; `ensureStep` unchanged)
- `backend/research/simple.go` (new: `simpleRetrievalStep`, retrieval, judge, writer, assembly)
- `backend/research/conversation.go` (only if a payload helper is needed; expected unchanged)
- `backend/prompts/research_judge_simple.prompt` (new), `backend/prompts/research_write_simple.prompt` (new)
- `backend/research/state_test.go`, `backend/research/engine_test.go`, `backend/research/simple_test.go` (new)
- `backend/research/simple_integration_test.go` (new, `//go:build integration`)
- `planning/v0-beta/phases/INDEX.md`, this task file

Invariants:
- No paid API calls in any test; test doubles are `scriptModel`/`fakeRetriever`/`scriptedSimpleModel` and the integration test uses `seedCorpus` with fake embeddings.
- Existing three methods' transitions and flow are untouched.
- No private-term specifics; no comment inside function bodies (`comments.mdc`); a doc comment starts with the identifier.

### Steps

1. **Failing state/engine test.** Add tests for the method-aware transition:
   - `backend/research/state_test.go`: `AllowedFor(simpleRetrievalMethod, Planning, Done, 0, false)` is nil; `AllowedFor("literature-review", Planning, Done, 0, false)` is `ErrTransition`; existing `Allowed` matrix still passes.
   - `backend/research/engine_test.go`: a job with method `simple-retrieval` whose `Planning` step returns `Next: Done` commits `done` once (events=1, effects=1).
   → verify: `go -C backend test ./research/ -run 'TestAllowed|TestEngine'` fails before the state change.
2. **Add the transition and method-aware check.** In `state.go` add `DirectOnly bool` to `Transition`, add `{From: Planning, To: Done, DirectOnly: true}` to `Transitions`, implement `AllowedFor(method string, from, to State, reviewRounds int, followUp bool) error` (a `DirectOnly` edge is refused unless `method == simpleRetrievalMethod`), keep `Allowed` as a wrapper calling `AllowedFor("", ...)`; update `engine.go` to call `AllowedFor(job.Method, ...)`.
   → verify: step 1 tests pass; `go -C backend test ./research/` passes.
3. **Prompts and pipeline tests (failing first).** Create `backend/research/simple_test.go` covering, with a scripted fake model and `fakeRetriever`:
   - happy path: two candidate works (one book, one article), judge keeps both, writer returns intro and one paragraph per work with `[chunk_id]` markers; assert two sections with verified footnotes, `Summary`, sources in citation order, `Next == Done`, no `research_plan` turn, one `research_report` turn, and scope `Kinds`/`ExcludeNews`/`NewsOnly`/dates forwarded to the retriever request.
   - judge drops a candidate: only the kept work appears in sections and citations; the rejected work is never rendered.
   - empty judge: `{"keep": []}` yields summary `"The corpus does not cover this question."`, zero sections and zero sources.
   - per-kind cap: seven article hits + six book hits after judge keep at most five `article` and five `book` sections.
   - unknown citation marker in generated prose is removed and a paragraph with no valid marker is dropped.
   - existing-method guard: `simple-retrieval` pipeline never runs for `literature-review` (`planStep` still calls `DraftPlanScoped`).
   → verify: `go -C backend test ./research/ -run TestSimple` fails before implementation.
4. **Implement the pipeline.** Add the two prompt files with `metadata.version: v1`. Implement `simple.go`:
   - `simpleRetrievalStep(ctx, job) (StepResult, error)`: validate `Retriever`/`Model`/`Writer.Store`, build the request, call `Search`, group hits by `DocumentID` keeping the first/highest-score hit and its chunk id, dedupe by title, call `judgeSimpleCandidates`, cap, call `writeSimpleAnswer`, build `report.Report`, save, write report turn, return `StepResult{Next: Done}`.
   - judge helper parses `{"keep":[{"chunk_id":...}]}`, accepts only supplied ids, and errors on an invalid response.
   - writer helper builds the evidence block from kept `search.Hit` values (id/title/kind/provenance/passage), parses `{"intro":..., "works":[...]}`, verifies every marker through `newCiter`/`placeMarkers`, and drops uncited work paragraphs.
   - wire `Service.planStep` to call `simpleRetrievalStep` when `job.Method == simpleRetrievalMethod`, before `s.Model == nil` guard or after (keep nil-model error consistent).
   → verify: `go -C backend test ./research/` passes; `go -C backend test ./...` compiles.
5. **Integration test (isolated ParadeDB).** Add `backend/research/simple_integration_test.go` (`//go:build integration`): build a `Service` on `openResearchDB(t)` with `seedCorpus(t, st)`, `MethodNames: []string{"simple-retrieval"}`, `Conversations: st`, `Writer.Store: st`; script the fake model (judge then writer) to cite the seeded sample's real chunk id from the prompt; call `svc.Start(ctx, owner, &conv.ConversationID, true, "What does the sample book say about its subject?", "simple-retrieval")`; assert `view.State == "done"` on the first call, `LatestReport` has summary/sections/sources with `ChunkID`/`DocumentID`/`DeepLink`, the conversation's only research turn is `research_report` with citations, and `usage_events`/job spend reflect the fake calls' zero cost; add a follow-up assertion that `StartFollowUp` on the parent runs the same direct path and reaches `done` (T16 context comes next, so keep this to "runs and records a second report turn" or leave to T16).
   → verify: `make test-integration` (requires the local test ParadeDB; if unavailable, `go -C backend test -tags integration ./research/ -run TestSimpleRetrievalPath` against the local test DB).
6. **Close-out:** update `planning/v0-beta/phases/INDEX.md` T15 status to `✅` only in `/task-3-complete`; leave `InProgress` in `/task-2-execute`.
   → verify: `make verify` green.

### Tests to add
- `state_test.go`: `TestAllowedForDirectMethod` (simple-retrieval may plan→done; other methods may not).
- `engine_test.go`: `TestSimpleRetrievalCompletesInOneStep`.
- `simple_test.go`: `TestSimpleRetrievalJudgeAndWrite`, `TestSimpleRetrievalDropsRejectedWork`, `TestSimpleRetrievalEmptyJudge`, `TestSimpleRetrievalCapsPerKind`, `TestSimpleRetrievalDropsUnverifiedMarkers`, `TestSimpleRetrievalScopeReachesSearch`.
- `simple_integration_test.go`: `TestSimpleRetrievalPath` (fake models, real ParadeDB corpus seed).

### Commit subjects
1. `V0B F04 T15 S1 Allow the direct-answer method to finish from planning.`
2. `V0B F04 T15 S2 Add the simple-retrieval judge and answer prompts.`
3. `V0B F04 T15 S3 Run direct retrieval, judging and cited answer for simple retrieval.`
4. `V0B F04 T15 S4 Prove simple retrieval on an isolated corpus.`
5. `V0B F04 T15 S5 Record close-out for the simple-retrieval pipeline.`

### Verify commands
- `make verify`
- `make test-integration` (for the integration test)

### Risks / pitfalls
- `Search` caps `Limit` at 20 without `MaxPerDocument` (and at 60 with it); keep `Limit` ≤ 20 or set `MaxPerDocument: search.MaxPerDocumentUnlimited` for a larger window.
- `Hit.Passage` is populated by `Search`; do not call `Expand` for every hit unless needed.
- `Writer.Store` is the Postgres store; in unit tests supply a report/evidence double or use a small in-memory store implementing `ReportStore`.
- `reportPayload` serialises `sections[].identity_kind` as `kind` and T18 expects Books/Articles grouping; keep `Kind: "work"` on each section and the title as both `Identity` and `Title`.
- Do not call `planTurn` or `progressTurn` on this path; the first response is the answer.
- `Allowed` must remain compatible for existing callers/tests; only `engine.go` needs the method-aware variant.

### Pause points
- none

### Out of scope
- Follow-up prior-context threading (T16), suggestion prompt file and migration (T17), UI order/hue/panel/rendering (T18), F04 proof (T19).

## Commits

| S | Subject | SHA |
| --- | --- | --- |
| 1 | `V0B F04 T15 S1 Allow the direct-answer method to finish from planning.` | 2fe6c6c1 |
| 2 | `V0B F04 T15 S2 Add the simple-retrieval judge and answer prompts.` | 744e8c1d |
| 3 | `V0B F04 T15 S3 Run direct retrieval, judging and cited answer for simple retrieval.` | 311dc46b |
| 4 | `V0B F04 T15 S4 Prove simple retrieval on an isolated corpus.` | 41101b00 |
| 5 | `V0B F04 T15 S5 Record close-out for the simple-retrieval pipeline.` | — |
