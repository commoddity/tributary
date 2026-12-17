# T14 — Reorganize the docs site into three audience tracks

**Status**: Pending
**Feature**: F04
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T13
**Next**: T15
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a reader lands on the docs site and finds a path for their audience. The Starlight
sidebar is reorganized into three explicit tracks (working titles: Non-technical,
Technical, Education), with Reference and Decisions under Technical. Track titles are
decided during the build.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F04 intent | |

## Requirements

- [ ] The sidebar has three explicit tracks; Reference and Decisions sit under Technical.
- [ ] Existing pages move without broken internal links; the docs build still succeeds
      and every internal link resolves.
- [ ] The Education track exists as a home for the curated learnings that T20 fills.
- [ ] `make docs` exits 0 and the built site shows the three-track sidebar.
- [ ] The private-term scan is clean and no page names feature or task ids.

## Verification

- `make verify` and `make docs` green; link check clean.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `docs.mdc` and `astro.mdc`; docs stay neutral and generic
  (`private-material.mdc`).
