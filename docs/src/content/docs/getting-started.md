---
title: Getting started
description: Build the service, run it, and build this site.
---

The repository [README](https://github.com/commoddity/tributary/blob/main/README.md) is the short start: `make quickstart` asks for API keys and brings up a local Tributary with the sample library. This page is the full setup. You need Go 1.27 and Node 24. This site uses Yarn 4 via corepack.

```bash
make verify   # lint, unit tests, and the Go build
make docs     # install docs dependencies and build this site
```

Start the local database, apply the migrations, and run the HTTP service. The [local stack](/tributary/self-hosting/) page describes the Compose project.

**One command** starts everything: database, migrations, the auth server, the API and the Vite app. Embeddings use DeepInfra — set `TRIBUTARY_EMBED__API_KEY` in `.env.local`:

```bash
make dev-up    # open http://127.0.0.1:5173/ and press Sign in
make dev-down  # stop the API, Vite, and fakeembed; make stack-down stops the database
```

Authentication is part of that command, not a variant of it: the API refuses to start without an identity issuer, and the local auth server is where it comes from. Sign in as `reader@example.test` / `Local-Reader-Password-1`, or `admin@example.test` / `Local-Admin-Password-1` for research and admin routes.

Compose runs the database, the API on `127.0.0.1:8080`, and the Vite app. Uses `tributary.local.yaml` when present, else tracked `tributary.example.yaml` (DeepInfra `Qwen/Qwen3-Embedding-8B`, DeepSeek chat). Override with `TRIBUTARY_CONFIG`.

**Live chat in dev** (DeepSeek, real RAG answers with citations): the web app shows an amber banner while chat is in offline demo mode. Copy `tributary.example.yaml` to `tributary.local.yaml`, copy `.env.local.example` to `.env.local`, set `TRIBUTARY_EMBED__API_KEY` in `.env.local` and add each user's DeepSeek key in the admin panel (keys are never stored in YAML), run `make dev-down` and `make dev-up` again. When chat is live, the banner disappears.

Manual steps:

```bash
make stack-up   # ParadeDB on 127.0.0.1:5432 and tributary on 127.0.0.1:8080
cp tributary.example.yaml tributary.yaml
export TRIBUTARY_DB__URL='postgres://tributary:tributary@127.0.0.1:5432/development?sslmode=disable'
go -C backend run ./cmd/tributary-cli migrate --config tributary.yaml
```

To start from an empty database — after a bad import, or before a measured one —
use the database targets rather than deleting the Docker volume:

```bash
make db-list        # every database, with its document count
make db-count       # documents, chunks, providers in the current database
make db-reset       # drop + recreate + migrate `development`
make db-reset DB=test_evals   # rebuild the sample corpus from scratch
```

`db-reset` never removes the volume and never touches a directory on the host.
It asks for confirmation: type the database name, not `y`. It also refuses
`development` — the database holding your own corpus — unless you pass
`ALLOW_DEV_WIPE=yes`, so a reset aimed at the sample set cannot take your data
with it.

The local server holds separate databases: `development` for your corpus,
`test_evals` for the committed sample corpus, and `test_ci` for tests. Evals read
`test_evals` and refuse `development`, so a measurement can never be taken
against your real data by accident.
The [local stack](/tributary/self-hosting/#starting-clean) page explains the
difference between the volume, a database, and the legacy bind-mount directory.

`make stack-up` already runs the service on port 8080. To run `serve` from source instead, stop that container with `docker compose -f docker/compose/compose.yaml stop tributary`, then:

```yaml
identity:
  issuer: https://auth.example.test/
  audience: https://api.example.test
```

```bash
go -C backend run ./cmd/tributary serve --config tributary.yaml
```

`GET /healthz` returns 200 when the process is up. `GET /readyz` returns 200 with check `db` set to `ok` once `migrate` has run. Before that it is 503 with `migrations_pending`. With an empty `TRIBUTARY_DB__URL` it is 503 with `not_configured`. The [command line](/tributary/reference/cli/) page lists the `migrate` exit codes. Protected routes expect `Authorization: Bearer` plus an access token from the configured issuer, and each route needs one permission. `serve` refuses to start without `identity.issuer` and `identity.audience`; the [local auth setup](/tributary/self-hosting/auth/) page shows how to run the auth server and mint a token. The keys are listed on the [configuration](/tributary/reference/configuration/) page.

The browser UI is the Vite app at `http://127.0.0.1:5173/`. `make web-build` builds that image's input and does not copy it into the Go binary. Press **Sign in** and authenticate at the auth server; the app keeps the access token in memory and asks the same question path as before. If it says "Sign-in is not configured", set the `web_auth` keys from the [local auth setup](/tributary/self-hosting/auth/) page. Earlier threads appear under **Conversations**. A book or article citation opens the source pane on that passage. The span is highlighted when the content response is not shortened. When the display policy shortens the text, the pane says so and links to the original. Pasting /read/{document_id} opens the same reader as a full page. Opening `http://127.0.0.1:5173/search` lists hits from `POST /v1/search`, the kind and source filters are the facet buttons, and choosing a hit opens the same source pane and stays on `/search`. See [display policy](/tributary/concepts/display-policy/). The [web app](/tributary/concepts/web-app/) page describes chat, the source pane, playback, and search.

`make test-integration` runs the database tests against the local stack. `make test-e2e` is the browser proof and is not part of `make verify`.

The [ingest API](/tributary/reference/ingest-api/) and [`tributary-cli push`](/tributary/reference/cli/#push) are available. The public-domain sample corpus lives under `samples/`; sources and licences are in [`samples/PROVENANCE.md`](https://github.com/commoddity/tributary/blob/main/samples/PROVENANCE.md).

To load every sample document on a local stack:

```bash
make stack-up
docker compose -f docker/compose/compose.yaml stop tributary
export TRIBUTARY_DB__URL='postgres://tributary:tributary@127.0.0.1:5432/test_evals?sslmode=disable'
export TRIBUTARY_AUTH__PUSH_TOKEN=<an access token with ingest:write>
go -C backend run ./cmd/tributary-cli migrate --config tributary.yaml
```

This targets `test_evals`, not `development`: the sample corpus never belongs in
the database holding your own data. `make eval-load` is the shorter path — it
uses `EVAL_DB`, refuses `development`, and calls the same `push`.

In `tributary.yaml` set `embed.base_url` to `http://127.0.0.1:8099/v1`, `embed.model` to `fake-sample`, and `embed.endpoint_label` to `fake-sample`. Start the local fake embedder and `serve` from source in separate terminals:

```bash
go run ./scripts/fakeembed
go -C backend run ./cmd/tributary serve --config tributary.yaml
```

Then push the corpus (thirteen contract JSON files, one line per document on stdout):

```bash
make samples-push
```

This flow uses `scripts/fakeembed` only. It does not call a paid embedding host.

This site is published at <https://commoddity.github.io/tributary/> after the repository's Pages source is set to GitHub Actions. The custom domain `tributary.sh` is not configured. Purchase and DNS are a separate human step.
