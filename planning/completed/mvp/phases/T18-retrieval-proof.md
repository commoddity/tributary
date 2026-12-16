# T18 — Retrieval proof

**Status**: Done
**Feature**: F02
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T17
**Next**: T19
**Layer**: L8
**Behavior change**: yes
**Irreversible**: no

## Description

Holistic proof of F02: walks every F02 Success bullet end to end on the local Compose stack with the sample corpus (HTTP API and an MCP client), fixes any gap found, and records the measured latency numbers in the docs. It closes F02 so F03's harness (T19 onward) builds on a retriever that is proven, measured and documented.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-02 | planned | Pending | Planned | F02 holistic proof; scale test gated on env | task-1-plan |
| 2026-12-02 | executing | Planned | InProgress | /task-2-execute | task-2-execute |
| 2026-12-02 | completed | InProgress | Done | /task-3-complete | task-3-complete |

## Requirements

- [x] `GET /v1/search?q=…` and `POST /v1/search` return expected sample passages with locators and deep links (F02 Success; D9)
- [x] Each filter narrows correctly; filtered vector search fills full pages (F02 Success; D3)
- [x] Reranker configured → reordered; timeout/disabled → fused order + `rerank_degraded` log + `warnings` entry (F02 Success; D5)
- [x] `expand` on an article, a book section and a transcript window returns correct offsets/timestamps (F02 Success; D6)
- [x] An MCP client lists and calls all four tools; `fetch` pages a long book section (F02 Success; D10)
- [x] Each `display.full_text` value changes `fetch`/content output; internal `Retriever` reads unchanged (F02 Success; D8)
- [x] p50 latency without and with reranking measured and recorded in docs; scale method (sample corpus vs synthetic ~400k chunks) as decided in T12 planning; targets ≤ 300 ms / ≤ 1.5 s (F02 Success, Quality bar)
- [x] Gaps found are fixed with a failing test first, each in its own commit

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Build a checklist mapping each F02 Success bullet → command/test → observed result; keep it in this file's Verification section.
- Reranker run with a real vendor key is an optional operator step (cost in cents); automated proof uses the fake/`httptest` reranker and a forced timeout.
- Read `.cursor/rules/retrieval.mdc`, `.cursor/rules/local-stack.mdc`, `.cursor/rules/docs.mdc`, `.cursor/rules/mcp-go-sdk.mdc`.
- Pitfalls: latency measured cold vs warm — record both and the chunk count; never touch other projects' containers or a shared embedding server beyond normal query use.
- Reference: `planning/intents/F02.md` Success, Quality bar.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-02
**Codebase snapshot:** `1767ffc` on `T18-retrieval-proof` (opened from `T17-mcp-server`). Working tree clean. Compose may or may not be up; integration tests expect `127.0.0.1:5432`.
**Feature:** F02
**Execute model:** medium/small
**Behavior change:** yes
**Irreversible:** no

Size note (autonomous, 2026-12-02): the title is one capability (holistic F02 proof). Acceptance criteria exceed five bullets. They stay in this task as slices S2–S6 plus the recorded walk in step 7. Do not split the INDEX row.

### Reality check

T12–T17 are done on this branch. The product surfaces exist:

- `internal/search`: hybrid search, rerank degrade (`TestSearchReranksSample`), expand (`TestExpandMatchesSelect` for article, book, synthetic podcast), sample p50 (`TestSampleCorpusLatency` logs `p50_ms=34` on 13 files).
- `internal/api`: HTTP search and content paging (`TestSearchSample`, `TestContentPages`); policy table tests at unit level (`TestContent`, `TestSearch` in `documents_test.go` / `search_test.go`); no integration test for `POST /v1/expand`, rerank warnings over HTTP, or internal-vs-HTTP display policy on the real corpus.
- `internal/mcp`: four tools, auth, paging (`TestTools`, `TestHTTP`, `mcp_integration_test.go`).
- `docs/src/content/docs/concepts/retrieval.md` still ends with "The HTTP search API is still absent." (stale since T16). Sample-corpus `p50_ms=34` is recorded; the ~400k-chunk measurement is explicitly deferred ("not part of this figure").
- No `TestScaleCorpusLatency` or filtered-vector page-size assertion at scale exists yet (T12 binding deferred both to T18).
- `TestSearchDoesNotImportPolicy` in `internal/search/untrimmed_test.go` guards harness-untrimmed retriever reads.

