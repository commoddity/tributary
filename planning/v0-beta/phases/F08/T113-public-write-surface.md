# T113 — Refuse the public write surface

**Status**: Planned
**Feature**: F08
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T52
**Next**: T115
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no
## Description

Path: the public instance has no write surface. A file-only setting leaves the ingest
routes and the MCP route unregistered on the VPS, so a token that carries the permission
has nothing to call, and the home API on loopback stays the only writer and the only
process that can reach an importer.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-27 | created | — | Pending | stub from the revised F08 intent | |
| 2026-12-27 | planned | Pending | Planned | execution plan filled on v0b-F08-T113-public-write-surface | |

## Requirements

- [ ] A file-only setting (no environment override, following the existing
      non-secret-config rule) leaves the document write routes and the MCP route
      unregistered when it is off; the default keeps them mounted so local development
      is unchanged.
- [ ] The route-permission test enumerates both shapes and fails if a write route is
      mounted while the setting is off.
- [ ] `backend/openapi.yaml` documents the setting's effect.
- [ ] `tributary serve` still has no network egress and no exec path to the importer.
- [ ] `make verify` green.

## Verification

- `make verify` green; the route enumeration test covers both settings.
- Manual: on the VPS, a request to a write route and to the MCP route both answer as
  absent routes.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Removing the routes is the point: a refusal that still parses a request body and
  checks a permission is a larger surface than a route that does not exist.
