# T17 — Generate the simple-retrieval example question pool

**Status**: Pending
**Feature**: F04
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T16
**Next**: T18
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the suggestion pipeline generates a 100-question example pool for
`simple-retrieval`, drawn from the corpus, stored with the same top-up and
near-duplicate rules as the other methods.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-17 | created | — | Pending | stub from the confirmed F04 intent | |

## Requirements

- [ ] The suggestion `CHECK` constraint allows `simple-retrieval` (new migration
      and store query).
- [ ] A versioned suggestion prompt exists for simple-retrieval and the generator
      reaches 100 questions with the existing top-up and near-duplicate filtering.
- [ ] `GET /v1/research/suggestions` returns the simple-retrieval pool alongside the
      other three.
- [ ] Unit tests with a fake model cover generation, top-up and dedupe; no paid API
      call in any test.
- [ ] `make verify` green.

## Verification

- `make verify` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- `research_suggestions_method` constraint currently lists the three old methods.
