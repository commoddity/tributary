# T107 — Measure an uncensored hop under a cost cap

**Status**: Pending
**Feature**: F14
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T105
**Next**: T108
**Layer**: L6
**Behavior change**: no
**Irreversible**: yes

## Description

Path: before an uncensored hop joins the live chain, a capped measurement
shows whether it can carry a refused research call. The hop must answer
prompts DeepSeek refused, return planner JSON, and emit `[n]` markers the
verifier keeps, on the judge and the writer. The measurement runs on
`deepseek-v4.1-flash-uncensored`, the catalogue id F14 names, and records
whether that id accepts the thinking flags Tributary already sends. T125 then
compares it against `glm-5.3-flash-uncensored` and chooses the hop.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-27 | created | — | Pending | stub from the confirmed F14 intent | |
| 2026-12-28 | amended | Pending | Pending | names the catalogue id; key already set; comparison moved to T125 | |

## Requirements

- [ ] Pause for an explicit human cost cap before any paid call. Tests and
      CI use fakes only.
- [ ] Open both uncensored model pages and the price page in this session.
      Record the catalogue ids (`deepseek-v4.1-flash-uncensored`,
      `glm-5.3-flash-uncensored`), input/output/cache rates, context, and whether
      thinking can be turned off on each. Do not conflate
      `deepseek-v4.1-flash-1214-uncensored` with the catalogue id.
- [ ] The measurement set includes prompts DeepSeek refused and neutral
      planner, judge and writer calls. Private questions stay under
      gitignored eval paths. Tracked notes use neutral wording only.
- [ ] Pass bar: the hop answers the refused prompts, returns planner JSON,
      and emits `[n]` markers the verifier keeps, on the judge and the
      writer.
- [ ] Record measured token cost at the corrected T105 formula, beside
      DeepSeek peak and DeepSeek off-peak for the same calls.
- [ ] If the hop fails the bar, T108 does not add it to the chain. The
      failure is written in this task file.
- [ ] If the id cannot turn thinking off, this task records the residual
      thinking and its token cost, and T125 weighs it against the alternative
      model.

## Verification

- Measurement notes live in this task file: cap, model ids, pass/fail
  against the bar, and the corrected cost of the measured calls.
- `make verify` green; no paid call ran in tests.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- The instance OpenUncensored key is already set in the development stack's
  gitignored `.env.dev` (2026-12-28). The new provider egress to
  `api.openuncensored.com` still pauses for an explicit human yes before the
  first live call.
- Do not put the hop on `tributary.template.yaml` in this task. That
  belongs to T108 after the bar is met.
- Follow `private-material.mdc` and `evals.mdc`.