T17 reality note still applies: `Retriever.Fetch` and `Retriever.Expand` return untrimmed text; HTTP and MCP trim with `policy.Present`.

### Binding choices

- **Proof database for scale.** When `TRIBUTARY_SCALE_PROOF=1`, integration tests use database `tributary_t18scale` on this project's Compose `db` (`127.0.0.1:5432`). Create it with `CREATE DATABASE tributary_t18scale` before migrate; drop only that database in test cleanup. Never drop database `tributary` or `docker volume rm`. When the env is unset, scale tests call `t.Skip` so `make test-integration` stays fast on the default database.
- **Scale chunk target.** Default **50,000** chunks (`scaleChunkDefault`; override with `TRIBUTARY_SCALE_CHUNKS`). Reuse the richest existing `t18*` provider in `tributary_t18scale` and resume `scale-<n>` ids. Record measured `scale_chunks`, `p50_warm_ms`, and provider slug in Verification. **Do not** run the **400,000**-chunk proof during T18 close-out; that full intent bar is an operator step after F02 merges (see Manual test).
- **Scale load method.** Use `ingest.Pipeline` with `embed.NewFake` (same instruction as other search integration tests). Build neutral synthetic `article` JSON: one section, body `strings.Repeat` of a fixed public-domain sentence already in `samples/` (do not invent new prose). Ingest in batches until chunk count ≥ target. Log every 100 documents with `t.Logf`. Do not call `scripts/fakeembed`, a paid embedder, or another project's container. Do not add a `scripts/` helper.
- **Scale latency measurement.** After load, run `Retriever.Search` with a stub embedder that returns the stored vector of one chunk containing the token `Triburcio` (same pattern as `TestSampleCorpusLatency`). Twenty iterations: record **cold** `p50_cold_ms` from the first request and **warm** `p50_warm_ms` from sorted durations index 10. Log `scale_chunks=<n>`, `p50_cold_ms=`, `p50_warm_ms=`. **Automated assert:** `p50_warm_ms <= 300` without rerank. If the assert fails, before changing product config, raise `hnsw.max_scan_tuples` inside the same transaction as the vector query (test-only `SET LOCAL`, or a one-line fix in `internal/store/candidates.go` per T12 binding) and re-run once; if still above 300 ms, treat as a gap fix slice with a failing test first.
- **Scale rerank measurement.** Second measurement on the same scale DB with `rerank.Fake` installed (no Voyage, no paid API). Log `p50_rerank_warm_ms=`. Do **not** hard-assert ≤ 1500 ms on the fake reranker. Record in docs that the F02 ≤ 1.5 s target applies to **Voyage `rerank-3-lite`** at this chunk count. Optional operator step in **Manual test**: `rerank.provider: voyage` with `TRIBUTARY_RERANK__API_KEY` set, same query, record `p50` manually once.
- **Filtered vector page at scale.** On the scale DB, after load, pick one `document_id` from the scale provider. Search with `Query: "Triburcio"` (or another needle present in the synthetic body) and `DocumentIDs: []int64{id}`. Capture the search info log and assert `vector_candidates` equals `search.vector_limit` (100 with defaults). If the count is lower and raising `hnsw.max_scan_tuples` in the transaction fixes it, apply the store fix in a gap slice.
- **Sample questions (HTTP/MCP).** Primary needle: `Triburcio` → title `The Pigeons`, `deep_link` / `url` contains `#:~:text=`. Secondary: `Basilio` → `The Social Cancer` with `/read/` deep link. Book paging: `pg-6737.json`, section `Chapter I`, `max_chars` 500 until `next_offset` absent (already in API/MCP integration tests).
- **Display policy proof.** On the sample corpus (default DB, unique provider): compare `Retriever.Expand` text length to `POST /v1/expand` body `text` under `quotes_only` and `all` in one integration test. `Fetch` via HTTP/MCP under three modes is already covered in unit/MCP tests; add integration only if the new test file needs it for acceptance.
- **Rerank over HTTP.** Wire `search.New` with `rerank.Fake{Err: ...}` in an `httptest` handler; assert JSON `warnings` contains `rerank_degraded` and `meta.reranked` is false. Log line assertion stays in `internal/search` integration; HTTP asserts body only.

