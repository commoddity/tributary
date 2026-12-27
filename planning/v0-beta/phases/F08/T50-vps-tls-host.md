# T50 — Deploy the VPS TLS host

**Status**: Done
**Feature**: F08
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T114, T87
**Next**: T51
**Layer**: L6
**Behavior change**: yes
**Irreversible**: yes
## Description

Path: the beta instance answers over HTTPS with a tracked, host-agnostic deployment
file. The VPS runs the static web app, the Tributary API and zeroauthy as stateless
processes with explicit memory caps and size-capped logs; the ingress that already
serves other sites terminates TLS for an app host and a separate auth host. `/readyz`
reports the running version so a deploy can prove which build answers. Ingress vhosts,
certificate SANs and host settings are an operator checklist, never part of a deploy.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F08 intent | |
| 2026-12-27 | revised | Pending | Pending | reshape for the split topology, memory caps and the version field | |
| 2026-12-27 | planned | Pending | Planned | execution plan filled on v0b-F08-T50-vps-tls-host | |
| 2026-12-27 | started | Planned | InProgress | execution began on the task branch | |
| 2026-12-27 | completed | InProgress | Done | tracked deployment file, version probe and docs; `make verify` green | |

## Requirements

- [ ] A tracked deployment Compose file defines web, api and auth only (no database
      service), pins every image by digest, sets a hard memory cap with an equal swap
      limit per service, caps container logs by size, and carries placeholder hostnames
      only; a tracked example env file carries no secrets.
- [ ] `/readyz` reports the running version, documented in `backend/openapi.yaml`, with a
      test proving the field is present and matches the stamped build.
- [ ] zeroauthy runs as a plaintext internal listener behind the TLS-terminating ingress,
      trusting forwarded headers only from the proxy, with the issuer equal to the
      discovery document and carrying no port.
- [ ] The HTTPS URL serves the web app, API and auth; sign-in works with an
      admin-created user.
- [ ] An operator checklist documents the ingress vhosts, the separate certificate
      lineage and the host settings, and states that a deploy never touches them.
- [ ] Auth configuration changes pause for an explicit human yes; the local stack keeps
      its loopback default.
- [ ] No other project's containers or sites are touched.
- [ ] `make verify` green.

## Verification

- `make verify` green; the tracked Compose file parses with its example env file.
- Manual: HTTPS sign-in verified on the VPS.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Auth configuration changes are irreversible; stop and ask before editing any auth or
  public-binding setting.
- The memory caps come from measured idle footprints, not guesses: the API, the static
  web server and the auth server each need roughly a quarter of the cap assigned.
