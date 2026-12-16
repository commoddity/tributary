---
title: Web app, citation links, and the reader
description: The static web app embedded in the Go binary.
sidebar:
  order: 18
---

[0027](/tributary/decisions/0027-separate-web-app/) supersedes embedding the web app in the Go binary. The citation and reader decisions below still stand.

## Context

The browser needs chat, citations, and a way to read the cited passage under the display policy.

## Decision

`frontend/` is an Astro project built static and copied into the Go binary, with SPA fallback for client routes. Views are chat, the conversation list, and the reader. Interactive parts are islands of one UI technology. Article citations open the canonical URL with a text fragment. Video uses an embedded player start time when the platform allows it, otherwise a media-fragment URL. Podcast audio uses a media fragment and a play-from-here control. Books open the reader at the section when policy allows, or show the citation text. The reader shows metadata and the parent unit, with the passage highlighted, and the visible text follows the display policy.

## Consequences

The web tasks build `frontend/` and do not retarget this docs site. Citation links in the product match the deep-link decision.

Intent: [F03](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F03.md) decisions 9, 10, and 11.
