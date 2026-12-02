# T17 — MCP server

**Status**: Done
**Feature**: F02
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T16
**Next**: T18
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Description

Delivers `internal/mcp`: a stateless streamable-HTTP MCP server at `POST /mcp` built on the official Go SDK, exposing four read-only tools (`search`, `fetch`, `expand`, `list_facets`) over the same `Retriever` and policy helper as the HTTP API, behind the shared auth middleware. It follows T16 because the `Retriever` is complete there, and is the last F02 surface before the holistic proof (T18).

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-02 | planned | Pending | Planned | execution plan | task-1-plan |
| 2026-12-02 | started | Planned | InProgress | execution of the MCP server | task-2-execute |
| 2026-12-02 | completed | InProgress | Done | close-out | task-3-complete |

## Requirements

- [x] `github.com/modelcontextprotocol/go-sdk` v1.9+, streamable HTTP at `POST /mcp` with `Stateless: true` and JSON responses; protocol 2026-07-28 (`server/discover`) with 2025-11-25 compatibility as the SDK provides (F02 D10)
- [x] `search`: `query` + optional filters → results with `id`, `title`, `url` (deep link), `snippet`, `locator`, `score`, `kind`, `source`, `date`; structured content plus the same JSON as text (F02 D10)
- [x] `fetch`: `id` → `{id, title, text, url, metadata}`; `offset`/`max_chars` paging with `next_offset`; policy-trimmed (F02 D8, D10)
- [x] `expand`: `chunk_id` → reading unit with locator, policy-trimmed; `list_facets`: topics, sources, kinds, date range (F02 D10)
- [x] All tools annotated read-only with neutral descriptions; tool arguments validated with the same limits as T16 (F02 D10, Quality bar)
- [x] Config `mcp.name` (default `tributary`) and `mcp.instructions` (generic search → fetch workflow and citation expectations) (F02 D10)
- [x] Bearer token through the shared `internal/auth` middleware (dev token now) (F02 D10)

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Suggested files: `internal/mcp/{server.go,tools.go,tools_test.go,http_test.go}`; mount in `internal/server`.
- Read `.cursor/rules/mcp-go-sdk.mdc` (stateless handler options, tool annotations, in-memory transport, protocol versions). Re-open its Docs URL before relying on an API detail.
- Read `.cursor/rules/retrieval.mdc`, `.cursor/rules/security.mdc`, `.cursor/rules/go.mdc`.
- Pitfalls: the SDK's typed tool handlers infer JSON Schema from Go structs — keep argument structs explicit and bounded; stateless mode means no per-session state; auth middleware must wrap the SDK handler, not run inside a tool.
- Reference: `planning/intents/F02.md` D10, D11; MCP specification 2026-07-28.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-02
**Codebase snapshot:** `c06a271` on `T17-mcp-server` (opened from `T16-search-api`)
**Feature:** F02
**Execute model:** medium
**Behavior change:** yes
**Irreversible:** no

Size check: the title is one capability. The behavior criteria are listing and calling the four tools, paging `fetch` under the display policy, and rejecting a missing bearer token. Config and the docs page belong to that surface. Autonomous mode keeps this one task and uses the slices below. Do not split the task.

### Binding choices

- `search.Retriever` stays `Search`, `Fetch`, `Expand`, `ListFacets`. Do not add a method and do not import `internal/policy` from `internal/search`. `Fetch` and `Expand` stay untrimmed. MCP trims with `policy.Present` after those calls, the same way `internal/api` does.
- `list_facets` returns the existing month histogram. The stub’s “date range” is `dates: [{month, count}]` plus `counts.documents`. Do not add a min/max query or a migration.
- Search tool field `id` is the decimal document id (`strconv.FormatInt(Hit.DocumentID, 10)`), which is the `fetch` argument. `chunk_id` is `Hit.ChunkIDs[0]` so `expand` can be called. `url` is the deep link after `policy.Present`. `source` is the external id string on `Hit.Source`. `date` is `PublishedAt.UTC()` in RFC3339, omitted when the time is zero. `snippet` is `policy.Present` on `Hit.Passage`.
- `fetch` has no section argument. It pages the whole document (`FetchRequest.Section == nil`). `next_offset` is the untrimmed cursor from `Fetch`. Policy never changes it.
- A tool failure is a plain `error` from `mcp.AddTool`’s handler, so the SDK sets `IsError`. Do not return `*jsonrpc.Error`. A nil retriever is that tool error with the text `search is not configured`, and the HTTP status of the POST stays 200. It is not the HTTP 503 used by `/v1/search`.
- Auth is `server.Handle`, which wraps `auth.NewDevToken`. There is no permission helper and no 403 path. `mcp:read` waits for F04. Do not add one here. The spoke’s 403 sentence is ahead of the code; the intent wins.
- `POST /mcp` is not an OpenAPI route. `mcp.Register` is not called from `TestRoutesMatchSpec`. Do not add `/mcp` to `openapi/tributary.yaml`.
- Pin `github.com/modelcontextprotocol/go-sdk` v1.9.0. The spoke already exists. Do not edit `.cursor/rules/`. Do not import `github.com/google/jsonschema-go`; the SDK infers schemas.
- No paid API. Tests use `httptest`, the SDK in-memory transport, `api` is not imported, and a local fake retriever. Integration uses `embed.NewFake` and the Compose database.

