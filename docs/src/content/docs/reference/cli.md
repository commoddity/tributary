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

## Later commands

`migrate` (task T07) and `push` (task T09) are not implemented. Invoking one exits 1 and prints `tributary: <command> is not implemented`. An unknown first argument exits 2 and prints the usage. `eval` (task T39) is not a command yet, so it exits 2 as unknown.
