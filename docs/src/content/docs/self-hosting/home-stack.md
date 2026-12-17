---
title: Home-server stack
description: Run the namespaced production stack with the released images and the production database volume.
---

`docker/home/compose.yaml` is the home-server Compose project (`tributary-home`).
It runs the released API and web images, its own auth server and database, and
keeps the data in the named volume `tributary-prod-db`. It is separate from
the [local development stack](/tributary/self-hosting/) and never touches its
scratch database.

## Services

| Service | Image | Role |
| --- | --- | --- |
| `tributary-db` | ParadeDB `paradedb/paradedb:0.27.1-pg18` pinned by digest | Production database, volume `tributary-prod-db` |
| `tributary-auth` | zeroauthy `1.0.0-rc.2` pinned by digest | Home auth server seeded from `docker/home/seed.yaml` |
| `tributary-backend` | `ghcr.io/commoddity/tributary` | Released API server |
| `tributary-web` | `ghcr.io/commoddity/tributary-web` | Released web app (static Node server) |
| `tributary-cli` | `ghcr.io/commoddity/tributary-cli` | One-shot operator tools (`--profile tools`) |
| `ollama` | optional `--profile optional` | Local embedding helper, never used for the real corpus |

Every long-running service sets `restart: unless-stopped` and a healthcheck.
The stack joins the external `proxy` network for edge access. Create it once
if it does not exist:

```bash
docker network create proxy
```

## Configure

Create the gitignored files on the home server from the tracked examples:

```bash
cp docker/home/.env.example docker/home/.env
cp docker/home/tributary.yaml.example docker/home/tributary.yaml
cp docker/home/seed.example.yaml docker/home/seed.yaml
mkdir -p docker/home/certs
# put server-cert.pem, server-key.pem and ca.pem in docker/home/certs/
```

Set the hostnames and secrets in `docker/home/.env`, `docker/home/tributary.yaml`
and `docker/home/seed.yaml` (zeroauthy does not expand environment variables
in the seed). The home seed in `docker/home/seed.example.yaml` disables public
sign-up and contains no user passwords: create accounts through the admin invite
flow. The auth server uses `memory://` storage, so the seed is applied at every
start.

## Run

```bash
make home-up       # docker compose -f docker/home/compose.yaml --env-file docker/home/.env up -d
make home-down     # stop the stack (volumes stay)
make home-logs     # follow logs
```

Before first use, apply the schema and create the operator's admin account:

```bash
docker compose -f docker/home/compose.yaml --env-file docker/home/.env \
  run --rm tributary-cli migrate
```

Then sign in through the web app with an admin-created user and check
`GET /readyz` reports `"status":"ok"`. Stopping and restarting the containers
keeps the data in `tributary-prod-db`.

## Pulling the real corpus

Production embeddings use the configured DeepInfra endpoint. The optional
`optional` profile (ollama) is for local checks only and must never be used for
the real corpus. Put the manifest and any extracted files under the gitignored
`.private/home-import/` directory, mint an `ingest:write` token, and run the
import through the `tools` profile:

```bash
make home-migrate
make home-token                    # copy the printed token into TRIBUTARY_AUTH__PUSH_TOKEN in docker/home/.env
make home-import HOME_COST_CAP_USD=5.00 \
  HOME_IMPORT_ARGS="import manifest /import/manifest.jsonl --kind article --max-items 5 \
    --url http://tributary-backend:8080 --state /import/state.json --cache /import/cache"
```

The real ingest is an explicit operator command with a confirmed cost cap: the
`home-import` target refuses to run without `HOME_COST_CAP_USD`, prints the cap,
and mounts `.private/home-import` read-write at `/import`. Start with a very
small `--max-items` batch, check the counts, and continue in small batches; the
state file resumes where the last batch stopped. Counts and any result details
stay out of tracked files.

## Backup and restore

Back up `tributary-prod-db` to a gitignored local directory and restore into a
fresh volume:

```bash
make home-backup                                   # writes .private/home-backups/*.dump
make home-down
docker volume create tributary-prod-db-restore     # fresh volume name in a test compose project
# restore into the fresh volume with the compose file pointing at it, or:
make home-restore HOME_BACKUP=.private/home-backups/<file>.dump
```

`home-backup` runs `pg_dump -Fc` inside `tributary-db` and never uploads or
pushes anything. Restoring into a fresh volume proves a backup is usable before
it is needed. Data persists across `make home-down && make home-up` because it
lives in the named volume `tributary-prod-db`.
