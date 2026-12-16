---
title: Documentation, sample corpus, and neutral wording
description: The docs site, the public sample corpus, and the private-term rule.
sidebar:
  order: 12
---

## Context

Later tasks need a place to document behaviour as they build it, and public examples must not identify a private corpus.

## Decision

`docs/` is this Astro Starlight site, deployed to GitHub Pages. The custom domain `tributary.sh` is a human step and is not configured. Initial pages cover overview, architecture, these decision records, the document contract, the ingest API, self-hosting, configuration, and a link to `planning/FUTURE.md`. Every later task updates the page for the behaviour it changes. `samples/` holds a small neutral public-domain set with provenance: a few books with chapters, several openly licensed articles, and one or two public-domain recordings with timestamped transcripts. A private term list lives in gitignored `.private/banned-terms.txt`. `scripts/check-private-terms.sh` scans commits and can scan the tree and history. Public examples are written fresh. Nothing from `.private/` is copied into tracked files.

## Consequences

Pages whose behaviour is not built yet stay marked planned. Examples in this site use the sample corpus in general terms and do not name a private source. A term-list hit is fixed by rewording.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F01.md) decisions 18, 19, and 21.
