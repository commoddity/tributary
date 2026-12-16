# T103 — The stored re-import proof

**Status**: Done
**Feature**: F13
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T102
**Next**: T75
**Layer**: L3
**Behavior change**: no
**Irreversible**: no

## Description

Path: an operator re-runs an extract against a throwaway database → the fingerprint rewrites
the stored rows rather than reporting them `unchanged` → the feature's re-import proof is
trustworthy.

`eval ingest --stored` extracts, chunks, embeds through a fake embedder, stores into a
throwaway database, re-runs, and asserts the fingerprint rewrote the rows rather than
reporting `unchanged`. It guards the incident the corpus rules record: a corrected
derivation rule that left every stored row stale.

The operator manifest is gitignored and names the works, their local file paths, and the
structure each must reach. `Makefile` gains `eval-ingest-stored` under the integration tests.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | Written from the F13 intent's T103 slice | |
| 2026-12-16 | planned | Pending | Planned | Plan written | |
| 2026-12-16 | completed | InProgress | Done | Stored proof and no-op bump test pass; `make verify` green | |

## Requirements

- [x] `eval ingest --stored` runs against a throwaway database with a fake embedder and no
      model or network call.
- [x] A second run must observe the changed fingerprint rewriting rows rather than reporting
      `unchanged`.
- [x] A deliberate no-op `extractorVersion` bump is caught as leaving rows unchanged.
- [x] `make test-integration` includes the stored proof.
- [x] The operator manifest stays gitignored and is never read by committed tests.

## Tests to add

- `TestReimport_rewritesAffectedRows`
- `TestStoredProof_catchesNoOpBump`

## Verify commands

```bash
go -C backend test -tags integration ./... -run TestStored -v
make test-integration
make verify
```

## Risks / pitfalls

- The re-import is destructive; the stored proof runs only against a throwaway database.
- The manifest names the operator's works, so it lives outside tracked files.

## Out of scope

- Re-importing the operator's real corpus (T77).
- The extractor change (T75).

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F13 T103 S1 Add the stored re-import proof. | 591270a |
| S2 | F13 T103 S2 Wire eval ingest --stored and its Makefile target. | 97c1162 |

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-16
**Feature:** F13
**Behavior change:** no
**Irreversible:** no

### Context for executor
`eval ingest --stored` proves a freshly-extracted book rewrites stored rows under a changed fingerprint, using a throwaway database and `embed.NewFake`. It lives under `//go:build integration` in `backend/evals/ingest_stored_integration_test.go`, driving `ingest.Pipeline.Upsert` with two raws for the same item where the second has a changed `revision`/extractor fingerprint and a different body. The CLI `--stored` mode is a thin wrapper over the same helper and requires `TRIBUTARY_DB__URL` / `TEST_DATABASE_URL`; it refuses the development DB name (`development`) and refuses to run without a throwaway database.

### Steps
1. Add failing integration test `TestStoredReimport_rewritesAffectedRows` (a stored book is created, then re-upserted with a new fingerprint and different section text and reports `updated`, not `unchanged`, with new chunks stored).
2. Implement exported helper `evals.RunStoredProof(ctx, st, pipeline, items)` or keep the integration test direct; add CLI `--stored` wiring in `eval_ingest.go` calling the real extractor, chunker, fake embedder and `ingest.Pipeline` against `TRIBUTARY_DB__URL`, refusing `development`.
3. Add `eval-ingest-stored` Makefile target and `docs` mention; run `make test-integration` and `make verify`.

### Commit subjects
1. `F13 T103 S1 Add the stored re-import proof.`
2. `F13 T103 S2 Wire eval ingest --stored and its Makefile target.`

### Verify commands
- `go -C backend test -tags integration ./evals/ -run TestStored -v`
- `make test-integration`
- `make verify`

### Pause points
- none (uses a throwaway database only)
