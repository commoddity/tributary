---
title: Split deployment
description: Run the app on a small host while the database stays on another machine, reached over a persistent reverse tunnel.
---

One machine can run everything: the [local stack](/tributary/self-hosting/) page
covers that shape. This page covers the other one — a small public host running only
the stateless processes, with Postgres on a bigger machine elsewhere. It is what the
beta instance does, and it is a reasonable shape whenever the public host is small and
the corpus is not.

The split buys memory where it matters. BM25 and vector indexes are the component that
grows with the corpus; the API, the static web server and the auth server stay small no
matter how much is ingested.

## What runs where

```mermaid
flowchart LR
  subgraph edge [Public host - stateless]
    nginx["ingress :443"]
    web["web :5173"]
    api["api :8080"]
    auth["auth :8080"]
  end
  subgraph state [State host]
    pg[("Postgres<br/>corpus + sessions + auth")]
    tunnel["tunnel"]
    ingest["api :8080 ingest only"]
  end
  nginx --> web --> api
  nginx --> auth
  api --> tunnel
  auth --> tunnel
  tunnel --> pg
  ingest --> pg
```

The public host runs `web`, `api` and `auth` from
`docker/deploy/compose.yaml`. Nothing there is a source of truth, so nothing there
needs a backup: recreate a container and it rejoins the same database.

The state host runs Postgres and a second API that is the only process accepting
ingest. The tunnel is initiated **from** the state host, so the public host needs no
key to it and no inbound rule beyond SSH from that one machine.

## Two hostnames, one certificate

| Host | Serves |
| --- | --- |
| `app.example.test` | the web app, and `/v1` proxied to the API |
| `auth.example.test` | the auth server, with the issuer `https://auth.example.test/` |

The issuer carries **no port**, which is what keeps it simple: the ingress terminates
TLS for both names on 443 and forwards plain HTTP, so discovery, the browser redirect
and the token exchange all use one origin. Give the pair its own certificate lineage
rather than adding names to an existing one, so renewing or breaking this deployment
cannot affect anything else the proxy serves.

## The auth server keeps its state at the far end

The auth server runs at the edge but stores nothing locally: its DSN points at a
`zeroauthy` database on the state host, over the same tunnel as the corpus. Two
settings make that work behind a proxy:

```yaml
server:
  listen: ":8080"
  trust_proxy_headers: true
  trusted_proxy_cidrs: ["172.16.0.0/12"]   # the proxy's address range, and only that
```

Without the CIDR list the forwarded headers are trusted from every peer, and a client
could choose its own tenant. The issuer must equal discovery byte for byte.

Two consequences worth knowing:

- **`sslmode=disable` over a tunnel is correct, not a downgrade.** SSH already encrypts
  the hop, and verified TLS to a forwarded port fails on the certificate's hostname.
  The auth server warns at startup about a non-loopback DSN without TLS; leave
  `storage.require_tls` off and expect the warning.
- **The auth database backup is useless without the master key.** The key seals signing
  keys and client secrets, so back it up with the database, not separately.

Migrations are explicit: `auto_migrate` off, and a one-shot `zeroauthy migrate` before
the containers are recreated. The migrations are forward-only, so take a backup first
and treat the pre-upgrade dump as the rollback.

The seed bootstraps the tenant once (`seed_mode: create_only`) and then the database is
the truth, so an edit to the seed reaches a running deployment only when an operator
applies it deliberately. A seed assigns no roles: the first administrator's role is a
Management API call.

## The tunnel

The tunnel is one `ssh -R` forward, run as a container on the state host with
`restart: unless-stopped`, and it forwards **one port**: the database. User HTTP never
crosses it.

```bash
ssh -N -R <bridge-address>:<port>:localhost:5432 \
  -o ExitOnForwardFailure=yes \
  -o ServerAliveInterval=15 -o ServerAliveCountMax=3 \
  <user>@<public-host>
```

Three details decide whether it works:

- **Bind the address a container can reach.** A forward listens on the *public host's*
  namespace, and a container reaches that host through the Docker bridge gateway, not
  loopback. A socket bound to `127.0.0.1` is unreachable from inside a container. Bind
  the bridge address explicitly and allow the port from the Docker bridge range only,
  then check the listener rather than trusting the configuration: `ss -tln` on the
  public host must show the bridge address, never `0.0.0.0`.
- **Make a failed forward kill the client.** `ExitOnForwardFailure=yes` turns a forward
  that cannot bind into a visible restart loop instead of a live process with a dead
  tunnel. Server-side `ClientAliveInterval` and `ClientAliveCountMax` expire the stale
  sessions a reboot leaves behind, which otherwise hold the port and block the new
  forward.
- **`GatewayPorts` decides what a forward may bind.** With the OpenSSH default
  (`no`), `-R` binds loopback on the far side and the container cannot reach it; with
  `clientspecified`, the client chooses and can name the bridge address. That is a host
  sshd setting, so it is an operator change, not part of a deploy.

## The edge takes no writes

The ingest side owns the only write route. The edge turns both off in its config
file, so the route does not exist there at all:

```yaml
ingest:
  accept_writes: false

mcp:
  accept_reads: false
```

Both keys are file-only, like every other non-secret setting: an environment
variable cannot turn a write route back on in a process that was started without
one. A token carrying `ingest:write` then has nothing to call on the public
instance, which is a smaller surface than a route that parses a body and refuses
it.

## The tunnel service, and what each setting prevents

`docker/deploy/tunnel.compose.yaml` runs the forward as a container on the state
host, under the `tunnel` profile. The image's entrypoint already passes
`ExitOnForwardFailure=yes` and the server-alive options, so the compose file
supplies the addresses and the key rather than the flags.

