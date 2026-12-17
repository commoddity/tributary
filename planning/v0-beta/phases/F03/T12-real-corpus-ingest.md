# T12 — Ingest the real corpus into the home database

**Status**: Done
**Feature**: F03
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T11
**Next**: T13
**Layer**: L5
**Behavior change**: no
**Irreversible**: yes

## Description

Path: the real corpus is ingested into `tributary-prod-db` from the personal home
stack (outside this repo) via the released `tributary-cli`
image or host binary, with production-quality embeddings (DeepInfra Qwen3-8B, keys
from the gitignored `.env`) and a confirmed cost cap. Personal backup and restore live
in the operator's own README, not in this repo.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F03 intent | |
| 2026-12-17 | planned | Pending | Planned | execution plan filled on v0b-F03-T12-real-corpus-ingest | |
| 2026-12-17 | started | Planned | InProgress | execution began on the task branch | |
| 2026-12-17 | completed | InProgress | Done | merged in PR #70; full corpus ingested on the home stack and verified | |

## Requirements

- [x] Full corpus ingest runs from the stack via `tributary-cli` with the configured
      DeepInfra endpoint and a confirmed cost cap; fakeembed/ollama is never used.
- [x] Counts match the source and a re-run reports unchanged.
- [x] Backup and restore are documented for the personal home stack (in the operator's own repo); DB data persists across container restart.
- [x] No corpus specifics (names, titles, counts) appear in tracked files, logs, evals
      or docs; what is learned may be recorded publicly without specifics.
- [x] Stop for an explicit human yes before starting the paid ingest run.

## Verification

- Manual proof on the home stack: ingest completes under the confirmed cap, counts
  match, re-run reports unchanged, restart preserves the data.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- The paid ingest is an explicit operator command; tests and `make verify` never call a
  paid API.
- Private-term scan (`make check-private-terms`, `make fixture-terms`) stays clean.


## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-17
**Codebase snapshot:** T11 closed; the personal home stack now lives outside this repo in the operator's own directory (project `tributary-home` with `db` on volume `tributary-prod-db`, `auth`, `api`, `web`). `tributary-cli import` has `manifest`, `export`, `sync` with `--kind`, `--max-items`, `--state`, `--cache`; it talks to the running API's ingest endpoint. No home-stack backup/restore procedure or guarded paid-ingest target exists yet.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F03
**Task:** T12
**Behavior change:** no
**Irreversible:** yes (paid DeepInfra embedding run over the real corpus; needs an explicit human-confirmed cap)

### Context for executor

T12 has a local, reversible part (documented backup/restore and guarded ingest tooling) and an irreversible operator part (the real corpus ingest with DeepInfra Qwen3-8B on the home server with a confirmed cost cap). Do the local part, then stop at a **Pause** for the human-confirmed cap before any paid call.

### Steps

1. **S1 — Record the plan.** This section and status.
   → verify: file has `## Execution plan` and `Status: Planned`.
2. **S2 — Move the personal home stack out of the repo.** Move `docker/home/` to the operator's own stack directory, slim the compose (no CLI/ollama services, no interpolation — `env_file: .env`), add personal `README.md`, and remove every tracked home reference (Makefile targets, `scripts/lint-home-compose.py`, `scripts/test-home-guard.sh`, `docs/.../home-stack.md`, Dependabot `/docker/home`, `.gitignore` entries, rules rows).
   → verify: `make verify` green; no `docker/home` or `home-*` refs remain in tracked files.
3. **S3 — Pause for the paid ingest (human).** Ask via `AskQuestion` for the confirmed cost cap and confirmation that the operator will run the real ingest on the home server (it cannot run here without the home host/corpus/keys). Do not call DeepInfra or touch the real DB locally.
   → verify: human-confirmed cap recorded in the task file; no paid call made by the agent.
4. **S4 — Operator proof record (manual).** The operator runs migrate, ingest (`import`/`sync`), checks counts match, re-runs and sees unchanged, runs `pg_dump`/`pg_restore` into a fresh volume, and restarts containers; record the neutral result (no corpus specifics, counts named only as "match/unchanged") in the task file.
   → verify: recorded manual proof; privacy scan clean (`make check-private-terms`).
5. **S5 — Close-out.**

### Tests to add

- No repo tests: the personal home stack lives outside this repo and is run manually.

### Commit subjects

1. `V0B F03 T12 S1 Record the real corpus ingest plan.`
2. `V0B F03 T12 S2 Move the personal home stack out of the repo.`
3. `V0B F03 T12 S3 Record the confirmed ingest cost cap.`
4. `V0B F03 T12 S4 Record the manual corpus ingest proof.`
5. `V0B F03 T12 S5 Record close-out for the corpus ingest.`

### Verify commands

- `make verify`
- `make check-private-terms`

### Risks / pitfalls

- No paid embedding API call from tests or `make verify`; the real ingest is operator-run only.
- No corpus specifics (names, titles, counts) in tracked files, logs, docs, or commits.
- Never point the real ingest at fakeembed/ollama; use the DeepInfra Qwen3-8B config.
- Never drop or replace `tributary-prod-db` during backup/restore; restore into a fresh volume.

### Pause points

- **Before any paid ingest:** the real corpus ingest calls DeepInfra (paid) and writes the production volume; requires an explicit human-confirmed cost cap.

### Out of scope

- F03 proof queries/research/clarify (T13), SSH tunnel/VPS (F07), deleting or managing the real corpus contents in the repo.