- Required reading before starting F08 and especially database optimization:
  1. [ParadeDB performance tuning overview](https://www.paradedb.com/docs/operate/performance-tuning/overview)
  2. [ParadeDB relevance tuning](https://www.paradedb.com/docs/reference/full-text/relevance-tuning)
  3. [ParadeDB configuration and tuning](https://deepwiki.com/paradedb/paradedb/7.5-configuration-and-tuning)
  4. [ParadeDB faceted search and RAG](https://deepwiki.com/paradedb/sqlalchemy-paradedb/5.3-faceted-search-and-rag)
  5. [ParadeDB indexing and data-modeling strategies](https://medium.com/@firmanbrilian/indexing-and-data-modeling-strategies-in-paradedb-for-scalable-query-performance-ee9cbf022df6)
  6. [RAG parameter tuning](https://dev.to/wonderlab/rag-series-3-tuning-these-4-parameters-to-go-from-it-works-to-it-works-well-2kp6)

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-27
**Codebase snapshot:** T114 closed (leak boundary in `make verify`). `backend/server/server.go` serves `/readyz` as `{"checks":[{"name","status"}]}` with no version; `buildinfo.Version()` exists and is used by `tributary-cli version` and the research debug bundle only. `backend/openapi.yaml` documents `/healthz` and `/readyz` without a body schema. Releases publish `ghcr.io/commoddity/tributary` and `ghcr.io/commoddity/tributary-web`, digest-pinned in the release body. The home stack (operator-owned, outside the repo) is the pattern for a deployment Compose file: `restart: unless-stopped`, healthchecks, `env_file`, digest pins.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F08
**Task:** T50
**Behavior change:** yes
**Irreversible:** yes

### Context for executor

Two deliverables. First, the API must be able to say which build is answering: `/readyz` gains a `version` field from `buildinfo`, documented in the OpenAPI spec, so a deploy can prove both sides run one release on a shared schema. Second, the tracked deployment file the VPS will use: web, api and auth only (the database is at home), every image digest-pinned, hard memory caps with equal swap limits, size-capped logs, placeholder hostnames, and a tracked example env file with no secrets.

Key paths: `backend/server/server.go` (`readyz`, `checkStatus`), `backend/server/server_test.go` (the readyz table test asserts exact bodies), `backend/openapi.yaml`, `docker/deploy/compose.yaml` (new), `docker/deploy/.env.example` (new), `docker/deploy/tributary.yaml` (new config overlay), `docs/src/content/docs/self-hosting/split-deployment.md` (new page plus `docs/astro.config.mjs` sidebar), `.github/dependabot.yml` and `scripts/lint-release-config.py` (`/docker/deploy` becomes a watched docker directory).

Invariants:
- The leak check from T114 scans `docker/deploy/**` and the new docs page, so every host there must be a placeholder or an allowed third-party host (`ghcr.io` is allowed).
- No `db` service in the VPS compose: the database is reached over the tunnel (T52) and the API's `TRIBUTARY_DB__URL` points at the forwarded port.
- Caps come from measurement: the API, the static web server and the auth server each measured 31/16/63 MiB idle, so 256/128/256 MiB caps leave roughly four times the idle footprint.
- `docker compose config -q` with the example env file must parse in CI; no secret in a tracked file.

### Steps

1. **S1 — Report the running version from `/readyz`.** Add `Version` to the readiness response (`{"version":"vX.Y.Z","checks":[…]}`) sourced from `buildinfo.Version()`, update the readyz table test's expected bodies, and document the response shape in `backend/openapi.yaml`.
   → verify: `go -C backend test ./server -run Readyz` fails before the change (body has no `version`) and passes after; `go -C backend test ./api -run TestRoutesMatchSpec` passes.

2. **S2 — Add the tracked VPS deployment file and its example environment.** New `docker/deploy/compose.yaml` with services `web`, `api`, `auth`: digest-pinned images from the release, `restart: unless-stopped`, per-service `mem_limit`/`memswap_limit` (api 256 MiB, web 128 MiB, auth 256 MiB), `logging` with `max-size: 10m` and `max-file: "3"`, healthchecks (api via `/tributary health`, web via a node fetch, auth via its own `/readyz`), no `db` service, no published ports except loopback-bound debug ports, and `TRIBUTARY_CONFIG` naming a container-path list. New `docker/deploy/.env.example` listing every variable with placeholders. New `docker/deploy/tributary.yaml` overlay: `http.listen 0.0.0.0:8080`, `ingest.accept_writes: false` is **not** set here (T113 owns that key), identity/web_auth issuers pointing at a placeholder auth host.
   → verify: `docker compose -f docker/deploy/compose.yaml --env-file docker/deploy/.env.example config -q` exits 0; `make lint-deploy-hosts` clean; `make lint-release` clean after the Dependabot change.

3. **S3 — Teach the release lint and Dependabot about the new directory.** Add `/docker/deploy` to `.github/dependabot.yml` and to `scripts/lint-release-config.py`'s pinned docker-directory list, with its selftest fixture updated.
   → verify: `python3 scripts/lint-release-config.py --selftest` clean with the new expected list; `make lint-release` clean.

4. **S4 — Document the split deployment and the operator checklist.** New `docs/src/content/docs/self-hosting/split-deployment.md`: the shape (app host plus remote Postgres over a persistent reverse tunnel), the two hostnames and the separate certificate lineage, the memory caps and the sizing rule, and an operator checklist for the ingress vhosts, certificate SANs and host settings that a deploy never touches. Add the sidebar entry in `docs/astro.config.mjs`.
   → verify: `make docs` builds; `make lint-deploy-hosts` clean (placeholders only).

### Tests to add
- `backend/server/server_test.go`: the readyz table gains expected bodies carrying `version`; a case asserts the stamped version appears (the package test binary is unstamped, so assert `"dev"`).

### Commit subjects
1. `V0B F08 T50 S1 Report the running version from the readiness probe.`
2. `V0B F08 T50 S2 Add the tracked VPS deployment file and example environment.`
3. `V0B F08 T50 S3 Watch the deployment directory for image updates.`
4. `V0B F08 T50 S4 Document the split deployment and its operator checklist.`

### Verify commands
- `go -C backend test ./server ./api`
- `docker compose -f docker/deploy/compose.yaml --env-file docker/deploy/.env.example config -q`
- `make verify`

### Risks / pitfalls
- The readyz body is asserted exactly by a table test; update the expectations in the same slice or the suite fails.
- `docker/deploy/compose.yaml` is in the leak check's scope, so a real registry path is fine (`ghcr.io`) but a real hostname is not.
- Adding a Dependabot directory without updating `lint-release-config.py`'s pinned list fails `make lint-release`.

### Pause points
- **Pause — auth configuration.** The deployment config names an issuer and an audience for zeroauthy. The values are placeholders here, but the file is the shape of an auth configuration change; stop for an explicit yes before the first real issuer is written into an operator file.
- **Pause — irreversible.** `Irreversible: yes` because the task's manual proof publishes a host; the tracked work is revertible, the deployment is not. Stop before any operator step that touches the VPS.

### Out of scope
- The tunnel itself (T52), the write-surface gate (T113), the deploy command (T115).
- A real certificate, a real hostname or a real secret: those live in the operator's untracked files.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F08 T50 S1 Record the VPS TLS host plan. | 7f9de6c6 |
| S2 | V0B F08 T50 S2 Report the running version from the readiness probe. | 0e5cc43e |
| S3 | V0B F08 T50 S3 Add the tracked VPS deployment file and example environment. | ffc8b5ac |
| S4 | V0B F08 T50 S4 Watch the deployment directory for image updates. | fc69bbd9 |
| S5 | V0B F08 T50 S5 Document the split deployment and its operator checklist. | f0dc74c5 |
| S6 | V0B F08 T50 S6 Record close-out for the VPS TLS host. | — |

## Learnings

- A deployment seed is only correct if the auth server accepts it: three field
  names differ from what the docs suggest (`scopes` on a client grant, connection
  options at the connection level rather than under `options`, and a secret
  required on every `client_secret_post` client). Running `zeroauthy serve` with
  the seed against `memory://` is the cheapest way to prove a tracked seed.
- `env_file: .env` in Compose fails `config` when the file is absent, which makes a
  tracked example unusable as the only environment. `env_file` with `required:
  false` (Compose v2.24+) lets the same file parse with placeholders and run with
  the real file present.
- `serve` answers `/healthz` even when the schema is behind, so a deploy that gates
  on health alone reports success for a broken release. `/readyz` carrying the
  version is what makes the check meaningful, and both API tests that asserted the
  old body shape had to move with it.

## Manual test

Local, no VPS required:

```bash
docker compose -f docker/deploy/compose.yaml --env-file docker/deploy/.env.example config -q && echo compose-ok
make lint-deploy-hosts
go -C backend test ./server -run Ready -v
```

Success: `compose-ok`; `check-deploy-hosts: clean`; both readyz tests pass and the
response carries `"version"`.

Prove the probe reports a stamped build:

```bash
go -C backend run -ldflags "-X github.com/commoddity/tributary/backend/buildinfo.version=v0.0.0-test" ./cmd/tributary serve &
curl -s http://127.0.0.1:8080/readyz | head -c 120
```

Success: the body starts `{"version":"v0.0.0-test"`.

Validate the tracked seed against the auth server:

```bash
cp docker/deploy/seed.example.yaml /tmp/seed.yaml
printf '%s' "$(head -c 32 /dev/urandom | base64)" > /tmp/master.key
cat > /tmp/za.yaml <<'EOF'
server: {listen: "127.0.0.1:18450", system_host: "system.localhost:18450"}
storage: {dsn: "memory://"}
security: {master_key_file: /tmp/master.key}
seed: /tmp/seed.yaml
EOF
docker run --rm -v /tmp:/tmp -p 18450:18450 ghcr.io/occupysaas/zeroauthy:1.0.0 serve -c /tmp/za.yaml
```

Success: the log line `applied seed` with `tenants:1`, then `listening`.

On the public host: sign in over HTTPS with an admin-created user.