### Context for executor

Goal: expose the finished retriever as four read-only MCP tools on stateless streamable HTTP at `/mcp`, behind the development bearer token, with `mcp.name` and `mcp.instructions` in config. `internal/mcp` does not exist. `go.mod` does not require the SDK. `serve` registers ingest and the search API only. `policy.Present` is already what trims HTTP snippets, content, and expand.

Key files:

- `internal/search/search.go` (`Retriever`), `internal/search/filters.go` (`SearchRequest`, `Validate`, `*search.Error`), `internal/search/fetch.go` (`FetchRequest`, `FetchResult`, `DocumentInfo`), `internal/search/facets.go` (`Facets`), `internal/search/diversity.go` (`Hit`), `internal/search/page.go` (`PageText`)
- `internal/reading/unit.go` (`Unit`), `internal/reading/links.go` (`Locator`)
- `internal/policy/policy.go` (`Present`, `Settings`, `Passage`, `Text.Body`, `DeepLink`, `Truncated`)
- `internal/api/errors.go` (fixed sentences to copy), `internal/api/register.go` (limits), `internal/api/fake.go` (the shape of a scripted retriever; do not import `internal/api` from `internal/mcp`)
- `internal/server/server.go` (`Handle`, `Handler`), `internal/auth/auth.go` (`NewDevToken`)
- `internal/config/config.go`, `internal/config/config_test.go`, `tributary.example.yaml`
- `cmd/tributary/serve.go`, `cmd/tributary/serve_test.go`
- `internal/logx/logx.go` (`WithComponent`)
- `docs/src/content/docs/reference/mcp.md` (stub), `docs/src/content/docs/reference/configuration.md`, `docs/src/content/docs/concepts/display-policy.md`, `README.md`
- Samples already used by HTTP tests: `samples/articles/pg-21040-pigeons.json` (title `The Pigeons`, query `Triburcio`) and `samples/books/pg-6737.json` (title `The Social Cancer`)

Invariants:

- Validate tool arguments, then call the retriever. Filter rules stay in `Search` / `search.Validate`. Do not reimplement topic, kind, or date-order checks.
- One tool-error sentence, copied from the HTTP messages below. Do not put `err.Error()` in the tool text.
- Info logs omit the query, the snippet, the page text, the tool arguments, and the token. `component` is `mcp`.
- Empty JSON arrays are `[]`, never `null`.
- `Stateless: true` and `JSONResponse: true`. Leave `DisableLocalhostProtection` false and `MaxRequestBodyBytes` at 0 (the SDK’s 4 MiB default). Do not set `SupportedProtocolVersions`. Do not wrap `http.NewCrossOriginProtection`.
- Stage named paths only. Do not `git add -A`. Do not reuse an `S` id. Do not push.

SDK facts checked against v1.9.0 on 2026-12-02 (raw `mcp/tool.go`, `mcp/server.go`, `mcp/streamable.go`, `mcp/protocol.go`, and the 2026-07-28 changelog). If a symbol below is missing in that module, stop and send the plan back. Do not invent a replacement.

