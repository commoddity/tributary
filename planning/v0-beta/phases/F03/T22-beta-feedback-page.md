# T22 — Publish the beta-tester feedback page

**Status**: Pending
**Feature**: F03
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T21
**Next**: T23
**Layer**: L7
**Behavior change**: no
**Irreversible**: no

## Description

Path: a beta tester with feedback finds the feedback channel and template on the docs
site. The page describes the channel and links the tracked beta-tester feedback template
that maps free-form reports into the same finding list the F04 review report uses.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F03 intent | |

## Requirements

- [ ] A beta-tester feedback page describes the feedback channel and template.
- [ ] The page and the tracked template describe the same feedback shape the F04 finding
      list uses.
- [ ] The page names no feature or task ids and the private-term scan is clean.
- [ ] `make docs` builds and internal links resolve.

## Verification

- `make verify` and `make docs` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- The template itself is created in F04; this task publishes the tester-facing page that
  describes it. Keep the two in step.
