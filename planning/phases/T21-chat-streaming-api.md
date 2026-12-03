# T21 — Chat streaming API

**Status**: Done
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
| 2026-12-02 | planned | Pending | Planned | branch `T21-chat-streaming-api`; nine slices | task-1-plan |
| 2026-12-02 | execute | Planned | InProgress | | task-2-execute |
| 2026-12-02 | complete | InProgress | Done | close-out S10; push `T21-chat-streaming-api` | task-3-complete |

## Requirements

- [x] `POST /v1/chat` request `{conversation_id?, message, filters?}`; message length and filters validated at the boundary (limits chosen during `/task-1-plan`) (F03 D7)
- [x] Events: `meta` (`conversation_id`, `message_id`), `status` (`searching`|`reading`|`writing`), `token`, `citation` (`{n, chunk_id, document_id, title, kind, source, published_at, quote, locator, deep_link}`), `warning`, `error` (`{code, message}`), `done` (`{usage, model, provider}`) (F03 D7)
- [x] Heartbeat comment every 15 s; no resume — a dropped stream is a new request; client disconnect cancels the engine context (F03 D7)
- [x] Goose migration + sqlc queries for `conversations`, `messages` (role, content, model, provider, prompt version, usage), `message_citations`; owner = fixed development user (F03 D8)
- [x] Read endpoints for the conversation list and a conversation's messages (needed by T22; paths chosen during `/task-1-plan`) and added to `openapi/tributary.yaml`
- [x] Dev-token auth via the existing `internal/auth` middleware (F03 Constraint)
- [x] Citation `quote` passes through the T14 policy helper before leaving the server (F02 D8)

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

**Date:** 2026-12-02
**Codebase snapshot:** `1e75f29` on `T21-chat-streaming-api` (opened from `T20-chat-engine`)
**Feature:** F03
**Execute model:** medium/small (default)
**Behavior change:** yes
**Irreversible:** no

### Size note

Seven requirement bullets, one vertical path (ask → cited answer over HTTP), but schema + sqlc + SSE + read API + docs is wide. Nine commit slices below; do not widen into `web/` (T22), reader/deep-link UI (T23–T24), or F05 auth changes.

### Reality notes

