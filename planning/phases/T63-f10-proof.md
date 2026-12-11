# T63 — F10 proof

**Status**: Pending
**Feature**: F10
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T62
**Next**: T64
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: report → clarification → cited answer, and report → research further → new
report. This task proves the whole of F10 end to end on the local stack with the
sample corpus and scripted models, and re-checks the F10 quality bar. It comes last
because it needs the panel and the clarification (T60), research further (T61) and
the aiming controls (T62) in place.

Web search is F16 and is not proved here.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-06 | created | — | Pending | stub from the F10 intent | |
| 2026-12-11 | revised | Pending | Pending | Web leg moved to F16; paths narrowed to the two follow-up actions | |

## Requirements

- [ ] Success 1: after a report, both actions are visible and the typed question reaches the
      selected one.
- [ ] Success 2: a clarification answers from the report's evidence with chips that resolve to
      stored quotes, and creates no research job.
- [ ] Success 3: a clarification that the report's works cannot answer abstains rather than
      answering from model knowledge.
- [ ] Success 4: research further starts a new job in the same thread with no checkpoint,
      inheriting method and sources, and its report lands as a new turn.
- [ ] Success 5: the still-open rows are tickable and capped, and a focus work switches the action.
- [ ] Success 6: "Start a new question" opens a new conversation without losing the report's thread.
- [ ] The measured failure: the definitional question is answered as a clarification, and no
      seven-sub-question plan is drafted.
- [ ] Quality bar: the two-action path tests, the single-work scope exception test, the citation
      verification and the abstention test are all present and green.
- [ ] Gaps found while walking the path are fixed here rather than deferred.

## Verification

- `make verify-all` green.
- The two paths are walked by automated tests with fake or scripted models and real retrieval.

## Notes

- The proof needs the report a job wrote, so its fixture includes a finished job with evidence and
  a stored report. A unit test that fabricates a payload does not prove this path.
