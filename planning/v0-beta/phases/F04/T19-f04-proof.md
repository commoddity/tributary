# T19 — F04 proof

**Status**: Pending
**Feature**: F04
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T18
**Next**: T20
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: Simple Retrieval is proved end to end on the real corpus: an answer with
Books/Articles lists, verified citations, work links, a follow-up round, and the
example pool, with all checks green.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-17 | created | — | Pending | stub from the confirmed F04 intent | |

## Requirements

- [ ] A live simple-retrieval session on the home corpus returns Books and/or
      Articles lists with explanations, links and verified citations.
- [ ] A follow-up in the same session runs another round successfully.
- [ ] The example-question pool for simple-retrieval is generated and offered in the
      UI.
- [ ] The setup panel shows no "Include specific sources" control.
- [ ] `make verify-all` green.

## Verification

- `make verify-all` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Manual proof uses the home stack with a confirmed cost cap.
