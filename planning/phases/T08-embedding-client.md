# T08 — Embedding client

**Status**: Done
**Feature**: F01
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T07
**Next**: T09
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Delivers the OpenAI-compatible embedding client (batched, bounded concurrency, retries with backoff, timeouts), `embedding_set` handling so vectors from a new model can be backfilled side by side and switched atomically, a deterministic fake embedder for unit tests, and the compatibility check that must pass before the local server and the bulk host are mixed in one set. It is the first external process: it needs the `embedding_sets` table (T07), and the ingest pipeline (T09) calls it.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-02 | planned | Pending | Planned | execution plan for the embedding client | task-1-plan |
| 2026-12-02 | started | Planned | InProgress | execute in autonomous mode | task-2-execute |
| 2026-12-02 | completed | InProgress | Done | verify, dialectic, close-out S8 | task-3-complete |

## Requirements

- [x] `internal/embed`: a small consumer-declared `Embedder` interface and an OpenAI-compatible client calling `POST {base_url}/v1/embeddings` (F01 D12, go.mdc conventions).
- [x] Batching default 32 inputs per call; bounded concurrency default 4; retries with backoff on 429/5xx; per-request timeout. Config key names chosen during /task-1-plan; the API key comes from the environment only (F01 D12, D3).
- [x] Model Qwen3-Embedding-0.6B, 1,024 dimensions. Responses are checked: vector count equals input count, order by `index`, dimension 1024 (F01 Constraint).
- [x] Documents are embedded without an instruction. Queries (F02) use `Instruct: <task>\nQuery: <text>`; whether the query formatter lands here or in F02 is chosen during /task-1-plan (F01 D12).
- [x] `embedding_sets` (model id, dimensions, endpoint label, created_at, `active`): create or look up a set, one active set, atomic switch, via `internal/store` (F01 D12, ingest.mdc 8).
- [x] Fake embedder (deterministic hash vectors) used by unit tests; no test, lint or CI step calls a real endpoint (F01 D12, hub quality bar).
- [x] Compatibility check: embeds the same sample texts through the local server and the bulk API host and requires cosine ≥ 0.99 before they share a set; otherwise the bulk host is not used (F01 D12). Command name and shape chosen during /task-1-plan (F01 D2 lists only `serve`, `migrate`, `push`, later `eval`).
- [x] The real compatibility run against the bulk host is a manual operator step: a few sample texts, cost well under one US cent, recorded in the task file. Agents do not run it without an explicit yes.
- [x] Logs per batch: operation, outcome, counts, latency, retry count; never input text or keys (F01 D4).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Read `.cursor/rules/embeddings.mdc`: hosts differ in path prefix (store the base URL up to the version prefix, append `/embeddings`), the local server truncates at its default context length, normalize vectors in the client.
- Unit tests use `httptest.Server` for the wire format (429 then 200, 5xx exhaustion, timeout, wrong dimension, shuffled `index`) and the fake embedder elsewhere. Use `errgroup` with `SetLimit` for concurrency (go.mdc 8).
- Pitfalls: some OpenAI-compatible servers default to or reject `encoding_format`; inputs over the model's context may be truncated silently; honour `Retry-After` when present; context cancellation must stop retries.
- Never start, stop or reconfigure the shared embedding server container; reach it only by its configured URL (local-stack.mdc 2).
- Spokes: `ingest.mdc`, `go.mdc` logging (internal/embed), `security.mdc` (API key handling).
- Reference: F01 D3, D4, D12, D15; `planning/checklists/observability.md`.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-02
**Codebase snapshot:** branch `T08-embedding-client` at `34bb84a` (`F01 T07 S8 Record close-out for the local database stack.`), opened off `T07-local-database`. `main` is `71de5eb`. Working tree clean at plan time. No `internal/embed` package.
**Feature:** F01
**Execute model:** medium/small
**Behavior change:** yes
**Irreversible:** no

Size check passed. The title is one capability. The behavior acceptance criteria are the batching client, response checks, one active set, and the cosine threshold, plus the docs page. Config, the client, the set lookup, the command, and the docs are that one surface. Seven commits below are slices inside this task, not a split.

### Context for executor

Build the OpenAI-compatible embedding client, the config that feeds it, a deterministic fake, create-or-lookup for embedding sets, and `tributary embed check`. Ingest does not call this yet. That is T09.

Binding choices are already in `.cursor/rules/decisions.mdc` (2026-12-02 entries). Do not reopen them.

