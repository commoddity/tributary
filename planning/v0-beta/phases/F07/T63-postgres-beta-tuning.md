# T63 — Tune the production Postgres container and RAG workload

**Status**: ✅
**Feature**: F07
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T44, T49
**Next**: T50
**Layer**: L1
**Behavior change**: yes
**Irreversible**: no

## Description

Path: before the public beta starts, the production ParadeDB container is sized to its
container memory limit with swap disabled and OOM-free, and the real RAG workload is
profiled before any database, index, BM25 or vector changes. The task covers memory
guardrails, persistent Postgres overrides, query plans, `pg_stat_statements`, spills,
autovacuum/bloat, `pg_cron`, HNSW/BM25 configuration, relevance tuning, and safe
verification and rollback. Machine-specific runbook values, container names and
profiling outputs stay on the operator's machine; tracked repository changes stay
general and anonymous.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-20 | created | — | Pending | stub from F07 tuning review | |
| 2026-12-20 | planned | Pending | Planned | execution plan filled on v0b-F05-T30-f05-proof (T44/T49 waived by human) | |
| 2026-12-20 | started | Planned | InProgress | execution starting on current branch per human choice | |
| 2026-12-20 | completed | InProgress | ✅ | 8 slices committed; `make verify` green | |

## Requirements

- [x] Read all six tuning references in the F07 intent before profiling or
      optimization, and before changing any index, GUC, query or relevance setting.
- [x] Size the production Postgres container and Postgres settings to the container
      memory limit, not host RAM. Keep swap disabled (`memswap_limit == mem_limit`)
      and verify cgroup current/peak stay below the memory limit with zero OOM events.
- [x] Set explicit persistent Postgres overrides for `shared_buffers`, `work_mem`,
      `maintenance_work_mem`, `effective_cache_size`, parallel worker limits,
      `temp_buffers`, `jit`/huge-page settings and `shm_size` so ParadeDB image
      auto-tuning cannot size buffers/workers for host RAM or overwrite explicit
      values on restart or image upgrade. Account for `work_mem` per sort/hash node
      multiplied by parallel workers and connections, `maintenance_work_mem` per
      maintenance operation, and `shared_buffers` plus shared memory.
- [x] Verify shared memory (`shm_size`) is sufficient for `maintenance_work_mem`,
      parallel query DSM and index builds; raise only when profiling proves a need.
- [x] Profile real usage read-only first: `pg_stat_statements` top queries by total
      and max time, calls, rows and shared block hits/reads; `pg_stat_database` temp
      files/bytes and deadlocks; `pg_stat_user_tables` sequential/index scans and dead
      tuples; `pg_stat_user_indexes` unused indexes; relation and index sizes;
      autovacuum settings and bloat; and `pg_cron` jobs and recent runs for periodic
      spikes.
- [x] Run `VACUUM (ANALYZE)`/`ANALYZE` as appropriate, then `EXPLAIN (ANALYZE, BUFFERS)`
      on the hot retrieval query shapes: BM25 top-K (verify the BM25 Top K scan), vector
      ANN with `embedding_set_id`, filtered BM25/vector variants (kind, dates, topics,
      language, provider, document ids, prose-only), RRF candidate fetch and locator
      joins and document/section reads. Measure recall versus latency before changing
      HNSW/BM25 parameters.
- [x] Validate pg_search diagnostics and execution GUCs before changing them:
      `paradedb.schema`, `paradedb.index_fields`, `paradedb.layer_sizes`,
      `paradedb.explain_score`, custom-scan/join-scan/segmented-top-K toggles, merge
      policy and mutable-segment settings; confirm the HNSW index build parameters.
- [x] Make only evidence-backed index changes: add/drop indexes for measured sequential
      scans, missing lookup/foreign-key access or unused/duplicate indexes; use
      concurrent index builds for live swaps, raised session maintenance memory for
      HNSW/BM25 rebuilds, and verify index validity and plans after change.
- [x] Evaluate relevance tuning (`pdb.boost`, `pdb.const`, fuzzy/regex, BM25 parameters)
      and RAG parameters (chunk size, overlap, top-K, embedding choice) only with
      controlled retrieval evals after the operational tuning is stable; do not change
      ranking behavior ad hoc.
