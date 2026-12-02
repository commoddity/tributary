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

## Deep links in the web app

Citation cards consume the server `deep_link` and `locator` fields only. The browser does not build text fragments, timed media URLs, or reader paths from document metadata, so the host deny-list stays on the server.

| Kind | When `deep_link` is set | When it is empty |
| --- | --- | --- |
| Article / other (http(s)) | **Open passage** opens the exact `deep_link` in a new tab (`noopener noreferrer`). The quote block stays visible if the browser ignores text fragments. | No outbound link. |
| Video on YouTube | Click **Load video**, then an embedded `youtube-nocookie.com` player with `start` from `locator.start_ms` or the link’s time query/hash. | No embed. |
| Video on other hosts | **Open video** opens the exact `deep_link` in a new tab. | No link. |
| Podcast (direct audio) | Click **Load audio**, then `<audio controls>` and **Play from here** seeks to `locator.start_ms` (or the link’s `#t=`). | No player. |
| Podcast on YouTube | Same click-to-load YouTube embed as video. | No embed. |
| Book / report (`/read/…`) | **Open in reader** follows the relative path (the route is implemented in a later release). | Title plus `locator.section_path` joined with ` > ` when the reader is denied or omitted. |

Nothing loads a third-party iframe or streams audio until the user clicks a load control. The embedded web UI sets a conservative `Content-Security-Policy` on HTML responses so YouTube embeds are limited to `https://www.youtube-nocookie.com`.