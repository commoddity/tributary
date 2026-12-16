# T28 — Produce public-set results locally with a gold-document warning

**Status**: Pending
**Feature**: F04
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T27
**Next**: T29
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the public eval set runs locally even when the gold documents are absent, with a
warning that names the missing gold rather than a silent zero or refusal.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F04 intent | |

## Requirements

- [ ] Public-set results can be produced locally when gold documents are absent, with a
      warning naming the missing gold documents.
- [ ] The warning is distinct from a scoring zero and does not silently pass or fail a
      metric.
- [ ] Unit tests cover the absent-gold path with fakes; no paid call in any test.
- [ ] `make verify` green.

## Verification

- `make verify` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Absorbed from `FUTURE.md` (old F08: local public-set execution and gold-document
  warning).