Invariants: no paid API in tests; stage named paths only; no `git add -A`; do not push; do not mark INDEX `✅`; do not start T19; do not append to `.cursor/rules/decisions.mdc`.

### Context for executor

Goal: prove every F02 Success bullet with recorded commands and automated tests, fix only gaps, and write measured latencies into `docs/src/content/docs/concepts/retrieval.md`. Most behavior already has integration coverage; this task adds the scale gate, closes doc staleness, fills HTTP expand / policy / rerank gaps if missing, and records the walk in **Verification**.

Key files:

- `planning/phases/T18-retrieval-proof.md` (this file, Verification walk)
- `internal/search/search_integration_test.go` — add `TestScaleCorpusLatency`, `TestFilteredVectorPageAtScale` (gated), keep `TestSampleCorpusLatency`
- `internal/search/docs_test.go` (new) — `TestRetrievalConceptPage`
- `docs/src/content/docs/concepts/retrieval.md` — remove stale HTTP sentence; add scale latency paragraph with measured integers, chunk count, hardware note (`uname -m`, CPU model one line in Verification)
- `internal/api/f02_proof_integration_test.go` (new, `//go:build integration`) — expand HTTP on article/book/transcript, display policy internal vs HTTP, rerank warning over HTTP
- Possibly `internal/store/candidates.go` only if scale filtered page or latency gap requires `hnsw.max_scan_tuples` in the vector transaction (failing test first).

Existing coverage to **cite** in Verification (do not re-implement if green):

| F02 Success bullet | Automated test / command |
| --- | --- |
| Search + locators + deep links | `go test -tags integration ./internal/search/ -run TestSearchHitsCarryLinks` |
| GET and POST search | `go test -tags integration ./internal/api/ -run TestSearchSample` |
| Filters narrow | `go test -tags integration ./internal/search/ -run TestSampleSearch` |
| Rerank reorder / degrade (library) | `go test -tags integration ./internal/search/ -run TestSearchReranksSample` |
| Expand article / book / transcript | `go test -tags integration ./internal/search/ -run TestExpandMatchesSelect` |
| MCP four tools + fetch paging | `go test -tags integration ./internal/mcp/` |
| Sample corpus p50 | `go test -tags integration ./internal/search/ -run TestSampleCorpusLatency -v` |
| OpenAPI lockstep | `go test ./internal/api/ -run TestRoutesMatchSpec` |

Spokes: `retrieval.mdc`, `local-stack.mdc`, `docs.mdc`, `mcp-go-sdk.mdc`, `paradedb.mdc`, `private-material.mdc`, `go.mdc`.

### Steps

1. Commit this plan as **S1**. Stage only `planning/phases/T18-retrieval-proof.md`. → verify: `git log -1 --format=%s` is `F02 T18 S1 Record the retrieval proof plan.` `git diff --cached --name-only` is exactly that file.

2. **S2 — retrieval docs test (red), then page fix.** Add `internal/search/docs_test.go` in package `search_test`:

   `TestRetrievalConceptPage` reads `../../docs/src/content/docs/concepts/retrieval.md` and requires substrings: `p50_ms=`, `/v1/search`, `POST /mcp`, `400,000` or `400000`, and forbids `HTTP search API is still absent`.

   → verify: `go test ./internal/search/ -count=1 -run TestRetrievalConceptPage` fails on the forbidden sentence.

