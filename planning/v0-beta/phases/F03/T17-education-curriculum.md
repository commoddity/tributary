# T17 — Curate the MVP learnings into the Education track

**Status**: Pending
**Feature**: F03
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T16
**Next**: T18
**Layer**: L6
**Behavior change**: no
**Irreversible**: no

## Description

Path: a learner studies the system through a curated curriculum. The Education track
presents the RAG and harness curriculum drawn from
`planning/completed/mvp/learnings/`, with an ordered reading sequence and an explicit
omissions list, so every note is represented or deliberately omitted.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F03 intent | |

## Requirements

- [ ] Every note in `planning/completed/mvp/learnings/` is represented in the Education
      track or listed in an explicit omissions list with a reason.
- [ ] An ordered reading sequence is published; the curriculum is curated prose and
      diagrams, not a raw copy of internal notes.
- [ ] No page is a raw copy of an internal note that names private material; the
      private-term scan is clean and no page names feature or task ids.
- [ ] `make docs` builds and every internal link resolves.

## Verification

- `make verify` and `make docs` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `docs.mdc`; the Education track is for learners studying how the system is
  built.
