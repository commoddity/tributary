# T53 — Run the scheduled ingest on the home backend only

**Status**: Pending
**Feature**: F08
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T115
**Next**: T54
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no
## Description

Path: the home side runs `tributary-cli import sync` on a schedule to keep the DB fresh,
unattended, with the import source as the only fetch-egress process. The VPS schedules
no import, and `tributary serve` keeps its no-fetch property and no exec path to the
importer. The CLI already holds an exclusive OS lock on its state directory, so the
schedule needs supervision and logging, not a second locking layer.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F08 intent | |
| 2026-12-27 | revised | Pending | Pending | the CLI's existing run lock is the run lock | |

## Requirements

- [ ] Only the home side runs the scheduled `tributary-cli import sync`; the VPS runs no
      import schedule.
- [ ] The schedule is unattended, holds the CLI's existing exclusive run lock so two runs
      cannot interleave, and logs each run's outcome with counts and duration.
- [ ] The import source remains the only fetch-egress process and `tributary serve` keeps
      its no-fetch property.
- [ ] The API has no network egress or exec path to the importer.
- [ ] Tests cover the run-lock and schedule behaviour with fakes; `make verify` green.

## Verification

- `make verify` green; the scheduled run is verified manually on the home stack.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `local-stack.mdc` and `ingest.mdc`; never touch other projects' containers.
- The CLI side already has the cron/every support and the state lock; this task is the
  supervised schedule around it.
- Required reading before starting F08 and especially database optimization:
  1. [ParadeDB performance tuning overview](https://www.paradedb.com/docs/operate/performance-tuning/overview)
  2. [ParadeDB relevance tuning](https://www.paradedb.com/docs/reference/full-text/relevance-tuning)
  3. [ParadeDB configuration and tuning](https://deepwiki.com/paradedb/paradedb/7.5-configuration-and-tuning)
  4. [ParadeDB faceted search and RAG](https://deepwiki.com/paradedb/sqlalchemy-paradedb/5.3-faceted-search-and-rag)
  5. [ParadeDB indexing and data-modeling strategies](https://medium.com/@firmanbrilian/indexing-and-data-modeling-strategies-in-paradedb-for-scalable-query-performance-ee9cbf022df6)
  6. [RAG parameter tuning](https://dev.to/wonderlab/rag-series-3-tuning-these-4-parameters-to-go-from-it-works-to-it-works-well-2kp6)
