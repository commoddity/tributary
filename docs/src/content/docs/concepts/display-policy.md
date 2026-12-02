---
title: Display policy
description: How much passage text a caller is allowed to see.
---

`display.full_text` decides how much verbatim passage text leaves the process. The default is `quotes_only`. `display.quote_words` is the quote length, an integer from 1 through 200, default 60. The keys are on the [configuration](/tributary/reference/configuration/) page.

`quotes_only` returns a quote of at most that many words and the deep link. `no_external_original` returns the full passage only when `canonical_url` is blank or only whitespace. Any other canonical URL, including `https://example.com/a`, gets the same quote. `canonical_url` is the only signal. A media URL does not change the mode. `all` returns the full passage everywhere, and an empty deep link is copied through.

A word is a maximal run that Unicode space does not split. The scan is by code point, not by byte and not by punctuation. `don't` is one word. `São` is one word. An uninterrupted run with no Unicode space, including a space-free script, is one word, and the cap does not split it.

When the passage has at most `display.quote_words` words, the quote is the original string, including leading and trailing space. When it has more, the quote is exactly that many words, sliced from the original so the spaces between them stay. The quote is a substring of the passage. It does not add `...` or `…`.

With no hit span, the window starts at the first word. A hit span is a half-open range of Unicode code points into the passage. The window starts at the first word that overlaps that range. If fewer than the cap remain after that word, the start moves earlier until the window holds the cap. If no word overlaps the span, the window starts at the first word.

A quote needs a deep link that is not blank after trimming. The stored link is the original string, spaces included. A reader link such as `/read/7` is a valid deep link. Full text does not require a link.

In-process search and expand return the full parent text. Display policy does not trim them. MCP `search` snippets, `fetch`, and `expand` use this trim.
