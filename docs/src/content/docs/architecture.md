---
title: Architecture
description: The parts of Tributary and which of them exist today.
---

A provider pushes documents. Tributary validates them, stores sections or transcript segments, and chunks them with a header used for search. Chunks are embedded and indexed for keyword search and vector search in one Postgres database. A question is answered from retrieved passages, with citations checked against those passages. A longer report waits for a person to approve the plan.

What exists today is the HTTP process (configuration, JSON logs, health routes, and a development-token check), the [ingest API](/tributary/reference/ingest-api/) and [`tributary push`](/tributary/reference/cli/#push), the [local stack](/tributary/self-hosting/) (a ParadeDB database with schema v1, applied by `tributary migrate` and checked by `/readyz`), [hybrid retrieval](/tributary/concepts/retrieval/) (keyword and vector search, fused, reranked when a provider is configured and otherwise left in fused order, then diversified, with reading units and deep links), a [display-policy](/tributary/concepts/display-policy/) helper that caps outbound quotes while in-process search and expand still return the full parent, and the OpenAI-compatible embedding client in `internal/embed` with `tributary embed check` to compare local and bulk endpoints before they share an embedding set. Chat, accounts, research mode, and the evaluation runner are later tasks.

The settled choices are in the [decision records](/tributary/decisions/).
