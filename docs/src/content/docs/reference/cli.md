---
title: Command line
description: The tributary commands and which of them run today.
---

The binary is `tributary`. No arguments, `help`, `-h`, and `--help` print the version and usage and exit 0. `version` prints the version and exits 0.

## serve

`tributary serve` starts the HTTP process. `--config` sets the YAML path, as on the [configuration](/tributary/reference/configuration/) page.

```bash
TRIBUTARY_AUTH__DEV_TOKEN=dev go run ./cmd/tributary serve --config tributary.yaml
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

## Later commands

`push` (task T09) is not implemented. Invoking it exits 1 and prints `tributary: push is not implemented`. An unknown first argument exits 2 and prints the usage. `eval` (task T39) is not a command yet, so it exits 2 as unknown.
