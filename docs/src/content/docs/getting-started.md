---
title: Getting started
description: Build the service, run it, and build this site.
---

This page is the full setup for working on Tributary. You need Go 1.27 and Node 24. This site uses Yarn 4 via corepack. A database is your own: run ParadeDB (the Postgres image with `pg_search` and `pgvector`) and point the service at it.

```bash
make verify   # lint, unit tests, the leak scans, and the Go build
make docs     # install docs dependencies and build this site
```

## The service

The API is one Go binary. It reads a YAML config and takes credentials from the environment.

```bash
cp tributary.template.yaml tributary.yaml
export TRIBUTARY_DB__URL='postgres://tributary:tributary@127.0.0.1:5432/development?sslmode=disable'
go -C backend run ./cmd/tributary-cli migrate --config tributary.yaml
go -C backend run ./cmd/tributary serve --config tributary.yaml
```

`identity.issuer` and `identity.audience` are required; `serve` refuses to start without them. The keys are listed on the [configuration](/tributary/reference/configuration/) page.

`GET /healthz` returns 200 when the process is up. `GET /readyz` returns 200 with check `db` set to `ok` once `migrate` has run. Before that it is 503 with `migrations_pending`. With an empty `TRIBUTARY_DB__URL` it is 503 with `not_configured`. The [command line](/tributary/reference/cli/) page lists the `migrate` exit codes.

Protected routes expect `Authorization: Bearer` plus an access token from the configured issuer, and each route needs one permission. The [auth](/tributary/self-hosting/auth/) page describes the issuer side: the tenant, the clients, and how a token is minted.

## Databases

Three names appear in the development workflow: `development` for your own corpus, `test_evals` for the committed sample corpus, and `test_ci` for tests. The integration suite defaults to `test_evals` and never to `development`, so a test run cannot reach your real data. Evals read `test_evals` and refuse `development`.

Create each one with `createdb` or your own tooling, then migrate it:

```bash
TRIBUTARY_DB__URL='postgres://tributary:tributary@127.0.0.1:5432/test_evals?sslmode=disable' \
  go -C backend run ./cmd/tributary-cli migrate --config tributary.yaml
```

## The web app

The browser UI is a separate Vite app. `make web-build` builds it; it is not copied into the Go binary. The dev server listens on `http://127.0.0.1:5173/` and proxies `/v1` to the API.

```bash
cd frontend && yarn install --immutable && yarn dev   # http://127.0.0.1:5173/
```

Press **Sign in** and authenticate at the auth server; the app keeps the access token in memory and asks the same question path as before. If it says "Sign-in is not configured", set the `web_auth` keys from the [auth](/tributary/self-hosting/auth/) page. Earlier threads appear in the Conversations sidebar, toggled from the floating left capsule. A book or article citation opens the source pane on that passage, and `/read/{document_id}` opens the same reader as a full page. See [display policy](/tributary/concepts/display-policy/). The [web app](/tributary/concepts/web-app/) page describes chat, the source pane, and playback.

## Tests

`make test-integration` runs the database tests against the database in `TEST_DATABASE_URL`. `make test-e2e` is the browser proof and is not part of `make verify`.

## Sample corpus

The public-domain sample corpus lives under `samples/`; sources and licences are in [`samples/PROVENANCE.md`](https://github.com/commoddity/tributary/blob/main/samples/PROVENANCE.md). The [ingest API](/tributary/reference/ingest-api/) and [`tributary-cli push`](/tributary/reference/cli/#push) load it:

```bash
export TRIBUTARY_DB__URL='postgres://tributary:tributary@127.0.0.1:5432/test_evals?sslmode=disable'
export TRIBUTARY_AUTH__PUSH_TOKEN=<an access token with ingest:write>
make samples-push
```

This targets `test_evals`, not `development`: the sample corpus never belongs in the database holding your own data.

For a run with no paid embedding host, point `embed.base_url` at a local fake embedder, set `embed.model` and `embed.endpoint_label` to the same label, and start `scripts/fakeembed` beside the service.

## This site

This site is published at <https://commoddity.github.io/tributary/> after the repository's Pages source is set to GitHub Actions. The custom domain `tributary.sh` is not configured. Purchase and DNS are a separate human step.
