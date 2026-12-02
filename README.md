# 🌊 Tributary

```text
 _____     _ _           _
|_   _| __(_) |__  _   _| |_ __ _ _ __ _   _
  | || '__| | '_ \| | | | __/ _` | '__| | | |
  | || |  | | |_) | |_| | || (_| | |  | |_| |
  |_||_|  |_|_.__/ \__,_|\__\__,_|_|   \__, |
                                       |___/
```

## Summary

Tributary is a local service for a mixed-media corpus: articles, books, and
full transcripts of podcasts and videos. A provider pushes a document through
the ingest API. Tributary checks it, splits it into passages, stores those
passages in Postgres, and embeds them. It ships as one Go binary plus one
Postgres database.

## Table of Contents

- [Summary](#summary)
- [❗ The problem](#-the-problem)
- [🛠️ The fix](#️-the-fix)
- [📦 Current build](#-current-build)
- [🚦 Getting started](#-getting-started)
- [✅ Continuous integration](#-continuous-integration)
- [📚 Documentation](#-documentation)
- [📂 Repo layout](#-repo-layout)
- [📚 Dependencies & docs](#-dependencies--docs)
- [🔁 Turboplan](#-turboplan)
- [🔒 Security / invariants](#-security--invariants)
- [📜 License](#-license)

---

## ❗ The problem

| What you try | What happens |
| ------------ | ------------ |
| Ask a general chatbot about material in your own collection | It hasn't read the collection, so it guesses or cites sources you can't check |
| Search with one embedding per document | You find a document, not the passage: a 3-hour transcript or a 300-page book collapses into one vector |
| Paste whole documents into a long-context model | It's slow, it costs a lot, and quality drops as the context grows |

## 🛠️ The fix

Documents arrive as sections (text) or timestamped segments (transcripts).
Tributary checks the document, splits it on that structure, and stores each
passage with a header used for the index. ParadeDB indexes the passage text
for BM25 keyword search and stores a half-precision vector for nearest-neighbor
search. `tributary push` sends a directory of those documents to the ingest API.

```text
provider ──PUT /v1/documents──▶ ingest ─▶ chunk ─▶ embed ─▶ Postgres (BM25 + HNSW)
```

## 📦 Current build

`serve` answers `GET /healthz`, `GET /readyz`, the ingest routes, search, document content, expand, facets, `POST /v1/chat` (SSE quick chat when a chat model chain is configured), conversation list and detail, and `POST /mcp`. `migrate` applies the schema and does not run as part of `serve`. `push` loads contract JSON. `embed check` compares two embedding endpoints before they share one vector set. The sample corpus is English public-domain books and articles under `samples/`. Work that is not in this build is listed in [`FUTURE.md`](FUTURE.md).

## 🚦 Getting started

Toolchain: Go 1.27, golangci-lint 2.15, lefthook 2.2, sqlc 1.31, Node 24 with
Yarn 4 via corepack, Docker Compose, and the local `graphify` CLI.

```bash
make install-hooks     # lefthook: private-term scan + make verify on commit
make help              # all targets
make verify            # lint + unit tests + build — the gate on every commit
```

Start this project's local database and service, apply the migrations, then run
the HTTP service from source:

```bash
make stack-up          # Compose: ParadeDB on 127.0.0.1:5432, tributary on 127.0.0.1:8080
cp tributary.example.yaml tributary.yaml
export TRIBUTARY_DB__URL='postgres://tributary:tributary@127.0.0.1:5432/tributary?sslmode=disable'
go run ./cmd/tributary migrate --config tributary.yaml   # exit 0; rerunning is a no-op
make test-integration  # DB-backed tests against the local stack (TEST_DATABASE_URL overrides the URL)

# serve from source on 8080: stop the Compose service first
docker compose -f deploy/compose/compose.yaml stop tributary
TRIBUTARY_AUTH__DEV_TOKEN=dev go run ./cmd/tributary serve --config tributary.yaml
```

`make stack-down` stops the stack and keeps the database volume.

`--config` sets the YAML path. `TRIBUTARY_CONFIG` is the same path when `--config` is absent. The default path is `tributary.yaml` in the working directory. Override a non-secret key with `TRIBUTARY_<SECTION>__<KEY>` (`TRIBUTARY_HTTP__LISTEN`). `TRIBUTARY_DB__URL` and `TRIBUTARY_AUTH__DEV_TOKEN` are environment only; putting `db` or `auth` in YAML fails startup. `tributary.example.yaml` lists every key and its default.

`GET /healthz` is 200 when the process is up. `GET /readyz` has one check, `db`: `not_configured` when `TRIBUTARY_DB__URL` is empty, `migrations_pending` before `migrate`, `unavailable` when the database cannot be reached, and `ok` (HTTP 200) after `migrate`. Any other status is 503. `serve` does not apply migrations. `GET /v1/whoami` with header `Authorization: Bearer` and the dev token returns the development identity; a missing or wrong token is 401.

`tributary push` ingests contract JSON through the API. The public-domain sample corpus is under `samples/`; see [`samples/PROVENANCE.md`](samples/PROVENANCE.md). After the stack is up, migrations have run, `scripts/fakeembed` is listening, and `serve` has `embed.base_url` `http://127.0.0.1:8099/v1` with model `fake-sample`, load every sample with:

```bash
make samples-push      # tributary push samples/
```

The [Getting started](docs/src/content/docs/getting-started.md) page walks through stopping the Compose app, pointing embed settings at `scripts/fakeembed`, and running this command.

Build the docs site with `make docs`. See [Documentation](#-documentation).

## ✅ Continuous integration

[`.github/workflows/ci.yml`](.github/workflows/ci.yml) runs on every push and every pull request. It uses no repository secrets and calls no paid API. The Go version comes from `go.mod`. golangci-lint is 2.15.0, the same version as the local gate.

| Job | What it runs |
| --- | --- |
| `lint` | golangci-lint 2.15.0 with `.golangci.yml` |
| `test` | `make test` |
| `build` | `make build`, then `make build-binary` (`CGO_ENABLED=0`, output `dist/tributary`) |
| `integration` | `make test-integration` against a digest-pinned ParadeDB service container (`TEST_DATABASE_URL` points at it). |
| `private-terms` | `make check-private-terms` on the full git history. A missing term list prints a notice and the job passes. The list is never stored as a secret. |

The workflow is proven locally. The first push of a branch that contains it is the first live run, and that run is expected to be green.

[`.github/dependabot.yml`](.github/dependabot.yml) checks Go modules and GitHub Actions at `/`, and Yarn at `/docs`, once a week. The `/web` Yarn directory is added when that package exists. The docs workflow is in [Documentation](#-documentation).

## 📚 Documentation

The docs site is an Astro Starlight project in [`docs/`](docs/). Build it with `make docs` (Yarn 4 via corepack: `yarn install --immutable`, then `yarn build`). Node 24.

Until a custom domain is attached, the Pages URL is <https://commoddity.github.io/tributary/>. [`.github/workflows/docs.yml`](.github/workflows/docs.yml) builds the site on every pull request and deploys it from `main` after the repository Pages source is set to GitHub Actions.

Deferred work is listed in [`FUTURE.md`](FUTURE.md).

The [Dependencies & docs](#-dependencies--docs) table lists every dependency and the agent rule that matches it.

## 📂 Repo layout

| Path | For |
| ---- | --- |
| [`README.md`](README.md) | Humans (this file) |
| [`.cursor/rules/`](.cursor/rules/) | Short conventions for coding agents |
| [`.cursor/skills/`](.cursor/skills/) | Invocable agent skills |
| [`docs/`](docs/) | The documentation site |
| [`scripts/`](scripts/) | `check-private-terms.sh` and the local fake embedder |
| `cmd/`, `internal/`, `migrations/`, `queries/`, `schemas/`, `samples/`, `deploy/` | The service, its schema, the sample corpus, and the local stack |
| [`FUTURE.md`](FUTURE.md) | Work that is not in this build |

## 📚 Dependencies & docs

This is a short summary for humans. The detail agents need is in the matching
`.cursor/rules/*.mdc` file. Keep the two in sync.

| Dependency | Role | Docs | Agent rules |
| ---------- | ---- | ---- | ----------- |
| Go 1.27 + golangci-lint v2 | Language, tests, lint | https://go.dev/doc/ | [go.mdc](.cursor/rules/go.mdc) |
| go.yaml.in/yaml/v4 | YAML process configuration | https://pkg.go.dev/go.yaml.in/yaml/v4 | [yaml.mdc](.cursor/rules/yaml.mdc) |
| golang.org/x/text | Unicode NFC and BCP 47 language tags | https://pkg.go.dev/golang.org/x/text/unicode/norm | [text.mdc](.cursor/rules/text.mdc) |
| golang.org/x/net/idna | IDNA lookup form for deep-link host checks | https://pkg.go.dev/golang.org/x/net/idna | [idna.mdc](.cursor/rules/idna.mdc) |
| github.com/santhosh-tekuri/jsonschema/v6 | JSON Schema draft 2020-12 agreement test | https://pkg.go.dev/github.com/santhosh-tekuri/jsonschema/v6 | [jsonschema.mdc](.cursor/rules/jsonschema.mdc) |
| github.com/weaviate/tiktoken-go | Approximate cl100k token counts for chunks | https://pkg.go.dev/github.com/weaviate/tiktoken-go | [tiktoken.mdc](.cursor/rules/tiktoken.mdc) |
| pgx v5 · sqlc · goose | Postgres driver, typed queries, embedded migrations | https://docs.sqlc.dev/ | [database.mdc](.cursor/rules/database.mdc) |
| ParadeDB (pg_search + pgvector) | BM25 and HNSW vector search inside Postgres | https://docs.paradedb.com/ | [paradedb.mdc](.cursor/rules/paradedb.mdc) |
| github.com/pgvector/pgvector-go | Go `halfvec` values over pgx | https://pkg.go.dev/github.com/pgvector/pgvector-go | [pgvector-go.mdc](.cursor/rules/pgvector-go.mdc) |
| Docker Compose | Local stack (database + service) | https://docs.docker.com/compose/ | [local-stack.mdc](.cursor/rules/local-stack.mdc) |
| Qwen3-Embedding-0.6B (local Ollama, hosted bulk API) | Chunk and query embeddings over OpenAI-compatible endpoints | https://huggingface.co/Qwen/Qwen3-Embedding-0.6B | [embeddings.mdc](.cursor/rules/embeddings.mdc) |
| Voyage `rerank-3-lite` | Reranks fused candidates and falls back to fused order on failure | https://docs.voyageai.com/docs/reranker | [reranker.mdc](.cursor/rules/reranker.mdc) |
| MCP Go SDK | Stateless streamable HTTP MCP server with read-only tools | https://github.com/modelcontextprotocol/go-sdk | [mcp-go-sdk.mdc](.cursor/rules/mcp-go-sdk.mdc) |
| Genkit for Go | Model layer: generate/stream, tools, Dotprompt, usage (stable APIs only) | https://genkit.dev/docs/go/ | [genkit.mdc](.cursor/rules/genkit.mdc) |
| Model providers (DeepSeek, Kimi, Z.ai, Thaura; optional Anthropic/Gemini) | OpenAI-compatible chat endpoints; raw `openai-go` v3 fallback | https://genkit.dev/docs/go/integrations/openai-compatible/ | [genkit.mdc](.cursor/rules/genkit.mdc) |
| zeroauthy (Auth0-compatible) | Sign-in, tokens, roles and permissions, Management API | https://github.com/occupysaas/zeroauthy | [zeroauthy.mdc](.cursor/rules/zeroauthy.mdc) |
| Astro + Starlight | Static web app embedded in the binary; docs site | https://docs.astro.build/ · https://starlight.astro.build/ | [astro.mdc](.cursor/rules/astro.mdc) |
| Yarn 4 (corepack) | Package manager for `web/` and `docs/` | https://yarnpkg.com/corepack | [astro.mdc](.cursor/rules/astro.mdc) |
| GitHub Actions + Pages | CI gate, docs deploy, container releases, Dependabot | https://docs.github.com/en/actions | [ci.mdc](.cursor/rules/ci.mdc) |
| Go EPUB library | EPUB 3 export of research reports | https://www.w3.org/TR/epub-33/ | [epub.mdc](.cursor/rules/epub.mdc) |

## 🔁 Turboplan

This repository is developed with the [Turboplan](https://github.com/commoddity/turboplan) methodology.

## 🔒 Security / invariants

- Every route except the health checks requires a development bearer token.
- Ingest payloads are validated before they are stored.
- Secrets come from the environment only (`TRIBUTARY_DB__URL`,
  `TRIBUTARY_AUTH__DEV_TOKEN`, `TRIBUTARY_EMBED__API_KEY`,
  `TRIBUTARY_EMBED__LOCAL_API_KEY`, `TRIBUTARY_EMBED__BULK_API_KEY`). Putting
  `embed.api_key` in YAML fails startup. They are never committed or logged,
  and logs never contain document text at info level.
- No test, lint step or CI job calls a paid model, embedding, reranker or
  transcription API. Evaluation runs are manual and carry an explicit cost cap.
- Tracked files stay neutral. A gitignored `.private/` folder holds
  operator-only material, and `scripts/check-private-terms.sh` blocks
  identifying terms on commit, commit message and push.
- Git history is never rewritten. Authentication changes, destructive
  migrations and secrets wait for an explicit human yes.

## 📜 License

Apache License 2.0 — see [LICENSE](LICENSE).
