# T52 — Run the reverse SSH tunnel as a Compose sidecar

**Status**: Planned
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
| 2026-12-27 | planned | Pending | Planned | execution plan filled on v0b-F08-T52-reverse-tunnel-sidecar | |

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

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-27
**Codebase snapshot:** T51 closed. The home stack (operator-owned, outside the repo) has no tunnel service. `jnovack/autossh` is the image the operator's other tunnels use, configured entirely through `SSH_*` environment variables; it supports `SSH_BIND_IP` and `SSH_MODE=-R`. `docker/deploy/compose.yaml` (T50) runs the far side and reaches the forwarded port as `host.docker.internal`, which resolves to the Docker bridge gateway on Linux. The leak check scans `docker/deploy/**`.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F08
**Task:** T52
**Behavior change:** yes
**Irreversible:** no (the tracked work; the operator sshd step is a pause)

### Context for executor

The database is at home and the edge must reach it. The tunnel is one `ssh -R` forward initiated **at home**, so the public host holds no key and needs no inbound rule. Three failure modes decide the design, and each has a named setting:

- A forward that cannot bind leaves the SSH process alive with a dead tunnel → `ExitOnForwardFailure=yes` turns it into a visible restart.
- A reboot leaves stale server-side sessions holding the port → server `ClientAliveInterval`/`ClientAliveCountMax` expire them.
- A forward listens on the far host's namespace, which a container reaches through the bridge gateway, not loopback → bind the bridge address and verify it with `ss -tln`.

Deliverables: a tracked `docker/deploy/tunnel.compose.yaml` (the home side, digest-pinned autossh, profile `tunnel`, healthcheck reporting the forwarded-port state), a tracked `docker/deploy/tunnel.env.example`, the operator sshd and firewall steps in the docs page from T50, and a config check that the file is digest-pinned, capped, and carries no host value.

Key paths: `docker/deploy/tunnel.compose.yaml` (new), `docker/deploy/tunnel.env.example` (new), `docker/deploy/healthcheck-tunnel.sh` (new), `docs/src/content/docs/self-hosting/split-deployment.md` (extend), `scripts/check-deploy-hosts.py` (scope already covers `docker/deploy`), `docs/src/content/docs/decisions/0036-session-storage.md` is unrelated — a new ADR is not needed because the intent records the tunnel decision.

Invariants:
- The tunnel forwards exactly one port: the database. No other service crosses it.
- Every host in the tracked files is a placeholder; the real values live in an untracked `tunnel.env`.
- The home side never publishes a port and never joins the `proxy` network of another project.
- The healthcheck must distinguish "the ssh process is alive" from "the forward is bound", which is the difference the deployment runbook depends on.

### Steps

1. **S1 — Add the home-side tunnel service and its health check.** `docker/deploy/tunnel.compose.yaml`: one service `tunnel`, image pinned by digest, `profiles: ["tunnel"]`, `restart: unless-stopped`, `mem_limit: 64m` with an equal swap limit, capped logs, `network_mode: host` is **not** used; instead `extra_hosts` names the database service. Environment: `SSH_MODE=-R`, `SSH_BIND_IP` (placeholder bridge address), `SSH_TUNNEL_PORT`, `SSH_TARGET_HOST`, `SSH_TARGET_PORT=5432`, server-alive settings, and an `ExitOnForwardFailure` equivalent the image honours. `docker/deploy/healthcheck-tunnel.sh` reports the forwarded-port state by checking the ssh child and the bound port, exiting non-zero with a distinct message for each. `tunnel.env.example` documents every variable with placeholders.
   → verify: `docker compose -f docker/deploy/tunnel.compose.yaml --env-file docker/deploy/tunnel.env.example config -q` exits 0; `make lint-deploy-hosts` clean; `bash scripts/test-guard-shell.sh` style check: run the healthcheck against a closed port and see it exit non-zero with the "not bound" message, and against a listening port and see it exit 0.

2. **S2 — Document the operator steps that make the bind correct.** Extend the split-deployment page with the exact sshd settings (`GatewayPorts clientspecified`, `ClientAliveInterval`, `ClientAliveCountMax`), the firewall rule for the bridge range, the `ss -tln` verification, and the recovery step for a stale session after a reboot. Each step names what success looks like.
   → verify: `make docs` builds; the page states the verification command and its expected output.

