<h1 align="center">
  <a href="https://commoddity.github.io/tributary/">
    <picture>
      <source height="92" media="(prefers-color-scheme: dark)" srcset=".github/img/tributary-white.svg">
      <img height="92" alt="Tributary" src=".github/img/tributary.svg">
    </picture>
  </a>
  <br>
  <a href="https://github.com/commoddity/tributary/actions/workflows/ci.yml">
    <img alt="CI" src="https://img.shields.io/github/actions/workflow/status/commoddity/tributary/ci.yml?branch=main&style=flat-square&label=%F0%9F%A7%AA%20ci">
  </a>
  <a href="https://commoddity.github.io/tributary/">
    <img alt="Docs" src="https://img.shields.io/badge/%F0%9F%93%96-docs-00ACD7?style=flat-square">
  </a>
  <a href="https://github.com/commoddity/tributary/blob/main/LICENSE">
    <img alt="License" src="https://img.shields.io/github/license/commoddity/tributary?style=flat-square&label=%E2%9A%96%EF%B8%8F&color=00ACD7">
  </a>
</h1>

<p align="center">
  <em>Deep and dialectical research with RAG against a custom archive of knowledge.</em>
</p>

<h3 align="center"><em>"The System Retrieves; the Human Thinks"</em></h3>

<p align="center">
  <a href="https://commoddity.github.io/tributary/"><strong>Documentation</strong></a>
  &nbsp;·&nbsp;
  <a href="#run"><strong>Run</strong></a>
</p>

<h3 align="center">
  Written in <a href="https://go.dev/"><img src=".github/img/go.svg" alt="Go" height="28" valign="middle"></a>
  &ensp;·&ensp;
  Powered by <a href="https://api-docs.deepseek.com/"><img src=".github/img/deepseek.svg" alt="DeepSeek" height="35" valign="middle"></a>
</h3>

---

## 📖 About Tributary

Tributary is a deep research tool that allows a user to build their own knowledge base (the "corpus") from books, online articles, transcripts of podcasts and videos, and more. 

Once the corpus is populated, the user can perform in depth research against the contents, asking questions and receiving strictly cited responses that reference the source material and reasons about the text using a knowledge graph created through relations between concepts while remaining deeply grounded in the ideas of the original authors and creators.

The tool contains its own custom AI harness, vector and embedding pipeline and RAG tool. The result is a research tool that keeps information strictly sourced from the custom corpus, never hallucinates and provides an intellectually rigorous answer set that encourages the user to think deeply about the relations between different philosophical, literary, political, technical and academic work from real humans.

*If this sounds complicated, it should become clear once you use the tool for yourself.*

![A research question, the plan, and the sources it cites](.github/img/demo.gif)

*A research question, the plan Tributary writes before it reads, and the works the answer cites.*


---

**For detailed technical documentation, please see the [docs page](https://commoddity.github.io/tributary/).**

```mermaid
flowchart LR
  You -->|asks| UI[Vue Web App]
  UI --> Service[Tributary API]
  Service -->|sign-in + tokens| ZeroAuthy
  Service --> Database[(Database)]
  Service -->|embeddings| DeepInfra
  Service -->|answers| DeepSeek
```

*The browser holds one `HttpOnly` cookie, never a token. The API is a confidential
client that performs the sign-in exchange and keeps the tokens, so a page refresh
costs nothing and a script in the page has nothing to steal.*

> 🚧 Please note that technical documentation is a work in progress; currently it contains a lot of information, but is not yet fully organized or indexed.

---

## 🚀 Quickstart

One command. It asks for two API keys, then starts Tributary on your machine with a small public-domain library already loaded.

### 📋 Requirements

- Docker
- Go 1.27+
- An embeddings key from [DeepInfra](https://deepinfra.com/)
- A chat key from [DeepSeek](https://platform.deepseek.com/)

### ▶️ Run

This repository publishes the container images and the code. Running an instance is
a deployment concern, kept outside the repository, so there is no one-command local
stack here. A deployment supplies its own database, auth server and ingress; the
[self-hosting](https://commoddity.github.io/tributary/self-hosting/) page states what
the repository publishes.

To build and test the code:

```bash
git clone https://github.com/commoddity/tributary.git
cd tributary
make verify
```

The web app is a separate Vite dev server on `http://127.0.0.1:5173/`; the API
serves no UI. To run the API against your own ParadeDB:

```bash
cp tributary.template.yaml tributary.yaml
export TRIBUTARY_DB__URL='postgres://tributary:tributary@127.0.0.1:5432/development?sslmode=disable'
go -C backend run ./cmd/tributary-cli migrate --config tributary.yaml
go -C backend run ./cmd/tributary serve --config tributary.yaml
```

The [getting started](https://commoddity.github.io/tributary/getting-started/) page
covers the web app, the sample corpus and the test suites.

### 🧭 What that gives you

- A single Go binary that serves the API, and a separate Vite app for the browser.
- `make verify` runs every gate: lint, unit tests, the leak scans and the build.
- `make test-integration` runs the database tests against the database in
  `TEST_DATABASE_URL`.
- Two container images per release, each pinned by digest in the release body.


The sample library is:

- Public-domain books and stories by Tagore, Rizal, Azuela, and Machado de Assis
- Edgar Allan Poe's famous poem *The Raven*
- A transcribed minute of the Apollo 11 landing.

The full list is in [samples/PROVENANCE.md](samples/PROVENANCE.md).

> Example prompt to start a meaningful research session: 
>
> **"How do Tagore's *The Home and the World* and Rizal's *The Social Cancer* show nationalist politics straining loyalty at home?"**

💡 *If the browser blocks the sign-in certificate, run* `make auth-trust-system` *once. The longer notes are in [getting started](https://commoddity.github.io/tributary/getting-started/).*

## Command line

Tributary ships two binaries from the same Go module.

- **`tributary`** runs the HTTP API (`serve` and `version`).
- **`tributary-cli`** is everything else an operator runs from a shell:
  - loading and syncing the corpus (`import`)
  - applying database migrations
  - pushing contract JSON
  - running evaluations
  - checking embedding compatibility

The [command line reference](https://commoddity.github.io/tributary/reference/cli/) on the docs site lists every subcommand, exit codes, and examples.

## 🚧 Active development

Tributary is in active development, with new features and improvements being added regularly. 

The quick start runs today, and names can still change before 1.0. Deferred work is on the [roadmap](https://commoddity.github.io/tributary/roadmap/).

## 🧠 Built with Turboplan

<p align="center">
  <img alt="Turboplan" src="https://raw.githubusercontent.com/commoddity/turboplan/main/.github/img/turboplan.png" width="500">
</p>

This repository is built with [Turboplan](https://github.com/commoddity/turboplan), a methodology pack for long-horizon work in Cursor. You grill an idea, plan a feature, then build it in small verified slices.

Sign-in is [ZeroAuthy](https://github.com/occupysaas/zeroauthy), a self-hosted identity server.

## 📄 License

Apache License 2.0. See [LICENSE](LICENSE).

## Repository

```
backend/                 Go server
  cmd/                   tributary (serve), tributary-cli (import, eval, …)
  database/              queries/, sqlc/, migrations/, store/
  server/                HTTP routes and mounting
  prompts/               Dotprompt files and the loader
  schemas/               document.v1.json
  evals/                 eval package, sample/, theory/, gitignored out/
  openapi.yaml
frontend/                Vue app
docker/
  compose/
  auth/
  Dockerfile
  frontend.Dockerfile
docs/                    this documentation site
samples/
scripts/
```