- Branch `T21-chat-streaming-api` created from `T20-chat-engine` (T20 ✅; F03 is not the feature's first task — no lower-feature merge gate).
- `internal/chat.Engine` and `Answer(ctx, question, filters, sink)` are live; unit tests use `model.NewFake` + `api.FakeRetriever`.
- `cmd/tributary/serve.go` line ~101 constructs `chat.NewEngine` but assigns to `_` — engine is not registered on any route.
- `server.New` sets no `WriteTimeout` on `http.Server` (good for SSE); handler must still call `http.NewResponseController(w).SetWriteDeadline(time.Time{})` once headers are sent if a parent ever adds a write deadline.
- No `conversations` / `messages` tables; migrations stop at `00003_search_filters.sql`. `queries/` has `store.sql`, `reading.sql`, `facets.sql` only.
- `openapi/tributary.yaml` has no chat or conversation paths; `docs/src/content/docs/reference/sse.md` is a placeholder stub.
- `internal/api/openapi_test.go` `TestRoutesMatchSpec` builds a server with `ingest.Register` + `api.Register` only — chat registration must join that list.
- Dev identity: `auth.devIdentity.Subject == "dev"` (`internal/auth/auth.go`).
- Search boundary limits to mirror: `SearchMaxQueryBytes` default 2000 (config test), max 8000 (`internal/config/config.go`); POST search body cap `maxSearchBody` = 65536 (`internal/api/register.go`); display quote trimming via `policy.Present` (`internal/policy/policy.go`).
- `serve.go` does not call chat registration yet; when `len(cfg.Models.ChatChain) == 0` or retriever is nil, chat endpoints return 503 `not_configured` (same pattern as search).

### Binding choices (later tasks must copy these lines)

- **Routes:** `POST /v1/chat` (SSE), `GET /v1/conversations`, `GET /v1/conversations/{id}`. T22 conversation list uses `GET /v1/conversations`; reopen uses `GET /v1/conversations/{id}`.
- **Owner:** `conversations.owner_subject` = `auth.Identity.Subject` from request context (dev token → `"dev"` until F05).
- **Request body:** JSON max **16_384** bytes (`maxChatBody` in `internal/api/chat.go`). Fields: optional `conversation_id` (UUID string), required `message` (string), optional `filters` (object, same shape as POST `/v1/search` body minus `q`).
- **Message validation:** `strings.TrimSpace(message)` non-empty; byte length ≤ `ChatDeps.MaxMessageBytes` (wired from `cfg.SearchMaxQueryBytes` in `serve.go`).
- **conversation_id:** If omitted, create a new conversation. If present, parse as UUID; not found for this owner → 404 `conversation_not_found`. Wrong owner must not leak existence (same 404).
- **SSE wire format:** Each event is `event: <name>\ndata: <json>\n\n` where `<name>` is `meta`, `status`, `token`, `citation`, `warning`, `error`, or `done`. Heartbeat is an SSE **comment** line `: heartbeat\n\n` every **15s** in production (`ChatDeps.Heartbeat` override in tests, e.g. 30ms). `Content-Type: text/event-stream`, `Cache-Control: no-cache`, `Connection: keep-alive`. Flush after every event and heartbeat (`http.Flusher`).
- **meta payload:** `{"conversation_id":"<uuid>","message_id":"<uuid>"}` where `message_id` is the assistant message row created before streaming (user message inserted first in the same transaction scope).
- **error payload:** `{"code":"<snake>","message":"<human>"}`; engine failure after streaming started uses `code: "answer_failed"`; validation uses existing JSON error shape before SSE starts (no SSE body).
- **done payload:** `{"usage":{"input_tokens",...},"model":"...","provider":"..."}` — aggregate usage from engine `EventDone` (same field names as `model.Usage` JSON tags).
- **Citation outbound quote:** Apply `policy.Present(deps.Policy, policy.Passage{Text: ev.Quote, DeepLink: ev.DeepLink})` before writing SSE or read JSON; persist the **full** verified quote in `message_citations.quote`. Deep link in stored row matches engine output.
- **prompt_version on assistant row:** Load with the same `prompts` loader as the engine (`chat_answer.prompt` metadata `version`); do not extend `chat.EventDone` in this task unless a test requires it.
- **Persistence on partial failure:** If the stream emits `error` or the client disconnects after tokens, still upsert assistant `content` from tokens collected and any citations emitted; set `messages` usage/model/provider when `done` was received, else leave model fields null and usage zero.
- **Client cancel:** Run `chat.Engine.Answer` in a goroutine; `r.Context()` cancel (client gone) must cancel the engine context and stop the SSE writer without panic.
- **List limit:** `GET /v1/conversations` query `limit` default 20, max 100; order `updated_at DESC`, `id ASC`.

### Context for executor

Ship the HTTP transport for quick chat: authenticated `POST /v1/chat` streams engine events as documented SSE, applies display policy to citation quotes on the wire, persists each turn (conversation, user + assistant messages, citations) in Postgres via goose/sqlc, and exposes read endpoints for T22. Reuse T20's engine unchanged; add a thin `internal/api` layer and store queries. All unit tests use fakes (no network, no paid APIs). Integration tests use `//go:build integration` and local Compose DB.

**Key files:** `migrations/00004_conversations.sql`, `queries/conversations.sql`, `internal/store/db/*.go` (generated), `internal/store/conversations.go` (hand helpers if needed), `internal/api/sse.go`, `internal/api/chat.go`, `internal/api/conversations.go`, `internal/api/chat_test.go`, `internal/api/chat_integration_test.go`, `internal/api/register.go` (extend `Deps` / `RegisterChat` or equivalent), `cmd/tributary/serve.go`, `openapi/tributary.yaml`, `docs/src/content/docs/reference/sse.md`, `internal/api/docs_test.go` (extend), `internal/api/openapi_test.go` (register chat on test server).

**Invariants:** dev-token auth only; validate message/filters at boundary; no document text at info log; sqlc output committed with SQL; `make verify` green; route/OpenAPI parity test passes.

### Steps

1. Add failing handler test `TestPostChat_sseOrder` in `internal/api/chat_test.go`: build `server.Server` with `RegisterChat` stub returning 501, POST `/v1/chat` with bearer token, expect eventual SSE `meta` then `done` (test documents desired order). → verify: `go test ./internal/api/ -run TestPostChat_sseOrder -count=1` fails (404/501/no route).

2. Add `migrations/00004_conversations.sql` with tables `conversations` (`id uuid PRIMARY KEY`, `owner_subject text NOT NULL`, `created_at`, `updated_at`), `messages` (`id uuid`, `conversation_id` FK ON DELETE CASCADE, `role` user|assistant, `content text`, nullable `model`, `provider`, `prompt_version`, usage ints, `created_at`), `message_citations` (`message_id` FK, `n`, chunk/document metadata, `quote`, `locator jsonb`, `deep_link`, UNIQUE (`message_id`,`n`)). Index `conversations (owner_subject, updated_at DESC)`. Reversible goose `Down` drops tables. Add `queries/conversations.sql` with insert/list/get queries; run `sqlc generate`. Add thin `internal/store` helpers used by handlers (e.g. `CreateTurn`, `ListConversations`, `GetConversation`). → verify: `sqlc generate` clean; `go build ./...`.

3. Implement `internal/api/sse.go`: `sseWriter` with `WriteEvent(name, data any)`, comment heartbeat ticker, `Flush`, injectable interval. → verify: `go test ./internal/api/ -run TestSSE -count=1` (add table test for heartbeat + event framing).

4. Implement `internal/api/chat.go` `postChat`: validate JSON/body limits; load/create conversation; insert user message; allocate assistant message id; write SSE headers; disable write deadline via `ResponseController`; emit `meta`; map `chat.Event` types to SSE names; policy-trim citation quotes; on sink error emit `error` and return; on success `done`; persist assistant row + citations in `defer` or after stream. Wire `ChatDeps{Engine, Store, Policy, MaxMessageBytes, Heartbeat, Log}`. Register `POST /v1/chat` in `RegisterChat`. → verify: `TestPostChat_sseOrder` and new cases pass with `chat.Engine` backed by fakes (`go test ./internal/api/ -run TestPostChat -count=1`).

5. Add handler tests: engine returns error → `error` event; `provider_fallback` → `warning`; client cancel (`req.Context().Cancel`) stops without hang; missing token → 401; message too long → 400; invalid `conversation_id` → 404; nil engine → 503; heartbeat fires within 2× test interval. → verify: tests pass.

6. Implement `internal/api/conversations.go`: `GET /v1/conversations`, `GET /v1/conversations/{id}` JSON responses (policy-trim quotes in citation payloads on read paths). Register routes in `RegisterChat`. → verify: `go test ./internal/api/ -run TestConversations -count=1`.

7. Update `cmd/tributary/serve.go`: hold `*chat.Engine` reference; call `api.RegisterChat` when engine non-nil with store, policy, limits; extend `serve_test.go` for 401/503 smoke if patterns exist. → verify: `go test ./cmd/tributary/ -count=1`.

8. Extend `openapi/tributary.yaml` with chat request schema, SSE response description (text/event-stream), conversation list/detail paths; update `openapi_test.go` committed spec case to register chat (nil engine or fake). Fill `docs/src/content/docs/reference/sse.md` with event list and heartbeat note; extend `docs_test.go` (or add `TestSSEPageNamesRoutes`) so `/v1/chat` and event names appear. → verify: `go test ./internal/api/ -run 'TestRoutesMatchSpec|TestSSE' -count=1`.

9. Add `internal/api/chat_integration_test.go` (`//go:build integration`): migrate DB, POST chat with fake engine wired at handler level or stub runner that writes minimal events, assert rows in `messages`/`message_citations`, list endpoint returns conversation. → verify: `make test-integration` (or package filter) passes when DB up.

### Tests to add

- `internal/api/chat_test.go`: SSE order, auth, validation, error/warning events, cancel, heartbeat, policy-trimmed citation quote (table: `quotes_only` truncates, `all` does not).
- `internal/api/sse_test.go`: framing and heartbeat interval.
- `internal/api/conversations_test.go`: list limit, 404 wrong id, JSON shape.
- `internal/api/chat_integration_test.go`: persistence + list after one turn.
- Extend `openapi_test.go` and docs reference test for new routes/page content.

### Commit subjects

1. `F03 T21 S1 Add conversations schema and sqlc queries.`
2. `F03 T21 S2 Add store helpers for chat persistence.`
3. `F03 T21 S3 Add the SSE writer with heartbeat support.`
4. `F03 T21 S4 Add failing tests for the chat streaming handler.`
5. `F03 T21 S5 Implement POST chat streaming and engine mapping.`
6. `F03 T21 S6 Add conversation read HTTP handlers.`
7. `F03 T21 S7 Wire chat routes and engine in serve.`
8. `F03 T21 S8 Extend OpenAPI and SSE reference documentation.`
9. `F03 T21 S9 Add chat persistence integration tests.`

### Verify commands

- `make verify`
- `make test-integration` (chat persistence test)

### Risks / pitfalls

- Forgetting `Flusher` on `httptest.ResponseRecorder` (use `httptest.NewRecorder` with flush support or custom recorder).
- Logging answer text at info — keep tokens at debug only.
- OpenAPI/route drift — run `TestRoutesMatchSpec` after every new route.
- sqlc and migration in different commits breaks S1 — keep generate in same commit as SQL.
- Policy on citation SSE but not on stored quote — tests must assert both behaviors.

### Pause points

- none

### Out of scope

- Astro `web/` UI (T22), citation player seek (T23), reader view (T24), JWT auth (F05), usage limits (T35), research SSE events (T43).

### Execute model recommendation

- medium/small (default) — sqlc, httptest SSE, and store wiring follow established `internal/api` patterns; no new Genkit surface.

## Test Plan

- Without T22: `httptest` handler tests with the engine driven by T19's scripted fake model and a fake `Retriever`: event order (`meta` first, `done` last), `error` event on engine failure, `warning` on provider fallback, heartbeat with a short injected interval, client cancel stops the engine, invalid body → JSON error, missing token → 401. Integration (`//go:build integration`): migration applies, a chat turn persists conversation, messages and citations; conversation list endpoint returns it. Manual: `curl -N` with the dev token.
- Commands: `make verify`; `make test-integration`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] `curl -N -X POST /v1/chat` streams `meta` → `status` → `token`… → `citation`… → `done` with usage, model and provider
- [x] Engine failure produces an `error` event; heartbeats arrive every 15 s on a slow stream
- [x] A completed turn is persisted with model, provider, prompt version, usage and citations, and appears in the conversation list endpoint
- [x] Docs site SSE events reference page and OpenAPI-derived API reference updated
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `Fnn Tnn Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

- `make verify`: pass (golangci-lint, `go test ./cmd/... ./internal/...`, build) — re-run at close-out 2026-12-02
- `go test ./internal/api/ -run 'TestPostChat|TestSSE|TestConversations'`: pass
- `make test-integration` (with local DB): `TestChatPersistence` in `internal/api/chat_integration_test.go`
- Definition of done: acceptance criteria checked; security reviewed (dev-token auth, body limits, policy on wire); observability — structured `chat` / `chat_persist` info logs with `outcome` and `error_class` on failures
- Toolchain: `Makefile` `verify`, `lefthook.yml`, `.golangci.yml` present

## Files Modified

- `migrations/00004_conversations.sql`, `queries/conversations.sql`, `internal/store/db/conversations.sql.go` and regenerated db files
- `internal/store/conversations.go`
- `internal/api/sse.go`, `internal/api/chat.go`, `internal/api/conversations.go`, tests
- `internal/search/fake_retriever.go` (moved from `internal/api/fake.go` to break import cycle)
- `cmd/tributary/serve.go`
- `openapi/tributary.yaml`, `docs/src/content/docs/reference/sse.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F03 T21 S1 Add conversations schema and sqlc queries. | bd5306b |
| S2 | F03 T21 S2 Add store helpers for chat persistence. | 588fe0f |
| S3 | F03 T21 S3 Add the SSE writer with heartbeat support. | ad62074 |
| S4 | F03 T21 S4 Add failing tests for the chat streaming handler. | 4e66327 |
| S5 | F03 T21 S5 Implement POST chat streaming and engine mapping. | 75a75c6 |
| S6 | F03 T21 S6 Add conversation read HTTP handlers. | fbd60e7 |
| S7 | F03 T21 S7 Wire chat routes and engine in serve. | 31dfab3 |
| S8 | F03 T21 S8 Extend OpenAPI and SSE reference documentation. | 25c69c3 |
| S9 | F03 T21 S9 Add chat persistence integration tests. | c32f866 |
| S10 | F03 T21 S10 Record close-out for the chat streaming API. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

