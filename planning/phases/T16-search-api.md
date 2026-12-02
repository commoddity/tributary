# T16 — Search HTTP API

**Status**: Done
**Feature**: F02
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T15
**Next**: T17
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Description

Delivers the v1 retrieval HTTP surface in `internal/api` — search, document metadata, policy-aware paged content, expand and facets — behind F01's dev-token middleware, plus the OpenAPI 3.1 contract at `openapi/tributary.yaml` kept in lockstep with the router by a test. It follows T15 because it exposes the finished pipeline (fused, reranked, diversified, policy-trimmed), and precedes the MCP server (T17), which reuses the same `Retriever` methods completed here.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-02 | planned | Pending | Planned | search HTTP, facets, OpenAPI; branch `T16-search-api` | task-1-plan |
| 2026-12-02 | started | Planned | InProgress | execution of the search HTTP API | task-2-execute |
| 2026-12-02 | completed | InProgress | Done | close-out; push skipped by human override | task-3-complete |

## Requirements

- [ ] `GET|POST /v1/search` → `{results: [{chunk_id, document_id, title, kind, source, authors, published_at, snippet, locator, deep_link, score, rank_sources: {bm25, vector, rerank}}], warnings: [], meta: {took_ms, reranked}}` (F02 D9)
- [ ] `GET /v1/documents/{id}` → metadata (F02 D9)
- [ ] `GET /v1/documents/{id}/content?section=&offset=&max_chars=` → paged text with `next_offset`, trimmed by the T14 policy helper (F02 D8, D9)
- [ ] `POST /v1/expand` → reading unit for a `chunk_id`, policy-trimmed (F02 D8, D9)
- [ ] `GET /v1/facets` → topics (with categories), sources, kinds, date histogram, counts (F02 D9)
- [ ] `Retriever` gains `Fetch` and `ListFacets` (internal calls untrimmed) (F02 D11)
- [ ] Boundary validation: limits on `q` length, page size, `max_chars`, filter values (exact limits chosen during `/task-1-plan`); JSON errors `{"error","message"}` (F02 Quality bar; F01 D5)
- [ ] Every route authenticated by the existing `internal/auth` dev-token middleware (F02 Constraint; F01 D9)
- [ ] OpenAPI 3.1 in `openapi/tributary.yaml`; a test fails when a registered route is missing from the spec; docs reference page generated from it (F02 D9, Quality bar)

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Suggested files: `internal/api/{search.go,documents.go,expand.go,facets.go,errors.go}`, `internal/api/openapi_test.go`, `openapi/tributary.yaml`, `queries/facets.sql`.
- Consider splitting: (a) search + OpenAPI + route↔spec test, (b) documents/content/expand/facets — decide in `/task-1-plan`.
- Read `.cursor/rules/retrieval.mdc`, `.cursor/rules/security.mdc`, `.cursor/rules/docs.mdc`, `.cursor/rules/go.mdc`.
- Pitfalls: if F01's ingest routes (T09) are not yet in the spec, the route↔spec test fails — add them or scope the test explicitly; `GET /v1/search` and `POST /v1/search` must parse the same filter set identically; `max_chars` paging must not split a UTF-8 rune.
- Reference: `planning/intents/F02.md` D8, D9, D11; `planning/checklists/security.md`.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-02
**Codebase snapshot:** `0711b00` on `T16-search-api` (opened from `T15-reranking`)
**Feature:** F02
**Execute model:** medium
**Behavior change:** yes
**Irreversible:** no

Size check: the requirements are nine behavior checks and the work touches HTTP handlers plus SQL aggregates. Autonomous mode keeps this one task and uses the slices below. Do not split the task and do not add MCP.

### Binding choices (T17 copies these)

- `search.Retriever` is `Search`, `Fetch`, `Expand`, `ListFacets`. `Search` and `Expand` stay free of `internal/policy` (`TestSearchDoesNotImportPolicy` must keep passing). `Fetch` returns untrimmed page text. HTTP trims snippets, content, and expand with `policy.Present` only.
- `chunk_id` in search JSON is `Hit.ChunkIDs[0]`. `source` on a search hit is the external id string already on `Hit.Source`. Document metadata `source` is the object `{id, name, url}`.
- Paging counts Unicode code points. `next_offset` advances by the untrimmed page. Policy never changes `next_offset`.
- No new config keys. Query length and page size reuse `search.max_query_bytes` and `search.keep`. `max_chars` and POST body size are constants in `internal/api`.
- No new module. Parse the spec with `go.yaml.in/yaml/v4`. Tests use `embed.NewFake`, `rerank.Fake`, and `httptest`. No paid API.

### Context for executor

