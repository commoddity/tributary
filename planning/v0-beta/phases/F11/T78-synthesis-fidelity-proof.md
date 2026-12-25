# T78 — Synthesis fidelity evals and read-view/export proof

**Status**: Pending
**Feature**: F11
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T77
**Next**: —
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: evals prove the model-synthesized combined report stays true to the sources and
findings and does not rewrite what the reader saw in chat, and the read view/export of
the synthesized report is proven end to end.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-21 | created | — | Pending | stub from the confirmed F06/F11 intent | |

## Requirements

- [ ] An eval plan and criteria prove synthesis fidelity: covers every finding/section
      and citation, stays true to sources, does not rewrite chat findings, and handles
      missing/unavailable data; manual evals carry an explicit cost cap.
- [ ] End-to-end proof of the synthesized report read view and print/PDF/Markdown/EPUB
      export; deterministic compile path remains available and tested.
- [ ] Cost and limit accounting are verified against the usage ledger; no paid API in
      tests or CI.
- [ ] `make verify-all` green; docs/OpenAPI updated for the panel, synthesis and
      deterministic compile options.

## Verification

- `make verify-all` green; manual synthesis eval run under a confirmed cost cap; read
  view and exports checked.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Captured from the synthesis/right-panel half of the report-export idea; closes F11.