3. **S3 — implement S2 doc fix.** Edit `retrieval.md`: delete the stale "HTTP search API is still absent" paragraph. Add one sentence that search is exposed at `GET|POST /v1/search` (link [search API](/tributary/reference/search-api/)) and MCP at `POST /mcp` (link [MCP tools](/tributary/reference/mcp/)). Add a **Latency** subsection: keep the existing sample-corpus `p50_ms=34` sentence; add a placeholder line `scale_chunks=TODO scale p50_warm_ms=TODO` to be replaced in S6 (the docs test can require `scale_chunks=` substring without the numeric value yet, or S2 test only checks routes until S6 tightens — prefer S2 test forbids stale text only; S6 extends test to require recorded scale numbers). → verify: `go test ./internal/search/ -count=1 -run TestRetrievalConceptPage` passes. `make docs` exits 0 with no `broken link` line.

4. **S4 — scale tests (red).** Add `TestScaleCorpusLatency` and `TestFilteredVectorPageAtScale` to `search_integration_test.go`. Both start with:

   ```go
   if os.Getenv("TRIBUTARY_SCALE_PROOF") != "1" {
       t.Skip("set TRIBUTARY_SCALE_PROOF=1 for ~400k chunk proof")
   }
   ```

   Open DB URL with database name `tributary_t18scale` (replace path in `TEST_DATABASE_URL` or use explicit constant). Migrate, bulk load per binding, then measure/assert as above. → verify: without env, `go test -tags integration ./internal/search/ -count=1 -run TestScale` passes with skip. With env and Compose `db` up, tests run (may take several minutes).

5. **S5 — implement scale load and any store fix.** Implement bulk load helper in the same test file (unexported). If filtered page or latency fails, add failing assertion first, then fix `candidates.go` transaction `set_config` for `hnsw.max_scan_tuples` only if needed. → verify: `TRIBUTARY_SCALE_PROOF=1 go test -tags integration ./internal/search/ -count=1 -run 'TestScaleCorpusLatency|TestFilteredVectorPageAtScale' -v` passes; logs contain `scale_chunks=` and `p50_warm_ms=` with `p50_warm_ms <= 300`.

6. **S6 — holistic API integration (red then green).** Add `internal/api/f02_proof_integration_test.go`:

   - Ingest `articles/pg-6842.json`, `books/pg-549.json`, and the synthetic podcast from `expand_integration_test.go` pattern (copy helper, do not import `search_test`).
   - `POST /v1/expand` with `chunk_id` for each kind: assert `locator` has `char_start`/`char_end` or `start_ms`/`end_ms` as appropriate.
   - `quotes_only` vs `all` on expand: retriever `Expand` text longer than HTTP `text` under `quotes_only`; equal under `all`.
   - Rerank degrade: handler with `rerank.Fake{Err: errors.New("rerank: status 429")}`; `GET /v1/search?q=Triburcio` → `warnings` contains `rerank_degraded`, `meta.reranked` false.

   → verify: `go test -tags integration ./internal/api/ -count=1 -run TestF02` fails before file exists; passes after.

7. **S7 — record latencies in docs.** Replace TODO lines in `retrieval.md` with measured `scale_chunks`, `p50_cold_ms`, `p50_warm_ms`, `p50_rerank_warm_ms`, and note that the ≤ 1.5 s rerank target is for Voyage at operator discretion. Extend `TestRetrievalConceptPage` to require those substrings (no `TODO`). → verify: `go test ./internal/search/ -count=1 -run TestRetrievalConceptPage` passes. `make docs` green.

8. **Walk (no commit unless docs gap).** Run the checklist:

   a. `make verify` and `make test-integration` (scale skipped unless env). → verify: both exit 0.

   b. `make stack-up`; `docker compose -f deploy/compose/compose.yaml stop tributary` if port 8080 needed; `go run ./scripts/fakeembed` only if exercising manual curl against source `serve` (optional; automated tests suffice for close-out).

   c. `TRIBUTARY_SCALE_PROOF=1 go test -tags integration ./internal/search/ -run TestScale -v` once; paste log lines into **Verification**.

   d. `scripts/check-private-terms.sh --all`. → verify: exit 0.

   e. Fill **Verification** with one row per F02 Success bullet: test name or curl command, pass/fail, and scale numbers. Run `go test -tags integration ./internal/...` packages listed in the table above. → verify: every Requirement checkbox in this file can be checked at close-out.

9. After each product slice, `make verify` before commit. Stage named paths only. Gap fixes not named in S4–S7 get a new `Sn` with failing test first. Do not push. Do not mark INDEX `✅`.