Goal: expose the finished retriever over authenticated HTTP and lock the routes to `openapi/tributary.yaml`. `serve` today registers only health, readiness, whoami, and ingest. `search.New` is not called. `Retriever` has `Search` and `Expand` only. Hits have no title, authors, passage, or `took_ms`. There is no `internal/api/`, no `openapi/`, and no facet query. `policy.Present` exists and nothing in HTTP calls it. JSON errors are `{"error","message"}`. Protected routes use `server.Server.Handle`, which wraps `auth.NewDevToken`.

Key files:

- `internal/search/search.go`, `internal/search/assemble.go`, `internal/search/filters.go`, `internal/search/diversity.go`, `internal/search/rerank_test.go` (`memStore`)
- `internal/reading/unit.go` (`Unit`), `internal/reading/links.go` (`Link`, `Locator`)
- `internal/policy/policy.go` (`Present`, `Settings`, `Passage`)
- `internal/store/reading.go`, `internal/store/store.go` (`GetDocumentMeta`, `DocumentMeta`)
- `queries/reading.sql` (`GetReadingChunk`), new `queries/facets.sql`, `sqlc.yaml`, generated `internal/store/db/`
- `internal/server/server.go` (`New`, `Handle`, `writeError`)
- `internal/ingest/handler.go` (`Register`, `writeAPIError`, `FakeService`) as the pattern to copy
- `internal/auth/auth.go` (`NewDevToken`)
- `cmd/tributary/serve.go`, `cmd/tributary/serve_test.go`
- `internal/config/config.go` (fields already exist; do not add keys)
- `internal/rerank/voyage.go` (`New`, `Settings`)
- `openapi/tributary.yaml` (create)
- `docs/src/content/docs/reference/search-api.md`, `docs/src/content/docs/reference/configuration.md`, `README.md`
- Samples: `samples/articles/pg-21040-pigeons.json` (title `The Pigeons`, needle `Triburcio`, topic `fiction`, published `1921-01-01`) and `samples/books/pg-6737.json` (title `The Social Cancer`, section path `["Chapter I"]`, published `1912-01-01`)

Invariants:

- Validate at the HTTP boundary, then call the retriever. Map `*search.Error` to 400. Do not reimplement filter rules; call `Search`, which already calls `Validate`.
- User strings stay in SQL parameters. Facet SQL has no request text.
- One error shape. Do not put `err.Error()` in the response body.
- Info logs omit the query, the snippet, the page text, and the token. `component` is `api` on handler failures and `search` on the existing search log.
- Empty JSON arrays are `[]`, never `null`.
- `internal/search` does not import `internal/policy`.
- Stage named paths only. Do not `git add -A`. Do not reuse an `S` id.

### Limits and HTTP contract

Constants in `internal/api` (not config):

- `defaultMaxChars = 4000`, `maxMaxChars = 20000`, `maxSectionBytes = 256`, `maxSearchBody = 65536`, `maxExpandBody = 4096`
- Omitted `max_chars` becomes 4000. Explicit values outside 1–20000 are 400 `invalid_max_chars`.
- Omitted `offset` is 0. A negative or non-integer offset is 400 `invalid_offset`. An offset past the end is 200 with empty `text` and no `next_offset`.
- `section` is one query value, split on ` / ` (space, slash, space) into a path. Longer than 256 bytes is 400 `invalid_section`. Exact `slices.Equal` against `sections.path`. No match is 404 `not_found` / `section not found`. Omitted `section` joins every section in ordinal order with `\n\n`. A segment document (`content_kind == "segments"`) rejects a section filter with 400 `invalid_section` and otherwise joins segment text with `\n\n`.
- Omitted search `limit` is `SearchRequest.Limit == 0`, meaning `Settings.Keep`. An explicit limit outside 1–`Settings.Keep` is 400 `invalid_limit` before any embedder call. `Validate` rejects `Limit < 0` or `Limit > 20` with `CodeInvalidLimit`. `Search` rejects `Limit > Settings.Keep`. After `Diversify`, if `Limit > 0`, keep that many hits.
- POST bodies use `http.MaxBytesReader`. Any read error is 413 `too_large` / `request body too large`. `Content-Type` must be empty or have prefix `application/json`, else 400 `invalid_body`. Decode with `DisallowUnknownFields`.
- Allowed GET search keys only: `q`, `limit`, `kind`, `topic`, `source`, `document_id`, `language`, `provider`, `published_after`, `published_before`. Any other key is 400 `invalid_body`. Repeated `kind`, `topic`, `source`, and `document_id` build the slices. Dates are RFC3339. POST JSON uses `q`, `limit`, `kinds`, `topics`, `sources`, `document_ids`, `language`, `provider`, `published_after`, `published_before`. Both paths produce one `SearchRequest` and nothing else.
- `q` empty or too long stays `empty_query` / `query_too_long` from `search.Validate` (max bytes are `Settings.MaxQueryBytes`, default 2000).

