# T11 — Home-server Compose project and stack config

**Status**: Done

> Superseded: the personal home stack now lives outside this repo in the operator's own directory; `docker/home/` and `scripts/lint-home-compose.py` were removed in T12 S2.
**Feature**: F03
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T07
**Next**: T12
**Layer**: L4
**Behavior change**: yes
**Irreversible**: no

## Description

Path: home Compose up. A single namespaced Docker Compose project on the Ubuntu home
server runs `tributary-backend` (Go API), `tributary-auth` (zeroauthy), `tributary-db`
(ParadeDB, volume `tributary-prod-db`), and the built Vue web app, with pin digests,
`restart: unless-stopped`, healthchecks, the shared `proxy` network, and ollama/fakeembed
only as an optional profile. Existing `make dev-up` and the scratch DB path stay
untouched.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F03 intent | |
| 2026-12-17 | planned | Pending | Planned | execution plan filled on v0b-F03-T11-home-compose-stack | |
| 2026-12-17 | started | Planned | InProgress | execution began on the task branch | |
| 2026-12-17 | completed | InProgress | Done | home compose stack, home check and operator targets landed; `make verify` green | |

## Requirements

- [ ] A home Compose file defines the `tributary-*` services with the shared `proxy`
      network, pin digests, `restart: unless-stopped`, and healthchecks; the DB uses the
      new volume `tributary-prod-db`, never the scratch volume.
- [ ] The stack starts sign-in against the home auth server with an admin-created user;
      `.env` stays gitignored and an example env file is tracked without secrets.
- [ ] ollama/fakeembed are reachable only through an optional profile; production
      embeddings use the configured DeepInfra endpoint, never fakeembed/ollama.
- [ ] `make dev-up`, `make verify` and integration tests are unchanged on the scratch
      DB; any optional target uses explicit config only.
- [ ] Tests or config checks for the Compose change; the home stack comes up and
      survives a container restart with data intact.

## Verification

- `make verify` green; home stack brought up manually and restarted with data intact.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `local-stack.mdc`: do not touch other projects' containers on the home server,
  and never delete the scratch volume or the legacy `docker/compose/data/` directory.
- Privacy: no corpus specifics in tracked files, logs or docs.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-17
**Codebase snapshot:** F02 closed and PR #61 open. Current local stack:
`docker/compose/compose.yaml` (project `tributary`, services `db`, `tributary`,
`web`, optional `ollama` profile) plus `compose.dev.yaml`,
`compose.auth.yaml`, `tributary.container.yaml`, `tributary.auth.yaml`.
`docker/auth/compose.yaml` is a separate project (`tributary-auth`, zeroauthy
`1.0.0-rc.2` digest, `memory://`, seed `docker/auth/seed.yaml`, its own seeded
users). `scripts/dev-up.sh` drives the local path; `make dev-up` stays untouched.
No home Compose file exists. `backend/cmd/tributary/compose_stack_test.go`
parses `docker/compose/compose.yaml` and `docker/auth/seed.yaml`.
`Makefile` has `COMPOSE`, `stack-*`, `auth-*`, `db-*` targets all pointed at
`docker/compose/compose.yaml`. Dependabot watches `/docker/compose` and
`/docker/auth`. `.gitignore` ignores `.env`, `.env.*` (except `*.example`),
`docker/auth/certs/`, and `docker/compose/compose.override.yaml`.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F03
**Task:** T11
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Add a home-server Compose project (`docker/home/compose.yaml`, project name
`tributary-home`) with namespaced services `tributary-backend`, `tributary-auth`,
`tributary-db`, `tributary-web`, and an optional `tributary-cli` helper for
migrations/ingest later, plus optional `ollama`/`fakeembed` profiles that
production never uses. The DB uses a new named volume `tributary-prod-db` (not
the scratch `tributary-db`), binds the shared external `proxy` network, pins
every image by digest, sets `restart: unless-stopped`, and declares
healthchecks. Existing `make dev-up`, `make verify`, and integration tests stay
on the scratch stack untouched.

Binding design (the intent fixes the names and volumes; this plan fixes the
layout so T12/T13 can follow it):