- **URL.** `embed.ParseBaseURL` accepts an empty string as unset. Otherwise the value is an absolute `http` or `https` URL with a host, no userinfo, no query, and no fragment. Trim one trailing slash. Reject a path that is `/embeddings` or ends in `/embeddings`. The client posts to `base + "/embeddings"`. `http://127.0.0.1:11434/v1` becomes `http://127.0.0.1:11434/v1/embeddings`. `https://api.deepinfra.com/v1/openai` becomes `https://api.deepinfra.com/v1/openai/embeddings`. Do not join `/v1/embeddings`.
- **Request.** JSON object `model`, `input` (always a JSON array of strings), `encoding_format` `"float"`. No `dimensions` field. Header `Content-Type: application/json`. `Authorization: Bearer <key>` only when the key is non-empty.
- **Response.** Read at most 8 MiB. `data[].index` is a pointer so a missing index fails the batch. Every index in `[0, n)` appears once. Each `embedding` has length `embed.Dimensions` (1024), no NaN or Inf, and a non-zero L2 norm. Reorder by index. L2-normalize each vector before returning it. Wrap errors as `embed: …` and do not include the input text, the response body, or the API key.
- **What is embedded.** Document text is `chunk.Chunk.SearchText` (`header + "\n" + text`), already built by T06. This task does not prepend a header and does not hash. `EmbedQuery` sends `FormatQuery` output, not the raw question.
- **Instruction.** `FormatQuery(instruction, query)` returns `Instruct: ` + instruction + `\nQuery: ` + query (space after `Query:`). Empty instruction or blank query is an error. The default instruction is `Given a research question, retrieve passages that answer it` (F02 D2). The Hugging Face transformers helper omits that space; do not copy it. Confirmed 2026-12-02: model card https://huggingface.co/Qwen/Qwen3-Embedding-0.6B (1024 dims, documents have no instruction, queries use `Instruct` / `Query`, vectors are L2-normalized), Ollama https://docs.ollama.com/api/openai-compatibility (`/v1/embeddings` accepts `model`, `input` string or string array, encoding format; `dimensions` exists and we still omit it), DeepInfra https://docs.deepinfra.com/apis/embeddings (`POST /v1/openai/embeddings`, `encoding_format` float).
- **Token guard.** Before any HTTP call, `chunk.Count` on the string that would be sent. `chunk.Count` is cl100k and is not the Qwen tokenizer. If any input exceeds `max_input_tokens`, return `embed: input exceeds max tokens` and do not call the server. Default 3072, under Ollama's default 4096 context, which truncates silently.
- **Retries.** Retry HTTP 429 and any status ≥ 500. Do not retry other 4xx, including 400 and 408. `max_retries` is the number of extra attempts (default 3, so 4 tries). `Retry-After` seconds or an HTTP date wins over backoff; a delay ≤ 0 falls through to backoff; cap the sleep at 30s. Otherwise delay is `min(5s, 200ms * 2^attempt) * (0.8 + 0.4*r)` with `r` in `[0, 1)` and attempt starting at 0. Context cancellation ends the sleep and the retries. Per-attempt timeout is `context.WithTimeout` of `request_timeout` (default 30s). The `http.Client` timeout stays 0. Sleep and the random source are injectable fields so tests do not wait.
- **Concurrency.** `errgroup.SetLimit` (`golang.org/x/sync/errgroup` v0.25.0, already in `go.sum` as indirect). `go mod tidy` may move it to the direct block. Do not bump it. Batches are at most `batch_size` (default 32). Results keep input order.
- **Logs.** `log/slog` JSON, `component` `embed`, message `embed_batch`. Fields: `outcome` `ok` or `error`, `operation` `embed_batch`, `input_count`, `latency_ms`, `retry_count`. On failure add `error_class`: `canceled`, `timeout`, `status` (also log `status` int), `invalid_response`, `context_length`, `transport`. Never log input text, vectors, the API key, or a URL that contains userinfo. A nil logger discards.
- **Fake.** `embed.Fake` hashes the exact string it would send. For dimension `i` in `0..1023`, `sha256(text + "\n" + strconv.Itoa(i))`, take the first four bytes as a big-endian uint32, convert with `float32(int32(u)) / float32(math.MaxInt32)`, then L2-normalize. Same text, same vector. It records `Calls [][]string` and `QueryCalls []string`, then returns `Err` if set. `EmbedQuery` formats first, then hashes that string. `NewFake(instruction string)`.
- **Check.** `Check(ctx, local, bulk Embedder, docs, queries []string) (min float64, error)` embeds all docs with one `EmbedDocuments` per side and each query with `EmbedQuery`. Cosine is the float64 dot product over the product of the L2 norms. `Compatible(min)` is `min >= 0.99`. The constant is `embed.MinCompatibleCosine`. The check does not touch the database.
- **Samples.** `CompatibilityTexts(maxTokens int) (docs, queries []string, error)`. Three documents and two queries, all original neutral sentences: `A small stone lighthouse stands on a grey coast.`, `The river passes under a stone bridge and continues toward the sea.`, and that first sentence's lamp line repeated until `chunk.Count` is in `(maxTokens-64, maxTokens]`. The repeated sentence is `The lighthouse lamp turns over the grey water. `. Queries: `Where does the lighthouse stand?` and `What runs under the stone bridge?`. No text from `.private/` and no copyrighted passage.
- **Config.** Only `internal/config` reads the environment. `internal/embed` does not. `config.Load` calls `embed.ParseBaseURL`. Fields on `Config`: `EmbedBaseURL`, `EmbedModel`, `EmbedEndpointLabel`, `EmbedBatchSize`, `EmbedConcurrency`, `EmbedRequestTimeout`, `EmbedMaxRetries`, `EmbedMaxInputTokens`, `EmbedQueryInstruction`, `EmbedAPIKey`, `EmbedLocalAPIKey`, `EmbedBulkAPIKey`. Validation errors use `config: invalid embed.<key>` or the secret-key error, and never include the value. `embed` is added to `allowed` and the non-secret env map. The three API key variables are special-cased in the `load` switch, like `TRIBUTARY_DB__URL`. Do not add `embed` to `secretSections`. Reject YAML key `api_key` under `embed` before the unknown-key error.
- **Sets.** Schema already has `embedding_sets` (`model_id`, `dimensions CHECK (= 1024)`, `endpoint_label`, `created_at`, `active`) and `chunk_embeddings.embedding halfvec(1024)`. `CreateEmbeddingSet` inserts inactive. `ActivateEmbeddingSet` switches in one transaction. There is no lookup. Add it. Do not add a second vector type. `InsertChunkEmbedding` stays as it is for T09.
- **Command.** Stdlib `flag`, matching `serve` and `migrate` in `cmd/tributary/main.go`. `run` gains `case "embed"`. The process key is not sent to either check host. Local and bulk keys come from the two check env vars. Shared limits, the instruction, and the log level come from config. `serve` does not construct a client.
- **Fixture.** Unit tests use `httptest.Server` and `embed.Fake`. The cosine threshold is proven with constructed vectors. No test, lint, or CI step calls a real endpoint. Do not start, stop, or reconfigure the shared embedding server or any container outside this project's Compose stack.

