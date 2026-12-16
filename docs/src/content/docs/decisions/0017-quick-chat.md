---
title: Quick chat
description: How a question becomes a streamed, citation-checked answer.
sidebar:
  order: 17
---

**Superseded by [0033 Clarification](/tributary/decisions/0033-clarification/).**
`POST /v1/chat` and `backend/chat` no longer exist. This page is kept as the record of
what the fast answer path was and why it was removed.

## Context

A short answer has to stay inside the retrieved passages and has to be checkable.

## Decision

Quick chat extracts filters and up to three rewrites, retrieves through the internal interface, and numbers passages with their parent text. The model may cite only those numbers, attributes claims to sources, labels general knowledge, shows disagreements as disagreements, and says when the corpus does not cover the question. A verifier drops citations whose quotes are not in the cited text, and drops a factual answer that has no valid citation. Prompts are embedded Dotprompt files with a version that is logged. `POST /v1/chat` streams `meta`, `status`, `token`, `citation`, `warning`, `error`, and `done`, with a heartbeat every 15 seconds. A dropped stream is a new request. Conversations, messages, and citations are stored. The owner is the development identity until accounts attach the authenticated subject.

## Consequences

The chat tasks fill the [SSE](/tributary/reference/sse/) page with the event list. The display policy does not trim the text the model reads. It does trim what a caller can fetch.

Intent: [F03](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F03.md) decisions 5, 6, 7, and 8.
