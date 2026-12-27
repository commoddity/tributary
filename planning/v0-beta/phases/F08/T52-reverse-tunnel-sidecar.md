# T52 — Run the reverse SSH tunnel as a Compose sidecar

**Status**: Pending
**Feature**: F08
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T51
**Next**: T113
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no
## Description

Path: the VPS reaches the home Postgres through one persistent reverse SSH tunnel,
initiated at home, run as a Compose sidecar container (profile `tunnel`) with a restart
policy and a health check that reports the forwarded-port state. The forward binds the
Docker bridge address on the VPS rather than every interface, so the database port is
never reachable from the internet, and a failed forward kills the client instead of
leaving a live process with a dead tunnel.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F08 intent | |
| 2026-12-27 | revised | Pending | Pending | bridge bind, keepalives, forwarded-port health check | |

## Requirements

- [ ] The reverse SSH tunnel is a Compose sidecar container (profile `tunnel`) with a
      restart policy and a health check reporting the forwarded-port state; a failed
      forward exits the client so the container restarts visibly.
- [ ] The forward binds the Docker bridge address on the VPS, never every interface; the
      firewall allows the port from the Docker bridge range only, and the listener
      address is verified rather than assumed.
- [ ] Only the database port is tunnelled; user HTTP does not cross the tunnel.
- [ ] Server-alive and client-alive settings are documented so a dead peer and a stale
      post-reboot session both expire without an operator killing processes by hand.
- [ ] Both the VPS API and the home API talk to the same database through the tunnel; the
      home DB volume `tributary-prod-db` is never replaced.
- [ ] The tunnel sidecar does not touch other projects' containers or the shared
      embedding/auth server.
- [ ] `make verify` green.

## Verification

- `make verify` green; the tunnel is brought up and its reconnect verified manually.
- Manual: the listener address on the VPS is the bridge address, and a killed forward
  produces a restart rather than a silent dead tunnel.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `local-stack.mdc`; the tunnel belongs only to the home stack, never to the local
  Compose.
- A socket bound to loopback on the VPS host is unreachable from a container, which
  reaches the host through the bridge gateway; that is why the bind address is the
  bridge address and why the firewall rule names the Docker bridge range.
- The host sshd setting change is an operator step and pauses for an explicit human yes.
- Required reading before starting F08 and especially database optimization:
  1. [ParadeDB performance tuning overview](https://www.paradedb.com/docs/operate/performance-tuning/overview)
  2. [ParadeDB relevance tuning](https://www.paradedb.com/docs/reference/full-text/relevance-tuning)
  3. [ParadeDB configuration and tuning](https://deepwiki.com/paradedb/paradedb/7.5-configuration-and-tuning)
  4. [ParadeDB faceted search and RAG](https://deepwiki.com/paradedb/sqlalchemy-paradedb/5.3-faceted-search-and-rag)
  5. [ParadeDB indexing and data-modeling strategies](https://medium.com/@firmanbrilian/indexing-and-data-modeling-strategies-in-paradedb-for-scalable-query-performance-ee9cbf022df6)
  6. [RAG parameter tuning](https://dev.to/wonderlab/rag-series-3-tuning-these-4-parameters-to-go-from-it-works-to-it-works-well-2kp6)
