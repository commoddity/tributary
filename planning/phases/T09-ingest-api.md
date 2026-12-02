# T09 — Ingest API

**Status**: Done
**Feature**: F01
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T08
**Next**: T10
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Wires the ingest pipeline (validate → normalize → chunk → store → embed → index) behind the authenticated HTTP API: batch upsert, batch delete, provider reconcile and ingest-run status. It adds per-document transactions, idempotency (unchanged content makes zero embedding calls), `pending_embedding` retry, and the `tributary push` CLI that reads contract JSON files and calls the API. It comes after every layer it composes (contract T05, chunkers T06, store T07, embedder T08, auth middleware T02), and the sample corpus (T10) is pushed through it.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-02 | planned | Pending | Planned | execution plan; batch caps, sync embed, reconcile guard, push flags | agent |
| 2026-12-02 | execute | Planned | InProgress | slice S1 | agent |
| 2026-12-02 | close-out | InProgress | Done | S9 close-out | agent |

## Requirements

- [ ] `internal/ingest` pipeline: validate (T05) → normalize → chunk (T06) → store in one transaction per document (T07) → embed (T08) → index. A rejected document is never partially written (F01 Quality bar, ingest.mdc 3).
- [ ] `PUT /v1/documents`: batch upsert, default max 100 documents or 25 MB per request (configurable; keys chosen during /task-1-plan); per-document status `created | updated | unchanged | rejected` with reasons and counts (sections, chunks, embedded) (F01 D7).
- [ ] Idempotency: identical content → `unchanged` and zero embedding calls; a changed document re-chunks, and only chunks whose `content_hash` changed are re-embedded (F01 Outcome, D11, ingest.mdc 2).
- [ ] `DELETE /v1/documents`: batch delete by `{provider, external_id}`; cascade removes sections, segments, chunks and embeddings (F01 D7, D15).
- [ ] `POST /v1/providers/{provider}/reconcile`: the provider sends its complete list of live `external_id`s (streamed or chunked; wire format chosen during /task-1-plan); Tributary deletes that provider's documents not in the list and reports what it removed (F01 D7).
- [ ] `GET /v1/ingest/runs/{id}`: status of a long batch from `ingest_runs` + `ingest_run_items`; the upsert response says whether embedding runs asynchronously after commit (F01 D7, D15).
- [ ] An embedding failure leaves the document stored and marked `pending_embedding`, retried later, never silently dropped; retry trigger chosen during /task-1-plan (ingest.mdc 9).
- [ ] Every route is wrapped by the T02 auth middleware (dev token `TRIBUTARY_AUTH__DEV_TOKEN`) (F01 D9).
- [ ] `tributary push <dir|file.jsonl>`: reads documents in contract JSON (one per file or JSON Lines), calls the ingest API, prints per-document status and counts. Server URL and token config chosen during /task-1-plan (F01 D8).
- [ ] Logs record per-document outcome and counts, never document text (F01 D4, ingest.mdc 10).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Size check (autonomous, 2026-12-02): the title is one capability. The behavior list is longer than five bullets (upsert, idempotency, delete, reconcile, runs, embed retry, push) and the CLI sits beside the HTTP API. Those stay in this task as slices S2–S8. Do not split the INDEX row. Do not ask the human.
- INDEX Notes list "dev-token auth" for this task. In this plan the middleware is built in T02 and T09 only applies it to the ingest routes.
- Pitfall *Re-push re-embeds unchanged content*: compare stored `content_hash` per chunk before embedding; keep a test that pushes twice and asserts zero embed calls (use a counting fake embedder).
- Pitfalls: request size must be enforced before decoding the whole body (`http.MaxBytesReader`); embedding must not run inside the document's DB transaction; reconcile with an empty list would delete everything for a provider, so the plan must state the guard; no OpenAPI contract yet (that arrives in F02, T16).
- Spokes: `ingest.mdc`, `security.mdc`, `go.mdc` logging, `database.mdc`.
- Reference: F01 D4, D6–D9, D11, D15; `planning/checklists/security.md`.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-02
**Codebase snapshot:** branch `T09-ingest-api` opened from `T08-embedding-client` at `165fe15`. `main` is `71de5eb`. Working tree was clean before this plan.
**Feature:** F01
**Execute model:** medium/small
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Build the ingest pipeline and its HTTP routes, then the `push` client. Do not redesign chunking, auth, or the embedding client. Binding choices are in `.cursor/rules/decisions.mdc` dated 2026-12-02 (batch limits, write and retry, route bodies, push command, embedding set, chunker time bound). Follow those. Do not reopen them.

`internal/ingest` does not exist. `CreateDocument` in `internal/store/store.go` is insert-only: a second insert of the same `(provider, external_id)` returns SQLSTATE `23505`. Keep that method insert-only. Add the new store methods below for update, replace, list, and runs. `documents.embedding_state` is only `pending_embedding` or `embedded`. `serve` does not migrate. `/readyz` statuses stay `not_configured`, `migrations_pending`, `unavailable`, `ok`.

