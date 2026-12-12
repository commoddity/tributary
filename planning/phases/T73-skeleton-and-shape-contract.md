# T73 — Skeleton and method shape both bind the writer

**Status**: Pending
**Feature**: F12
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T72
**Next**: T74
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the report answers the plan the reader approved. Two contracts arrive here, and
they are one task because they meet in one function.

- **The skeleton is a contract.** The writer is sent the concepts and relations and must
  answer them; the reviewer flags a report that ignores one, naming it; a gap sends the job
  back to harvest.
- **The method shapes the report.** `compare-sources` organises its sections by work,
  `build-a-timeline` orders them by the plan's declared period sequence, and
  `literature-review` keeps the current sub-question shape.

Both are checked in the same place — `assemble` in `backend/research`'s writer, before
`SaveReport` — and both are scored by the same rubric machinery. Shipping them apart means
two writer-prompt versions, two reviewer changes, two eval runs and two rubric edits for one
contract.

**The order conflict this resolves.** The old F15 said the reader's sub-question order
becomes section order; the old F11 said a `compare-sources` report's sections are per work.
Both were written without the other in view. The rule that satisfies both: **the method
constrains the section set, the reader orders within it.** Concretely — works under
`compare-sources`, periods in the plan's declared sequence under `build-a-timeline`, the
reader's sub-question order under `literature-review`.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-06 | created | — | Pending | Method-shaped reports, from the F11 intent | |
| 2026-12-12 | created | — | Pending | Skeleton as contract, from the F15 intent | |
| 2026-12-12 | merged | Pending | Pending | One task: both contracts bind the writer, checked in one place, scored by one rubric | |

## Requirements

- [ ] The writer prompt receives the plan's concepts and relations, and the writer must answer
      the skeleton rather than only the sub-questions.
- [ ] The reviewer flags a report that ignores a relation or a concept the plan declared, in
      the same way it flags an unsupported claim, and names the concept or relation it missed.
      A gap sends the job back to harvest.
- [ ] `compare-sources` gains a per-work section shape: each named work gets a section stating
      its position on the shared claim, cited like any other claim.
- [ ] A `compare-sources` draft organised per sub-question instead is repaired once and then
      rejected. The check is a set comparison between the plan's named works and the draft's
      declared section works, not a guess at heading text.
- [ ] `build-a-timeline` orders formulations by the plan's declared period sequence, and a
      draft that states two periods as one claim is repaired once and then rejected. Not a date
      parse: a period is whatever the source states.
- [ ] The method constrains the section set; the reader orders within it. Under
      `literature-review` the reader's sub-question order is the section order, unchanged.
- [ ] Both shapes carry the same citation contract: every claim resolves to a verified passage,
      and a per-work section with no evidence is dropped rather than printed empty.
- [ ] `researchDimensions` gains a skeleton-coverage dimension with the same rubric machinery as
      the other report-level dimensions; no parallel harness. Its enum and question text are in
      scope; a control set proving it can fail is F17's, and this task must say so rather than
      print an unvalidated number.
- [ ] `literature-review` output is unchanged, proved by a fixture comparison.

## Verification

- `make verify-all` green.
- A fixture question under `compare-sources` produces per-work sections; the same question under
  `literature-review` produces the current shape; under `build-a-timeline` the sections follow
  the plan's period order. The test asserts structure, not wording.
- A report ignoring a declared relation fails coverage, proven non-vacuous by disabling the
  check and watching it pass.
- The repair-once-then-reject paths have their own tests, each proved non-vacuous the same way.

## Notes

- The repair-then-reject posture is `write.go`'s existing `ErrNoInlineCitations` pattern
  (`write.go:241`). Reuse it rather than inventing a second retry scheme.
- `assemble` (`write.go:388`) already drops a section whose blocks are all empty, which is the
  "no evidence, no section" rule. Both shape checks belong beside it, before `SaveReport`, so a
  rejected draft never reaches the store.
- Prefer code over the reviewer for the structural checks: a model counting works is the same
  class of check as a model counting citations, which this codebase already refuses to trust.
  The reviewer's job here is the skeleton's *argument*, not its arithmetic.
- `research_review.prompt` receives no method today. If the reviewer needs the skeleton, this
  task widens it; if coverage is code, it stays as it is.

## Reality notes

- `writeDraft.Sections` (`write.go:26`) is a field per section: `sub_question_id`, `title`,
  `paragraphs`, `evidence`. A declared `work` and a declared `period` are two more optional
  fields on that struct and its loose twin, `looseDraft` (`write.go:49`) — both must change or
  the tolerant parse silently drops them.
- `report.Section.ID` is the sub-question id today (`write.go:410`) and is not rendered. It is
  the natural place for a section's work or period identity, which keeps every renderer and the
  compile merge untouched.
- The judge renderer (`backend/evals/reportanswer.go:41`) writes `## <title>` per section, so a
  shape assertion in an eval run is readable from the same string a reader sees.
- `docs/src/content/docs/concepts/research.md:105` states that a report has "one section per
  sub-question". A shaped report makes that sentence method-dependent, so the page changes in
  the same commit as the shape (`docs.mdc`) — including what `literature-review` still produces.

## Size note

Three things land here: the skeleton reaching the writer, the skeleton checked by the reviewer,
and the method-shaped section sets. They share one seam — `assemble` and the prompt that feeds
it — so the second and third are cheaper than the first. If this proves too large at plan time,
the timeline order is the piece to split off: it is the only one that adds a new draft field
(`period`) rather than reusing `work`.
