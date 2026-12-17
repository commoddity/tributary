# T40 — Publish human-versus-judge agreement and inspect disagreements

**Status**: Pending
**Feature**: F06
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T39
**Next**: T41
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a reader sees whether the automatic judge agrees with people. The report prints
human-versus-judge agreement computed with `CohenKappa`, the docs page presents the
figure as calibrated rather than merely scored, the peer count is recorded, and a
disagreement between a peer and the judge is inspectable (the dimension and the peer's
own words).

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F06 intent | |

## Requirements

- [ ] The report prints human-versus-judge agreement computed with `CohenKappa` and
      records the peer count, documenting two peers as the minimum `CohenKappa` accepts.
- [ ] The docs page presents the figure as calibrated rather than merely scored and
      states how many grades it rests on and the rubric version.
- [ ] A disagreement between a peer and the judge is inspectable: the dimension they
      differed on and the peer's own words for why.
- [ ] A grade against a mismatched rubric version is refused, with the two versions
      named.
- [ ] Tests cover the agreement output, the mismatch refusal, and the disagreement
      record; `make verify` green.

## Verification

- `make verify` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Reuse `CohenKappa` (`backend/evals/`) and the existing report calibration surface;
  keep the docs page in step with the figure.