Search JSON:

```json
{"results":[{"chunk_id":1,"document_id":2,"title":"The Pigeons","kind":"article","source":"pg-21040","authors":["Henrique Coelho Netto"],"published_at":"1921-01-01T00:00:00Z","snippet":"...","locator":{"document_id":2,"section_path":[],"char_start":0,"char_end":10},"deep_link":"https://example.test/#:~:text=a,b","score":0.1,"rank_sources":{"bm25":{"rank":1,"score":1.5},"vector":null,"rerank":null}}],"warnings":[],"meta":{"took_ms":3,"reranked":false}}
```

`rank_sources` always has the three keys; a missing branch is `null`. Each present branch is `{"rank": int, "score": float}`. `snippet` is `policy.Present` on `Hit.Passage` with `Hit.CanonicalURL` and `Hit.DeepLink`. `warnings` is `SearchResponse.Warnings` (only `rerank_degraded`). `meta.took_ms` is `SearchResponse.TookMS`. `meta.reranked` is `SearchResponse.Reranked`.

Document JSON (`GET /v1/documents/{id}`): `id`, `title`, `kind`, `authors`, `source` `{id, name, url}`, `published_at`, `language`, `canonical_url`, `media_url`, `topics` `[{slug, name, category}]`. No passage text. Call `Fetch` with `MaxChars: 0`.

Content JSON: `document_id`, `section` (the path, or `null` when the query omitted it), `offset`, `text`, `next_offset` (omit the key when nil), `truncated`, `deep_link`. `text` and `truncated` and `deep_link` come from `policy.Present` on the untrimmed page. The deep link passed into `Present` is the one `Fetch` built with `reading.Link` (page text as `Passage`, document urls, section path when filtered).

Expand JSON (`POST /v1/expand` body `{"chunk_id": N}`): `chunk_id`, `title`, `kind`, `text`, `locator`, `deep_link`, `truncated`. `text` is `policy.Present` on `Unit.Text`. Add `CanonicalURL string` to `reading.Unit` and set it in `Expand` from the chunk row so `no_external_original` can see it. Do not put `canonical_url` in the expand JSON.

Facets JSON: `topics` `[{slug, name, category, count}]`, `sources` `[{id, name, count}]` where `id` is `sources.external_id`, `kinds` `[{kind, count}]`, `dates` `[{month, count}]` with `month` `YYYY-MM` in UTC, `counts` `{"documents": N}`. Counts are documents, not chunks. Sort topics and sources by id/slug ascending, kinds by kind, months by month. Empty corpus is empty arrays and `documents: 0`.

Status mapping in `internal/api/errors.go`:

| Status | `error` | `message` |
| --- | --- | --- |
| 400 | the `search.Code` string, or `invalid_body`, `invalid_offset`, `invalid_max_chars`, `invalid_section`, `invalid_chunk_id` | short fixed sentence, not `err.Error()` |
| 401 | left to `auth.NewDevToken` | `missing or invalid token` |
| 404 | `not_found` | `document not found`, `section not found`, or `chunk not found` |
| 413 | `too_large` | `request body too large` |
| 500 | `internal` | `internal error` |
| 503 | `not_configured` | `search is not configured` when the retriever is nil; `embeddings are not configured` when `errors.Is(err, search.ErrNotConfigured)` |

Sentinels, returned unwrapped: `search.ErrNotConfigured`, `search.ErrDocumentNotFound`, `search.ErrSectionNotFound`. Chunk misses stay `reading.ErrNotFound`.

Routes, all through `srv.Handle` except the public probes that already exist:

- `GET /v1/search` and `POST /v1/search`
- `GET /v1/documents/{id}`
- `GET /v1/documents/{id}/content`
- `POST /v1/expand`
- `GET /v1/facets`

### Steps

1. Add a failing limit and hit-field test in `internal/search/rerank_test.go` (the in-memory `memStore` and `New`). Cases: `Limit: 1` with `Keep: 12` returns one hit; `Limit: 13` with `Keep: 12` returns `*search.Error` and `CodeInvalidLimit` and does not call the embedder; a successful search sets `TookMS >= 0`, `Hit.Title` from `GetReadingChunk`, `Hit.Passage` from the chunk text, and `Hit.Authors` / `Hit.PublishedAt` once those fields exist. → verify: `go test ./internal/search/ -count=1 -run TestSearchLimit` fails because `Limit`, `TookMS`, or `Hit.Passage` is missing.