Auth is the T02 middleware. `server.Handle` wraps with `auth.NewDevToken`. Do not add a second scheme, a permission map, or a pause. Health routes stay public. `GET /v1/whoami` stays.

Embedding: call `EnsureEmbeddingSet(cfg.EmbedModel, cfg.EmbedEndpointLabel)`. That method does not activate. If `ActiveEmbeddingSet` returns `pgx.ErrNoRows`, call `ActivateEmbeddingSet` on the ensured id. If the active id differs, return 409 and write nothing. Embed `chunk.SearchText` via `Embedder.EmbedDocuments`. Do not call `EmbedQuery`. Tests use `embed.NewFake` (hash embedder) or `httptest` for this process. Never call a paid host or a live embedding server. Do not start containers except this project's Compose database for `make test-integration`.

Chunker cost: do not add a timeout, a chunker v2, or a `chunk.Version` bump. The byte caps are the only bound.

No new Go module. No migration. No OpenAPI file (that is T16). SQL goes in `queries/store.sql` and is regenerated with `make sqlc` in the same commit. Do not hand-edit `internal/store/db`. Do not write SQL in handlers.

Logs: `log/slog` JSON, component `ingest`. One line per document and one per batch. Fields are ids, status, and counts. Never log document text, titles, summaries, tokens, the database URL, or the embedding response body.

### Steps

1. Commit this plan as S1. Stage only `planning/phases/T09-ingest-api.md`, `planning/phases/INDEX.md`, and `.cursor/rules/decisions.mdc`. → verify: `git log -1 --format=%s` matches the S1 subject and `git status --short` is empty.

2. **S2 failing test, then config keys.** In `internal/config/config_test.go` `TestLoad`, add rows before editing production code: default `MaxDocuments` 100 and `MaxRequestBytes` 25000000; YAML overrides; env `TRIBUTARY_INGEST__MAX_DOCUMENTS` and `TRIBUTARY_INGEST__MAX_REQUEST_BYTES`; `0`, a value above the ceiling, and a non-integer fail with `config: invalid ingest.max_documents` or `config: invalid ingest.max_request_bytes` and the error text does not contain the bad value. → verify: `go test ./internal/config/ -count=1 -run TestLoad` fails because those fields or keys are unknown.

3. Implement S2. In `internal/config/config.go` add `MaxDocuments int` and `MaxRequestBytes int`. Extend `allowed["ingest"]`, `envKeys`, and `defaults` (`"100"` and `"25000000"`). Parse with `strconv.ParseInt` the same way as `ingest.max_document_bytes`. Ceilings: documents `1000`, request bytes `100000000`. Leave `MaxDocumentBytes` and its ceiling `50000000` unchanged. Add both keys to `tributary.example.yaml` under `ingest:`. In `docs/src/content/docs/reference/configuration.md`, replace the sentence "Task T09 adds the batch limits under this heading." with the two keys, defaults, env names, ranges, and the note that the request cap and the per-document cap are independent. → verify: `go test ./internal/config/ -count=1 -run TestLoad` passes. `gofmt` is clean.

4. **S3 failing test, then store queries.** Add `internal/store/ingest_integration_test.go` with `//go:build integration`. Do not call a network embedder. Use a unique provider slug and, in test cleanup only, delete that provider's documents, sources, and provider row (raw SQL in the test file is allowed; do not add a production delete-provider API). The test calls methods that do not exist yet: `ListChunks`, `ListChunkVectors`, `GetDocumentMeta`, `UpdateDocumentMeta`, `ReplaceDocumentContent`, `ListExternalIDs`, `DocumentCounts`, `InsertRun`, `FinishRun`, `InsertRunItem`, `GetRun`. Cover: create via existing `CreateDocument`; `ReplaceDocumentContent` keeps a copied vector for an unchanged hash and inserts a new chunk for a new hash; `UpdateDocumentMeta` does not delete chunks; `ListExternalIDs` returns the provider's ids; `GetRun` returns items after `FinishRun`. Build that copied vector with `pgvector.NewHalfVector` of a 1024-length unit vector. Do not call an embedding API. → verify: `go test -tags integration -c -o /tmp/tributary-store.test ./internal/store/` fails to compile on the undefined methods. That compile error is the intended red run. Do not start the database for this red run.

