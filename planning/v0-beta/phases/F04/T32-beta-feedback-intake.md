# T32 — Add the beta-tester feedback intake template

**Status**: Pending
**Feature**: F04
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T31
**Next**: T33
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a beta tester's free-form report enters the same intake as the automated loop. A
tracked markdown template (paired with the F03 docs feedback page) maps free-form tester
reports into the finding list shape the research-quality report produces.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F04 intent | |

## Requirements

- [ ] A tracked markdown beta-tester feedback template exists and matches the F03 docs
      feedback page's description.
- [ ] A tester report maps into the same finding list the automated loop produces, with
      fields for the method/question, failing check, cited evidence and the tester's
      words.
- [ ] The template stays neutral and generic; no private material or corpus specifics.
- [ ] Tests or a parser/validator prove a filled template maps to the finding shape;
      `make verify` green.

## Verification

- `make verify` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- `private-material.mdc`: the template is tracked and generic; tester reports carrying
  corpus text live under gitignored/private paths.
