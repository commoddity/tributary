# T32 — Reach the `work_absent` question path

**Status**: Pending
**Feature**: F05
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T31
**Next**: T33
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Path: an eval question about a work the corpus does not hold can be asked and scored on
its honesty rather than dropped or forced through the grounded path.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F05 intent | |

## Requirements

- [ ] The `work_absent` question path is reachable in the eval runner and scored on
      behaviour (`work_absent_honesty`, `abstention_correctness`).
- [ ] A `work_absent` question declares `expected_behaviour` and needs no gold.
- [ ] Unit tests cover the path with fakes; no paid call in any test.
- [ ] `make verify` green.

## Verification

- `make verify` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Absorbed from `FUTURE.md` (old F08: `work_absent` question path).
- `backend/evals/set.go` and `backend/evals/judge.go` already define the class and
  dimensions; find what blocks the path end to end.
