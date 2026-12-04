---
title: Server-sent events
description: The event streams for chat and research.
---

Quick chat answers stream from `POST /v1/chat` as [server-sent events](https://html.spec.whatwg.org/multipage/server-sent-events.html).

## Request

Send JSON with a required `message` and an optional `conversation_id` (UUID) and search `filters` (same fields as `POST /v1/search` except `q`). Send a valid access token with `chat:use` in the usual `Authorization: Bearer` header. A request refused by a daily limit or the monthly cap before the stream opens gets HTTP 429 `limit_reached` instead; see [Usage and limits](/tributary/reference/configuration/#usage-and-limits).

## Response headers

The handler sets `Content-Type: text/event-stream`, `Cache-Control: no-cache`, and `Connection: keep-alive`.

## Events

Each event uses the form `event: <name>` followed by `data: <json>` and a blank line.

| Event | Purpose | JSON fields |
| --- | --- | --- |
| `meta` | Stream identity | `conversation_id`, `message_id` |
| `status` | Engine phase | `phase`: `searching`, `reading`, or `writing` |
| `token` | Answer text delta | `text` |
| `citation` | Verified citation | `n`, `chunk_id`, `document_id`, `title`, `kind`, `source`, `source_name`, `source_url`, `authors`, `summary`, `published_at`, `quote`, `locator`, `deep_link`, `source_link` |
| `warning` | Non-fatal issue | `message` (for example `provider_fallback`) |
| `error` | Stream failure | `code`, `message`, and `resets_at` when `code` is `limit_reached` |
| `done` | Success end | `usage`, `model`, `provider` |

Citation `quote` values on the wire follow the [display policy](/tributary/reference/configuration/); full quotes are stored in the database.

## Heartbeat

The server emits an SSE comment line `: heartbeat` every 15 seconds on long streams. There is no resume; open a new request after a disconnect.

## Read endpoints

`GET /v1/conversations` lists recent conversations. `GET /v1/conversations/{id}` returns messages and stored citations for one conversation.