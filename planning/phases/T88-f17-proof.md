# T88 — F17 proof

**Status**: Pending
**Feature**: F17
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T87
**Next**: —
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: a question scoped before it is asked, and a report that says so. This task proves
F17 end to end on the local stack with scripted models and a fixture corpus that marks one
document as a news outlet and leaves another unmarked. It comes last because it needs the
field (T85), the job's scope (T86) and the panel (T87).

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-11 | created | — | Pending | Scoped question, proved end to end | |

## Requirements

- [ ] Success 1: a default question can cite both the marked and the unmarked document.
- [ ] Success 2: a question with news outlets excluded cites only the unmarked document,
      and the report, Markdown, print page and EPUB each carry the scope sentence saying
      news outlets were excluded.
- [ ] Success 3: a web-only question searches no corpus document, its web query carries the
      job's date bounds, and its report says the library was not searched.
- [ ] Success 4: a request with no kinds and no web search is refused with a reason, and no
      job is created.
- [ ] Success 5: a follow-up on a scoped report keeps the parent's scope and is not offered
      the panel.
- [ ] Quality bar: the search-layer filter test, the import both-ways test, the harvest
      filter assertion and the web-date assertion are present and green.
- [ ] Gaps found while walking the path are fixed here rather than deferred.

## Verification

- `make verify-all` green.
- The path is walked by automated tests with fake or scripted models, the local database
  and a fake search endpoint. No paid call, no request to the open web.
- A docs page and the UI copy agree on all four sentences.

## Notes

- The fixture marks the document through the import JSONL, not by writing the column in
  SQL, so the proof covers the field's whole path.
- An unmarked library is the ordinary case until the provider's export carries the field,
  so one assertion runs with every document unmarked: the job still starts and the report
  still says news outlets were excluded. That is the intended meaning of omitted, not a
  defect.
