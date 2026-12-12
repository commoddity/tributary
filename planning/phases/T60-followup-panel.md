# T60 — Follow-up panel and clarification

**Status**: Done
**Feature**: F10
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T59
**Next**: T61
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: report → clarification → cited answer. After a report the composer is
replaced by a **Follow-up** panel: the typed question goes to the selected action,
Clarification is the default, and a plain Enter sends to it. A clarification reads
the report's stored citations, searches only the documents those citations came from,
answers with verified citations, and streams into the thread as a `chat` turn.

This task also deletes the deprecated chat path, because it is what clarification
replaces. `backend/chat`, `POST /v1/chat`, the client send path and ADR 0017's
contract all go in the same slice, so the product never keeps a second uncited
answer path alive beside the cited one.

Research further appears on the panel in this task but still starts a research job
through the existing checkpoint path. T61 removes the checkpoint; shipping a visible
control that does nothing would be the failure this feature exists to fix.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-11 | created | — | Pending | Panel and clarification, with the chat path removed | |
| 2026-12-11 | planned | Pending | Planned | Rename-and-delete plan; reuses existing store writes and SSE writer | |
| 2026-12-11 | started | Planned | InProgress | Package rename, then the answerer, route, panel and docs | operator |
| 2026-12-11 | completed | InProgress | Done | Clarification live; chat deleted; verify green | operator |

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-11
**Codebase snapshot:** `b0b5666` on `T60-followup-panel` (S1 commits the planning split)
**Feature:** F10
**Behavior change:** yes
**Irreversible:** no

### Context for executor

The product has one uncited answer path, `backend/chat`, kept alive only until the
report-scoped clarification replaces it. This task replaces it and deletes it in the
same slice.

**Diff size is the constraint.** Prefer `git mv` and deletion over new files. The
verifier machinery (`Passage`, `Verify`, `ParseCitations`, `denseCitations`,
`RepairCitationForm`, `AttributionIssues`, `UngroundedSpecifics`, `Assemble`,
`InitialRetrieve`) already exists, is well tested, and is imported by `backend/evals`.
It moves unchanged; only the engine is deleted.

Binding choices (a later task copies only what it must obey):

- **`backend/chat` is renamed to `backend/clarify` with `git mv`.** History follows;
  package name and imports change, bodies do not.
- **The answer is verified before any token leaves.** `clarify.Answer` returns a
  finished, renumbered answer; the handler then emits `status`, `token` chunks,
  `citation` events, `done`. This deletes the mid-stream marker-holding state
  (`streamState`, `offsetStreamingToken`, `markerPattern`, `markerTail`) that only
  existed to renumber markers as they streamed. Verified-before-stream is also what
  `planning/FUTURE.md` asked for on the old path.
- **The report's cited works come from `LatestReport`**, not a new query and not the
  HTTP report payload: `report.Source` carries `ChunkID` and `DocumentID`, while
  `ReportView.Sources` carries neither.
- **There is no tool loop and no query-rewriting step.** A clarification is one
  search confined to the cited documents plus one generation. `understand.go`,
  `MergeFilters`, `RunTool`, `ToolBudget` are deleted with the package's engine.
- **Persistence is reused, not written.** `BeginChatTurn` reserves the user turn and
  the assistant row; `SaveAssistantMessage` fills it with citations. No new store
  method, no migration, no message kind.
- **Metering reuses `usage.KindQuick` and `daily_quick`.** No migration, no admin
  field, no auth-server override key.
- **The grounded eval baseline keeps its name and key** and is re-pointed at
  corpus retrieval + `clarify.Answer`.
- **`chat.*` config keys stay** (`chat.context_budget_tokens`, `chat.min_passages`);
  only the docs change.

### Steps

1. **Move and prune the package.** `git mv backend/chat backend/clarify`; in every
   moved file replace `package chat` with `package clarify` and `backend/chat` import
   paths with `backend/clarify`. Delete `understand.go`, `understand_test.go`,
   `rewrite_test.go`, `engine_test.go`, and `doc.go`'s deprecated note (rewrite it as
   the package contract). Delete the tool half of `retrieve.go` (`ToolBudget`,
   `RunTool`, `ToolSearch`/`ToolExpand` use) and its `retrieve_test.go` case.
   → verify: `cd backend && go build ./clarify/` succeeds and `go test ./clarify/` passes.

