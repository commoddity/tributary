# T21 — Publish annotated screenshots

**Status**: Pending
**Feature**: F03
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T20
**Next**: T22
**Layer**: L7
**Behavior change**: no
**Irreversible**: no

## Description

Path: a reader sees the product before signing in. Annotated screenshots of chat, inline
citations, the source pane, a research report and the admin screen are published in the
docs site with captions pointing out what each element is.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F03 intent | |

## Requirements

- [ ] Annotated screenshots exist for chat, inline citations, the source pane, a research
      report, and the admin screen.
- [ ] Each screenshot carries annotations/captions naming the element it points at.
- [ ] Screenshots use neutral sample content only; no real corpus text, personal data,
      or secrets; the private-term scan is clean.
- [ ] `make docs` builds and internal links resolve.

## Verification

- `make verify` and `make docs` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Use the sample corpus for screenshots, never the operator's real corpus
  (`private-material.mdc`).