Its health check (`docker/deploy/healthcheck-tunnel.sh`) reports three states
rather than one, because "the ssh process is alive" and "the forward is bound"
are different facts and only the second one is useful:

| Exit | State | What it means |
| --- | --- | --- |
| 0 | client running, port bound | the far side can reach the database |
| 2 | no client process | the container should restart; read its log |
| 3 | client running, port not bound | a stale far-side session holds the port, or `GatewayPorts` refused the address |

A check that only looks for the process reports success for a dead tunnel, which
is the failure worth catching.

## Operator steps for the far side

Run these once on the public host. They are not part of a deploy, and the sshd
change needs a deliberate decision: it affects every forward the machine accepts.

1. **Let a forward choose its bind address.** In the host's `sshd_config`:

   ```text
   GatewayPorts clientspecified
   ClientAliveInterval 30
   ClientAliveCountMax 3
   ```

   Success: `sshd -T | grep -E 'gatewayports|clientalive'` reports
   `gatewayports clientspecified` and the two client-alive values, after a reload.

2. **Allow the forwarded port from the Docker bridge only.**

   ```bash
   sudo ufw allow from 172.16.0.0/12 to any port <tunnel-port> proto tcp
   ```

   Success: `sudo ufw status numbered` shows the rule scoped to `172.16.0.0/12`,
   not `Anywhere`.

3. **Confirm the bind address the tunnel should use.**

   ```bash
   ip -4 addr show docker0 | grep inet
   ```

   Success: one address in the bridge range. That address is `TUNNEL_BIND_IP` in
   the untracked `tunnel.env`.

4. **Start the tunnel on the state host, then check the listener on the far side.**

   ```bash
   docker compose -f tunnel.compose.yaml --env-file tunnel.env --profile tunnel up -d
   ssh <user>@<public-host> 'ss -tln | grep <tunnel-port>'
   ```

   Success: the listener line names the bridge address, never `0.0.0.0`.

5. **Prove the container's own view.** Its health check should report state 0:

   ```bash
   docker inspect --format '{{.State.Health.Status}}' <tunnel-container>
   ```

   Success: `healthy`.

### After a reboot, when the forward will not bind

A reboot kills the state host's client but the far side's sshd may not notice,
and the stale session keeps holding the port. The new forward then exits with
`remote port forwarding failed`, which the restart policy turns into a visible
loop rather than a silent failure. Expire the stale session on the far side
rather than killing processes by guesswork: with `ClientAliveInterval` set, sshd
drops it within the configured window, and the tunnel's next restart succeeds.

## Size the containers to the host

The public host is usually the constrained one, often without swap and often already
serving other sites. Measure the idle footprint and leave a multiple of it:

| Service | Measured idle | Cap in the tracked file |
| --- | --- | --- |
| `api` | ~31 MiB | 256 MiB |
| `web` | ~16 MiB | 128 MiB |
| `auth` | ~63 MiB | 256 MiB |

Set `memswap_limit` equal to `mem_limit` so the cap is real rather than a hint, add a
swap file so a spike slows the box instead of killing the proxy, and cap container logs
by size: the default log driver grows without bound, and the disk is shared. If the host
also runs a database of its own, that is the component to watch — it is the one that
scales with the corpus.

The API exposes an opt-in profiling listener for exactly this measurement:

```bash
docker compose exec api /tributary serve --pprof --pprof-addr 0.0.0.0:6060
```

It is off unless the flag is given, and it binds loopback by default. Publishing it is a
deliberate temporary step for a profiling session, never a permanent route.

## Deploying a version

One command deploys one release to both sides: it verifies the release artifacts, pins
their digests, migrates both databases, recreates the state side then the public side,
and proves the seams — container health, `/readyz` ok **and** reporting the deployed
version on both sides, the web app answering with its content-security policy, and the
auth host's discovery document naming the expected issuer. It stops at the first failure
and prints the digests to roll back to.

`/readyz` reporting a version is what makes that check possible: `serve` starts and
answers `/healthz` even when the schema is behind, so health alone would report success
for a broken deploy.

## Operator checklist, once per host

These are not part of a deploy. A version bump must never be able to restart the proxy
that serves every other site on the machine.

- [ ] DNS records for the app host and the auth host point at the public host.
- [ ] The ingress has a 443 vhost per host, each with its own certificate lineage, and
      both forward to the containers by their unique names rather than a bare service
      alias another stack also defines.
- [ ] The auth host's vhost preserves the original `Host` header and appends
      `X-Forwarded-For`, which is what `trust_proxy_headers` reads.
- [ ] The auth server's console host (its `system_host`) is **not** routed publicly; reach
      it over an SSH local forward when you need it.
- [ ] The firewall allows the forwarded database port from the Docker bridge range only.
- [ ] The host sshd has `GatewayPorts clientspecified` and client-alive settings, and the
      listener address has been checked with `ss -tln`.
- [ ] A swap file exists, and `docker info` reports the log driver the compose file sets.

## What this shape costs

- **The tunnel is on the sign-in path.** Sessions and auth state live at the far end, so
  a tunnel or database outage is also a sign-in outage. An auth process at the edge does
  not change that, because the token exchange writes there too.
- **Every database round trip crosses the internet.** One query is one or two round
  trips; a long research job makes many. Correctness is unaffected, perceived latency is
  not, which is why the API caches a session read in front of the store.
- **The corpus host must be reachable by the public host.** That is one SSH key and one
  outbound connection, not an inbound rule.