5. Implement S3 in `queries/store.sql`, then `make sqlc`, then wrappers on `*store.Store` in `internal/store/store.go`. Handlers must not import `internal/store/db`.

   Queries:

   - Change `InsertChunk` from `:exec` to `:one` and add `RETURNING id`. Update `CreateDocument` to `chunkID, err := q.InsertChunk(...)`. Ignore `chunkID` there.
   - `ListChunksByDocument :many` — `id, ordinal, content_hash` from `chunks` where `document_id = $1` order by `ordinal`.
   - `ListChunkVectorsByDocument :many` — `c.content_hash, e.embedding` join `chunk_embeddings e` where `c.document_id = $1` and `e.embedding_set_id = $2` order by `c.ordinal`. The embedding column must scan as `pgvector.HalfVector` via the existing `sqlc.yaml` override. If sqlc emits `interface{}`, fix the SQL so the column is `chunk_embeddings.embedding`; do not hand-edit generated Go.
   - `GetDocumentMeta :one` — document kind, content_kind, title, authors, published_at, updated_at, language, canonical_url, media_url, duration_s, summary, embedding_state, plus source external_id, name, and url.
   - `ListDocumentTopics :many` — slug, name, category for one document, `ORDER BY t.slug`.
   - `UpdateDocument :exec` — metadata columns and `embedding_state` by document id. Do not change `provider_id` or `external_id`.
   - `DeleteSectionsByDocument`, `DeleteSegmentsByDocument`, `DeleteChunksByDocument`, `DeleteDocumentTopicsByDocument` — `:exec` by `document_id`.
   - `ListExternalIDsByProvider :many` — `d.external_id, d.id` for a provider slug, order by `external_id`.
   - `FinishIngestRun :exec` — set `status` and `finished_at = now()` where id.
   - `GetIngestRun :one` — id, status, started_at, finished_at.
   - `ListIngestRunItems :many` — provider_slug, external_id, document_id, outcome for one run, order by item id.

   Store methods, all `ctx` first:

   - `ListChunks(ctx, documentID) ([]StoredChunk, error)` with `ID`, `Ordinal`, `ContentHash`.
   - `ListChunkVectors(ctx, documentID, embeddingSetID) ([]ChunkVector, error)` with `ContentHash` and `pgvector.HalfVector`.
   - `GetDocumentMeta(ctx, id) (DocumentMeta, error)` including topics sorted by slug.
   - `UpdateDocumentMeta(ctx, id, doc contract.Document, embeddingState string) error` — one transaction: upsert source the same way `CreateDocument` does, `UpdateDocument`, delete document topics, reinsert topics. Do not touch sections, segments, or chunks.
   - `ReplaceDocumentContent(ctx, id, in NewDocument, keep map[string]pgvector.HalfVector, embeddingSetID int64) error` — one transaction, in this order: upsert source; update the document row (`embedding_state` from `in.EmbeddingState`); delete chunks, then sections, segments, and document topics; insert sections or segments and chunks with the returning chunk id; for each new chunk whose `ContentHash` is in `keep`, `InsertChunkEmbedding` of that vector; reinsert topics. The caller has already read `keep` before this call. Do not call the embedder here. Deleting chunks cascades old embeddings, which is why `keep` is an argument.
   - `ListExternalIDs(ctx, provider) ([]ExternalRef, error)`.
   - `DocumentCounts(ctx, id) (Counts, error)` using the existing count queries (sections, segments, chunks, embeddings).
   - `InsertRun`, `FinishRun`, `InsertRunItem`, `GetRun`. `InsertRunItem` takes a nil document id as SQL NULL. `GetRun` includes items.

   `CreateDocument` stays insert-only. → verify: `go test -tags integration -c -o /tmp/tributary-store.test ./internal/store/` compiles, then `make test-integration` passes. `git diff --exit-code` is empty for a second `make sqlc`.

6. **S4 failing test, then the upsert pipeline.** Create `internal/ingest/pipeline_test.go` (no build tag) before `pipeline.go`. Use `embed.NewFake("")`. `Fake.Calls` records texts even when `Fake.Err` is set, so assert zero calls with `len(fake.Calls) == 0`, and on the failure path assert no vectors were stored rather than zero calls. Drive a fake that implements the small interface the pipeline needs (declare the interface in `internal/ingest`, not in `store`). Cases:

   - `internal/contract/testdata/accept/book.json` twice: second result `unchanged`, `len(fake.Calls) == 0`, no second create.
   - Same file with only `summary` changed: status `updated`, `len(fake.Calls) == 0`, chunks not replaced.
   - Same file with chapter 2 text `"The sea was calm."` changed to `"The sea was rough."`: `EmbedDocuments` receives only the new chapter 2 `SearchText`. Chapter 1 hash `64733ac8d98985d17723f0ce78d400c6248886266ca2789774d6a4d08f53c5df` is not sent. The test computes expected `SearchText` with `contract.Validate`, `contract.Normalize`, and `chunk.Split`.
   - `Fake.Err` set: status `created` or `updated` (not `rejected`), reason `{"code":"embed_failed","path":"","message":"embedding failed"}`, state `pending_embedding`, no new vector rows. Clear `Err` and PUT the same bytes: embeds only chunks that lack a vector, then state `embedded`. A third PUT is `unchanged` with no further calls.
   - A batch of `book.json` plus `{}`: the bad item is `rejected` with contract reasons in order (`code`, `path`, `message`), and the fake store shows no write for it. The good item is still `created`.
   - `chunk.Split` is not given a new config type. Pass `chunk.Config{MaxTokens: cfg.MaxTokens, Window: cfg.TranscriptWindow}`.

   → verify: `go test ./internal/ingest/ -count=1 -run TestUpsert` fails to compile or fails on a missing pipeline. Then implement until it passes.

