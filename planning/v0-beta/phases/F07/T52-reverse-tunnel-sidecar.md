# T52 — Run the reverse SSH tunnel as a Compose sidecar

**Status**: Pending
**Feature**: F07
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T51
**Next**: T53
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no
## Description

Path: the VPS reaches the home server's ParadeDB through a persistent reverse SSH
tunnel run as a Compose sidecar container (profile `tunnel`) with a restart policy and
health check. Its failure is visible and it reconnects. Only the DB port is tunnelled;
user HTTP does not cross the tunnel.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F07 intent | |

## Requirements

- [ ] The reverse SSH tunnel is a Compose sidecar container (profile `tunnel`) with a
      restart policy and health check; a failed tunnel is visible and reconnects.
- [ ] Only the DB port is tunnelled; user HTTP does not cross the tunnel.
- [ ] Both the VPS backend and the home-server backend talk to the same database through
      the tunnel; the home DB volume `tributary-prod-db` is never replaced.
- [ ] The tunnel sidecar does not touch other projects' containers or the shared
      embedding/auth server.
- [ ] Compose/config checks cover the sidecar; `make verify` green.

## Verification

- `make verify` green; the tunnel is brought up and its reconnect verified manually.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `local-stack.mdc`; the tunnel belongs only to F03's home stack, never
  to the local Compose.
- The tunnel must expose only the database port, stay loopback-only on the VPS, and
  surface reconnect failures through its health check and logs. Do not touch other
  projects' containers or the shared embedding/auth server.
- Required reading before starting F07 and especially database optimization:
  1. [ParadeDB performance tuning overview](https://www.paradedb.com/docs/operate/performance-tuning/overview)
  2. [ParadeDB relevance tuning](https://www.paradedb.com/docs/reference/full-text/relevance-tuning)
  3. [ParadeDB configuration and tuning](https://deepwiki.com/paradedb/paradedb/7.5-configuration-and-tuning)
  4. [ParadeDB faceted search and RAG](https://deepwiki.com/paradedb/sqlalchemy-paradedb/5.3-faceted-search-and-rag)
  5. [ParadeDB indexing and data-modeling strategies](https://medium.com/@firmanbrilian/indexing-and-data-modeling-strategies-in-paradedb-for-scalable-query-performance-ee9cbf022df6)
  6. [RAG parameter tuning](https://dev.to/wonderlab/rag-series-3-tuning-these-4-parameters-to-go-from-it-works-to-it-works-well-2kp6)
