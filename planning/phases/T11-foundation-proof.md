# T11 — Foundation proof

**Status**: Done
**Feature**: F01
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T10
**Next**: T12
**Layer**: L8
**Behavior change**: yes
**Irreversible**: no

## Description

Holistic proof of F01: walk every Success bullet of `planning/intents/F01.md` end to end on the local stack, fix only the gaps found, and record the evidence. Behavior change is `no` unless a gap fix changes code; then it flips to `yes` and each fix starts with a failing test. It is last in F01 because it exercises every layer together, and F02 retrieval (T12) builds on the proven index.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-02 | planned | Pending | Planned | holistic F01 walk; fakeembed hash vectors and push counts as known gaps | agent |
| 2026-12-02 | execute | Planned | InProgress | S1 plan commit | agent |
| 2026-12-02 | complete | InProgress | Done | S5 close-out | agent |

## Requirements

- [x] `docker compose -f deploy/compose/compose.yaml up` starts ParadeDB and Tributary; `tributary migrate` applies the embedded migrations. `serve` does not migrate (T07 reality note, F01 Success 1).
- [x] `make samples-push` ingests the sample corpus: every document has sections or segments, chunks, an embedding per chunk in the active set, and a BM25 index entry; counts are reported per document (F01 Success 2). Check with SQL counts.
- [x] Pushing the same files again reports every document `unchanged` with zero embedding calls (F01 Success 3). How embed calls are observed (run report, log counter) is chosen during /task-1-plan.
- [x] Editing one chunk's text re-embeds only the affected chunks; deleting a document removes its sections, chunks and embeddings (F01 Success 4).
- [x] A SQL-level BM25 smoke query and a vector smoke query each return the expected sample passage; both queries are recorded in this file (F01 Success 5, D13, D14).
- [x] `make verify`, `make test-integration` and `make docs` are green (F01 Success 6).
- [ ] CI green and Pages deploy from `main` (F01 Success 6). These need the GitHub remote, which the operator creates only after the full private-term scan (F01 D1). If it does not exist yet, record local evidence (workflow lint or review, `make docs`) and mark the remote check pending for the operator.
- [x] Embeddings for the proof come from `scripts/fakeembed` at `http://127.0.0.1:8099/v1` (model and endpoint label `fake-sample`). Do not use `compose.override.yaml`, a paid host, or the shared embedding server (F01 D16, D22).
- [x] Fix only gaps found; each fix is its own commit with a failing test first. Results are recorded per Success bullet.

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

Superseded by the execution plan below. Do not split this INDEX row.

- Size check (autonomous, 2026-12-02): the title is one capability (holistic F01 proof). Acceptance criteria are more than five bullets. Those stay in this task as slices S2–S3 plus the recorded walk. Do not ask the human to split.
- Script the walk as numbered commands in this file. Do not add a helper under `scripts/` except the fakeembed changes in S2. Delete `scripts/_t11probe/` if it reappears; it is not part of this task.
- Fresh schema is database `tributary_t11` on this project's Compose `db`. Do not `docker volume rm` and do not drop database `tributary` (binding choice below).
- Pitfalls: HNSW is approximate, so the vector smoke uses a stored embedding as the query vector; BM25 smoke uses `Triburcio`; edit one paragraph in a temp copy of `pg-21040-vengeance-of-felix.json`.
- Run `scripts/check-private-terms.sh --all` before declaring F01 done.
- Spokes: `ingest.mdc`, `database.mdc`, `paradedb.mdc`, `embeddings.mdc`, `local-stack.mdc`, `docs.mdc`, `private-material.mdc`, `go.mdc`.
- Reference: F01 Success, Quality bar, D1, D13, D14, D16, D22; T07 reality notes; T10 Verification.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-02
**Codebase snapshot:** branch `T11-foundation-proof` at `1d69345` (T10 S6), opened from `T10-sample-corpus`. `main` and `origin/main` are `71de5eb`. Compose `db` is up; Compose `tributary` is stopped. Named volume `tributary_tributary-db` exists. Working tree has uncommitted edits in `.cursor/rules/accounts.mdc`, `.cursor/rules/decisions.mdc`, `.cursor/rules/general.mdc`, `.cursor/skills/audit-rules/SKILL.md`, `.cursor/skills/build-entire-feature/SKILL.md`, and `.cursor/skills/task-1-plan/SKILL.md`. Untracked `tributary.yaml` is local config. `scripts/_t11probe/` was deleted during plan and must not return.
**Feature:** F01
**Execute model:** medium/small
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Walk every F01 Success bullet on this project's Compose database and `scripts/fakeembed`. Fix only the two gaps this plan already names (S2, S3). If the walk finds another product gap, that is a new slice with a failing test first. Do not start T12. Do not implement search, chat, or a `segments` sample. Do not add a non-English sample.

