# T15 — Reranking

**Status**: Done
**Feature**: F02
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T14
**Next**: T16
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Delivers `internal/rerank`: a `Reranker` interface, one token-priced API vendor client (vendor chosen during `/task-1-plan` from official docs and pricing), and its insertion into the T12 pipeline between the deterministic sort and the keep-top-M cut, with a 3 s timeout that degrades to fused order. It comes after the pure retrieval core (T12–T14) because it is the first external process in F02, and before the HTTP/MCP surfaces so they expose reranked results and the `warnings` entry from day one.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-02 | planned | Pending | Planned | Voyage `rerank-3-lite`; branch `T15-reranking` | task-1-plan |
| 2026-12-02 | started | Planned | InProgress | execution of reranking | task-2-execute |
| 2026-12-02 | completed | InProgress | Done | close-out; push skipped by human override | task-3-complete |

## Requirements

- [x] Interface `Rerank(ctx, query string, candidates []Candidate) ([]Scored, error)` in `internal/rerank` (F02 D5)
- [x] One API vendor implementation; vendor chosen during `/task-1-plan`; API key from env only (e.g. `TRIBUTARY_RERANK__API_KEY`), never logged (F02 D5; F01 D3)
- [x] Pipeline reranks the top 100 (configurable 50–150) then keeps top 12 (10–20) before diversity; `rank_sources.rerank` filled (F02 D1, D9)
- [x] Timeout default 3 s (`rerank.timeout`); on timeout or error: fused order, log `rerank_degraded`, append a `warnings` entry, never fail the request (F02 D5)
- [x] `rerank.provider: none` disables reranking; `meta.reranked` reflects reality (F02 D5, D9)
- [x] Fake reranker for unit tests; vendor client tested against `httptest` with recorded fixtures — no paid calls (hub quality bar)

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Suggested files: `internal/rerank/{rerank.go,<vendor>.go,fake.go}`, `internal/rerank/testdata/*.json`; pipeline wiring in `internal/search`.
- Read `.cursor/rules/reranker.mdc` (verified vendor comparison: request/response shape, limits, pricing). Pick the vendor in /task-1-plan, re-open its Docs URL, and record the choice in that spoke.
- Read `.cursor/rules/retrieval.mdc`, `.cursor/rules/go.mdc` (logging).
- Pitfalls: vendor returns indices into the input list — map back to chunk ids and keep a deterministic tie-break; candidates past the vendor's document/token limit must be truncated; honour `ctx` deadline in addition to the HTTP client timeout.
- Reference: `planning/intents/F02.md` D1, D5; F02 Constraint (cost stays in cents per month).

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-02
**Codebase snapshot:** `5bd7d27d2052ce39e67367d9426c3125a27382da` on `T15-reranking` (opened from `T14-display-policy`)
**Feature:** F02
**Execute model:** medium/small
**Behavior change:** yes
**Irreversible:** no

### Size check

The title is one capability: rerank the fused window, then keep, then diversify, and degrade in place. The vendor client, the pipeline insert, the config keys, and the docs are slices of that capability. No second task.

### Binding choices

Vendor (docs opened 2026-12-02: the Voyage reranker guide, the reranker API reference, and the pricing page):

- Implementation is Voyage `rerank-3-lite` only. Endpoint `POST {base}/rerank` with default base `https://api.voyageai.com/v1`. Auth `Authorization: Bearer`. Body fields `query`, `documents`, `model`, `truncation: true`, `return_documents: false`. Omit `top_k`.
- The guide recommends `rerank-3` and `rerank-3-lite`. The API reference OpenAPI text still says `rerank-2.5`. The model id comes from config and the default is `rerank-3-lite`. Price is $0.02 per million billed tokens and the first 200 million tokens are free (`rerank-3` is $0.05 and is not the default). Billed tokens = query tokens × documents + the sum of document tokens.
- No Cohere client, no Jina client, no vendor SDK. `net/http` only.
- No retry and no rate limiter. One HTTP call per search. A later fan-out (research mode) adds the limiter before it issues concurrent calls.

Pipeline (F02 D1, D5):