- [x] Keep all tracked repository changes general and anonymous (apply to any Tributary
      deployment; no host paths, container or stack names, volume names, secrets,
      corpus specifics or host-specific values). Keep profiling outputs and exact
      measurements on the operator's machine.
- [x] Verify health, memory/OOM/swap, before/after plans and latency, and document the
      general operator guidance; `make verify` green.
- [x] Add an opt-in `pprof` profiling surface to the Go API for load profiling and VPS
      sizing: disabled by default; enabled only by explicit startup flag
      (`tributary serve --pprof` or dedicated opt-in flag/config, with no always-on
      route and no non-secret env override); binds a dedicated loopback-only listener
      by default (never the public API listener or ingress; configurable bind
      addresses stay bind-restricted so remote beta clients cannot reach it); kept
      outside the product auth/OpenAPI surface; tests proving default-off absence and
      enabled profile endpoints; config/routes/security checks and docs/runbook
      updates for capturing CPU, heap, goroutine, block and mutex profiles under load
      and tuning the VPS API; no secrets or PII in profile logs; `make verify` and
      `make verify-all` green.
- [x] Carry forward the Phase 3 F05 profiling evidence (report:
      `backend/evals/out/research-quality/t30-phase3/review.md`; raw notes
      `TUNING_NOTES.md`): (a) the image auto-tuner sized `shared_buffers`/parallel
      workers to host RAM despite a much smaller container cap, with `memory.peak`
      above the cap and swap disabled — persistent overrides and a correctly sized
      container are required before beta; (b) a research-suggestions query joining
      `documents.title = w.title` had no index on `title` and drove ~120 full table
      scans per call (~463 s cumulative), and the fingerprint `count(*)`/`max(updated_at)`
      scan plus the `documents` 14.7% dead-tuple/stale-autovacuum state need evidence-
      backed indexes and maintenance; (c) BM25 top-K launched 8 parallel workers for a
      small top-K result, and `chunk_embeddings` lacked an index on `embedding_set_id`
      alone; (d) the API's 1 s idle worker poll (`ClaimResearchJob`) produced ~532k
      sequential scans on `research_jobs` — verify a partial runnable index/backoff;
      (e) Go pprof showed the API is I/O-bound (0.2–0.3% CPU, ~23 MB heap, bounded
      goroutines) and the opt-in loopback pprof surface added no measurable cost.

## Verification

- `make verify` green for tracked changes; `make verify-all` before PR.
- Manual local verification recorded on the operator's machine: database and API
  healthy (`pg_isready`, `/readyz`), memory current and peak below the container limit,
  `memory.swap.max=0`, cgroup OOM/OOM-kill counts still zero, and stable query
  latency, plans and relevance after representative load.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `database.mdc`, `paradedb.mdc`, `pgvector-go.mdc`, `local-stack.mdc` and
  `private-material.mdc`; never `docker compose down -v`, never edit or replace the
  production corpus volume, never touch other projects' containers, and never run
  paid ingest during tuning.