- File: `docker/home/compose.yaml`, project `name: tributary-home`.
- Services (all `restart: unless-stopped`, healthchecks, on `tributary-home`
  default network plus the external `proxy` network where edge access is
  needed):
  - `tributary-db`: `paradedb/paradedb:0.27.1-pg18@sha256:5b4acb9de782433c2c990d2285dcc66db7bf85a1f3b2bc2025ac4660408193e3`,
    `shared_preload_libraries=pg_search,pg_cron,pg_stat_statements`, `shm_size:
    1gb`, volume `tributary-prod-db:/var/lib/postgresql`, loopback port optional
    via `${TRIBUTARY_DB_BIND:-127.0.0.1}:5432:5432` (never a public bind by
    default), `pg_isready` healthcheck. Credentials come from `.env`
    (`TRIBUTARY_DB_PASSWORD`), never tracked.
  - `tributary-auth`: zeroauthy image pinned to the same digest as
    `docker/auth/compose.yaml`, its own profile-free service with the
    zeroauthy TLS env, seed mounted from tracked `docker/home/seed.yaml`
    (neutral home seed: separate client callbacks for the home web origin,
    `disable_signup: true`, min length 12, no tracked user passwords -> admin
    creates users in T12/proof; no default local reader/admin accounts
    required). Its storage is `memory://` and the seed applies at every start.
    A small bootstrap step or documented operator command assigns roles
    through the Management API; keep the seed and role assignment tracked and
    parameterized (no secrets), or document the admin invite flow. Bind the
    certs from a gitignored `docker/home/certs/` (created by `make home-certs`
    or the documented cert command), never tracked.
  - `tributary-backend`: released image
    `ghcr.io/commoddity/tributary:${TRIBUTARY_VERSION:-latest}` overrideable by
    digest via `${TRIBUTARY_BACKEND_IMAGE}`, `TRIBUTARY_CONFIG` merging a
    tracked container overlay `docker/home/tributary.container.yaml` (listen
    0.0.0.0:8080) over a gitignored operator config `docker/home/tributary.yaml`
    (or an operator path env), `/readyz` healthcheck, `depends_on` db healthy
    and auth healthy, secrets via `.env`
    (`TRIBUTARY_DB__URL`, `TRIBUTARY_EMBED__API_KEY`,
    `TRIBUTARY_MODELS__DEEPSEEK_API_KEY`, `TRIBUTARY_KEYS__ENCRYPTION_KEY`,
    `TRIBUTARY_IDENTITY__MANAGEMENT_CLIENT_SECRET`,
    `TRIBUTARY_WEB_AUTH__CLIENT_SECRET`). No `dev` build and no dependency on
    the scratch volume.
  - `tributary-web`: released image
    `ghcr.io/commoddity/tributary-web:${TRIBUTARY_VERSION:-latest}`, target
    `prod` baked into the image, `TRIBUTARY_API_ORIGIN=http://tributary-backend:8080`,
    healthcheck on `:5173`, on `proxy`.
  - `tributary-cli`: `profiles: ["tools"]` (or a `--profile tools` one-shot) with
    the released CLI image, `entrypoint: ["/tributary-cli"]`, same env/config
    as the backend, no ports, no restart, used by T12 for `migrate`/`import`.
  - `ollama` and `fakeembed`: `profiles: ["optional"]` only (never started by
    default), pinned digests, no production dependency; the production embed
    config in the home overlay points at DeepInfra (never fakeembed/ollama).
- `docker/home/.env.example`: tracked, no secrets, documents the home
  variables (image/version overrides, DB password/URL, keys, auth secrets).
- `docker/home/README.md` or docs page `docs/src/content/docs/self-hosting/home-stack.md`
  (sidebar entry in `docs/astro.config.mjs`): how to create the gitignored
  `.env` and config, start/stop the home stack, the shared `proxy` network,
  the volume `tributary-prod-db`, the optional profile rule, and the
  persistent restart behavior. Neutral placeholders only.
