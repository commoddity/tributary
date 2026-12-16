---
title: Reranking, reading units, and display policy
description: What happens to candidates before a caller sees text.
sidebar:
  order: 14
---

## Context

A chunk is a good find and a poor thing to read. Callers also differ in how much text they may receive.

## Decision

`Rerank` is an interface. The first implementation is one token-priced API, with a 3 second timeout that falls back to fused order, logs `rerank_degraded`, and adds a warning. `rerank.provider: none` disables it. API keys come from the environment. Chunks find passages and parent units are what gets read: a short article whole, otherwise the section, capped around 4,000 tokens; transcripts use a window of 120 seconds on either side of the hit. Every unit has a locator. Deep links use a text fragment for articles, a time hint for audio and video, and a citation plus the reader view for books when policy allows. A configurable host deny-list is never linked. `display.full_text` is `quotes_only` (the shipped default, at most 60 words), `no_external_original`, or `all`. One helper trims text for HTTP, MCP, and the reader. The helper does not trim what the answer engine reads internally.

## Consequences

Tasks T13, T14, and T15 fill the retrieval page, the [display policy](/tributary/concepts/display-policy/) page, and the rerank configuration section. The vendor is chosen in the reranking task from current docs and pricing.

Intent: [F02](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F02.md) decisions 5, 6, 7, and 8.
