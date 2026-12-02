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

Tributary is a provider-agnostic retrieval-augmented chat and research service
for a large mixed-media corpus: articles, books, and full transcripts of
podcasts and videos. Any system that owns documents pushes them in through a
neutral ingest API. Tributary then answers questions with numbered citations
that resolve to the exact paragraph or the exact minute, and writes longer cited
research reports after a human approves the plan. It ships as one Go binary plus
one Postgres database, and runs locally in v1.

## Table of Contents

- [Summary](#summary)
- [❗ The problem](#-the-problem)
- [🛠️ The fix](#️-the-fix)
- [📊 Status](#-status)
- [🚦 Getting started](#-getting-started)
- [✅ Continuous integration](#-continuous-integration)
- [📚 Documentation](#-documentation)
- [📂 Repo layout](#-repo-layout)
- [📚 Dependencies & docs](#-dependencies--docs)
- [🔁 Building with Turboplan](#-building-with-turboplan)
- [🧠 Model recommendations](#-model-recommendations)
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

- **Passage index:** documents arrive as sections (text) or timestamped
  segments (transcripts). They are split into structure-aware chunks, then
  embedded and indexed for both BM25 keyword search and vector search, inside
  one Postgres database.
- **Hybrid retrieval:** BM25 and vector results are fused with reciprocal rank
  fusion, reranked, and diversified across sources. Each hit expands into a
  readable unit (the whole article, a book section, or a transcript window)
  with a precise locator and a deep link.
- **Grounded answers:** quick chat streams an answer with numbered citations.
  Every quote is checked in code against the cited passage. When the corpus
  doesn't cover a question, the answer says so.
- **Research mode:** the service proposes a plan and waits for you to approve
  it. It then gathers evidence in parallel and writes a cited report, which you
  can export as Markdown, a print page or EPUB.
- **Accounts and budgets:** sign-in goes through an Auth0-compatible auth
  server. Each user has daily limits, and the instance has a monthly spending
  cap.
- **Evaluation:** cost-capped runs of a fixed question set measure retrieval
  and answer quality against baselines.

```text
provider ──PUT /v1/documents──▶ ingest ─▶ chunk ─▶ embed ─▶ Postgres (BM25 + HNSW)
                                                                 │
browser ──SSE /v1/chat──▶ harness ──▶ retrieval (fuse → rerank → expand) ◀──┘
MCP client ──POST /mcp──▶ search · fetch · expand · list_facets
```

## 📊 Status

| Area | State |
| ---- | ----- |
| 🧭 Agent rules (`.cursor/rules/`) | Lean: one short always-on hub plus small per-area files |
| 📋 Plan (`planning/phases/`) | 42 tasks across F01–F06, all stubbed — see [INDEX](planning/phases/INDEX.md) |
| 🛠️ Product code | Foundation — document contract, chunking, ParadeDB store, embeddings, ingest API, `push`, and the sample corpus |

| Feature | Name | State |
| ------- | ---- | ----- |
| F01 | Foundation and ingest | ✅ Done |
| F02 | Retrieval and MCP | ⏳ Next |
| F03 | Chat and web UI | ⏳ |
| F04 | Accounts and quotas | ⏳ |
| F05 | Research mode | ⏳ |
| F06 | Evaluation | ⏳ |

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
| [`README.md`](README.md) | 👤 Humans (this file) |
| [`.cursor/rules/`](.cursor/rules/) | 📜 Short conventions for coding agents (always-on: `general.mdc`) |
| [`.cursor/skills/`](.cursor/skills/) | 🧩 Invocable skills: plan, execute, complete, build a whole feature, … |
| [`planning/phases/`](planning/phases/) | 🗂️ Task sequence of record (`INDEX.md` + one stub per task) |
| [`planning/intents/`](planning/intents/) | ✅ Confirmed decisions per feature (`F01.md` … `F06.md`) |
| [`planning/checklists/`](planning/checklists/) | 🧪 Definition of done, security, observability |
| [`planning/spoke-seeds/`](planning/spoke-seeds/) | 📎 Deprecation spoke, copied live only when a task removes a public surface |
| [`scripts/`](scripts/) | 🔍 `check-private-terms.sh` (neutral-wording scan) |
| `cmd/`, `internal/`, `migrations/`, `queries/`, `prompts/`, `openapi/`, `web/`, `docs/`, `samples/`, `evals/`, `deploy/` | 🛠️ Product tree, created by the tasks (target layout in `.cursor/rules/general.mdc`) |

## 📚 Dependencies & docs

This is a short summary for humans. The detail agents need is in the matching
`.cursor/rules/*.mdc` file. Keep the two in sync.

| Dependency | Role | Docs | Agent rules |
| ---------- | ---- | ---- | ----------- |
| Go 1.27 + golangci-lint v2 | Language, tests, lint | https://go.dev/doc/ | [go.mdc](.cursor/rules/go.mdc) |
| go.yaml.in/yaml/v4 | YAML process configuration | https://pkg.go.dev/go.yaml.in/yaml/v4 | [yaml.mdc](.cursor/rules/yaml.mdc) |
| golang.org/x/text | Unicode NFC and BCP 47 language tags | https://pkg.go.dev/golang.org/x/text/unicode/norm | [text.mdc](.cursor/rules/text.mdc) |
| github.com/santhosh-tekuri/jsonschema/v6 | JSON Schema draft 2020-12 agreement test | https://pkg.go.dev/github.com/santhosh-tekuri/jsonschema/v6 | [jsonschema.mdc](.cursor/rules/jsonschema.mdc) |
| github.com/weaviate/tiktoken-go | Approximate cl100k token counts for chunks | https://pkg.go.dev/github.com/weaviate/tiktoken-go | [tiktoken.mdc](.cursor/rules/tiktoken.mdc) |
| pgx v5 · sqlc · goose | Postgres driver, typed queries, embedded migrations | https://docs.sqlc.dev/ | [database.mdc](.cursor/rules/database.mdc) |
| ParadeDB (pg_search + pgvector) | BM25 and HNSW vector search inside Postgres | https://docs.paradedb.com/ | [paradedb.mdc](.cursor/rules/paradedb.mdc) |
| github.com/pgvector/pgvector-go | Go `halfvec` values over pgx | https://pkg.go.dev/github.com/pgvector/pgvector-go | [pgvector-go.mdc](.cursor/rules/pgvector-go.mdc) |
| Docker Compose | Local stack (database + service) | https://docs.docker.com/compose/ | [local-stack.mdc](.cursor/rules/local-stack.mdc) |
| Qwen3-Embedding-0.6B (local Ollama, hosted bulk API) | Chunk and query embeddings over OpenAI-compatible endpoints | https://huggingface.co/Qwen/Qwen3-Embedding-0.6B | [embeddings.mdc](.cursor/rules/embeddings.mdc) |
| Reranker API (Voyage / Cohere / Jina — chosen in planning) | Reranks fused candidates; falls back to fused order on failure | https://docs.voyageai.com/docs/reranker | [reranker.mdc](.cursor/rules/reranker.mdc) |
| MCP Go SDK | Stateless streamable HTTP MCP server with read-only tools | https://github.com/modelcontextprotocol/go-sdk | [mcp-go-sdk.mdc](.cursor/rules/mcp-go-sdk.mdc) |
| Genkit for Go | Model layer: generate/stream, tools, Dotprompt, usage (stable APIs only) | https://genkit.dev/docs/go/ | [genkit.mdc](.cursor/rules/genkit.mdc) |
| Model providers (DeepSeek, Kimi, Z.ai, Thaura; optional Anthropic/Gemini) | OpenAI-compatible chat endpoints; raw `openai-go` v3 fallback | https://genkit.dev/docs/go/integrations/openai-compatible/ | [genkit.mdc](.cursor/rules/genkit.mdc) |
| zeroauthy (Auth0-compatible) | Sign-in, tokens, roles and permissions, Management API | https://github.com/occupysaas/zeroauthy | [zeroauthy.mdc](.cursor/rules/zeroauthy.mdc) |
| Astro + Starlight | Static web app embedded in the binary; docs site | https://docs.astro.build/ · https://starlight.astro.build/ | [astro.mdc](.cursor/rules/astro.mdc) |
| Yarn 4 (corepack) | Package manager for `web/` and `docs/` | https://yarnpkg.com/corepack | [astro.mdc](.cursor/rules/astro.mdc) |
| GitHub Actions + Pages | CI gate, docs deploy, container releases, Dependabot | https://docs.github.com/en/actions | [ci.mdc](.cursor/rules/ci.mdc) |
| Go EPUB library (chosen in planning) | EPUB 3 export of research reports | https://www.w3.org/TR/epub-33/ | [epub.mdc](.cursor/rules/epub.mdc) |

## 🔁 Building with [Turboplan](https://github.com/commoddity/turboplan)

The usual path for a feature:

```text
/grill-me  →  /setup-tasks Fnn  →  /build-entire-feature Fnn
 decide         task stubs           plan, build and close every task
```

Every task goes through three steps, run by hand or by the orchestrator:

```text
  📝 /task-1-plan TXX          opens this task's branch off the current one
        ↓
  🛠️  /task-2-execute TXX      local commits: F01 TXX S1 One sentence.
        ↓
  ✅ /task-3-complete TXX      lint and tests, fix failures, close-out commit, push
```

**`/build-entire-feature Fnn`** runs those three steps for every remaining task
of the feature, in order, each in a fresh agent. It will not start until the
previous feature's pull request is merged into `main`. When the feature is
done, it opens a pull request into `main` for you to merge. It stops and asks
you (as a multiple-choice question) only when a human must decide:

- irreversible steps: auth changes, destructive migrations, secrets
- paid runs without a cost cap
- anything outside this project
- a choice the confirmed intent doesn't settle
- a task that fails twice

**Rules stay small.** Agents get one short always-on file plus the per-area
file for whatever they're editing. A rule is added only after an agent actually
gets something wrong (`/dialectic-of-cognition`). When a feature's last task
closes, its id is swept out of the rules and this README's Status table is
updated.

Commit subjects are one line: feature, task, sub-task, then one sentence.
Example: `F01 T05 S1 Add the document contract types.`
Machine check: `^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$`

Each close-out pushes its branch. Run `scripts/check-private-terms.sh --all`
before the first push of a feature.

## 🧠 Model recommendations

| Tier | Use for | Examples |
| ---- | ------- | -------- |
| Large | `/grill-me`, `/setup-tasks`, `/task-1-plan`, hard dialectic, `/build-entire-feature` orchestration | Frontier reasoning models (Opus-class) |
| Medium | `/task-2-execute`, `/task-3-complete` when dialectic has a real pattern | Strong coding models (Sonnet-class, Composer-class) |
| Small | Routine `/task-3-complete`, mechanical subtasks | Fast coding models |

These are recommendations. A task's plan can ask for a large executor when
needed (`Execute model recommendation: large`).

## 🔒 Security / invariants

- Every non-health endpoint is authenticated. A development token is used
  until token validation lands, and JWTs with permissions after that.
- Input is validated at every trust boundary: ingest payloads, search
  parameters, chat messages, MCP tool arguments and tokens.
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