- `rerank.provider: none` leaves `Settings.Reranker` nil. `Search` then keeps today's path: `Diversify` walks the full fused list and stops at `search.keep`. `Reranked` is false. No rerank call.
- A non-nil reranker takes the first `search.rerank_candidates` fused rows (already score desc, chunk id asc), reranks that window, then keeps the first `search.keep` rows of the window, then calls `Diversify`. Diversity does not see past `search.keep` and does not backfill from the rest of the fused list. The tail past `rerank_candidates` is dropped.
- On success, reorder that window by relevance score descending, then chunk id ascending. Set each row's `Fused.Score` to the relevance score and `RankSources.Rerank` to `&Rank{Rank: position, Score: relevance}` with position 1-based after the sort. `BM25` and `Vector` stay. `mergeRun` must copy `Rerank` from the winning chunk (it currently drops it).
- On timeout, reranker error, or `applyRerank` index error: keep the window in fused order, set `Reranked` false, log degradation `rerank_degraded`, append one warnings entry `rerank_degraded`. Still cut to `search.keep` before diversity. `Search` returns nil error.
- A store error from `ListChunkTexts`, or a window chunk with no text, fails `Search` the way `Assemble` already fails. Do not call the reranker and do not label that `rerank_degraded`.
- Empty fused list: no call, `Reranked` false, warnings empty and non-nil.
- `RerankCandidates <= 0` with a non-nil reranker: no call, degrade.
- `Reranked` is true only when `applyRerank` accepted a complete score list.
- Passage text is `chunks.text` from `ListChunkTexts`, never the embedding header. Cap with `chunk.Prefix` inside the Voyage client.

Config:

- Default provider is `none`, so a process without a key still starts. `voyage` with an empty `TRIBUTARY_RERANK__API_KEY` fails load with `config: missing rerank.api_key`. The error does not include a value.
- `cmd/tributary` does not construct the client in this task. T16 copies the lines below.

Binding for later tasks (copy these lines; do not implement them here):

- T16 builds `rerank.New` only when `RerankProvider == rerank.ProviderVoyage`, passes `RerankAPIKey`, and stores the client on `search.Settings.Reranker` with `RerankTimeout` and `RerankCandidates`. It maps `SearchResponse.Warnings` and `SearchResponse.Reranked` to the HTTP `warnings` array and `meta.reranked`. It does not log the key or the query at info.
- Do not add a second vendor or a retry loop inside the 3s budget.

### Context for executor

Goal: add `internal/rerank` (interface, fake, Voyage client) and call it from `search.Service.Search` between `Fuse` and `Diversify`, with a 3s timeout that degrades to fused order. Config gains a `rerank` section whose default provider is `none`.

Key files:

- Create `internal/rerank/rerank.go`, `internal/rerank/fake.go`, `internal/rerank/voyage.go`, `internal/rerank/url.go`, `internal/rerank/rerank_test.go`, `internal/rerank/voyage_test.go`, `internal/rerank/testdata/success.json`, `internal/rerank/testdata/malformed.json`.
- Edit `internal/chunk/count.go` and `internal/chunk/count_test.go` (add `Prefix`).
- Edit `internal/search/search.go`, `internal/search/diversity.go`. Create `internal/search/rerank.go` and `internal/search/rerank_test.go`.
- Edit `internal/search/search_integration_test.go` (new test only; leave `TestSampleSearch` on a nil reranker).
- Edit `internal/config/config.go`, `internal/config/config_test.go`, `tributary.example.yaml`.
- Edit `docs/src/content/docs/reference/configuration.md`, `docs/src/content/docs/concepts/retrieval.md`, `docs/src/content/docs/architecture.md`, and the reranker row in `README.md`.
- `.cursor/rules/reranker.mdc` is already updated. Do not edit it again in this task.

Invariants:

- `internal/config` is the only package that reads the environment. `rerank` must not import `config`, `search`, or `embed`. `search` may import `rerank`. `config` may import `rerank` for `ParseBaseURL` and the provider constants.
- Errors that can carry a passage or a URL stay fixed strings: `rerank: invalid base URL`, `rerank: missing api key`, `rerank: status 429` (status code only), `config: invalid <key>`, `config: missing rerank.api_key`. Never put the API key, the query, or a document in an error or in an info log.
- Tests are table-driven where there is more than one case. No paid API. Vendor tests use `httptest` and the JSON fixtures. `chunk.Count` remains the only tiktoken caller; `Prefix` shares its encoder and mutex.
- A nil `rerank.Reranker` means none. Do not pass a typed nil `*rerank.Fake` into the interface (that value is non-nil and will panic).
- Docs body links use the `/tributary/` prefix. Do not edit `docs/astro.config.mjs` or ADR 0014.
- Neutral fixtures only. Use the words `alpha`, `beta`, and `gamma`. Do not name a real corpus.

Reality: `Search` in `internal/search/search.go` is validate, then BM25 and vector in parallel, then `Fuse`, then `Diversify`, then `attachLinks`. `Fused` and `CandidateRow` have no text. `ListChunkTexts` runs only inside `attachLinks`. `SearchResponse` is `{Hits}` only. The success log hard-codes `"reranked", false`. `mergeRun` copies BM25 and Vector and sets `Warnings: []string{}`. `search.New` is called only from the two integration tests. `serve` does not import `internal/search`. `SearchRerankCandidates` is already validated (50–150, default 100) and unused. There is no `rerank` YAML section. The configuration page still says retrieval does not truncate to `search.rerank_candidates`.

### API to implement

`internal/chunk`:

```go
func Prefix(text string, maxTokens int) (string, error)
```

