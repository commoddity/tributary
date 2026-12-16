---
title: Embedding endpoint URL and compatibility check
description: Base URL join, query formatting, and the embed check command.
sidebar:
  order: 26
---

## Context

OpenAI-compatible hosts use different path prefixes. DeepInfra serves embeddings at `/v1/openai/embeddings`, not `/v1/embeddings`. Local Ollama uses `/v1/embeddings`. The client must join paths without hard-coding one host shape. Two endpoints may share one embedding set only when their vectors agree on the same texts.

## Decision

`embed.base_url` stops at the version prefix; the client posts to `base_url + "/embeddings"`. For example `http://127.0.0.1:11434/v1` becomes `…/v1/embeddings`, and `https://api.deepinfra.com/v1/openai` becomes `…/v1/openai/embeddings`. Documents are embedded as given. Queries use `Instruct: <instruction>\nQuery: <text>` with the default instruction `Given a research question, retrieve passages that answer it`. The operator command `tributary embed check` embeds fixed sample documents and queries through a local base URL and a bulk base URL and requires every pair’s cosine similarity to be at least 0.99. The command does not write the database. Below 0.99, use a separate `embed.endpoint_label` so bulk and local vectors do not share one set.

This record supersedes the URL sentence in [Embeddings](/tributary/decisions/0008-embeddings/) (the client path join). Batch size, concurrency, retries, and embedding sets remain as stated there.

## Consequences

The [configuration](/tributary/reference/configuration/) page documents every `embed` key. The [command-line](/tributary/reference/cli/) page documents `embed check`. The [local stack](/tributary/self-hosting/) page describes the external embedding server and the check. Tests use a deterministic fake embedder and `httptest`; they do not call a paid API.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F01.md) decision 12.