# T30 — Isolate the sense-accuracy construct

**Status**: Pending
**Feature**: F05
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T29
**Next**: T31
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a sense-accuracy score measures only whether contested terms keep the sense the
cited work gives them, not some other construct. The check and its rubric isolate the
sense construct so the dimension does not double-count another dimension.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F05 intent | |

## Requirements

- [ ] Sense accuracy isolates its construct in the rubric and judge checks.
- [ ] Unit tests show a sense-task response is scored on sense only, not on unrelated
  dimensions.
- [ ] No paid call in any test; `make verify` green.

## Verification

- `make verify` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Absorbed from `FUTURE.md` (old F08: sense accuracy construct isolation).
