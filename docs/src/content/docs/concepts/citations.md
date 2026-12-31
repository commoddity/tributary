---
title: Citations
description: How answers are cited, verified, and streamed.
---

The clarification answerer numbers every passage it supplies to the answer model, then checks the draft answer in code before anything is exposed on the wire.

## What the model is given

Each passage block is headed by its provenance before the text:

```
[3] Capital - Volume III
Karl Marx · book · Marxists Internet Archive · 1894-10-01 · Chapter 14. Counteracting Influences
<passage text>
```

Author, kind, publication, date and section path are omitted when the document does not record them, so a document with only a title still renders a clean block. The model reads this label so it can tell a primary text from a commentary. It cites the passage number. The chip renders the author, title and kind from the same record, so the prose does not compose the bibliography.

A passage taken from a section longer than the whole context budget is marked `extract from a longer section, not the whole of it`. Its locator still names the real section, so without the marker a window inside a chapter reads as the author's complete argument on the point. `reading.Select` reports this as `Truncated`; the chat passage carries it through to the label.

## The context budget

Passage text is assembled against one total allowance per answer, `chat.context_budget_tokens` (default 200,000). Sections are taken whole in rank order until the allowance is spent, so the number of passages follows from their length rather than from a fixed count: a corpus of short sections fits more of them, and one long section does not push the prompt cost up by a multiple. `chat.min_passages` (default 3) is the floor, included even when the budget is spent.

A per-passage cap cannot do this. Twelve passages at a 4,000-token cap allow 48,000 tokens of prompt, and raising the cap to stop clipping a chapter multiplies that by the same factor. In the sample corpus, book and report sections run to a median of 927 tokens, a 90th percentile of 8,781 and a maximum of 214,609, so a 4,000-token cap clips a quarter of them and a 16,000-token cap still clips 149.

The fallback is a paragraph window, used only when a single section is larger than the entire allowance — a section that can never be included whole whatever else is dropped. Only that case produces `extract from a longer section`.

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

A bare marker is the ordinary form. A quotation belongs in the prose only when the wording is the claim: a definition, a formula, or a contested phrase. Demanding a verbatim span on every citation forced every sentence to reprint its source, so answers became a list of quotations with no argument between them. A wrong quotation is a fabricated fact in a way that a pointer to a real passage is not. Whether an unquoted claim is *actually* supported by the passage it cites is a judgment no substring check can make; it is measured by the evaluation rubric rather than enforced here.

Above the answer, the works the answer cites are listed from those citation records. On a clarification answer, a final line beginning `Disagreement:` or `Limit:` is lifted out of the prose and shown under the argument. A research report hides those leftover lines and draws its disagreements and open questions as the report's own surfaces.

Invalid citations are dropped and logged at warning level with a short reason code. Full passage text is not logged at info.

## The citation popover

Clicking a chip opens a panel with the work's metadata, then the cited passage in its context. The whole card stays inside the viewport when it opens, including after the passage arrives and the card grows. The passage occupies its own scrollable region below the metadata, capped at a maximum height so a long chapter cannot push the actions off the card. A longer passage scrolls inside that cap. It is fetched lazily on first open from `/v1/documents/{id}/content`, asked for the cited section starting a little before the cited span.

For a compilation or a reprint, the card names the work the section reproduces (`Reproducing <work>` with its authors) before the claim line. `Cited for:` names the claim this passage was quoted for, built from the server's facts rather than paraphrased by the client. The reader's contents control lists stored section titles in ordinal order and jumps to the chosen section.

The card is dark frosted glass, like the sources modal it opens from: a translucent surface with a backdrop blur. The cited passage is the exception and stays fully opaque, edge to edge inside the card. It is the only block of running text in the popover, and a paragraph at 85% opacity over a report behind it is harder to read than the same words on a solid surface. The card is 28.8rem wide — a fifth wider than the 24rem it was, so a book's paragraph reads in fewer lines.

The passage request sends a section **and** a document-absolute `char_start`. The server rebases that offset onto the section's own start before slicing, because a section rarely begins at character 0 — a section starting at char 108,941 asked for its own char 139,066 returned nothing, which is why the passage could be blank. `next_offset` stays in document coordinates so paging never mixes the two.

When the quote cannot be found verbatim — a paraphrase — the surrounding text is shown unmarked rather than falling back to the bare fragment. The context is what the reader opened the panel for.

"Show in context" and "Show full screen" open the reader at `/read/{document_id}` with the same locator and the same quote, and highlight that quoted span rather than the wider chunk the locator names. A research report citation stores the passage the writer read, so that highlight covers the passage the report used.

## Marker numbers are per answer
`n` is the passage's position in the context supplied for **one** answer. The same work cited by two answers can therefore be `[3]` in the first and `[7]` in the second, so the web app's conversation source list does not renumber its rows to a conversation-wide sequence. A list numbered 1..n invites the reader to match marker `[4]` in the prose to entry 4, and that entry is a different work whenever the answer cited fewer passages or the conversation holds more than one answer. The source list groups by work and shows every passage number that cites it, rather than renumbering.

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