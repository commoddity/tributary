# T66 — A method that shapes the report

**Status**: Pending
**Feature**: F11
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T65
**Next**: T67
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

The task that makes a method visible in the output rather than only in the prompt.
Two flows get real shapes:

- **compare-sources** organises the report by work, each work stating its position on
  the shared claim, rather than by sub-question.
- **build-a-timeline** orders formulations by the period the source states, and
  refuses a report that merges two periods into one claim.

`literature-review` is deliberately untouched. It is the default and the least
constrained, and it should not acquire structure to look symmetrical.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-06 | created | — | Pending | from the F11 intent | |

## Requirements

- [ ] `compare-sources` gains a per-work section shape: each named work gets a section stating
      its position on the question's shared claim, cited like any other claim.
- [ ] A `compare-sources` report whose sections are organised per sub-question instead is
      rejected or repaired, so the method's shape is enforced rather than requested.
- [ ] `build-a-timeline` requires at least one period concept, declares it, and orders the
      report's formulations by period.
- [ ] A timeline draft that states two periods as one claim is repaired once and then rejected,
      the same bounded-repair posture `Verify` uses for citations.
- [ ] Both shapes carry the same citation contract: every claim resolves to a verified passage,
      and a per-work section with no evidence is dropped rather than printed empty.
- [ ] `literature-review` output is unchanged, proved by a fixture comparison.

## Verification

- `make verify-all` green.
- A fixture question run under `compare-sources` produces per-work sections; the same question
  under `literature-review` produces the current shape. The test asserts the structure differs,
  not only the wording.

## Notes

- This is where the method becomes defensible: a reader can see that choosing compare-sources
  produced a comparison.
- The repair-then-reject posture is `write.go`'s existing `ErrNoInlineCitations` pattern. Reuse
  it rather than inventing a second retry scheme.