`maxTokens < 1` returns `chunk: invalid token cap`. Empty text returns `""`, nil. Otherwise lock the same `cl100k_base` encoder `Count` uses, `EncodeOrdinary`, and if the token slice is longer than `maxTokens` return `Decode` of the prefix. Shorter or equal text is returned unchanged.

`internal/rerank`:

```go
const (
    ProviderNone       = "none"
    ProviderVoyage     = "voyage"
    DefaultModel       = "rerank-3-lite"
    DefaultBaseURL     = "https://api.voyageai.com/v1"
    DefaultTimeout     = 3 * time.Second
    MaxTimeout         = 3 * time.Second
    DefaultMaxDocTokens   = 500
    DefaultMaxQueryTokens = 1000
    MinDocTokens          = 1
    MaxDocTokens          = 2000
    MinQueryTokens        = 1
    MaxQueryTokens        = 4000
    Degraded              = "rerank_degraded"
)

type Candidate struct {
    ChunkID int64
    Text    string
}

type Scored struct {
    ChunkID int64
    Score   float64
}

type Reranker interface {
    Rerank(ctx context.Context, query string, candidates []Candidate) ([]Scored, error)
}

type Fake struct {
    Scores map[int64]float64
    Err    error
    Wait   time.Duration
    Calls  int
    LastQuery string
    LastIDs   []int64
}

func (f *Fake) Rerank(ctx context.Context, query string, candidates []Candidate) ([]Scored, error)

type Settings struct {
    BaseURL, Model, APIKey string
    Timeout                time.Duration
    MaxDocTokens           int
    MaxQueryTokens         int
    LogHandler             slog.Handler
}

type Client struct {
    HTTPClient *http.Client
}

func ParseBaseURL(raw string) (string, error) // empty, bad, or path ending in /rerank → rerank: invalid base URL; trim one trailing slash; http or https; no userinfo; no query; no fragment
func New(s Settings) (*Client, error)
func (c *Client) Rerank(ctx context.Context, query string, candidates []Candidate) ([]Scored, error)
```

`Fake.Rerank` increments `Calls`, stores the query and the chunk ids in order, waits `Wait` or returns `ctx.Err()` if the context ends first, then returns `Err` or one `Scored` per candidate (missing map key → score 0). It does not reorder.

`New` rejects an empty key (`rerank: missing api key`), an empty model, a timeout `<= 0` or `> MaxTimeout`, a token cap outside the min/max constants, or a bad base URL. The URL error returned to config is only `rerank: invalid base URL`. `HTTPClient` defaults to `&http.Client{}` with no client timeout. `LogHandler` nil becomes `slog.DiscardHandler`. Logger is `logx.WithComponent(h, "rerank")`. Endpoint is `base + "/rerank"`.

`Client.Rerank`: no candidates returns `nil, nil` and does not dial. Duplicate `ChunkID` returns an error of class `index` before HTTP. `chunk.Prefix` the query and each text. `context.WithTimeout(ctx, Timeout)` around one `POST`. JSON as above. Read at most 1 MiB; a longer body is class `malformed`. Status 200 requires `data` length equal to the candidate count, each `index` in range and unique. Map `index` to that candidate's `ChunkID`. Missing `usage` logs `total_tokens` 0 and still succeeds. Any other status is class `status` and the error string is `rerank: status %d` with no body. Context deadline or cancel is class `timeout`. Other transport errors are class `transport`. JSON or index failures are `malformed` or `index`. Info log message `rerank`, fields `operation` `rerank`, `outcome` `ok` or `failure`, `documents`, `latency_ms`, `total_tokens` on success, `error_class` and `status` (0 when there is no HTTP status) on failure. No query, document, or key.

`internal/search`:

```go
type SearchResponse struct {
    Hits     []Hit
    Warnings []string // non-nil, empty when nothing degraded
    Reranked bool
}

// Settings gains:
RerankCandidates int
RerankTimeout    time.Duration
Reranker         rerank.Reranker
```

`New` copies `options.Reranker` onto the service. Do not change `New`'s parameter list.

```go
func applyRerank(window []Fused, scored []rerank.Scored) ([]Fused, error)
```

Copy the window. Every scored id must appear once and every window id must be scored. Then set `Score` and sort (score desc, chunk id asc), then set `Rerank.Rank` to the 1-based index. Error string `search: rerank index` with no passage text.

`Search` after a successful `Fuse`: if `reranker == nil`, `Diversify(fused, Keep, …)` and `Reranked` false. Otherwise `n = min(RerankCandidates, len(fused))`; `n <= 0` degrades without a call; else `ListChunkTexts` for those ids (store error or a missing id returns from `Search`), build `[]rerank.Candidate` in window order, `context.WithTimeout(ctx, RerankTimeout)` when timeout `> 0` (timeout `<= 0` degrades without a call), call `Rerank`, and `applyRerank`. Any of those rerank failures degrade. Then `window = window[:min(Keep, len(window))]` and `Diversify(window, Keep, …)`. Success log uses the real `reranked` bool and `degradation` `rerank.Degraded` or `""`. Debug query line stays. `mergeRun` sets `Rerank: base.RankSources.Rerank`.

