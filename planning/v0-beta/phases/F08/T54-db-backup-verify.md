# T54 — Back up and non-destructively verify the home databases

**Status**: Pending
**Feature**: F08
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T53
**Next**: T55
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no
## Description

Path: both home databases are protected by a local backup-and-verify system. A daily
`pg_dump` of the corpus database and the auth database goes to a gitignored local
directory (never pushed), keeping 7 daily plus 4 weekly backups with retention cleanup,
bundled with the auth master key without which the auth dump is unreadable. A
non-destructive verify restores the dumps into a throwaway ParadeDB container, runs
COUNT/smoke queries and destroys it; status file and log are updated and a failed verify
exits non-zero.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F08 intent | |
| 2026-12-27 | revised | Pending | Pending | cover both databases and the auth master key; extend the existing tool | |

## Requirements

- [ ] A daily `pg_dump` of both home databases writes to a gitignored local directory,
      keeps 7 daily plus 4 weekly backups, and cleans up past retention.
- [ ] The backup bundle carries the auth master key, and the documentation states that a
      database dump without it cannot be restored into a working auth server.
- [ ] A non-destructive verify restores the dumps into a throwaway ParadeDB container,
      runs COUNT/smoke queries, destroys it, updates the status file and log, and exits
      non-zero on failure.
- [ ] The restore into a fresh volume is documented and produces a working instance.
- [ ] Tests cover the backup/retention/verify configuration, including a non-destructive
      verify against a throwaway container; no upload to GitHub and no notification
      system.
- [ ] `make verify` green; backups never write to tracked paths or push anything.

## Verification

- `make verify` green; a backup and verify pass is run manually and its restore into a
  fresh volume checked.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Never delete the `tributary-prod-db` volume or the legacy `docker/compose/data/`
  directory; use a throwaway container for verification.
- The existing local backup tool already dumps, verifies into a throwaway container and
  prunes; this task adds the second database target and the master key to the bundle
  rather than building a second implementation.
- Required reading before starting F08 and especially database optimization:
  1. [ParadeDB performance tuning overview](https://www.paradedb.com/docs/operate/performance-tuning/overview)
  2. [ParadeDB relevance tuning](https://www.paradedb.com/docs/reference/full-text/relevance-tuning)
  3. [ParadeDB configuration and tuning](https://deepwiki.com/paradedb/paradedb/7.5-configuration-and-tuning)
  4. [ParadeDB faceted search and RAG](https://deepwiki.com/paradedb/sqlalchemy-paradedb/5.3-faceted-search-and-rag)
  5. [ParadeDB indexing and data-modeling strategies](https://medium.com/@firmanbrilian/indexing-and-data-modeling-strategies-in-paradedb-for-scalable-query-performance-ee9cbf022df6)
  6. [RAG parameter tuning](https://dev.to/wonderlab/rag-series-3-tuning-these-4-parameters-to-go-from-it-works-to-it-works-well-2kp6)
