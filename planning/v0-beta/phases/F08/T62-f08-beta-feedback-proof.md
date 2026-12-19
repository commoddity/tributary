# T62 — F08 beta-feedback proof

**Status**: Pending
**Feature**: F08
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T61
**Next**: T50
**Layer**: L8
**Behavior change**: no
**Irreversible**: no
## Description

Path: end-to-end proof that a beta tester can rate a report and its citations, freeze a
complete snapshot including follow-ups and debug data, submit once, and the operator can
export a self-contained JSONL bundle the improvement skill critiques. Also proves the
existing F08 peer-calibration path is untouched.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-18 | created | — | Pending | stub from the confirmed F08 intent | |

## Requirements

- [ ] Flag-off and missing-`beta:feedback` paths hide the UI and refuse the routes; the
      enabled path shows red beta controls and accepts a submission.
- [ ] A done snapshot includes follow-up questions and answers, plan, report, citations,
      evidence, revisions, events, trace and debug bundle, with explicit unavailable
      flags when partial.
- [ ] A submitted response is immutable and cannot be resubmitted; a frozen unsubmitted
      state can be discarded.
- [ ] `tributary-cli` exports a valid JSONL bundle and the improvement skill produces a
      critique report on a synthetic fixture, proposing fixes only after approval.
- [ ] `make verify-all` green; manual walkthrough recorded.
- [ ] Definition of done: `planning/checklists/definition-of-done.md`.

## Verification

- `make verify-all` green; browser/API tests cover the flag and permission paths; manual
  walkthrough covers done → snapshot → submit → export → skill.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Keep the F08 calibrated peer-grading proof (T49) independent and intact.
- Any gap found while walking the path is fixed here rather than deferred.