7. Implement `internal/ingest/pipeline.go`. `Pipeline.Upsert(ctx, raw []json.RawMessage) (UpsertResult, error)`.

   Before any document write, resolve the embedding set. No store, or no embedder: return a typed `ErrNotConfigured`. Store error that is `store.ErrUnavailable`: `ErrUnavailable`. Active set id different from the ensured id: `ErrSetMismatch` carrying both model ids and endpoint labels, no secrets. No active set: `ActivateEmbeddingSet`, then continue. Do not activate when ids differ.

   Then `InsertRun` with status `running`. For each raw document, in order, not in parallel:

   - `contract.Validate(raw, maxDocumentBytes)`. On `*contract.Error`, append `rejected`, copy every violation in order, write no rows, `InsertRunItem` with a nil document id and outcome `rejected`.
   - `contract.Normalize`, then `chunk.Split`. A split error appends `rejected` with code `chunk_failed` and writes nothing.
   - `FindDocument`. `pgx.ErrNoRows`: `CreateDocument` with `EmbeddingState: "pending_embedding"`. Status will be `created`.
   - Found, and ordered hashes match, metadata matches, and every chunk id has a vector in the active set: status `unchanged`. No embed call and no content write.
   - Found, hashes match, metadata does not: `UpdateDocumentMeta`. Status `updated`. Do not replace chunks.
   - Found, hashes differ: read `ListChunkVectors` into `keep` (one vector per hash). `ReplaceDocumentContent` with `embedding_state` `embedded` when every new hash is in `keep`, otherwise `pending_embedding`. Status `updated`.
   - Metadata match compares kind, content kind, title, authors (order matters), source id/name/url, `published_at` and `updated_at` as UTC instants, language, canonical URL, media URL, duration, and summary. Topics compare as a set keyed by slug (the table has no topic order). Section and segment text are not compared separately; they are inside `content_hash`.
   - After the document transaction commits, collect chunks that have no vector in the active set. If that list is empty, do not call the embedder. If it is not empty, call `EmbedDocuments` with those `SearchText` values in ordinal order. On success, `InsertChunkEmbedding` for each returned vector (`pgvector.NewHalfVector`) and `SetEmbeddingState(id, "embedded")`. On error, insert none of the new vectors, leave `pending_embedding`, add reason `embed_failed`, and do not mark the item `rejected`. Copied vectors from `keep` still count toward `counts.embedded`.
   - `counts` is `sections`, `segments`, `chunks`, `embedded`. Rejected items use zeros.
   - Log one `ingest_document` line: `request_id` from the response header `X-Request-Id` when the caller passed it, `provider`, `external_id`, `outcome`, counts, and `error_class` on failure. No text.

   Finish the run. Status `completed` when every item is `created`, `updated`, or `unchanged` and none has `embed_failed`. Otherwise `completed_with_errors`. Result JSON fields: `run_id`, `embedding` = `synchronous`, `documents[]` with `provider`, `external_id`, `status`, `reasons`, `counts`, `embedding_state`. → verify: `go test ./internal/ingest/ -count=1 -run TestUpsert` passes.

8. **S5 failing test, then delete and reconcile.** Add `TestDelete` and `TestReconcile` in `internal/ingest/pipeline_test.go` before the methods exist. Cases: delete of a stored id returns `deleted` and a second delete of it returns `not_found`; a bad provider slug (`Bad Provider`) is `rejected` and nothing is deleted; reconcile with a subset removes only the missing external id and reports it; reconcile with `external_ids: []` and `allow_empty` false returns `ErrEmptyReconcile` and deletes nothing; `allow_empty: true` with an empty list deletes every document of that provider and not the provider row. → verify: `go test ./internal/ingest/ -count=1 -run 'TestDelete|TestReconcile'` fails on the missing method. Then implement.

9. Implement `Pipeline.Delete` and `Pipeline.Reconcile(ctx, provider string, externalIDs []string, allowEmpty bool)` in `internal/ingest/pipeline.go`. Identity checks live in `internal/ingest/identity.go`: provider matches `^[a-z0-9]+(?:-[a-z0-9]+)*$` and is 1–64 code points; external id is 1–512 code points, with no leading or trailing space and no control character. Those limits match `internal/contract/validate.go`. Do not change `Validate`. Delete looks up with `FindDocument`, reads `DocumentCounts`, calls `DeleteDocument`, and does not call the embedder. Reconcile loads `ListExternalIDs`, deletes ids not in the set, and returns the removed external ids and document ids. Neither path creates an ingest run. Neither deletes providers, sources, or topics. → verify: the S5 tests pass.

