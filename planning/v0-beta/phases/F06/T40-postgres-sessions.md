# T40 — Persist sessions in Postgres

**Status**: Pending
**Feature**: F06
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T39
**Next**: T41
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
  `make sqlc`.
- The in-memory store (`backend/websession/store.go`) is the interface the Postgres
  store replaces; keep the cookie opaque.
