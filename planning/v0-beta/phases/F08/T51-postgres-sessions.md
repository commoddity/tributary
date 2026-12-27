# T51 — Persist sessions in Postgres

**Status**: Planned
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
| 2026-12-27 | planned | Pending | Planned | execution plan filled on v0b-F08-T51-postgres-sessions | |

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

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-27
**Codebase snapshot:** T50 closed. `backend/websession/store.go` holds sessions in a map behind `Create`, `Get`, `Delete`, `Sweep`, `AccessToken`; `Handlers` takes `Store *Store` (a concrete pointer) and calls those five methods plus `Len` in tests. `backend/database/store` already owns the pool, the sqlc package and a `*keyspkg.Keyring` set by `UseKeyring`, with `Seal`/`Open` used for provider keys. `buildServer(cfg, handler, st, checks, authn)` has the store in scope; `newWebSession(cfg, handler)` does not yet.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F08
**Task:** T51
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Today a restart signs everyone out because sessions live in a map. The deployment needs them in Postgres, with the refresh token sealed at rest by the keyring that already seals provider keys, so a database dump alone cannot mint a token. The browser still holds only the opaque cookie.

The store's five methods are the seam. Introduce a `Backend` interface with exactly those methods, keep the in-memory implementation as the default, add a Postgres implementation in `backend/database/store` (the only package allowed to import sqlc), and put an optional read-through cache in front of it. The cache is a `Settings` field, off by default, so the home API (no browser traffic) pays nothing and the VPS can turn it on.

Key paths: `backend/database/migrations/00041_web_sessions.sql` (new), `backend/database/queries/sessions.sql` (new), `backend/database/sqlc/*` (regenerated), `backend/database/store/sessions.go` (new), `backend/websession/store.go` (interface plus cache), `backend/websession/postgres.go` (new adapter), `backend/cmd/tributary/main.go` (wiring), `docs/src/content/docs/decisions/0036-session-storage.md` (new ADR).

Invariants:
- The cookie stays opaque and no token reaches the browser (`pkce.mdc`, `security.mdc`).
- The keyring is required to store a refresh token; without it the store refuses rather than writing plaintext.
- The 12-hour TTL, the 30-second refresh skew and refresh-token rotation stay exactly as they are; this task changes storage, not policy.
- The cache must be invalidated on `Delete` and on a refresh, or a signed-out browser keeps working until its entry expires.
- `make sqlc` regenerates; never hand-edit `backend/database/sqlc`.

### Steps

1. **S1 — Store sessions in the database, sealed.** Migration `00041` creates `web_sessions(id text primary key, subject text not null, access_token_expires_at timestamptz not null, created_at timestamptz not null default now(), refresh_nonce bytea, refresh_ciphertext bytea)`; queries upsert/get/delete/delete-expired. `backend/database/store/sessions.go` exposes `SaveSession`, `GetSession`, `DeleteSession`, `DeleteExpiredSessions` and seals the refresh token through the keyring. Write the integration test first (`//go:build integration`) proving a session round-trips and that the stored ciphertext is not the plaintext token.
   → verify: `make test-integration` fails before the code exists (compile error counts as the intended failure for a new API) and passes after; `SELECT refresh_ciphertext FROM web_sessions` never equals the token.

2. **S2 — Put the backend behind an interface and add the Postgres implementation.** `websession` gains `Backend` with `Create`, `Get`, `Delete`, `Sweep`, `AccessToken`; `Store` implements it over the map; `websession.NewPostgres(PostgresSettings{Backend, Refresher, Now, Skew, TTL})` implements the same methods over a `SessionStore` interface the database package satisfies. `Handlers` takes the interface.
   → verify: `go -C backend test ./websession` green with the existing tests unchanged in behaviour; a new unit test drives `NewPostgres` against a fake `SessionStore`.

3. **S3 — Add the read-through cache, invalidated on delete and refresh.** A `CacheTTL` setting on `NewPostgres`: a hit serves from memory, a miss reads through, `Delete` evicts, and a refresh writes the new token back before returning. A unit test proves a signed-out session stops working immediately and that a refresh replaces the cached token.
   → verify: the new test fails with `CacheTTL` honoured but no eviction, passes after; `-race` clean.