Do not commit on `main`. Do not rewrite history. Do not `git add -A`. Do not stage `.cursor/rules/accounts.mdc`, `.cursor/rules/decisions.mdc`, `.cursor/rules/general.mdc`, `.cursor/skills/audit-rules/SKILL.md`, `.cursor/skills/build-entire-feature/SKILL.md`, `.cursor/skills/task-1-plan/SKILL.md`, or `tributary.yaml`. Close-out does not stage those rule/skill files either unless a later human says so.

Do not open `.cursor/rules/decisions.mdc` to append. Binding choices for this task are the block below. Later tasks copy only the lines they must obey.

`serve` never migrates (T07 reality note). Until `migrate` has run on a database, `/readyz` is 503 with `db` `migrations_pending`. After it runs, `/readyz` is 200 with `db` `ok`. Embeddings for this proof come from `scripts/fakeembed` on `127.0.0.1:8099`. Do not start, stop, or reconfigure Ollama or any other project's container. Do not call a paid API. Do not point `embed.base_url` at a host this task did not start.

T10 Verification: 13 sample JSON files, 1513 chunks. `make samples-push` is `go run ./cmd/tributary push samples/`. `push` reads `*.json` only. The Compose `tributary` service has no dev token and no embed URL, so ingest against that container is 503. Stop it and serve from source.

Chunk counts (cl100k, `MaxTokens` 400), for SQL checks:

| File | Sections | Chunks |
| --- | ---: | ---: |
| `samples/books/pg-7166.json` | 12 | 247 |
| `samples/books/pg-6737.json` | 63 | 645 |
| `samples/books/pg-549.json` | 42 | 158 |
| `samples/articles/pg-6885.json` | 5 | 68 |
| `samples/articles/pg-35899.json` | 1 | 59 |
| `samples/articles/pg-40766.json` | 4 | 104 |
| `samples/articles/pg-6842.json` | 9 | 160 |
| `samples/articles/pg-21040-attendants-confession.json` | 1 | 17 |
| `samples/articles/pg-21040-fortune-teller.json` | 1 | 16 |
| `samples/articles/pg-21040-life.json` | 1 | 12 |
| `samples/articles/pg-21040-vengeance-of-felix.json` | 1 | 8 |
| `samples/articles/pg-21040-pigeons.json` | 1 | 11 |
| `samples/articles/pg-21040-aunt-zezes-tears.json` | 1 | 8 |
| **Total** | **142** | **1513** |

No document uses `segments`. After a full create push: 13 documents, 142 sections, 0 segments, 1513 chunks, 1513 embeddings in the active set, 0 rows with `embedding_state` `pending_embedding`.

#### Binding choices

