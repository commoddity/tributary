# T67 — F11 proof

**Status**: Pending
**Feature**: F11
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T66
**Next**: —
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: one question, three methods, three structurally different reports. This task
proves F11 end to end and re-checks its quality bar.

It is also the eval run `harness.mdc` requires: the shipped method documents are the
prompts that changed in T65, and the comparison against `literature-review` is what
shows whether a method earns its place.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-06 | created | — | Pending | from the F11 intent | |

## Requirements

- [ ] Success 1: a plan violating its method's declared requirement is refused at the
      checkpoint with the declared message. `TestMethodRequirements`.
- [ ] Success 2: each of the three stages receives only its own method section.
- [ ] Success 3: the same question under `compare-sources` produces per-work sections, under
      `build-a-timeline` produces period-ordered formulations, and under `literature-review`
      produces today's shape.
- [ ] Success 4: every report's citations resolve to verified passages, under all three methods.
- [ ] Success 5: `literature-review` output is structurally unchanged from F07, so the default
      did not regress.
- [ ] Quality bar: every declared requirement has a refusal test and an acceptance test; the
      per-stage prompts are proved distinct; an unknown requirement kind fails to load.
- [ ] Gaps found while walking the path are fixed here rather than deferred.
- [ ] Optional operator step: a real-provider comparison with an explicit cost cap. Not run
      unless the operator asks; it needs a key and three paid jobs.

## Verification

- `make verify-all` green.
- The three-method comparison is a fixture-based test, not a live call: the scripted model's
  outputs differ per method because the prompts do, and the assertion is on report structure.

## Notes

- `planning/intents/F08.md` owns the measured comparison between methods. This task proves the
  machinery produces different shapes; F08 measures which shape answers better.
