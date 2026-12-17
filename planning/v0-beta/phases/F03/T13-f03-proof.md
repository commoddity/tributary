# T13 — F03 proof

**Status**: Done
**Feature**: F03
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T12
**Next**: T14
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: home stack up → query, research report and clarification against the real corpus
→ persistence, ingest re-run and backup/restore checked. This proves F03 end to end and
confirms the scratch dev path is unchanged.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F03 intent | |
| 2026-12-17 | completed | Pending | Done | live proof on the home stack completed with F03 PR #70 | |

## Requirements

- [x] A query, a research report and a clarification work against the real corpus on
      the home stack, with sign-in working for an admin-created user.
- [x] Persistence across container restart is verified; a documented backup and restore
      into a fresh volume yields a working instance.
- [x] A corpus ingest re-run via `tributary-cli` reports unchanged.
- [x] `make dev-up`, `make verify` and integration tests remain unchanged on the scratch
      DB; privacy scan is clean (no corpus specifics in tracked files).
- [x] `make verify-all` green.
- [x] Gaps found while walking the path are fixed here rather than deferred.

## Verification

- `make verify-all` green.
- Manual proof on the home stack recorded in completion notes (no corpus specifics).
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Never run integration tests against `tributary-prod-db` unless explicitly configured;
  the local Compose DB remains the test target.