Key files:

- `internal/config/config.go`, `internal/config/config_test.go`, `tributary.example.yaml`
- `internal/embed/url.go`, `embed.go`, `fake.go`, `client.go`, `check.go`, `samples.go`, and their tests
- `internal/chunk/chunk.go` (`SearchText`, `Count`) — read only
- `internal/store/store.go`, `internal/store/store_integration_test.go`, `queries/store.sql`, `sqlc.yaml`, `migrations/00002_embedding_set_identity.sql`, `migrations/embed.go` (`go:embed *.sql`)
- `internal/logx/logx.go` — `NewHandler`, `WithComponent`
- `cmd/tributary/main.go`, `cmd/tributary/main_test.go`, new `cmd/tributary/embed.go`
- Docs listed in S7

Invariants: `go.mdc` (table tests, `ctx` first, wrapped errors, `errgroup.SetLimit`, slog, no secrets in logs). `embeddings.mdc` and `ingest.mdc` (batch, retry, normalize, one active set, cosine 0.99). `database.mdc` (sqlc output committed, no SQL outside the store, integration build tag). `docs.mdc` (same-task doc update, `/tributary/<slug>/` with a trailing slash, sidebar slugs unprefixed). `private-material.mdc`. `security.mdc`: the key stays out of source, logs, and commits. Load `planning/checklists/security.md` before the client slice because this task handles a secret. Do not edit `.cursor/rules/` in execute.

`/task-2-execute` sets Status to `InProgress`, commits each green slice locally, and does not push. Record each SHA in the Commits table of this file in that same commit. Stage named paths. Never `git add -A`, never `--no-verify`, never a commit on `main`.