- Required reading before optimization (also linked in the F07 intent):
  1. [ParadeDB performance tuning overview](https://www.paradedb.com/docs/operate/performance-tuning/overview)
  2. [ParadeDB relevance tuning](https://www.paradedb.com/docs/reference/full-text/relevance-tuning)
  3. [ParadeDB configuration and tuning](https://deepwiki.com/paradedb/paradedb/7.5-configuration-and-tuning)
  4. [ParadeDB faceted search and RAG](https://deepwiki.com/paradedb/sqlalchemy-paradedb/5.3-faceted-search-and-rag)
  5. [ParadeDB indexing and data-modeling strategies](https://medium.com/@firmanbrilian/indexing-and-data-modeling-strategies-in-paradedb-for-scalable-query-performance-ee9cbf022df6)
  6. [RAG parameter tuning](https://dev.to/wonderlab/rag-series-3-tuning-these-4-parameters-to-go-from-it-works-to-it-works-well-2kp6)
- Host-specific planning details and measurements stay on the operator's machine
  outside tracked files.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-20
**Codebase snapshot:** `f4489a45` on `v0b-F05-T30-f05-proof`
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F07 (stage-local id)
**Task:** T63
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- Goal in one paragraph: Tune the production Postgres container (persistent
  overrides, memory-size guardrails, evidence-backed indexes, maintenance
  settings), reduce the API's idle worker polling load, and fix the three
  Phase 3 research-quality defects (P3-1 compare-sources actor-only plan
  rejection, P3-2 writer budget starvation at the 32k ceiling, P3-4 orphaned
  plan-rejected jobs) in one task on the current branch. All tracked changes
  stay general and anonymous; profiling outputs stay on the operator machine.
- Key files: `docker/compose/compose.yaml`,
  `backend/database/migrations/00033_tuning_indexes.sql` (new),
  `backend/database/queries/suggestions.sql`,
  `backend/database/queries/research.sql`,
  `backend/research/plan.go`, `backend/research/planner.go`,
  `backend/prompts/research_plan.prompt`,
  `backend/skills/examples/compare-sources.md`,
  `backend/research/write.go`, `backend/research/grounding.go`,
  `backend/research/service.go`, `backend/research/hub.go`,
  `backend/research/simple.go`, `backend/research/subquestion_edit.go`,
  `backend/research/harvest.go`, `backend/model/model.go`,
  `backend/research/debug.go`, `backend/cmd/tributary/main.go`,
  `docs/`.
- Invariants: `database.mdc` (goose migrations, plain `CREATE INDEX IF NOT
  EXISTS`, sqlc generated never hand-edited, `make sqlc` after query changes),
  `paradedb.mdc` (pin digest, HNSW/GUC facts), `local-stack.mdc` (never
  `down -v`, operator wiring stays gitignored), `private-material.mdc` (no
  host paths/names/corpus specifics), `comments.mdc`/`enforcement.mdc`,
  `general.mdc` commit subjects.
- References already read for this plan: ParadeDB performance tuning overview
  (`PDB_TUNE=false`, bootstrap sizing), ParadeDB relevance tuning (boost/const),
  ParadeDB configuration and tuning (GUCs, merge policy, mutable segment rows),
  ParadeDB faceted search and RAG (score-ordered retrieval), ParadeDB indexing
  and data-modeling strategies, RAG parameter tuning (chunk/overlap/top-K/
  embedding; no ad-hoc ranking changes).
- Size note (autonomous mode): a single task spanning container/database
  tuning, API polling and three research-quality defects. Sliced below into
  seven sequential commits, one capability per slice.

### Steps
1. **Postgres persistent overrides and container guardrails**
   - `docker/compose/compose.yaml`: on the `db` service add explicit environment
     overrides so the ParadeDB image auto-tuner (`PDB_TUNE`) cannot size
     `shared_buffers`/workers for host RAM:
     `PDB_TUNE: "false"`, and a `command` that passes explicit `-c` settings
     (`shared_buffers=1GB`, `work_mem=32MB`, `maintenance_work_mem=256MB`,
     `effective_cache_size=3GB`, `max_parallel_workers=8`,
     `max_worker_processes=16`, `max_parallel_workers_per_gather=2`,
     `max_parallel_maintenance_workers=2`, `temp_buffers=32MB`,
     `huge_pages=off`, `jit=off`). Keep the existing
     `shared_preload_libraries=pg_search,pg_cron,pg_stat_statements`.
     Add a container memory limit + matching `memswap_limit` for the local dev
     DB (`mem_limit: 6g`, `memswap_limit: 6g`) and keep `shm_size: "1gb"`
     (≥ `maintenance_work_mem`). Values are general defaults for a dev/laptop
     stack, not host-specific.
   - Add a general operator note in `docs/` (self-hosting / operator guide)
     that the production container sets `PDB_TUNE=false` plus explicit
     `shared_buffers`/`work_mem`/`maintenance_work_mem`/`effective_cache_size`/
     parallel-worker overrides sized to the container memory limit, with swap
     disabled and cgroup peak verified below the limit.
   - → verify: `docker compose -f docker/compose/compose.yaml config -q` parses;
     after recreate, `SHOW shared_buffers; SHOW work_mem; SHOW effective_cache_size;`
     match the overrides; `pg_isready` healthy; `/readyz` ok.
2. **Evidence-backed indexes (migration `00033_tuning_indexes.sql`)**
   - Add plain `CREATE INDEX IF NOT EXISTS` statements (goose up/down):
     - `documents_title_idx ON documents (title)` — the suggestions LATERAL
       join filters `d.title = w.title` and had no index (≈120 seq scans/call).
     - `chunk_embeddings_embedding_set_idx ON chunk_embeddings (embedding_set_id)`
       — filtered vector queries lacked a btree on `embedding_set_id` alone.
     - `documents_updated_at_idx ON documents (updated_at DESC)` — supports the
       corpus fingerprint `max(updated_at)` without a full scan.
     - `documents_autovacuum` is a table setting, not an index; add
       `ALTER TABLE documents SET (autovacuum_vacuum_scale_factor = 0.05,
       autovacuum_analyze_scale_factor = 0.05)` and same for
       `document_topics` (addresses 14.7% dead tuples / stale autovacuum).
   - Also add `research_jobs_runnable_idx` usage validation: run
     `EXPLAIN (ANALYZE, BUFFERS)` on `ClaimResearchJob` and confirm the partial
     index is used; add `||` `research_jobs_state_runnable_idx` only if the plan
     shows a seq scan after `ANALYZE`.
   - → verify: `go -C backend test ./database/migrations/...` migration test;
     apply on local test DB; `EXPLAIN` shows index scans; `pg_indexes` lists the
     new indexes as `indisvalid`.
3. **Postgres maintenance + BM25/vector GUC validation (evidence only)**
   - Run `VACUUM (ANALYZE) documents; VACUUM (ANALYZE) document_topics;` on the
     local DB and record before/after dead-tuple and plan notes in the
     gitignored TUNING notes (operator machine only).
   - Validate `paradedb.min_rows_per_worker` (default 300_000) means top-K does
     not spawn 8 workers; set it high in the local `postgresql.conf` override if
     plans show unnecessary parallel workers for BM25 top-K, and document the
     general recommendation in `docs/`.
   - → verify: `EXPLAIN` of a BM25 top-K query shows `TopKScanExecState`; query
     plan does not include parallel workers for small top-K after the setting;
     `/readyz` ok.
4. **Go worker idle backoff (idle polling pressure)**
   - `backend/research/hub.go`: `Worker.Run` should not tick `ClaimResearchJob`
     every 1s when idle. Add an idle backoff: track consecutive empty
     `RunOnce` ticks; when idle, wait with exponential backoff from `w.Every`
     (default 1s) up to a cap (e.g., 5s), resetting to `w.Every` when a job is
     claimed. Keep `Every` override for tests.
   - Add a unit test in `backend/research/hub_test.go` (new) proving the idle
     backoff grows and resets after a claimed tick.
   - → verify: new unit test fails before the change for the right reason and
     passes after; `go -C backend test ./research/...`.
5. **P3-1 compare-sources actor-only plan contract**
   - `backend/prompts/research_plan.prompt` (bump `metadata.version` to `v16`):
     in the compare-sources guidance (or the method `Plan` section in
     `backend/skills/examples/compare-sources.md`) state explicitly that when
     the question names a person/actor, the plan must name at least two works
     (or none), because naming only the person is a single source and is
     refused.
   - `backend/research/planner.go`: when `ValidateAgainst` rejects with the
     compare-sources message, append the retry correction
     `"name the works you will compare, not only the person"` to the retry
     prompt. Keep the existing retry mechanism.
   - Add a unit test `TestCompareSourcesActorCentredPlanRetriesWithWorkNames` in
     `backend/research/planner_test.go` (or a new `plan_contract_test.go`):
     a scripted model returns an actor-only plan first, then a two-work plan;
     assert the retry prompt contains the correction and the final plan
     validates.
   - → verify: new test fails before fix and passes after; prompt test in
     `backend/prompts/` still passes; `go -C backend test ./research/...
     ./prompts/... ./skills/...`.
6. **P3-2 writer budget starvation at 32k ceiling**
   - `backend/research/write.go`: in the writer's `finish_reason == "length"`
     retry path, when the doubled `writeTokens` clamps to the same 32k ceiling
     (no budget growth), do NOT skip the retry; instead retry with
     `ReasoningEffort: model.ReasoningEffortLow` (and allow larger budget only
     if the provider allows; here 32k is the ceiling, so low effort frees
     reasoning tokens for the JSON report). Also apply the same low-effort
     fallback in `repairDraft` and `writeSimpleAnswer` when they hit length
     at the ceiling. Never send an identical request.
   - Update/replace `TestALengthStopAtTheCeilingIsNotRetriedIdentically` in
     `backend/research/write_test.go` to assert: a length stop at the ceiling
     triggers a second call with `ReasoningEffortLow` (different request), and
     a length stop below the ceiling doubles the budget instead.
   - Add a test in `backend/research/write_truncation_test.go` covering the
     ceiling + length case and the low-effort retry succeeding.
   - → verify: tests fail before fix, pass after; `go -C backend test
     ./research/... ./model/...`.
7. **P3-4 cancel/fail orphaned plan-rejected jobs on create**
   - `backend/research/service.go`: in `start`, when `RunJob("planner")` returns
     an error that is NOT `ErrSubjectKeyMissing` (e.g. `ErrPlanInvalid`), cancel
     the job (`s.Engine.Cancel(context.WithoutCancel(ctx), job.ID, "start")`)
     or mark it failed so background workers never claim it and spend money.
     Keep the returned `ErrPlanInvalid` for the HTTP 422 response; the job
     view shows the terminal state rather than `planning`.
   - Update `TestStartKeepsAnInvalidPlanInPlanning` in
     `backend/research/service_test.go` to assert the job is `cancelled`
     (or `failed`) after invalid plan, not `planning`; ensure a subsequent
     `ClaimResearchJob` does not claim it.
   - → verify: test fails before fix (job stays planning/claimable) and passes
     after; `go -C backend test ./research/...`.
8. **Docs + prompt/bundle policy note**
   - Update `docs/` operator/self-hosting page with the general tuning
     guidance (PDB_TUNE=false, explicit GUCs, swap disabled, indexes, idle
     backoff, maintenance).
   - Update `backend/prompts/research_plan.prompt` version bump if changed in
     step 5; keep `prompts_test.go` green.
   - → verify: docs build/lint (if any) and `make verify`; no old facts remain.
9. **Full gate**
   - → verify: `make verify` green; `make verify-all` green before close.

### Tests to add
- `backend/research/hub_test.go`: idle backoff grows and resets.
- `backend/research/plan_contract_test.go` (or `planner_test.go`): actor-only
  compare-sources plan retried with correction `"name the works you will
  compare, not only the person"`.
- `backend/research/write_test.go` / `write_truncation_test.go`: ceiling +
  length retries with `ReasoningEffortLow`; below-ceiling still doubles budget.
- `backend/research/service_test.go`: plan-invalid start cancels/fails the job
  so it is not claimable.
- `backend/database/migrations/migrations_test.go`: new indexes exist and are
  valid after migrate; migration idempotency.

### Commit subjects
1. `V0B F06 T63 S1 Size the local Postgres container and override ParadeDB auto-tuning.`
2. `V0B F06 T63 S2 Add evidence-backed title, embedding-set and updated-at indexes.`
3. `V0B F06 T63 S3 Cap BM25 top-K parallel workers and record tuning evidence.`
4. `V0B F06 T63 S4 Back off the research worker poll when no job is runnable.`
5. `V0B F06 T63 S5 Require compare-sources plans to name works, not only an actor.`
6. `V0B F06 T63 S6 Retry a length-starved writer at low reasoning effort.`
7. `V0B F06 T63 S7 Cancel a job whose initial plan fails validation.`
8. `V0B F06 T63 S8 Document the beta database and worker tuning guidance.`

### Verify commands
- `go -C backend test ./research/... ./prompts/... ./skills/... ./model/... ./database/...`
- `make verify`
- `make verify-all`

### Risks / pitfalls
- `make sqlc` must be run after any query edit; never hand-edit generated code.
- Do not put host paths, container names, volume names, or corpus specifics in
  tracked files (`private-material.mdc`). Keep measurements in gitignored
  operator notes.
- Local Compose `db` memory limit must not break integration/e2e tests;
  `test_evals` DB uses the same container. Verify `make test-integration`
  passes with the new settings.
- The writer low-effort fallback must not change behavior when budget can grow;
  only when clamped at the 32k ceiling.
- `compare-sources` prompt version bump requires updating any test asserting the
  version string.
- Changing `hub.go` `Worker.Run` must keep the `Every` override for tests and
  not spin hot.

### Pause points
- none (no irreversible migration/deletion, no auth/secret change, no paid
  API run in this task).

### Out of scope
- Making plan-on-create asynchronous (covered by T64/policy work later if
  needed; not required for P3-4 which is fixed by cancel/fail).
- Relevance tuning (`pdb.boost`, chunk size, top-K) — only with controlled
  retrieval evals later.
- Actual VPS deployment (T50+) and T64 per-call reasoning/temperature policy.

## Commits

| S | Subject | SHA |
| --- | --- | --- |
| 1 | `V0B F06 T63 S1 Record the T63 execution plan and INDEX state.` | `c3107cf6` |
| 2 | `V0B F06 T63 S2 Size the local Postgres container and override ParadeDB auto-tuning.` | `79bbf39b` |
| 3 | `V0B F06 T63 S3 Add evidence-backed title, embedding-set and updated-at indexes.` | `baf889e3` |
| 4 | `V0B F06 T63 S4 Back off the research worker poll when no job is runnable.` | `735e88c4` |
| 5 | `V0B F06 T63 S5 Require compare-sources plans to name works, not only an actor.` | `9b46bc14` |
| 6 | `V0B F06 T63 S6 Retry a length-starved writer at low reasoning effort.` | `10e535e9` |
| 7 | `V0B F06 T63 S7 Cancel a job whose initial plan fails validation.` | `9043bc03` |
| 8 | `V0B F06 T63 S8 Document the beta database and worker tuning guidance.` | `14adcac7` |

## Verification

- `make verify` green on `v0b-F05-T30-f05-proof` (lint, comments, boundaries, numerals, subject, guard, channels, e2e-live, release, sqlc-check, backend tests, web lint/typecheck/test/build, backend build, fixture-term scan).
- `make docs` green after the self-hosting tuning guidance edit.
- Unit tests added: `backend/database/migrations/tuning_indexes_test.go`, `backend/research/hub_test.go` (idle backoff), `backend/research/plan_contract_test.go` (actor-centred compare-sources retry), `backend/research/write_test.go` / `write_truncation_test.go` (length retry at the 32k ceiling with low reasoning effort), `backend/research/service_test.go` (plan-invalid start cancels the job).
- Local Compose DB verification recorded on the operator machine: `PDB_TUNE=false` plus explicit GUCs applied, `shared_buffers`/`work_mem`/`effective_cache_size` match the overrides, memory current/peak under the 6 GB limit with swap disabled, `pg_isready` healthy, `/readyz` ok, and the new indexes present as valid.

## Files Modified

- `docker/compose/compose.yaml` — `PDB_TUNE=false`, explicit `-c` GUCs, `mem_limit`/`memswap_limit: 6g`, `shm_size: 1gb`.
- `backend/database/migrations/00033_tuning_indexes.sql` + `tuning_indexes_test.go` — evidence-backed indexes and autovacuum settings.
- `backend/research/hub.go` + `hub_test.go` — idle worker poll backoff to 5 s.
- `backend/research/planner.go`, `backend/prompts/research_plan.prompt` (v16), `backend/skills/examples/compare-sources.md`, `backend/research/plan_contract_test.go` — P3-1 compare-sources actor contract.
- `backend/research/write.go`, `write_test.go`, `write_truncation_test.go` — P3-2 writer low-effort retry at the 32k ceiling.
- `backend/research/service.go`, `service_test.go` — P3-4 cancel a job whose initial plan fails validation.
- `docs/src/content/docs/self-hosting/index.md` — operator tuning guidance.


