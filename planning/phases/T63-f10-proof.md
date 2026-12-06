# T63 — F10 proof

**Status**: Pending
**Feature**: F10
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T62
**Next**: —
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: report → clarification → cited answer, report → research further → new report,
and a report with web sources. This task proves the whole of F10 end to end on the
local stack with the sample corpus and scripted models, and re-checks the F10 quality
bar. It comes last because it needs the schema (T60), the web leg (T61) and both
follow-up actions (T62) in place.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-06 | created | — | Pending | stub from the F10 intent | |

## Requirements

- [ ] Success 1: after a report, both actions are visible and the typed question reaches the
      selected one. `TestFollowUpActions`.
- [ ] Success 2: a clarification answers from the report's evidence with chips that resolve
      to stored quotes, and creates no research job.
- [ ] Success 3: a clarification that the report's works cannot answer abstains rather than
      answering from model knowledge.
- [ ] Success 4: research further starts a new job in the same thread with no checkpoint,
      inheriting method and sources, and its report lands as a new turn.
- [ ] Success 5: with web search enabled, web findings appear in a separate section whose
      citations each carry a URL and a quote present in the stored page content.
- [ ] Success 6: with web search enabled but the provider failing, the report says the web
      leg was unavailable and does not present corpus-only findings as complete.
- [ ] Success 7: web spend is recorded against the job budget, per call.
- [ ] Quality bar: the schema integration test, the fake-server client tests, the quote
      verification and the two-action path tests are all present and green.
- [ ] Gaps found while walking the path are fixed here rather than deferred.
- [ ] Optional operator step: one real web-search run with an explicit cap. Not run unless the
      operator asks; it needs a key and a paid call.

## Verification

- `make verify-all` green.
- The three paths are walked by automated tests with fake or scripted models and real
  retrieval; the web leg uses a fake HTTP server, not the real endpoint.
