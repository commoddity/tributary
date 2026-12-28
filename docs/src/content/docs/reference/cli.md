---
title: Command line
description: The tributary commands and which of them run today.
---

Two binaries share one module. **`tributary`** starts the HTTP API (`serve` and `version`). **`tributary-cli`** runs everything else: import, eval, migrate, push, embedding checks, and schema diagram generation. Each prints help on no arguments, `help`, `-h`, or `--help` (exit 0). Errors from the CLI are one `tributary-cli:` line; errors from the server are `tributary:`.

## serve

`tributary serve` starts the HTTP process. `--config` sets the YAML path, as on the [configuration](/tributary/reference/configuration/) page. `--pprof` enables an opt-in loopback profiling listener (`--pprof-addr`, default `127.0.0.1:6060`); it is off by default, has no environment override, and refuses any non-loopback address.

```yaml
identity:
  issuer: https://auth.example.test/
  audience: https://api.example.test
```

```bash
go -C backend run ./cmd/tributary serve --config tributary.yaml
```

## migrate

`tributary-cli migrate` applies the database migrations embedded in the binary to the database at `TRIBUTARY_DB__URL`. Rerunning it when nothing is pending changes nothing and exits 0. `--config` sets the YAML path, as for `serve`. `serve` never applies migrations.

```bash
TRIBUTARY_DB__URL='postgres://tributary:tributary@127.0.0.1:5432/development?sslmode=disable' \
  go -C backend run ./cmd/tributary-cli migrate --config tributary.yaml
```

| Exit | Meaning |
| --- | --- |
| 0 | Migrations applied, or already applied. One JSON log line with `outcome` `applied` and the schema `version`. |
| 1 | The config failed to load, `TRIBUTARY_DB__URL` is empty (`tributary-cli: database url is not configured`), the database is unreachable (`tributary-cli: migrate: database unavailable`), or a migration failed (`tributary-cli: migrate: migrations failed`). Output never includes the database URL. |
| 2 | An unknown flag or an extra argument. |

## embed check

`tributary-cli embed check` compares embeddings from a local base URL and a bulk base URL on fixed sample texts. It does not open the database. Logs go to stderr. Standard output is one JSON object.

```bash
TRIBUTARY_EMBED__BULK_API_KEY="$TRIBUTARY_EMBED__BULK_API_KEY" \
  go -C backend run ./cmd/tributary-cli embed check --config tributary.yaml \
  --local-base-url 'http://127.0.0.1:11434/v1' \
  --local-model 'qwen3-embedding:0.6b-fp16' \
  --bulk-base-url 'https://api.deepinfra.com/v1/openai' \
  --bulk-model 'Qwen/Qwen3-Embedding-0.6B'
```

| Flag | Meaning |
| --- | --- |
| `--config` | YAML path, same as `serve`. |
| `--local-base-url` | Local embedding base URL (version prefix only; required). |
| `--local-model` | Model id on the local host (required). |
| `--bulk-base-url` | Bulk embedding base URL (required). |
| `--bulk-model` | Model id on the bulk host (required). |

Batch size, concurrency, timeouts, retries, max input tokens, and query instruction come from the `embed` section of the config file. `TRIBUTARY_EMBED__LOCAL_API_KEY` is sent only to the local server. `TRIBUTARY_EMBED__BULK_API_KEY` is sent only to the bulk server. `TRIBUTARY_EMBED__API_KEY` is not used by this command.

| Exit | Meaning |
| --- | --- |
| 0 | Every sample pair has cosine ≥ 0.99. Stdout is one JSON object with `outcome` `pass`, `min_cosine`, `pairs`, and `threshold` `0.99`. |
| 1 | Config or sample error, embedding failure, or cosine below 0.99 (`outcome` `refused` or `error` in the JSON when the check ran). |
| 2 | Unknown flag, missing required flag, invalid bulk base URL, or extra argument. |

`embed` with no subcommand, or an unknown subcommand, exits 2. `embed --help` and `embed check --help` print the flag list and exit 0.

## push

`tributary-cli push` reads contract JSON from a directory of `*.json` files (lexical path order, skipping dot-directories), a single `.json` file, or a `.jsonl` file (one document per non-empty line). It PUTs batches to `/v1/documents` using `ingest.max_documents` and `ingest.max_request_bytes`, preserving order.

| Flag | Meaning |
| --- | --- |
| `--config` | YAML path, same as `serve`. |
| `--url` | Ingest API base URL (default `http://127.0.0.1:8080`). |