Config fields after `DisplayQuoteWords`:

```go
RerankProvider       string
RerankModel          string
RerankBaseURL        string
RerankTimeout        time.Duration
RerankMaxDocTokens   int
RerankMaxQueryTokens int
RerankAPIKey         string
```

Whitelist section `rerank` keys: `provider`, `model`, `base_url`, `timeout`, `max_doc_tokens`, `max_query_tokens`. Add `rerank.api_key` to `secretKeys`. Env switch case `TRIBUTARY_RERANK__API_KEY` sets `RerankAPIKey` (not `envKeys`). Also map `TRIBUTARY_RERANK__PROVIDER`, `MODEL`, `BASE_URL`, `TIMEOUT`, `MAX_DOC_TOKENS`, `MAX_QUERY_TOKENS`. Defaults: `none`, `rerank-3-lite`, `https://api.voyageai.com/v1`, `3s`, `500`, `1000`. `loadRerank` runs after `loadDisplay` inside `load`. Provider must be `rerank.ProviderNone` or `rerank.ProviderVoyage` (`config: invalid rerank.provider`). Always `rerank.ParseBaseURL` (`config: invalid rerank.base_url`). Model non-empty (`config: invalid rerank.model`). Timeout `> 0` and `<= rerank.MaxTimeout`. Token caps use the `rerank.Min*` / `Max*` constants. `voyage` plus a key that is empty after trimming fails with `config: missing rerank.api_key`. `none` keeps a key if one was set and does not require it. Do not log the key.

`tributary.example.yaml`, after `display`:

```yaml
rerank:
  provider: none
  model: rerank-3-lite
  base_url: https://api.voyageai.com/v1
  timeout: 3s
  max_doc_tokens: 500
  max_query_tokens: 1000
```

### Steps

1. **S1 — plan only.** Stage `planning/phases/T15-reranking.md`, `planning/phases/INDEX.md`, and `.cursor/rules/reranker.mdc`. Commit subject S1. → verify: `git log -1 --format=%s` equals `F02 T15 S1 Record the reranking plan.` and `make verify` is green.

2. **S2 — interface, fake, and `applyRerank`, failing test first.** Add `rerank.go` with the interface, constants, and `Degraded`. Add `Fake` whose `Rerank` returns `errors.New("rerank: not implemented")`. Add `applyRerank` returning `errors.New("search: not implemented")`. Add `internal/search/rerank_test.go` cases for `applyRerank` and `internal/rerank/rerank_test.go` cases for `Fake` (the table below). → verify: `go test ./internal/search/ ./internal/rerank/ -count=1 -run 'TestApplyRerank|TestFake'` fails because of `search: not implemented` and `rerank: not implemented`. Then implement `Fake` and `applyRerank`. → verify: those two tests pass. Commit S2. Do not stage the Voyage files.

3. **S3 — Voyage client, failing test first.** Add `Prefix` returning `chunk: not implemented` for a non-empty over-cap input and the original text only when `Count` is already ≤ `maxTokens` or the text is empty (so the short-text row passes and the over-cap row fails). Add the `Prefix` rows and `voyage_test.go` with `New` still returning `errors.New("rerank: not implemented")`. → verify: `go test ./internal/chunk/ ./internal/rerank/ -count=1 -run 'TestPrefix|TestVoyage'` fails on the over-cap prefix and on `rerank: not implemented`. Then implement `Prefix`, `ParseBaseURL`, `New`, and `Client.Rerank`, and write the two JSON fixtures from the shapes below (do not call `api.voyageai.com`). → verify: `go test ./internal/chunk/ ./internal/rerank/ -count=1` passes. Commit S3.

4. **S4 — pipeline, failing test first.** Add `TestSearchAppliesRerank` in `internal/search/rerank_test.go` (`package search`) using `memStore` below. Do not wire `Search` yet. → verify: `go test ./internal/search/ -count=1 -run TestSearchAppliesRerank` fails because the boosted chunk is not first (fused order still wins) and `Reranked` is false. Then wire `Search`, the `Settings` fields, `New`, and `mergeRun`. Add `TestSearchReranksSample` to `search_integration_test.go`. → verify: `go test ./internal/search/ -count=1 -run 'TestSearchAppliesRerank|TestApplyRerank|TestFuse|TestDiversify'` passes, and `go test -tags integration ./internal/search/ -count=1 -run 'TestSearchReranksSample|TestSampleSearch'` passes. Commit S4.