- **Proof database.** Use a new empty database `tributary_t11` on this project's Compose `db` (`127.0.0.1:5432`). `DROP DATABASE IF EXISTS tributary_t11` then `CREATE DATABASE tributary_t11` is allowed. Do not drop database `tributary`. Do not `docker volume rm tributary_tributary-db` or `compose down -v`. "Fresh volume" in the acceptance criteria is this empty schema. The operator path in `docs/src/content/docs/getting-started.md` still uses database `tributary`; the walk matches that page except `TRIBUTARY_DB__URL` names `tributary_t11` so `fake-sample` cannot collide with an operator embedding set (T10 learning).
- **Embedding host.** `scripts/fakeembed` at `http://127.0.0.1:8099/v1`, model `fake-sample`, endpoint_label `fake-sample`. Not Ollama, not a paid host, not `compose.override.yaml`.
- **Observing embed calls (F01 Success 3).** `GET http://127.0.0.1:8099/stats` returns `{"requests":<POST count>,"inputs":<sum of input strings>}`. Snapshot after the first push. A second `make samples-push` must leave both numbers unchanged. Do not use ingest-run rows or slog lines as the call counter: `counts.embedded` is stored vectors, not HTTP calls.
- **Fakeembed vectors.** Each input string maps to a unique L2-normalized 1024-float hash vector. Copy the algorithm in `internal/embed/fake.go` `hashVector` (SHA-256 of `text + "\n" + strconv.Itoa(i)` per dimension, then L2-normalize). Do not export `hashVector`. Constant `0.01` vectors make every cosine distance zero, so the vector smoke cannot name a passage.
- **BM25 smoke.** Term `Triburcio`. It occurs once in the corpus, in `samples/articles/pg-21040-pigeons.json` (`external_id` `pg-21040-pigeons`). Expected passage: the chunk whose `search_text` contains `Triburcio` (opening of *The Pigeons*: Triburcio watching the pigeon-house). Query text is recorded in the Verification section of this file.
- **Vector smoke.** Not a natural-language query (hash vectors are not semantic). Load the stored `halfvec` of that same `Triburcio` chunk and run `SearchChunksByCosine` / the SQL in `queries/store.sql` (`SearchChunksByCosine`) with `LIMIT 5` inside a transaction that `SET LOCAL` / `set_config('hnsw.ef_search', …)` as `store.SearchCosine` does. Nearest `chunk_id` must be that chunk. Record the SQL in Verification.
- **Edit-one-chunk.** Temp copy of `samples/articles/pg-21040-vengeance-of-felix.json` only. Do not edit the tracked sample. Replace the exact sentence `His companions had nicknamed him Hardhead because of his obstinate character.` with `His companions had nicknamed him Hardhead because of his stubborn character.` One paragraph, one section, eight chunks in the original. Expected: status `updated`, fakeembed `inputs` increases by 1 (the changed chunk). If the delta is not 1, stop and treat it as a gap; do not push the rest of the novel.
- **Delete.** `DELETE /v1/documents` with `{"documents":[{"provider":"sample","external_id":"pg-21040-vengeance-of-felix"}]}`. Do not use reconcile. After delete: that document is gone; sections, chunks, and embeddings for it are gone; the other 12 documents remain.
- **CI and Pages.** `origin` is `git@github.com:commoddity/tributary.git`. `origin/main` is still `71de5eb` (initial commit). F01 Success 6 on `main` stays pending the F01 pull request. Record local evidence: `.github/workflows/ci.yml` and `docs.yml` exist; `make docs` is green. Do not create a GitHub repo, change Pages settings, or merge to `main`.
- **Push stdout counts.** `tributary push` currently unmarshals only `status` and `reasons`, so `make samples-push` drops `counts`. That fails F01 Success 2. S3 prints the server's per-document JSON (including `provider`, `external_id`, `status`, `counts`, `embedding_state`).

Invariants from rules: one document write is one transaction; delete cascades; never log document text or tokens; examples stay on the sample corpus; `make verify` after each slice; integration tests stay `//go:build integration` against this project's Compose DB; no new Go module.

### Steps

1. Commit this plan as S1. Stage only `planning/phases/T11-foundation-proof.md`. Do not stage INDEX, the `.cursor/` files listed above, `tributary.yaml`, or anything under `scripts/`. → verify: `git log -1 --format=%s` matches the S1 subject. `git diff --cached --name-only` is exactly that one path.

2. **S2 failing tests, then fakeembed.** In `scripts/fakeembed/embed_test.go`, before changing production code, add:

   - `TestEmbeddingsDistinctInputs`: POST `{"model":"fake-sample","input":["one","two"],"encoding_format":"float"}` to `handleEmbeddings`. The two vectors have length 1024, pass the existing `vectorOK`, and are not equal elementwise. POST the same body again: the first vector equals the first vector from the previous response.
   - `TestStats`: `GET /stats` on `handleStats` (does not exist yet) returns 200 `{"requests":0,"inputs":0}`. One POST with two inputs, then `GET /stats` returns `{"requests":1,"inputs":2}`. A second POST with one input returns `{"requests":2,"inputs":3}`. GET does not increment. Response is `Content-Type: application/json`.

   → verify: `go test ./scripts/fakeembed/ -count=1` fails because the two inputs currently share the constant `0.01` vector and `handleStats` is missing.

3. Implement S2 in `scripts/fakeembed/main.go`. Replace `constantVector` with the `hashVector` algorithm from `internal/embed/fake.go` (duplicate the SHA-256 loop and L2-normalize; do not import `internal/embed`). Keep listen address `127.0.0.1:8099`, `GET /healthz` 200, no logging of input text (`log.SetOutput(io.Discard)` stays). Register `GET /stats` that reads a mutex-protected `requests` and `inputs` counter. `POST /v1/embeddings` increments `requests` by 1 and `inputs` by `len(req.Input)` after a successful decode with non-empty input. Keep `io.LimitReader` at least `1<<20`. Do not add a flag to `serve`. → verify: `go test ./scripts/fakeembed/ -count=1` passes. `gofmt` is clean.

