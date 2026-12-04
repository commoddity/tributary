---
title: Command line
description: The tributary commands and which of them run today.
---

The binary is `tributary`. No arguments, `help`, `-h`, and `--help` print the version and usage and exit 0. `version` prints the version and exits 0.

## serve

`tributary serve` starts the HTTP process. `--config` sets the YAML path, as on the [configuration](/tributary/reference/configuration/) page.

```bash
TRIBUTARY_IDENTITY__ISSUER=https://auth.example.test/ \
TRIBUTARY_IDENTITY__AUDIENCE=https://api.example.test \
  go run ./cmd/tributary serve --config tributary.yaml
```

## migrate

`tributary migrate` applies the database migrations embedded in the binary to the database at `TRIBUTARY_DB__URL`. Rerunning it when nothing is pending changes nothing and exits 0. `--config` sets the YAML path, as for `serve`. `serve` never applies migrations.

```bash
TRIBUTARY_DB__URL='postgres://tributary:tributary@127.0.0.1:5432/tributary?sslmode=disable' \
  go run ./cmd/tributary migrate --config tributary.yaml
```

| Exit | Meaning |
| --- | --- |
| 0 | Migrations applied, or already applied. One JSON log line with `outcome` `applied` and the schema `version`. |
| 1 | The config failed to load, `TRIBUTARY_DB__URL` is empty (`tributary: database url is not configured`), the database is unreachable (`tributary: migrate: database unavailable`), or a migration failed (`tributary: migrate: migrations failed`). Output never includes the database URL. |
| 2 | An unknown flag or an extra argument. |

## embed check

`tributary embed check` compares embeddings from a local base URL and a bulk base URL on fixed sample texts. It does not open the database. Logs go to stderr. Standard output is one JSON object.

```bash
TRIBUTARY_EMBED__BULK_API_KEY="$TRIBUTARY_EMBED__BULK_API_KEY" \
  go run ./cmd/tributary embed check --config tributary.yaml \
  --local-base-url 'http://127.0.0.1:11434/v1' \
  --local-model 'qwen3-embedding:0.6b-fp16' \
  --bulk-base-url 'https://api.deepinfra.com/v1/openai' \
  --bulk-model 'Qwen/Qwen3-Embedding-0.6B'
```

| Flag | Meaning |
| --- | --- |
| `--config` | YAML path, same as `serve`. |
| `--local-base-url` | Local embedding base URL (version prefix only; required). |
| `--local-model` | Model id on the local host (required). |
| `--bulk-base-url` | Bulk embedding base URL (required). |
| `--bulk-model` | Model id on the bulk host (required). |

Batch size, concurrency, timeouts, retries, max input tokens, and query instruction come from the `embed` section of the config file. `TRIBUTARY_EMBED__LOCAL_API_KEY` is sent only to the local server. `TRIBUTARY_EMBED__BULK_API_KEY` is sent only to the bulk server. `TRIBUTARY_EMBED__API_KEY` is not used by this command.

| Exit | Meaning |
| --- | --- |
| 0 | Every sample pair has cosine ≥ 0.99. Stdout is one JSON object with `outcome` `pass`, `min_cosine`, `pairs`, and `threshold` `0.99`. |
| 1 | Config or sample error, embedding failure, or cosine below 0.99 (`outcome` `refused` or `error` in the JSON when the check ran). |
| 2 | Unknown flag, missing required flag, invalid bulk base URL, or extra argument. |

`embed` with no subcommand, or an unknown subcommand, exits 2. `embed --help` and `embed check --help` print the flag list and exit 0.

## push

`tributary push` reads contract JSON from a directory of `*.json` files (lexical path order, skipping dot-directories), a single `.json` file, or a `.jsonl` file (one document per non-empty line). It PUTs batches to `/v1/documents` using `ingest.max_documents` and `ingest.max_request_bytes`, preserving order.

| Flag | Meaning |
| --- | --- |
| `--config` | YAML path, same as `serve`. |
| `--url` | Ingest API base URL (default `http://127.0.0.1:8080`). |

The token is `TRIBUTARY_AUTH__PUSH_TOKEN` from the environment; it must carry `ingest:write`. Stdout is one JSON object per input document, including `provider`, `external_id`, `status`, `counts` (`sections`, `segments`, `chunks`, `embedded`), and `embedding_state` when the server returns them. Exit 0 when every HTTP response is 200 and every status is `created`, `updated`, or `unchanged` with no `embed_failed`. Exit 1 on config, auth, transport, HTTP error, rejection, or embed failure. Exit 2 on usage.

## Later commands

`eval` (task T53) is not a command yet, so it exits 2 as unknown.