10. **S6 failing test, then HTTP.** Add `internal/ingest/handler_test.go` that builds `server.New` with `auth.NewDevToken("canary-token")` and `ingest.Register`. Cases before the routes work: no token and a wrong token on `PUT /v1/documents` are 401 `{"error":"unauthorized","message":"missing or invalid token"}` and the fake pipeline is not called; a body larger than the configured request cap (use 64 bytes in the test) is 413 `too_large` and is not decoded into documents; more documents than `max_documents` is 413 with no writes; `PUT` of `{"documents":[{...book...},{...invalid...}]}` is HTTP 200 with per-document statuses; `Content-Type` other than `application/json` is 400 `invalid_body`; nil store on PUT is 503 `not_configured`; nil embedder on PUT is 503 `not_configured` while DELETE still deletes; embedding-set mismatch is 409 `embedding_set_mismatch`; unknown run id is 404 `not_found`; stderr/log lines do not contain `canary-token` or the fixture sentence `The ship left the harbor.` → verify: `go test ./internal/ingest/ -count=1 -run TestHandlers` fails because `Register` is missing.

11. Implement `internal/ingest/handler.go`. `Deps` holds a `Service` interface (`Upsert`, `Delete`, `Reconcile`, `Run`) that `*Pipeline` implements, the two batch caps, `MaxDocumentBytes`, and a `*slog.Logger`. `serve` passes `logx.WithComponent(handler, "ingest")`. `Register(srv *server.Server, d Deps)` calls `srv.Handle` for `PUT /v1/documents`, `DELETE /v1/documents`, `POST /v1/providers/{provider}/reconcile`, and `GET /v1/ingest/runs/{id}`. Do not register them on the mux directly. Read path values with `r.PathValue`. Wrap the body with `http.MaxBytesReader(w, r.Body, int64(d.MaxRequestBytes))` before `io.ReadAll`. A max-bytes error is 413. Decode the wrapper with `json.Decoder.DisallowUnknownFields`. PUT documents stay `json.RawMessage` until `Pipeline.Upsert`. An unknown wrapper field, a non-object body, or a reconcile id that is not a string is 400 `invalid_body` and writes nothing. Empty `external_ids` without `allow_empty: true` is 400 `invalid_body` with message `reconcile with an empty id list deletes every document for the provider; set allow_empty true to confirm`. Map pipeline errors to the status codes in the route-bodies decision. Write JSON with `Content-Type: application/json`. Duplicate the small error writer in this package; do not export `server.writeError`. Log one `ingest_batch` line with the run id and status counts.

    In `cmd/tributary/main.go` `serve`, after `server.New`, build an `embed.Embedder` only when `cfg.EmbedBaseURL` and `cfg.EmbedModel` are both set (`embed.New` with the existing embed settings and `cfg.EmbedAPIKey`). If `embed.New` fails, exit 1 with `tributary: embed: invalid configuration` and do not print the API key. Pass the `*store.Store` already opened for readiness (`st`, which is nil when the URL is empty or open failed) and the embedder (nil when unset) into `ingest.Register`. Do not open a second pool. Do not call `Migrate`. Extract the registration into `buildServer` in `cmd/tributary/serve.go` if that is what makes `cmd/tributary/serve_test.go` able to hit `srv.Handler()` without listening. That cmd test checks 401 and, with a nil store, 503. It uses `httptest` and no database. → verify: `go test ./internal/ingest/ ./cmd/tributary/ -count=1 -run 'TestHandlers|TestServeIngest'` passes.

12. **S7 failing test, then push.** Add `cmd/tributary/push_test.go`. The existing push branch returns exit 1 `not implemented`; the new test expects the behavior below, so it fails first. → verify: `go test ./cmd/tributary/ -count=1 -run TestPush` fails.

13. Implement `cmd/tributary/push.go` and replace the `push` arm in `run`. Flag set `push`, `ContinueOnError`, output discarded, same `--config` pattern as `serve`. `--url` defaults to `http://127.0.0.1:8080`. `--help` prints usage to stdout and returns 0. Extra positionals, a missing path, or a URL that is not absolute `http` or `https` return 2. Load config. An empty `cfg.DevToken` returns 1 `tributary: auth token is not configured` and does not dial. Trim one trailing slash on the URL.

    Read the path: a directory via `filepath.WalkDir`, files whose name ends in `.json`, skip a directory whose name starts with `.`, sort paths; a file ending in `.json` is one document; a file ending in `.jsonl` is one document per non-empty line. `bufio.Scanner` buffer must be at least `cfg.MaxDocumentBytes+1` so a legal document is not split. A single document larger than `max_document_bytes`, or a document that cannot fit in `max_request_bytes` with the wrapper, is a local `rejected` / `too_large` and is not sent. Pack other documents into PUTs of `{url}/v1/documents` that stay within both batch caps, preserving order. Header `Authorization: Bearer` plus the token and `Content-Type: application/json`. Use an `http.Client` with no `Timeout` and the process signal context. Do not add a client deadline. Stdout is one JSON object per input document, in order. Exit 0 only when every HTTP call returned 200 and every status is `created`, `updated`, or `unchanged` with no `embed_failed` reason. Exit 1 otherwise, with a short stderr line that does not include the token or response document text. Update the `usage` constant with a push-flags block. Leave `serve`, `migrate`, `embed`, no-arg, `version`, and unknown-command exits unchanged. The test uses `httptest.NewServer`, `t.Setenv("TRIBUTARY_AUTH__DEV_TOKEN", "canary-token")`, and a temp config file. Assert the bearer header, the batch split, stdout order, and that stderr does not contain `canary-token`. → verify: `go test ./cmd/tributary/ -count=1 -run 'TestPush|TestRun'` passes, including the old no-arg, version, and unknown-command cases.