- `Makefile`: home targets isolated from the dev targets, e.g.
  `home-config-check`, `home-up`, `home-down`, `home-logs`, using
  `docker compose -f docker/home/compose.yaml --env-file docker/home/.env` (or
  documented `--env-file`), and a `home-env-check` that rejects a missing
  gitignored `.env`. Do not alter `COMPOSE`, `dev-*`, `stack-*`, `auth-*`.
- `scripts/lint-home-compose.py` (or a Go test) wired into `make verify`:
  parse `docker/home/compose.yaml` and assert: project name; services
  `tributary-backend`, `tributary-auth`, `tributary-db`, `tributary-web`;
  each service `restart: unless-stopped` (except one-shot `tributary-cli`);
  every image pinned by `@sha256:`; volume name `tributary-prod-db` on the DB
  and no `tributary-db` or scratch volume; external `proxy` network; healthcheck
  on db/backend/auth/web; `ollama`/`fakeembed` only under profiles; no
  `fakeembed`/ollama in the backend default path; no secrets in tracked files;
  `--selftest` accept/reject cases. Add its row to `.cursor/rules/enforcement.mdc`
  and `make verify`/`verify-fast`, and update `local-stack.mdc`/`ci.mdc` with
  the home stack facts and the `docker` Dependabot dir `/docker/home` (add
  to `.github/dependabot.yml` only for tracked third-party digests in home;
  check `lint-release-config.py` docker-dir assertion and extend it with
  `/docker/home`).

Reality notes:
- `docker/auth/seed.yaml` uses local dev `127.0.0.1:5173` callbacks and seeded
  users. The home stack needs its own seed/callbacks for the home web origin
  and admin-created users; do not reuse local dev passwords in tracked home
  files.
- `docker/compose/compose.yaml` is the scratch dev stack and must not gain a
  home service; tests (`TestCompose_webService`) stay unchanged.
- F03 intent says "shared `proxy` network"; create it as an external network
  named `proxy` in the home compose file (operator creates it if absent,
  documented).
- T12's real corpus ingest is a paid operator run with a confirmed cap and is
  out of scope here; T11 only builds the stack, config checks, and docs.

### Steps

1. **S1 — Record the T11 plan.** This plan in the task file; status `Planned`.
   → verify: file contains `## Execution plan` and `Status: Planned`.
2. **S2 — Add the home Compose stack and tracked config/seed examples.**
   Write `docker/home/compose.yaml`, `docker/home/tributary.container.yaml`,
   `docker/home/seed.yaml`, `docker/home/.env.example`, `.gitignore` entry for
   `docker/home/.env` and `docker/home/certs/` if not covered (`.env*` and
   `docker/auth/certs/` already are; add home-specific paths as needed), and
   `docs/src/content/docs/self-hosting/home-stack.md` plus sidebar entry.
   → verify: `docker compose -f docker/home/compose.yaml --env-file
   docker/home/.env.example config -q` parses; `make verify` green.
3. **S3 — Add the home stack config check and operator targets.**
   Write the check script with `--selftest`, wire into `make verify` and
   `verify-fast`, add `home-*` Makefile targets, update `enforcement.mdc`,
   `local-stack.mdc`, `ci.mdc`, and Dependabot `/docker/home` (with
   `lint-release-config.py` updated if its docker-dir check changes).
   → verify: the new check fails on the old tree before the script exists;
   after the script, `make lint-home` / `make verify` green and selftest clean.
4. **S4 — Close-out (task-3-complete).** `make verify`, DoD, dialectic, INDEX
   `✅`, manual test, close-out commit. Record the home stack up/restart
   manual proof; if a live home stack cannot be brought up here, record local
   compose-config and check evidence and mark the manual stack proof for the
   operator.

### Tests to add

- `scripts/lint-home-compose.py --selftest` accept/reject cases for the home
  compose rules (pins, project name, volume, profiles, healthchecks,
  restart policy, no secrets), wired into `make verify`.
- Compose config validation (`docker compose ... config -q`) in the verify
  command or script.

### Commit subjects