2. **Replace the engine with the answerer (failing test first).** Add
   `backend/clarify/answer_test.go` asserting: a cited answer is renumbered so the
   first cited passage is `[1]`; an answer with no surviving citation becomes
   `NotCoveredAnswer`; no passages yields `NotCoveredAnswer` without a model call.
   Run it, see it fail for a missing `Answer`. Then rewrite `engine.go` as
   `answer.go`: `Answer(ctx, Deps, question, passages) (Result, error)` doing
   generate → `RepairCitationForm` → `Verify` → `denseCitations`, plus
   `formatPassages`/`passageLabel` moved unchanged.
   → verify: the new tests pass; `go test ./clarify/` green.

3. **Add the corpus answerer for the eval baseline (failing test first).** A test
   asserting `CorpusAnswer` searches the whole corpus (no `DocumentIDs`), assembles
   passages and returns an answer with citations. Then add
   `CorpusAnswer(ctx, Deps, question) (Result, error)` in `answer.go`: one
   `Search` with `ProseOnly`, `InitialRetrieve` budgeted through the existing
   `reading.Budget` helper, then `Answer`. No rewrites, no filters.
   → verify: the test passes and `go test ./evals/ ./clarify/` compiles.

4. **Add the clarify prompt.** `backend/prompts/clarify_answer.prompt`, v1, seeded
   from `chat_answer.prompt` with the report-evidence rules and the "one question,
   not a report" shape; register its version in
   `backend/prompts/prompts_test.go`; delete `chat_answer.prompt` and
   `chat_understand.prompt` and their version assertions.
   → verify: `go test ./prompts/` green.

