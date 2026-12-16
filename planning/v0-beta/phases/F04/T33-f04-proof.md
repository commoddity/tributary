# T33 — F04 proof

**Status**: Pending
**Feature**: F04
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T32
**Next**: T34
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: a full research-quality pass runs the three methods on the production-sized home
corpus under a confirmed cost cap, produces a review report, and one approved finding is
fixed with a test through the skill. This also closes the MVP F18 caveat: the three live
runs were never recorded.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F04 intent | |

## Requirements

- [ ] One full pass covers `literature-review`, `compare-sources`, and
      `build-a-timeline` against the private question set with an explicit cost cap
      confirmed by a human yes.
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