5. **S5 — config, failing test first.** Add the struct fields, whitelist, `secretKeys`, env switch, `envKeys`, and defaults. Extend the `defaults` composite in `TestLoad` with the six values below. Add the example YAML. Add the config cases. Do not write `loadRerank` yet. → verify: `go test ./internal/config/ -count=1 -run 'TestLoad$'` fails on `empty file` because `RerankTimeout` is 0, and `voyage requires key` fails because `err` is nil. Then add `loadRerank` and call it from `load`. → verify: `go test ./internal/config/ ./internal/rerank/ -count=1` passes. Commit S5.

6. **S6 — docs.** In `configuration.md`, add `## Reranking` after `## Display` using the Search table shape and the keys below. Delete the `- Reranking. Task T15.` bullet. In the Search section, replace the sentence that says `search.rerank_candidates` is stored until reranking exists with: it is how many fused rows are sent when `rerank.provider` is `voyage` (50–150, default 100). Add `TRIBUTARY_RERANK__API_KEY` to the secrets table: empty is valid only for `none`; `voyage` with an empty key fails with `config: missing rerank.api_key`; YAML `rerank.api_key` fails with `config: secret key "rerank.api_key" is not allowed in YAML`. In `retrieval.md`, replace "Reranking is not applied yet." and the sentence that says `search.rerank_candidates` does not shorten the list. State the window, the keep cut before diversity, the score and `rank_sources.rerank` update, degrade to fused order inside the window with warning `rerank_degraded`, and that `none` still walks the full fused list. State that the info line records `reranked` and `degradation`, and that the rerank log records `total_tokens` and not the query or the key. Leave the `p50_ms=34` sentence as the no-rerank sample measurement. In `architecture.md`, extend the hybrid-retrieval clause so it says results are reranked when a provider is configured and otherwise stay in fused order. In `README.md`, change the reranker dependency row to Voyage `rerank-3-lite`, role "Reranks fused candidates and falls back to fused order on failure", docs URL `https://docs.voyageai.com/docs/reranker`. → verify: `make docs` exits 0 with no `broken link` line, and `rg -n "rerank-3-lite|rerank_degraded" docs/src/content/docs/reference/configuration.md docs/src/content/docs/concepts/retrieval.md README.md` matches. Commit S6.

### Tests to add

`TestPrefix` (`internal/chunk/count_test.go`):

| Case | Expect |
| --- | --- |
| `""`, cap 4 | `""`, nil error |
| `alpha`, cap 4 | the same string (its `Count` is below 4) |
| `strings.Repeat("alpha ", 40)`, cap 2 | `Count(got) == 2`, `Count(input) > 2`, `got` is shorter than the input |
| cap 0 | `chunk: invalid token cap` |

`TestFake`: scores `{7: 0.2}` on candidates `7` then `8` returns scores `0.2` then `0` and `LastIDs` `[7, 8]`. `Err` set returns that error and `Calls == 1`. `Wait` one second with a context timeout of 20ms returns `context.DeadlineExceeded`.

`TestApplyRerank`:

| Case | Expect |
| --- | --- |
| window chunk ids 1, 2, 3 with RRF scores 0.9, 0.5, 0.1; scored `{2: 0.4, 1: 0.4, 3: 0.2}` | ids `1, 2, 3` (tie on 0.4 breaks by chunk id asc); ranks 1, 2, 3; `Score` equals the relevance; BM25 pointer on chunk 1 unchanged |
| scored missing id 3 | `search: rerank index` |
| duplicate scored id 1 and no 2 | `search: rerank index` |
| scored id 9 not in the window | `search: rerank index` |

`TestDiversify` gains one subtest: two adjacent chunks of one document, the later one has the higher `Score` and a non-nil `Rerank`. The merged hit's `RankSources.Rerank` equals that winner. The existing "adjacent merge" subtest still expects a nil `Rerank`.

`TestVoyage` uses `httptest.NewServer`. Point `BaseURL` at `srv.URL + "/v1"`.

| Case | Expect |
| --- | --- |
| three separate `New` calls: empty key with an otherwise valid settings value; timeout `4s`; base `https://example.com/v1/rerank` | `rerank: missing api key`, `rerank: invalid settings`, `rerank: invalid base URL`, in that order. No error string contains `secret-key` or `example.com` |
| success fixture, candidates texts `alpha` then `beta`, key `secret-key` | request path `/v1/rerank`, method POST, header `Bearer secret-key`, JSON `model` `rerank-3-lite`, `truncation` true, `return_documents` false, no `top_k`; `data[0].index` is 1 so the higher score maps to `beta`'s chunk id, not to slice position 0; log line has `total_tokens` and `component` `rerank` and does not contain `alpha` or `secret-key` |
| server status 429 and 500 with body `nope` | error `rerank: status 429` or `rerank: status 500`; error string does not contain `nope`; log `error_class` `status` |
| body `not-json` and fixture `{"data":[{"index":0,"relevance_score":0.2}]}` for two documents | class `malformed` |
| fixture `{"data":[{"index":0,"relevance_score":0.2},{"index":0,"relevance_score":0.1}]}` | class `index` |
| `MaxDocTokens` 1 and a long `strings.Repeat("gamma ", 30)` document | posted document is not the full string |
| parent context already canceled | class `timeout`, zero requests |