3. **S3 — Prove the sidecar's failure modes with a local fixture.** A shell test (`scripts/test-tunnel-healthcheck.sh`) that runs the healthcheck script against three states: no ssh process, ssh process with no bound port, ssh process with a bound port. The first two exit non-zero with distinct messages, the third exits 0.
   → verify: `scripts/test-tunnel-healthcheck.sh` fails before the healthcheck script distinguishes the states, passes after; wired into `make lint-deploy-hosts` or its own target so `make verify` runs it.

### Tests to add
- `scripts/test-tunnel-healthcheck.sh`: three states, distinct messages, exit codes.

### Commit subjects
1. `V0B F08 T52 S1 Add the home-side tunnel service and its health check.`
2. `V0B F08 T52 S2 Document the host settings that make the bind correct.`
3. `V0B F08 T52 S3 Prove the tunnel health check tells its states apart.`

### Verify commands
- `docker compose -f docker/deploy/tunnel.compose.yaml --env-file docker/deploy/tunnel.env.example config -q`
- `scripts/test-tunnel-healthcheck.sh`
- `make verify`

### Risks / pitfalls
- `jnovack/autossh` sets `ExitOnForwardFailure` only through its own defaults; verify in the image's entrypoint rather than assuming, and pass `SSH_OPTIONS` if it is not set.
- A healthcheck that only pings the ssh process reports success for a dead tunnel, which is the failure this task exists to prevent.
- The bind address is a placeholder in tracked files; the check must not permit a real one.
- The home side must not join another project's network.

### Pause points
- **Pause — host sshd.** Changing `GatewayPorts` on the operator's host is a configuration change outside this project; it waits for an explicit yes and is performed by the operator, not by an agent.

### Out of scope
- Running the tunnel for real against the operator's host.
- A second forward for any other service.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F08 T52 S1 Record the reverse tunnel plan. | 61c997e3 |
| S2 | V0B F08 T52 S2 Add the home-side tunnel service and its health check. | f9622855 |
| S3 | V0B F08 T52 S3 Document the host settings that make the bind correct. | df99864b |
| S4 | V0B F08 T52 S4 Record close-out for the reverse tunnel sidecar. | — |

## Learnings

- A Compose service under a profile is **invisible** to `docker compose config`,
  so validating a profiled file with `-q` alone passes on an empty document. Pass
  `--profile <name>`, and assert the rendered service count, or the check proves
  nothing.
- The autossh image already passes `ExitOnForwardFailure=yes` and the
  server-alive options; reading its entrypoint is cheaper than duplicating flags
  that are not accepted as environment variables.
- A health check that asks "is the process alive" reports success for a dead
  tunnel. Distinguishing the states needs a query from the near side, because the
  far side sees the same connection-refused either way.
- The leak check correctly refused a private bridge address in a tracked example;
  the placeholder has to be a name-shaped token, not a plausible value.

## Manual test

Local, no host required:

```bash
docker compose -f docker/deploy/tunnel.compose.yaml --env-file docker/deploy/tunnel.env.example --profile tunnel config -q && echo compose-ok
sh scripts/test-tunnel-healthcheck.sh
make lint-tunnel
```

Success: `compose-ok`, then `test-tunnel-healthcheck: clean (3 states)` from both
commands.

Prove the rendered service is real, not an empty document:

```bash
docker compose -f docker/deploy/tunnel.compose.yaml --env-file docker/deploy/tunnel.env.example --profile tunnel config --format json \
  | python3 -c "import json,sys; s=json.load(sys.stdin)['services']['tunnel']; print(len(s['volumes']), s['healthcheck']['test'])"
```

Success: `3 ['CMD-SHELL', 'sh /healthcheck-tunnel.sh']`.

On the machines (operator steps, recorded in the split-deployment page):

- Set `GatewayPorts clientspecified` and the client-alive values, reload sshd, and
  confirm with `sshd -T`.
- Allow the tunnel port from `172.16.0.0/12` only.
- Start the tunnel with `--profile tunnel`, then confirm on the far side that
  `ss -tln` names the bridge address and the container reports `healthy`.

## Nothing to observe

The tunnel container's health status and its log are the observation surface;
`docker inspect --format '{{.State.Health.Status}}'` reports the state the health
check distinguishes.