5. **Move the conversation routes off the chat handler.** In
   `backend/api/conversations.go` replace `chatHandler`'s receiver and
   `h.deps.Store`/`h.deps.Policy` with a `conversationsHandler` carrying
   `ConversationDeps{Store, Policy, Log}`, and rename `chatReject` to
   `reject`. Delete `backend/api/chat.go` and its tests
   (`chat_test.go`, `chat_emit_test.go`, `chat_integration_test.go`,
   `limits_test.go`'s chat cases). Update `server.Deps.Chat` to
   `Conversations *api.ConversationDeps` and mount the four routes from it.
   → verify: `go build ./...` succeeds; `go test ./api/ ./server/` green.

6. **Add `POST /v1/research/{id}/clarify` (failing test first).** A handler test
   asserting: another owner gets 404; an empty question gets 400; a valid request
   writes one user turn and one assistant turn with citation rows and emits
   `token` then `done`; no research job is created. Then implement it in
   `backend/api/research.go`: parse `{question}`, load the report through a
   `Clarify` method on the research runner, `BeginChatTurn`, gather, answer, emit,
   cancel-safe save. Add `Clarify` to `research.Service` in `backend/research/service.go`
   reusing `own`, `LatestReport`, `clarify.Gather` and the job's context budget.
   → verify: the handler test passes.

7. **OpenAPI, routes and permissions.** Add the route to `backend/openapi.yaml`,
   delete `/v1/chat` from it, register it in `backend/cmd/tributary/routes_test.go`
   and `backend/api/openapi_test.go`, and drop `POST /v1/chat` from
   `backend/api/docs_test.go`'s needles.
   → verify: `go test ./cmd/tributary/ ./api/ -run 'TestRoutes|TestDocs'` green.

8. **Wire it up in `main`.** Point the stack at `clarify.Deps`, pass
   `ConversationDeps`, and give the research service its clarify deps. Delete the
   `chatEng` construction.
   → verify: `make verify` green.

9. **Frontend (failing component test first).** Test: after a report the composer
   area renders the two actions with Clarification selected, and typing + Enter
   calls the clarify endpoint. Then: rename `useChat.ts` to `useConversation.ts`
   deleting `send`, `applyEvent` and the `postChat` import; add `clarifyResearch` to
   `lib/research.ts` streaming the existing event vocabulary; delete `postChat` and
   `PostChatInput` from `lib/api.ts` and `postChat.test.ts`; delete `ask()` and the
   Filters control from `ChatView.vue`; render the two-action panel above the
   composer when a report is in the thread.
   → verify: `cd frontend && yarn test` green and `yarn build` clean.

10. **Docs and the decision record.** Write
    `docs/src/content/docs/decisions/0033-clarification.md` superseding
    `0017-quick-chat.md`, listing it in `decisions/index.md`; update
    `concepts/research.md` (the route and the panel), `concepts/web-app.md` (no chat
    send; the follow-up panel), `reference/sse.md` (the clarify stream),
    `reference/configuration.md` (`chat.*` keys now bound a clarification) and
    delete the `/v1/chat` entry.
    → verify: `make docs` builds.

### Tests to add

- `clarify/answer_test.go`: renumbering, abstention on no citations, abstention with
  no passages, `CorpusAnswer` searching corpus-wide.
- `clarify/retrieve_test.go`: `Gather` searches only the cited documents, including a
  single one, and never falls back to the corpus.
- `api/research_test.go`: the clarify route's 404, 400, turn writes, citations, and
  "creates no research job".
- `frontend`: the two-action panel and the default action.

### Commit subjects

1. `F10 T60 S2 Rename the chat package to clarify and prune its engine.`
2. `F10 T60 S3 Answer a clarification before streaming it.`
3. `F10 T60 S4 Add the report-scoped clarification route.`
4. `F10 T60 S5 Move conversation reads off the chat handler.`
5. `F10 T60 S6 Delete the chat answer route and its client path.`
6. `F10 T60 S7 Add the follow-up panel with clarification as its default.`
7. `F10 T60 S8 Record the clarification decision and update the docs.`

### Verify commands

- `make verify`

### Risks / pitfalls

- The package rename touches `backend/evals` in several files; `go build ./...` after
  the `git mv` is the cheap way to find every import.
- `ReportView.Sources` has no `DocumentID`; do not read the documents from the HTTP
  payload. Use `LatestReport`.
- `BeginChatTurn` reserves an empty assistant row. A failure between that and the
  save leaves a blank bubble, so the save runs on `context.WithoutCancel` after the
  stream ends, exactly as the deleted handler did.
- Deleting `POST /v1/chat` is an exported-route change; the ADR is part of the task,
  not a follow-up.
- `chat.*` config keys and the `quick` usage kind both survive; only the package,
  route and UI die.

### Pause points

- none. The route deletion is an exported contract change, not an irreversible data
  change, and it is the intent's explicit decision.

### Out of scope

- Research further's no-checkpoint path (T61), and the panel's aiming controls (T62).
- Any web-search code (now F14).

## Requirements

- [x] New `backend/clarify` package with no dependency on `backend/chat`. `Answer(ctx, question, passages)`
  is one generation, verify-against-stored-text, repair, renumber; it abstains when no
  citation survives instead of printing an uncited answer.
- [x] **Move, do not delete**, the machinery `backend/evals` imports: `Passage`,
  `ParseCitations`, `Verify`, `denseCitations`, `RepairCitationForm`, `AttributionIssues`,
  `UngroundedSpecifics`, and the budgeted retrieval helper (`InitialRetrieve` + `Assemble`),
  with their tests. The grounded baseline keeps measuring, so these must survive the package.
- [x] Cited documents come from the report's stored `sources`, not from `research_evidence`: evidence
  holds passages the writer read and did not use.
- [x] A clarification searches **only** the cited documents, even when there is exactly one, with
  no corpus-wide fallback. This is an explicit exception to the harvest's scope rule and the test
  that covers it says so.
- [x] Passages are the report's cited passages (re-expanded) plus search hits from the cited
  documents, deduplicated, within `chat.context_budget_tokens`.
- [x] `POST /v1/research/{id}/clarify` streams `meta`, `status`, `token`, `citation`, `warning`,
  `error`, `done`; `research:run`; another owner gets 404; OpenAPI and the route permission map
  updated.
- [x] The user turn is written server-side and the answer stored as kind `chat` with citation rows,
  numbered from the conversation's highest (`HighestCitationNumber`).
- [x] Metered against `daily_quick` and the monthly cap through `usage.KindQuick`, reserving before
  the call and settling after. A nil limiter leaves it unmetered, as chat did.
- [x] `GET/PATCH/DELETE /v1/conversations` move to `backend/api/conversations.go` with their own deps
  and mount whenever the store exists, so deleting chat does not delete the transcript.
- [x] Deleted with the package: `POST /v1/chat`, `api/chat.go`'s answer handler and stream state,
  `chat_answer.prompt` and `chat_understand.prompt`, `postChat` and `PostChatInput` in the client,
  the `send` path in `useChat`, and their tests. The `chat.*` config keys, `usage.KindQuick` and
  the `quick` usage-event kind stay.
- [x] The frontend store is renamed `useConversation` and no longer sends. Sending lives in the view
  (`askClarification` / `askResearch`), so a separate `useClarify` was not needed; recorded here
  rather than adding a composable with one caller.
- [x] The empty-state suggestion chips move off the deleted `ask()` path; they ask a research question.
- [x] The composer's Filters control and the unvalidated `filters` request field are removed. It
  validates and is never passed to `Start`, so it has never affected a research question; F11's
  T69 reintroduces structured constraints.
- [x] `BaselineGrounded` keeps its name and key and runs through the same answerer with corpus-wide
  retrieval (`Engine.Answer`), so `backend/cli/eval.go` and `backend/evals` kept their call shape.
- [x] ADR `0033` supersedes [0017](../../docs/src/content/docs/decisions/0017-quick-chat.md) and says
  what replaced the route; `decisions/index.md`, `concepts/research.md`, `concepts/web-app.md`,
  `reference/sse.md`, `reference/configuration.md` and `docs_test.go`'s needles are updated.

## Verification

- `make verify` green, plus the live browser spec.
- A test asserts a clarification creates no research job, no plan and no checkpoint.
- A test asserts a clarification citing one work searches that work and never the corpus.
- A test asserts a clarification's citations resolve to stored quotes, the same check a report's
  footnotes get.
- A test asserts `POST /v1/chat` is gone from the mounted router and the spec.

## Verification record

`make verify` green on the branch at `b008344`. `TestRoutesMatchSpec` and `TestRoutePermissions`
both compare the mounted router against the committed spec and the permission map, so the deleted
`POST /v1/chat` is proved absent by their passing with the clarify route registered.

Tests added: `TestPostClarify_sseOrder`, `TestPostClarify_persistsCitations`,
`TestPostClarify_numbersFromTheConversation`, `TestPostClarify_errorsAndGuards`,
`TestPostClarify_missingReportIsAnEvent`, `TestPostClarify_citationCarriesProvenance`,
`TestPostClarify_limitedBeforeStream`, `TestPostClarify_limiterUnavailable`,
`TestPostClarify_settlesUsage`, `TestPostClarify_releasesOnAnswerFailure`,
`TestPostClarify_searchUnaffectedByLimit`, `TestGather_searchesOnlyTheCitedDocuments`,
`TestClarificationPersistence` (integration), and the two frontend cases that a plain submit
clarifies and that Research further starts a job.

Dialectic: the citation contract is shared, not reimplemented. `Verify`, `denseCitations`,
`RepairCitationForm`, `AttributionIssues` and `UngroundedSpecifics` moved to `backend/clarify`
unchanged, so a clarification and a report cannot disagree about what a valid citation is.
Two defects were found and fixed by the tests: the meta event never reached the client, and a
cited passage built from a report source lost its provenance until `hitOf` carried it.


## Notes

- The measured failure to keep in view: "Can you define the term rupture in this context?" after a
  report on that term produced a seven-sub-question plan. Every choice here makes that answer in
  seconds, with no checkpoint.
- The conversation routes live in `api/chat.go` today and are mounted only when `d.Chat != nil`;
  moving them is part of this task, not a follow-up.
- Deleting the package without moving the verifiers breaks `backend/evals` at compile time.
- The panel's action choice is two controls, not a composer-with-a-mode: the costs differ by orders
  of magnitude and the reader chooses before typing.

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Split web search and plan editing out of the feature. | `fda1d60` |
| S2 | Answer a clarification from the report and delete the chat path. | `ecee3f0` |
| S3 | Rename the transcript composable to useConversation. | `c13e1dd` |
| S4 | Record the clarification decision and update the docs. | `df251b5` |
| S5 | Remove the research filters field nothing used. | `b008344` |
| S6 | Refuse a clarification on another owner job. | `6aefa1e` |

