# T16 — Run a follow-up round in the same session

**Status**: Pending
**Feature**: F04
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T15
**Next**: T17
**Layer**: L4
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a follow-up question in a `simple-retrieval` session runs another round of the
same retrieval, judge and answer flow, using the prior query and kept works as
context.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-17 | created | — | Pending | stub from the confirmed F04 intent | |

## Requirements

- [ ] A follow-up in the same session re-runs the simple-retrieval flow without a
      plan card or review loop.
- [ ] The follow-up round receives the prior query and kept works/citations as
      context.
- [ ] The conversation thread records each answer as its own turn.
- [ ] Unit/integration tests with fake models cover the follow-up context; no paid
      API call in any test.
- [ ] `make verify` green.

## Verification

- `make verify` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Part of the new F04 Simple Retrieval feature.
