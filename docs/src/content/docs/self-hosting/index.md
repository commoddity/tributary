---
title: Local stack
description: How to run Tributary and its database on one machine.
---

The local stack is one Compose project, `tributary`, defined in `docker/compose/compose.yaml`. It runs the database, the API, and the web app, and needs no `.env` file.

```bash
make stack-up     # docker compose -f docker/compose/compose.yaml up -d
make stack-down   # stop the services; the database volume stays
```

## Services

| Service | What it runs | Published port |
| --- | --- | --- |
| `db` | ParadeDB `paradedb/paradedb:0.27.1-pg18` (Postgres 18 with `pg_search` and pgvector), pinned by digest in the Compose file | `127.0.0.1:5432` |
| `tributary` | The API, built from `docker/Dockerfile`: a static `CGO_ENABLED=0` binary in an empty image, running as a non-root user | `127.0.0.1:8080` |
| `web` | The Vite app, built from `docker/frontend.Dockerfile`. The browser uses this origin. The server proxies `/v1` and `/mcp` to the API. | `127.0.0.1:5173` |

Published ports are on loopback only. Inside the API container the service listens on `0.0.0.0:8080`, so the published port reaches it. The browser uses `http://127.0.0.1:5173/`.

## Database

- User and password are both `tributary`. This is a local loopback credential, not a secret. The URL from the host for your own corpus is `postgres://tributary:tributary@127.0.0.1:5432/development?sslmode=disable`; the eval corpus is the same URL with `test_evals` in place of `development`. The `tributary` service reaches the server as `db:5432`.
- Data lives in the named volume `tributary-db`, mounted at `/var/lib/postgresql`. The Postgres 18 image keeps its data directory under that path.
- The server starts with `shared_preload_libraries=pg_search,pg_cron,pg_stat_statements`, the libraries the image expects.
- `shm_size` is `1gb`.
- The ParadeDB image's bootstrap auto-tuner (`PDB_TUNE`) sizes `shared_buffers` and worker processes from *host* RAM, ignoring the container's memory limit, so on a large host the server can size itself past its container and be killed. The Compose service sets `PDB_TUNE=false` and passes explicit `-c` GUCs instead (`shared_buffers=1GB`, `effective_cache_size=3GB`, `work_mem=32MB`, `maintenance_work_mem=256MB`, `temp_buffers=32MB`, `max_parallel_workers=8`, `max_worker_processes=16`, `max_parallel_workers_per_gather=2`, `max_parallel_maintenance_workers=2`, `huge_pages=off`, `jit=off`) under a 6 GB container memory and swap limit. Size `shared_buffers` and the worker counts to the memory limit you give the container, not the host. Verify after a recreate with `SHOW shared_buffers; SHOW work_mem; SHOW effective_cache_size;`.
- Autovacuum runs more often on the high-churn tables: `documents` and `document_topics` set `autovacuum_vacuum_scale_factor` and `autovacuum_analyze_scale_factor` to `0.05` in migration `00033`, so dead tuples are reclaimed well before the 20% default.

### Starting clean

`make stack-down` stops the services and leaves the volume. To empty the data
without touching the volume, reset the database:

```bash
make db-list                      # every database, with its document count
make db-count                     # what is in the current database
make db-reset                     # drop + recreate `development`, then migrate
make db-reset DB=test_evals       # the sample corpus, rebuilt from scratch
```

`db-reset` drops one database and applies migrations. It never removes the
volume and never touches a directory on the host, so it cannot destroy anything
outside Postgres. It is safe to run repeatedly.

It asks before dropping, and the answer must be the database name — a bare `y`
is refused. Spelling the name means you have read which database is about to go.

```
$ make db-reset DB=test_evals
This drops and recreates database "test_evals". Type the database name to continue: test_evals
```

### One server, separate databases

The local stack runs a single Postgres server holding several **independent**
databases. Each has its own documents, embeddings, providers and settings, so
work on one cannot contaminate another.

| Database | Holds | Used by |
| --- | --- | --- |
| `development` | Your own corpus | `make dev-up`, the API, the web app |
| `test_evals` | The committed sample corpus | `make eval-retrieval`, `make eval-run` |
| `test_ci` | Scratch | The integration suite |

```bash
make db-list        # which databases exist, and how much is in each
make db-which       # which database evals read and which development uses
```

