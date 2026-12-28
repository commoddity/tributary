---
title: Repository, layout, and agent ground rules
description: Module path, repository layout, and the rules agents follow.
sidebar:
  order: 1
---

## Context

Tributary is one Go module and one binary. The tree is created by tasks rather than generated up front. Agents work in this repository only.

## Decision

The module is `github.com/commoddity/tributary`, the binary is `tributary`, the licence is Apache-2.0, and the default branch is `main`. The layout is `backend/cmd/tributary` (`serve`, `migrate`, `push`, and later `eval`), `backend/` packages for config, logging, HTTP, the document contract, chunking, storage, embeddings, ingest, and request authentication, plus `backend/database/migrations/`, `backend/database/queries/`, `docker/` for the two image builds, `samples/`, `docs/`, and later `frontend/` and `backend/evals/`. Agents do not rewrite git history, do not commit secrets, and do not touch deployed instances or other projects' containers.

## Consequences

Later tasks add directories from this layout instead of choosing new top-level names. The development database for this project is in bounds. A shared embedding server is not.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F01.md) decisions 1, 2, and 22.
