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

## The forwarded database port

This page does not define the tunnel. It is part of the host's own networking, and a
second forward competing for the same port is worse than none. What the deployment
needs is one property:

- **A Postgres port reachable from the edge's containers**, carrying only the database.

Everything else about the forward is the operator's choice: which machine initiates
it, which client supervises it, and how it restarts. Two consequences of that boundary
are worth knowing, because they are what break first:

- **The listener must be reachable from a container, not just from the host.** A
  forward created on the far side listens in that host's network namespace, and a
  container reaches the host through its network's gateway rather than loopback, so a
  socket bound to `127.0.0.1` is invisible to the API. A socket bound to `0.0.0.0` is
  reachable from **every** network on that host, which is convenient and is why the
  firewall rule is not optional. Confirm the address with `ss -tln` rather than trusting
  the configuration.
- **`GatewayPorts` decides what a `-R` forward may bind, and the three values differ.**
  `no` (the default) forces a loopback-only bind and ignores what the client asks for.
  `clientspecified` honours the client's requested address, so `-R 127.0.0.1:…` stays on
  loopback. `yes` forces `0.0.0.0` regardless of the request. A host set to `yes`
  therefore publishes a forward on every interface even when the client asked for
  loopback, and the scoped firewall rule is the only thing limiting who may connect.
- **A failed forward must kill the client.** A forward that cannot bind leaves the SSH
  process alive with a dead tunnel, which looks identical to a healthy process. Set
  `ExitOnForwardFailure=yes` so it becomes a visible restart, and server-side
  `ClientAliveInterval` so the stale sessions a reboot leaves behind expire instead of
  holding the port.

The connection string is the same either way: the API's `TRIBUTARY_DB__URL` points at
the forwarded port, and `sslmode=disable` is correct because the transport is already
encrypted. Verified TLS to a forwarded port fails on the certificate's hostname, so do
not "fix" the missing TLS.


## Size the containers to the host

The public host is usually the constrained one, often without swap and often already
serving other sites. Measure the idle footprint and leave a multiple of it:

| Service | Measured idle | Cap in the tracked file |
| --- | --- | --- |
| `api` | ~31 MiB | 256 MiB |
| `web` | ~16 MiB | 128 MiB |
| `auth` | ~63 MiB | 256 MiB |

Set `memswap_limit` equal to `mem_limit` so the cap is real rather than a hint, and cap
container logs by size: the default log driver grows without bound, and the disk is
shared. If the host also runs a database of its own, that is the component to watch — it
is the one that scales with the corpus.

**Assume the host has no swap.** Many small hosts do not, and a host that forbids a swap
file will not gain one because a deployment wants a cushion. Without swap there is no
slowdown phase: memory pressure is an out-of-memory kill, decided at once. Three
consequences shape the sizing:

- **A container over its own cap is killed inside its cgroup**, which is contained and
  visible: `docker inspect` reports `OOMKilled`, and `restart: unless-stopped` brings it
  back. Read the restart count as the symptom.
- **Host-wide pressure picks a victim globally**, and the shared ingress is a candidate.
  That takes down every site on the machine, not just this deployment, which is why the
  caps are the only real protection rather than a nicety.
- **Nothing large belongs on the host.** A build step, a database, an index rebuild or a
  dump is the most likely source of a spike, so the deployment pulls images rather than
  building them, and the database lives elsewhere.

Treat the first `OOMKilled` as the signal to enlarge the host. A swap file is not the
fix, and a host that refuses one is telling you it was never the plan.

The API exposes an opt-in profiling listener for exactly this measurement:

```bash
docker compose exec api /tributary serve --pprof --pprof-addr 0.0.0.0:6060
```

It is off unless the flag is given, and it binds loopback by default. Publishing it is a
deliberate temporary step for a profiling session, never a permanent route.

## Deploying a version

One command deploys one release to both halves:

```bash
make deploy VERSION=v0.1.0            # deploy
make deploy-dry-run VERSION=v0.1.0    # print every action, change nothing
```

It reads the published release, verifies the CLI asset against `checksums.txt`, pins
the three image digests, then walks the order below and stops at the first failure.

| Step | Why it is in this position |
| --- | --- |
| Back up both databases | A migration that goes wrong is only recoverable from a dump taken first |
| Migrate the corpus database | `serve` starts and answers `/healthz` even when the schema is behind, so the migration cannot wait for a health check to reveal it |
| Migrate the auth database | zeroauthy's migrations are forward-only, so the pre-upgrade dump is the rollback |
| Recreate the state host's API | The side with no users moves first |
| Recreate the edge stack | Beta users see the new version only once the writer already agrees with the schema |
| Check the seams | Both sides report the same version, the web app answers with its policy header, and the auth host's discovery names the expected issuer |

