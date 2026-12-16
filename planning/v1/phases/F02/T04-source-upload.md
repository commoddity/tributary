# T04 — Source upload

**Status**: Pending
**Feature**: F02
**Origin**: moved from the MVP tree (old F16) on 2026-12-16
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T03
**Next**: T05
**Layer**: L4
**Behavior change**: yes
**Irreversible**: no

## Description

The task that makes a file or a URL reach the corpus from the UI, which means settling
the one constraint the whole feature is shaped by: **the server never fetches**. That
rule is in `ingest.mdc`, `corpus-import.mdc`, the F06 intent and `planning/FUTURE.md`, and it
exists because the server's empty SSRF surface is worth more than a simpler deployment.

This task records the decision and builds the path that respects it.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-06 | created | — | Pending | from the F12 intent, now F16 | |

## Requirements

- [ ] Record the decision: which process holds egress for a UI-initiated ingest, and why.
      The rejected alternatives and the reason are written here before any code.
- [ ] A file upload endpoint accepts `multipart/form-data` with a size ceiling and a
      content-type allowlist (EPUB, PDF). It streams to a temporary path rather than
      buffering the body; the API's 16 KiB body cap does not apply to it.
- [ ] Extraction reuses F06's adapters through their existing interface. Nothing extracts
      a second way.
- [ ] A PDF with no text layer is refused with a message naming the file, rather than
      imported empty.
- [ ] A URL ingest follows the recorded decision. If egress belongs to the importer, the
      server enqueues and does not dial; the endpoint returns a run id the UI can poll.
- [ ] An ingest run reports the stages a reader can act on: Extracting, Chunking,
      Embedding N of M, Done or Failed with a reason.
- [ ] A duplicate upload is reported as unchanged, by the same fingerprint F06 already
      computes.
- [ ] Tests: wrong content type, oversized body, PDF with no text, unexpected HTML for a
      book, and duplicate. Plus a test asserting the server makes no outbound request on
      a URL ingest.
- [ ] Fixtures are local, small, and generated where possible. No test contacts the open
      web.

## Verification

- `make verify-all` green.
- The no-fetch test fails if the server dials: it stubs egress and asserts it was never
  called, then asserts the importer path was.

## Notes

- `backend/corpus/fetch.go` already holds the SSRF guards and a 64 MiB body cap. If the
  decision is to reuse them in a separate process, reuse rather than reimplement.
- The upload ceiling is a config key, not a constant: an operator importing scanned
  books has a different appetite from one importing articles.