4. **S3 failing test, then push counts.** In `cmd/tributary/push_test.go` `TestPush`, after unmarshalling the stdout line, assert `line["status"] == "created"`, `line["provider"] == "example-press"`, `line["external_id"] == "book-1"`, and `line["counts"]` is a map with `sections` 2, `chunks` 2, `embedded` 2. → verify: `go test ./cmd/tributary/ -count=1 -run TestPush` fails because stdout currently lacks `counts` and identity fields.

5. Implement S3 in `cmd/tributary/push.go` `pushBatch`. On HTTP 200, unmarshal `documents` as `[]json.RawMessage` and print each raw object as one stdout line. Still decode each object for `status` and `reasons[].code` so exit 1 on `rejected` or `embed_failed`. Do not pretty-print. Do not log the token. In `docs/src/content/docs/reference/cli.md` under **push**, state that each stdout object includes `provider`, `external_id`, `status`, `counts` (`sections`, `segments`, `chunks`, `embedded`), and `embedding_state`. Keep body links as `/tributary/<slug>/` with a trailing slash. → verify: `go test ./cmd/tributary/ -count=1 -run 'TestPush|TestPushErrors'` passes. `make docs` exits 0 with no `broken link` line.

6. **Walk, not a commit.** After S2 and S3, run the proof against `tributary_t11`. Record every result under **Verification** in this file (do not invent numbers). Commands, in order:

   a. `make stack-up`. → verify: `docker compose -f deploy/compose/compose.yaml ps` shows `db` healthy. `curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:8080/healthz` is `200` (Compose `tributary` is up). Never touch another Compose project.

   b. `docker compose -f deploy/compose/compose.yaml stop tributary`. Leave `db` running. → verify: port 8080 is free enough to bind `127.0.0.1:8080` for source `serve`.

   c. Create the scratch database (only `tributary_t11`):

   ```bash
   docker compose -f deploy/compose/compose.yaml exec -T db \
     psql -U tributary -d postgres -v ON_ERROR_STOP=1 \
     -c "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = 'tributary_t11' AND pid <> pg_backend_pid();" \
     -c "DROP DATABASE IF EXISTS tributary_t11;" \
     -c "CREATE DATABASE tributary_t11;"
   ```

   → verify: `\l` lists `tributary_t11`. Database `tributary` still exists.

   d. Untracked `tributary.yaml`: copy from `tributary.example.yaml` if needed. Set only `embed.base_url: http://127.0.0.1:8099/v1`, `embed.model: fake-sample`, `embed.endpoint_label: fake-sample`. Do not add `db` or `auth` keys. Do not commit this file. Export:

   ```bash
   export TRIBUTARY_DB__URL='postgres://tributary:tributary@127.0.0.1:5432/tributary_t11?sslmode=disable'
   export TRIBUTARY_AUTH__DEV_TOKEN=dev-sample
   ```

   e. `go run ./cmd/tributary migrate --config tributary.yaml`. → verify: exit 0. `curl` is not used yet.

   f. `go run ./scripts/fakeembed` in its own process (the S2 binary). → verify: `curl -s http://127.0.0.1:8099/healthz` is 200. `curl -s http://127.0.0.1:8099/stats` is `{"requests":0,"inputs":0}`. If 8099 was already bound by an old fakeembed, stop only that listener and start this one. Do not start Ollama.

   g. `go run ./cmd/tributary serve --config tributary.yaml` in its own process. → verify: `curl -s http://127.0.0.1:8080/readyz` is HTTP 200 and the JSON has `db` `ok`. `GET /healthz` is 200.

   h. **Success 2.** `make samples-push`. → verify: exit 0, 13 stdout lines, every `status` is `created`, every line has non-zero `counts.chunks` and `counts.embedded`, every `embedding_state` is `embedded`. Then SQL on `tributary_t11` (via `docker compose -f deploy/compose/compose.yaml exec -T db psql -U tributary -d tributary_t11 -v ON_ERROR_STOP=1`):

   ```sql
   SELECT count(*) FROM documents;                     -- 13
   SELECT count(*) FROM sections;                      -- 142
   SELECT count(*) FROM segments;                      -- 0
   SELECT count(*) FROM chunks;                        -- 1513
   SELECT count(*) FROM chunk_embeddings;              -- 1513
   SELECT count(*) FROM documents WHERE embedding_state <> 'embedded'; -- 0
   SELECT count(*) FROM chunks c
     LEFT JOIN chunk_embeddings e ON e.chunk_id = c.id
     WHERE e.chunk_id IS NULL;                         -- 0
   SELECT p.slug, d.external_id, d.content_kind,
          (SELECT count(*) FROM sections s WHERE s.document_id = d.id) AS sections,
          (SELECT count(*) FROM chunks c WHERE c.document_id = d.id) AS chunks,
          (SELECT count(*) FROM chunk_embeddings e JOIN chunks c ON c.id = e.chunk_id WHERE c.document_id = d.id) AS embeddings
   FROM documents d JOIN providers p ON p.id = d.provider_id
   ORDER BY d.external_id;
   ```

   Per-document chunk counts must match the table in Context. `content_kind` is `sections` on every row. `GET /stats` after this push is the baseline (`requests` > 0, `inputs` = 1513). Copy the baseline numbers into Verification.

   i. **Success 3.** `make samples-push` again. → verify: exit 0, 13 lines, every `status` is `unchanged`. `GET /stats` `requests` and `inputs` equal the baseline exactly.

   j. **Success 5 BM25.** Record this query and its result in Verification:

   ```sql
   SELECT c.id, c.document_id, d.external_id, pdb.score(c.id)::float8 AS score,
          left(c.text, 160) AS excerpt
   FROM chunks c
   JOIN documents d ON d.id = c.document_id
   WHERE c.search_text ||| 'Triburcio'
   ORDER BY pdb.score(c.id) DESC, c.id
   LIMIT 5;
   ```

   → verify: exactly one row, `external_id` `pg-21040-pigeons`, excerpt contains `Triburcio`.

   k. **Success 5 vector.** Record this query and its result in Verification. It must run in one session:

   ```sql
   BEGIN;
   SELECT set_config('hnsw.ef_search', '40', true);
   WITH q AS (
     SELECT e.embedding, e.chunk_id AS want_id, e.embedding_set_id
     FROM chunks c
     JOIN chunk_embeddings e ON e.chunk_id = c.id
     JOIN embedding_sets s ON s.id = e.embedding_set_id AND s.active
     WHERE c.search_text ILIKE '%Triburcio%'
   ),
   r AS MATERIALIZED (
     SELECT ce.chunk_id, (ce.embedding <=> q.embedding)::float8 AS distance
     FROM chunk_embeddings ce
     JOIN q ON ce.embedding_set_id = q.embedding_set_id
     ORDER BY ce.embedding <=> q.embedding
     LIMIT 5
   )
   SELECT r.chunk_id, r.distance, q.want_id
   FROM r, q
   ORDER BY r.distance + 0, r.chunk_id;
   COMMIT;
   ```

   → verify: first row `chunk_id = want_id`. If `distance` is not 0, it is still the unique nearest (second row's distance is larger). HNSW is approximate; do not rebuild the index for 1513 rows.

   l. **Success 4 edit.** Copy `samples/articles/pg-21040-vengeance-of-felix.json` to a temp path. In that copy only, replace the exact sentence named in Binding choices. Snapshot `/stats`. `go run ./cmd/tributary push --config tributary.yaml <temp-file>`. → verify: exit 0, one stdout line, `status` `updated`, `counts.chunks` 8. `/stats` `inputs` increased by 1. SQL: that document still has 8 chunks and 8 embeddings. Do not commit the temp file. Do not modify `samples/`.

   m. **Success 4 delete.**

   ```bash
   curl -sS -X DELETE http://127.0.0.1:8080/v1/documents \
     -H "Authorization: Bearer ${TRIBUTARY_AUTH__DEV_TOKEN}" \
     -H "Content-Type: application/json" \
     -d '{"documents":[{"provider":"sample","external_id":"pg-21040-vengeance-of-felix"}]}'
   ```

   → verify: the JSON item `status` is `deleted`. SQL:

   ```sql
   SELECT count(*) FROM documents d
     JOIN providers p ON p.id = d.provider_id
     WHERE p.slug = 'sample' AND d.external_id = 'pg-21040-vengeance-of-felix'; -- 0
   SELECT count(*) FROM documents; -- 12
   SELECT count(*) FROM chunks; -- 1505
   SELECT count(*) FROM chunk_embeddings; -- 1505
   SELECT count(*) FROM sections s WHERE NOT EXISTS (SELECT 1 FROM documents d WHERE d.id = s.document_id); -- 0
   SELECT count(*) FROM chunks c WHERE NOT EXISTS (SELECT 1 FROM documents d WHERE d.id = c.document_id); -- 0
   SELECT count(*) FROM chunk_embeddings e WHERE NOT EXISTS (SELECT 1 FROM chunks c WHERE c.id = e.chunk_id); -- 0
   ```

   n. **Success 6 local.** `make verify`, `make test-integration`, `make docs`, `scripts/check-private-terms.sh --all`. Integration tests use database `tributary` (default) or `TEST_DATABASE_URL`; do not point them at `tributary_t11`. → verify: all four exit 0. `make docs` prints no `broken link` line.

   o. Compare `docs/src/content/docs/getting-started.md` and the README quick start to the walk. If a command, flag, or status in those pages is false, fix it in a new slice with the docs change in that slice. Do not rewrite the pages to use `tributary_t11`. Record CI/Pages as pending `origin/main` as in Binding choices. → verify: those two pages still describe stack-up, migrate, `scripts/fakeembed`, and `make samples-push`, and no command they print is false of the code just walked.

   p. Paste the smoke SQL, the smoke result excerpts, the `/stats` baselines, and the per-Success outcome into **Verification**. Stop Compose `tributary` if you started it; you may leave `db` up. Stop the source `serve` and `fakeembed` processes this walk started. Do not `stack-down -v`. → verify: this file's Verification section names both smoke queries, their result excerpts, the `/stats` baseline, and a pass or pending line for each F01 Success bullet.

7. `make verify` after each of S2 and S3, before that slice's commit. Stage named paths only. If the walk finds a new product gap, do not fold it into S2 or S3: add S4 with a failing test first, then the fix. → verify: `make verify` is green after the last code slice. Do not mark INDEX `✅`. Do not push. Do not start T12.

### Tests to add

- `scripts/fakeembed/embed_test.go` — distinct inputs yield distinct 1024-float vectors; same input is stable; `GET /stats` counts `requests` and `inputs`; existing two-input and healthz tests still pass.
- `cmd/tributary/push_test.go` — stdout JSON includes `provider`, `external_id`, `status`, and `counts.{sections,chunks,embedded}` from the httptest response.

No new `//go:build integration` test for the walk. The walk is the L8 proof. A later gap fix that changes store or ingest behavior adds a failing test in that package first.

### Commit subjects

1. `F01 T11 S1 Record the foundation proof plan.`
2. `F01 T11 S2 Add unique hash vectors and a request counter to fakeembed.`
3. `F01 T11 S3 Print per-document counts from the push command.`

Execute may rewrite a sentence when a slice changes. It must not reuse an `S` id. Close-out is `/task-3-complete`, which uses the next free `S`.

### Verify commands

- `make verify`
- `go test ./scripts/fakeembed/ ./cmd/tributary/ -count=1`
- `make test-integration`
- `make docs`
- `scripts/check-private-terms.sh --all`
- `make samples-push` twice against `tributary_t11` and `scripts/fakeembed`, as in step 6

### Risks / pitfalls

- Constant fakeembed vectors (pre-S2) make every HNSW neighbor tie. Do not run the vector smoke until S2 is in the running fakeembed process.
- Activating `fake-sample` on database `tributary` collides with an operator set (T10). If a push returns 409 `embedding_set_mismatch`, `TRIBUTARY_DB__URL` is the wrong database. Do not `ActivateEmbeddingSet` on `tributary`.
- `make samples-push` to the Compose app container is 503. Source `serve` must own port 8080.
- English stemming: `Triburcio` is not `Tiburcio`. Do not stem the term yourself. If BM25 returns 0 rows, record `EXPLAIN` and `'Triburcio'::pdb.simple('stemmer=english')::text[]` in Verification and treat it as a gap; do not switch terms without a new slice note.
- Do not kill other projects' processes on 5432 or 8080. This project's Compose `tributary` on 8080 may be stopped. Database `tributary` and volume `tributary_tributary-db` stay.
- Lefthook pre-commit runs `make verify` and the private-term scan. A hit in sample text: stop; do not add an exception; do not rewrite the public-domain sentence.

### Pause points

- none

### Out of scope

- Hybrid search, reading units, display policy, rerank, search HTTP, MCP (T12–T18).
- A `segments` sample, invented word timings, a non-English sample, multilingual analyzers (`FUTURE.md` after F01–F07).
- Dropping database `tributary`, removing volume `tributary_tributary-db`, `compose down -v`.
- Starting or reconfiguring Ollama or any shared embedding server; paid embedding or transcription calls.
- Creating or merging the F01 pull request; GitHub Pages source and DNS; pushing `main`.
- Rebuilding HNSW after the sample load.
- Recreating `scripts/_t11probe/`.
- Appending to `.cursor/rules/decisions.mdc`.

### Execute model recommendation

- medium/small — paths, SQL, the BM25 term, the edit sentence, and the two gap fixes are named. The walk is long but mechanical.

## Test Plan

- This is the proof: the end-to-end walk on database `tributary_t11`, with SQL checks after each step (row counts per table, embeddings per active set, `pending_embedding` count = 0) and `GET /stats` on `scripts/fakeembed` for embed-call counts.
- Gap fixes: S2 and S3 unit tests that fail before the production edit. Further gaps found on the walk get their own failing test.
- Commands: `make verify`, `make stack-up`, `go run ./cmd/tributary migrate --config tributary.yaml` against `tributary_t11`, `make samples-push` (twice), the recorded BM25 and vector SQL, one-file edit push, `DELETE /v1/documents`, `make test-integration`, `make docs`, `scripts/check-private-terms.sh --all`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] From a fresh volume: compose up, migrate and `make samples-push` succeed with per-document counts, and SQL confirms chunks, embeddings and BM25 coverage for every document
- [x] A second push reports all `unchanged` with zero embedding calls; a one-paragraph edit re-embeds only the affected chunks; a delete removes all dependent rows
- [x] The recorded BM25 and vector smoke queries return the expected sample passage
- [x] `make verify`, `make test-integration` and `make docs` are green; CI/Pages is recorded green or pending the operator's first push
- [x] Docs site and README match the walked operator path (quick start reproduced verbatim); gaps fixed are documented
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