2. Implement that behavior. Add `Limit int` to `SearchRequest` and `CodeInvalidLimit Code = "invalid_limit"`. `Validate` rejects `Limit < 0` or `Limit > 20`. At the start of `Search`, after `Validate`, reject `Limit > s.options.Keep`. After `Diversify`, slice to `Limit` when it is positive. Set `SearchResponse.TookMS` from the same `time.Since(start).Milliseconds()` value the info log already writes. Extend `GetReadingChunk` in `queries/reading.sql` with `d.authors` and `d.published_at`. Run `make sqlc`. Map them in `internal/store/reading.go` (`Authors []string`, `PublishedAt time.Time` via `.Time.UTC()` as `GetDocumentMeta` already does). Copy `Title`, `Kind`, `Authors`, `PublishedAt`, `CanonicalURL`, and the joined passage onto `Hit` inside `Assemble`. Add those fields to `Hit` and to `store.ReadingDoc`. Do not add JSON tags to `Hit`. → verify: `go test ./internal/search/ ./internal/store/ -count=1` passes, and `TestSearchDoesNotImportPolicy` still passes.

3. Add a failing facet test `TestListFacetsSample` in `internal/search/search_integration_test.go` (`//go:build integration`). Ingest `articles/pg-21040-pigeons.json` and `books/pg-6737.json` the same way `TestSampleSearch` does (copy the local helpers; do not export them). Assert `counts.documents == 2`, a topic `fiction` / `Fiction` / `Literature`, kinds `article` and `book`, source ids `pg-21040` and `pg-6737`, and months `1921-01` and `1912-01`. → verify: `go test -tags integration ./internal/search/ -count=1 -run TestListFacetsSample` fails because `ListFacets` does not exist.

4. Add `queries/facets.sql` and `ListFacets` on `*search.Service`. Queries, all counts `::bigint`, no user text: `CountDocuments`; `FacetTopics` (slug, name, category, document count, `ORDER BY slug, id`); `FacetSources` (`sources.external_id`, name, document count, `ORDER BY external_id, id`); `FacetKinds` (`ORDER BY kind`); `FacetMonths` as `to_char(date_trunc('month', published_at AT TIME ZONE 'UTC'), 'YYYY-MM')` grouped by that expression and ordered by it. `make sqlc` in the same edit. Wrap them in `internal/store/facets.go`. Add the methods to `searchStore`. Give `memStore` zero-value stubs so `internal/search` compiles. `ListFacets` converts nil slices to empty slices. → verify: `TestListFacetsSample` passes and `go test ./internal/search/ ./internal/store/ -count=1` passes.

5. Add a failing `TestPageText` and `TestFetch` in `internal/search` (package `search`, no DB). `PageText("aé", 1, 1)` returns `"é"` and a nil next offset (the rune is not split). Offset past the end returns `"", nil`. `Fetch` with `MaxChars: 0` returns metadata and empty text and does not need sections. `Fetch` with section `Chapter I`, offset 0, `MaxChars` 2 on a stub section `aéxxx` returns `aé` and next offset 2. An unknown section returns `ErrSectionNotFound`. A missing document returns `ErrDocumentNotFound` when `GetDocumentMeta` wraps `pgx.ErrNoRows`. → verify: `go test ./internal/search/ -count=1 -run 'TestPageText|TestFetch'` fails to compile.

6. Implement `PageText` in `internal/search/page.go` and `Fetch` in `internal/search/fetch.go`. Types:

```go
type FetchRequest struct {
    DocumentID int64
    Section    []string
    Offset     int
    MaxChars   int
}

type DocumentInfo struct {
    ID           int64
    Title        string
    Kind         contract.Kind
    Authors      []string
    Source       contract.Source
    PublishedAt  time.Time
    Language     string
    CanonicalURL string
    MediaURL     string
    Topics       []contract.Topic
}

type FetchResult struct {
    Document   DocumentInfo
    Section    []string
    Offset     int
    Text       string
    NextOffset *int
    DeepLink   string
}
```

`MaxChars == 0` loads `GetDocumentMeta` only. Otherwise load sections or segments from `ContentKind`. Build `DeepLink` with `reading.Link` and the untrimmed page as `Passage`. Add `Fetch` and `ListFacets` to `Retriever`. Add `CanonicalURL` to `reading.Unit` and set it in `Expand`. A nil `s.embed` in `vectorCandidates`, before `ActiveEmbeddingSet`, returns `ErrNotConfigured`. → verify: the new search tests pass and `go test ./internal/reading/ ./internal/search/ -count=1` passes.