### Steps

1. **S1 red.** Add `internal/embed/url_test.go` table cases for `ParseBaseURL` (empty, both example prefixes, trailing slash, userinfo, query, fragment, `ftp`, path ending in `/embeddings`). Add `config_test.go` cases: defaults when `embed` is absent; both URL and model set; model without URL rejected; URL without model rejected; batch `0` and `129` rejected, `1` and `128` accepted; concurrency `0` and `9` rejected; timeout `0s` and `3m` rejected, `2m` accepted; retries `-1` and `9` rejected, `0` accepted; max tokens `255` and `30001` rejected; instruction containing a newline rejected; endpoint label with a space rejected; YAML `embed.api_key` returns `config: secret key "embed.api_key" is not allowed in YAML` and the error does not contain the value; `TRIBUTARY_EMBED__API_KEY`, `TRIBUTARY_EMBED__LOCAL_API_KEY`, and `TRIBUTARY_EMBED__BULK_API_KEY` populate the fields; an unknown `TRIBUTARY_EMBED__NOPE` fails; `Load("tributary.example.yaml")` succeeds. → verify: `go test ./internal/config/ ./internal/embed/` fails because the parser or the fields are missing. The failure is a compile or assertion failure, not a network call.

2. **S1 green.** Implement `ParseBaseURL` and the config fields, allow-list, defaults, validation, and example file. `tributary.example.yaml` lists every non-secret `embed` key that has a default and comments the two base URLs and model ids without setting them. Do not put an API key in the file. → verify: the new tests pass and a forced `config: invalid embed.batch_size` error does not contain a key planted with `TRIBUTARY_EMBED__API_KEY`. `make verify` is green.

3. Commit S1 with the subject below. → verify: `git log -1 --format=%s` equals that subject. `git status` does not show `main`.

4. **S2 red.** Tests for `FormatQuery` (exact spaced string, empty query, instruction with a newline), `Fake` (same text same vector, different text different vector, norm within `1e-5` of 1, `Err` is returned after the call is recorded, `EmbedQuery` hashes the formatted string), `Cosine` (parallel is 1, orthogonal is 0, zero vector errors, NaN errors), `Compatible` (`0.99` true, `math.Nextafter(0.99, 0)` false), and `Check` using a stub `Embedder` (identical vectors pass, a pair at 0.98 returns a minimum below 0.99, docs go to `EmbedDocuments`, queries go to `EmbedQuery`). `CompatibilityTexts(3072)` returns 3 docs and 2 queries, and the third doc's `chunk.Count` is in `(3008, 3072]`. → verify: `go test ./internal/embed/` fails on the new assertions or missing symbols, with no HTTP listener.

5. **S2 green.** Implement the fake, formatter, cosine, check, and sample texts. → verify: `go test ./internal/embed/` passes and does not dial a network. `make verify` is green.

6. Commit S2. → verify: subject matches, and the commit does not contain `client.go`.

7. **S3 red.** `httptest` tests: path join for `/v1` and `/v1/openai`; JSON has `model`, an array `input`, and `encoding_format` `float`, and has no `dimensions` key; `Authorization` is absent when the key is empty and is `Bearer` when set; 33 inputs make two requests sized 32 and 1; a handler that blocks shows at most 4 in flight when concurrency is 4 and batch size is 1; shuffled indexes are reassembled; missing, duplicate, or extra index fails; wrong length, NaN, and a zero vector fail; an over-long input (by `chunk.Count`) makes zero requests; returned vectors have norm within `1e-5` of 1. Capture slog JSON and assert the success line has `outcome`, `input_count`, `latency_ms`, and `retry_count` 0, and does not contain the input text or the key. → verify: `go test ./internal/embed/ -run TestClient` fails because the client is missing or the behavior is wrong. No real host.

8. **S3 green.** Implement `Settings` and `New`. `HTTPClient`, `Sleep`, and `Rand` are fields tests can set. Default sleep uses a timer and `ctx.Done()`. Default rand is per client. Empty `EmbedDocuments` returns an empty slice and does not call HTTP. `EmbedQuery` formats, checks the token guard on the formatted string, and embeds that one string. → verify: the S3 tests pass. `make verify` is green.

9. Commit S3. → verify: subject matches.