- Required reading before starting F08 and especially database optimization:
  1. [ParadeDB performance tuning overview](https://www.paradedb.com/docs/operate/performance-tuning/overview)
  2. [ParadeDB relevance tuning](https://www.paradedb.com/docs/reference/full-text/relevance-tuning)
  3. [ParadeDB configuration and tuning](https://deepwiki.com/paradedb/paradedb/7.5-configuration-and-tuning)
  4. [ParadeDB faceted search and RAG](https://deepwiki.com/paradedb/sqlalchemy-paradedb/5.3-faceted-search-and-rag)
  5. [ParadeDB indexing and data-modeling strategies](https://medium.com/@firmanbrilian/indexing-and-data-modeling-strategies-in-paradedb-for-scalable-query-performance-ee9cbf022df6)
  6. [RAG parameter tuning](https://dev.to/wonderlab/rag-series-3-tuning-these-4-parameters-to-go-from-it-works-to-it-works-well-2kp6)

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-27
**Codebase snapshot:** T52 closed. `backend/server/routes.go` mounts the ingest routes (`PUT`/`DELETE /v1/documents`, `POST /v1/providers/{provider}/reconcile`, `GET /v1/ingest/runs/{id}`) when `Deps.Ingest` is set, and `POST /mcp` when `Deps.MCP` is set. `buildServer` always sets both. `backend/cmd/tributary/routes_test.go` enumerates every mounted route against `wantRoutes`. Config keys are file-only; a non-secret environment override is refused by `backend/config`.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F08
**Task:** T113
**Behavior change:** yes
**Irreversible:** no

### Context for executor

The public instance should have no write surface at all. Removing the routes is the point: a refusal that still parses a body and checks a permission is a larger surface than a route that does not exist. Two file-only settings express it — one for the document write routes, one for MCP — both defaulting to mounted so local development and the ingest side are unchanged.

Key paths: `backend/config/config.go` (two keys plus `Config` fields), `backend/cmd/tributary/main.go` (`buildServer` decides whether to set `Deps.Ingest` and `Deps.MCP`), `backend/cmd/tributary/routes_test.go` (a second table for the read-only shape), `backend/openapi.yaml` (document the settings), `docker/deploy/tributary.yaml` (turn both off on the VPS).

Invariants:
- The settings are file-only. An environment override must be refused by the existing channel rule, and `lint-channels` proves it.
- The default keeps every route mounted, so `make dev-up`, the ingest side and every existing test behave as before.
- With the write surface off, `serve` still serves retrieval, chat and research; only the write routes and MCP disappear.
- `TestRoutesMatchSpec` still passes: the spec lists the routes the full shape mounts, and `OpenAPIExcludedRoutes` is unchanged.

### Steps

1. **S1 — Refuse the write routes when configured read-only.** Add `ingest.accept_writes` (default true) and `mcp.accept_reads` (default true) to the config table and `Config`; `buildServer` leaves `Deps.Ingest` nil when writes are refused and `Deps.MCP` nil when reads are refused. Write the route-enumeration test first: a `wantRoutesReadOnly` table with no ingest and no MCP entries, and a case asserting the full table is unchanged when the settings are on.
   → verify: the new test fails before the code exists (the read-only build still mounts the routes) and passes after; `go -C backend test ./cmd/tributary -run Route` green.

2. **S2 — Document the settings and turn them off for the deployment.** `backend/openapi.yaml` notes the routes are absent when the setting is off; `docker/deploy/tributary.yaml` sets both to false; the split-deployment page says why.
   → verify: `make verify` green; `docker compose -f docker/deploy/compose.yaml --env-file docker/deploy/.env.example config -q` still parses.

### Tests to add
- `backend/cmd/tributary/routes_test.go`: a read-only table asserting the ingest and MCP routes are absent, and the default table unchanged.

### Commit subjects
1. `V0B F08 T113 S1 Refuse the write routes when the instance is read-only.`
2. `V0B F08 T113 S2 Turn the write surface off in the deployment config.`

### Verify commands
- `go -C backend test ./cmd/tributary -run Route`
- `make verify`

### Risks / pitfalls
- `buildServer` is also used by the route test, so the test must build both shapes explicitly rather than relying on the default.
- The read-only shape must not silently drop a read route: the test compares the full set, not a count.
- An environment override would let a deployment turn writes back on without a file change; the channel lint must still refuse one.

### Pause points
- none (no auth policy change: the permission set is untouched, only whether a route exists)

### Out of scope
- A per-user write permission.
- Serving MCP on the public instance.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F08 T113 S1 Record the public write surface plan. | f4bae498 |
| S2 | V0B F08 T113 S2 Refuse the write routes when the instance is read-only. | 65f903ce |
| S3 | V0B F08 T113 S3 Turn the write surface off in the deployment config. | 609de925 |
| S4 | V0B F08 T113 S4 Record close-out for the public write surface. | — |

## Learnings

- A new config key needs three places, not one: the defaults table, the
  section's allowed-key list, and (when a struct field is compared) the expected
  literal in the config test. Missing the section list fails at startup with
  `unknown key`, which is the error a partially added key produces.
- A `Config` literal in a test does not pick up defaults from the table, so a
  boolean that defaults to true is false in every test literal. Either the test
  sets it or the shape it exercises silently changes.
- `make fmt` runs `goimports -w backend`, which rewrites imports in files this
  slice never touched (including dropping an import from two integration tests).
  Run it before starting a slice, or revert what it changes outside the slice.
- A read-only instance is smaller than a refusing one: removing the route means
  there is no body to parse and no permission to check.

## Manual test

Local:

```bash
go -C backend test ./cmd/tributary -run Route -v
```

Success: `TestRoutePermissions` and
`TestRoutePermissionsRefuseTheWriteSurfaceWhenReadOnly` both pass.

Prove the default is unchanged for development:

```bash
make dev-up
curl -s -o /dev/null -w '%{http_code}\n' -X PUT http://127.0.0.1:8080/v1/documents
```

Success: `401` (the route exists and wants a token), not `404`.

Prove the read-only shape:

```bash
cat > /tmp/readonly.yaml <<'EOF'
ingest: {accept_writes: false}
mcp: {accept_reads: false}
EOF
go -C backend run ./cmd/tributary serve --config /tmp/readonly.yaml &
curl -s -o /dev/null -w '%{http_code}\n' -X PUT http://127.0.0.1:8080/v1/documents
curl -s -o /dev/null -w '%{http_code}\n' -X POST http://127.0.0.1:8080/mcp
```

Success: both answer `404`: the routes do not exist on that instance.

An environment variable cannot undo it:

```bash
TRIBUTARY_INGEST__ACCEPT_WRITES=true go -C backend run ./cmd/tributary serve --config /tmp/readonly.yaml
```

Success: startup fails with the channel rule naming the setting.

## Nothing to observe

The route table is the observation surface; a request to an absent route is a
404 with the existing JSON error shape.