### Tests to add

- `internal/search/docs_test.go` — `TestRetrievalConceptPage`
- `internal/search/search_integration_test.go` — `TestScaleCorpusLatency`, `TestFilteredVectorPageAtScale` (env-gated)
- `internal/api/f02_proof_integration_test.go` — `TestF02ExpandKinds`, `TestF02DisplayPolicyInternalVsHTTP`, `TestF02SearchRerankDegradedHTTP` (names may be combined in one test function per file style)

### Commit subjects

1. `F02 T18 S1 Record the retrieval proof plan.`
2. `F02 T18 S2 Add the retrieval concept documentation test.`
3. `F02 T18 S3 Fix the stale lines on the retrieval concept page.`
4. `F02 T18 S4 Add the scale corpus latency integration tests.`
5. `F02 T18 S5 Implement the scale corpus bulk load and latency proof.`
6. `F02 T18 S6 Add the holistic F02 HTTP integration tests.`
7. `F02 T18 S7 Record the scale latency measurements in the docs.`

Execute may rewrite a sentence when a slice changes. It must not reuse an `S` id. Close-out is `/task-3-complete` (next `S` after S7). A store fix for `max_scan_tuples` lands in S5 with the scale test that required it.

### Verify commands

- `make verify`
- `make test-integration`
- `go test -tags integration ./internal/search/ ./internal/api/ ./internal/mcp/ -count=1`
- `TRIBUTARY_SCALE_PROOF=1 go test -tags integration ./internal/search/ -count=1 -run 'TestScale|TestFilteredVector' -v`
- `make docs`
- `scripts/check-private-terms.sh --all`

### Risks / pitfalls

- Scale load is slow and enlarges the Compose volume. Gate on `TRIBUTARY_SCALE_PROOF` so CI and routine integration stay fast. Never run scale against database `tributary` used by other integration tests without the separate `tributary_t18scale` binding.
- Hash fake embeddings are not semantic; scale search uses the same stub-vector pattern as `TestSampleCorpusLatency`, not natural-language meaning.
- Constant `0.01` fakeembed is obsolete after T11; use `embed.NewFake` only.
- Lefthook runs full `make verify`; scale tests skip without env — ensure skips are instant, not failures.
- Do not log query text in new assertions; use log field `vector_candidates` only.
- Neutral synthetic scale text must not introduce private terms; reuse sentences from existing `samples/` JSON.

### Pause points

- none

### Out of scope

- T19 model layer, chat, or harness code
- Eval runner (T53), web UI, reader view
- Paid Voyage rerank in automated tests; operator may run once manually
- Dropping database `tributary`, `compose down -v`, or touching other projects' Compose stacks
- New scripts under `scripts/` except using existing `fakeembed` for optional manual curl
- INDEX `✅` and push (human override already skips push)

### Execute model recommendation

- medium/small — paths, env gate, sample needles, and existing test matrix are named. Scale load is long but mechanical.

## Test Plan

- Without T19: `docker compose -f deploy/compose/compose.yaml up -d`, `make samples-push`, then `curl` against `/v1/search`, `/v1/expand`, `/v1/documents/{id}/content`, `/v1/facets` with the dev token; an MCP client (SDK client script or an MCP-capable editor) against `POST /mcp`; restart with each `display.full_text` value; reranker timeout forced via config. Integration suite covers each Success bullet that can be automated.
- Commands: `make verify`; `make test-integration`; `make samples-push`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] Every F02 Success bullet has a recorded command and observed result
- [x] Latency p50 numbers (with/without rerank, chunk count, hardware) are recorded in the docs
- [x] Any gap found has a regression test that failed before its fix
- [x] Docs site search API, MCP tools and configuration pages match observed behavior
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

Hardware: x86_64 (Compose db on localhost). Scale proof reused `t18884fba`, `scale_chunks=64447`, `p50_cold_ms=4`, `p50_warm_ms=5`, `p50_rerank_warm_ms=4` (default 50k target; no 400k load).