A failure prints the side that moved and the digests to roll back to, so a half-deployed
pair is never mistaken for a finished one. The command never touches the ingress, the
certificates or a host setting: a version bump must not be able to restart the proxy that
serves every other site on the machine.

`/readyz` reporting a version is what makes the check meaningful. A release deployed
without it would pass a health check while serving a schema it does not understand.



One command deploys one release to both sides: it verifies the release artifacts, pins
their digests, migrates both databases, recreates the state side then the public side,
and proves the seams — container health, `/readyz` ok **and** reporting the deployed
version on both sides, the web app answering with its content-security policy, and the
auth host's discovery document naming the expected issuer. It stops at the first failure
and prints the digests to roll back to.

`/readyz` reporting a version is what makes that check possible: `serve` starts and
answers `/healthz` even when the schema is behind, so health alone would report success
for a broken deploy.

## Where the schedule runs

The importer is a **host binary**, not a container image, so the schedule is a host
process on the state side. `docker/deploy/tributary-ingest.service` is a systemd user
unit that runs:

```bash
tributary-cli import sync <export-url> --every 24h --full-every 168h \
  --state <dir>/state.json --cache <dir>/cache --config <dir>/tributary.yaml
```

Three properties make it safe to leave running:

- **It is the only fetch egress.** The API has no outbound page fetch and no exec path
  to the importer; fetching and extraction happen in this process.
- **It cannot overlap itself.** Each run takes an exclusive lock on its state
  directory, so a slow run cannot start a second one behind it.
- **It resumes.** The watermark and resume cursor live beside the state file, so a
  restart continues from where it stopped rather than re-walking the whole export.

Keep the state and cache directories outside the working tree and outside a container
image: they hold corpus-derived state, and a restart that loses them re-imports
everything.

The edge runs **no** schedule, and `ingest.accept_writes: false` in its config means it
would have nowhere to write one. `make lint-ingest` proves both facts.

## Backing up both databases

A split deployment keeps every piece of state in one Postgres instance, which makes the
backup simple and one thing non-negotiable: the **auth master key** travels with the
dump. The key seals the auth server's signing keys and client secrets, so a database
dump without it restores into an auth server that cannot decrypt its own grants. That
looks like a corrupt database and is not one.

Two targets, one schedule, on the state host:

| Target | Database | What it holds |
| --- | --- | --- |
| corpus | the main database | documents, chunks, embeddings, sessions, usage |
| auth | `zeroauthy` | tenants, clients, users, roles, grants |

The bundle also carries the config files and the master key, because the three are only
useful together.

- **Retention** is 7 daily plus 4 weekly, with the older dumps pruned on each run.
- **The verify is non-destructive.** Each run restores the dumps into a throwaway
  ParadeDB container, runs COUNT and smoke queries against it, and destroys it. The
  production volume is never the target of a verify.
- **A failed verify exits non-zero** and writes that to the status file and the log, so
  a scheduled run that silently stopped working is visible.
- **Dumps go to a gitignored local directory.** Nothing is uploaded, and nothing in the
  dump directory is tracked.

The edge is not backed up at all: it holds no state, so recreating a container rejoins
the same database.

### Restoring into a fresh volume

Restore into a **fresh volume**, never over the live one. The order matters because the
auth server cannot start before its database exists, and the key has to be in place
before it can read that database.

1. Create an empty volume for the database and start a ParadeDB container on it.
2. Restore the corpus dump, then the auth dump, with `pg_restore`.
3. Put the master key where the auth container reads it, with the same path it uses in
   normal operation.
4. Start the state side, then the edge.
5. Check `/readyz` on both sides and sign in with an existing account.

Success is a working instance, not a running container: `/readyz` reports the deployed
version and the sign-in that uses the restored account succeeds. A restore that skips
the key fails at step 4 with an auth server that cannot decrypt its own grants.

## Branding the auth pages

The hosted login pages can match the app: the app's dark page behind a panel in the
app's card colour, white text, a white wordmark and the app's body face. One tracked
script applies it, and the values live in `docker/deploy/auth-branding.json`:

```bash
AUTH_BASE=https://auth.example.test \
AUTH_CLIENT_ID=... AUTH_CLIENT_SECRET=... \
APP_ORIGIN=https://app.example.test SITE_NAME="The Instance's Own Name" \
scripts/auth-branding.sh
```

