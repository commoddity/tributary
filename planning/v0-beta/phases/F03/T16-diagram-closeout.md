# T16 — Refresh diagrams at feature close-out

**Status**: Pending
**Feature**: F03
**Origin**: moved from the MVP tree (old F15 T85) on 2026-12-16
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T15
**Next**: T17
**Layer**: L1
**Behavior change**: no
**Irreversible**: no

## Description

The last task of a feature re-reads the architecture diagram and the lifecycle
diagram, and fixes one only when the feature made it false. A migration task is
already required, by the schema check's check, to update the ERD. This task writes those two
rules where close-out looks.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-12 | created | — | Pending | Close-out hook and definition of done | |
| 2026-12-16 | numbered | Pending | Pending | assigned T16 | |

## Requirements

- [ ] `.cursor/skills/task-3-complete/SKILL.md` step 5b, on the last task of a
      feature, re-reads the architecture and lifecycle diagrams against the feature
      as a whole. It edits and re-finalizes one only when the feature made it false,
      and it says which ones it left. It does not redraw the ERD.
- [ ] `planning/checklists/definition-of-done.md` says a migration change updates
      `docs/diagrams/schema.erd.json` and `docs/public/diagrams/schema.html` so
      `make erd-check` passes, and that the last task of a feature applies the
      diagram rule.
- [ ] Both texts point at `.cursor/skills/archify-diagrams/SKILL.md` for the paths,
      the pin, and the finalize flags.

## Verification

- The two files contain the rules above. `make verify` green.
- Definition of done: `planning/checklists/definition-of-done.md`, including the
  lines this task adds.

## Notes

- "The feature made it false" is the feature as a whole, judged at its last task,
  not only that task's diff.
- `/build-entire-feature` calls `/task-3-complete`, so it inherits the hook. Do not
  copy the rule into a second skill.