1. `V0B F03 T11 S1 Record the home compose stack plan.`
2. `V0B F03 T11 S2 Add the home compose stack and config examples.`
3. `V0B F03 T11 S3 Add the home stack check and operator targets.`
4. `V0B F03 T11 S4 Record close-out for the home stack.`

### Verify commands

- `make verify`

### Risks / pitfalls

- Never reuse or mix `tributary-db` (scratch) and `tributary-prod-db` (home);
  keep the dev stack files and tests unchanged.
- Do not track `.env`, operator certs, or home config secrets; `.env.example`
  holds placeholders only.
- The `proxy` network is external; document creating it once on the home server.
- Images must be pinned by digest; the released GHCR images use version tags
  with digest overrides documented, and third-party images are pinned by digest.
- The home auth seed must not carry tracked production passwords; document the
  admin-created user flow for T12/T13 proof.

### Pause points

- none (no paid API run, no destructive migration, no auth policy change; the
  real home-server bring-up and later corpus ingest are operator-run and outside
  this local execution).

### Out of scope

- Real corpus ingest and paid embedding (T12), query/research/clarify proof
  (T13), VPS tunnel/deployment (F07), changing the scratch dev stack, moving
  local dev auth to the home stack.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F03 T11 S1 Record the home compose stack plan. | 8555a12 |
| S2 | V0B F03 T11 S2 Add the home compose stack and config examples. | 85ef489 |
| S3 | V0B F03 T11 S3 Add the home stack check and operator targets. | 7713b79 |
| S4 | V0B F03 T11 S4 Name the production database volume explicitly. | 28fcf71 |
| S5 | V0B F03 T11 S5 Record close-out for the home stack. | — |

## Verification

- `make verify`: green (golangci-lint, comment/boundary/numeral/subject/guard/channel/e2e/release/home checks, sqlc-check, unit tests, web lint/typecheck/test/build, go build, fixture terms).
- `make lint-home`: selftest clean (4 cases) and clean.
- `docker compose -f docker/home/compose.yaml --env-file docker/home/.env.example config -q`: exit 0.
- `go -C backend test ./cmd/tributary -run Health -v`: `TestHealthProbe` and `TestRunHealthProbe` pass.
- Runtime note: the live home server bring-up and restart persistence check are operator-run on the home server; local verification covers compose config, the contract check, and the health probe tests.

## Learnings

- The API image is `FROM scratch` with no shell or probe binary, so its Compose healthcheck calls the `tributary health` subcommand (which probes `/readyz` and exits non-zero otherwise). The web and auth images carry Node, so their healthchecks use `node -e "fetch(...)"`.
- zeroauthy does not expand environment variables in its seed YAML. The tracked `seed.example.yaml` holds neutral placeholders and the operator copies it to gitignored `docker/home/seed.yaml`; no secrets are tracked.
- Compose names a volume `<project>_<volume>` unless it sets `name:`; the home DB volume sets `name: tributary-prod-db` explicitly so the intent's volume name holds.
- `scripts/lint-release-config.py` pins the Dependabot docker directories; adding `/docker/home` requires updating that check and its selftest fixture together.

## Manual test

Local (no home server required):

```bash
docker compose -f docker/home/compose.yaml --env-file docker/home/.env.example config -q && echo compose-ok
make lint-home
go -C backend test ./cmd/tributary -run Health
```

Success: `compose-ok`, `lint-home-compose: clean`, and both health probe tests pass.

On the home server:

```bash
cp docker/home/.env.example docker/home/.env
cp docker/home/tributary.yaml.example docker/home/tributary.yaml
cp docker/home/seed.example.yaml docker/home/seed.yaml
mkdir -p docker/home/certs   # place CA/server certs there
docker network create proxy  # once, if absent
make home-up
docker compose -f docker/home/compose.yaml --env-file docker/home/.env ps
```

Success: all four long-running services are `Up (healthy)` with `restart: unless-stopped`, the DB mounts `tributary-prod-db` (no scratch `tributary-db`), `ollama` is not started without `--profile optional`, and after `make home-down && make home-up` the database still holds its data.

## Nothing to observe

Compose config and a healthcheck subcommand only; no new server or daemon. The home stack's container logs are its observation surface.