- `mcp.AddTool[In, Out](srv, &mcp.Tool{...}, handler)`. Handler: `func(context.Context, *mcp.CallToolRequest, In) (*mcp.CallToolResult, Out, error)`. A plain `error` becomes `IsError`. `*jsonrpc.Error` stays a protocol error.
- Returning `nil, out, nil` lets the SDK set `StructuredContent` and one JSON text block. Do not set either yourself.
- `In` is a struct. Field text comes from `jsonschema` tags. `AddTool` panics on a bad schema, so register only from `NewServer`.
- `mcp.NewServer(&mcp.Implementation{Name, Version}, &mcp.ServerOptions{Instructions})`. Version is the constant `0.1.0` in `internal/mcp`, not a config key.
- `mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return srv }, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})`.
- `mcp.NewInMemoryTransports()` for tool tests. Connect the server session, then the client. Client: `mcp.NewClient(&mcp.Implementation{Name: "test", Version: "v0.0.0"}, nil)` and `Connect`. Call `CallTool` with `&mcp.CallToolParams{Name, Arguments: map[string]any{...}}`.
- HTTP client: `&mcp.StreamableClientTransport{Endpoint, HTTPClient}` against `httptest`. The SDK client sends `Content-Type: application/json` and an `Accept` that lists both `application/json` and `text/event-stream`. Do not hand-roll JSON-RPC.
- `mcp.SupportedProtocolVersions()` includes `2026-07-28` and `2025-11-25`. Those two strings are unexported constants. Assert through `SupportedProtocolVersions()`.

### Limits and tool contract

Constants in `internal/mcp` (not config), same numbers as `internal/api`:

- omitted `max_chars` is 4000; an explicit value outside 1–20000 is the tool error `max_chars is out of range` (`invalid_max_chars`)
- omitted `offset` is 0; a negative offset is `offset is invalid` (`invalid_offset`)
- omitted `limit` is `SearchRequest.Limit == 0` (the retriever applies `search.keep`); an explicit limit outside 1–`Deps.Keep` is `limit is out of range` (`invalid_limit`) and does not call `Search`
- `id` must be a canonical base-10 int64 greater than 0 (`strconv.ParseInt(id, 10, 64)` and `id == strconv.FormatInt(n, 10)`). Anything else is `document id is invalid` (`invalid_document_id`) and does not call `Fetch`
- `chunk_id` must be greater than 0. Otherwise `chunk id is invalid` (`invalid_chunk_id`) and does not call `Expand`
- `published_after` and `published_before` are empty or RFC3339. A bad value is `dates are invalid` (`invalid_dates`) and does not call `Search`. Store the parsed time in UTC

Tool descriptions, all with `Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}` and no other annotation fields:

- `search`: `Search passages by a natural-language query and optional filters.`
- `fetch`: `Read one page of a document by id.`
- `expand`: `Read the section or window that contains a chunk.`
- `list_facets`: `List topics, sources, kinds, and publication months.`

Search input:

```go
type searchIn struct {
    Query           string   `json:"query" jsonschema:"natural-language query"`
    Limit           *int     `json:"limit,omitempty" jsonschema:"maximum hits, from 1 to the configured keep"`
    Kinds           []string `json:"kinds,omitempty"`
    Topics          []string `json:"topics,omitempty"`
    Sources         []string `json:"sources,omitempty"`
    DocumentIDs     []int64  `json:"document_ids,omitempty"`
    Language        string   `json:"language,omitempty"`
    Provider        string   `json:"provider,omitempty"`
    PublishedAfter  string   `json:"published_after,omitempty" jsonschema:"RFC3339 timestamp"`
    PublishedBefore string   `json:"published_before,omitempty" jsonschema:"RFC3339 timestamp"`
}
```

Map onto `search.SearchRequest`: `Query` from `query`, slices and `Language` / `Provider` copied, dates as above, `Limit` 0 when the pointer is nil. Do not accept `q`, `kind`, or `document_id`. An unknown JSON field is a schema tool error and does not call the retriever.

Search output:

```go
type searchOut struct {
    Results  []searchHit `json:"results"`
    Warnings []string    `json:"warnings"`
}
type searchHit struct {
    ID      string          `json:"id"`
    ChunkID int64           `json:"chunk_id"`
    Title   string          `json:"title"`
    URL     string          `json:"url"`
    Snippet string          `json:"snippet"`
    Locator reading.Locator `json:"locator"`
    Score   float64         `json:"score"`
    Kind    string          `json:"kind"`
    Source  string          `json:"source"`
    Date    string          `json:"date,omitempty"`
}
```

`warnings` is `SearchResponse.Warnings`, with nil replaced by an empty slice. Do not add `rank_sources`, `authors`, or `took_ms`. A hit with no chunk id returns the tool error `internal error` (`empty_chunk_ids`) and does not include passage text.

Fetch input is `id`, optional `offset`, optional `max_chars`. Fetch output:

```go
type fetchOut struct {
    ID         string    `json:"id"`
    Title      string    `json:"title"`
    Text       string    `json:"text"`
    URL        string    `json:"url"`
    Metadata   fetchMeta `json:"metadata"`
    NextOffset *int      `json:"next_offset,omitempty"`
}
```