`testdata/success.json`:

```json
{"object":"list","data":[{"relevance_score":0.9,"index":1},{"relevance_score":0.1,"index":0}],"model":"rerank-3-lite","usage":{"total_tokens":8}}
```

`testdata/malformed.json` is the one-element `data` array in the table. The duplicate-index body can be inline in the test.

`TestSearchAppliesRerank` (`package search`): `memStore` implements `searchStore`. `SearchBM25Filtered` returns three `store.CandidateRow` values in this order: chunk 1 document 10 score 0.9 ordinal 0; chunk 2 document 20 score 0.5 ordinal 0; chunk 3 document 20 score 0.4 ordinal 1. Each has `SectionPath` `[]string{"chapter"}`, `StartChar` 0, `EndChar` 5. Texts `alpha`, `beta`, `gamma`. `GetReadingChunk` returns `contract.KindBook`, title `Sample`, `ContentKind` `sections`, and those locators. Other store methods return zero values. `SearchCosineFiltered` returns an error (the short query must not call it). Query `ab`. Settings: limits 100 / 100, `RRFK` 60, `Keep` 12, caps 3 and 4, `MaxQueryBytes` 2000, `RerankCandidates` 100, `RerankTimeout` 3s.

| Case | Expect |
| --- | --- |
| `Fake` scores `{2: 0.9, 3: 0.2, 1: 0.1}` | `Reranked` true; warnings empty non-nil; first hit `DocumentID` 20 and `ChunkIDs` `[2, 3]`; that hit's score is 0.9 and `Rerank.Rank` is 1; log has `"reranked":true` and does not contain `ab` |
| `Fake.Err = errors.New("rerank: status 429")` | `Reranked` false; warnings `[]string{rerank.Degraded}`; first hit contains chunk 1; info log contains `rerank_degraded` and not `ab`; `Search` error is nil |
| `Fake.Wait = time.Second`, `RerankTimeout` 20ms | same degrade shape; `Calls` is 1 |
| `Reranker` nil | `Calls` stay 0 on a separate fake that is not installed; first hit contains chunk 1; `Reranked` false; warnings empty |
| `RerankCandidates` 1 and scores that would boost chunk 3 | `LastIDs` is `[1]` only; chunk 3 is not a hit |
| delete the text for chunk 1 | `Search` returns an error; `Calls` is 0 |

`TestSearchReranksSample` (`//go:build integration`): same arrange as `TestSampleSearch` for `Triburcio`. First `New` with a nil reranker and record `chunkOrder`. Second `New` with the same settings plus `RerankCandidates` 100, `RerankTimeout` 3s, and a `Fake` whose score is 100 for the last id in that order and 0 for every other id. The reranked response has `Reranked` true and its first hit's `ChunkIDs` contain that boosted id. Third `New` with `Fake.Err` set: `Reranked` false, warnings contain `rerank_degraded`, first-hit ids equal the nil-reranker first hit, and the info log contains `rerank_degraded` and not `Triburcio`.

`TestLoad` cases:

- `empty file` and `example file` match defaults: provider `none`, model `rerank-3-lite`, base `https://api.voyageai.com/v1`, timeout 3s, doc tokens 500, query tokens 1000, empty key
- `rerank provider from file`: `provider: voyage` plus env `TRIBUTARY_RERANK__API_KEY=process-key` → provider `voyage` and key `process-key`
- `rerank model from env`: `TRIBUTARY_RERANK__MODEL=rerank-3`
- `bad rerank provider`: `provider: cohere`, `errHas` `rerank.provider`, `errNot` `cohere`
- `voyage requires key`: `provider: voyage` and no key, `errHas` `missing rerank.api_key`
- `rerank key in yaml`: `api_key: secret-key`, `errHas` `rerank.api_key`, `errNot` `secret-key`
- `bad rerank timeout`: `timeout: 4s` and `timeout: 0s`, `errHas` `rerank.timeout`, `errNot` `4s`
- `bad base url`: `base_url: https://example.com/v1/rerank`, `errHas` `rerank.base_url`, `errNot` `example.com`
- `bad doc tokens`: `max_doc_tokens: 0`, `errHas` `rerank.max_doc_tokens`
- `unknown rerank key`: `other: 1`, `errHas` `rerank.other`

### Commit subjects

1. `F02 T15 S1 Record the reranking plan.`
2. `F02 T15 S2 Add the rerank interface and fake.`
3. `F02 T15 S3 Add the Voyage rerank client.`
4. `F02 T15 S4 Rerank fused candidates before diversity.`
5. `F02 T15 S5 Add the rerank configuration keys.`
6. `F02 T15 S6 Document the rerank settings.`

