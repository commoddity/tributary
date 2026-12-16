---
title: Per-subject monthly cap
description: The monthly spending cap applies to each subject separately.
sidebar:
  order: 34
---

## Context

The monthly cap began as an instance-wide sum: every subject's spend and outstanding
reservations counted against one cap. With per-user API keys and admin-invited users,
one user's month could exhaust the cap for everyone else, and the suggestion pool's
utility spend counted against each user.

## Decision

The cap (`usage_settings.monthly_cap_usd`, default US$20) applies per subject per UTC
month. `ReserveUsage`, research job creation and the usage ledger sums filter on the
request's subject. One subject's spend and reservations never count against another's.
Utility work is its own `system:suggestions` subject and gets the same cap. The admin
spend read returns instance totals alongside a `subjects` breakdown, and the users
table shows each user's month-to-date spend.

## Consequences

- Two subjects each get their own monthly cap; one reaching it does not stop another.
- The atomic guard in `ReserveUsage` keeps the per-subject check and its insert in one
  statement, so concurrent requests for one subject cannot both pass a cap that admits
  one.
- The admin screen shows per-subject spend inline and no new page is added.

Intent: [F01](https://github.com/commoddity/tributary/blob/main/planning/v0-beta/intents/F01.md)
usage-cap decisions.
