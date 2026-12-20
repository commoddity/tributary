# T63 — Tune the production Postgres container and RAG workload

**Status**: Pending
**Feature**: F06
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
| 2026-12-20 | created | — | Pending | stub from F06 tuning review | |

## Requirements

- [ ] Read all six tuning references in the F06 intent before profiling or
      optimization, and before changing any index, GUC, query or relevance setting.
- [ ] Size the production Postgres container and Postgres settings to the container
      memory limit, not host RAM. Keep swap disabled (`memswap_limit == mem_limit`)
      and verify cgroup current/peak stay below the memory limit with zero OOM events.
- [ ] Set explicit persistent Postgres overrides for `shared_buffers`, `work_mem`,
      `maintenance_work_mem`, `effective_cache_size`, parallel worker limits,
      `temp_buffers`, `jit`/huge-page settings and `shm_size` so ParadeDB image
      auto-tuning cannot size buffers/workers for host RAM or overwrite explicit
      values on restart or image upgrade. Account for `work_mem` per sort/hash node
      multiplied by parallel workers and connections, `maintenance_work_mem` per
      maintenance operation, and `shared_buffers` plus shared memory.
- [ ] Verify shared memory (`shm_size`) is sufficient for `maintenance_work_mem`,
      parallel query DSM and index builds; raise only when profiling proves a need.
- [ ] Profile real usage read-only first: `pg_stat_statements` top queries by total
      and max time, calls, rows and shared block hits/reads; `pg_stat_database` temp
      files/bytes and deadlocks; `pg_stat_user_tables` sequential/index scans and dead
      tuples; `pg_stat_user_indexes` unused indexes; relation and index sizes;
      autovacuum settings and bloat; and `pg_cron` jobs and recent runs for periodic
      spikes.
- [ ] Run `VACUUM (ANALYZE)`/`ANALYZE` as appropriate, then `EXPLAIN (ANALYZE, BUFFERS)`
      on the hot retrieval query shapes: BM25 top-K (verify the BM25 Top K scan), vector
      ANN with `embedding_set_id`, filtered BM25/vector variants (kind, dates, topics,
      language, provider, document ids, prose-only), RRF candidate fetch and locator
      joins and document/section reads. Measure recall versus latency before changing
      HNSW/BM25 parameters.
- [ ] Validate pg_search diagnostics and execution GUCs before changing them:
      `paradedb.schema`, `paradedb.index_fields`, `paradedb.layer_sizes`,
      `paradedb.explain_score`, custom-scan/join-scan/segmented-top-K toggles, merge
      policy and mutable-segment settings; confirm the HNSW index build parameters.
- [ ] Make only evidence-backed index changes: add/drop indexes for measured sequential
      scans, missing lookup/foreign-key access or unused/duplicate indexes; use
      concurrent index builds for live swaps, raised session maintenance memory for
      HNSW/BM25 rebuilds, and verify index validity and plans after change.
- [ ] Evaluate relevance tuning (`pdb.boost`, `pdb.const`, fuzzy/regex, BM25 parameters)
      and RAG parameters (chunk size, overlap, top-K, embedding choice) only with
      controlled retrieval evals after the operational tuning is stable; do not change
      ranking behavior ad hoc.
- [ ] Keep all tracked repository changes general and anonymous (apply to any Tributary
      deployment; no host paths, container or stack names, volume names, secrets,
      corpus specifics or host-specific values). Keep profiling outputs and exact
      measurements on the operator's machine.
- [ ] Verify health, memory/OOM/swap, before/after plans and latency, and document the
      general operator guidance; `make verify` green.
- [ ] Add an opt-in `pprof` profiling surface to the Go API for load profiling and VPS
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
- [ ] Carry forward the Phase 3 F05 profiling evidence (report:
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
- Required reading before optimization (also linked in the F06 intent):
  1. [ParadeDB performance tuning overview](https://www.paradedb.com/docs/operate/performance-tuning/overview)
  2. [ParadeDB relevance tuning](https://www.paradedb.com/docs/reference/full-text/relevance-tuning)
  3. [ParadeDB configuration and tuning](https://deepwiki.com/paradedb/paradedb/7.5-configuration-and-tuning)
  4. [ParadeDB faceted search and RAG](https://deepwiki.com/paradedb/sqlalchemy-paradedb/5.3-faceted-search-and-rag)
  5. [ParadeDB indexing and data-modeling strategies](https://medium.com/@firmanbrilian/indexing-and-data-modeling-strategies-in-paradedb-for-scalable-query-performance-ee9cbf022df6)
  6. [RAG parameter tuning](https://dev.to/wonderlab/rag-series-3-tuning-these-4-parameters-to-go-from-it-works-to-it-works-well-2kp6)
- Host-specific planning details and measurements stay on the operator's machine
  outside tracked files.