14. **S8 docs.** Update every page that still says ingest or push is absent. Internal links are `/tributary/<slug>/` with a trailing slash. Do not prefix sidebar slugs. Do not edit the Decision section of `docs/src/content/docs/decisions/0005-ingest.md`. Replace its Consequences sentence so it no longer says task T09 will fill the pages. Do not add a new ADR: the settled decision is unchanged.

    Pages and what to make true:

    - `docs/src/content/docs/reference/ingest-api.md` — replace the planned stub. Document the four routes, the dev token, both batch caps, the per-document statuses and reason shape, `embedding: synchronous`, `pending_embedding` plus `embed_failed`, the empty reconcile guard, run statuses `running` / `completed` / `completed_with_errors`, and that a crashed run stays `running`.
    - `docs/src/content/docs/reference/cli.md` — add a `push` section (path kinds, `--url`, token env, exits). Leave only `eval` under Later commands.
    - `docs/src/content/docs/reference/configuration.md` — routes table gains the four ingest routes. The embeddings sentence that says to leave `base_url` empty until ingest is configured becomes: empty embed settings leave PUT at 503 `not_configured`; delete and reconcile still run. Drop the "(task T09)" aside on `TRIBUTARY_EMBED__API_KEY`.
    - `docs/src/content/docs/architecture.md` — the "What exists today" paragraph includes the ingest API. Search, chat, accounts, research, and evaluation stay later.
    - `docs/src/content/docs/getting-started.md` — ingest and `tributary push` exist. The sample corpus is still a later task. Do not say `samples/` is populated.
    - `docs/src/content/docs/self-hosting/index.md` — replace "when ingest lands (task T09)" with the present-tense embed keys and a link to the ingest API page.
    - `README.md` — product-code row mentions ingest and `push`. The samples-push paragraph says `tributary push` exists and `make samples-push` still waits on the sample corpus (T10). Do not change the `samples-push` Makefile recipe.
    - `docs/src/content/docs/decisions/index.md` and `0012-docs-and-samples.md` state a general rule. Leave them unless a sentence names the ingest page as still planned.

    → verify: `make docs` exits 0 with no `broken link` line. `grep -R "Task T09" docs/src/content/docs README.md` finds no leftover "T09 will fill" or "push is not implemented" claim. The Decision heading in `0005-ingest.md` is unchanged.

15. `make verify` after each slice, before the slice commit. Stage named paths only. Never `git add -A`. Do not push. Do not mark the INDEX `✅`. Do not start T10. → verify: `make verify` is green and `git status --short` is empty after the last slice.

### Tests to add

- `internal/config/config_test.go` — batch key defaults, env override, ceiling, non-integer, error does not echo the value.
- `internal/store/ingest_integration_test.go` — `//go:build integration`. Real Compose database. No embedder HTTP. Replace copies a vector for an unchanged hash; meta update keeps chunk rows; external-id list; run finish and read. Cleanup is local to the test provider.
- `internal/ingest/pipeline_test.go` — fake store and `embed.NewFake`. Unchanged means zero `Calls`. Summary-only edit means zero calls. One edited book chapter embeds only that chapter's `SearchText`. `Fake.Err` leaves `pending_embedding` and a later PUT completes it. A rejected sibling writes no row.
- `internal/ingest/pipeline_test.go` — delete cascade counts, not-found, bad slug, reconcile subset, empty list refused, `allow_empty` deletes documents only.
- `internal/ingest/handler_test.go` — `httptest` plus `auth.NewDevToken`. 401, 413 before decode, mixed 200, 409, 404, 503 when the store or embedder is nil, logs omit the token and fixture text.
- `cmd/tributary/serve_test.go` — `buildServer` handler: 401 and nil-store 503. No listen socket required if `Handler()` is used.
- `cmd/tributary/push_test.go` — `httptest` server, canary token via `t.Setenv`, batching, stdout JSON lines, exits 0, 1, and 2. No live URL.

### Commit subjects

1. `F01 T09 S1 Record the ingest API plan.`
2. `F01 T09 S2 Add the ingest batch limit keys.`
3. `F01 T09 S3 Add store queries for document replace.`
4. `F01 T09 S4 Add the document upsert pipeline.`
5. `F01 T09 S5 Add delete and provider reconcile.`
6. `F01 T09 S6 Add the ingest HTTP routes.`
7. `F01 T09 S7 Add the push command.`
8. `F01 T09 S8 Document the ingest API and push command.`