`make dev-up` points the API at `development`. The name comes from
`TRIBUTARY_DB_NAME` (default `development`), and both sides derive their own URL
from it: the script builds `TRIBUTARY_DB__URL` for the host-side migration, and
Compose interpolates the same variable into the container's URL, so the two
cannot end up on different databases.

`TRIBUTARY_DB_NAME` is a shell variable for the script, not a config key. The
config loader rejects any `TRIBUTARY_*` variable it does not know, so the script
strips it from the migrate process's environment with `env -u`; leaving it set
made migrate exit with `unknown environment variable` before the API started.
`TRIBUTARY_DB__URL` in a config file or environment still overrides the
connection string outright.

Three rules keep them apart:

- **The eval targets read `EVAL_DB`, never `DB`.** A command that sets `DB` for a
  development task cannot redirect an eval into your corpus.
- **`make eval-run` and `make eval-load` refuse `development`.** Running the
  sample set against real data would mix two corpora and produce a number that
  describes neither.
- **`make db-reset` refuses `development`** unless you pass
  `ALLOW_DEV_WIPE=yes`. The typed-name prompt proves you read *which* database;
  the guard proves you meant the one holding your data.

The integration tests default to `test_evals` and never to `development`, so
`make test-integration` cannot create or delete rows in a real corpus.

### Loading the sample corpus

`test_evals` is rebuilt from the committed files, not by hand:

```bash
export TRIBUTARY_AUTH__PUSH_TOKEN=<a token carrying ingest:write>
make eval-load          # pushes samples/ into test_evals
make eval-retrieval     # free: retrieval metrics only, no model call
make eval-run MAX_COST=2.00
```

`eval-load` refuses to run against `development` and stops if the push token is
unset. `eval-run` has no default cap, so a paid run always states one.

A legacy `docker/compose/data/postgres/` directory may exist from an earlier
bind-mount layout. Nothing reads it, and it is not the database. Do not delete
it or change its permissions.

## Migrate, then ready

`serve` never changes the schema. Apply the migrations with [`tributary-cli migrate`](/tributary/reference/cli/), then check `GET /readyz`:

```bash
export TRIBUTARY_DB__URL='postgres://tributary:tributary@127.0.0.1:5432/development?sslmode=disable'
go -C backend run ./cmd/tributary-cli migrate --config tributary.template.yaml
curl -s http://127.0.0.1:8080/readyz
```

The `db` check reports one of four statuses. Only `ok` returns HTTP 200.

| Status | Meaning |
| --- | --- |
| `not_configured` | `TRIBUTARY_DB__URL` is empty. The service does not dial a database. |
| `migrations_pending` | The database answers, but `tributary-cli migrate` has not applied every migration. |
| `unavailable` | The database cannot be reached, or the version query failed. The service keeps running. |
| `ok` | The database answers and every migration is applied. |

## Indexes

Schema v1 creates a BM25 index (`pg_search`, English stemming) on chunk search text and an HNSW index on the `halfvec(1024)` chunk embeddings with cosine distance, `m = 16` and `ef_construction = 64`. After a bulk load, drop and rebuild the HNSW index with a raised `maintenance_work_mem`. Keep the Compose `shm_size` at least that large.

## Operator overrides

Put local wiring, such as a shared Docker network or other host ports, in `docker/compose/compose.override.yaml`. That file is gitignored. `compose.yaml` stays generic and runs on its own.

## Embedding server

The embedding server is external. Tributary does not start or stop it. Set `embed.base_url`, `embed.model`, and optionally `TRIBUTARY_EMBED__API_KEY` so PUT `/v1/documents` can embed after each write. See the [embeddings](/tributary/reference/configuration/#embeddings) keys and the [ingest API](/tributary/reference/ingest-api/) page.

Before local and bulk hosts may share one `embedding_set`, run [`tributary-cli embed check`](/tributary/reference/cli/#embed-check). The client posts to `embed.base_url` with `/embeddings` appended (for example `http://127.0.0.1:11434/v1/embeddings` or `https://api.deepinfra.com/v1/openai/embeddings`). The check requires cosine similarity of at least 0.99 on every sample pair. If it refuses, give the bulk endpoint a different `embed.endpoint_label` so vectors stay in separate sets.

## Released images

A deployment outside this local stack consumes versioned images from GHCR rather
than building from source. See [Releases](/tributary/self-hosting/releases/) for
the automatic release, image tags and digests, attestation verification, and the
first-run and upgrade migration sequence.