`text` is `policy.Present(...).Body()` on `FetchResult.Text` with `Document.CanonicalURL` and `FetchResult.DeepLink`. `url` is `Text.DeepLink()`. `metadata` is `kind`, `authors`, `source` `{id, name, url}`, `published_at` (RFC3339 UTC, omit when zero), `language`, `canonical_url`, `media_url`, `topics` `[{slug, name, category}]`, `offset`, `truncated`. `authors` and `topics` are empty slices, never null. Do not embed `contract.Source` or `contract.Topic`; they have no JSON tags. `next_offset` is copied from `FetchResult`.

Expand input is `chunk_id`. Output matches the HTTP expand body: `chunk_id`, `title`, `kind`, `text`, `locator`, `deep_link`, `truncated`. `text` is `policy.Present` on `Unit.Text` with `Unit.CanonicalURL` and `Unit.DeepLink`. Do not put `canonical_url` or `citation` in the output.

`list_facets` input is an empty struct. Output matches `GET /v1/facets`: `topics` `{slug, name, category, count}`, `sources` `{id, name, count}`, `kinds` `{kind, count}`, `dates` `{month, count}`, `counts` `{documents}`. Nil slices become empty slices.

Tool-error text, and the `error_class` logged with it:

| Condition | `error_class` | Text |
| --- | --- | --- |
| `*search.Error` | `string(se.Code)` | the matching sentence: `query is empty`, `query is too long`, `kind is invalid`, `topic is invalid`, `source is invalid`, `language is invalid`, `provider is invalid`, `document id is invalid`, `dates are invalid`, `limit is out of range`, `section is invalid`; any other code is `invalid request` |
| nil retriever | `not_configured` | `search is not configured` |
| `search.ErrNotConfigured` | `not_configured` | `embeddings are not configured` |
| `search.ErrDocumentNotFound` | `not_found` | `document not found` |
| `reading.ErrNotFound` | `not_found` | `chunk not found` |
| bad `id`, `offset`, `max_chars`, `chunk_id`, or explicit `limit` | the class named above | the sentence named above |
| `policy.Present` error or any other error | `internal` | `internal error` |

Log each of those with `log.Info(operation, "outcome", "failure", "operation", operation, "error_class", class)` where `operation` is the tool name. No success log in this package. The HTTP access log already records method, route, and status. `component=mcp` comes from `logx.WithComponent`.

Config keys, added through `allowed`, `defaults`, `envKeys`, and `loadMCP` called from `load` after `loadRerank`:

- `mcp.name`, default `tributary`, env `TRIBUTARY_MCP__NAME`. Length 1–64 bytes. Every byte must be in the existing `labelChars` set. Else `config: invalid mcp.name`.
- `mcp.instructions`, env `TRIBUTARY_MCP__INSTRUCTIONS`. Store `strings.TrimSpace`. Length after trim is 1–2000 bytes. Else `config: invalid mcp.instructions`.

Default instructions, exactly this sentence:

`Search the corpus, then fetch a document by its id to read a page. Call expand with a chunk_id to read the surrounding section. Cite the title and the url returned by the tool. Verbatim text follows the server display policy and may be shorter than the stored passage.`

Config errors must not contain the rejected value. `Config` fields are `MCPName` and `MCPInstructions`. They are not secrets.

Mount: `srv.Handle("/mcp", handler)` with no method, so an authenticated GET or DELETE reaches the SDK. The SDK returns 405 for those methods. A missing or wrong token is 401 from `auth.NewDevToken` and does not call a tool. `server.Patterns()` gains `/mcp` only on servers that call `mcp.Register`.

### Steps

1. In `internal/config/config_test.go`, extend the `defaults` literal with `MCPName: "tributary"` and `MCPInstructions` set to the sentence above. Add a case `mcp:\n  name: bad canary\n` whose error contains `mcp.name` and does not contain `canary`. Add a case whose instruction is 2001 bytes and whose error contains `mcp.instructions` and does not contain that value. Add `TRIBUTARY_MCP__NAME=renamed` expecting `MCPName == "renamed"`. → verify: `go test ./internal/config/ -count=1 -run 'TestLoad$'` fails because the loaded name is empty, and the bad-name case fails with `unknown key "mcp"`.

2. Add the two keys. `loadMCP` trims instructions and enforces the limits above. Put the same block in `tributary.example.yaml` after `rerank`, as a folded or plain string that trims to the default sentence. → verify: `go test ./internal/config/ -count=1` passes, including the example-file case.

