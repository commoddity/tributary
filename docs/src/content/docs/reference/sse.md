---
title: Server-sent events
description: The event streams for chat and research.
---

A clarification streams from `POST /v1/research/{id}/clarify` as [server-sent events](https://html.spec.whatwg.org/multipage/server-sent-events.html). The answer is written into the thread of the job whose report it clarifies.

## Request

Send JSON with a required `question`. Send a valid access token with `research:run` in the usual `Authorization: Bearer` header. A job that is not the caller's, or holds no report, answers 404. A request refused by a daily limit or the monthly cap before the stream opens gets HTTP 429 `limit_reached` instead; see [Usage and limits](/tributary/reference/configuration/#usage-and-limits).

## Response headers

The handler sets `Content-Type: text/event-stream`, `Cache-Control: no-cache`, and `Connection: keep-alive`.

## Events

Each event uses the form `event: <name>` followed by `data: <json>` and a blank line.

| Event | Purpose | JSON fields |
| --- | --- | --- |
| `meta` | Stream identity | `conversation_id`, `message_id` |
| `status` | Engine phase | `phase`: `searching` or `writing` |
| `token` | Answer text delta | `text` |
| `citation` | Verified citation | `n`, `chunk_id`, `document_id`, `title`, `kind`, `source`, `source_name`, `source_url`, `authors`, `summary`, `published_at`, `date_precision`, `quote`, `locator`, `deep_link`, `source_link`, `reproduced_work`, `reproduced_authors`, `claim` |
| `warning` | Non-fatal issue | `message` (for example `provider_fallback`) |
| `error` | Stream failure | `code`, `message`, and `resets_at` when `code` is `limit_reached` |
| `done` | Success end | `usage`, `model`, `provider` |

Citation `quote` values on the wire follow the [display policy](/tributary/reference/configuration/); full quotes are stored in the database.

## Research progress

`GET /v1/research/{id}/events` streams progress for one research job. It requires an access token with `research:run`, and another caller gets 404.

The first event is `status` with the job's current state. Later `progress` events report a finished sub-question (`sub_question`, `kept`, `dropped`) or a written report (`sections`). A `warning` closes a stream that outlived its 30-minute bound, and a finished job ends with `done`.

A `status` event for a job that stopped carries `error_message`, the reason as a sentence a reader can act on, and `error`, the same cause with credentials redacted for whoever is diagnosing. Show the sentence; the detail belongs behind a disclosure. `GET /v1/research/{id}` returns the same pair.

The stream carries only what happens while it is open. A client that reconnects reads `GET /v1/research/{id}` for the state it missed.

## Heartbeat

The server emits an SSE comment line `: heartbeat` every 15 seconds on long streams. There is no resume; open a new request after a disconnect.

## Read endpoints

`GET /v1/conversations` lists recent conversations. Each title is that thread's first question. `GET /v1/conversations/{id}` returns messages and stored citations for one conversation.