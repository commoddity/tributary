---
title: Admin screen
description: How an admin invites people, sets limits, and manages instance branding.
---

An operator holding `admin:manage` opens the admin panel as a centred modal from the
blue shield on the left of the left capsule or the Settings menu; `/admin` redirects
to `/?admin=1` and opens the same modal. Any other session sees no admin trigger, and
the API answers 403 for any route under `/v1/admin/`.

The panel has a left section nav: **Users**, **Invites**, **Settings**, **Spend**, and
**Branding**. Beta feedback appears as a disabled placeholder marked available after
F10. Every section shows inline status and errors without surfacing raw server errors.

## Users

The Users section lists each person with their role, today's quick usage, effective
daily quick and research limits (with a custom marker when an override is stored),
month-to-date spend, and stored provider-key metadata (label and last four
characters). An admin can change a role, replace a user's DeepSeek API key, and save
per-user quick and research limits. A role change replaces the user's existing role
assignment; a limit saves a per-user override where zero or an empty field means the
instance default.

## Invites

An invite form takes an email, a role (`reader`, `researcher`, or `admin`), and an
optional DeepSeek API key and label. The API creates the user in the auth server and
returns a one-time password-change ticket URL; the generated password is never shown
or logged. A duplicate email is refused with 409 `user_exists`.

## Settings and Spend

Settings edits the instance defaults (`daily_quick`, `daily_research`,
`monthly_cap_usd`) and the limiter picks up changes without a restart. Spend shows
month-to-date spend, outstanding reservations, the cap, and per-subject totals for
the current UTC month.

## Branding

An admin uploads a full-width logo, an icon-only logo, a favicon and a link-preview
image (PNG, WebP, JPEG, ICO or SVG, up to 256 KiB each). SVG uploads are sanitized with namespaces preserved, and an
exported SVG that declares a non-UTF-8 charset is accepted. The set is stored in
Postgres, served publicly from `GET /v1/branding/logo?variant=full|icon` and
`GET /v1/branding/favicon`, and used on the sign-in screen, in the left capsule and in
the browser tab; clearing restores the bundled Tributary SVGs.

The same section sets the **site name**, a **description** and a **link-preview image**.
A site name replaces the product's own name in the browser tab, the page title, the
`og:` tags a link unfurler reads, and the wordmark's alt text. The preview image falls
back to the full logo, then to the bundled mark.

A **"Let search engines index this site"** checkbox controls whether the deployment asks
crawlers to stay away. It is off by default: an unindexable instance serves a refusing
`robots.txt`, a `noindex` robots meta tag, and an `X-Robots-Tag` header on every response.

See [the web app](/tributary/concepts/web-app/#site-name-and-link-previews) for how the
tags reach the served HTML.

## Management client

The backend calls the auth server's Management API, so it needs a machine-to-machine
client with these scopes on the Management API (`https://<issuer-host>/api/v2/`):

| Scope | Used for |
| --- | --- |
| `read:users`, `read:roles` | listing users and roles |
| `read:connections` | reading the configured connection's sign-up setting at startup |
| `create:users`, `update:users` | inviting a user |
| `update:users_app_metadata`, `read:users_app_metadata` | per-user limits |
| `create:user_tickets` | the invite's password-change link |

The admin routes mount only when `identity.management_client_id` and
`TRIBUTARY_IDENTITY__MANAGEMENT_CLIENT_SECRET` are both set; otherwise they are not
mounted and the rest of the service behaves as before. An auth-server outage on a
read answers 502 `identity_unavailable` without breaking chat, because the limiter
falls back to the configured limits.