3. Add `TestTools` in `internal/mcp/tools_test.go` (`package mcp_test`) before the production handlers exist. Run `go get github.com/modelcontextprotocol/go-sdk@v1.9.0` in this slice so the test can import `mcp`. The test builds `mcp.NewServer` (the name to export) with a scripted `search.Retriever` defined in the test file, `policy.Settings{FullText: policy.QuotesOnly, QuoteWords: 60}`, `Keep: 12`, name `tributary`, and the default instructions. In-memory client: `ListTools` returns exactly `search`, `fetch`, `expand`, `list_facets`, each with `ReadOnlyHint` true. `SupportedProtocolVersions()` contains `2026-07-28` and `2025-11-25`. Initialize reports that name and those instructions. Cases: `search` with `query` `pigeons` calls `Search` once with `Query == "pigeons"` and returns `id`, `chunk_id`, `url`, a snippet of at most 60 words, and `warnings: []`; `kind: "nope"` is `IsError` with text `kind is invalid` and does not need a second assertion on HTTP; `limit: 13` does not call `Search`; `query` longer than 2000 bytes is `query is too long` when the fake calls `search.Validate(req, 2000)`; an unknown argument `extra` is `IsError` and `Called == 0`; `fetch` with `id` `7`, a 61-word page, and `max_chars` 4000 returns a 60-word `text`, `truncated` true, and a nil `next_offset`; the same page under `policy.All` returns all 61 words; `no_external_original` quotes when `CanonicalURL` is `https://example.test/a` and returns the full page when it is empty; `offset` `-1` and `max_chars` `0` are `IsError` and do not call `Fetch`; paging a 10-rune page with `max_chars` 4 walks `next_offset` 4 then 8 then absent, and the joined untrimmed pages equal the original while each `quotes_only` text stays within 60 words; `expand` trims the same three ways and a zero `chunk_id` does not call `Expand`; unknown chunk text is `chunk not found`; `list_facets` returns empty arrays, not nulls, and one topic round-trips `slug` and `month`. A nil retriever’s `search` is `IsError` text `search is not configured`. → verify: `go test ./internal/mcp/ -count=1 -run TestTools` fails to compile because `NewServer` or the tools are missing.

4. Implement `internal/mcp/server.go` and `internal/mcp/tools.go` through `NewServer` only. `NewServer` registers the four tools and returns `*mcp.Server`. Map errors with the table above. Initialize nil slices before return. Do not mount HTTP yet. → verify: `TestTools` passes and `go test ./internal/search/ ./internal/api/ -count=1` still passes.

5. Add `TestHTTP` in `internal/mcp/http_test.go` before `Register` exists. `server.New` with `auth.NewDevToken("dev-token")`, then `mcp.Register`. `POST /mcp` with no header is 401 `{"error":"unauthorized","message":"missing or invalid token"}` and `Called == 0`. A wrong token is the same. With `Authorization: Bearer dev-token`, the SDK streamable client calls `search` and gets one result. `GET /mcp` with the token is 405. `srv.Patterns()` contains `/mcp`. → verify: `go test ./internal/mcp/ -count=1 -run TestHTTP` fails to compile because `Register` is missing. Then add `Register`: it calls `NewServer` and `srv.Handle("/mcp", mcp.NewStreamableHTTPHandler(...))` with `Stateless: true` and `JSONResponse: true`. → verify: `TestHTTP` passes.

6. Add `TestMCPPage` in `internal/mcp/docs_test.go`. It reads `../../docs/src/content/docs/reference/mcp.md` and requires the substrings `POST /mcp`, `search`, `fetch`, `expand`, `list_facets`, `quotes_only`, `mcp.name`, `mcp.instructions`, `Authorization`, and `/tributary/reference/configuration/`. It reads `configuration.md` and requires `TRIBUTARY_MCP__NAME`, `TRIBUTARY_MCP__INSTRUCTIONS`, and `` `POST /mcp` ``. → verify: `go test ./internal/mcp/ -count=1 -run TestMCPPage` fails on the planned-status stub.

