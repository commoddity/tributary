---
title: Process configuration and logging
description: YAML plus environment overrides, and JSON logs.
sidebar:
  order: 2
---

## Context

Operators need one documented configuration file, and secrets must not land in that file or in logs.

## Decision

Configuration is `tributary.yaml`, selected with `--config` or `TRIBUTARY_CONFIG`. Environment overrides use the `TRIBUTARY_` prefix and `__` between nesting levels. Secrets, including the database URL and tokens, come from the environment only and are never logged. Unknown keys fail startup. A template `tributary.template.yaml` is committed. Logs use `log/slog` JSON. Every line has `component`, request logs carry a request id, and the level comes from configuration. Document text, tokens, and keys are not logged.

## Consequences

The [configuration](/tributary/reference/configuration/) page lists the keys that exist today. A new secret is a new environment variable, not a YAML field. A new non-secret key extends the allow-list and this page.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F01.md) decisions 3 and 4.
