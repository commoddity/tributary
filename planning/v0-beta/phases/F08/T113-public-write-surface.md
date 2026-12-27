# T113 — Refuse the public write surface

**Status**: Pending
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
