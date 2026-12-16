# T25 — Measure eval cost as a bill

**Status**: Pending
**Feature**: F04
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T24
**Next**: T26
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Path: an eval run's cost is what it actually spent, not a bound. The runner records the
real cost of the answer and judge calls so the report states the bill and the cost cap
stops on actual spend.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F04 intent | |

## Requirements

- [ ] Eval cost is measured as a bill from the recorded usage, not a bound.
- [ ] The report states actual cost and the cap stops on actual spend.
- [ ] Unit tests cover pricing the bill with a fake chain; no paid call in any test.
- [ ] `make verify` green.

## Verification

- `make verify` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Absorbed from `FUTURE.md` (old F08). Extend `tributary-cli eval` and the existing
  runner; do not rebuild the harness.
