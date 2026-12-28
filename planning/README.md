# Planning

Single map for the planning tree. The active stage is named in [`ACTIVE`](ACTIVE) (`v0-beta`).

## What is done

The MVP sequence (F01–F18, tasks T01–T110) is archived and frozen under [`completed/mvp/`](completed/mvp/README.md). It holds the MVP intents (including `absorbed/`), the task index and stubs, and all study notes (`learnings/`). T110 is archived complete with the unrecorded three live runs recorded as an open caveat.

## What is next

The active stage is `v0-beta`, in [`v0-beta/`](v0-beta/):

| Feature | Name | Intent | Tasks |
| ------- | ---- | ------ | ----- |
| F01 | Auth: admin-created users | [`v0-beta/intents/F01.md`](v0-beta/intents/F01.md) | T01–T07 |
| F02 | Release pipeline and published container images | [`v0-beta/intents/F02.md`](v0-beta/intents/F02.md) | T08–T10 |
| F03 | Home-server corpus database and local Compose stack | [`v0-beta/intents/F03.md`](v0-beta/intents/F03.md) | T11–T13 |
| F04 | Simple Retrieval method | [`v0-beta/intents/F04.md`](v0-beta/intents/F04.md) | T14–T19 |
| F05 | North Star research quality | [`v0-beta/intents/F05.md`](v0-beta/intents/F05.md) | T20–T30, T64 |
| F06 | Beta UI polish and instance branding | [`v0-beta/intents/F06.md`](v0-beta/intents/F06.md) | T69–T74 |
| F07 | Final Pre Public VPS Deployment Features | [`v0-beta/intents/F07.md`](v0-beta/intents/F07.md) | T79–T81, T83–T89 |
| F08 | Public deployment | [`v0-beta/intents/F08.md`](v0-beta/intents/F08.md) | T50–T55, T63, T113–T115, T116–T120 |
| F09 | Docs site | [`v0-beta/intents/F09.md`](v0-beta/intents/F09.md) | T31–T44 |
| F10 | Research quality judged by people who asked the questions | [`v0-beta/intents/F10.md`](v0-beta/intents/F10.md) | T45–T62, T65–T67 |
| F11 | Deferred reader and report workspace ideas | [`v0-beta/intents/F11.md`](v0-beta/intents/F11.md) | T75–T78 |
| F12 | Dialectical research pipeline enhancements | [`v0-beta/intents/F12.md`](v0-beta/intents/F12.md) | T90–T98 |
| F13 | Book Study research method | [`v0-beta/intents/F13.md`](v0-beta/intents/F13.md) | awaiting `/setup-tasks` (T99–T104 reserved) |
| F14 | Pricing instrument, uncensored fallback, and per-user cost view | [`v0-beta/intents/F14.md`](v0-beta/intents/F14.md) | T105–T112 |

The sequence of record is [`v0-beta/phases/INDEX.md`](v0-beta/phases/INDEX.md). Each feature runs `/grill-me` (confirms the intent) → `/setup-tasks` (assigns the next T numbers in feature order) → `/build-entire-feature`.

## What is planned but out of scope for v0-beta

`v1` is the next stage after v0-beta, in [`v1/`](v1/). Its intents are proposed, not active:

| Feature | Name | Intent |
| ------- | ---- | ------ |
| F01 | Research can reach the web | [`v1/intents/F01.md`](v1/intents/F01.md) |
| F02 | Ingest your own sources from the UI | [`v1/intents/F02.md`](v1/intents/F02.md) |
| F03 | Auth: self-service sign-up | [`v1/intents/F03.md`](v1/intents/F03.md) |

Its task sequence is [`v1/phases/INDEX.md`](v1/phases/INDEX.md). v1 opens when `planning/ACTIVE` changes to `v1`.

## What is noted as future work but not yet planned

[`FUTURE.md`](FUTURE.md) holds only unscheduled deferred items. Items absorbed into v0-beta or moved to v1 are no longer there; they live in the stage intents above.

## Shared planning files

- [`checklists/`](checklists/) — definition of done, security and observability checks apply to every stage.
- [`spoke-seeds/`](spoke-seeds/) — templates for new rules spokes.
