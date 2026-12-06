# T65 — Per-stage method instructions

**Status**: Pending
**Feature**: F11
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T64
**Next**: T66
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

A method stops being one body paragraph pasted into three prompts and becomes three
sections: what the planner should do, what the harvest should look for, and how the
writer should arrange the result.

Today `compare-sources`'s body says "name the sources and the claim each one is being
asked about before searching" — planning advice — and also "do not put a later
commentary in the earlier author's mouth", which is a writing instruction. The
harvest receives both, and neither tells it what to search for.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-06 | created | — | Pending | from the F11 intent | |

## Requirements

- [ ] Method documents gain `plan`, `harvest` and `write` sections in place of the single body.
- [ ] A method that supplies only a body still loads, and its body is used everywhere, so an
      operator's existing files do not break.
- [ ] `DraftPlan` receives only the planning section; `harvest` only the harvest section;
      `Write` only the writing section.
- [ ] Tests prove each section reaches its own stage's prompt and not the others'. Asserting a
      section exists in the file is not enough.
- [ ] The three shipped methods are rewritten with all three sections, and each harvest section
      says what to look for rather than how to write.

## Verification

- `make verify` green.
- A test with a method whose three sections are distinct strings asserts each prompt contains
  its own and neither of the other two.

## Notes

- This is the change most likely to improve report quality per unit of work: the harvest has
  been reading writing advice since F07.
- `harness.mdc` requires an eval run for a prompt change. The three shipped methods are the
  prompts here, so F11's proof task carries the comparison.