10. **S4 red.** Add tests: 429 with `Retry-After: 1` then 200 sleeps exactly 1s (injected sleeper, rand fixed so backoff would be visible) and tries twice; 503 without `Retry-After` then 200 sleeps once inside 160ms–240ms when the random value is 0.5 (multiplier 1, base 200ms); 400 is one attempt; five 500s with `max_retries` 3 is four attempts and an error; a cancelled context during sleep returns before 100ms using the real sleeper; the failure log has `outcome` `error`, `error_class`, and `retry_count`, and omits the input. → verify: `go test ./internal/embed/ -run 'TestClientRetry|TestClientTimeout|TestClientCancel'` fails because the client does not retry. The red run must not take more than a couple of seconds.

11. **S4 green.** Add the retry loop. One batch failure cancels the errgroup context. → verify: the new tests pass, `go.mod` still says `golang.org/x/sync v0.25.0` if the import promoted it, and `make verify` is green.

12. Commit S4. → verify: subject matches.

13. **S5 red.** In `store_integration_test.go` (`//go:build integration`), `TestEnsureEmbeddingSet`: two ensures with the same model and label return one id; a second label returns another id; empty model or label errors and does not insert; `ActiveEmbeddingSet` is `pgx.ErrNoRows` when none are active; after `ActivateEmbeddingSet`, `ActiveEmbeddingSet` returns that id and the other row is inactive. `t.Cleanup` deletes the ids. Do not change `TestActivateEmbeddingSet`. → verify: `go test -tags integration ./internal/store/ -run TestEnsureEmbeddingSet` fails to compile because the method is missing. That red run does not need a database.

14. **S5 green.** Add `migrations/00002_embedding_set_identity.sql` with `-- +goose Up` and `-- +goose Down` and `CREATE UNIQUE INDEX embedding_sets_model_endpoint ON embedding_sets (model_id, endpoint_label)`. Add `GetEmbeddingSetByModelEndpoint` and `GetActiveEmbeddingSet` to `queries/store.sql`. Run `make sqlc` and commit `internal/store/db`. Implement `EmbeddingSet`, `EnsureEmbeddingSet`, and `ActiveEmbeddingSet` on `Store`. `EnsureEmbeddingSet` selects, inserts dimensions 1024 through the existing insert query when missing, and on Postgres `23505` selects again on the pool. Do not select after a failed insert inside the same transaction. → verify: `go test ./migrations/` passes and `Target()` is 2. If this project's Compose database is down, `make stack-up` and do not start any other container. `make test-integration` passes and leaves no embedding-set rows behind. `make sqlc` then `git diff --exit-code internal/store/db` is clean. `make verify` is green. If creating the unique index fails because rows already violate it, stop. Do not delete rows to force it.

15. Commit S5. → verify: subject matches. Generated sqlc files are in the commit. No hand edit inside `internal/store/db`.

16. **S6 red.** Extend `TestRun`'s exact usage string with the `embed` command and the check flags, and add `embed` with no subcommand (exit 2), `embed check` missing a flag (exit 2), and `eval` still exit 2. Add `embed_test.go`: two `httptest` servers, a temp config file that is empty, `--local-base-url` and `--bulk-base-url` pointed at those servers plus `/v1`. Identical 1024-d responses exit 0 and stdout is one JSON object `outcome` `pass`, `threshold` 0.99, `pairs` 5. Different responses exit 1 with `outcome` `refused`. Each server sees 3 POSTs to `/v1/embeddings`. A planted `TRIBUTARY_EMBED__API_KEY` is not sent and is not in stderr; `TRIBUTARY_EMBED__BULK_API_KEY` is sent only to the bulk server. → verify: `go test ./cmd/tributary/ -run 'TestRun|TestEmbedCheck'` fails because `embed` is still an unknown command. No real host.

17. **S6 green.** Implement `embed check`. Usage text, byte for byte, including the existing serve and migrate lines:

```
Usage: tributary <command>

Commands:
  serve    start the HTTP service
  migrate  apply database migrations
  push     push documents
  embed    embedding tools
  version  print the version

Serve flags:
  --config PATH   config file (env TRIBUTARY_CONFIG, default tributary.yaml)

Migrate flags:
  --config PATH   config file (env TRIBUTARY_CONFIG, default tributary.yaml)

Embed check flags:
  --config PATH         config file (env TRIBUTARY_CONFIG, default tributary.yaml)
  --local-base-url URL  local embedding base URL
  --local-model ID      local model id
  --bulk-base-url URL   bulk embedding base URL
  --bulk-model ID       bulk model id
```

