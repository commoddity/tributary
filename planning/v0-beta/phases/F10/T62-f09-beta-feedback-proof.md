# T62 — F10 beta-feedback proof

**Status**: Pending
**Feature**: F10
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T67
**Next**: T50
**Layer**: L8
**Behavior change**: no
**Irreversible**: no
## Description

Path: end-to-end proof that a beta tester can rate a report and its citations, freeze a
complete snapshot including follow-ups and debug data, submit once, and the operator can
export a self-contained JSONL bundle the improvement skill critiques. Also proves the
existing F10 peer-calibration path is untouched, automatic beta telemetry (T65), beta
experiments with forced/assigned arms (T66) and the skill's explicit paired A/B mode
(T67).

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-18 | created | — | Pending | stub from the confirmed F10 intent | |

## Requirements

- [ ] Flag-off and missing-`beta:feedback` paths hide the UI and refuse the routes; the
      enabled path shows red beta controls and accepts a submission.
- [ ] Beta test mode walkthrough: in beta mode a research run pauses at the post-harvest
      checkpoint by default and the coverage card shows the beta feedback block; the
      tester submits checkpoint feedback and the report then renders; the report dock
      and citation popover collect the survey and ratings; Done freezes the snapshot;
      the JSONL export carries the checkpoint feedback and the improvement skill can
      read it; nothing changes for a non-beta user when the flag is off.
- [ ] A done snapshot includes follow-up questions and answers, plan, report, citations,
      evidence, revisions, events, trace and debug bundle, with explicit unavailable
      flags when partial.
- [ ] A submitted response is immutable and cannot be resubmitted; a frozen unsubmitted
      state can be discarded.
- [ ] `tributary-cli` exports a valid JSONL bundle and the improvement skill produces a
      critique report on a synthetic fixture, proposing fixes only after approval.
- [ ] With `beta.telemetry` on, a beta-tester research job writes one telemetry
      record automatically with the expected payload and child rows, and it joins to
      the submitted survey/feedback by conversation and job id; flag-off writes
      nothing and the job is unaffected.
- [ ] With `beta.experiments` set, a conversation gets a stable per-conversation arm
      recorded on the job/debug bundle/telemetry and never shown in the tester UI;
      an explicit forced arm override wins and is recorded as forced; an unset
      experiment is a no-op.
- [ ] The research-quality skill's explicit `--ab` paired mode runs both arms on the
      same questions with the same judge prompt, under one confirmed cap, and writes
      a comparison report keeping human preference separate from rubric scores and
      reporting inconclusive below the minimum sample; without the argument the
      skill runs no paired mode.
- [ ] `make verify-all` green; manual walkthrough recorded.
- [ ] Definition of done: `planning/checklists/definition-of-done.md`.

## Verification

- `make verify-all` green; browser/API tests cover the flag and permission paths; manual
  walkthrough covers done → snapshot → submit → export → skill.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Keep the F10 calibrated peer-grading proof (T49) independent and intact.
- Any gap found while walking the path is fixed here rather than deferred.
