---
title: Research export and UI
description: How a finished report is saved and shown.
sidebar:
  order: 24
---

## Context

A finished report has to leave the product in a form the reader can keep.

## Decision

Exports are Markdown with footnotes, a print-friendly HTML page the browser can print or save as PDF, and EPUB from a maintained Go EPUB library with minimal CSS and endnotes. The research page runs ask, plan review, live progress, the report with footnotes, and export. A jobs list shows the person's jobs.

## Consequences

The export task picks the EPUB library from current maintainer docs and records it. Sharing a report with someone else is deferred.

Intent: [F07](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F07.md) decisions 9 and 10.
