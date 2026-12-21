# T51 — Persist sessions in Postgres

**Status**: Pending
**Feature**: F06
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T50
**Next**: T52
**Layer**: L4
**Behavior change**: yes
**Irreversible**: no
## Description

Path: a signed-in reader's session survives an API restart. Sessions move from the
in-memory store to Postgres (opaque cookie, tokens never sent to the browser), and the
refresh-token-at-rest decision is recorded.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F06 intent | |

## Requirements

- [ ] Session state is stored in Postgres behind the existing opaque cookie; tokens are
      never sent to the browser.
- [ ] A session survives an API restart and a signed-out session is deleted.
- [ ] The refresh-token-at-rest decision is recorded (an ADR or decision note).
- [ ] Tests cover create/get/refresh/delete and survival across a restart; `make verify`
      and `make test-integration` green.

## Verification

- `make verify` and `make test-integration` green.
- Manual: session survives an API restart on the VPS.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `pkce.mdc`, `security.mdc` and `database.mdc`; edit migrations/queries then
  `make sqlc` and commit both.
- The in-memory store (`backend/websession/store.go`) is the interface the Postgres
  store replaces; keep the cookie opaque and never send tokens to the browser.
- Tests cover create/get/refresh/delete and survival across an API restart; the
  integration suite runs against the local Compose database only.
- Required reading before starting F06 and especially database optimization:
  1. [ParadeDB performance tuning overview](https://www.paradedb.com/docs/operate/performance-tuning/overview)
  2. [ParadeDB relevance tuning](https://www.paradedb.com/docs/reference/full-text/relevance-tuning)
  3. [ParadeDB configuration and tuning](https://deepwiki.com/paradedb/paradedb/7.5-configuration-and-tuning)
  4. [ParadeDB faceted search and RAG](https://deepwiki.com/paradedb/sqlalchemy-paradedb/5.3-faceted-search-and-rag)
  5. [ParadeDB indexing and data-modeling strategies](https://medium.com/@firmanbrilian/indexing-and-data-modeling-strategies-in-paradedb-for-scalable-query-performance-ee9cbf022df6)
  6. [RAG parameter tuning](https://dev.to/wonderlab/rag-series-3-tuning-these-4-parameters-to-go-from-it-works-to-it-works-well-2kp6)
