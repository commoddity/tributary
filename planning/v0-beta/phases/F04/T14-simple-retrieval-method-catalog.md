# T14 — Add the simple-retrieval method and its skill document

**Status**: Pending
**Feature**: F04
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T13
**Next**: T15
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Path: `simple-retrieval` exists as a fourth research method in the catalog, with a
versioned skill document and its own requirement/scope metadata, without adding any
plan or review step to its flow.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-17 | created | — | Pending | stub from the confirmed F04 intent | |

## Requirements

- [ ] `simple-retrieval` is a shipped method in the method catalog and listed in
      `GET /v1/research/methods` with a description and when-to-use sentence.
- [ ] Its skill document declares no plan requirement and no works/date controls
      (it honors kinds and `news_mode` only).
- [ ] The method is recognized by the method-shape and suggestion plumbing without
      changing the existing three methods' behaviour.
- [ ] Unit tests for catalog loading and method summary; no paid API call in any test.
- [ ] `make verify` green.

## Verification

- `make verify` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Part of the new F04 Simple Retrieval feature; see `planning/v0-beta/intents/F04.md`.
