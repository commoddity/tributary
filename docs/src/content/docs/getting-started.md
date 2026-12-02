---
title: Getting started
description: Build the service, run it, and build this site.
---

Toolchain and install steps are in the repository [README](https://github.com/commoddity/tributary/blob/main/README.md). You need Go 1.27 and Node 24. This site uses Yarn 4 via corepack.

```bash
make verify   # lint, unit tests, and the Go build
make docs     # install docs dependencies and build this site
```

Run the HTTP service (there is no database yet):

```bash
cp tributary.example.yaml tributary.yaml
TRIBUTARY_AUTH__DEV_TOKEN=dev go run ./cmd/tributary serve --config tributary.yaml
```

`GET /healthz` returns 200 when the process is up. `GET /readyz` returns 503 until the local-database task adds a real database check; setting `TRIBUTARY_DB__URL` does not change that today. Protected routes expect `Authorization: Bearer` plus the development token. The keys are listed on the [configuration](/tributary/reference/configuration/) page.

The local database, ingest, and sample corpus are not built yet. Those pages are marked planned.

This site is published at <https://commoddity.github.io/tributary/> after the repository's Pages source is set to GitHub Actions. The custom domain `tributary.sh` is not configured. Purchase and DNS are a separate human step.
