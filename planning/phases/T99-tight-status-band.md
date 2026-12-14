# T99 — The running status takes only the room it needs

**Status**: Done
**Feature**: F18
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T98
**Next**: T100
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-14 | created | — | Pending | The running status reserved two lines on each text row, so one short line left a wide gap above the composer | |
| 2026-12-14 | completed | Pending | Done | Every row clamped to one line, which fixes the height without reserving space | |

## Description

Path: a job starts → the status band appears above the composer → it holds the same height
whatever question it names, without leaving a gap under a one-line label.

The band reserved `min-h-[2.5rem]` on the label row and again on the detail box. Each held a
single line of text, so the block stood 112px tall with 44px of that empty. The reservation was
there to stop the composer moving when a longer sub-question arrived.

## Requirements

- [x] The label row is one clamped line, with the whole label in its title.
- [x] The detail line is one clamped line, with the whole question in its title.
- [x] The block's height does not change when the detail text grows.
- [x] A failed or cancelled job keeps its full sentence: the clamp is for a running job only.

## Verification

- `make verify-all` green, 7 status-band specs.
- `status-band.spec.ts` "the block holds no reserved empty space" fails at **112px** when the
  reservations are put back, and passes at **68px** without them.
- Measured in the browser: the three rows are 19px, 16px and 17px with 8px and 4px gaps, and
  each box's ink fills it exactly.

## Files Modified

- `frontend/src/components/ResearchStatus.vue` — the clamp on both text rows
- `frontend/src/components/ResearchStatus.test.ts` — the reservations replaced by clamp assertions
- `frontend/e2e/status-band.spec.ts` — the whole-block height proof

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Clamp the running status to one line a row. | `0def5b6` |
| S2 | Record the clamp rule and describe what ships. | `ccbcc1e` |

## Notes

**A reserved box and a clamped line solve the same problem, and only one of them is free.** The
reservation bought a fixed height by paying for two lines whether or not they were used; a clamp
gets the same fixed height by making the text unable to need a second line. The detail is a
sub-question the reader can hover for in full, so nothing is lost that a two-line box was showing
— and the block loses 44px in the case that happens most.

The reservations were also protecting the wrong edge. The composer dock is bottom-anchored, so
the textarea measured at the same `top` (777px) both with and without the reservations; what
moved was the block's own top edge and the dock's outer height. The reader saw a gap, not a
shifting control.

The label was `line-clamp-2` and the detail `line-clamp-2` with a two-line box; both are one line
now, and each carries its whole text in a `title` so the clamped part is still reachable. A failed
job is not clamped at all: that sentence is the one line a reader must be able to read to the end.
