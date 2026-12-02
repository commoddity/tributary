---
title: Configuration
description: The process configuration that exists today, and the sections later tasks will add.
---

One YAML file, `tributary.yaml`, plus environment variables. The sample file is [`tributary.example.yaml`](https://github.com/commoddity/tributary/blob/main/tributary.example.yaml). `--config` sets the path. When the flag is absent, `TRIBUTARY_CONFIG` is the path. The default path is `tributary.yaml` in the working directory.

Unknown YAML keys fail startup. Unknown `TRIBUTARY_*` variables fail startup. The error names the key and does not include the value.

## HTTP and logging

| Key | Default | Environment override |
| --- | --- | --- |
| `http.listen` | `127.0.0.1:8080` | `TRIBUTARY_HTTP__LISTEN` |
| `http.shutdown_timeout` | `10s` | `TRIBUTARY_HTTP__SHUTDOWN_TIMEOUT` |
| `log.level` | `info` | `TRIBUTARY_LOG__LEVEL` |

`log.level` is one of `debug`, `info`, `warn`, `error`. `http.shutdown_timeout` is a Go duration and must be greater than zero. `http.listen` is `host:port`.

Logs are JSON. Each line has a component. Request logs carry a request id. Document text, tokens, and keys are not written at info level.

## Ingest

| Key | Default | Environment override |
| --- | --- | --- |
| `ingest.max_document_bytes` | `10000000` | `TRIBUTARY_INGEST__MAX_DOCUMENT_BYTES` |

`ingest.max_document_bytes` is the largest raw JSON body of one document, in bytes. It is a positive integer of at most `50000000`. 10 MB is `10000000` bytes. Any other value fails startup. The [document contract](/tributary/reference/document-contract/) page describes what the limit applies to. Task T09 adds the batch limits under this heading.

## Chunking

| Key | Default | Environment override |
| --- | --- | --- |
| `chunk.max_tokens` | `400` | `TRIBUTARY_CHUNK__MAX_TOKENS` |
| `chunk.transcript_window` | `90s` | `TRIBUTARY_CHUNK__TRANSCRIPT_WINDOW` |

`chunk.max_tokens` is an integer from 300 to 500. `chunk.transcript_window` is a Go duration from `60s` to `120s`. `1m30s` is the same window as `90s`. Any other value fails startup. The error names the key and does not include the value. The [chunking](/tributary/concepts/chunking/) page describes what these control. Token counts are approximate.

## Secrets

These values are environment variables. Putting the `db` or `auth` namespace in the YAML file fails startup.

| Variable | Meaning |
| --- | --- |
| `TRIBUTARY_DB__URL` | Database URL. Empty means the database is not configured. |
| `TRIBUTARY_AUTH__DEV_TOKEN` | Development token for protected routes. Empty rejects those routes. |

`TRIBUTARY_CONFIG` is only the file path. It is not a secret.

## Routes that read this configuration

| Route | Behaviour |
| --- | --- |
| `GET /healthz` | 200 and `{"status":"ok"}` when the process is up. |
| `GET /readyz` | A `checks` array with one check, `db`. Its status is `not_configured` when `TRIBUTARY_DB__URL` is empty, `ok` when the database answers and every migration is applied, `migrations_pending` when it answers but `tributary migrate` has not run, and `unavailable` when it cannot be reached. The response is 200 only when the status is `ok`, otherwise 503. |
| `GET /v1/whoami` | With `Authorization: Bearer` and the development token, returns the development identity. A missing or wrong token is 401 `{"error":"unauthorized","message":"missing or invalid token"}`. |

## Later sections

These headings are reserved. The named task fills the heading. Do not invent keys here.

- Embeddings. Task T08.
- Search. Task T12.
- Display. Task T14.
- Reranking. Task T15.
- Models. Task T19.
- Accounts. Task T26.
- Research. Task T32.
- Evaluation. Task T41.
