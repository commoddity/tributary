# T107 — Measure the uncensored DeepSeek hop under a cost cap

**Status**: Pending
**Feature**: F14
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T105
**Next**: T108
**Layer**: L6
**Behavior change**: no
**Irreversible**: yes

## Description

Path: before uncensored DeepSeek joins the live chain, a capped measurement
shows whether it can carry a refused research call. The hop must answer
prompts DeepSeek refused, return planner JSON, and emit `[n]` markers the
verifier keeps, on the judge and the writer. The measurement also records
whether one model id accepts the thinking flags Tributary already sends,
and which published cache price is the sheet.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-27 | created | — | Pending | stub from the confirmed F14 intent | |

## Requirements

- [ ] Pause for an explicit human cost cap before any paid call. Tests and
      CI use fakes only.
- [ ] Open the OpenUncensored model and price pages in this session.
      Record the model ids, input/output/cache rates, and whether thinking
      can be turned off on one id.
- [ ] The measurement set includes prompts DeepSeek refused and neutral
      planner, judge and writer calls. Private questions stay under
      gitignored eval paths. Tracked notes use neutral wording only.
- [ ] Pass bar: the hop answers the refused prompts, returns planner JSON,
      and emits `[n]` markers the verifier keeps, on the judge and the
      writer.
- [ ] Record measured token cost at the corrected T105 formula, beside
      DeepSeek peak, DeepSeek off-peak and Llama for the same calls.
- [ ] If the hop fails the bar, T108 does not add it to the chain. The
      failure is written in this task file.
- [ ] If one id cannot turn thinking off, this task records that and T108
      uses two ids.

## Verification

- Measurement notes live in this task file: cap, model ids, pass/fail
  against the bar, and the corrected cost of the measured calls.
- `make verify` green; no paid call ran in tests.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Adding the instance OpenUncensored key is a secrets change: pause for
  an explicit human yes.
- Do not put the hop on `tributary.template.yaml` in this task. That
  belongs to T108 after the bar is met.
- Follow `private-material.mdc` and `evals.mdc`.