Stage named paths only. Do not use `git add -A`. Do not reuse an `S` id. The next subject is `S7`.

### Verify commands

- `go test ./internal/chunk/ ./internal/rerank/ ./internal/search/ ./internal/config/ -count=1`
- `go test -tags integration ./internal/search/ -count=1 -run 'TestSearchReranksSample|TestSampleSearch'`
- `make docs`
- `make verify`
- `make test-integration`

`make test-integration` needs the local Compose database. Do not call a paid rerank API.

### Risks / pitfalls

- A typed nil `*Fake` stored in `rerank.Reranker` is not nil. `Search` would call it and panic. Tests assign a bare nil interface for provider `none`.
- Trusting the vendor's array order instead of `index` fails the success fixture, where index 1 is the higher score.
- Leaving `Fused.Score` as the RRF score makes `Diversify` pick the RRF winner inside a merged hit. Overwrite `Score` with the relevance score.
- `mergeRun` currently builds `RankSources` with only BM25 and Vector. Copy `Rerank` or the new diversify subtest fails.
- Cutting to `search.keep` before diversity changes results only when a reranker is installed. The nil path must still walk the full fused list or `TestSampleSearch` can drop a hit that previously backfilled past rank 12.
- Degrading a SQL error hides a broken store. Only the reranker call and `applyRerank` degrade.
- `chunk.Prefix` must take the encoder mutex. Calling `EncodeOrdinary` without it races `Count`.
- Config errors must not echo the key, the URL, or the rejected provider string. The `errNot` rows lock that.
- The Voyage reference page's recommended model name is stale. The default string is `rerank-3-lite`.

### Pause points

- none

### Out of scope

- Wiring `search.New` or `rerank.New` into `cmd/tributary` (T16).
- HTTP `/v1/search`, OpenAPI, and MCP.
- A rate limiter, retries, Cohere, and Jina.
- Editing ADR 0014, `retrieval.mdc`, or `FUTURE.md`.
- Display policy and passage quotes.
- Any live call to `api.voyageai.com`.

### Execute model recommendation

- medium/small — the vendor, the request JSON, the degrade rules, the config keys, and the tests are fixed above.

## Test Plan

- Without T16: unit tests with the fake reranker (reorders results; error → fused order + warning; slow fake beyond timeout → degraded; `provider: none` → no call); vendor client against `httptest` with recorded fixtures (success, 429, 5xx, malformed body); a log-capture test for `rerank_degraded`. Integration (`//go:build integration`) runs the pipeline with the fake reranker on the sample corpus.
- Commands: `make verify`; `make test-integration`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] With a reranker configured, results are reordered by reranker scores
- [x] Timeout or error falls back to fused order, logs `rerank_degraded` and returns a `warnings` entry
- [x] `rerank.provider: none` makes no reranker call and reports `reranked: false`
- [x] `.cursor/rules/reranker.mdc` exists with an opened Docs URL; docs site configuration reference lists `rerank.*` keys and the vendor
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

- `go test ./internal/chunk/ ./internal/rerank/ ./internal/search/ ./internal/config/ -count=1` passed during `make verify`.
- `go test -tags integration ./internal/search/ -count=1 -run 'TestSearchReranksSample|TestSampleSearch'` passed.
- `make docs` exited 0 with no `broken link` line.
- `make verify` was green before each commit.
- `make test-integration` passed on the local Compose database. No paid rerank call.

### Close-out (2026-12-02)

- Toolchain present: Makefile `verify`, `lefthook.yml` invokes `make verify`, `.golangci.yml`.
- `make verify` green before close-out: golangci-lint 0 issues, `go test ./...` passed, `go build ./...` passed. Working tree was clean, so no product-fix commit.
- Definition of done: acceptance criteria checked; `TestSearchAppliesRerank`, `TestVoyage`, and `TestLoad` cover reorder, degrade, `provider: none`, and the config keys; the diff stays inside this task; no secrets or debug output; subjects match the machine check; `loadRerank` supplies the defaults and `Search` calls the reranker between fuse and diversity.
- Security: reviewed. The query and passage text are untrusted, and the Voyage key is a secret. `New` and `loadRerank` reject a missing key, a bad URL, a timeout above 3s, and a token cap outside the allowed range, and those errors do not include the key, the URL, or the passage. The key is `TRIBUTARY_RERANK__API_KEY` only; YAML `rerank.api_key` is rejected; `.env` is gitignored. The info log records `total_tokens` and `error_class`, not the query, the passages, or the key. No new HTTP route, so this path is not authenticated; T16 puts search behind the existing dev-token middleware. No shell, new module, or migration. `git revert` undoes the branch.
- Observability: Nothing to observe — this task does not add a server, daemon, or worker. `serve` still does not construct the client.
- Dialectic: nothing to capture — session was routine. The code graph is current (newer than the newest Go and YAML sources). `Settings` references `Reranker` (EXTRACTED). Inferred dispatch edges from the interface method to the fake and the Voyage client were not written into a spoke. `reranker.mdc` and `retrieval.mdc` already state the window, the index mapping, and the degrade rule. No new rule.
- Downstream: later stubs are not stale. README names Voyage `rerank-3-lite` and the fallback. `FUTURE.md` still defers late-interaction reranking. The configuration, retrieval, and architecture pages match the keys and the pipeline. Feature sweep: not last task.
- Manual test: `go test ./internal/rerank/ ./internal/search/ ./internal/config/ -count=1 -run 'TestVoyage|TestFake|TestSearchAppliesRerank|TestApplyRerank|TestDiversify|TestLoad$'` passed.
- Push skipped by human override. The branch stays local.