`--help` on `embed` and `embed check` prints that flag block to stdout and exits 0. Stdout on a real check is one JSON object and nothing else. Logs go to stderr. Exit 1 on `refused` or `error`. The command does not open the database. → verify: the command tests pass, `eval` still exits 2, and `make verify` is green.

18. Commit S6. → verify: subject matches.

19. **S7 docs.** Update the pages that would otherwise stay false. Do not edit `docs/src/content/docs/decisions/0008-embeddings.md`. Add `docs/src/content/docs/decisions/0026-embedding-endpoint.md` with `sidebar.order: 26`, context, the URL-join decision, the formatter, the command, and a link that supersedes the URL sentence of [Embeddings](/tributary/decisions/0008-embeddings/). Link the intent the same way 0008 does. Add the bullet to `docs/src/content/docs/decisions/index.md`. Configuration page: replace the `Embeddings. Task T08.` bullet with an Embeddings section (the key table, the two example prefixes, model ids `qwen3-embedding:0.6b-fp16` and `Qwen/Qwen3-Embedding-0.6B`, and the note that `qwen3-embedding:0.6b` is the wrong tag for the check). Secrets table: the three embed key variables. Say an empty process key sends no `Authorization` header, and `embed.api_key` in YAML fails startup. Self-hosting: replace the "Task T08 adds…" paragraph. The embedding server stays external. Agents do not start or stop it. State the path join, the check command, cosine 0.99, and that a failed check means a separate `endpoint_label`. CLI page: document `embed check`, the flags, the exit codes, and the two check key variables. `push` stays the T09 stub. `eval` stays unknown. Architecture page: the "what exists today" paragraph also names the embedding client and `tributary embed check`, and still says the ingest API is a later task. README: the secrets sentence lists the three new variables and says `embed.api_key` in YAML fails startup. Internal doc links use `/tributary/<slug>/` with a trailing slash. → verify: `make docs` passes. `rg -n "Embeddings\. Task T08" docs/src/content/docs` finds nothing. A body link added in this slice contains `/tributary/` and a trailing slash. Sidebar `slug` values stay unprefixed. `make verify` is green.

20. Commit S7. → verify: subject matches. `git status` is clean except for anything execute still has to record. Do not push.

### Tests to add

- Config and `ParseBaseURL`: the cases in step 1. `Load("tributary.example.yaml")` with a clean environment.
- Fake, `FormatQuery`, `Cosine`, `Compatible`, `Check`, `CompatibilityTexts`: the cases in step 4. No sockets.
- Client wire: the cases in steps 7 and 10. `httptest` only. Injected sleep. Assert logs are free of input text and keys.
- Store: `TestEnsureEmbeddingSet` under `//go:build integration`, cleaned up. Existing activate test stays.
- CLI: exact usage string, usage errors exit 2, `eval` still unknown, httptest pass and refuse, bulk key not sent to the local server.

### Commit subjects

1. `F01 T08 S1 Add the embedding configuration keys.`
2. `F01 T08 S2 Add the fake embedder and cosine check.`
3. `F01 T08 S3 Add the embedding request and response checks.`
4. `F01 T08 S4 Retry failed embedding requests with backoff.`
5. `F01 T08 S5 Look up an embedding set by model and endpoint.`
6. `F01 T08 S6 Add the embedding compatibility command.`
7. `F01 T08 S7 Document the embedding client and compatibility check.`

Paths per slice, plus this task file when its Commits table changes:

1. `internal/embed/url.go`, `internal/embed/url_test.go`, `internal/config/config.go`, `internal/config/config_test.go`, `tributary.example.yaml`
2. `internal/embed/embed.go`, `internal/embed/fake.go`, `internal/embed/check.go`, `internal/embed/samples.go`, and the new `internal/embed/*_test.go` files
3. `internal/embed/client.go`, `internal/embed/client_test.go`
4. `internal/embed/client.go`, `internal/embed/client_test.go`, and `go.mod` / `go.sum` only if tidy moves `golang.org/x/sync`
5. `migrations/00002_embedding_set_identity.sql`, `queries/store.sql`, `internal/store/db/`, `internal/store/store.go`, `internal/store/store_integration_test.go`
6. `cmd/tributary/main.go`, `cmd/tributary/embed.go`, `cmd/tributary/main_test.go`, `cmd/tributary/embed_test.go`
7. `docs/src/content/docs/reference/configuration.md`, `docs/src/content/docs/reference/cli.md`, `docs/src/content/docs/self-hosting/index.md`, `docs/src/content/docs/architecture.md`, `docs/src/content/docs/decisions/0026-embedding-endpoint.md`, `docs/src/content/docs/decisions/index.md`, `README.md`