Prereqs: local stack, migrations applied, sample corpus embedded, `TRIBUTARY_AUTH__DEV_TOKEN` set, and `tributary.yaml` defines a chat model chain (same stack as search — see `tributary.example.yaml` `models.chat_chain`).

```bash
export TRIBUTARY_AUTH__DEV_TOKEN=dev
curl -N -sS -X POST 'http://127.0.0.1:8080/v1/chat' \
  -H 'Authorization: Bearer dev' \
  -H 'Content-Type: application/json' \
  -d '{"message":"Who is Triburcio?"}'
```

Success: SSE lines include `event: meta` (conversation and message UUIDs), `event: status`, `event: token`, optional `event: citation`, and a final `event: done` with usage/model/provider; comment heartbeats appear as `: heartbeat` on slow streams.

```bash
curl -sS -H 'Authorization: Bearer dev' 'http://127.0.0.1:8080/v1/conversations' | jq '.conversations | length'
```

Success: at least one conversation after the chat turn; `GET /v1/conversations/{id}` returns messages and citation metadata.

## Learnings

- Moved `FakeRetriever` to `internal/search` to break an `api` ↔ `chat` ↔ `search` import cycle; compile-time failure is the gate — no new spoke.
- Dialectic: routine session; docs SSE reference and README current-build line updated for new routes.

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*