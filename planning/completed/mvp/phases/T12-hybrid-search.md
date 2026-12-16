# T12 — Hybrid search core

**Status**: Done
**Feature**: F02
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T11
**Next**: T13
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Delivers `internal/search`: a query embedded with the Qwen3 instruction format, BM25 top 100 (`pg_search`) and vector top 100 (cosine on `halfvec`, active embedding set) run in parallel, fused by RRF (k = 60), sorted deterministically, narrowed by filters and diversified per document/source. It comes first in F02 because every later layer (reading units, policy, reranking, HTTP, MCP, the F03 harness) consumes its ranked candidates; it stands on F01's schema, BM25/HNSW indexes and embedding client (T07, T08) and is proved against the sample corpus (T10).

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-02 | planned | Pending | Planned | execution plan; relaxed_order; scale test deferred to T18 | task-1-plan |
| 2026-12-02 | started | Planned | InProgress | execution | task-2-execute |
| 2026-12-02 | completed | InProgress | Done | close-out; push skipped by human override | task-3-complete |

## Requirements

- [x] Pipeline in `internal/search`: `q` → (fewer than 3 letters/digits: BM25 only) → BM25 top 100 ∥ vector top 100 → RRF k = 60 → sort score desc, chunk id asc → keep top 12 (10–20) → diversity → result assembly; every K/limit is config (`search.*`, names fixed in `/task-1-plan`) (F02 D1)
- [x] Query embedding via `internal/embed` with the active embedding set and `Instruct: Given a research question, retrieve passages that answer it\nQuery: <q>`; instruction text configurable; documents carry no instruction (F02 D2)
- [x] Filters `kinds[]`, `published_after`/`published_before`, `topics[]` (slugs, all must match), `sources[]`, `language`, `provider`, `document_ids[]`; validated at the boundary; expressed inside the `pg_search` query for BM25 (F02 D3)
- [x] Filtered vector search uses pgvector iterative index scans (`hnsw.iterative_scan` = `relaxed_order` or `strict_order`, chosen during `/task-1-plan`) so a selective filter still fills a page (F02 D3)
- [x] Diversity: at most 3 chunks per document and 4 per source (configurable); adjacent chunks of one document merge into one hit with a combined locator (F02 D4)
- [x] Each result records `rank_sources` (`bm25`, `vector` ranks/scores; `rerank` empty until T15) (F02 D9)
- [x] Internal `Retriever` interface started with `Search(ctx, SearchRequest) (SearchResponse, error)`, shaped like the MCP `search` tool; `Expand`/`Fetch`/`ListFacets` added by T13/T16 (F02 D11)
- [x] One info log per search: `took_ms`, candidate counts per source, reranked flag, degradation; query text at debug only (F02 D12)
- [x] p50 latency measured on the sample corpus and recorded; whether a synthetic ~400k-chunk scale test runs here or in T18 is chosen during `/task-1-plan` (F02 Success)

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Suggested files: `internal/search/{search.go,fuse.go,diversity.go,filters.go}`, `queries/search.sql` (sqlc), `internal/search/search_integration_test.go`.
- Keep `Fuse`, `Diversify`, filter validation and the short-query rule pure; only candidate generation touches the DB. Run the two candidate queries with `errgroup`.
- Read `.cursor/rules/retrieval.mdc`, `.cursor/rules/paradedb.mdc` (BM25 syntax, `hnsw.iterative_scan`, `ef_search` — the default `ef_search` of 40 caps a top-100 vector query near 40 rows), `.cursor/rules/database.mdc`, `.cursor/rules/embeddings.mdc`, `.cursor/rules/go.mdc`.
- Pitfalls: *Filtered search returns a short page* — assert page size under a selective filter; *Order assumed from a map* — RRF accumulates in a map, sort with a total order; `SET LOCAL hnsw.iterative_scan` needs a transaction around the vector query.
- Reference: `planning/intents/F02.md` D1–D4, D11, D12; F01 D13–D15 (indexes, schema).

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-02
**Codebase snapshot:** `1f208c9` on `main` (F01 pull request #1 merged). Branch `T12-hybrid-search` opened from that commit. Working tree was clean.
**Feature:** F02
**Execute model:** medium/small
**Behavior change:** yes
**Irreversible:** no

Size note: one pipeline (index, candidate queries, fusion, diversity, config, docs). The title does not join two capabilities. Extra slices below stay inside this task.

### Reality check

- `internal/search` does not exist. No HTTP search route. `serve` does not construct a retriever. Leave it that way.
- `queries/store.sql` already has unfiltered `SearchChunksBM25` (`|||`, `pdb.score(id)::float8`, `ORDER BY pdb.score(id) DESC, id`) and `SearchChunksByCosine` (materialized CTE, `<=>` on `halfvec(1024)`, `distance + 0`). `store.SearchCosine` already sets `hnsw.ef_search` with `set_config(..., true)` inside a transaction. Neither method takes filters or sets `hnsw.iterative_scan`. Keep both methods. Add new ones.
- `migrations/00001_schema.sql` BM25 index is only `id` and `search_text`. The comment says T12 replaces it. Filter columns live on `documents`, `sources`, `providers`, and `document_topics`, so they cannot push under the BM25 `LIMIT` until they are copied onto `chunks` and listed in the index.
- pgvector 0.8.6 applies a filter after the HNSW scan unless `hnsw.iterative_scan` is set, and the documented filter is a `WHERE` on the same table as the vector. Copy the same filter columns onto `chunk_embeddings`. The HNSW index itself stays `halfvec_cosine_ops`, `m = 16`, `ef_construction = 64`.
- `chunks.id` is an identity. Tests resolve a passage by `external_id` plus text, never a hardcoded id. T11's chunk 54 was one database only.
- `scripts/fakeembed` and `embed.NewFake` return hash vectors. A hybrid rank on those vectors is not semantic. Passage assertions go through the stub below, not through "nearest hash wins."
- Query instruction already exists: `embed.query_instruction`, default `Given a research question, retrieve passages that answer it`. `embed.FormatQuery` / `EmbedQuery` add `Instruct: …\nQuery: …`. Do not add a second instruction key.
- Config keys are flat `section.key` (`search.bm25_limit`, not `search.bm25.limit`). `tributary.yaml` is gitignored. Edit `tributary.example.yaml` only.
- Docs stubs: `docs/src/content/docs/concepts/retrieval.md` ("planned"), configuration "Later sections" bullet "Search. Task T12." Sidebar already lists both. Body links use the `/tributary/…/` prefix. ADR `0013-hybrid-retrieval.md` already states the pipeline. Do not add an ADR.
- `architecture.md` says search is a later task. That sentence becomes false once this library exists.
- Sample corpus: 13 English documents, provider `sample`, topics `fiction` and `essay`. No question file. Integration tests load samples themselves under a unique provider. They do not assume `make samples-push`.
- T11 reality: only `tributary migrate` applies migrations. `serve` does not.

### Binding choices

- **Iterative scan:** `relaxed_order`. pgvector 0.8.6 docs (README at tag v0.8.6, fetched 2026-12-02): relaxed order has better recall; a `MATERIALIZED` CTE sorted by `distance + 0` restores order. `strict_order` is not used. This is a constant in the store, not a config key. ParadeDB filter docs fetched the same day: https://www.paradedb.com/docs/reference/filtering/indexed and https://www.paradedb.com/docs/reference/indexing/indexing-arrays .
- **Topics AND:** one predicate per slug, `$n::text = ANY(filter_topics)`, on a `pdb.literal` array. That is the documented array pushdown shape. `OR cardinality = 0` is rejected because it hides the predicate from the BM25 top-K scan. Empty topic list means the predicate is omitted, not ORed.
- **Source cap key:** `filter_provider + "\x00" + filter_source` (`sources.external_id`). `document_ids` are `documents.id` (int64). Date bounds are inclusive (`>=` / `<=`), UTC. A nil language stores `''` and matches no language filter.
- **Binding for T18:** T18 owns the synthetic ~400k-chunk scale test. Insert with the fake embedder (no paid API). Record p50 against ≤ 300 ms without reranking and ≤ 1.5 s with the reranker, and say whether reranker time is included. If `hnsw.max_scan_tuples` (default 20000) leaves a filtered page short at that scale, raise it in the same transaction before adding a config key. T12 only records p50 of `Retriever.Search` on the 13-document sample corpus with the fake embedder. T12 does not assert 300 ms.

### Context for executor

Goal: add `internal/search` so a query is embedded with the existing Qwen3 instruction, BM25 and vector each return their configured top K in parallel, RRF (k = 60) fuses them, the top `search.keep` rows are diversified and adjacent chunks merge, and filters narrow both candidate queries. No HTTP route.

Key files:

- `migrations/00003_search_filters.sql` (new)
- `queries/store.sql` — extend `InsertChunk` and `InsertChunkEmbedding`; add `ListChunksByIDs`, `UpdateChunkFilters`, `UpdateEmbeddingFilters`
- `internal/store/store.go` — `chunkParams`, `insertChunks`, `insertChunksWithKeep`, `UpdateDocumentMeta`
- `internal/store/candidates.go` (new) and `internal/store/candidates_test.go` (new)
- `internal/store/index_integration_test.go` — `TestSearchIndexes` still requires `stemmer=english`, `search_text`, and an `id` tiebreaker
- `internal/store/ingest_integration_test.go` — `TestUpdateDocumentMetaKeepsChunks`
- `internal/search/fuse.go`, `diversity.go`, `filters.go`, `search.go`, `fuse_test.go`, `search_integration_test.go` (new)
- `internal/config/config.go`, `internal/config/config_test.go`, `tributary.example.yaml`
- `docs/src/content/docs/concepts/retrieval.md`
- `docs/src/content/docs/reference/configuration.md`
- `docs/src/content/docs/architecture.md`

Invariants:

- No paid API. Embeddings in tests are `embed.NewFake` or hand-written 1024-d unit vectors (`pgvector.NewHalfVector`). `CGO_ENABLED=0`.
- sqlc output is committed, never hand-edited. `make sqlc` after the SQL change, same commit.
- Candidate SQL is parameters only. User text is never concatenated into the statement.
- Do not iterate a map for result order. Sort score descending, chunk id ascending.
- Info logs omit query text. One `search` info line per call. `component` is `search` via `logx.WithComponent`.
- Integration tests: `//go:build integration`, local Compose DB, unique provider slug, `t.Cleanup` deletes that provider's rows. Do not truncate the database.
- Do not drop or rewrite `SearchBM25` / `SearchCosine`. Existing tests call them.
- Goose runs this migration in a transaction. `CREATE INDEX` here is ordinary, not `CONCURRENTLY`.
- Neutral names only. Sample assertions use `samples/` files already in the repo.

Config keys (flat, non-secret). Out of range fails startup with `config: invalid <key>` and does not echo the value.

| Key | Default | Allowed | Environment |
| --- | --- | --- | --- |
| `search.bm25_limit` | 100 | 1–500 | `TRIBUTARY_SEARCH__BM25_LIMIT` |
| `search.vector_limit` | 100 | 1–500 | `TRIBUTARY_SEARCH__VECTOR_LIMIT` |
| `search.rrf_k` | 60 | 1–1000 | `TRIBUTARY_SEARCH__RRF_K` |
| `search.rerank_candidates` | 100 | 50–150 | `TRIBUTARY_SEARCH__RERANK_CANDIDATES` |
| `search.keep` | 12 | 10–20 | `TRIBUTARY_SEARCH__KEEP` |
| `search.max_per_document` | 3 | 1–20 | `TRIBUTARY_SEARCH__MAX_PER_DOCUMENT` |
| `search.max_per_source` | 4 | 1–50 | `TRIBUTARY_SEARCH__MAX_PER_SOURCE` |
| `search.max_query_bytes` | 2000 | 1–8000 | `TRIBUTARY_SEARCH__MAX_QUERY_BYTES` |

`search.rerank_candidates` is validated and stored. T12 does not read it and does not truncate to it. T15 will rerank that many fused rows. T12 keeps `search.keep` rows from the full fused list, then diversifies.

`embed.query_instruction` stays the instruction. The short-query threshold is the constant 3 (Unicode letters and digits), not a config key.

### Steps

1. Commit this plan file and the INDEX status edit alone. → verify: `git log -1 --format=%s` matches the S1 subject and `make verify` is green.

2. Add `internal/search/fuse_test.go` with the cases in Tests to add, calling `Fuse`, `Diversify`, `AlnumCount`, and `Validate` which do not exist yet. → verify: `go test ./internal/search/` fails because those symbols are undefined.

3. Implement `internal/search/fuse.go`, `diversity.go`, and `filters.go` to the contracts below. No database import. → verify: `go test ./internal/search/` passes.

4. Add failing store tests before the migration: `TestCandidateSQL` (no build tag) for the builder, and `//go:build integration` tests `TestFilteredBM25FillsPage` and `TestFilteredVectorFillsPage`. → verify: `go test ./internal/store/ -count=1 -run TestCandidateSQL` fails to compile, and the integration tests fail to compile or fail on a missing method. Do not commit red.

5. Add `migrations/00003_search_filters.sql`, extend queries, run `make sqlc`, write filter columns on insert and on `UpdateDocumentMeta`, and add `internal/store/candidates.go`. → verify: `go test ./internal/store/ -count=1 -run TestCandidateSQL` passes; `go test -tags integration ./internal/store/ -count=1 -run 'TestFiltered|TestSearchIndexes|TestUpdateDocumentMeta|TestBM25'` passes.

6. Add `internal/search/search.go` and `search_integration_test.go`. The service test is written first and run red (missing `New` / `Search`), then implemented. → verify: red run fails on the missing API; `go test -tags integration ./internal/search/ -count=1` then passes and prints `p50_ms=`.

7. Add the `search.*` keys, example YAML, and config test rows. → verify: `go test ./internal/config/ -count=1` passes, including an unknown `search.nope` failure and `search.keep: 9` → `config: invalid search.keep`.

8. Rewrite the retrieval concept page and the configuration search section. Put the printed `p50_ms` into the retrieval page. Adjust the one architecture sentence. → verify: `make docs` exits 0; `rg` finds `search.bm25_limit`, `relaxed_order`, and `p50_ms` value on the retrieval page; architecture no longer says search is a later task; `reference/search-api.md` still says T16.

9. `make verify` and `make test-integration`. → verify: both exit 0.

Contracts the tests lock:

**Fusion.** `Fuse(k int, bm25, vector []Candidate) []Fused`. Input order is rank order (BM25 already score desc, id asc; vector already distance asc, id asc). Rank is 1-based. Score is the sum of `1 / float64(k + rank)` over lists that contain the chunk. Sort score desc, chunk id asc. A chunk in only one list still appears. `k < 1` returns an error. Do not re-sort the inputs.

**Short query.** `AlnumCount` counts Unicode letters and digits (`unicode.IsLetter`, `unicode.IsDigit`). Fewer than 3 means BM25 only: do not call `EmbedQuery`.

**Validate** (boundary, before any I/O). Trim the query with `strings.TrimSpace`. Reject empty; reject `len(trimmed) > MaxQueryBytes`; reject a kind not in `contract` kinds (`article`, `podcast_episode`, `video`, `book`, `report`, `documentary`, `other`); reject duplicate kinds; reject a topic slug that fails `^[a-z0-9]+(?:-[a-z0-9]+)*$`, a slug longer than 64, duplicates, or more than 32 topics; reject an empty source, a source longer than 128, or more than 32 sources; reject a language that fails `language.Parse` or is `language.Und` (compare the caller's original string, do not rewrite it); reject an empty provider or a provider longer than 64; reject `document_ids` ≤ 0 or more than 100; reject `published_after` after `published_before`. Return a typed error a caller can branch on. Limits above are constants in `filters.go`, matching the contract's topic cap of 32.

**Diversify.** Walk the fused list (already sorted). Keep a chunk while its document count is under `maxPerDocument` and its source count is under `maxPerSource`. Stop at `keep` kept chunks. Then, per document, merge kept chunks whose ordinals differ by 1 into one hit (0 and 2 do not merge). The hit sits where its highest-score chunk sat. Hit score and `RankSources` come from that chunk. Locator: `document_id`; `section_path` of the lowest ordinal; min `start_char` / min `start_ms`; max `end_char` / max `end_ms`. `ChunkIDs` are the run in ordinal order. `Rerank` is nil. `Warnings` is an empty non-nil slice.

**Retriever.**

```go
type Retriever interface {
    Search(ctx context.Context, req SearchRequest) (SearchResponse, error)
}
```

`Search` trims and validates, then runs BM25 and the vector branch with `errgroup` and `SetLimit(2)`. The vector branch is `ActiveEmbeddingSet`, then `EmbedQuery` on the trimmed query, then `SearchCosineFiltered`. A short query runs BM25 only and leaves `Vector` nil on every hit. Missing active set, embed error, or SQL error fails the request (no partial result). Log one info line: message `search`, `took_ms`, `bm25_candidates`, `vector_candidates` (0 when skipped), `reranked` false, `degradation` `""`. Debug line may include the query. Failure log: `outcome` `failure`, `operation` `search`, `error_class`, no query text at info.

**Filter columns** on both `chunks` and `chunk_embeddings`, all `NOT NULL`: `filter_kind text`, `filter_published_at timestamptz`, `filter_language text` (`''` when the document language is nil), `filter_source text` (`Source.ID`), `filter_provider text` (`Document.Provider`), `filter_topics text[]` (slugs sorted, `'{}'` when none). Also `chunk_embeddings.document_id bigint NOT NULL` referencing `documents`.

Migration order: add columns nullable, backfill from `documents` / `sources` / `providers` / `document_topics`, set `NOT NULL`, `DROP INDEX chunks_search_idx`, recreate:

```sql
CREATE INDEX chunks_search_idx ON chunks USING paradedb (
  id,
  document_id,
  (search_text::pdb.simple('stemmer=english')),
  (filter_kind::pdb.literal),
  filter_published_at,
  (filter_language::pdb.literal),
  (filter_source::pdb.literal),
  (filter_provider::pdb.literal),
  (filter_topics::pdb.literal)
);
```

Down: drop that index, recreate the 00001 index `(id, (search_text::pdb.simple('stemmer=english')))`, drop the new columns. Do not drop documents.

`CreateDocument` and `ReplaceDocumentContent` write the columns in `InsertChunk` and `InsertChunkEmbedding`. `UpdateDocumentMeta` runs `UpdateChunkFilters` and `UpdateEmbeddingFilters` in its existing transaction so a metadata-only upsert cannot leave stale filters.

**Candidate SQL builder** in `internal/store/candidates.go`. Fixed fragments only, in this order, placeholders counted up from `$1`:

BM25:

```sql
SELECT id, document_id, pdb.score(id)::float8 AS score
FROM chunks
WHERE search_text ||| $1
```

then, only when set: `AND filter_kind = ANY($n::text[])`, `AND filter_published_at >= $n::timestamptz`, `AND filter_published_at <= $n::timestamptz`, one `AND $n::text = ANY(filter_topics)` per topic slug, `AND filter_source = ANY($n::text[])`, `AND filter_language = $n`, `AND filter_provider = $n`, `AND document_id = ANY($n::bigint[])`, then `ORDER BY pdb.score(id) DESC, id LIMIT $last`.

Vector, inside the transaction after `set_config('hnsw.ef_search', limit, true)` and `set_config('hnsw.iterative_scan', 'relaxed_order', true)`:

```sql
WITH r AS MATERIALIZED (
  SELECT chunk_id, (embedding <=> $1::halfvec(1024))::float8 AS distance
  FROM chunk_embeddings
  WHERE embedding_set_id = $2
  -- same filter fragments, next placeholders
  ORDER BY embedding <=> $1::halfvec(1024)
  LIMIT $last
)
SELECT chunk_id, distance FROM r ORDER BY distance + 0, chunk_id
```

`$1` is passed twice in the args if the statement names `$1` twice; do not invent a second placeholder number. Both methods then load locators with sqlc `ListChunksByIDs` (`id = ANY($1::bigint[])`) and return candidates in the scan order, not the locator-query order. Locators are not added to the BM25 index.

`TestCandidateSQL` asserts a quote in the query appears only as an argument, that an empty filter omits `filter_kind`, and that two topics emit two `= ANY(filter_topics)` predicates.

`TestFilteredBM25FillsPage`: 30 article chunks and 30 book chunks. Books contain the term more times so an unfiltered top 20 is books. Filter `article`, limit 20, expect 20 article rows. `EXPLAIN` contains `TopKScanExecState`. If 0.27 prints a different node name but the 20-row result holds, assert that printed name and do not weaken the row count.

`TestFilteredVectorFillsPage`: book vectors equal the query vector; article vectors are a different unit vector. Unfiltered nearest rows are books. Filter `article`, limit 20, with `relaxed_order`, expect 20 article rows. Hand-written vectors, not `NewFake`.

**Sample passages** (integration, unique provider, `loadSample` logic copied from `internal/ingest/sample_integration_test.go` — that helper is unexported):

- Ingest `samples/articles/pg-21040-pigeons.json` and `samples/books/pg-6737.json` with `embed.NewFake` and the default instruction.
- Resolve the chunk whose text contains `Triburcio`. It belongs to external id `pg-21040-pigeons`. `Basilio` belongs to `pg-6737` only.
- Stub embedder whose `EmbedQuery` returns that chunk's stored vector. `Search("Triburcio")` first hit includes that chunk id, with both `BM25` and `Vector` rank sources set.
- `Search("x1")` does not call `EmbedQuery` (`x1` has two alphanumerics) and every hit has a nil `Vector` source.
- `kinds: [book]` drops the Triburcio chunk. `kinds: [article]` on `Basilio` drops it. `topics: [essay]` drops Triburcio (`fiction`). `sources: [pg-6737]` drops Triburcio. `language: fr` drops it. `language: en` keeps it. `published_after: 1920-01-01` keeps Triburcio and drops Basilio. The rewritten provider keeps Triburcio; provider `sample` drops it. `document_ids` of the other document drops it.
- Repeat `Search("Triburcio")` and expect the same chunk ids in the same order.

**Latency.** `TestSampleCorpusLatency` ingests all 13 files under `samples/` (the list in `samples/corpus_test.go`) with `NewFake`, runs `Search("Triburcio")` 20 times, sorts the durations ascending, and logs `p50_ms=<integer>` from index 10 (the higher of the two middle values). No threshold. Step 8 copies that integer into the retrieval page as sample-corpus, fake embedder, no rerank.

### Tests to add

- Fuse: BM25 rank 1 only → score `1/61` when k is 60; both lists rank 1 → `2/61`; equal scores sort lower chunk id first; vector-only chunk is kept; empty BM25 list returns the vector list.
- `AlnumCount("a-b")` is 2; `AlnumCount("ab1")` is 3; punctuation and spaces count as zero.
- Validate: empty query; 2001-byte query when max is 2000; kind `nope`; topic `Bad`; duplicate topic; 33 topics; inverted dates; document id 0; language `not-a-language`; source `""`.
- Diversify: 4 chunks of one document keep 3; 5 chunks of one source keep 4; ordinals 0 and 1 merge, 0 and 2 do not; merged locator uses min start and max end; output order ignores map iteration (build the input so a map would scramble it).
- Store builder and the two page-fill integration tests above.
- `TestUpdateDocumentMetaKeepsChunks`: after a kind change, `chunks.filter_kind` and `chunk_embeddings.filter_kind` equal the new kind. Insert an embedding in that test if it does not already.
- Sample search cases and `TestSampleCorpusLatency` above.
- Config: defaults from `tributary.example.yaml` include `search.keep` 12 and `search.rrf_k` 60; `TRIBUTARY_SEARCH__KEEP=15` overrides; `search.keep: 9` and `search.rerank_candidates: 40` fail.

### Commit subjects

1. `F02 T12 S1 Record the hybrid search plan.`
2. `F02 T12 S2 Add fusion diversity and filter checks.`
3. `F02 T12 S3 Add filter columns and candidate queries.`
4. `F02 T12 S4 Add the hybrid retriever.`
5. `F02 T12 S5 Add the search configuration keys.`
6. `F02 T12 S6 Document the retrieval pipeline and its latency.`

Stage named paths only. S2's commit is the green unit tests plus `fuse.go`, `diversity.go`, and `filters.go`. S3 includes the migration, `queries/store.sql`, sqlc output, store changes, and store tests. S4 includes `search.go` and `search_integration_test.go`. Do not commit a red tree. `make verify` is the pre-commit gate.

### Verify commands

- `make verify`
- `make test-integration`
- `make sqlc` (S3, before commit; generated files are part of the commit)
- `make docs` (S6)
- `go test -tags integration ./internal/search/ -count=1 -run TestSampleCorpusLatency -v` (read `p50_ms`)

### Risks / pitfalls

- An `OR <empty>` filter predicate looks correct and still returns a short BM25 page. Omit inactive predicates.
- Selecting locator columns from the BM25 scan can drop `TopKScanExecState` because those columns are not in the index. Load them by id afterwards.
- `hnsw.ef_search` defaults to 40 and caps a top-100 scan. Set it to the vector limit in the same transaction as `relaxed_order`.
- `UpdateDocumentMeta` keeps chunks. Forgetting the filter update makes a later kind edit search as the old kind.
- Fake vectors will not put `Triburcio` first unless `EmbedQuery` returns that chunk's vector. Use the stub described above.
- `distance + 0` is required on Postgres 17+. The image is Postgres 18.
- Do not use `CREATE INDEX CONCURRENTLY` inside this goose migration.

### Pause points

- none. The down migration restores the old index and drops only the new columns. It does not delete documents.

### Out of scope

- HTTP `/v1/search`, OpenAPI, MCP, `serve` wiring, reranking (T15), reading units and deep links (T13), display policy (T14).
- The ~400k-chunk scale test (T18, binding above).
- A new module, a paid embedding call, or an edit to gitignored `tributary.yaml`.

### Execute model recommendation

- medium/small. Paths, SQL fragments, config bounds, and the fake-vector assertion are fixed above.

## Test Plan

- Without T13: unit table tests for RRF (ties broken by chunk id, k = 60 arithmetic, one-sided candidates), short-query rule, filter validation (bad slugs, inverted date range, unknown kind), diversity caps and adjacent merging; fake embedder (F01 D12). Integration (`//go:build integration`, sample corpus pushed): sample questions return expected chunk ids; each filter narrows correctly; selective filter still returns a full page; BM25-only path for a 2-character query. Latency: a benchmark or integration timing over the sample questions, p50 recorded.
- Commands: `make verify`; `make test-integration` (local Compose DB with `make samples-push` done)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] Sample questions return their expected passages in deterministic order across repeated runs
- [x] Every filter narrows results correctly; a selective filter on vector search still fills the requested page
- [x] Diversity caps (3/document, 4/source) hold and adjacent chunks merge with a combined locator
- [x] p50 latency on the sample corpus is measured and recorded, with the ~400k-chunk plan noted
- [x] Docs site retrieval concept page and configuration reference describe the pipeline, filters and `search.*` keys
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

- `make verify` green before each commit (pre-commit hook runs it).
- `go test ./internal/search/` passes (fusion, diversity, validation).
- `go test ./internal/config/ -count=1` passes, including `search.nope`, `search.keep: 9`, and `search.rerank_candidates: 40`.
- `go test -tags integration ./internal/store/ -count=1 -run 'TestFiltered|TestSearchIndexes|TestUpdateDocumentMeta|TestBM25'` passes. Filtered BM25 explain contains `TopKScanExecState`.
- `go test -tags integration ./internal/search/ -count=1 -run TestSampleCorpusLatency -v` prints `p50_ms=34`.
- `make docs` exits 0. Retrieval page contains `search.bm25_limit`, `relaxed_order`, and `p50_ms=34`. `reference/search-api.md` still says T16.
- `make test-integration` passed on rerun. One earlier run failed `TestIngestRealSamples` because a parallel store test had activated embedding set `test-model/first` after that test had chosen `sample-ingest`. The search package tests passed in both runs.

### Close-out (2026-12-02)

- `make verify` green: golangci-lint 0 issues, `go test ./...` passed, `go build ./...` passed. Toolchain present: Makefile `verify`, `lefthook.yml`, `.golangci.yml`.
- Definition of done: acceptance criteria checked; fusion, diversity, validation, config, and integration tests cover the behavior; the diff stays inside this task; no secrets or debug output; subjects match the machine check; `search.*` keys and migration `00003` are in the slice; `Retriever.Search` is new and has no HTTP caller yet.
- Security: reviewed. `Validate` runs before any query. Candidate SQL keeps user text in bound arguments. Info logs omit the query. No new dependency and no auth change. The library has no network boundary; the HTTP search route is T16. The down migration restores the previous index and does not drop documents.
- Observability: Nothing to observe — hybrid search is a library call, not a server, daemon, or worker.
- Dialectic: nothing to capture — session was routine. Graph absent.
- Downstream: later stubs are not stale. README, `FUTURE.md`, and the docs pages match the pipeline this task shipped. Feature sweep: not last task.
- Push skipped by human override. The branch stays local.

## Files Modified

- `internal/search/fuse.go`, `diversity.go`, `filters.go`, `fuse_test.go`, `search.go`, `search_integration_test.go`
- `internal/store/candidates.go`, `candidates_test.go`, `candidates_integration_test.go`, `store.go`, `ingest_integration_test.go`, `internal/store/db/*`
- `queries/store.sql`, `migrations/00003_search_filters.sql`
- `internal/config/config.go`, `internal/config/config_test.go`, `tributary.example.yaml`
- `docs/src/content/docs/concepts/retrieval.md`, `docs/src/content/docs/reference/configuration.md`, `docs/src/content/docs/architecture.md`
- `planning/phases/T12-hybrid-search.md`, `planning/phases/INDEX.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F02 T12 S1 Record the hybrid search plan. | 4118810 |
| S2 | F02 T12 S2 Add fusion diversity and filter checks. | ff12725 |
| S3 | F02 T12 S3 Add filter columns and candidate queries. | 05e5fbe |
| S4 | F02 T12 S4 Add the hybrid retriever. | 7af271d |
| S5 | F02 T12 S5 Add the search configuration keys. | f12e4ca |
| S6 | F02 T12 S6 Document the retrieval pipeline and its latency. | ccedb74 |
| S7 | F02 T12 S7 Record close-out for hybrid search. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

There is no HTTP search route yet. The library runs against the local database:

```bash
make stack-up
export TRIBUTARY_DB__URL='postgres://tributary:tributary@127.0.0.1:5432/tributary?sslmode=disable'
go run ./cmd/tributary migrate --config tributary.example.yaml
go test -tags integration ./internal/search/ -count=1 -run 'TestSampleSearch|TestSampleCorpusLatency' -v
```

Success: both tests pass. `TestSampleCorpusLatency` logs `p50_ms=` (34 on the 13-document sample corpus with the fake embedder and no rerank). `TestSampleSearch` keeps the Triburcio chunk first when the stub returns that chunk's vector, drops it for a book-only kind filter, and does not embed the query `x1`.

Without a database, `go test ./internal/search/ -count=1` passes the fusion, diversity, and validation cases.

## Learnings

- Dialectic: nothing to capture — session was routine. Graph absent. Retrieval and ParadeDB spokes already state RRF order, iterative scan, and `ef_search`.

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*

Recorded by T11: only `tributary migrate` applies migrations. Chunk ids are not stable across databases. `embed.NewFake` is a hash, not a semantic neighbor. The BM25 index in `00001` has no filter columns; this plan replaces it in `00003` and copies filters onto `chunks` and `chunk_embeddings`. `hnsw.iterative_scan` is `relaxed_order` (pgvector 0.8.6 README, fetched 2026-12-02). The ~400k-chunk measurement belongs to T18.