### Verify commands

- `make verify` before every commit
- S5: `make test-integration`, then `make sqlc` and `git diff --exit-code internal/store/db`
- S7: `make docs`

### Risks / pitfalls

- Joining `/v1/embeddings` 404s on DeepInfra. The tests for both prefixes are the guard.
- A missing JSON `index` unmarshals as 0. Use a pointer.
- Postgres aborts a transaction after unique violation `23505`. Re-read on the pool, not in that transaction.
- Ollama's default context is 4096 and `/v1/embeddings` cannot raise it. The guard is `chunk.Count`, which ignores nothing once it is given `SearchText` or the formatted query. `Chunk.TokenCount` is the body only. Do not use it for the guard.
- `Retry-After` must not get jitter. Backoff must. A test that sleeps for real will time out the suite.
- `encoding_format` is required by the spoke. A server that rejects it returns 400, and 400 is not retried.
- The example YAML must keep loading. An empty `base_url` is unset, not an invalid URL.
- `migrations.TestTarget` expects `Target()` to equal the number of migration files. `00002` makes that 2.
- Do not log the request body while debugging. It is the passage text.

### Pause points

- none. The paid compatibility run is not a step. Do not add one. An agent runs `tributary embed check` against a real host only after a human yes and a confirmed cost cap. A few sample texts are well under one US cent, and that fact does not authorize the run.

### Out of scope

- Calling the client from `serve` or from ingest. T09 does that, with `EmbedDocuments` on `SearchText`, `EnsureEmbeddingSet(cfg.EmbedModel, cfg.EmbedEndpointLabel)`, and `ActivateEmbeddingSet`.
- A second instruction key, query embedding inside search, or rewriting ADR 0008. T12 calls `EmbedQuery`.
- Inserting `chunk_embeddings` from this task. `InsertChunkEmbedding` and `HalfVector` stay the T09 path.
- Changing chunk boundaries, the document contract, or the 1024-dimension check.
- Gzip, `input_type`, an embedding SDK, or a new tokenizer.
- Starting the shared embedding server, Ollama, or any Compose project other than `tributary`.
- `push`, `eval`, and samples. T09, T39, and T10.

### Operator step (do not run)

Recorded for `/task-3-complete` to copy into Manual test. Execute does not run it.

```bash
TRIBUTARY_EMBED__BULK_API_KEY="$TRIBUTARY_EMBED__BULK_API_KEY" \
  go run ./cmd/tributary embed check --config tributary.yaml \
  --local-base-url 'http://127.0.0.1:11434/v1' \
  --local-model 'qwen3-embedding:0.6b-fp16' \
  --bulk-base-url 'https://api.deepinfra.com/v1/openai' \
  --bulk-model 'Qwen/Qwen3-Embedding-0.6B'
```

Pass looks like `{"outcome":"pass","min_cosine":…,"pairs":5,"threshold":0.99}` and exit 0. Below 0.99 is `outcome` `refused` and exit 1. Use a new `embed.endpoint_label` when it refuses.

### Execute model recommendation

- medium/small. The URL join, retry rules, store race, and command usage string are fixed above.

## Test Plan

- Proven without a paid API: the execution plan's `httptest` cases, the hash fake, and constructed vectors for cosine 0.99. `TestEnsureEmbeddingSet` is `//go:build integration`. `TestActivateEmbeddingSet` from T07 already covers the atomic switch.
- Manual (operator, not an agent): the command in the execution plan's operator step. Record cosine and cost in this file at close-out. Do not run it during execute.
- Commands: `make verify`, `make test-integration`, `make docs`
- Behavior changes: each slice's first product step is a failing test

## Acceptance Criteria

- [x] The client sends batches of at most 32 with at most 4 requests in flight, retries 429/5xx with backoff, and fails cleanly after the retry limit or timeout
- [x] Responses with the wrong count, order or dimension are rejected with a wrapped error
- [x] Exactly one `embedding_set` is active; switching the active set is atomic
- [x] The compatibility check passes at cosine ≥ 0.99 and refuses the bulk host below it (proven with fixture vectors)
- [x] Docs site: configuration reference (embedding keys) and self-hosting page (endpoints, compatibility check) updated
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