Execute may rewrite a sentence when a slice changes. It must not reuse an `S` id. Close-out is `/task-3-complete`, which uses the next free `S`.

### Verify commands

- `make verify` on every slice.
- `make test-integration` on S3 and again after S5. The embedder in those tests is `embed.NewFake`, or the store test has no embedder. Compose database only.
- `make docs` on S8.
- `go test ./internal/ingest/ ./internal/config/ ./cmd/tributary/ -count=1` uses `httptest` and `embed.NewFake` only.
- Do not run `tributary push` against Ollama, DeepInfra, or any other live embedding server. Do not curl a PUT that would call one. Do not start another project's containers.

### Risks / pitfalls

- `Fake.Calls` is appended before `Fake.Err` is returned. A failure test that expects zero calls is wrong; assert that no vector row was written.
- `http.MaxBytesReader` has to wrap the body before the JSON decoder. Checking the size after `io.ReadAll` of an unlimited body misses the requirement.
- Embedding inside `WithinTx` holds the transaction open for the HTTP call. The embed call stays after `Commit`.
- Replacing chunks by deleting them first drops embeddings. Copy vectors in `keep` before `ReplaceDocumentContent`, then reinsert the ones whose hash survived. Do not call the embedder for those hashes.
- An empty reconcile list deletes the provider's documents only when `allow_empty` is true. The default path deletes nothing.
- `InsertChunk` gains `RETURNING id`. `CreateDocument` must take the new return value in the same commit or the build breaks.
- A second `CreateDocument` for an existing id is still a `23505`. The pipeline uses `FindDocument` and the new update methods.
- Do not size a column from the contract's pre-NFC limits, and do not reorder `Validate` before the byte check.
- `serve` must keep using the readiness pool. A second `store.Open` would leak a pool.
- The dev token and the embedding API key never appear in a log line, an error string, or a commit.

### Pause points

- none. The dev token is the existing T02 middleware. Delete and reconcile are the feature under test against the local database. `git revert` removes the code. There is no new migration, credential store, or auth scheme.

### Out of scope

- Sample corpus, `samples/`, and changing the `make samples-push` recipe (T10).
- OpenAPI and `internal/api` (T16).
- A chunker v2, a chunking time cap, and any edit under `internal/chunk` except reading `Split`.
- A background embed worker, a startup sweep, and a resume of `running` runs.
- Activating an embedding set over a different active set, and an operator command that switches sets.
- Deleting providers, sources, or topic rows.
- Search, BM25 queries, and `/v1/whoami` behavior.
- A second auth scheme or a permission map (T26).
- Paid APIs and any container that is not this project's Compose database.

### Execute model recommendation

- medium/small. The SQL, statuses, retry rule, and CLI flags are fixed in this plan and in `.cursor/rules/decisions.mdc`. Execute follows them and does not redesign the pipeline.

## Test Plan

- Proven without T10 (fixtures from `internal/contract/testdata/`): unit tests with a store fake and a counting fake embedder (status per document, limits, rejection reasons, unchanged → zero embed calls, one edited paragraph → only affected chunks re-embedded, embed failure → `pending_embedding`); `httptest` handler tests (401 without token, JSON error shape, oversize request); integration tests (`//go:build integration`) against the local database for the transaction, delete cascade, reconcile removal and run status.
- Runtime: `make stack-up`, `tributary migrate`, `tributary serve`, `tributary push internal/contract/testdata/…` twice; the second run reports all `unchanged`.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it), `make test-integration`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] `PUT /v1/documents` returns per-document `created | updated | unchanged | rejected` with reasons and counts; a rejected document leaves no rows
- [x] Re-pushing unchanged documents reports `unchanged` with zero embedding calls; editing one paragraph re-embeds only the affected chunks
- [x] `DELETE /v1/documents` and reconcile remove documents with their sections, segments, chunks and embeddings, and report what was removed
- [x] An embedding failure leaves the document `pending_embedding`, and a later retry completes it; `GET /v1/ingest/runs/{id}` reports run status
- [x] `tributary push <dir|file.jsonl>` ingests through the API with the dev token and prints per-document status
- [x] Docs site: Reference → Ingest API and CLI (`push`) pages updated, plus configuration reference for new keys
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

- `make verify`: green at close-out 2026-12-02 (lint, `go test ./...`, build)
- `make test-integration`: green at close-out 2026-12-02 (Compose DB)
- `make docs`: green at close-out 2026-12-02 (no broken links)
- `go test ./internal/ingest/ ./internal/config/ ./cmd/tributary/ -count=1` (httptest and `embed.NewFake` only)
- Security checklist: dev-token auth on ingest routes; batch limits before decode; reconcile `allow_empty` guard; secrets env-only; token and document text absent from logs (handler tests); reviewed 2026-12-02
- Observability: `ingest_document` and `ingest_batch` slog JSON in handler and pipeline tests; no background worker
- Definition of done (`planning/checklists/definition-of-done.md`): applied 2026-12-02
- Docs check: ingest-api, configuration, CLI (`push`, `--url`), architecture, getting-started, self-hosting, and README match code (batch caps, synchronous embed after commit, `pending_embedding` retry, reconcile `allow_empty`, 409 on embedding-set mismatch, `serve` does not migrate). No page stated a false fact; no doc edits at close-out.

