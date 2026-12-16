---
title: Ingest API and the push command
description: How documents are upserted, deleted, and reconciled.
sidebar:
  order: 5
---

## Context

Providers need a repeatable way to send a corpus and to remove documents that are gone.

## Decision

The authenticated ingest API accepts a batch upsert, a batch delete by provider and external id, a reconcile that deletes one provider's documents missing from a full id list, and a run-status read. Upsert results are per document: created, updated, unchanged, or rejected. Embedding may finish after the write commits, and the response says so. `tributary push` reads contract JSON (one file or JSON Lines) and calls that API. Providers push after their own ingest and reconcile on a schedule. A provider-side failure is non-fatal to the provider.

## Consequences

The [ingest API](/tributary/reference/ingest-api/) and [`tributary push`](/tributary/reference/cli/#push) document the routes and CLI. Rejected documents are reported per item and are not half-written.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F01.md) decisions 7 and 8.
