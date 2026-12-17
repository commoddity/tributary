# T47 — F07 proof on the VPS

**Status**: Pending
**Feature**: F07
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T46
**Next**: —
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: the beta instance runs publicly on the VPS with TLS. HTTPS sign-in works with an
admin-created user; a query, a research report and a clarification work against the real
corpus over the tunnel; the session survives an API restart; the backup/verify passes
and a restore into a fresh volume yields a working instance. Docs describe the VPS
topology (no alternate home-API path).

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F07 intent | |

## Requirements

- [ ] The HTTPS URL serves the web app, API and auth; sign-in works with an
      admin-created user; a query, a research report and a clarification work against
      the real corpus over the tunnel.
- [ ] Session state survives an API restart; backup/verify passes; a restore into a fresh
      volume produces a working instance.
- [ ] Only the home-server backend runs the scheduled ingest; the tunnel sidecar
      reconnects and its failure is visible.
- [ ] Docs describe the VPS topology; no page documents the alternate home-API path; no
      corpus specifics or secrets appear in tracked files.
- [ ] `make verify-all` green; gaps found while walking the path are fixed here.

## Verification

- `make verify-all` green.
- Manual proof on the VPS recorded in completion notes (no secrets or corpus specifics).
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Auth configuration changes pause for an explicit human yes.
- Do not touch other projects' containers on the VPS or home server.