The client is an M2M application holding `read:branding`, `update:branding` and
`create:branding`; the tracked seed grants them to `tributary-admin`. `DRY_RUN=1`
prints every write instead of sending it.

Three properties make it safe to re-run after a deploy:

- **It reads before it writes.** A second run finds the branding and the theme
  already matching and sends no write, so a deploy cannot accumulate a theme per
  release. It finishes by reading the branding and the active theme back and failing
  if the server does not hold what the file asks for — the failure that once shipped a
  white login panel, because the branding had landed and the theme write was refused
  for a missing `create:branding` scope and nothing said so.
- **`SITE_NAME` renames the tenant**, which is the line the auth pages print above the
  form. It is read from the environment rather than the tracked JSON so a real name is
  never committed; without it the pages keep the name the seed gave them. Set the same
  name in the app's Branding section so the tab, the page title and the login page agree.
- **The images are the app's own routes.** The wordmark, the favicon and the body
  face are `/v1/branding/logo`, `/v1/branding/favicon` and `/fonts/…` on `APP_ORIGIN`,
  requested with `tone=dark` so the mark is white on the dark panel. There is no
  second upload to keep in step with the admin panel.
- **One font, not two.** The auth server's hosted login applies a single family to
  the whole page and cannot give the heading its own, so the panel uses Chivo
  throughout and the heading is distinguished by size and weight. The wordmark is an
  image, so it keeps the display face.

The login heading and description are set through custom text, because the auth
server's layout hard-codes the subtitle colour and it is illegible on a dark panel.
Clear the overrides with `PUT {}` on `/api/v2/prompts/login/custom-text/en` to
return to the built-in wording.

## Stopping a sign-in flood

Two layers, and neither replaces the other. The ingress refuses a burst from one
address before the request reaches the auth process, which makes a scripted flood
cheap to answer; the auth server counts failures per identity and locks the
account out, which is what stops a slow guess spread over days.

The ingress half is tracked, in two files, because `limit_req_zone` belongs in
`http {}` and a zone declared in a `server {}` block is a configuration error:

| File | Include it from | Holds |
| --- | --- | --- |
| `docker/deploy/nginx/limits.conf` | the `http {}` block | the zones, and the two `*_status 429` lines |
| `docker/deploy/nginx/site-limits.conf` | each `server {}` block | the limited locations |

| Zone | Rate | Applied to | Why this number |
| --- | --- | --- | --- |
| `auth_login` | 12r/m, burst 8 | `/u/`, `/oauth/token` | A person retypes a password a few times; a loop is refused |
| `auth_api` | 120r/m, burst 40 | `/api/v2/` | The console and the Management API are chattier, and stay behind the console host |
| `app_auth` | 60r/m, burst 20 | `/v1/auth/` | The browser's own session and callback routes |

`limit_conn` caps the connections one address may hold, so a flood cannot also
exhaust the connection table. Both limits answer `429` with a `Retry-After`, and
every limited location sets that header itself: `add_header` is inherited only
when the child block has none.

The auth server's half is already on and needs no file: ten failed sign-ins block
that identity for thirty days, and its Authentication API routes carry a
per-address token bucket. Raise the ingress numbers only with the auth server's
policy in view, or the outer wall becomes the looser one.

`make lint-deploy` reads both files and refuses a loosened login rate, a location
naming an undeclared zone, a limited location without its `Retry-After`, and any
file that names a host, a certificate or an address.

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
- [ ] The database port is reachable from this host's containers, and the firewall
      allows it from the Docker bridge range only.
- [ ] The forward's listener address has been checked with `ss -tln` rather than assumed.
- [ ] `scripts/auth-branding.sh` has been run once against the auth host, and the
      login page shows the dark panel with the instance's own wordmark.
- [ ] Every service carries a memory cap with an equal swap limit, and `docker info`
      reports the log driver the compose file sets. A host without swap needs no swap
      file: the caps are the protection.
- [ ] `docker/deploy/nginx/limits.conf` is included from `http {}` and
      `site-limits.conf` from each `server {}`, and `nginx -t` passes after the reload.
      A limited route answers `429` with `Retry-After` under a short loop from one
      address.

## What this shape costs

- **The tunnel is on the sign-in path.** Sessions and auth state live at the far end, so
  a tunnel or database outage is also a sign-in outage. An auth process at the edge does
  not change that, because the token exchange writes there too.
- **Every database round trip crosses the internet.** One query is one or two round
  trips; a long research job makes many. Correctness is unaffected, perceived latency is
  not, which is why the API caches a session read in front of the store.
- **The corpus host must be reachable by the public host.** That is one SSH key and one
  outbound connection, not an inbound rule.
