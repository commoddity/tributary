# T46 — Back up and non-destructively verify the home database

**Status**: Pending
**Feature**: F07
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T45
**Next**: T47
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
- Follow `local-stack.mdc` and `database.mdc`.
