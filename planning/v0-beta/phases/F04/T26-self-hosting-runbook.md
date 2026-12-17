# T26 — Split the self-hosting runbook into local-dev and deploy paths

**Status**: Pending
**Feature**: F04
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T25
**Next**: T27
**Layer**: L7
**Behavior change**: no
**Irreversible**: no

## Description

Path: an operator standing up an instance chooses the local-dev path or the home-server
and public-deploy path and follows a runbook that matches F03 and F07 findings.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F04 intent | |

## Requirements

- [ ] The self-hosting runbook is split into a local-dev path and a home-server/public
      deploy path.
- [ ] The runbooks stay in step with the F03 Compose stack and F07 deployment findings.
- [ ] The docs name no secret values; an example env file is tracked without secrets.
- [ ] `make docs` builds and internal links resolve; the private-term scan is clean.

## Verification

- `make verify` and `make docs` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- F07's topology may change details the runbook names; update this page in F07's proof
  task if the deployment alters an instruction.
- Follow `docs.mdc` and `local-stack.mdc`.
