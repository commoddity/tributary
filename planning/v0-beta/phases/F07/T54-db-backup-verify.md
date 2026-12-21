# T54 — Back up and non-destructively verify the home database

**Status**: Pending
**Feature**: F07
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T53
**Next**: T55
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no
## Description

Path: the home database is protected by a local backup-and-verify system. A daily
`pg_dump` of `tributary-prod-db` goes to a gitignored local directory (never pushed),
keeping 7 daily plus 4 weekly backups with retention cleanup; a non-destructive verify
restores the dump into a throwaway ParadeDB container, runs COUNT/smoke queries and
destroys it; status file and log are updated and a failed verify exits non-zero.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F07 intent | |

## Requirements

- [ ] A daily `pg_dump` of `tributary-prod-db` writes to a gitignored local directory,
      keeps 7 daily plus 4 weekly backups, and cleans up past retention.
- [ ] A non-destructive verify restores the dump into a throwaway ParadeDB container,
      runs COUNT/smoke queries, destroys it, updates the status file and log, and exits
      non-zero on failure.
- [ ] The restore into a fresh volume is documented and produces a working instance.
- [ ] Tests cover the backup/retention/verify scripts, including a non-destructive verify
      against a throwaway container; no upload to GitHub and no notification system.
- [ ] `make verify` green; backups never write to tracked paths or push anything.

## Verification

- `make verify` green; a backup and verify pass is run manually and its restore into a
  fresh volume checked.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Never delete the `tributary-prod-db` volume or the legacy `docker/compose/data/`
  directory; use a throwaway container for verification.
- Follow `local-stack.mdc` and `database.mdc`; the backup directory stays gitignored
  and is never pushed. `pg_dump` runs against the live database without stopping it;
  restore verification uses a fresh throwaway container so production is untouched.
- Required reading before starting F07 and especially database optimization:
  1. [ParadeDB performance tuning overview](https://www.paradedb.com/docs/operate/performance-tuning/overview)
  2. [ParadeDB relevance tuning](https://www.paradedb.com/docs/reference/full-text/relevance-tuning)
  3. [ParadeDB configuration and tuning](https://deepwiki.com/paradedb/paradedb/7.5-configuration-and-tuning)
  4. [ParadeDB faceted search and RAG](https://deepwiki.com/paradedb/sqlalchemy-paradedb/5.3-faceted-search-and-rag)
  5. [ParadeDB indexing and data-modeling strategies](https://medium.com/@firmanbrilian/indexing-and-data-modeling-strategies-in-paradedb-for-scalable-query-performance-ee9cbf022df6)
  6. [RAG parameter tuning](https://dev.to/wonderlab/rag-series-3-tuning-these-4-parameters-to-go-from-it-works-to-it-works-well-2kp6)
