# T60 — Admin feedback API and JSONL export

**Status**: Pending
**Feature**: F10
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T59
**Next**: T61
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no
## Description

Path: the operator reads and exports collected feedback as admin. Admin-only routes list
summaries and fetch one full snapshot, and `tributary-cli` exports every response as one
self-contained JSONL bundle per line (root snapshot + survey + citation ratings + debug
bundle) under the gitignored `backend/evals/out/beta-feedback/` path.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-18 | created | — | Pending | stub from the confirmed F10 intent | |

## Requirements

- [ ] Admin-only read routes list feedback summaries and fetch one full response, and
      are registered in the OpenAPI spec and route tests.
- [ ] `tributary-cli` exports feedback as one JSONL file where every line is a complete
      self-contained bundle an agent can read without the database.
- [ ] Export writes under the gitignored `backend/evals/out/beta-feedback/` path and does
      not leak corpus text into tracked files.
- [ ] Exported bundles preserve the `unavailable` list and all attached citation/service
      context, and include the post-harvest checkpoint feedback (verdicts, free text,
      action taken, coverage snapshot) joined by conversation and job id.
- [ ] Admin review UI decisions are recorded in
      `planning/v0-beta/intents/F06.md`; F06 builds the admin panel with a disabled Beta feedback placeholder and F10 T60 enables that section here.
- [ ] Tests cover admin-only enforcement, export shape and JSONL validity; `make verify`
      green.

## Verification

- `make verify` green; export test feeds a fixture and validates one JSON object per
  line.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `accounts.mdc` (`AdminManage`), `private-material.mdc` and `yml`/OpenAPI
  conventions; never print secrets.