7. Replace `docs/src/content/docs/reference/mcp.md`. Remove the planned-status sentences. Frontmatter stays `title: MCP tools`. Document `POST /mcp`, stateless JSON responses, the bearer header, the 401 body, the four tools with the fields in this plan, the limits, `next_offset` advancing by the untrimmed page, and the three `display.full_text` modes. State that a tool error is JSON-RPC `isError` with the fixed sentence, while a missing token never reaches a tool. Include one setup example whose URL is `http://127.0.0.1:8080/mcp` and whose header is `Authorization: Bearer` plus a placeholder token taken from `TRIBUTARY_AUTH__DEV_TOKEN`. Say the client must send `Accept` values `application/json` and `text/event-stream`. Body links use the `/tributary/` base. In `configuration.md`, add a `## MCP` section before `## Secrets` with the two keys, the defaults, the validation sentences, and the env names. Add a row to the route table: `POST /mcp` is the MCP endpoint and uses the dev token; point at the MCP page with a `/tributary/reference/mcp/` link. Extend the Display paragraph so search snippets, document content, expand, and the MCP `search` snippet, `fetch`, and `expand` use `display.full_text`. Add one sentence to `docs/src/content/docs/concepts/display-policy.md`: MCP `search` snippets, `fetch`, and `expand` use this trim, and in-process search, fetch, and expand stay untrimmed. In `README.md`, extend the Current build sentence so `serve` also answers `POST /mcp`. Do not edit the Dependencies table; the MCP Go SDK row is already there. → verify: `TestMCPPage` passes and `make docs` exits 0 with no `broken link` line.

8. Extend `cmd/tributary/serve_test.go` with `TestServeMCPNilStore` before changing `buildServer`. Build a server with a nil store, `DevToken` `dev-token`, `MCPName` `tributary`, `MCPInstructions` set to the default sentence, and `SearchKeep` 12. `POST /mcp` without a token is 401. With the token, an SDK `search` call returns `IsError` and text `search is not configured`. → verify: `go test ./cmd/tributary/ -count=1 -run TestServeMCPNilStore` fails because `/mcp` is not registered.

9. Call `mcp.Register` from `buildServer` after `api.Register`, including when `st == nil` and `retriever` is nil. Pass the same policy and keep as `api.Register`, plus `cfg.MCPName`, `cfg.MCPInstructions`, and `slog.New(handler)`. → verify: `TestServeMCPNilStore` passes and `go test ./internal/api/ -count=1 -run TestRoutesMatchSpec` still passes.

10. Add `internal/mcp/mcp_integration_test.go` with `//go:build integration`. Copy the database setup from `internal/api/search_integration_test.go` (`TEST_DATABASE_URL` default `postgres://tributary:tributary@127.0.0.1:5432/tributary?sslmode=disable`, `embed.NewFake`, provider rewritten to a random slug). Do not export the api helpers; copy what this test needs. Mount `mcp.Register` with `policy.All` for the paging call and the dev token. `search` with `query` `Triburcio` returns a hit whose title is `The Pigeons` and whose `url` contains `#:~:text=`. `fetch` on `The Social Cancer` with `max_chars` 500 returns non-empty `text` and `next_offset` 500. A second `fetch` with that `offset` returns different non-empty `text`. Do not compare the pages to the raw sample file; normalization lives in `Fetch`. `list_facets` includes topic `fiction`, kinds `book` and `article`, and months `1912-01` and `1921-01`. → verify: `go test -tags integration ./internal/mcp/ -count=1` passes.

11. Full gate. → verify: `make verify` is green and `make test-integration` is green.

### Tests to add

- `TestLoad` cases for the default name and instructions, `TRIBUTARY_MCP__NAME`, a rejected name, a rejected instruction, and an unknown `mcp` key (`internal/config/config_test.go`)
- `TestTools` — four read-only tools, argument limits, policy table, paging, nil retriever (`internal/mcp/tools_test.go`)
- `TestHTTP` — 401, successful SDK call, authenticated GET is 405 (`internal/mcp/http_test.go`)
- `TestMCPPage` — docs name the route, tools, and config keys (`internal/mcp/docs_test.go`)
- `TestServeMCPNilStore` — `buildServer` mounts `/mcp` (`cmd/tributary/serve_test.go`)
- Integration `search` / `fetch` / `list_facets` on the sample corpus (`internal/mcp/mcp_integration_test.go`)

### Commit subjects

1. `F02 T17 S1 Record the MCP server plan.`
2. `F02 T17 S2 Add the MCP server name and instructions.`
3. `F02 T17 S3 Add the read-only MCP tools.`
4. `F02 T17 S4 Document the MCP tools and configuration.`
5. `F02 T17 S5 Wire the MCP server into serve.`
6. `F02 T17 S6 Add the sample MCP retrieval tests.`

Stage named paths only. Do not use `git add -A`. Do not reuse an `S` id. `S1` is this plan file only. `S3` includes `go.mod`, `go.sum`, `internal/mcp/server.go`, `internal/mcp/tools.go`, `tools_test.go`, and `http_test.go` (steps 3–5). `S4` is the docs slice (steps 6–7). `S5` is `serve.go` and `serve_test.go` (steps 8–9). `S6` is the integration file (step 10). Each product slice is red then green before its commit. Lefthook runs `make verify` on commit.