4. **S4 — Wire it and record the decision.** `newWebSession` takes the database store and the keyring state; when a database is configured and a keyring exists, sessions go to Postgres with the cache enabled only when `web_auth.session_cache_ttl` is set (file-only config, default 0 = off). The ADR records the refresh-token-at-rest decision and the cache's staleness bound.
   → verify: `serve` with no database still uses the memory store and the existing tests pass; `make verify` green.

### Tests to add
- `backend/database/store/sessions_integration_test.go`: round-trip, ciphertext differs from plaintext, expiry sweep, delete.
- `backend/websession/postgres_test.go`: create/get/refresh/delete through a fake backend, cache hit after a read, immediate eviction on delete, refresh replacing the cached token.
- `backend/websession/store_test.go`: unchanged, proving the in-memory path still behaves the same.

### Commit subjects
1. `V0B F08 T51 S1 Store a session's tokens in the database, sealed.`
2. `V0B F08 T51 S2 Put the session store behind a backend interface.`
3. `V0B F08 T51 S3 Cache a session read and evict it on sign-out.`
4. `V0B F08 T51 S4 Wire the session store and record the decision.`

### Verify commands
- `go -C backend test ./websession ./database/store -race`
- `make verify`
- `make test-integration`

### Risks / pitfalls
- `Handlers.Store` is a concrete `*Store` today; changing it to an interface touches the tests that build one directly.
- A refresh that fails must still delete the session, as it does now, or a dead refresh token keeps a browser retrying.
- `Sweep` is called on a ticker in `main.go`; the Postgres implementation should delete by expiry rather than scanning.
- Writing a refresh token without a keyring would put a credential in the clear; refuse instead.

### Pause points
- none (storage change only; the issuer and seed are untouched)

### Out of scope
- Changing the TTL, the skew or the refresh policy.
- A shared cache between two API processes.
- Encrypting the access token, which is short-lived and useless after expiry.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F08 T51 S1 Record the Postgres session plan. | 8e080edb |
| S2 | V0B F08 T51 S2 Store a session's tokens in the database, sealed. | f0fdb852 |
| S3 | V0B F08 T51 S3 Put the session store behind a backend interface. | e224c905 |
| S4 | V0B F08 T51 S4 Wire the session store and record the decision. | 062b6c59 |
| S5 | V0B F08 T51 S5 Record close-out for the Postgres session store. | — |

## Learnings

- A field comment is refused by the comment policy even when it explains a real
  choice; the meaning has to move into the exported type's doc comment (three
  lines) or into the name. `lint-comments.py` prints the exact category, so
  running it on a candidate file before the write is faster than retrying the
  edit.
- `SessionStore` as an interface keeps the handlers ignorant of storage, but the
  `Repository` seam has to live in `websession` and the sqlc-importing adapter in
  `database/store`: a package that imports sqlc outside `store` is a boundary
  failure, and a sentinel declared outside `errors.go` is another.
- Exporting `TRIBUTARY_*` from a shell profile for an integration run leaks into
  `make test` and makes CLI tests fail for an unrelated reason. Clear the
  variables in the same command that sets them.
- `websession` caching is only safe where one process serves browsers: with two
  processes sharing the table, a cache in both needs cross-process invalidation.

## Manual test

Local stack:

```bash
make dev-up
# sign in at http://127.0.0.1:5173/, then:
docker compose -f docker/compose/compose.yaml restart tributary
# reload the browser: still signed in
```

Success: the page reloads into the same conversation instead of the sign-in view.

Prove the refresh token is sealed at rest:

```bash
docker compose -f docker/compose/compose.yaml exec -T db   psql -U tributary -d development -c   "SELECT id, subject, length(refresh_ciphertext) AS sealed_bytes FROM web_sessions;"
```

Success: one row per signed-in browser, and `sealed_bytes` is not zero.

Prove the cache only where it is configured:

```bash
go -C backend test ./websession -run Postgres -v
```

Success: the four cache and refresh tests pass, including
`TestPostgresStoreDropsTheCacheOnSignOut`.

On the edge process, set `web_auth.session_cache_ttl: 30s` in the config file and
confirm a sign-out still lands immediately (the delete evicts the entry).

## Nothing to observe

The session table is the observation surface; the API's existing structured log
records a rejected session.
