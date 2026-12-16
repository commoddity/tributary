# T03 — F01 proof

**Status**: Pending
**Feature**: F01
**Origin**: moved from the MVP tree (old F14) on 2026-12-16
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T02
**Next**: —
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: report with web sources. This task proves the web leg end to end on the local
stack with the sample corpus, scripted models and a fake search endpoint, and
re-checks the F01 quality bar. It comes last because it needs the schema (T01) and
the client and section (T02).

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-06 | created | — | Pending | stub from the F10 intent | |
| 2026-12-11 | moved | Pending | Pending | F10's web proof, now F14 | |

## Requirements

- [ ] Success 1: with web search enabled, web findings appear in a separate section whose
      citations each carry a URL and a quote present in the stored page content.
- [ ] Success 2: with web search enabled but the provider failing, the report says the web
      leg was unavailable and does not present corpus-only findings as complete.
- [ ] Success 3: web spend is recorded against the job budget, per call.
- [ ] Success 4: a corpus-only report is unchanged by this feature, byte for byte.
- [ ] Quality bar: the schema integration test, the fake-server client tests, the quote
      verification and the two-web-row footnote test are all present and green.
- [ ] Gaps found while walking the path are fixed here rather than deferred.
- [ ] Optional operator step: one real web-search run with an explicit cap. Not run unless the
      operator asks; it needs a key and a paid call.

## Verification

- `make verify-all` green.
- The path is walked by automated tests with fake or scripted models, real retrieval and a fake
  search endpoint.