## Files Modified

- `internal/rerank/rerank.go`, `internal/rerank/fake.go`, `internal/rerank/url.go`, `internal/rerank/voyage.go`
- `internal/rerank/rerank_test.go`, `internal/rerank/voyage_test.go`, `internal/rerank/testdata/success.json`, `internal/rerank/testdata/malformed.json`
- `internal/chunk/count.go`, `internal/chunk/count_test.go`
- `internal/search/search.go`, `internal/search/rerank.go`, `internal/search/diversity.go`
- `internal/search/rerank_test.go`, `internal/search/fuse_test.go`, `internal/search/search_integration_test.go`
- `internal/config/config.go`, `internal/config/config_test.go`, `tributary.example.yaml`
- `docs/src/content/docs/reference/configuration.md`, `docs/src/content/docs/concepts/retrieval.md`, `docs/src/content/docs/architecture.md`, `README.md`
- `.cursor/rules/reranker.mdc`, `planning/phases/T15-reranking.md`, `planning/phases/INDEX.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F02 T15 S1 Record the reranking plan. | bd2f97b |
| S2 | F02 T15 S2 Add the rerank interface and fake. | 0af04e9 |
| S3 | F02 T15 S3 Add the Voyage rerank client. | 59a751e |
| S4 | F02 T15 S4 Rerank fused candidates before diversity. | 5436ee2 |
| S5 | F02 T15 S5 Add the rerank configuration keys. | 11b6ed0 |
| S6 | F02 T15 S6 Document the rerank settings. | d4e2a76 |
| S7 | F02 T15 S7 Record close-out for reranking. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

`tributary serve` does not construct a reranker yet. The client, the pipeline, and the config keys run as unit tests, with no call to `api.voyageai.com`:

```bash
go test ./internal/rerank/ ./internal/search/ ./internal/config/ -count=1 -run 'TestVoyage|TestFake|TestSearchAppliesRerank|TestApplyRerank|TestDiversify|TestLoad$'
```

Success: all three packages pass. `TestVoyage` checks a recorded success body (the higher score follows `index`, not slice order), HTTP 429 and 500 without the response body in the error, a malformed body, a duplicate index, token capping, and a canceled context. `TestSearchAppliesRerank` checks that a fake score moves chunk 2 first with `Reranked` true, and that an error or a timeout keeps fused order, logs `rerank_degraded`, and returns that warning. `TestLoad` checks provider `none`, model `rerank-3-lite`, and that `voyage` without `TRIBUTARY_RERANK__API_KEY` fails as `config: missing rerank.api_key`.

The example file leaves reranking off:

```yaml
rerank:
  provider: none
  model: rerank-3-lite
  base_url: https://api.voyageai.com/v1
  timeout: 3s
  max_doc_tokens: 500
  max_query_tokens: 1000
```

## Learnings

- Dialectic: nothing to capture — session was routine. The code graph is current. `Settings` references `Reranker` (EXTRACTED). Inferred edges from the interface method to `Fake.Rerank` and `Client.Rerank` were not encoded. `reranker.mdc` already says to map by `index`, cap with `chunk.Prefix`, and omit the query and the key from the info log. `retrieval.mdc` already says a timeout or error keeps fused order, logs `rerank_degraded`, and adds one warnings entry.

## Reality notes

Recorded by `/task-1-plan` on 2026-12-02. `internal/rerank` does not exist. `Search` is validate, then BM25 and vector in parallel, then `Fuse`, then `Diversify`, then `attachLinks`. `Fused` has no passage text. `ListChunkTexts` runs only after diversify. `SearchResponse` has no warnings or reranked flag. The info log hard-codes `reranked` false. `mergeRun` drops `RankSources.Rerank`. `search.rerank_candidates` is validated (50–150, default 100) and unused. `search.New` is called only from the search integration tests. `serve` does not construct a retriever. Config has no `rerank` section. The docs still say reranking is absent. No Voyage SDK is imported.