*(Filled by `/task-2-execute`; re-confirmed by `/task-3-complete`)*

**Commands (2026-12-02, database `tributary_t11`, `scripts/fakeembed`, source `serve`):** `make stack-up`; `docker compose -f deploy/compose/compose.yaml stop tributary`; scratch DB create; `go run ./cmd/tributary migrate --config tributary.yaml` (exit 0); `go run ./scripts/fakeembed`; `go run ./cmd/tributary serve --config tributary.yaml` (`/readyz` 200, `db` ok); `make samples-push` ×2; BM25 and vector SQL below; temp edit push; `DELETE /v1/documents`; `make verify`; `make test-integration`; `make docs`; `scripts/check-private-terms.sh --all` (all exit 0).

**F01 Success 1 — pass:** Migrations applied on empty `tributary_t11` (version 2). `/readyz` 200 with `db` `ok` after migrate.

**F01 Success 2 — pass:** First `make samples-push`: 13 stdout lines, all `status` `created`, all `embedding_state` `embedded`. SQL: documents 13, sections 142, segments 0, chunks 1513, `chunk_embeddings` 1513, pending `embedding_state` 0, missing embeddings 0. Per-document chunk counts match the plan table.

**F01 Success 3 — pass:** Second `make samples-push`: 13 lines, all `unchanged`. `GET http://127.0.0.1:8099/stats` after first push (baseline): `{"requests":54,"inputs":1513}`; after second push unchanged.

