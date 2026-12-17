# T45 — Run the scheduled ingest on the home backend only

**Status**: Pending
**Feature**: F07
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T44
**Next**: T46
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
| 2026-12-16 | created | — | Pending | stub from the confirmed F07 intent | |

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
