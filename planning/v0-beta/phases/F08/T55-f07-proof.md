# T55 — F08 proof

**Status**: ✅
**Feature**: F08
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T54
**Next**: T90
**Layer**: L8
**Behavior change**: no
**Irreversible**: no
## Description

Path: the beta instance runs publicly with TLS. HTTPS sign-in works with an
admin-created user; a query, a research report and a clarification work against the real
corpus over the tunnel; the session survives an API restart; the backup/verify passes and
a restore into a fresh volume yields a working instance. The VPS API is profiled under
representative load and its memory evidence recorded. Docs describe the split topology
(no alternate home-API path).

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F08 intent | |
| 2026-12-27 | revised | Pending | Pending | add the VPS profiling evidence and the split-topology docs | |
| 2026-12-28 | closed | Pending | ✅ | Proven on the single-host production deployment: public HTTPS sign-in, a corpus query, a research run and a clarification against the real corpus; session survived an API restart; backup verified by a restore into a scratch database. The split topology was then replaced by a single host, and the deployment material left the repository entirely, so the split-topology docs requirement is superseded rather than met. | operator |

## Requirements

- [ ] The HTTPS URL serves the web app, API and auth; sign-in works with an
      admin-created user; a query, a research report and a clarification work against the
      real corpus over the tunnel.
- [ ] Session state survives an API restart; backup/verify passes; a restore into a fresh
      volume produces a working instance.
- [ ] The API profiling surface is flag-enabled and disabled by default, loopback-only or
      bind-restricted (never through public ingress), verified with default-off absence
      and enabled capture checks, and used under representative load to tune the VPS API;
      profile logs contain no secrets or PII.
- [ ] Only the home side runs the scheduled ingest; the tunnel sidecar reconnects and its
      failure is visible.
- [ ] Docs describe the split topology; no page documents the alternate home-API path; no
      corpus specifics or secrets appear in tracked files.
- [ ] `make verify-all` green; gaps found while walking the path are fixed here.

## Verification

- `make verify-all` green.
- Manual proof on the VPS recorded in completion notes (no secrets or corpus specifics).
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Auth configuration changes pause for an explicit human yes.
- The VPS API is the one process whose memory has never been measured under load, and it
  runs on the constrained host; its profile is the evidence behind the caps.
- Required reading before starting F08 and especially database optimization:
  1. [ParadeDB performance tuning overview](https://www.paradedb.com/docs/operate/performance-tuning/overview)
  2. [ParadeDB relevance tuning](https://www.paradedb.com/docs/reference/full-text/relevance-tuning)
  3. [ParadeDB configuration and tuning](https://deepwiki.com/paradedb/paradedb/7.5-configuration-and-tuning)
  4. [ParadeDB faceted search and RAG](https://deepwiki.com/paradedb/sqlalchemy-paradedb/5.3-faceted-search-and-rag)
  5. [ParadeDB indexing and data-modeling strategies](https://medium.com/@firmanbrilian/indexing-and-data-modeling-strategies-in-paradedb-for-scalable-query-performance-ee9cbf022df6)
  6. [RAG parameter tuning](https://dev.to/wonderlab/rag-series-3-tuning-these-4-parameters-to-go-from-it-works-to-it-works-well-2kp6)