### Verify commands

- `go test ./internal/config/ ./internal/mcp/ ./cmd/tributary/ ./internal/api/ -count=1`
- `go test -tags integration ./internal/mcp/ -count=1`
- `make docs`
- `make verify`
- `make test-integration`

### Risks / pitfalls

- `AddTool` panics on a bad schema. Keep every `In` and `Out` a struct with ordinary JSON types. Register only at startup.
- `contract.Source` and `contract.Topic` have no JSON tags. A nested value would encode as `ID` and `Slug` with capital letters. Use local structs.
- `quotes_only` shortens `text` and must not change `next_offset`. The integration paging assertion uses `policy.All`.
- `policy.Present` errors when a quote has a blank deep link. Search hits and fetch pages must already carry the link the retriever built.
- Tool errors are HTTP 200. Do not map `not_configured` to 503 inside the tool.
- `TestRoutesMatchSpec` fails if `/mcp` is registered inside `server.New` or `api.Register`, or if it is added to the OpenAPI file without a matching pattern on that test’s server. Keep `mcp.Register` on `buildServer` and on MCP tests only.
- An authenticated `POST` that omits either Accept value is rejected by the SDK before a tool runs. Tests should use the SDK client for the success path. The 401 test does not need those headers.
- Do not log tool arguments. The access log’s route is the pattern `/mcp`, not the body.
- `TestLoad` compares the whole `Config` value. Both the defaults literal and `tributary.example.yaml` must gain the same two keys in `S2`.
- Empty `MCPName` must not panic. `serve` tests that never call `Load` still construct a server.

### Pause points

- none

### Out of scope

- OAuth, `mcp:read`, 403, and any new auth middleware
- A section argument on `fetch`, a date-range aggregate, and changes to `Retriever`
- OpenAPI, the route lockstep fixture, and `internal/api` handler changes
- Editing `.cursor/rules/mcp-go-sdk.mdc` or any other spoke
- `docs/src/content/docs/concepts/retrieval.md` (its “HTTP search API is still absent” sentence was already stale before this task)
- ADR 0015, `FUTURE.md`, and the sidebar (`reference/mcp` is already listed)
- MCP Apps, sampling, elicitation, and resources or prompts

### Execute model recommendation

- medium — the SDK calls, tool fields, limits, and file paths are fixed above.

## Test Plan

- Without T18: SDK in-memory transport tests with a fake `Retriever` — list tools (four, read-only annotations), call each tool, invalid arguments → tool error, `fetch` pages to exhaustion, policy table per value on `fetch`/`expand`. HTTP tests via `httptest` + SDK client over streamable HTTP: missing token → 401, valid token → tool call succeeds, configured name/instructions returned. Optional integration (`//go:build integration`) against the sample corpus.
- Commands: `make verify`; `make test-integration`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] An MCP client lists and calls `search`, `fetch`, `expand` and `list_facets` over `POST /mcp`
- [x] `fetch` pages through a long book section with `next_offset`, trimmed per `display.full_text`
- [x] Requests without a valid bearer token are rejected
- [x] `.cursor/rules/mcp-go-sdk.mdc` exists with an opened Docs URL; docs site MCP tools reference page and configuration reference updated (client setup example included)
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

- `make verify`: green (2026-12-02)
- `make test-integration`: green (2026-12-02)
- `go test ./internal/config/ ./internal/mcp/ ./cmd/tributary/ ./internal/api/ -count=1`: green
- `make docs`: green (2026-12-02)

### Close-out (2026-12-02)

- Toolchain present: Makefile `verify`, `lefthook.yml` invokes `make verify`, `.golangci.yml`.
- `make verify` green before close-out: golangci-lint 0 issues, `go test ./...` passed, `go build ./...` passed. Working tree was clean, so no product-fix commit.
- Definition of done: acceptance criteria checked; `TestTools`, `TestHTTP`, `TestServeMCPNilStore`, and integration tests cover the four tools, auth, argument limits, policy trimming, paging, and a nil retriever; `TestMCPPage` locks docs to the route and config keys; the diff stays inside this task; no secrets or debug output; subjects match the machine check. Config keys `mcp.name` and `mcp.instructions` added. No migration.
- Security: reviewed. Tool arguments are validated before retriever calls. `POST /mcp` uses `srv.Handle`, so the dev-token middleware rejects a missing token with 401 and does not call a tool. User strings stay in existing search parameters. Failure logs name `operation` and `error_class` and omit the query, page text, tool arguments, and token. `github.com/modelcontextprotocol/go-sdk` v1.9.0 is named in `go.mod` with spoke `mcp-go-sdk.mdc`. No irreversible step. `git revert` undoes the branch.
- Observability: tool failures log `component=mcp`, `outcome=failure`, `operation`, and `error_class`. Success is visible through the HTTP access log (method, route pattern, status). No query, snippet, or token in MCP info logs.
- Dialectic: nothing to capture — session was routine. Code graph present and fresh. No candidate met a disposition destination. `mcp-go-sdk.mdc` already covers stateless streamable HTTP and tool registration; `security.mdc` and `go.mdc` already cover boundary validation and log shape.
- Downstream: T18 already expects HTTP and MCP proof; no stale stub edits. README states `serve` answers `POST /mcp`. `docs/src/content/docs/reference/mcp.md` and `configuration.md` match the route, tools, limits, and env keys. `FUTURE.md` does not state an MCP fact this task changed. Feature sweep: not last task (T18 open).
- Push skipped by human override. The branch stays local.

