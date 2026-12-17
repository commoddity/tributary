# T30 — F05 proof

**Status**: Pending
**Feature**: F05
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T29
**Next**: T31
**Layer**: L8
**Behavior change**: no
**Irreversible**: no
## Description

Path: a full research-quality pass runs the methods (including `simple-retrieval`
once F04 lands) on the production-sized home corpus under a confirmed cost cap,
produces a review report from the example-question pool, and one approved finding is
fixed with a test through the skill. This also closes the MVP F18 caveat: the three live
runs were never recorded.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F05 intent | |

## Requirements

- [ ] One full pass covers `literature-review`, `compare-sources`, `build-a-timeline`,
      and `simple-retrieval` (once F04 lands) with questions from the example-question
      pool under an explicit cost cap confirmed by a human yes.
- [ ] The report records each question's exact text, pool id and method and supports
      re-running the same question to compare before/after improvement.
- [ ] The review report lists failing checks, unsupported or uncited claims,
      inconsistencies, shape/coverage errors, and unanswered sub-questions or works;
      it lives under the gitignored output path.
- [ ] One approved finding is fixed with a test through the skill, with human approval
      as the only middle step; no fix is applied automatically.
- [ ] A beta-tester feedback report maps into the same finding list shape.
- [ ] No test, lint or CI step calls a paid API; the private-term scan is clean; gaps
      found while walking the path are fixed here.
- [ ] `make verify-all` green.

## Verification

- `make verify-all` green.
- The paid pass runs only with an explicit human yes and a confirmed cap; its result is
  recorded in completion notes without private material.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Absorbed from `FUTURE.md`: the F18 close-out caveat (three live runs never recorded)
  is exercised here rather than waiting for a separate debug pass.