**F01 Success 4 — pass:** Temp copy of `pg-21040-vengeance-of-felix.json` (obstinate→stubborn): one line `status` `updated`, `counts.chunks` 8. Stats `inputs` 1513→1514. `DELETE /v1/documents` for that doc: `status` `deleted`; documents 12, chunks 1505, embeddings 1505; zero orphan sections/chunks/embeddings.

**F01 Success 5 — pass (BM25):** Query:

```sql
SELECT c.id, c.document_id, d.external_id, pdb.score(c.id)::float8 AS score,
       left(c.text, 160) AS excerpt
FROM chunks c
JOIN documents d ON d.id = c.document_id
WHERE c.search_text ||| 'Triburcio'
ORDER BY pdb.score(c.id) DESC, c.id
LIMIT 5;
```

One row: `external_id` `pg-21040-pigeons`, `chunk_id` 54, excerpt opens with Coelho Netto / pigeon-house (contains corpus-only term Triburcio).

**F01 Success 5 — pass (vector):** Query as in execution plan (stored Triburcio chunk embedding as query). First row: `chunk_id` 54, `want_id` 54, `distance` 0; next neighbor distance ≈0.89.

**F01 Success 6 — pass (local):** `make verify`, `make test-integration`, `make docs`, `scripts/check-private-terms.sh --all` green. **CI/Pages on `main` — pending:** `origin/main` at `71de5eb`; `.github/workflows/ci.yml` and `docs.yml` present locally; merge to `main` not done in this task.

