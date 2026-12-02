---
title: Architecture
description: The parts of Tributary and which of them exist today.
---

A provider pushes documents. Tributary validates them, stores sections or transcript segments, and chunks them with a header used for search. Chunks are embedded and indexed for keyword search and vector search in one Postgres database. A question is answered from retrieved passages, with citations checked against those passages. A longer report waits for a person to approve the plan.

What exists today is the HTTP process: configuration, JSON logs, health routes, and a development-token check. The database, ingest API, search, chat, accounts, research mode, and evaluation runner are later tasks. Their pages in this site are marked planned.

The settled choices are recorded in the decision-record section of this site.
