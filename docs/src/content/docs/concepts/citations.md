---
title: Citations
description: How answers are cited, verified, and streamed.
---

The quick-chat engine numbers every passage it supplies to the answer model, then checks the draft answer in code before anything is exposed on the wire.

## Verification

Each citation names a passage the engine supplied. There are three accepted forms, and one answer may mix them:

| Form | Example | Use |
| --- | --- | --- |
| Marker then quote | `[1] "a verbatim span"` | The wording is the evidence. |
| Quote then marker | `"a verbatim span" [1]` | Same, written the other way round. |
| Bare marker | `The method is the point [1].` | A claim in the answer's own words that this passage supports. |

The engine:

1. Maps `n` to a passage it supplied in the current answer (unknown numbers are dropped).
2. For a quoted span, normalizes case, whitespace, and quote marks on both the quote and the passage text.
3. Requires a quoted span to appear as a substring of the passage. A bare marker is accepted on its passage number alone.

A bare marker is accepted because the alternative — demanding a verbatim span on every citation — forced every sentence to reprint its source, so answers became a list of quotations with no argument between them. The number is still a claim the reader can check in one click, and a wrong quotation is a fabricated fact in a way that a pointer to a real passage is not. Whether an unquoted claim is *actually* supported by the passage it cites is a judgment no substring check can make; it is measured by the evaluation rubric rather than enforced here.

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

## Every citation links to its source

A citation always exposes a link to the full original alongside the in-app
preview, so a reader can leave the passage and read the work. The server decides
that link, not the browser: `reading.Link` returns a deep link, a citation
string, and a source link, and the citation event and the search responses carry
the source link as `source_link`.

For an article, podcast or video the source link is the original page or media.
For a book it is the downloadable EPUB or PDF, while the deep link opens the
in-app reader — so a book citation shows its title and chapter and still offers
the whole file. A host on the deny list yields no source link at all, and the app
renders nothing rather than a blocked address. The web app never assembles a URL
from a raw document URL.

## Deep links in the web app

The chip builds `/read/{document_id}` from `document_id`, `chunk_id`, and `locator`. It does not copy `deep_link` onto that path. The player uses the document `media_url`, or `canonical_url` when `media_url` is empty, and `start_ms` from the reader URL. The host deny-list stays on the server. A hit on `/search` uses that same `/read/{document_id}` path; the page copies `snippet` to the citation `quote` and leaves `deep_link` off the reader URL.

| Kind | When the chip opens the pane | When `deep_link` is empty |
| --- | --- | --- |
| Article / other (http(s)) | An article chip opens that same reader, whose footer opens the `http` or `https` `deep_link`. A kind of `other` does not open the pane. | No outbound link. |
| Video on YouTube | A `youtube-nocookie.com` iframe with `enablejsapi=1`. Seeking uses `postMessage`. The page does not load the YouTube IFrame API script. | The pane still plays the document media URL when that URL is set. |
| Direct video file | `<video controls>` seeks after metadata loads. **Play from here** seeks to that second again. | The pane still plays the document media URL when that URL is set. |
| Video on other hosts | **Open video** opens a new tab at `#t=` seconds. | No link when the document has no playable media URL. |
| Podcast (direct audio) | `<audio controls>`. **Play from here** seeks to that second again. | The pane still plays the document media URL when that URL is set. |
| Podcast on YouTube | The same nocookie player as video. | The pane still plays the document media URL when that URL is set. |
| Book / report (`/read/…`) | The chip opens the source pane at the client-built reader URL. A pasted URL opens the full page. | Title plus `locator.section_path` joined with ` > ` when the reader is denied or omitted. |

The chip click mounts the player. Nothing loads a remote YouTube script. The web server sets a conservative `Content-Security-Policy` on HTML responses so YouTube embeds are limited to `https://www.youtube-nocookie.com`.