**Docs/README — pass:** `getting-started.md` and `README.md` quick-start steps match the walked path (stack-up, migrate, stop compose app, fakeembed, serve, samples-push); no page rewrite required.

**Unit tests:** `go test ./scripts/fakeembed/ -count=1` and `go test ./cmd/tributary/ -count=1 -run 'TestPush|TestPushErrors'` green before S2/S3 commits.

## Files Modified

- `planning/phases/T11-foundation-proof.md` — execution plan, verification evidence, commits table
- `scripts/fakeembed/main.go` — hash vectors, `/stats`, request counter
- `scripts/fakeembed/embed_test.go` — distinct-input and stats tests
- `cmd/tributary/push.go` — stdout per-document JSON from API
- `cmd/tributary/push_test.go` — assert counts and identity fields
- `docs/src/content/docs/reference/cli.md` — document push stdout fields

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F01 T11 S1 Record the foundation proof plan. | 0527197 |
| S2 | F01 T11 S2 Add unique hash vectors and a request counter to fakeembed. | cf7cee8 |
| S3 | F01 T11 S3 Print per-document counts from the push command. | d7e97c5 |
| S4 | F01 T11 S4 Stop appending the decision journal. | abe89c8 |
| S5 | F01 T11 S5 Record close-out for the foundation proof. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

