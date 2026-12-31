---
title: Configuration
description: The process configuration that exists today, and the sections later tasks will add.
---

One YAML file, `tributary.yaml`. The tracked template is [`tributary.template.yaml`](https://github.com/commoddity/tributary/blob/main/tributary.template.yaml); copy it to `tributary.yaml` for local development. `--config` sets the path. When the flag is absent, `TRIBUTARY_CONFIG` is the path, and it may name several files separated by commas: they are merged in order with the later one winning, which is how a container layers an overlay over the operator's file. The default path is `tributary.yaml` in the working directory. A production deployment mounts its own file and points `--config` or `TRIBUTARY_CONFIG` at it. This repository does not ship a production config.

The file is the only channel for a non-secret setting. The environment carries credentials (`TRIBUTARY_DB__URL`, the API keys and client secrets in [Secrets](#secrets)) and the config path, nothing else: a non-secret variable fails startup with `config: TRIBUTARY_<SECTION>__<KEY> is not a secret: set <section>.<key> in the config file`. A compose `${VAR:-default}` cannot shadow a file that says something different, because there is no such variable.

Unknown YAML keys fail startup. The error names the key and does not include the value.

## HTTP and logging

| Key | Default |
| --- | --- |
| `http.listen` | `127.0.0.1:8080` |
| `http.shutdown_timeout` | `10s` |
| `log.level` | `info` |

`log.level` is one of `debug`, `info`, `warn`, `error`. `http.shutdown_timeout` is a Go duration and must be greater than zero. `http.listen` is `host:port`. The browser UI is the Compose `web` service, not a configuration key. The API listens on `http.listen` and does not serve the UI.

Logs are JSON. Each line has a component. Request logs carry a request id. Document text, tokens, and keys are not written at info level.

## Ingest

| Key | Default |
| --- | --- |
| `ingest.max_document_bytes` | `10000000` |
| `ingest.max_documents` | `100` |
| `ingest.max_request_bytes` | `25000000` |

`ingest.max_document_bytes` is the largest raw JSON body of one document, in bytes. It is a positive integer of at most `50000000`. 10 MB is `10000000` bytes. Any other value fails startup. The [document contract](/tributary/reference/document-contract/) page describes what the limit applies to.

`ingest.max_documents` is the most documents allowed in one ingest batch request, from 1 to 1000. `ingest.max_request_bytes` caps the raw JSON body of a batch request in bytes, from 1 to 100000000 (25 MB default is `25000000`). These limits are independent of `ingest.max_document_bytes`: a batch may hold many documents each below the per-document cap, and the request cap may be reached before the document count cap.

## Chunking

| Key | Default |
| --- | --- |
| `chunk.max_tokens` | `400` |
| `chunk.transcript_window` | `90s` |

`chunk.max_tokens` is an integer from 300 to 500. `chunk.transcript_window` is a Go duration from `60s` to `120s`. `1m30s` is the same window as `90s`. Any other value fails startup. The error names the key and does not include the value. The [chunking](/tributary/concepts/chunking/) page describes what these control. Token counts are approximate.

## Embeddings

| Key | Default |
| --- | --- |
| `embed.base_url` | empty |
| `embed.model` | empty |
| `embed.endpoint_label` | `local` |
| `embed.batch_size` | `32` |
| `embed.concurrency` | `4` |
| `embed.request_timeout` | `30s` |
| `embed.max_retries` | `3` |
| `embed.max_input_tokens` | `3072` |
| `embed.dimensions` | `1024` |
| `embed.query_instruction` | `Given a research question, retrieve passages that answer it` |

Set `embed.base_url` and `embed.model` together or leave both empty. Empty embed settings leave PUT `/v1/documents` at 503 `not_configured`; delete, reconcile, and run reads still run. `embed.base_url` is an absolute `http` or `https` URL with a host, trimmed of one trailing slash, and must not end in `/embeddings`; the client appends `/embeddings`. Example prefixes: `http://127.0.0.1:11434/v1` with model `qwen3-embedding:0.6b-fp16` (local Ollama), and `https://api.deepinfra.com/v1/openai` with model `Qwen/Qwen3-Embedding-0.6B` (bulk host). The tag `qwen3-embedding:0.6b` without `-fp16` is a different quantisation and is not the right local model for the compatibility check.

`embed.endpoint_label` labels which endpoint produced vectors in the database. `embed.batch_size` is from 1 to 128. `embed.concurrency` is from 1 to 8. `embed.request_timeout` is a positive Go duration up to `2m`. `embed.max_retries` is from 0 to 8 (extra attempts after the first). `embed.max_input_tokens` is from 256 to 30000; inputs above this fail before HTTP. `embed.dimensions` is the vector width requested from the endpoint, and `1024` is the only accepted value because it is the only width the schema stores. It is sent on every request: omitting it returns the model's native width, which is wider than 1024 for most Matryoshka models (`qwen3-embedding:4b` returns 2560). `embed.query_instruction` must be a single line. It is the instruction the [retrieval](/tributary/concepts/retrieval/) pipeline puts on a query.

### Local or hosted

Both are ordinary OpenAI-compatible endpoints, so switching is a config change, not a code change. The same `embed` keys serve either.

| | Local Ollama | Hosted |
| --- | --- | --- |
| `base_url` | `http://127.0.0.1:11434/v1` | `https://api.deepinfra.com/v1/openai` |
| `model` | `qwen3-embedding:4b` | `Qwen/Qwen3-Embedding-8B` |
| `api_key` | leave empty | `TRIBUTARY_EMBED__API_KEY` |
| `endpoint_label` | `ollama-qwen3-4b` | `deepinfra-qwen3-8b` |

Two rules make a switch safe. Set `endpoint_label` differently for a different model or host, because `model` plus `endpoint_label` identifies an embedding set and vectors from two sets are never compared. Then re-embed rather than migrating: there is no conversion between one model's vectors and another's, and `embedding_sets` lets both exist so the old set stays usable until the new one is proven. See [Embedding endpoint](/tributary/decisions/0026-embedding-endpoint/) and the [local stack](/tributary/self-hosting/#starting-clean).

Measured on a 16-core CPU with no GPU, ~150-token inputs, batch 32: `qwen3-embedding:4b` sustains about 5 items/s and `bge-m3` about 1. Model size alone does not predict CPU speed, so measure a candidate before choosing a smaller one.

## Search

| Key | Default |
| --- | --- |
| `search.bm25_limit` | `100` |
| `search.vector_limit` | `100` |
| `search.rrf_k` | `60` |
| `search.rerank_candidates` | `40` |
| `search.keep` | `12` |
| `search.max_per_document` | `3` |
| `search.max_per_source` | `4` |
| `search.max_query_bytes` | `2000` |

`search.bm25_limit` and `search.vector_limit` are from 1 to 500. `search.rrf_k` is from 1 to 1000. `search.rerank_candidates` is how many fused rows are sent when a reranker is configured (20–150, default 40). It is not a search-results limit: the reranker reorders that window and `search.keep` decides how many survive. A fused list shorter than 20 rows is not sent at all, because reranking a handful of rows costs the same per passage and changes nothing a reader notices. `search.keep` is from 10 to 20. `search.max_per_document` is from 1 to 20. `search.max_per_source` is from 1 to 50. `search.max_query_bytes` is from 1 to 8000. Any other value fails startup with `config: invalid <key>` and the error does not include the value. The [retrieval](/tributary/concepts/retrieval/) page describes how the pipeline uses these limits.

## Chat

| Key | Default |
| --- | --- |
| `chat.context_budget_tokens` | `200000` |
| `chat.min_passages` | `3` |

`chat.context_budget_tokens` is from 16000 to 1000000 and `chat.min_passages` from 1 to 10. The budget is the total passage text supplied to one clarification answer, across every retrieved passage. Spend is bounded by this number whatever the length of the retrieved sections, and the number of passages follows from it: short sections fit more of them, and a single section larger than the whole allowance is supplied as a marked extract instead of inflating the prompt. A follow-up on a finished report supplies each cited work's **parent section** — the whole article, or the chapter a cited chunk sits in — because a fragment read without the argument that frames it is attributed to the wrong work. A paired measurement on the restored corpus scored the parent-section arm 20 of 21 judged dimensions against 13 of 28 for chunk bodies, for under two cents more per four questions. A search over the cited works fills whatever the budget leaves. `chat.min_passages` is included even when the budget is already spent, because an answer with no context is worse than an overspent one. The read is logged at info as `context_budget` with `budget_tokens`, `used_tokens`, `passages`, `omitted` and `candidates`, and records the `unit` each passage was supplied as: `chunk` for a cited chunk's own body, `section` for an expanded parent section. The candidate pool is bounded by `search.keep` and `search.max_per_document` rather than by the budget: at 64,000 nothing was omitted, so raising the budget alone changed nothing.

## Reading

| Key | Default |
| --- | --- |
| `reading.transcript_pad` | `120s` |

`reading.transcript_pad` is a Go duration from `0s` through `600s`. It is the time added before and after a transcript hit when building a [reading unit](/tributary/concepts/retrieval/). The 4000-token cap is fixed and is not a configuration key. Any other value fails startup with `config: invalid reading.transcript_pad` and the error does not include the value.

## Links

| Key | Default |
| --- | --- |
| `links.deny_hosts` | empty |

`links.deny_hosts` is one comma-separated string of hostnames. A YAML sequence is invalid. An empty string means no denied hosts. Names are trimmed, lowercased, and empty pieces are dropped. A name must be letters, digits, dots, and hyphens, must not start or end with a dot or hyphen, and must not contain `..`. A link is omitted when its host equals a listed name or is a subdomain of one. The [retrieval](/tributary/concepts/retrieval/) page describes the link each kind gets.

## Display

| Key | Default |
| --- | --- |
| `display.full_text` | `quotes_only` |
| `display.quote_words` | `60` |

`display.full_text` is `quotes_only`, `no_external_original`, or `all`. `display.quote_words` is an integer from 1 through 200. Any other value fails startup with `config: invalid display.full_text` or `config: invalid display.quote_words`, and the error does not include the value. Search snippets, document content, expand, and MCP `search` snippets, `fetch`, and `expand` use `display.full_text`. The [display policy](/tributary/concepts/display-policy/) page describes how the quote is chosen.

## Reranking

| Key | Default |
| --- | --- |
| `rerank.provider` | `none` |
| `rerank.model` | `rerank-3-lite` |
| `rerank.base_url` | `https://api.voyageai.com/v1` |
| `rerank.timeout` | `3s` |
| `rerank.max_doc_tokens` | `500` |
| `rerank.max_query_tokens` | `1000` |

`rerank.provider` is `none` or `voyage`. `none` does not call a reranker. `voyage` calls Voyage `rerank-3-lite` at `POST {rerank.base_url}/rerank`. `rerank.model` must be non-empty. `rerank.base_url` is an absolute `http` or `https` URL with a host, trimmed of one trailing slash, with no userinfo, query, or fragment, and the path must not end in `/rerank`. `rerank.timeout` is a positive Go duration up to `3s`. `rerank.max_doc_tokens` is from 1 to 2000. `rerank.max_query_tokens` is from 1 to 4000. Any other value fails startup with `config: invalid <key>` and the error does not include the value. The [retrieval](/tributary/concepts/retrieval/) page describes the window, the keep cut, and the fallback.

## MCP

| Key | Default |
| --- | --- |
| `mcp.name` | `tributary` |
| `mcp.instructions` | See below |

`mcp.name` is 1–64 bytes. Every byte must be a letter, digit, hyphen, underscore, or period. Any other value fails startup with `config: invalid mcp.name` and the error does not include the value.

`mcp.instructions` is trimmed. After trim it must be 1–2000 bytes. Any other value fails startup with `config: invalid mcp.instructions` and the error does not include the value.

Default instructions:

`Search the corpus, then fetch a document by its id to read a page. Call expand with a chunk_id to read the surrounding section. Cite the title and the url returned by the tool. Verbatim text follows the server display policy and may be shorter than the stored passage.`

The [MCP tools](/tributary/reference/mcp/) page describes `POST /mcp` and the four read-only tools.

## Secrets

These values are environment variables. Putting the `db` or `auth` namespace in the YAML file fails startup.

| Variable | Meaning |
| --- | --- |
| `TRIBUTARY_DB__URL` | Database URL. Empty means the database is not configured. |
| `TRIBUTARY_AUTH__PUSH_TOKEN` | Optional static bearer token `tributary-cli push`/`import` sends. When unset, the CLI mints `ingest:write` tokens from `identity.ingest_client_id` + `TRIBUTARY_AUTH__CLIENT_SECRET`. |
| `TRIBUTARY_AUTH__CLIENT_SECRET` | Client secret paired with `identity.ingest_client_id` for client-credentials token minting. |
| `TRIBUTARY_AUTH__EXPORT_TOKEN` | Bearer token `tributary-cli import export`/`sync` sends to the export feed. |
| `TRIBUTARY_IDENTITY__EVAL_CLIENT_SECRET` | Client secret paired with `identity.eval_client_id` for API-mode evaluation token minting. |
| `TRIBUTARY_EMBED__API_KEY` | Embedding endpoint key for ingest. An empty value sends no `Authorization` header on embedding requests. |
| `TRIBUTARY_EMBED__LOCAL_API_KEY` | Key for the local side of `tributary-cli embed check` only. |
| `TRIBUTARY_EMBED__BULK_API_KEY` | Key for the bulk side of `tributary-cli embed check` only. |
| `TRIBUTARY_RERANK__API_KEY` | Voyage rerank key. Empty is valid only for `rerank.provider: none`. `voyage` with an empty key fails startup with `config: missing rerank.api_key`. |
| `TRIBUTARY_MODELS__<PROVIDER>_API_KEY` | API key for the named model provider row (provider key uppercased). Empty skips registering that plugin when keys are required, except `deepseek` rows, which stay registered for per-subject keys. |
| `TRIBUTARY_KEYS__ENCRYPTION_KEY` | Standard base64 of 32 random bytes that seals per-user provider keys at rest. Required when `TRIBUTARY_DB__URL` is set; `serve` refuses to start with a missing or malformed key. There is no `keys` YAML section. |

Putting `embed.api_key` in the YAML file fails startup with `config: secret key "embed.api_key" is not allowed in YAML`. The process embedding key is environment-only, like the database URL. Putting `rerank.api_key` in the YAML file fails startup with `config: secret key "rerank.api_key" is not allowed in YAML`.

`TRIBUTARY_CONFIG` is only the file path. It is not a secret.

`TRIBUTARY_AUTH__DEV_TOKEN` no longer exists. Setting it fails startup with `config: TRIBUTARY_AUTH__DEV_TOKEN is not supported; configure identity.issuer and identity.audience`.

## Identity

The `identity` section is non-secret. `issuer` and `audience` are set together or both left empty; `serve` refuses to start without them. See [local auth setup](/tributary/self-hosting/auth/).

| Key | Default | Meaning |
| --- | --- | --- |
| `issuer` | empty | The auth server issuer. Must be an absolute `https` URL with no userinfo, query or fragment, and must equal discovery's `issuer` byte for byte, trailing slash included. |
| `audience` | empty | The API identifier the token's `aud` must contain. At most 2048 bytes. |
| `jwks_cache_ttl` | `10m` | How long a key set is reused before a refetch. Between `1m` and `24h`. |
| `leeway` | `30s` | Clock skew allowed for `exp` and `nbf`. Between `0s` and `5m`. |
| `ca_file` | empty | Extra PEM certificate for the issuer's TLS. Empty trusts the system pool. |
| `management_client_id` | empty | The Management API client that mounts the admin routes. Non-secret. Empty leaves the admin screen off. Its secret is env-only: `TRIBUTARY_IDENTITY__MANAGEMENT_CLIENT_SECRET`. |
| `connection` | `Username-Password-Authentication` | The auth-server connection a new invited user is created on. |
| `ingest_client_id` | empty | Non-secret client id `tributary-cli` uses to mint `ingest:write` tokens via client credentials. Its secret is env-only: `TRIBUTARY_AUTH__CLIENT_SECRET`. |
| `eval_client_id` | empty | Non-secret client id for API-mode evaluation (`tributary-cli eval run --api-url`). Its secret is env-only: `TRIBUTARY_IDENTITY__EVAL_CLIENT_SECRET`. |

Validation errors never echo the configured value. An invalid issuer reports `config: invalid identity.issuer`; a good issuer with no audience reports `config: invalid identity.audience`; a cache TTL or leeway outside its range reports `config: invalid identity.jwks_cache_ttl` or `config: invalid identity.leeway`.

## Usage and limits

Every answered question is metered. Before the model call, Tributary reserves a cost estimate against the subject's daily count and the subject's month-to-date spend; afterwards it records one row per model call with the actual tokens and cost. The estimate is sized from the assembled prompt for a clarification (the report's gathered passages plus the question), and from the request messages for the suggestion pool, not from the raw question text.

| Key | Default | Meaning |
| --- | --- | --- |
| `daily_quick` | `20` | Answers per subject per UTC day. `0` means unlimited. |
| `daily_research` | `1` | Research jobs per subject per UTC day. A job counts when it is created. `0` means unlimited. |
| `monthly_cap_usd` | `20` | Spending cap per subject per UTC month. `0` means unlimited. |
| `estimate_output_tokens` | `800` | Output-token budget reserved before a call, between 1 and 8192. |

These values seed the database on first migration; the admin API changes them at runtime without a restart. A negative value fails startup with `config: invalid usage.<key>`.

A refusal is HTTP 429 `{"code":"limit_reached","message":"…","resets_at":"<RFC3339>"}` before the stream opens. `resets_at` is the next UTC midnight for the daily limit and 00:00 UTC on the first of next month for the cap. Each subject has its own cap; one subject reaching it does not pause another. A caller holding `admin:manage` is exempt from the daily counts and the per-subject monthly cap, so an operator can always run research and clarifications. Utility work such as the suggestion pool is its own `system:suggestions` subject with the same cap. When a subject's cap is reached, its model calls pause, but search, document fetch, expand, facets and MCP keep working. `GET /v1/admin/spend` returns the instance totals plus a `subjects` map of per-subject spend and outstanding reservations. The weekly drop on both balance routes is a delta between readings this app stores itself, because neither provider publishes usage history: samples older than 90 days are pruned on write, one is taken daily in the background, and one on every live read. With no reading old enough to compare, the figure is absent rather than zero.

## Admin

The admin routes exist only when `identity.management_client_id` and
`TRIBUTARY_IDENTITY__MANAGEMENT_CLIENT_SECRET` are both set. Every one requires
`admin:manage`.

| Route | Behaviour |
| --- | --- |
| `GET /v1/admin/users` | Every user with their role, today's answered questions, their effective daily quick and research limits (`daily_quick_limit`, `daily_research_limit`), and `spend_usd` (their month-to-date settled spend). `limit_is_override` and `daily_research_override` are true when the limit came from `app_metadata.tributary` rather than the instance default. Each user also carries `key` metadata (`provider`, `label`, `last4`) or `null`; the raw key, hash and ciphertext are never returned. |
| `GET /v1/admin/settings` | The instance defaults: `daily_quick`, `daily_research`, `monthly_cap_usd`. Also the live chat wiring: `chat_provider`, `chat_model`, `chat_fallback`, `chat_choices`, `chat_routing`, `routing_choices`, and `chat_key_last4`. |
| `GET /v1/admin/balance` | The instance account's provider balance: `total_usd`, `granted_usd` (expiring free credit, present only when non-zero), `topped_up_usd`, `available`, and `weekly_drop_usd`. Reads live with the instance key and stores the reading. A provider with no balance endpoint is 503, never a zero. |
| `GET /v1/admin/users/{id}/balance` | One user's provider balance now: `balance_usd`, `weekly_drop_usd`, `read_at`, and `note` when the read used the instance key because the user holds none. Each read is stored. A failed read is 502, never a zero. |
| `GET /v1/admin/spend` | `spend_usd` and `outstanding_usd` (instance totals), `cap_usd`, and `subjects` (per-subject `{spend_usd, outstanding_usd}`) for the current UTC month. |
| `GET /v1/admin/pricing` | Every subject that spent this UTC month, labelled with their email: `spend_usd`, `outstanding_usd`, the token split (`input_tokens`, `cached_input_tokens`, `output_tokens`, `reasoning_tokens`), `by_kind`, `by_method` (an empty key holds calls with no job), `by_provider` keyed `provider/model`, and `route_reasons` counting `trigger`, `pin`, `refusal` and `provider_error`. A subject the identity provider no longer knows is listed with an empty email rather than dropped. No question or passage text. |
| `GET /v1/admin/users/{id}/pricing` | That user's research jobs created this UTC month: `id`, `method`, `spend_usd`, `state`, `fallback_pinned`, `fallback_reason` and `created_at`. The question is never included. |
| `POST /v1/admin/users` | Invite: `{email, role, key?, label?}`. An optional DeepSeek API key (`sk-...`) is validated and stored encrypted for the new user; an invalid key returns 400 `invalid_key` before the user is created. Returns `{id, ticket}`; the ticket is a one-time password-change link. A duplicate email is 409 `user_exists`. |
| `PUT /v1/admin/users/{id}/key` | `{key, label?}`. Sets or replaces that user's DeepSeek API key and returns metadata only (`provider`, `label`, `last4`). An invalid key returns 400 `invalid_key`; the key is never echoed in errors or logs. |
| `PUT /v1/admin/users/{id}/roles` | `{role}`, one of `reader`, `researcher`, `admin`. Refuses to change the caller's own role: 403 `cannot_change_own_role`. |
| `PUT /v1/admin/users/{id}/limits` | `{daily_quick, daily_research}`. Absent or zero means the instance default. Invalidates that user's cached limits, so the next request uses the new value. |
| `PUT /v1/admin/settings` | `{daily_quick, daily_research, monthly_cap_usd, chat_model, chat_routing, chat_key}`. The limiter picks the limits up without a restart; `chat_model` and `chat_routing` change the live chain in place, and `chat_key` replaces the instance key of the chat provider. A model with no price row, or a strategy the router does not accept, is 400. |
| `PUT /v1/admin/branding/logo` | Any subset of `{full_logo, icon_logo, favicon_logo, og_image, site_name, site_description}`, each image a data URL of a PNG, WebP, JPEG, ICO or SVG up to 256 KiB. An omitted field keeps its stored value; an empty image field clears that image, and an empty `site_name` restores the product's name. `site_name` is at most 80 characters and `site_description` at most 300. `indexable` is a boolean, false by default. SVG is sanitized; the full and icon variants are still required together the first time. |
| `DELETE /v1/admin/branding/logo` | Clears the uploaded images so the bundled logo and favicon show. |

An auth-server outage on a read answers 502 `identity_unavailable`; it never breaks chat,
because the limiter falls back to the configured limits.

## Routes that read this configuration

| Route | Behaviour |
| --- | --- |
| `GET /healthz` | 200 and `{"status":"ok"}` when the process is up. |
| `GET /readyz` | A `checks` array with one check, `db`. Its status is `not_configured` when `TRIBUTARY_DB__URL` is empty, `ok` when the database answers and every migration is applied, `migrations_pending` when it answers but `tributary-cli migrate` has not run, and `unavailable` when it cannot be reached. The response is 200 only when the status is `ok`, otherwise 503. |
| `GET /v1/whoami` | With a valid access token carrying `chat:use`, returns `subject` and `name`. A missing or invalid token is 401; a token without the permission is 403. |
| `GET /v1/branding/logo` | Public read; `?variant=full` (default) or `?variant=icon` returns the stored logo bytes with `Content-Type`, `X-Content-Type-Options: nosniff`, and `Cache-Control: no-store`, or 404 when unset. `?tone=light\|dark\|auto` recolours a one-colour SVG (default `auto`, which follows the reader's colour scheme); a raster image is served unchanged. |
| `GET /v1/branding/favicon` | Public read that always answers: the stored favicon, else the bundled mark. Takes the same `tone` parameter. |
| `GET /v1/branding/meta` | Public read that always answers: `{name, description, image_path}`, the instance's own or the product's. The web server writes these into the served HTML as `og:` tags; `image_path` is relative. |
| `GET /v1/branding/og-image` | Public read: the uploaded link-preview image, else the uploaded full logo, else the bundled mark. |
| `GET /robots.txt` | Public read. `Disallow: /` unless the instance is marked indexable, which serves `Allow: /`. |
| `GET /v1/usage/me` | With a valid access token carrying `chat:use`, returns the caller's effective daily limits (`daily_quick_limit`, `daily_research_limit`), today's used counts (`daily_quick_used`, `daily_research_used`) and research plans made today and all time (`research_plans_today`, `research_plans_all_time`). No spend or cap figures are returned. |
| `PUT /v1/documents` | Batch upsert. See [ingest API](/tributary/reference/ingest-api/). |
| `DELETE /v1/documents` | Batch delete by provider and external id. |
| `POST /v1/providers/{provider}/reconcile` | Delete documents missing from the provider id list. |
| `GET /v1/ingest/runs/{id}` | Status for one ingest run. |
| `GET /v1/search` | Search. See [search API](/tributary/reference/search-api/). |
| `POST /v1/search` | Search with a JSON body. |
| `GET /v1/documents/{id}` | Document metadata. |
| `GET /v1/documents/{id}/content` | One page of document text. |
| `POST /v1/expand` | Reading unit for one chunk. |
| `GET /v1/facets` | Corpus counts. |
| `POST /mcp` | MCP streamable HTTP endpoint. Requires the `mcp:read` permission. See [MCP tools](/tributary/reference/mcp/). |

## Models

Ordered provider chains drive chat and utility generation. Keys name provider rows under `models.providers`. Each chain entry is `{provider, model}` where `provider` matches a row key.

| Key | Default |
| --- | --- |
| `models.chat_chain` | empty |
| `models.utility_chain` | empty |
| `models.providers` | empty |
| `models.limits` | empty |
| `models.prices` | empty |

Provider `kind` is one of `deepseek`, `kimi`, `zai`, `openai_compatible`, `anthropic`, `googlegenai`, or `fake`. `fake` uses a built-in scripted model (no API key) for a local UI smoke test. The committed example uses DeepSeek and does not select that kind. `openai_compatible` requires `base_url` (HTTPS host, same rules as `embed.base_url`). Optional `implementation` is `genkit` (default) or `raw` (direct `openai-go` v3). Optional `subject_keys: true` makes a signed-in reader's own stored key for that provider be used for their calls; without it the instance key is used. A `deepseek` provider keeps subject keys unless the flag says otherwise, for configs written before the flag existed. Limits entries may set `concurrency` and `requests_per_minute` (non-negative integers). Prices rows list `provider`, `model`, `input_per_mtok`, `output_per_mtok`, and optional `reasoning_per_mtok` and `cached_input_per_mtok` (USD per million tokens).

Every configured hop needs a price row, except a `fake` provider. Startup refuses a chain that names an unpriced hop, because the monthly cap cannot see spend it cannot price. A settled call is billed as `(input - cached) × input rate + cached × cache rate + output × output rate + reasoning × reasoning rate`; the provider's input count already includes the cached tokens, so charging all of it at the input rate would bill a cache hit twice. A call whose model has no row is refused at settle time rather than stored as free. `usage_events` rows written before this formula existed were billed the old way, charging a cache hit at both the input and the cache rate; they were not repriced, so a month total that spans the change mixes the two meters. The admin pricing read reports what each row recorded and does not restate history.

Empty chains let the server start headless; chat and utility handlers return `not_configured` when no hop has a key or `fake` kind. YAML `api_key` fields under `models.providers` are rejected.

Model API keys use `TRIBUTARY_MODELS__<PROVIDER>_API_KEY` where `<PROVIDER>` is the YAML provider key uppercased, for example `TRIBUTARY_MODELS__DEEPSEEK_API_KEY` for a `deepseek` row.

Signed-in generation (chat, clarify, research) on a `deepseek` hop uses the signed-in user's stored DeepSeek key, never the instance key. A subject with no stored key gets a `key_missing` refusal (`add a DeepSeek API key in the admin panel`). The instance `TRIBUTARY_MODELS__DEEPSEEK_API_KEY` remains for subjectless utility work, such as the suggestion pool, and for evaluations.

### A fallback for a refused answer

A model that declines ("I am sorry, I cannot answer that question"), or that finishes with `blocked` or `content_filter`, is treated as a failed hop, and the chain moves to the next entry. A hop with no API key is skipped, so a chain works unchanged until the fallback's key is set. After that kind of refusal, later calls on the same research job start on the fallback hop while the prompt still carries the question's distinctive terms. A network error on the primary hop does not pin the job.

**The fallback is an uncensored build of the same weights.** Censorship is in the weights, not the serving host, so a serving-host copy of the same model refuses identically: on the same refused prompt, a copy of the same model on another host declined identically to the provider's own endpoint, and an unrelated model returned `data_inspection_failed`. What does answer is a model whose refusals were removed by fine tune — an abliteration or a compliant-data fine tune of the primary's own weights, served by a host that does not apply its own filter.

The committed example is two hops on one OpenAI-compatible router: `glm-5.3-flash-uncensored`, then `deepseek-v4.1-flash-uncensored` as the refusal hop. Both answer refused prompts, produce `[n]` citation markers the verifier recognises, and return the planner's JSON; the uncensored DeepSeek build is 1M-context and honours `reasoning_effort: none`, so a judge or planner call can skip thinking. **Every hop a chain names needs a `models.prices` row.** Startup refuses an unpriced hop, because the monthly cap cannot see spend it cannot price; the shipped template prices both hops and `TestShippedTemplatePricesEveryChainHop` holds it there. A provider appears at most once per chain, and startup refuses a chain that names one twice, because a refusal would otherwise loop between its hops.

A competing uncensored build was measured and rejected: it wrote a longer report with more sources but its planner returned unparseable JSON in two of three runs, and a refusal hop that cannot plan is worse than one that writes less. A model that writes markers the verifier drops fails regardless of how well it answers; `(1)(2)(3)` is not `[1]`.

## Research

| Key | Default |
| --- | --- |
| `research.method_dirs` | empty |
| `research.job_budget_usd` | `0.25` |
| `research.lease_ttl` | `30s` |
| `research.gap_round_cap` | `0` |
| `research.rewrite_round_cap` | `1` |
| `research.rerank` | `false` |
| `research.temperature` | empty |
| `research.writer_thinking` | `on` |
| `research.reviewer_thinking` | `on` |
| `research.trigger_terms` | empty |
| `research.vocabulary` | `false` |
| `research.post_harvest_checkpoint` | `false` |

`research.method_dirs` is one comma-separated string of directories of extra [method documents](/tributary/reference/method-documents/). A YAML sequence is invalid. An empty string loads only the four methods shipped in the binary. Pieces are trimmed and empty pieces are dropped. A value that is only commas fails startup with `config: invalid research.method_dirs`, and the error does not include the value. A configured directory that does not exist fails `tributary serve` before it opens the database.

`research.vocabulary` is `true` or `false` and defaults to `false`: when enabled, a matching entry from the operator-curated vocabulary is passed to the planner prompt as optional reference material, and an empty or disabled vocabulary changes nothing. `research.post_harvest_checkpoint` is `true` or `false` and defaults to `false`: when enabled, a first-question job (not a follow-up and not `simple-retrieval`) pauses in `awaiting_review` after harvest with a `post_harvest` phase marker, showing the per-sub-question coverage before writing; approving writes, and stopping returns to the editable plan. `research.job_budget_usd` is from 0.05 to 2. It is reserved against the monthly cap when a job is created, and it is that job's spend ceiling. `research.lease_ttl` is a Go duration from `5s` to `120s`. It is how long a worker holds a claimed job, renewed every third of that while a step runs. `research.gap_round_cap` and `research.rewrite_round_cap` are integers from `0` to `5`. The gap cap defaults to `0`, so a default job does not harvest again after review gaps; the rewrite cap defaults to `1`. `research.rerank` is `true` or `false` and defaults to `false`: research searches keep fused order instead of paying for the reranker, which cost about ten seconds per query on a real corpus. `research.temperature` is optional; empty leaves the model default, and a value must be between `0` and `2`. `research.trigger_terms` is a YAML sequence of words and phrases, empty by default and file-only: no environment variable reaches it. A question that contains one of them as a whole token or phrase starts on the refusal hop instead of spending a refused primary call first, and the job stays there while the question's terms remain. Matching folds case, `labour` does not match `labourer`, and retrieved passages are never scanned. The list belongs to the operator and holds the terms the corpus actually gets refused for. `research.writer_thinking` and `research.reviewer_thinking` are `on` or `off` (default `on`) and turn thinking off for the research writer and reviewer; a provider ignores `temperature` while thinking is on, so these toggles exist for isolated A/B runs. Any other value fails startup with `config: invalid <key>` and the error does not include the value. The [research](/tributary/concepts/research/) page describes the states and what happens when the budget is spent.

## Debug

Research traces are always recorded. The [debug export](/tributary/reference/debug-export/) route and the **DEBUG** button in the admin modal are available to a caller holding `admin:manage`. There is no `debug.research_export` key.

## Later sections

These headings are reserved. The named task fills the heading. Do not invent keys here.

- Evaluation. Task T55.