| F02 Success bullet | Command / test | Result |
| --- | --- | --- |
| Search + locators + deep links | `go test -tags integration ./internal/search/ -run TestSearchHitsCarryLinks` | pass |
| GET and POST search | `go test -tags integration ./internal/api/ -run TestSearchSample` | pass |
| Filters narrow | `go test -tags integration ./internal/search/ -run TestSampleSearch` | pass |
| Rerank reorder / degrade (library) | `go test -tags integration ./internal/search/ -run TestSearchReranksSample` | pass |
| Rerank degrade HTTP | `go test -tags integration ./internal/api/ -run TestF02Proof/rerank` | pass |
| Expand article / book / transcript | `go test -tags integration ./internal/search/ -run TestExpandMatchesSelect`; `TestF02Proof/expand_kinds` | pass |
| Display policy HTTP vs retriever | `TestF02Proof/display_policy` | pass |
| MCP four tools + fetch paging | `go test -tags integration ./internal/mcp/` | pass |
| Sample corpus p50 | `TestSampleCorpusLatency` → `p50_ms=34` | pass (docs) |
| Scale corpus p50 warm ≤ 300 ms | `TRIBUTARY_SCALE_PROOF=1` … `TestScaleCorpusLatency` | pass |
| Filtered vector page at scale | `TestFilteredVectorPageAtScale` (`vector_candidates=100`) | pass |
| Docs lockstep | `TestRetrievalConceptPage`; `make docs` | pass |
| `make verify`; `make test-integration` | recorded this slice | pass |
| `scripts/check-private-terms.sh --all` | recorded this slice | pass |

## Files Modified

- `internal/search/scale_integration_test.go`
- `internal/search/docs_test.go`
- `internal/store/candidates.go`
- `internal/api/f02_proof_integration_test.go`
- `docs/src/content/docs/concepts/retrieval.md`
- `planning/phases/T18-retrieval-proof.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F02 T18 S1 Record the retrieval proof plan. | aea0bc1 |
| S2 | F02 T18 S2 Add the retrieval concept documentation test. | 5ee3510 |
| S3 | F02 T18 S3 Fix the stale lines on the retrieval concept page. | 69fd978 |
| S4 | F02 T18 S4 Add the scale corpus latency integration tests. | 9a836c5 |
| S5 | F02 T18 S5 Implement the scale corpus bulk load and latency proof. | 9cdc9d0 |
| S6 | F02 T18 S6 Add the holistic F02 HTTP integration tests. | b51a9e2 |
| S7 | F02 T18 S7 Record the scale latency measurements in the docs. | 1316e1c |
| S8 | F02 T18 S8 Record close-out for the retrieval proof. | — |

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

After F02 merges — optional full scale (hours) and Voyage rerank at scale (cost):

```bash
export TRIBUTARY_SCALE_PROOF=1
export TRIBUTARY_SCALE_CHUNKS=400000
go test -tags integration ./internal/search/ -timeout 4h -run 'TestScaleCorpusLatency|TestFilteredVectorPageAtScale' -v
```

Record `scale_chunks`, `p50_warm_ms`, and hardware in `retrieval.md` if numbers change.

Optional Voyage rerank (uses real API key from env only):

```bash
export TRIBUTARY_RERANK__API_KEY='...'
# serve with rerank.provider voyage, same scale DB loaded
```

Record `p50` from access logs or `meta.took_ms` over 20 searches; compare to ≤ 1.5 s.

## Learnings

- Scale proof stays env-gated (`TRIBUTARY_SCALE_PROOF`); default 50k-chunk load satisfies automated bar; full 400k is operator-only (Manual test).
- Dialectic: nothing to capture — session was routine (graph absent; no rule edits).

## Reality notes

Recorded by `/task-1-plan` on 2026-12-02. Branch `T18-retrieval-proof` at `1767ffc` (T17 close-out). F02 HTTP, MCP, search core, rerank, expand, and policy packages are implemented; integration tests cover most Success bullets except ~400k latency, filtered vector page at scale, HTTP expand holistics, and retrieval concept doc staleness. T12 binding: synthetic ~400k-chunk proof and optional `hnsw.max_scan_tuples` fix belong here. Sample corpus latency `p50_ms=34` is already in `retrieval.md`.