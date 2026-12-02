---
title: Architecture
description: The parts of Tributary and which of them exist today.
---

A provider pushes documents. Tributary validates them, stores sections or transcript segments, and chunks them with a header used for search. Chunks are embedded and indexed for keyword search and vector search in one Postgres database. A question is answered from retrieved passages, with citations checked against those passages. A longer report waits for a person to approve the plan.

What exists today is the HTTP process (configuration, JSON logs, health routes, and a development-token check), the [local stack](/tributary/self-hosting/) (a ParadeDB database with schema v1, applied by `tributary migrate` and checked by `/readyz`), the OpenAI-compatible embedding client in `internal/embed`, and `tributary embed check` to compare local and bulk endpoints before they share an embedding set. The ingest API, search, chat, accounts, research mode, and evaluation runner are later tasks. Their pages in this site are marked planned.

The settled choices are in the [decision records](/tributary/decisions/).
