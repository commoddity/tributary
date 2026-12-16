# T97 — Background generation is charged, not free

**Status**: Done
**Feature**: F18
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T96
**Next**: T98
**Layer**: L4
**Behavior change**: yes
**Irreversible**: no

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-14 | created | — | Pending | Found while generating T96's pools: the refresher called the model outside the limiter | |
| 2026-12-14 | planned | Pending | Planned | One wrapper on the generation model; the reservation table must admit a third kind | |
| 2026-12-14 | completed | Planned | Done | S1 wires the meter; S2 and S3 carry the compare pool's prompt quality, recorded here because the commit subjects are fixed | |

## Description

The startup refresher writes the example pools by calling the model directly. T96 made that
three calls per corpus change instead of one, and none of them reserved against the instance cap:
`monthly_cap_usd` is documented as the limit on every model call, and the settings row said so
while a background path quietly spent past it.

## Requirements

- [x] A generation call reserves against the cap before it runs and settles what it cost after.
- [x] A refused reservation reaches no model and leaves the pool for the next pass.
- [x] A failed call releases its reservation instead of leaving it outstanding.
- [x] Generation bills a `utility` subject, so it never consumes a reader's daily count.
- [x] A test proves the pool's own construction wires the meter, not only that the meter works.

## Verification

- `make verify-all` green.
- Breaking the wiring fails `TestSuggestionGeneratorIsMeteredWhenALimiterIsWired`.

## Definition of done

[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md)

## Notes

Requested by the operator after the T96 close-out reported the unmetered path. Generation for the
two new pools waits on this task, so the run that writes them is itself metered.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-14
**Codebase snapshot:** `4dca1a1` (T96 closed)
**Feature:** F18
**Behavior change:** yes
**Irreversible:** no

### Binding decisions

1. **The meter is a wrapper on the generation model in `backend/stack`, not a hook inside
   `research`.** The domain package keeps one `Model` port; metering is a wiring concern and
   belongs where the limiter is already in hand.
2. **A third reservation kind, `utility`.** The ledger already allowed a `utility` event, and its
   daily count reads `kind = 'quick'` only, so a utility row is capped and never counted against
   a person. The reservation table's CHECK needed the same third value.
3. **A subject of `system:suggestions`.** Background work has no reader behind it, and an empty
   subject would make the monthly spend query's ownerless branch ambiguous.

### Steps

1. `00023_utility_reservations.sql` widens the reservation CHECK. → verify: the migration applies
   and `make erd-check` stays clean.
2. `stack/suggestion_meter.go` reserves, calls, settles, and releases on failure. → verify: five
   unit tests green, and the wiring test fails when `suggestionGenerator` returns unmetered.

### Commit subjects

1. `F18 T97 S1 Charge background generation against the instance cap.`

### Out of scope

- Metering any other background path.
- A per-subject cap for system work.

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Charge background generation against the instance cap. | `b54bd1f` |
| S2 | Vary a comparison's opening and refuse a title holding and. | `3a3ec92` |
| S3 | Correct the count of shapes the prompt shows. | `0889208` |

S2 and S3 carry the compare pool's prompt quality, not metering: they were written under this
task's numbering before the pool work had its own place, and they are recorded here rather than
renumbered because the commit subjects are fixed.
