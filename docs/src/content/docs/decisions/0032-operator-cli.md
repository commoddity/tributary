---
title: Operator CLI binary
description: tributary serves only; tributary-cli runs every other command.
sidebar:
  order: 32
---

## Context

Operator work lived in three mains: `tributary` (serve plus migrate, push, eval, and embed), `tributary-import`, and `erdgen`. Import was moving to Cobra subcommands ([0031](/tributary/decisions/0031-import-cli/)), but eval and the rest stayed on a hand-written switch in the server binary.

## Decision

`backend/cmd` contains two packages:

- **`tributary`** — `serve` and `version` only, standard-library flags.
- **`tributary-cli`** — Cobra tree in `backend/cli`: `import` (`manifest`, `export`, `sync`), `eval` and its subcommands, `migrate`, `push`, `embed check`, `erd`, and `version`.

`github.com/spf13/cobra` v1.10.2 is a direct module dependency. Stderr for an import run is JSON `slog` at `log.level` with component `corpus-import`. Shared embedder and retriever construction lives in `backend/stack` so eval and serve measure the same pipeline.

This supersedes the binary split in [0031](/tributary/decisions/0031-import-cli/) and extends it to all operator commands. It does not replace [0028](/tributary/decisions/0028-corpus-import/) (import pipeline over HTTP).

## Consequences

Scripts and docs must name `tributary-cli` for migrate, push, eval, embed, erd, and import. `tributary migrate` and `tributary-import` invocations no longer work. The API container image builds only `tributary`; `tributary-cli` is published as a host binary (via GoReleaser) and is not shipped as a container image.

Intent: [F09](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F09.md).