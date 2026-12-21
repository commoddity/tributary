# T53 — Run the scheduled ingest on the home backend only

**Status**: Pending
**Feature**: F06
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T52
**Next**: T54
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no
## Description

Path: the home-server backend runs `tributary-cli import sync` on a schedule to keep
the DB fresh, unattended, with the import source (`src`) as the only fetch-egress
process. The VPS schedules no import, and `tributary serve` keeps its no-fetch
property and no exec path to the importer.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F06 intent | |

## Requirements

- [ ] Only the home-server backend runs the scheduled `tributary-cli import sync`;
      the VPS runs no import schedule.
- [ ] The schedule is unattended with a run lock and logs its outcome; `src` remains
      the only fetch-egress process and `tributary serve` keeps its no-fetch property.
- [ ] The API has no network egress or exec path to the importer.
- [ ] Tests cover the schedule/run-lock behavior with fakes; `make verify` green.

## Verification

- `make verify` green; the scheduled run is verified manually on the home stack.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `local-stack.mdc` and `ingest.mdc`; never touch other projects' containers.
- The CLI side has the cron/every support; this task is the stack-managed schedule.
- Keep the schedule offline/egress-free except for the import source, hold a run lock
  so overlapping runs cannot interleave, log each run's outcome, and leave the VPS
  with no import schedule.
- Required reading before starting F06 and especially database optimization:
  1. [ParadeDB performance tuning overview](https://www.paradedb.com/docs/operate/performance-tuning/overview)
  2. [ParadeDB relevance tuning](https://www.paradedb.com/docs/reference/full-text/relevance-tuning)
  3. [ParadeDB configuration and tuning](https://deepwiki.com/paradedb/paradedb/7.5-configuration-and-tuning)
  4. [ParadeDB faceted search and RAG](https://deepwiki.com/paradedb/sqlalchemy-paradedb/5.3-faceted-search-and-rag)
  5. [ParadeDB indexing and data-modeling strategies](https://medium.com/@firmanbrilian/indexing-and-data-modeling-strategies-in-paradedb-for-scalable-query-performance-ee9cbf022df6)
  6. [RAG parameter tuning](https://dev.to/wonderlab/rag-series-3-tuning-these-4-parameters-to-go-from-it-works-to-it-works-well-2kp6)