7. Add failing handler tests in `internal/api` as `package api_test`, using `server.New`, `auth.NewDevToken`, and `api.Register` with an exported `FakeRetriever` (func fields, `Called` counter), mirroring `internal/ingest/handler_test.go`. Table: missing token is 401 and `Called == 0`; `q` longer than the configured max is 400 `query_too_long`; `limit=99` is 400 `invalid_limit`; `kind=nope` is 400 `invalid_kind`; an unknown query key is 400 `invalid_body`; GET and POST with the same filters call `Search` with the same `SearchRequest`; a hit becomes the JSON shape above, with `snippet` equal to the policy quote under `quotes_only` and the full passage under `all`; nil retriever is 503 `not_configured` and does not panic. → verify: `go test ./internal/api/ -count=1 -run TestSearch` fails to compile.

8. Implement `internal/api/register.go`, `search.go`, `errors.go`, `fake.go`. `Deps` is `Retriever search.Retriever`, `Policy policy.Settings`, `Keep int`, `Log *slog.Logger`. `Register` attaches the six routes through `srv.Handle`. Initialize nil slices before encoding. On failure log `outcome=failure`, `operation=search`, `error_class`, and no query text. → verify: `TestSearch` passes.

9. Extend the handler tests before the new handlers: content and expand for `quotes_only`, `no_external_original`, and `all` (quote versus full text, and `next_offset` still advances by `max_chars` under `quotes_only`); `max_chars=0` and a split-rune request never appear (the rune case belongs in `TestPageText`); bad `chunk_id` is 400; unknown chunk is 404 `chunk not found`; unknown document is 404 `document not found`; facets JSON uses empty arrays. → verify: `go test ./internal/api/ -count=1 -run 'TestContent|TestExpand|TestFacets|TestDocument'` fails to compile or fails on a missing route.

10. Implement `documents.go`, `expand.go`, and `facets.go`. Content and expand call `policy.Present`. A `policy.Present` error is 500 `internal` and is logged with `error_class`, not the passage. → verify: those tests pass.

11. Add `TestRoutesMatchSpec` in `internal/api/openapi_test.go`. Record patterns on `server.Server`: append `GET /healthz` and `GET /readyz` in `New`, and append every `Handle` pattern. Export `Patterns() []string` as a copy. Export `CheckRoutes(spec []byte, patterns []string) error`. It unmarshals `paths` with `go.yaml.in/yaml/v4` and compares method plus path in both directions. Only `get`, `post`, `put`, `delete`, `patch`, `head` count as methods. A spec that drops one registered path must return an error (table case with a tiny YAML fixture). The committed-file case reads `../../openapi/tributary.yaml` and the patterns from a server that has `ingest.Register` (`FakeService`) and `api.Register`. → verify: `go test ./internal/api/ -count=1 -run TestRoutesMatchSpec` fails because the file is missing or a route is absent.

12. Write `openapi/tributary.yaml`, OpenAPI 3.1.0, `info.title` `Tributary`, `info.version` `0.1.0`. Global bearer `http` scheme. `GET /healthz` and `GET /readyz` set `security: []`. Include every pattern from step 11. Search, document, content, expand, and facets schemas match the JSON in this plan, including the error schema `{"error": string, "message": string}` and the listed status codes. Ingest operations match `internal/ingest/handler.go`: PUT/DELETE `documents`, POST `external_ids` and `allow_empty`, GET run id. Summaries only need to be true. Do not invent fields. → verify: `TestRoutesMatchSpec` passes, including the fixture that deletes one path.

13. Replace `docs/src/content/docs/reference/search-api.md`. Remove the planned-status sentence. Follow `docs/src/content/docs/reference/ingest-api.md`: one `##` heading per route, auth (`Authorization: Bearer`), the error shape, the limits above, rune paging, and the three `display.full_text` modes. Body links use the base prefix, including `[configuration](/tributary/reference/configuration/)`. Add the six routes to the table in `docs/src/content/docs/reference/configuration.md` under `## Routes that read this configuration`. In the Display section, state that search snippets, content, and expand use `display.full_text`. Update `README.md` line 59 so `serve` also answers search, document content, expand, and facets. Add `TestSearchPageNamesRoutes` which reads the markdown and requires the substrings `/v1/search`, `/v1/documents/{id}/content`, `/v1/expand`, `/v1/facets`, `quotes_only`, and `/tributary/reference/configuration/`. → verify: that test passes and `make docs` exits 0 with no `broken link` line.

