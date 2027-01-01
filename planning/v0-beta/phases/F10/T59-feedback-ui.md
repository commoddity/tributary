# T59 — Beta-feedback UI in the report dock and citation popover

**Status**: Pending
**Feature**: F10
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T58
**Next**: T60
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no
## Description

Path: a beta tester with the flag on and the permission sees red destructive
beta-feedback controls. The report dock collects the report survey and an explicit
**Done** action freezes the snapshot and opens citation review; the citation popover
collects good/bad, an optional note and a required bad category. Submitted feedback is
read-only.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-18 | created | — | Pending | stub from the confirmed F10 intent | |

## Requirements

- [ ] The controls appear only when `beta.feedback` is on and the user holds
      `beta:feedback`, and use the same red destructive styling as the DEBUG button.
- [ ] In beta test mode the UI shows a short, explicit "Beta test" banner naming the
      current step (harvest review → report rating → Done) and a clearly labelled Beta
      feedback block on the post-harvest coverage card (`ResearchCoveragePanel.vue`)
      explaining what the card shows and what the tester should write: a quick verdict
      per sub-question (ok / thin or wrong / missing) plus one free-text box for what
      the counts miss (a thin sub-question, a commentary cast as the opposing side, a
      false pair, a missing sub-question). Submitting records the checkpoint feedback,
      then continues to writing or to the stop-and-edit plan action.
- [ ] The report dock collects the survey fields (usefulness, citation trust, would use
      again, conclusion quality, one free-text field) and shows an explicit **Done**
      action that freezes the snapshot and opens citation review before final submit.
- [ ] The citation popover collects good/bad, an optional note in both directions, and a
      required category chosen from the versioned lookup when bad, with free text for
      `other`.
- [ ] A frozen done state that is not submitted can be discarded; a submitted response
      renders read-only.
- [ ] Component tests cover flag/permission visibility, the done-to-survey flow,
      citation rating validation and the read-only submitted state; `make verify` green.

## Verification

- `make verify` green; browser/component test for the report dock and citation popover.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `vue.mdc` and `security.mdc`; keep client fetches relative `/v1` and reuse the
  existing citation popover and runtime capability pattern.
