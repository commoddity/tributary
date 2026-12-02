---
title: Citations
description: How answers are cited, verified, and streamed.
---

The quick-chat engine numbers every passage it supplies to the answer model, then checks the draft answer in code before anything is exposed on the wire.

## Verification

Each citation must use the pattern `[n] "quoted span"` outside fenced code blocks. The engine:

1. Maps `n` to a passage it supplied in the current answer (unknown numbers are dropped).
2. Normalizes case, whitespace, and quote marks on both the quote and the passage text.
3. Requires the quoted span to appear as a substring of the passage.

Invalid citations are dropped and logged at warning level with a short reason code. Full passage text is not logged at info.

## Not covered

When verification leaves no valid citations and the draft is not already an explicit abstention, the stream is replaced with:

`The operator's corpus does not cover this question.`

## Event order

For one answer, the engine emits:

1. `status` (`searching` while retrieving, `reading` on expand tools, `writing` before tokens)
2. `token` deltas for the answer text
3. `citation` events **after** verification, ascending by `n`
4. `warning` (for example `provider_fallback`) when applicable
5. `done` with usage, model, and provider

The HTTP layer adds `meta` and `error` events documented on the [SSE reference](/tributary/reference/sse/).