14. Wire `cmd/tributary/serve.go`. When `st == nil`, still call `api.Register` with a nil retriever. When `st != nil`, build `search.Settings` from the existing config fields (`SearchBM25Limit`, `SearchVectorLimit`, `SearchRRFK`, `SearchKeep`, `SearchMaxPerDocument`, `SearchMaxPerSource`, `SearchMaxQueryBytes`, `ReadingTranscriptPad`, `LinksDenyHosts`, `SearchRerankCandidates`, `RerankTimeout`). If `RerankProvider == rerank.ProviderVoyage`, set `Reranker` from `rerank.New` with `BaseURL`, `Model`, `APIKey`, `Timeout`, `MaxDocTokens`, `MaxQueryTokens`, and `LogHandler` from the serve handler; return that error. Pass the embed client even when it is nil. `Policy` on `Deps` is `policy.Settings{FullText: cfg.DisplayFullText, QuoteWords: cfg.DisplayQuoteWords}`. `Keep` is `cfg.SearchKeep`. Extend `cmd/tributary/serve_test.go`: with a nil store, `GET /v1/search` without a token is 401, and with a token is 503 `not_configured`. → verify: `go test ./cmd/tributary/ ./internal/api/ ./internal/server/ -count=1` passes.

15. Write `internal/api/search_integration_test.go` and run it. → verify: `go test -tags integration ./internal/api/ -count=1 -run 'TestSearchSample|TestContentPages'` passes. The file is `//go:build integration`. Copy the database and ingest setup from `internal/search/search_integration_test.go` (`TEST_DATABASE_URL` default `postgres://tributary:tributary@127.0.0.1:5432/tributary?sslmode=disable`, `embed.NewFake`, provider rewritten to a random slug). `GET /v1/search?q=Triburcio` with the dev token returns a hit whose title is `The Pigeons`, whose `deep_link` contains `#:~:text=`, and whose `meta.reranked` is false when no reranker is installed. The same filters via POST return the same `document_id`s. `kind=book` drops the article. Content on `The Social Cancer` with `section=Chapter I`, `max_chars=500`, and `display.full_text=all` follows `next_offset` until it is absent, and the joined pages equal that section's text. `GET /v1/facets` includes `fiction`, `book`, `article`, `1912-01`, and `1921-01`.

16. Full gate. → verify: `make verify` is green and `make test-integration` is green. `make docs` is green if step 13 was the last docs edit and has not been re-run.

### Tests to add

- `TestSearchLimit` — limit cut, `invalid_limit`, `TookMS`, title, authors, passage (`internal/search/rerank_test.go`)
- `TestPageText`, `TestFetch` — rune boundary, section filter, missing document (`internal/search`)
- `TestListFacetsSample` — integration, two sample files (`internal/search/search_integration_test.go`)
- `TestSearch`, `TestDocument`, `TestContent`, `TestExpand`, `TestFacets` — httptest, fake retriever, auth, validation, policy table (`internal/api`, `package api_test`)
- `TestRoutesMatchSpec` — committed spec plus a fixture with one path removed (`internal/api/openapi_test.go`)
- `TestSearchPageNamesRoutes` — docs page names the routes
- `TestSearchSample`, `TestContentPages` — integration through HTTP (`internal/api/search_integration_test.go`)
- Serve nil-store 401 and 503 (`cmd/tributary/serve_test.go`)

### Commit subjects

1. `F02 T16 S1 Record the search HTTP plan.`
2. `F02 T16 S2 Add display fields and timing to search hits.`
3. `F02 T16 S3 Add the facet aggregate queries.`
4. `F02 T16 S4 Add untrimmed document fetch paging.`
5. `F02 T16 S5 Serve search with boundary checks.`
6. `F02 T16 S6 Serve document reads and corpus facets.`
7. `F02 T16 S7 Add the OpenAPI contract and the route lockstep test.`
8. `F02 T16 S8 Document the search HTTP API.`
9. `F02 T16 S9 Wire the retriever into serve.`

Stage named paths only. Do not use `git add -A`. Do not reuse an `S` id. The next subject is `S10`. Each product slice is red then green before its commit. `S1` is this plan file only.

### Verify commands

- `go test ./internal/search/ ./internal/reading/ ./internal/api/ ./internal/server/ ./cmd/tributary/ -count=1`
- `go test -tags integration ./internal/search/ ./internal/api/ -count=1`
- `make sqlc` after `queries/reading.sql` and `queries/facets.sql` (generated files are committed with the SQL)
- `make docs`
- `make verify`
- `make test-integration`

### Risks / pitfalls

- Adding `searchStore` methods breaks `memStore` until the same commit stubs them.
- `make sqlc` output is committed. Do not hand-edit `internal/store/db/`.
- A route-to-spec test fails until health, readiness, whoami, and the four ingest routes are in the spec. `HEAD /healthz` is not a registered pattern.
- `policy.Present` returns an error when a quote has an empty deep link. `Fetch` and `Expand` must set the link first. Sample articles use a canonical URL; sample books use `/read/{id}` unless `OmitReaderLink` is set. Leave `OmitReaderLink` false in `serve`.
- `quotes_only` shortens `text` and must not shorten the walk. The integration paging test uses `policy.All`.
- `GET /v1/documents/{id}` and `PUT /v1/documents` are different paths. Both belong in the spec.
- Do not log query text. The existing search debug log is the only place that records `query`.
- `json.Encoder` writes a trailing newline. Tests should `json.Unmarshal`.
- Integration helpers in package `search` are unexported. Copy the setup into the api integration test.