- `make verify`: green (lint, `go test ./...`, build) at close-out 2026-12-02
- `make test-integration`: green at S5 (Compose DB)
- `make docs`: green at S7 and close-out 2026-12-02
- `go test ./internal/embed/ -run TestClient`: httptest only, no live endpoint
- `go test ./cmd/tributary/ -run 'TestRun|TestEmbedCheck'`: httptest only
- Security checklist: secrets env-only; no keys in logs or commits; compat check keys scoped per host; reviewed 2026-12-02
- Observability: batch `embed_batch` slog JSON exercised in client tests; no new daemon — nothing else to observe
- Definition of done (`planning/checklists/definition-of-done.md`): applied 2026-12-02
- Docs check: configuration, CLI, self-hosting, architecture, and ADR 0026 match code (`embed.base_url` version prefix + `/embeddings` join, `embed check` does not write the database, cosine 0.99). ADR 0008 URL sentence is superseded by [0026](/tributary/decisions/0026-embedding-endpoint/) per S7; not edited in place.

## Files Modified

- `internal/embed/*`, `internal/config/config.go`, `tributary.example.yaml`
- `internal/store/store.go`, `queries/store.sql`, `migrations/00002_embedding_set_identity.sql`, `internal/store/db/`
- `cmd/tributary/main.go`, `cmd/tributary/embed.go`, `cmd/tributary/*_test.go`
- `docs/src/content/docs/reference/configuration.md`, `cli.md`, `self-hosting/index.md`, `architecture.md`, `decisions/0026-embedding-endpoint.md`, `decisions/index.md`
- `README.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F01 T08 S1 Add the embedding configuration keys. | 9ba5b03 |
| S2 | F01 T08 S2 Add the fake embedder and cosine check. | c3260d4 |
| S3 | F01 T08 S3 Add the embedding request and response checks. | bcc40ff |
| S4 | F01 T08 S4 Retry failed embedding requests with backoff. | 613c670 |
| S5 | F01 T08 S5 Look up an embedding set by model and endpoint. | e70a626 |
| S6 | F01 T08 S6 Add the embedding compatibility command. | 2a00bf9 |
| S7 | F01 T08 S7 Document the embedding client and compatibility check. | b586b1b |
| S8 | F01 T08 S8 Record close-out for the embedding client. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

**Automated (close-out):** `go test ./cmd/tributary/ -run TestEmbedCheck -count=1` — httptest servers, pass and refuse paths, no network.

**Operator (optional, paid bulk host):** not run at close-out — no cost cap approved for a live API call.

```bash
TRIBUTARY_EMBED__BULK_API_KEY="$TRIBUTARY_EMBED__BULK_API_KEY" \
  go run ./cmd/tributary embed check --config tributary.yaml \
  --local-base-url 'http://127.0.0.1:11434/v1' \
  --local-model 'qwen3-embedding:0.6b-fp16' \
  --bulk-base-url 'https://api.deepinfra.com/v1/openai' \
  --bulk-model 'Qwen/Qwen3-Embedding-0.6B'
```

Success: exit 0 and stdout `{"outcome":"pass",…,"threshold":0.99,"pairs":5}`. Below 0.99: exit 1 with `outcome` `refused` — use a separate `embed.endpoint_label` for the bulk host.

## Learnings

Dialectic: graph absent; Mode A no debugging triggers; Mode B — **Nothing to capture — session was routine.** Spokes `embeddings.mdc`, `ingest.mdc`, and `decisions.mdc` already encode URL join, check keys, and formatter choices from plan time.

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*

Recorded by T07 close-out on 2026-12-02. `internal/store` already has `CreateEmbeddingSet` (inserted inactive), `ActivateEmbeddingSet` (clears the active set and activates one in a single transaction; an unknown id is an error), and `InsertChunkEmbedding` taking a `pgvector.HalfVector`. A partial unique index allows one active set. `embedding_sets.dimensions` has `CHECK (dimensions = 1024)` and `chunk_embeddings.embedding` is `halfvec(1024)`, so another dimension needs a migration. There is no lookup-by-model query yet. Add it in `queries/` and regenerate with `make sqlc` rather than writing SQL outside the store.

Confirmed at plan time on 2026-12-02. Those store facts still hold. `internal/embed` does not exist, and config has no `embed` section. F02 D2 already sets the query instruction sentence, so the default is that sentence and not the model card's web-search example. The DeepInfra path is `/v1/openai/embeddings`, so `base_url` stops at the version prefix.
