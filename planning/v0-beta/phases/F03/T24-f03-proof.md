# T24 — F03 proof

**Status**: Pending
**Feature**: F03
**Origin**: moved from the MVP tree (old F15 T86, the F15 proof) on 2026-12-16
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T23
**Next**: T25
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Proof that the docs site is usable by all three audiences end to end: three tracks with
Reference and Decisions under Technical, the three Archify diagrams live, the learnings
curated into Education, the landing page, tour, glossary, screenshots, feedback page and
split self-hosting runbook published, every internal link resolving, and close-out naming
the diagram refresh rule.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-12 | created | — | Pending | Diagrams, check, and close-out hook proved | |
| 2026-12-16 | numbered | Pending | Pending | assigned T24 | |

## Requirements

- [ ] The sidebar shows the three audience tracks, with Reference and Decisions under
      Technical; a non-technical overview needs no code and a self-hosting path reaches a
      running instance with an ingested corpus.
- [ ] Every `planning/completed/mvp/learnings/` note is represented in Education or
      deliberately listed as omitted; the ordered reading sequence is present.
- [ ] `make erd-check` exits 0 against `docs/diagrams/schema.erd.json`; `make docs` exits
      0 and the built site contains `diagrams/architecture.html`,
      `diagrams/research-job.html`, and `diagrams/schema.html` at the addresses the three
      host pages iframe; the README Mermaid sketch is unchanged and does not embed an
      Archify HTML file.
- [ ] The landing page, "How it works" tour, shared glossary, annotated screenshots,
      beta-tester feedback page, and split self-hosting runbook are published; every
      internal link resolves.
- [ ] `/task-3-complete` and `planning/checklists/definition-of-done.md` contain the
      close-out hook rules; the published HTML was finalized with the update notice
      disabled; the private-term scan is clean and no page names feature/task ids.
- [ ] `make verify-all` green; gaps found while walking the site are fixed here.

## Verification

- `make verify-all` green. Verify does not fetch Archify and does not call a paid API.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Walk each host page's iframe address in the built site, not only the source Markdown.
  A body link that omits `/tributary/` builds clean and 404s on the published site.