### Pause points

- none

### Out of scope

- MCP tools, `POST /mcp`, and the MCP docs page (T17)
- Rewriting `docs/src/content/docs/reference/ingest-api.md`
- New config keys, a new module, or a Starlight OpenAPI plugin
- OAuth, permissions, and the reader UI
- Fusion, diversity, and rerank algorithm changes
- A migration. Facets read tables from `migrations/00001_schema.sql`

### Execute model recommendation

- medium — the paths, types, limits, status codes, and JSON shapes are fixed above.

## Test Plan

- Without T17: `httptest` handler table tests with a fake `Retriever` (valid query, oversized `q`, bad page size, bad filter, missing token → 401, JSON error shape); policy table test per content endpoint × policy value; route↔spec test parsing `openapi/tributary.yaml`. Integration (`//go:build integration`, sample corpus): `GET /v1/search?q=…` returns expected passages; content pages through a long book section to `next_offset` exhaustion.
- Commands: `make verify`; `make test-integration`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] `GET /v1/search?q=…` over the sample corpus returns expected passages with locators, deep links and `meta`
- [x] Content paging walks a long book section with `next_offset`; output changes with `display.full_text`
- [x] Invalid input and missing auth return JSON errors with the right status codes
- [x] Removing a route from the spec makes the route↔spec test fail
- [x] Docs site search API reference page (from OpenAPI) and configuration reference are updated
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

- `go test ./internal/search/ ./internal/reading/ ./internal/api/ ./internal/server/ ./cmd/tributary/ -count=1` passed during `make verify`.
- `go test -tags integration ./internal/search/ ./internal/api/ -count=1` passed. `TestSearchSample` and `TestContentPages` passed.
- `make docs` exited 0 with no `broken link` line.
- `make verify` was green before each commit.
- `make test-integration` passed on the local Compose database. No paid API call.

### Close-out (2026-12-02)

- Toolchain present: Makefile `verify`, `lefthook.yml` invokes `make verify`, `.golangci.yml`.
- `make verify` green before close-out: golangci-lint 0 issues, `go test ./...` passed, `go build ./...` passed. Working tree was clean, so no product-fix commit.
- Definition of done: acceptance criteria checked; handler tests and `TestServeSearchNilStore` cover auth, validation, policy trimming, and a nil retriever; `TestRoutesMatchSpec` locks the router to `openapi/tributary.yaml`; the diff stays inside this task; no secrets or debug output; subjects match the machine check. `Fetch` and `ListFacets` extend `Retriever`. No new config keys.
- Security: reviewed. Query text, filters, section paths, and bodies are validated before use. Every new route uses `srv.Handle`, so the dev-token middleware rejects a missing token with 401 and does not call the retriever. User strings stay in existing search parameters; facet SQL has no request text. Failure logs name `operation` and `error_class` and omit the query, the page text, and the token. No new module. No migration. `git revert` undoes the branch.
- Observability: the HTTP request log records method, route pattern, status, and `outcome` (`error` at status 500 and above). Handler failures log `component=api`, `outcome=failure`, `operation`, and `error_class`. Search success still logs timings and counts on `component=search`, with query text only at debug.
- Dialectic: nothing to capture — session was routine. Code graph absent (`graphify-out/graph.json` does not exist). No candidate met a disposition destination. `retrieval.mdc` already requires the OpenAPI document to match the router and keeps query text at debug. `go.mdc` and `security.mdc` already cover the log shape and the boundary checks.
- Downstream: later stubs are not stale. T17 already treats the retriever as complete. README states that `serve` answers search, document content, expand, and facets. The search API page and the configuration route table match the routes, limits, and `display.full_text` modes. `FUTURE.md` does not state a search-route fact this task changed. Feature sweep: not last task.
- Manual test: handler tests passed. A process with no database, `TRIBUTARY_HTTP__LISTEN=127.0.0.1:18080`, and `TRIBUTARY_AUTH__DEV_TOKEN` set returned 401 without a token, 503 `not_configured` with a token, and 400 `invalid_body` for an unknown query key.
- Push skipped by human override. The branch stays local.

## Files Modified