The ingest token is `TRIBUTARY_AUTH__PUSH_TOKEN` from the environment, or minted with its own refresh cycle from `identity.ingest_client_id` and `TRIBUTARY_AUTH__CLIENT_SECRET` when that variable is unset; it must carry `ingest:write`. Stdout is one JSON object per input document, including `provider`, `external_id`, `status`, `counts` (`sections`, `segments`, `chunks`, `embedded`), and `embedding_state` when the server returns them. Exit 0 when every HTTP response is 200 and every status is `created`, `updated`, or `unchanged` with no `embed_failed`. Exit 1 on config, auth, transport, HTTP error, rejection, or embed failure. Exit 2 on usage.

## tributary-cli import

`tributary-cli import` is a separate binary. It fetches sources, extracts text, and
PUTs contract documents to a running instance — the server itself never fetches.

Import is `tributary-cli import` with subcommands `manifest`, `export`, and `sync`. See [Decision 0032](/tributary/decisions/0032-operator-cli/).

### Text only, for now

One run imports **one kind**, and only text-shaped kinds are implemented:
`article`, `book`, `report` and `other`. `podcast_episode`, `video` and
`documentary` are recognised but refused, because their body is spoken and
transcription is not implemented yet (see `planning/FUTURE.md`).

`--kind` is required. Every item in the input must match it. A single mismatch
rejects the whole batch before anything is fetched or sent, and the error names
the offending item by position and `external_id`:

```
tributary-cli import: item at position 2 (external_id e) is "podcast_episode" but this
run imports "article" only; the whole batch was rejected and nothing was imported.
Split the input by kind, or run again with --kind podcast_episode
```

Asking for a kind that needs transcription fails immediately, without a fetch:

```
tributary-cli import: kind "podcast_episode" cannot be imported yet: its body is
spoken, and transcription is a future task (see planning/FUTURE.md). Import article, book,
report, other for now
```

The batch rule exists so a mixed input cannot leave you unable to tell which
items landed. Validating first also means a rejected batch costs no network
calls.

### English only

The corpus stores English text, and the index stems English only. The `language`
an export declares is a claim by the source, so the importer checks the extracted
body instead, and refuses an item whose body is confidently another language:

```
tributary-cli import: item 61 (12742) at language: body is ar, not English
(confidence 0.80 over 1899 runes); this corpus stores English only
```

The check is one-sided: a body too short to judge, or one the detector cannot
separate from English, is imported. Refusing a real article is the worse error
and the importer has no way to put it back.

Three subcommands share one loader, cache, and state.

| Mode | Invocation | What it does |
| --- | --- | --- |
| Manifest | `import manifest corpus.jsonl` | Reads a hand-written JSONL manifest once and imports it. |
| Bulk export | `import export https://host/export/items` | Walks a paginated export once, following `next_cursor` to exhaustion. |
| Sync | `import sync https://host/export/items --cron "0 3 * * *"` or `--every 24h` | Repeats the export walk on a schedule. |
| Full sweep | `import export … --full`, or `import sync … --full-every 168h` | Ignores the watermark and walks the whole export. |
| Window | `import export … --since T1 --until T2` | Imports only items changed inside a bounded window. |
| One item | `import export … --external-id 48213` | Imports exactly one item and stops. An item already imported reports `unchanged`, not an error. |

Every mode shares one loader, one cache and one resume state, so a sync run is a
bulk run with a watermark.

### Manifest format

JSONL, one JSON object per line. Blank lines and lines starting with `#` are
ignored. `kind`, `title`, `external_id` and `source.name` are **required** on
every line, and exactly one of `url` or `file` must be present. Unknown fields
are rejected by name rather than ignored, so a misspelled override is reported
instead of silently dropped. A `file` locator resolves against the manifest's own
directory and may not escape it.

```jsonl
{"url":"https://example.org/articles/river-systems","kind":"article","title":"River Systems","external_id":"river-systems","source":{"name":"Example Gazette"}}
{"file":"books/example.epub","kind":"book","title":"Example","external_id":"example","source":{"name":"Example Press"},"canonical_url":"https://example.org/example.epub","translator":"C. Translator"}
```

`external_id` is the **idempotency key**. It identifies the document for an
update, a skip and a delete, so a re-run updates the same document instead of
creating a second one. It is never inferred from the URL, because a source that
moves an item would then look like a new document. An integer identifier from an
upstream system is fine; render it as a decimal string.

