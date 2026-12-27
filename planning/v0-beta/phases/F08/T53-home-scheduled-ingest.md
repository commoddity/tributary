# T53 — Run the scheduled ingest on the home backend only

**Status**: Planned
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
| 2026-12-27 | planned | Pending | Planned | execution plan filled on v0b-F08-T53-home-scheduled-ingest | |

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

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-27
**Codebase snapshot:** T115 closed. `corpus.Run` takes an exclusive `flock` on `<stateDir>/state.lock` on every run (`backend/corpus/lock.go`, called from `run.go`), so two runs cannot interleave; `corpus.Sync` schedules repeated runs with `RunOnce` and logs each outcome with counts and duration. `tributary-cli import sync <url> --every/--cron` is that surface. The edge config sets `ingest.accept_writes: false` (T113), so the edge cannot accept a write.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F08
**Task:** T53
**Behavior change:** yes
**Irreversible:** no

### Context for executor

The schedule is one long-running command on the state host, not a cron entry: `import sync` holds the run lock, keeps a watermark and a resume cursor, and logs each run. What is missing is (a) a supervised way to run it that survives a restart and (b) a check that the edge never gains a schedule.

Key paths: `docker/deploy/ingest.compose.yaml` (new, the state host's runner), `docker/deploy/ingest.env.example` (new), `scripts/check-deploy-hosts.py` scope already covers `docker/deploy`, `docs/src/content/docs/self-hosting/split-deployment.md` (the ingest section), `Makefile` (a target to validate the ingest compose file).

Invariants:
- The runner publishes no port and accepts no inbound connection.
- The only egress is the import source; `tributary serve` keeps no fetch path and no exec path to the importer.
- The run lock is the CLI's own; the runner does not add a second one.
- The edge has no ingest service at all, which is what `ingest.accept_writes: false` already guarantees on its side.
- Every host in the tracked files is a placeholder.

### Steps

1. **S1 — Add the state host's ingest runner.** `docker/deploy/ingest.compose.yaml`: one service `ingest`, image pinned by digest, `restart: unless-stopped`, `mem_limit: 256m` with an equal swap limit, capped logs, no ports, and a command that runs `import sync` with `--every` and `--full-every`. `ingest.env.example` documents the export URL, the token, the state and cache paths, and the schedule. A check asserts the file has no `ports:` entry and no `db` service.
   → verify: `docker compose -f docker/deploy/ingest.compose.yaml --env-file docker/deploy/ingest.env.example config -q` exits 0; `make lint-deploy-hosts` clean; a new case in `scripts/test-deploy.sh` (or a small dedicated check) fails if a `ports:` key appears.

2. **S2 — Document the schedule and what it must not do.** The split-deployment page gains an ingest section: where the schedule runs, that it is the only fetch egress, that the edge has no schedule, and how to read a run's outcome from the log.
   → verify: `make docs` builds; the page states the edge has no schedule.

### Tests to add
- A check that the ingest compose file publishes no port and defines no database service (extend `scripts/check-deploy-hosts.py` or a small `scripts/test-ingest-compose.sh`).

### Commit subjects
1. `V0B F08 T53 S1 Run the ingest schedule on the state host.`
2. `V0B F08 T53 S2 Document where the schedule runs and what it must not do.`

### Verify commands
- `docker compose -f docker/deploy/ingest.compose.yaml --env-file docker/deploy/ingest.env.example config -q`
- `make verify`

### Risks / pitfalls
- A second lock would deadlock against the CLI's own; the runner must not add one.
- The ingest container needs the state and cache directories to persist, or every restart re-walks the export from the beginning.
- The export token is a credential; it belongs in the untracked environment file.

### Pause points
- **Pause — a paid ingest run.** Starting the schedule against a real source spends money on embeddings; it waits for an explicit yes and a cost cap.

### Out of scope
- Running the schedule for real.
- A second import source.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F08 T53 S1 Record the scheduled ingest plan. | adf3352b |
| S2 | V0B F08 T53 S2 Run the ingest schedule on the state host. | 7c48e9b2 |
| S3 | V0B F08 T53 S3 Document where the schedule runs. | aa7dce5d |
| S4 | V0B F08 T53 S4 Record close-out for the scheduled ingest. | — |

## Learnings

- The importer ships as a **host binary**, not an image, so a schedule cannot be a
  Compose service: there is no container to run it in. A systemd user unit is the
  shape that fits, and the API image stays a single static binary.
- `--every` makes `import sync` a long-running process, so a timer unit would start a
  second copy while the first still holds the lock. `Type=simple` with `Restart=always`
  is the correct pairing for a repeating schedule.
- The run lock already exists inside `corpus.Run`, so the runner adds supervision and
  nothing else. A second lock would deadlock against the first.
- A check that reads the tracked files ("the edge config refuses writes", "the unit
  repeats") is cheap and catches the case where a later edit turns the schedule back
  into an edge service.

## Manual test

Local:

```bash
make lint-ingest
systemd-analyze --user verify docker/deploy/tributary-ingest.service 2>/dev/null || echo "systemd-analyze unavailable"
```

Success: `test-ingest-schedule: clean (4 checks)`.

Prove the edge cannot run it:

```bash
grep -n 'accept_writes' docker/deploy/tributary.yaml
grep -rn 'ingest:' docker/deploy/*.compose.yaml docker/deploy/compose.yaml || echo "no ingest service on the edge"
```

Success: `accept_writes: false` and no ingest service.

On the state host (operator steps):

```bash
cp docker/deploy/tributary-ingest.service ~/.config/systemd/user/
mkdir -p ~/tributary-ingest && cp docker/deploy/ingest.env.example ~/tributary-ingest/ingest.env
systemctl --user daemon-reload && systemctl --user enable --now tributary-ingest
journalctl --user -u tributary-ingest -n 20
```

Success: the log shows `sync outcome=started`, then an `import outcome=completed` line
with counts and duration for the first run.

## Nothing to observe

The unit's journal is the observation surface: one structured line per run with counts
and duration, and a failed run exits non-zero into the restart policy.