- `internal/search/search.go`, `internal/search/filters.go`, `internal/search/assemble.go`, `internal/search/diversity.go`, `internal/search/facets.go`, `internal/search/fetch.go`, `internal/search/page.go`
- `internal/search/rerank_test.go`, `internal/search/fetch_test.go`, `internal/search/search_integration_test.go`
- `internal/reading/unit.go`
- `queries/reading.sql`, `queries/facets.sql`, `internal/store/reading.go`, `internal/store/facets.go`, `internal/store/db/reading.sql.go`, `internal/store/db/facets.sql.go`, `internal/store/db/querier.go`
- `internal/api/register.go`, `internal/api/search.go`, `internal/api/documents.go`, `internal/api/expand.go`, `internal/api/facets.go`, `internal/api/errors.go`, `internal/api/fake.go`, `internal/api/openapi.go`
- `internal/api/search_test.go`, `internal/api/documents_test.go`, `internal/api/openapi_test.go`, `internal/api/docs_test.go`, `internal/api/search_integration_test.go`
- `internal/server/server.go`, `cmd/tributary/serve.go`, `cmd/tributary/serve_test.go`
- `openapi/tributary.yaml`
- `docs/src/content/docs/reference/search-api.md`, `docs/src/content/docs/reference/configuration.md`, `README.md`
- `planning/phases/T16-search-api.md`, `planning/phases/INDEX.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F02 T16 S1 Record the search HTTP plan. | f0d015b |
| S2 | F02 T16 S2 Add display fields and timing to search hits. | abc98f6 |
| S3 | F02 T16 S3 Add the facet aggregate queries. | bddb6ad |
| S4 | F02 T16 S4 Add untrimmed document fetch paging. | 74eb613 |
| S5 | F02 T16 S5 Serve search with boundary checks. | a4bbcd0 |
| S6 | F02 T16 S6 Serve document reads and corpus facets. | 01e95f1 |
| S7 | F02 T16 S7 Add the OpenAPI contract and the route lockstep test. | 3a298c3 |
| S8 | F02 T16 S8 Document the search HTTP API. | 3f844c0 |
| S9 | F02 T16 S9 Wire the retriever into serve. | a2d484e |
| S10 | F02 T16 S10 Add the sample HTTP retrieval tests. | be897a5 |
| S11 | F02 T16 S11 Record close-out for the search HTTP API. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

Without a database, `serve` still mounts the routes and answers 503 when search is not configured.

```bash
TRIBUTARY_AUTH__DEV_TOKEN=dev-token TRIBUTARY_HTTP__LISTEN=127.0.0.1:18080 \
  go run ./cmd/tributary serve --config tributary.example.yaml
```

In another shell:

```bash
curl -sS -D - -o /dev/null 'http://127.0.0.1:18080/v1/search?q=Triburcio'
curl -sS -H 'Authorization: Bearer dev-token' 'http://127.0.0.1:18080/v1/search?q=Triburcio'
curl -sS -H 'Authorization: Bearer dev-token' 'http://127.0.0.1:18080/v1/search?q=a&nope=1'
```

Success: the first response is 401 `{"error":"unauthorized","message":"missing or invalid token"}`. The second is 503 `{"error":"not_configured","message":"search is not configured"}`. The third is 400 `{"error":"invalid_body","message":"invalid request body"}`. The log lines use the route pattern, not the query string. Stop the process with Ctrl-C.

Handler coverage, including policy trimming and the OpenAPI lockstep, is:

```bash
go test ./internal/api/ ./cmd/tributary/ -count=1 -run 'TestSearch$|TestDocument$|TestContent$|TestExpand$|TestFacets$|TestRoutesMatchSpec$|TestSearchPageNamesRoutes$|TestServeSearchNilStore$'
```

Success: both packages pass. With the local Compose database already loaded, `go test -tags integration ./internal/api/ -count=1 -run 'TestSearchSample|TestContentPages'` returns the sample hit for `Triburcio` and walks `Chapter I` until `next_offset` is absent.

## Learnings

- Dialectic: nothing to capture — session was routine. The code graph is absent. `retrieval.mdc` already says the OpenAPI document matches the router and that query text is debug-only. `go.mdc` already requires success and failure to be distinct outcomes, with the operation and error class on a failure. `security.mdc` already requires boundary validation and one error shape.

## Reality notes

Recorded by `/task-1-plan` on 2026-12-02. T15 did not leave a downstream correction. `internal/api/` and `openapi/` do not exist. `Retriever` is `Search` and `Expand` only. `serve` does not construct `search.New`. `Hit` has no title, authors, passage, or snippet. `took_ms` is only a log attribute. `policy.Present` is unused by HTTP. Ingest routes, `GET /healthz`, `GET /readyz`, and `GET /v1/whoami` already exist and must be in the spec or the lockstep test fails. `queries/facets.sql` does not exist. `GetDocumentMeta` and `ListReadingSections` do. The search docs page is still the planned stub.
