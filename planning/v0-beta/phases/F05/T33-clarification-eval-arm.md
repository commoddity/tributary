# T33 — Add the clarification eval arm

**Status**: Pending
**Feature**: F05
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T32
**Next**: T34
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the clarification answerer is evaluated alongside research reports, so a
follow-up question's cited answer is measured by the same instrument.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F05 intent | |

## Requirements

- [ ] A clarification eval arm exists for grounded short answers scored against the
      clarification rubric.
- [ ] Unit tests cover the arm with fakes; no paid call in any test.
- [ ] The arm reports its cost and shares the runner's explicit cap.
- [ ] `make verify` green.

## Verification

- `make verify` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Absorbed from `FUTURE.md` (old F10: clarification eval arm).
- `backend/evals/run.go` already runs grounded answers (`ModeGrounded`); this task makes
  the clarification arm reachable and reportable.
