# T52 — Reach the database through a forwarded port

**Status**: Done
**Feature**: F08
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T51
**Next**: T113
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no
## Description

Path: the VPS reaches the home Postgres through one forwarded port that the operator's
own host networking provides, and the deployment consumes it rather than defining it.
The port carries only the database, is reachable from the edge's containers rather than
only from its host, and a forward that fails kills its client instead of leaving a live
process with a dead tunnel.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F08 intent | |
| 2026-12-27 | revised | Pending | Pending | bridge bind, keepalives, forwarded-port health check | |
| 2026-12-27 | planned | Pending | Planned | execution plan filled on v0b-F08-T52-reverse-tunnel-sidecar | |
| 2026-12-27 | started | Planned | InProgress | execution began on the task branch | |
| 2026-12-27 | completed | InProgress | Done | a tracked sidecar first, then replaced by a consumed forwarded port | |

## Requirements

- [ ] Only the database port crosses the forward; user HTTP does not.
- [ ] The forwarded port is reachable from the edge's containers, not only from its
      host, and the firewall allows it from the Docker bridge range only.
- [ ] A failed forward kills its client, and stale post-reboot sessions expire on their
      own, so a dead tunnel is visible rather than a live process with no forward.
- [ ] Both the VPS API and the home API talk to the same database through that port; the
      home DB volume `tributary-prod-db` is never replaced.
- [ ] No forward is defined in this repository: it would compete with the operator's
      consolidated tunnel for the same port.
- [ ] `make verify` green.

## Verification

- `make verify` green.
- Manual: on the edge host, the listener address is checked with `ss -tln` rather than
  assumed, and the API reaches the database through it.

## Notes

- Follow `local-stack.mdc`; the forward belongs to the operator's host networking, and
  the tracked deployment files state only the property they depend on.
- A socket bound to loopback on the edge host is unreachable from a container, which
  reaches the host through the bridge gateway; that is why the bind address is checked
  rather than assumed.
- The host sshd setting and the firewall rule are operator steps and pause for an
  explicit human yes.
- Required reading before starting F08 and especially database optimization:
  1. [ParadeDB performance tuning overview](https://www.paradedb.com/docs/operate/performance-tuning/overview)
  2. [ParadeDB relevance tuning](https://www.paradedb.com/docs/reference/full-text/relevance-tuning)
  3. [ParadeDB configuration and tuning](https://deepwiki.com/paradedb/paradedb/7.5-configuration-and-tuning)
  4. [ParadeDB faceted search and RAG](https://deepwiki.com/paradedb/sqlalchemy-paradedb/5.3-faceted-search-and-rag)
  5. [ParadeDB indexing and data-modeling strategies](https://medium.com/@firmanbrilian/indexing-and-data-modeling-strategies-in-paradedb-for-scalable-query-performance-ee9cbf022df6)
  6. [RAG parameter tuning](https://dev.to/wonderlab/rag-series-3-tuning-these-4-parameters-to-go-from-it-works-to-it-works-well-2kp6)

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F08 T52 S1 Record the reverse tunnel plan. | 61c997e3 |
| S2 | V0B F08 T52 S2 Add the home-side tunnel service and its health check. | f9622855 |
| S3 | V0B F08 T52 S3 Document the host settings that make the bind correct. | df99864b |
| S4 | V0B F08 T52 S4 Record close-out for the reverse tunnel sidecar. | debf4b63 |
| S5 | V0B F08 T52 S5 Consume a forwarded port instead of defining the tunnel. | — |
| S6 | V0B F08 T52 S6 Record that the forward belongs to the operator. | d9e0ffb1 |

## Files Modified

- `docker/deploy/.env.example` — the connection string names a forwarded port, not a tunnel this repo runs
- `docs/src/content/docs/self-hosting/split-deployment.md` — the forwarded-port contract and its two failure modes
- `planning/v0-beta/intents/F08.md` — the forward is consumed, not defined
- `.cursor/rules/local-stack.mdc` — the ownership boundary
- Removed: `docker/deploy/tunnel.compose.yaml`, `docker/deploy/tunnel.env.example`, `docker/deploy/healthcheck-tunnel.sh`, `scripts/test-tunnel-healthcheck.sh`

## Learnings

- A Compose service under a profile is **invisible** to `docker compose config`, so
  validating a profiled file with `-q` alone passes on an empty document. Pass
  `--profile <name>`, and assert the rendered service count, or the check proves nothing.
- The autossh image already passes `ExitOnForwardFailure=yes` and the server-alive
  options; reading its entrypoint is cheaper than duplicating flags it does not accept
  as environment variables.
- A health check that asks "is the process alive" reports success for a dead tunnel.
  Distinguishing the states needs a query from the near side, because the far side sees
  the same connection-refused either way.
- **A tracked forward definition is wrong when the operator already runs one.** A second
  definition competes for the same port, and the failure is a bind error on a machine the
  repository cannot see. The repository should state the property it depends on and
  leave the mechanism to the host.
- A commit subject needs its slice id: the shape is `Vnn Fnn Tnn Sn`, and a subject
  without `Sn` is refused even when the sentence is otherwise correct.

## Manual test

Local:

```bash
docker compose -f docker/deploy/compose.yaml --env-file docker/deploy/.env.example config -q && echo compose-ok
make lint-deploy-hosts
```

Success: `compose-ok`, then `check-deploy-hosts: clean`.

Prove no forward is defined here:

```bash
rg -n "ssh -R|autossh|tunnel.compose" --glob '!planning/**' . || echo "no forward defined"
```

Success: no match outside the planning records.

On the edge host (operator steps):

- Confirm the forwarded port is reachable from a container, not just the host:
  `docker run --rm --add-host host.docker.internal:host-gateway alpine nc -z host.docker.internal <port> && echo reachable`.
- Confirm the listener address rather than assuming it:
  `ss -tln | grep <port>` names an address the bridge can reach, never `127.0.0.1` alone.
- Confirm the firewall allows the port from the bridge range only.

## Nothing to observe

The forward is the operator's process, outside this repository; the API's `/readyz`
already reports a database it cannot reach.
