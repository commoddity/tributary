# T05 — Ingest from the checkpoint

**Status**: Pending
**Feature**: F02
**Origin**: moved from the MVP tree (old F16) on 2026-12-16
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T04
**Next**: T06
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a checkpoint says a work is missing, the reader adds it, the work appears in
Sources, and the plan can read it.

The UI offers ingest exactly where the gap was discovered. An admin screen is where an
operator goes when they already know what to import; the plan checkpoint is where a
reader discovers they need to.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-06 | created | — | Pending | from the F12 intent, now F16 | |

## Requirements

- [ ] The "not in this library" note in `ResearchPlanCard.vue` gains an affordance to add
      the missing work, opening the add-source flow with that title pre-filled.
- [ ] The add-source flow in `ResearchModifyPlan.vue` accepts a file drop or picker and a
      URL, in the same place it currently offers title search.
- [ ] Progress is shown while an ingest runs: the stage and, for embedding, the count.
      A reader must be able to tell working from stalled.
- [ ] A failure names the item and the reason inline, and the rest of the panel still works.
- [ ] On success the work is searchable immediately from the Sources search, with no
      reload of the page.
- [ ] A reader without `ingest:write` sees the affordance disabled with a reason rather
      than a failed request.
- [ ] The panel states what happens to the file: it is added to this instance's library and
      becomes citable.

## Verification

- `make verify` green, plus the live browser spec.
- A Playwright spec uploads a fixture EPUB from the checkpoint, waits for it to become
  searchable, stages it into the plan, and asserts the plan's sources list contains it.

## Notes

- The upload is one work at a time, because the reader is adding the work a checkpoint
  told them about. `tributary-import` remains the batch path.
- Do not put a raw `<input type=file>` in the composer's flow and call it done: the
  reader needs to know the difference between "added to the library" and "added to the
  plan", and they are two steps.
