# F03 proof — diagrams and docs site

**Status**: Pending
**Feature**: F03
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: awaiting stage numbering
**Next**: awaiting stage numbering
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Proof that the three diagrams are on the docs site, the schema check matches the
migrations, the README sketch is untouched, and close-out names the refresh rule.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-12 | created | — | Pending | Diagrams, check, and close-out hook proved | |

## Requirements

- [ ] `make erd-check` exits 0 against `docs/diagrams/schema.erd.json`.
- [ ] `make docs` exits 0, and the built site contains
      `diagrams/architecture.html`, `diagrams/research-job.html`, and
      `diagrams/schema.html` at the addresses the three host pages iframe.
- [ ] The README still has its Mermaid sketch and does not embed an Archify HTML
      file.
- [ ] `/task-3-complete` and `planning/checklists/definition-of-done.md` contain the
      the close-out hook rules.
- [ ] The published HTML was finalized with the update notice disabled.

## Verification

- `make verify` green. Verify does not fetch Archify and does not call a paid API.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Walk each host page's iframe address in the built site, not only the source
  Markdown. A body link that omits `/tributary/` builds clean and 404s on the
  published site.
