# T54 — Back up and non-destructively verify the home databases

**Status**: Planned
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
| 2026-12-27 | planned | Pending | Planned | execution plan filled on v0b-F08-T54-db-backup-verify | |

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

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-27
**Codebase snapshot:** T53 closed. The operator runs a working backup tool (`backitup`) from the home stack directory: it dumps a target database, restores it into a throwaway ParadeDB container, runs COUNT/smoke queries, prunes 7 daily + 4 weekly, and writes a status file and log. Its config already names a `tributary` target with required extensions and tables, and carries a comment that `zeroauthy` becomes a second target once auth moved to Postgres. T51 moved sessions into the same instance, and the auth database is the `zeroauthy` one the intent describes.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F08
**Task:** T54
**Behavior change:** yes
**Irreversible:** no

### Context for executor

The backup tool exists and works; what F08 adds is the second database and the fact that the auth dump is unreadable without the master key. A second implementation would be a second thing to get wrong, so the tracked deliverable is the contract: a documented target list, the key in the bundle, and a check that the tracked documentation and the deployment config agree.

Key paths: `docs/src/content/docs/self-hosting/split-deployment.md` (the backup section), `docker/deploy/.env.example` (the auth database URL and the key path it already names), `scripts/test-backup-contract.sh` (new check), `Makefile` (`lint-backup`).

Invariants:
- The dumps go to a gitignored local directory and are never pushed.
- The bundle carries the auth master key; a database dump without it cannot be restored into a working auth server.
- The verify is non-destructive: a throwaway container, never the production volume.
- 7 daily plus 4 weekly, with retention cleanup and a non-zero exit on failure.
- No notification system and no upload.

### Steps

1. **S1 — State the backup contract and check it.** Document both targets (corpus and auth), the key in the bundle, the retention, and the non-destructive verify. `scripts/test-backup-contract.sh` asserts the deployment config names a `zeroauthy` database and the master key path, and that the docs state the key requirement.
   → verify: the check fails before the docs state the requirement, passes after; `make lint-backup` clean.

2. **S2 — Record the restore procedure.** The docs gain a restore section: a fresh volume, the two dumps, the key, and the order. It names what success looks like.
   → verify: `make docs` builds; the section names the key.

### Tests to add
- `scripts/test-backup-contract.sh`: the auth database is named, the key is named, and the docs state the key requirement.

### Commit subjects
1. `V0B F08 T54 S1 State the backup contract for both databases.`
2. `V0B F08 T54 S2 Record the restore procedure.`

### Verify commands
- `sh scripts/test-backup-contract.sh`
- `make verify`

### Risks / pitfalls
- A restore that forgets the key produces an auth server that cannot decrypt its own grants, which looks like a database problem and is not.
- Restoring over the production database is destructive; the docs must say "fresh volume" and never "restore in place".
- The dump directory must stay gitignored.

### Pause points
- **Pause — restoring over production.** A restore that drops the live database waits for an explicit yes.

### Out of scope
- A second backup implementation.
- A notification system.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F08 T54 S1 Record the backup contract plan. | a2d160e4 |
| S2 | V0B F08 T54 S2 State the backup contract for both databases. | cad88e89 |
| S3 | V0B F08 T54 S3 Record close-out for the backup contract. | — |

## Learnings

- A documentation check that greps the whole page passes on a sentence written for
  another reason. Scoping it to the section that must say the thing is what makes it
  an assertion rather than a coincidence.
- The auth master key is the part of a backup that is easy to leave out and impossible
  to reconstruct: it seals signing keys and client secrets, so the dump alone restores
  into an auth server that cannot read its own grants.
- The backup tool already existed and already verified into a throwaway container. The
  work was the second database target and the key in the bundle, not a second
  implementation.

## Manual test

Local:

```bash
make lint-backup
```

Success: `test-backup-contract: clean (5 checks)`.

Prove the check fires:

```bash
sed -i 's/master key/key/' docs/src/content/docs/self-hosting/split-deployment.md
make lint-backup   # fails, naming the missing key
git checkout docs/src/content/docs/self-hosting/split-deployment.md
```

On the state host (operator steps):

```bash
cd <state-host-stack-dir> && ./backup.sh backup
./backup.sh status
```

Success: `status` reports the run's result, both targets dumped with sizes and checksums,
and the verify pass count. A restore into a fresh volume follows the documented order and
ends with a working sign-in.

## Nothing to observe

The status file and the log are the observation surface: one entry per run with the
targets, their checksums and the verify result, and a failed verify exits non-zero.