`source.name` is the publisher: the site or institute for an article, the press
for a book, the show for a podcast episode, the channel for a video. It is one
field for all four, and it is never invented. `source.id` and `source.url` are
optional. When `source.id` is omitted it defaults to the provider, and when
`source.url` is omitted it defaults to the locator's origin. A `file` item has no
origin, so it falls back to a placeholder URL.

`is_journalism` is optional and defaults to false. It is the provider's mark that
the publication reports events, and it is the field a search's `exclude_news`
filter drops. It describes the publication, not the text, so it does not separate
a paper from an opinion piece. It is part of the extraction fingerprint: adding it
to an item invalidates that item's stored extraction, so the next run re-extracts
it rather than reporting `unchanged`.

`kind` is one of `article`, `book`, `podcast_episode`, `video`, `documentary`,
`report`, `other`. `translator` and `edition` are accepted on books only. An
empty string is treated as absent everywhere, so `"translator": ""` and leaving
it out mean the same thing. The full field table is in the
[document contract](/tributary/reference/document-contract/).

### Flags

Persistent flags on `import` (all subcommands):

| Flag | Meaning |
| --- | --- |
| `--config` | YAML path, same as `serve`. |
| `--url` | Ingest API base URL (default `http://127.0.0.1:8080`). |
| `--kind` | **Required.** The one kind this run imports: `article`, `book`, `report`, `other`. Every item must match. |
| `--cache` | Intermediate cache directory (default: the user cache directory). |
| `--state` | Resume state file (default: beside the cache). |
| `--max-items` | Import at most this many items, then stop (0 = no limit). |
| `--concurrency` | How many extracted batches may be sent to the ingest server at once (default 1, max 8). Results and state stay ordered. |

`import export` and `import sync` accept `--since`, `--until`, `--external-id`, `--full`, and `--full-every` as documented in the mode table. `import sync` also accepts `--cron`, `--every`, `--tz`, and `--once` (default `true`). Window and single-item flags apply only to export walks, not to `import manifest`. `--external-id` cannot be combined with a schedule, a window, `--full`, or `--full-every`.

The ingest token is `TRIBUTARY_AUTH__PUSH_TOKEN`, or auto-minted from `identity.ingest_client_id` and `TRIBUTARY_AUTH__CLIENT_SECRET`, and must carry `ingest:write`. Export walks also send `TRIBUTARY_AUTH__EXPORT_TOKEN` to the export feed. Exit 0
when every item landed, 1 when any item failed, 2 on usage or configuration.

### Stderr during import

While a run is in progress, stderr is one JSON object per line from `slog`, at
the `log.level` in the config file, with component `corpus-import`. Item
failures are error lines with position, `external_id`, stage, and outcome
`failed`. Each acknowledged batch is an info line with counts. An unchanged
fingerprint is a debug line only, so a quiet re-run at the default info level
does not flood stderr. Stdout stays the human summary above; there is no
plain-text failure dump at the end.

### The state directory, and why the import is safe to repeat

The state directory is where the importer's idempotency lives. It holds three
files, each with one job:

| File | Purpose |
| --- | --- |
| `state.json` | Maps `provider`+`external_id` to an extraction fingerprint: the locator, the extractor name **and version**, the kind, the item's own version (`revision`, else `updated_at`), the source name, and whether the item is marked as journalism. |
| `state.lock` | An OS lock (`flock`) held for the whole run. |
| `watermark.json` | When the last clean run started, used as `since` by the next sync run. |

Because the fingerprint is what decides whether work happens, re-running an
unchanged corpus performs **no extraction, no chunking and no embedding**, and
sends nothing. That is the property that makes a failed import cheap to retry:
you run the same command again and only the missing work is redone.

The fingerprint includes the extractor version deliberately. A parser upgrade
changes output, so it must invalidate the fingerprint; otherwise a re-run would
quietly keep serving the old extraction.

Two runs cannot overlap. The lock is taken **before** `state.json` is read, so two
processes cannot both load a stale state and both decide to redo the corpus. The
lock is an OS lock on an open descriptor, not a marker file, so the kernel
releases it if the process dies — a crash cannot wedge the importer. A second
process refuses to start and the error names the lock path and the holding pid.

The directory defaults to the user cache directory and is refused if it resolves
inside the repository, because everything in it is derived from the corpus. No
`.gitignore` entry is needed, which is the point: a rule someone can forget is not
a guarantee.

### How long an import takes

