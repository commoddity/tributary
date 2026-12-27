# T106 — Record corrected research cost on jobs, debug dumps and eval reports

**Status**: Pending
**Feature**: F14
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T105
**Next**: T107
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: an operator opening a debug dump or an eval report can read the same
corrected turn cost the ledger stored. The dump and the report show
`cost_usd` per job and, when a trace exists, per stage, with uncached input,
cached input, visible output, reasoning, rewrite counts and review counts.
A simple-retrieval job still reports a turn cost when `trace` is null.
Status-line calls that spend money are either on the job bill or named as
an excluded line. Embeddings and rerank stay off the user monthly cap and
appear as a separate operator line when those calls are priced.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-27 | created | — | Pending | stub from the confirmed F14 intent | |

## Requirements

- [ ] Debug bundle jobs carry corrected `spend_usd` plus the token split
      (uncached input, cached input, output, reasoning) and rewrite/review
      counts. Per-stage cost is present when the job wrote a trace.
- [ ] A simple-retrieval bundle with a null trace still reports the job
      turn cost from the ledger.
- [ ] Eval `report.json` `total_cost_usd` and the markdown `Cost:` line
      equal the sum of recorded research and judge bills. A research-quality
      comparison report prints that same figure, not `$0.0000`.
- [ ] Status-line and other utility calls that spend money are included in
      the job or user bill, or the dump names them as an excluded operator
      line. The chosen path is recorded in this task's close-out.
- [ ] When embedding or rerank calls are priced, the dump and eval report
      show them as an operator line that does not enter the user monthly
      cap.
- [ ] Tests cover a traced literature-review job, a simple-retrieval job
      with a null trace, and an eval report whose printed cost matches the
      recorded spend.

## Verification

- `make verify` green; a fixture eval report fails if markdown cost is
  `$0.0000` while recorded spend is positive.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `evals.mdc` and `harness.mdc`. F10 T65 may later copy these
  fields into beta telemetry; this task does not create those tables.
- No paid eval run is required to land the instrument. A live remeasure
  waits for T111 and an explicit cost cap.