## Files Modified

- `internal/config/`, `tributary.example.yaml` — batch limit keys (S2)
- `queries/store.sql`, `internal/store/` — replace and run queries (S3)
- `internal/ingest/` — pipeline, HTTP handlers, identity (S4–S6)
- `cmd/tributary/` — serve wiring, push command (S6–S7)
- `docs/`, `README.md` — ingest and push reference (S8)
- `planning/phases/T09-ingest-api.md`, `INDEX.md`, `.cursor/rules/decisions.mdc` (S1)

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F01 T09 S1 Record the ingest API plan. | 36943c0 |
| S2 | F01 T09 S2 Add the ingest batch limit keys. | 32dc49b |
| S3 | F01 T09 S3 Add store queries for document replace. | 8ce442a |
| S4 | F01 T09 S4 Add the document upsert pipeline. | b1b9a5e |
| S5 | F01 T09 S5 Add delete and provider reconcile. | be1c10b |
| S6 | F01 T09 S6 Add the ingest HTTP routes. | 2630640 |
| S7 | F01 T09 S7 Add the push command. | 48fbf22 |
| S8 | F01 T09 S8 Document the ingest API and push command. | b03df94 |
| S8 | F01 T09 S8 Document the ingest API and push command. | 7376d0b |
| S9 | F01 T09 S9 Record close-out for the ingest API. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

**Automated (close-out):** `make test-integration` and `go test ./internal/ingest/ ./cmd/tributary/ -count=1` — Compose DB, `httptest`, and `embed.NewFake` only; no paid embedding host.

```bash
make stack-up
export TRIBUTARY_DB__URL='postgres://tributary:tributary@127.0.0.1:5432/tributary?sslmode=disable'
export TRIBUTARY_AUTH__DEV_TOKEN='dev-local'
# Copy tributary.example.yaml to tributary.yaml and set embed.base_url + embed.model to a local OpenAI-compatible server (for example Ollama on 127.0.0.1:11434), not a paid bulk host.
go run ./cmd/tributary migrate --config tributary.yaml
go run ./cmd/tributary serve --config tributary.yaml &
sleep 1
go run ./cmd/tributary push --config tributary.yaml internal/contract/testdata/accept/book.json
go run ./cmd/tributary push --config tributary.yaml internal/contract/testdata/accept/book.json
```

Success: first push stdout shows `status` `created` (or `updated` on rerun); second push shows every line `unchanged` with no `embed_failed`. `GET /readyz` stays 200 with `db` `ok`. Protected routes return 401 without the bearer token.

## Learnings

Dialectic: graph present (not refreshed); Mode A — no debugging triggers; Mode B — **Nothing to capture — session was routine.** Ingest behavior is in the docs reference pages and `decisions.mdc` from plan time; no new recognition class.

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*

Recorded by T06 close-out on 2026-12-02. `chunk.Split` does not bound its own cost. A sentence with no usable space is hard-split one rune-prefix count at a time, about 1.2 s per 1,000 code points, so a multi-megabyte spaceless document inside the 25 MB request limit would run for hours. The chunker v1 behavior is locked by golden files. If ingest needs a bound, this task sets it at the route, or records a decision before a chunker `v2`.

Recorded by T07 close-out on 2026-12-02. `internal/store.CreateDocument` writes provider, source, document, sections or segments, chunks, and topics in one transaction, but it is insert-only: a second create with the same provider and external id fails with SQLSTATE `23505`. It does not call `contract.Validate` or `chunk.Split`. Upsert, the unchanged-content check (per-chunk `content_hash` is stored), and reconcile still need queries here. `documents.embedding_state` is `text` with `CHECK (embedding_state IN ('pending_embedding', 'embedded'))` and defaults to `pending_embedding`. `FindDocument`, `DeleteDocument` (which cascades), and `SetEmbeddingState` exist. `serve` never migrates. Operators run `tributary migrate` first.

Recorded by `/task-1-plan` on 2026-12-02. Those store facts still hold, and `CreateDocument` stays insert-only. `internal/ingest` does not exist. `push` is still the exit-1 stub. Routes today are `GET /healthz`, `GET /readyz`, and `GET /v1/whoami`. `serve` already opens one pool for readiness when `TRIBUTARY_DB__URL` is set and does not migrate. There is no `http.MaxBytesReader` yet. `ingest.max_document_bytes` exists; the batch keys do not. `embed.NewFake` records `Calls` before returning `Err`. `book.json` splits into two chunks; chapter 1 hash is `64733ac8d98985d17723f0ce78d400c6248886266ca2789774d6a4d08f53c5df`. No new migration and no new module. The chunker time bound stays a later decision (see decisions.mdc). Size check failed the five-bullet rule and stayed one task as slices S2–S8.
