# T111 — Recommend a pricing model from measured bills

**Status**: Pending
**Feature**: F14
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T106, T110
**Next**: T112
**Layer**: L6
**Behavior change**: no
**Irreversible**: yes

## Description

Path: the operator reads a pricing recommendation grounded in corrected
per-method turn costs. After the bill is true and the admin view can show
it, F14 remeasures simple-retrieval, literature-review, compare-sources
and timeline turns, plus a clarification, at off-peak and notes the peak
multiple. The recommendation chooses subscription, usage, or hybrid, and
says what one credit or one included turn would have to cover. No payment
rail is built.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-27 | created | — | Pending | stub from the confirmed F14 intent | |

## Requirements

- [ ] Pause for an explicit human cost cap before any paid remeasure.
- [ ] Remeasure at least one corrected turn of each shipped research
      method, and one clarification, using the T105 bill. Record
      off-peak cost, the peak multiple, token split, and whether the
      turn used fallback.
- [ ] Compare those figures with the 21–23 Dec ranges recorded in the
      F14 intent, and say how much of the gap is the old double count.
- [ ] Write the recommendation in this task file: subscription, usage,
      or hybrid; method-weighted credits if hybrid; what the default
      monthly cap and job budget imply for one user at one literature
      review a day.
- [ ] The recommendation uses the admin per-user view as the operator
      surface that would support the chosen model. It does not add
      checkout, invoices or a new limit type.
- [ ] Private run artefacts stay under gitignored eval paths. Tracked
      notes use neutral wording and the measured dollar figures only.

## Verification

- This task file holds the remeasured table and the recommendation.
- `make verify` green; no paid call ran in tests.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- The earlier hybrid-plus-credits sketch is a hypothesis to test
  against the corrected bills.
- F13 book-study is out of scope until that method ships; say so if
  it is still unbuilt at remeasure time.
- Eval judge cost stays an operator line, separate from the reader's
  turn cost.