Repeat the T11 walk on database `tributary_t11` (do not drop database `tributary`):

```bash
make stack-up
docker compose -f deploy/compose/compose.yaml stop tributary
# create empty tributary_t11 (see Verification commands in this file)
export TRIBUTARY_DB__URL='postgres://tributary:tributary@127.0.0.1:5432/tributary_t11?sslmode=disable'
export TRIBUTARY_AUTH__DEV_TOKEN=dev-sample
go run ./cmd/tributary migrate --config tributary.yaml
go run ./scripts/fakeembed &   # 8099
go run ./cmd/tributary serve --config tributary.yaml &   # embed.* → fake-sample in tributary.yaml
make samples-push | jq -c '{external_id,status,counts,embedding_state}'   # 13 lines, all created
make samples-push | jq -c .status   # 13× unchanged
curl -s http://127.0.0.1:8099/stats   # unchanged after second push
```

Success: every first-push line has non-zero `counts.chunks` and `counts.embedded`, second push is all `unchanged`, `/stats` is flat on the re-push, `/readyz` shows `db` `ok`.

## Learnings

- Binding choices live in task execution plans; `decisions.mdc` is procedure only (S4).
- Constant fakeembed vectors make every cosine neighbor tie; hash vectors (mirroring `internal/embed/fake.go`) are required before a vector smoke can name one passage (S2).
- `tributary push` must print the server’s per-document JSON so operators see `counts` without SQL (S3).
- Dialectic: nothing to capture — session was routine.

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*

Recorded by T07 close-out on 2026-12-02. Only `tributary migrate` applies migrations. `serve` never does, so the "(or startup)" branch in Requirements does not exist. Until `migrate` runs, `/readyz` is 503 with `db` set to `migrations_pending`. After it runs, `/readyz` is 200 with `db` set to `ok`.

Recorded by T11 `/task-1-plan` on 2026-12-02. `scripts/fakeembed` returns a constant `0.01` vector for every input, so a cosine smoke cannot name a unique passage until S2. `tributary push` reprints only `status` and `reasons`, so `make samples-push` does not report counts until S3. T10 proved create-push counts in SQL (13 documents, 1513 chunks, 1513 embeddings) on database `tributary_t10`. GitHub `origin` exists; `origin/main` is still the initial commit, so CI/Pages on `main` stay pending the F01 pull request. The interrupted planner's `scripts/_t11probe/` was deleted and is not part of the tree.
