# T06 — F02 proof

**Status**: Pending
**Feature**: F02
**Origin**: moved from the MVP tree (old F16) on 2026-12-16
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T05
**Next**: —
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: a checkpoint says a work is missing, the reader adds it as a file, it becomes
searchable, they stage it into the plan, and a research run cites it — with no shell
command anywhere in the path, and with proof the server still does not fetch.

This is the end-to-end proof of the reading path the product has been missing since
F07: the system knows exactly which work it needs and can now accept it.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-06 | created | — | Pending | from the F12 intent, now F16 | |

## Requirements

- [ ] Success 1: a file uploaded from the checkpoint is extracted, chunked and embedded, and
      `/v1/search` finds it. `TestUIIngestPath`.
- [ ] Success 2: the work appears in the Sources search with no page reload, and can be staged
      into the plan.
- [ ] Success 3: a research run on that plan cites the newly added work.
- [ ] Success 4: a failed upload reports its item and reason, and the panel remains usable.
- [ ] Success 5: a duplicate upload is reported as unchanged, not duplicated.
- [ ] Success 6: the server makes no outbound request for a URL ingest; the recorded decision's
      process does the fetching, and a test asserts both halves.
- [ ] Quality bar: every rejection path has a test (content type, size, no text layer, HTML
      where a book was expected, duplicate); extraction fixtures are local; the private-term
      scan is clean.
- [ ] Gaps found while walking the path are fixed here rather than deferred.

## Verification

- `make verify-all` green.
- The browser spec is the proof, not a unit test: it walks the path a reader walks.

## Notes

- `planning/v1/intents/F02.md`'s open questions must all be settled by the time this task
  closes: the provider attribution for an uploaded file, the permission a reader needs, the
  progress source, and whether an EPUB's chapters are one work or several.
