# T20 — Publish a shared glossary

**Status**: Pending
**Feature**: F03
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T19
**Next**: T21
**Layer**: L7
**Behavior change**: no
**Irreversible**: no

## Description

Path: a reader meets a term like passage, citation, method or skeleton and finds one
shared definition linked from every track instead of three divergent explanations.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F03 intent | |

## Requirements

- [ ] A shared glossary defines the product and system terms used across the three
      tracks.
- [ ] The glossary is linked from the tracks so terms resolve in one place.
- [ ] Definitions stay neutral and generic; no corpus names or private terms; no feature
      or task ids.
- [ ] `make docs` builds and internal links resolve.

## Verification

- `make verify` and `make docs` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `docs.mdc` and `private-material.mdc`.
