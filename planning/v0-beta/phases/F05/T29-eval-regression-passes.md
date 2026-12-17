# T29 — Run scheduled regression passes a person starts with a cap

**Status**: Pending
**Feature**: F05
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T28
**Next**: T30
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a person starts a regression pass under an explicit cost cap on demand. Scheduled
regression runs are started manually with a cap and never call a paid API from tests,
lint or CI.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F05 intent | |

## Requirements

- [ ] A regression pass can be started by a person with an explicit cost cap.
- [ ] The regression entry point reports its cost and completion; it never runs in
  test, lint or CI, and makes no paid call without an explicit human yes.
- [ ] Unit tests cover the regression path with fakes; no paid call in any test.
- [ ] `make verify` green.

## Verification

- `make verify` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Absorbed from `FUTURE.md` (old F08: scheduled regression runs).
