---
title: Separate web app
description: The Vue app is its own image. The API does not serve the UI.
sidebar:
  order: 27
---

## Context

The Astro UI was built into the Go binary and served from the API origin. Later screens are a Vue app that deploys on its own.

## Decision

`frontend/` is a Vite and Vue app with its own image. Local Compose runs the database, the API, and the Vite dev server. The browser uses the web origin. That server proxies `/v1` and `/mcp` to the API. The Go binary does not embed or serve the UI. `http.serve_web_ui` is gone.

## Consequences

`make web-build` builds the web image input and does not copy it into the Go tree. The API image stays an API image. Client fetches stay relative to the web origin.

Intent: [F04](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F04.md) decision 1.
