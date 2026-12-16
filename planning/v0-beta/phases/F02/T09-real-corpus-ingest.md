# T09 — Ingest the real corpus into the home database

**Status**: Pending
**Feature**: F02
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T08
**Next**: T10
**Layer**: L5
**Behavior change**: no
**Irreversible**: yes

## Description

Path: the real corpus is ingested into `tributary-prod-db` from the home stack via
`tributary-cli` (for example `docker compose run --rm tributary-cli import sync` or
the documented host CLI), with production-quality embeddings (DeepInfra Qwen3-8B, keys
from the gitignored `.env`) and a confirmed cost cap. Documented backup and restore on
the home stack are part of this path.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F02 intent | |

## Requirements

- [ ] Full corpus ingest runs from the stack via `tributary-cli` with the configured
      DeepInfra endpoint and a confirmed cost cap; fakeembed/ollama is never used.
- [ ] Counts match the source and a re-run reports unchanged.
- [ ] Backup and restore are documented for the home stack; DB data persists across
      container restart.
- [ ] No corpus specifics (names, titles, counts) appear in tracked files, logs, evals
      or docs; what is learned may be recorded publicly without specifics.
- [ ] Stop for an explicit human yes before starting the paid ingest run.

## Verification

- Manual proof on the home stack: ingest completes under the confirmed cap, counts
  match, re-run reports unchanged, restart preserves the data.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- The paid ingest is an explicit operator command; tests and `make verify` never call a
  paid API.
- Private-term scan (`make check-private-terms`, `make fixture-terms`) stays clean.
