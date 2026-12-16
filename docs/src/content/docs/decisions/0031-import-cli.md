---
title: Import command line
description: tributary-import becomes three Cobra subcommands, and a run logs JSON.
sidebar:
  order: 31
---

:::note[Superseded]
[0032](/tributary/decisions/0032-operator-cli/) moves import onto `tributary-cli` with the same subcommands.
:::

## Context

Corpus import is a second binary, and the built command is one flag set: `--manifest` or `--export`, plus `--cron` or `--every` for a schedule. Combinations that cannot work are rejected by handwritten checks. A long run writes one JSON line at the end. The pipeline (load, extract, cache, push, watermark) is not what this decision changes.

## Decision

`tributary-import` is a Cobra command with three subcommands that share one pipeline. `manifest` takes a JSONL path. `export` takes an export URL and walks it once. `sync` takes an export URL and repeats the walk on `--cron` or `--every`. Shared flags (`--config`, `--url`, `--cache`, `--state`, `--kind`, `--max-items`) sit on the root. `--url` stays the ingest API. Exit codes stay 0, 1, and 2. Stdout stays the human summary.

Stderr for a run is JSON `slog` at `log.level` in the config file, with component `corpus-import`. Failures, batches, and (at debug) unchanged items are separate lines. A line may carry position, external id, stage, outcome, operation, and error class. It does not carry a title, a locator, a body, or the push token.

The server binary stays on the standard-library flag parser. Cobra is `github.com/spf13/cobra` v1.10.2. This replaces the flag-shaped invocation; it does not replace [0028](/tributary/decisions/0028-corpus-import/).

The [command line](/tributary/reference/cli/) page describes the flags that run today. Task T57 updates that page when the subcommands exist.

## Consequences

Existing `tributary-import --manifest` and `--export` invocations stop working when T57 lands. Scripts and the Compose or systemd notes in `planning/FUTURE.md` have to name `manifest`, `export`, or `sync`. The import results do not change.

Intent: [F09](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F09.md) decisions 1 through 7.
