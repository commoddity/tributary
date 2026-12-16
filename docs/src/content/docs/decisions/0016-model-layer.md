---
title: Model layer
description: How chat models are called, chained, and metered.
sidebar:
  order: 16
---

## Context

Answers need a provider-neutral model call that can fail over and can report tokens.

## Decision

The model layer uses Firebase Genkit for Go, stable APIs only: init, generate, streaming, tools, structured output, and Dotprompt. Preview packages and Genkit's MCP plugin are not used. Providers are the OpenAI-compatible plugins plus a generic compatible endpoint, with optional Anthropic and Gemini plugins. Tributary wraps calls in a `Model` interface and may drop to raw `openai-go` when a quirk requires it. An ordered chain per role (`chat`, `utility`) retries the next provider on network errors, 5xx, 402, 429, and detected refusals. Every call reports input, output, reasoning, and cached tokens. Cost comes from a configurable price table.

## Consequences

Task T19 fills the models section of the configuration page. Tests use fakes. Paid provider calls stay out of CI.

Intent: [F03](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F03.md) decisions 1, 2, 3, and 4.
