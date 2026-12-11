# T60 — Follow-up panel and clarification

**Status**: Pending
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
the report's stored citations, searches only the documents those citations came
from, answers with verified citations, and streams into the thread as a `chat` turn.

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

## Requirements

- [ ] New `backend/clarify` package with no dependency on `backend/chat`. `Answer(ctx, question, passages)`
  is one generation, verify-against-stored-text, repair, renumber; it abstains when no
  citation survives instead of printing an uncited answer.
- [ ] **Move, do not delete**, the machinery `backend/evals` imports: `Passage`,
  `ParseCitations`, `Verify`, `denseCitations`, `RepairCitationForm`, `AttributionIssues`,
  `UngroundedSpecifics`, and the budgeted retrieval helper (`InitialRetrieve` + `Assemble`),
  with their tests. The grounded baseline keeps measuring, so these must survive the package.
- [ ] Cited documents come from the report's stored `sources`, not from `research_evidence`: evidence
  holds passages the writer read and did not use.
- [ ] A clarification searches **only** the cited documents, even when there is exactly one, with
  no corpus-wide fallback. This is an explicit exception to the harvest's scope rule and the test
  that covers it says so.
- [ ] Passages are the report's cited passages (re-expanded) plus search hits from the cited
  documents, deduplicated, within `chat.context_budget_tokens`.
- [ ] `POST /v1/research/{id}/clarify` streams `meta`, `status`, `token`, `citation`, `warning`,
  `error`, `done`; `research:run`; another owner gets 404; OpenAPI and the route permission map
  updated.
- [ ] The user turn is written server-side and the answer stored as kind `chat` with citation rows,
  numbered from the conversation's highest (`HighestCitationNumber`).
- [ ] Metered against `daily_quick` and the monthly cap through `usage.KindQuick`, reserving before
  the call and settling after. A nil limiter leaves it unmetered, as chat did.
- [ ] `GET/PATCH/DELETE /v1/conversations` move to `backend/api/conversations.go` with their own deps
  and mount whenever the store exists, so deleting chat does not delete the transcript.
- [ ] Deleted with the package: `POST /v1/chat`, `api/chat.go`'s answer handler and stream state,
  `chat_answer.prompt` and `chat_understand.prompt`, `postChat` and `PostChatInput` in the client,
  the `send` path in `useChat`, and their tests. The `chat.*` config keys, `usage.KindQuick` and
  the `quick` usage-event kind stay.
- [ ] The frontend composable splits: `useConversation` (transcript, list, archive, load) and
  `useClarify` (send, stream).
- [ ] The empty-state suggestion chips move off the deleted `ask()` path; they ask a research question.
- [ ] The composer's Filters control and the unvalidated `filters` request field are removed. It
  validates and is never passed to `Start`, so it has never affected a research question; F15
  reintroduces structured constraints.
- [ ] `BaselineGrounded` keeps its name and key and is re-pointed at the shared answerer with
  corpus-wide retrieval. `backend/cli/eval.go`, `backend/evals`, baseline ranking and
  `TestBaselines_stayInsideThisInstance` follow.
- [ ] ADR `0033` supersedes [0017](../../docs/src/content/docs/decisions/0017-quick-chat.md) and says
  what replaced the route; `decisions/index.md`, `concepts/research.md`, `concepts/web-app.md`,
  `reference/sse.md`, `reference/configuration.md` and `docs_test.go`'s needles are updated.

## Verification

- `make verify` green, plus the live browser spec.
- A test asserts a clarification creates no research job, no plan and no checkpoint.
- A test asserts a clarification citing one work searches that work and never the corpus.
- A test asserts a clarification's citations resolve to stored quotes, the same check a report's
  footnotes get.
- A test asserts `POST /v1/chat` is gone from the mounted router and the spec.

## Notes

- The measured failure to keep in view: "Can you define the term rupture in this context?" after a
  report on that term produced a seven-sub-question plan. Every choice here makes that answer in
  seconds, with no checkpoint.
- The conversation routes live in `api/chat.go` today and are mounted only when `d.Chat != nil`;
  moving them is part of this task, not a follow-up.
- Deleting the package without moving the verifiers breaks `backend/evals` at compile time.
- The panel's action choice is two controls, not a composer-with-a-mode: the costs differ by orders
  of magnitude and the reader chooses before typing.
