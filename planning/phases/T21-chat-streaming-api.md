# T21 — Chat streaming API

**Status**: Pending
**Feature**: F03
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T20
**Next**: T22
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Description

Path: ask → cited answer. This task proves the transport step: a `curl` client posts a question to `POST /v1/chat` and receives the answer as a documented SSE stream, and the conversation, message and citations are persisted. It delivers the SSE handler, heartbeats and error mapping, plus the `conversations`/`messages`/`message_citations` tables (goose migration + sqlc). It follows T20 because it streams the engine's events, and precedes the web UI (T22), which is a client of this protocol.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] `POST /v1/chat` request `{conversation_id?, message, filters?}`; message length and filters validated at the boundary (limits chosen during `/task-1-plan`) (F03 D7)
- [ ] Events: `meta` (`conversation_id`, `message_id`), `status` (`searching`|`reading`|`writing`), `token`, `citation` (`{n, chunk_id, document_id, title, kind, source, published_at, quote, locator, deep_link}`), `warning`, `error` (`{code, message}`), `done` (`{usage, model, provider}`) (F03 D7)
- [ ] Heartbeat comment every 15 s; no resume — a dropped stream is a new request; client disconnect cancels the engine context (F03 D7)
- [ ] Goose migration + sqlc queries for `conversations`, `messages` (role, content, model, provider, prompt version, usage), `message_citations`; owner = fixed development user (F03 D8)
- [ ] Read endpoints for the conversation list and a conversation's messages (needed by T22; paths chosen during `/task-1-plan`) and added to `openapi/tributary.yaml`
- [ ] Dev-token auth via the existing `internal/auth` middleware (F03 Constraint)
- [ ] Citation `quote` passes through the T14 policy helper before leaving the server (F02 D8)

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### Reality notes (from T20 ✅)

- `internal/chat` ships `Engine`, typed `Event`s (`Status`, `Token`, `Citation`, `Warning`, `Done`), and `Sink`; citation fields match D7 except `meta`/`error` (T21 adds those on the wire).
- `cmd/tributary/serve.go` builds `chat.Engine` when `cfg.Models` has chains; **no** HTTP chat route until this task.
- Concepts page `docs/src/content/docs/concepts/citations.md` documents verifier rules and post-verify `citation` event timing; copy binding choices from `T20-chat-engine.md` **Binding choices** when planning SSE mapping.

### High-level notes (bootstrap)

- Suggested files: `internal/api/chat.go`, `internal/api/sse.go`, `internal/api/conversations.go`, `migrations/NNNN_conversations.sql`, `queries/conversations.sql`, `internal/store` regenerated.
- Read `.cursor/rules/harness.mdc`, `.cursor/rules/database.mdc`, `.cursor/rules/security.mdc`, `.cursor/rules/go.mdc` (logging), `.cursor/rules/docs.mdc`.
- Pitfalls: `http.Server.WriteTimeout` kills long streams — use `http.ResponseController` per-request deadlines; flush after every event; set `Content-Type: text/event-stream`, `Cache-Control: no-cache`; persist the assistant message even when the stream ends in `error` (state recorded); migration must carry `-- +goose Up`/`Down` (database.mdc class).
- Heartbeat interval injectable so handler tests run fast.
- Reference: `planning/intents/F03.md` D7, D8.

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F03
**Execute model:** medium/small (default) | large (only if justified)
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- …

### Steps
1. … → verify: …
2. Behavior change: failing test → verify: it fails for the intended reason
3. Implementation → verify: the test passes

### Tests to add
- …

### Commit subjects
1. `Fnn Tnn S1 One imperative sentence.`

### Verify commands
- `make verify`

### Risks / pitfalls
- …

### Pause points
- none

### Out of scope
- …

### Execute model recommendation
- medium/small (default) | large — rationale: …

## Test Plan

- Without T22: `httptest` handler tests with the engine driven by T19's scripted fake model and a fake `Retriever`: event order (`meta` first, `done` last), `error` event on engine failure, `warning` on provider fallback, heartbeat with a short injected interval, client cancel stops the engine, invalid body → JSON error, missing token → 401. Integration (`//go:build integration`): migration applies, a chat turn persists conversation, messages and citations; conversation list endpoint returns it. Manual: `curl -N` with the dev token.
- Commands: `make verify`; `make test-integration`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] `curl -N -X POST /v1/chat` streams `meta` → `status` → `token`… → `citation`… → `done` with usage, model and provider
- [ ] Engine failure produces an `error` event; heartbeats arrive every 15 s on a slow stream
- [ ] A completed turn is persisted with model, provider, prompt version, usage and citations, and appears in the conversation list endpoint
- [ ] Docs site SSE events reference page and OpenAPI-derived API reference updated
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `Fnn Tnn Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

*(Filled by `/task-2-execute`; re-confirmed by `/task-3-complete`)*

## Files Modified

*(Filled by `/task-2-execute`)*

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| | | |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

*(Filled by `/task-3-complete` — runnable commands and what to look for, or
`Nothing to test — <why>`)*

## Learnings

*(Filled by `/task-3-complete` / dialectic — link rule entries)*

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*
