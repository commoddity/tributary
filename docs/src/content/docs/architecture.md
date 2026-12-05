---
title: Architecture
description: The parts of Tributary and which of them exist today.
---

A provider pushes documents. Tributary validates them, stores sections or transcript segments, and chunks them with a header used for search. Chunks are embedded and indexed for keyword search and vector search in one Postgres database. A question is answered from retrieved passages, with citations checked against those passages. A longer report waits for a person to approve the plan.

What exists today is the HTTP process (configuration, JSON logs, health routes, and account-based authentication with a development-token fallback for tests), the [ingest API](/tributary/reference/ingest-api/) and [`tributary push`](/tributary/reference/cli/#push), the [local stack](/tributary/self-hosting/) (a ParadeDB database, applied by `tributary migrate` and checked by `/readyz`), [hybrid retrieval](/tributary/concepts/retrieval/) (keyword and vector search, fused, reranked when a provider is configured and otherwise left in fused order, then diversified, with reading units and deep links), a [display-policy](/tributary/concepts/display-policy/) helper that caps outbound quotes while in-process search and expand still return the full parent, the OpenAI-compatible embedding client in `internal/embed` with `tributary embed check`, [quick chat](/tributary/concepts/citations/) over the corpus, the Vue app, accounts with limits and an admin screen, the corpus importer, and [research mode](/tributary/concepts/research/): a stored job, a plan you approve, harvested evidence, a footnoted report, and Markdown, print and EPUB exports. [Method documents](/tributary/reference/method-documents/) set how a job investigates. The evaluation runner is a later task.

The settled choices are in the [decision records](/tributary/decisions/).
