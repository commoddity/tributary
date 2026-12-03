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

The chip builds `/read/{document_id}` from `document_id`, `chunk_id`, and `locator`. `deep_link` is not that path. Text fragments and timed media URLs stay on the server, so the host deny-list stays there.

| Kind | When `deep_link` is set | When it is empty |
| --- | --- | --- |
| Article / other (http(s)) | An article chip opens that same reader. **Open original** uses the `http` or `https` `deep_link`. A kind of `other` does not open the pane. | No outbound link. |
| Video on YouTube | Click **Load video**, then an embedded `youtube-nocookie.com` player with `start` from `locator.start_ms` or the link’s time query/hash. | No embed. |
| Video on other hosts | **Open video** opens the exact `deep_link` in a new tab. | No link. |
| Podcast (direct audio) | Click **Load audio**, then `<audio controls>` and **Play from here** seeks to `locator.start_ms` (or the link’s `#t=`). | No player. |
| Podcast on YouTube | Same click-to-load YouTube embed as video. | No embed. |
| Book / report (`/read/…`) | The chip opens the source pane at the client-built reader URL. A pasted URL opens the full page. | Title plus `locator.section_path` joined with ` > ` when the reader is denied or omitted. |

Nothing loads a third-party iframe or streams audio until the user clicks a load control. The web server sets a conservative `Content-Security-Policy` on HTML responses so YouTube embeds are limited to `https://www.youtube-nocookie.com`.