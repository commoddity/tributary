# T41 — Run the reverse SSH tunnel as a Compose sidecar

**Status**: Pending
**Feature**: F06
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T40
**Next**: T42
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the VPS reaches the home server's ParadeDB through a persistent reverse SSH
tunnel run as a Compose sidecar container (profile `tunnel`) with a restart policy and
health check. Its failure is visible and it reconnects. Only the DB port is tunnelled;
user HTTP does not cross the tunnel.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F06 intent | |

## Requirements

- [ ] The reverse SSH tunnel is a Compose sidecar container (profile `tunnel`) with a
      restart policy and health check; a failed tunnel is visible and reconnects.
- [ ] Only the DB port is tunnelled; user HTTP does not cross the tunnel.
- [ ] Both the VPS backend and the home-server backend talk to the same database through
      the tunnel; the home DB volume `tributary-prod-db` is never replaced.
- [ ] The tunnel sidecar does not touch other projects' containers or the shared
      embedding/auth server.
- [ ] Compose/config checks cover the sidecar; `make verify` green.

## Verification

- `make verify` green; the tunnel is brought up and its reconnect verified manually.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `local-stack.mdc`; the tunnel belongs only to F02's home stack in F06, never
  to F02's local Compose.