Throughput is dominated by embedding, not by fetching or extraction. Embedding
round-trips are what the wall clock measures, so the useful number is chunks per
second, and it barely moves between short and long items.

Measured with a hosted 1024-dimension embedder (DeepInfra `Qwen/Qwen3-Embedding-8B`,
`batch_size: 32`, `concurrency: 4`) against a real corpus:

| Workload | Result |
| --- | --- |
| 780 articles, 3,177 new chunks | 15m28s — **~4.2 chunks/s**, 0.29 s per chunk |
| 5 books, 2,292 chunks | 1m0s — **~38 s per 1,000 chunks** |
| A single short article (5–15 chunks) | 2–3 s |

Two things follow from that. A corpus is sized in chunks, not in items, so
estimate from your average chunk count and not from your average article. And a
run is cheap to interrupt: the batch size bounds what a crash can cost, so
stopping a long import costs at most the batch in flight.

Articles and books differ by two orders of magnitude in chunks per item, so a
mixed corpus is much slower than an article-only one of the same item count. A
book averages several hundred chunks against roughly five for an article.

The `per_item` figure in the summary divides elapsed time by items attempted. It
is useful for sizing a batch when your items are similar, and misleading when
they are not — for a mixed corpus, read the chunk counts instead.

### Sync mode and restarts

`--cron` is evaluated against **wall-clock time**, not against when the process
started. A `0 3 * * *` job fires at 03:00 local every day; restarting the process
at 02:59 means it fires a minute later, not 24 hours later.

A missed fire is not replayed. If the process is down at 03:00 and starts at
09:00, the next scheduled run is 03:00 the following day. `--once` covers the gap:
each start runs immediately, sending the previous watermark as `since`, so
whatever changed while the process was down is imported straight away.

The watermark advances only after a run with no failed items, so a failed run
retries the same window rather than skipping it.

### Retries, and why a blip does not cost a window

A transient failure is retried inside the run: `429` honours `Retry-After`, and
`5xx` backs off exponentially (capped at 30 seconds, five attempts, then the run
reports the failure and leaves the watermark alone). Retrying is safe because
every write is an idempotent upsert keyed by `(provider, external_id)`, so a
repeated batch cannot duplicate a document.

`401`, `403`, `400` and other client errors are never retried. A rejected
document is a data problem, so it is reported per item and the rest of the run
continues.

State is checkpointed after every acknowledged batch, not only at the end, so a
crash loses at most the batch in flight. The watermark still moves only after a
clean run.

### Why the full sweep exists

`since` is an optimisation, not the guarantee. A periodic `--full-every 168h`
re-reads everything and is the safety net for the two cases a watermark cannot
catch: an item whose `updated_at` never moved, and an item missed inside a window
because the two systems' clocks disagree.

## Later commands

`tributary-cli eval run` scores a question set two ways: retrieval, with `--retrieval-only` (recall, nDCG and MRR, no model call), and answers plus judgments with the judge rubric. Baselines (`--baselines`) and model sweeps (`--models`, `--rerankers`) are built; a `mode: research` question in the set may carry `method:` (`literature-review`, `compare-sources`, `build-a-timeline`, `simple-retrieval`; default `literature-review`) for the research arm. `--only ID` runs a single question, and `--api-url` (default `http.listen`) with `--api-client-id` (default `identity.eval_client_id`) and `--api-client-secret` (default `TRIBUTARY_IDENTITY__EVAL_CLIENT_SECRET`) drives research jobs through a live API server for profiling. See [Evaluation](/tributary/evaluation/).

`tributary-cli eval regression --set PATH --max-cost USD [--baselines LIST]` runs an operator-started regression pass under an explicit positive cap and reports the billed cost and completion (`complete`, `partial`, `capped`); `make eval-regression MAX_COST=2.00` wraps it, reading the database from the gitignored `.env.evals` at the repository root and refusing a database that holds no documents. It never runs in tests, lint or CI, and the `workflow_dispatch`-only workflow needs a self-hosted runner. See [Scheduling a regression pass](/tributary/evaluation/#scheduling-a-regression-pass).

`tributary-cli eval ingest --manifest PATH` walks a JSONL manifest of local files through the real extractor, scores each work's shape and diffs it against the previous scorecard; `--stored` proves a changed fingerprint rewrites stored rows against a throwaway database (`make eval-ingest`, `make eval-ingest-stored`). See [Evaluation](/tributary/evaluation/#the-ingest-eval).
