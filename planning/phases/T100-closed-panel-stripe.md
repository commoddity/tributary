# T100 — A closed panel is a stripe

**Status**: Done
**Feature**: F18
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T99
**Next**: —
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-14 | created | — | Pending | Closing the examples left a full-width bar over a narrow column, and the two lower rules crossed the bubble row | |
| 2026-12-14 | completed | Pending | Done | The panel narrows with its height, the header loses its border when shut, and all three rules bound the content column | |

## Description

Path: a reader puts the examples away → what remains is one stripe as wide as the prompt box,
aligned with the copy and the rules above it.

Closed, the panel kept its open width: a band 1120px across above a prompt box 672px wide, with the
feathered rule between them also 1120px. The stripe read as the screen's own edge rather than as
part of the column the reader types in.

## Requirements

- [x] All three feathered rules measure the prompt box's own width, not the bubble row's.
- [x] A closed panel narrows to that same measure.
- [x] The narrowing animates with the height, so the two states are one element rather than a swap.
- [x] The header's bottom border is transparent while closed: a visible one drew a darker line
      across the foot of the closed stripe.
- [x] The body's padding goes to zero with the height: border-box height 0 still pays for padding,
      so `pt-2` alone survived the collapse as a band under the stripe.
- [x] The panel keeps its own border and corner in both states, so the stripe reads as the same
      kind of box the reader types in; only the divider inside it goes transparent while closed.
- [x] The section remembers being put away, so a reload does not reopen it.
- [x] The prompt rule carries no margin of its own: the panel's gap spaces it evenly.

## Verification

- `make verify-all` green, 16 e2e specs.
- Measured in the browser: the open panel is 1120px, the closed panel 672px, and the width passes
  through ten distinct values (1035 → 922 → 844 → 786 → 744 → 713 → 692 → 679 → 673 → 672), so the
  change is animated rather than swapped.
- Every rule and the closed panel measure 672px, matching the prompt box exactly.
- `NewResearchSession.test.ts` pins the closed panel's `max-w-2xl`, the animation class, the
  transparent border, and all three rules against the prompt area's measure.

## Files Modified

- `frontend/src/components/NewResearchSession.vue` — the panel's width transition, the header
  border, the body padding, and the two rules
- `frontend/src/components/NewResearchSession.test.ts` — three assertions added, the rule test
  widened from one rule to all three

## Notes

**Animating `max-width` is what lets one element hold both states.** The alternative — rendering two
different panels — would swap one for the other and the reader would see a jump at the swap. With
`max-w` on the transition and the same element kept, the width eases alongside the height already
being animated, so a single click reads as one motion.

The divider between the header and the bubbles had to go for the closed stripe to be clean, and it
failed in the way a removed border always does: taking it out of the layout would have changed the
stripe's height by a pixel, so it stays in the box and turns transparent instead. The panel's own
outer border is kept in both states, because it is what makes the stripe read as the same kind of
box the reader types in.

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Narrow a closed panel to the prompt box's column. | `e051fc7` |
| S2 | Name the slice in the task's own record. | `d0b01e8` |
| S3 | Paint the whole stripe one colour when the panel is shut. | `e83f464` |
| S4 | Remember whether the examples were put away. | `51fd6ac` |
| S5 | Space the prompt rule evenly above and below. | `d34a4c1` |
| S6 | Match the panel's border and corner to the prompt box. | `0093b4e` |
| S7 | Keep the stripe's own border in both states. | `78d4099` |
| S8 | Name every slice the stripe work added. | `79795da` |
| S9 | Describe the stripe a closed panel leaves. | `97cbab5` |

S3 arrived because the header's border was not the only edge: the panel's own border stayed
coloured along the stripe, so both borders now go transparent together and the surface moves to
the header. S4 and S5 came from using the closed panel: reopening the page undid the reader's
choice, and the prompt rule's `mt-2` left the two spaces it divides unequal.
