# T51 — Persist sessions in Postgres

**Status**: Pending
**Feature**: F08
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T50
**Next**: T52
**Layer**: L4
**Behavior change**: yes
**Irreversible**: no
## Description

Path: a signed-in reader's session survives an API restart. Sessions move from the API's
memory to a table in the Postgres instance, with the refresh token sealed by the
existing AES-256-GCM keyring rather than stored in plaintext, and the browser still
holding only an opaque cookie. The VPS API keeps a read-through cache invalidated on
refresh and sign-out; the home API does not cache.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F08 intent | |
| 2026-12-27 | revised | Pending | Pending | add the sealed refresh token and the cache scope | |

## Requirements

- [ ] Session state is stored in Postgres behind the existing opaque cookie; tokens are
      never sent to the browser.
- [ ] The refresh token is sealed at rest with the configured encryption key, and a
      rotated token replaces the stored one in the same write.
- [ ] A read-through cache sits in front of the store behind a setting that is off by
      default, and it is invalidated on refresh and on sign-out, so a signed-out browser
      stops working immediately.
- [ ] A session survives an API restart and a signed-out session is deleted.
- [ ] The refresh-token-at-rest decision is recorded.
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
- The home API serves no browser traffic, so the cache belongs only to the side that
  does; enabling it everywhere would put a cross-process staleness question where none
  exists.
- Required reading before starting F08 and especially database optimization:
  1. [ParadeDB performance tuning overview](https://www.paradedb.com/docs/operate/performance-tuning/overview)
  2. [ParadeDB relevance tuning](https://www.paradedb.com/docs/reference/full-text/relevance-tuning)
  3. [ParadeDB configuration and tuning](https://deepwiki.com/paradedb/paradedb/7.5-configuration-and-tuning)
  4. [ParadeDB faceted search and RAG](https://deepwiki.com/paradedb/sqlalchemy-paradedb/5.3-faceted-search-and-rag)
  5. [ParadeDB indexing and data-modeling strategies](https://medium.com/@firmanbrilian/indexing-and-data-modeling-strategies-in-paradedb-for-scalable-query-performance-ee9cbf022df6)
  6. [RAG parameter tuning](https://dev.to/wonderlab/rag-series-3-tuning-these-4-parameters-to-go-from-it-works-to-it-works-well-2kp6)