## Files Modified

- `internal/config/config.go`, `internal/config/config_test.go`, `tributary.example.yaml`
- `internal/mcp/server.go`, `internal/mcp/tools.go`, `internal/mcp/tools_test.go`, `internal/mcp/http_test.go`, `internal/mcp/docs_test.go`, `internal/mcp/mcp_integration_test.go`
- `cmd/tributary/serve.go`, `cmd/tributary/serve_test.go`
- `go.mod`, `go.sum`
- `docs/src/content/docs/reference/mcp.md`, `docs/src/content/docs/reference/configuration.md`, `docs/src/content/docs/concepts/display-policy.md`
- `README.md`
- `planning/phases/T17-mcp-server.md`, `planning/phases/INDEX.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F02 T17 S1 Record the MCP server plan. | 929920a |
| S2 | F02 T17 S2 Add the MCP server name and instructions. | b3afee7 |
| S3 | F02 T17 S3 Add the read-only MCP tools. | 1be7c67 |
| S4 | F02 T17 S4 Document the MCP tools and configuration. | 186186e |
| S5 | F02 T17 S5 Wire the MCP server into serve. | 864dfda |
| S6 | F02 T17 S6 Add the sample MCP retrieval tests. | 2221fb9 |
| S7 | F02 T17 S7 Record close-out for the MCP server. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

Without a database, `serve` still mounts `POST /mcp` and tool `search` returns a tool error when search is not configured.

```bash
TRIBUTARY_AUTH__DEV_TOKEN=dev-token TRIBUTARY_HTTP__LISTEN=127.0.0.1:18080 \
  go run ./cmd/tributary serve --config tributary.example.yaml
```

In another shell:

```bash
curl -sS -D - -o /dev/null -X POST 'http://127.0.0.1:18080/mcp'
curl -sS -D - -o /dev/null -X POST -H 'Authorization: Bearer dev-token' \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"curl","version":"0"}}}' \
  'http://127.0.0.1:18080/mcp'
```

Success: the first response is 401 `{"error":"unauthorized","message":"missing or invalid token"}`. The second reaches the MCP handler (not 401). Stop the process with Ctrl-C.

Automated coverage:

```bash
go test ./internal/mcp/ ./cmd/tributary/ -count=1 -run 'TestTools$|TestHTTP$|TestMCPPage$|TestServeMCPNilStore$'
```

Success: all packages pass. With the local Compose database loaded:

```bash
go test -tags integration ./internal/mcp/ -count=1
```

Success: `search` with `Triburcio` returns `The Pigeons`, `fetch` pages `The Social Cancer`, and `list_facets` lists fiction and the sample months.

## Learnings

- Dialectic: nothing to capture — session was routine. `mcp-go-sdk.mdc` already documents stateless streamable HTTP, `AddTool`, and in-memory transport for tests. `security.mdc` and `go.mdc` already require boundary validation and distinct success/failure logging.

## Reality notes

Recorded by `/task-1-plan` on 2026-12-02. T16 left no downstream correction in this file. `Retriever` now has `Search`, `Fetch`, `Expand`, and `ListFacets`. `Fetch` returns one untrimmed page and `Expand` returns untrimmed unit text. HTTP trims with `policy.Present`. There is no `internal/mcp` package, no `/mcp` route, and no `github.com/modelcontextprotocol/go-sdk` requirement. `server.Handle` is the dev-token wrapper; nothing returns 403. `list_facets` is a month histogram, not a min/max range. `docs/src/content/docs/reference/mcp.md` is still the planned stub. `concepts/retrieval.md` still says the HTTP search API is absent; that fix is outside this task.
