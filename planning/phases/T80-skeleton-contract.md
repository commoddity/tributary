# T80 — Skeleton as contract

**Status**: Pending
**Feature**: F15
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T79
**Next**: T81
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the report answers the skeleton. Until this task the concept skeleton is
decoration: the writer is sent the sub-questions, method and glossary, and the
harvester is sent the sub-question, method and terms — the concepts and relations
reach neither. Editing a relation changes a diagram and nothing else.

This task makes the approved skeleton a contract. The writer is told to answer it,
the reviewer checks that it did, and the evaluation gains a dimension for skeleton
coverage.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-11 | created | — | Pending | Writer, reviewer and eval answer the skeleton | |

## Requirements

- [ ] The writer prompt receives the plan's concepts and relations, and the writer must answer the
      skeleton rather than only the sub-questions.
- [ ] The reviewer flags a report that ignores a relation or a concept the plan declared, in the same
      way it flags an unsupported claim, and a gap sends the job back to harvest.
- [ ] The reviewer's finding names the concept or relation, so a reader can see what was missed.
- [ ] `researchDimensions` gains a skeleton-coverage dimension with the same rubric machinery as the
      other report-level dimensions; no parallel harness.
- [ ] The method's requirements and the skeleton are validated together, so a skeleton cannot satisfy
      the method in name and not in structure.
- [ ] The report's provenance or structure makes clear which parts of the skeleton the evidence
      supported and which it did not.

## Verification

- `make verify` green, plus the eval regression that scores the new dimension.
- A test asserts a report ignoring a declared relation fails coverage, and one answering it passes.
- A test asserts the writer prompt contains the skeleton.

## Notes

- This is the task that makes T79's editor worth using. Without it, a relation edit is a diagram
  edit.
- The dimension is added to `researchDimensions`, not to a second rubric, for the same reason
  `evals.mdc` gives for clarification.
