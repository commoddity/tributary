#!/usr/bin/env bash
# Apply the instance's dark branding to a zeroauthy tenant's hosted login pages.
#
#   AUTH_BASE=https://auth.example.test \
#   AUTH_CLIENT_ID=... AUTH_CLIENT_SECRET=... \
#   APP_ORIGIN=https://app.example.test SITE_NAME="The Instance's Own Name" \
#   scripts/auth-branding.sh
#
# SITE_NAME is optional and renames the tenant, which is the line the auth pages
# print above the form; without it the pages keep the name the seed gave them.
#
# The values live in docker/deploy/auth-branding.json; the wordmark, the favicon
# and the body face are the app's own public routes, so no second copy is
# uploaded. Reads before it writes, so a second run changes nothing, and it prints
# what the server holds afterwards rather than what it sent.
#
# Requires python3. A missing client id or secret exits 2 before any request.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

AUTH_BASE="${AUTH_BASE:-https://auth.example.test}"
APP_ORIGIN="${APP_ORIGIN:-https://app.example.test}"
BRANDING_FILE="${BRANDING_FILE:-docker/deploy/auth-branding.json}"
AUTH_CLIENT_ID="${AUTH_CLIENT_ID:-}"
AUTH_CLIENT_SECRET="${AUTH_CLIENT_SECRET:-}"
SITE_NAME="${SITE_NAME:-}"
DRY_RUN="${DRY_RUN:-0}"

if [[ -z "$AUTH_CLIENT_ID" || -z "$AUTH_CLIENT_SECRET" ]]; then
	echo "auth-branding: set AUTH_CLIENT_ID and AUTH_CLIENT_SECRET (an M2M client with read:branding, update:branding and create:branding)." >&2
	exit 2
fi
if [[ ! -f "$BRANDING_FILE" ]]; then
	echo "auth-branding: missing $BRANDING_FILE" >&2
	exit 2
fi
command -v python3 >/dev/null 2>&1 || {
	echo "auth-branding: python3 is required" >&2
	exit 2
}

python3 - "$AUTH_BASE" "$APP_ORIGIN" "$BRANDING_FILE" "$AUTH_CLIENT_ID" "$AUTH_CLIENT_SECRET" "$DRY_RUN" "$SITE_NAME" <<'PY'
import json
import sys
import urllib.error
import urllib.parse
import urllib.request

base, app_origin, path, client_id, client_secret, dry_run, site_name = sys.argv[1:8]
base = base.rstrip("/")
app_origin = app_origin.rstrip("/")
dry_run = dry_run == "1"

with open(path, encoding="utf-8") as fh:
    doc = json.load(fh)

ASSETS = {
    "logo_url": app_origin + "/v1/branding/logo?variant=full&tone=dark",
    "favicon_url": app_origin + "/v1/branding/favicon?tone=dark",
    "font": {"url": app_origin + "/fonts/chivo-latin-wght-normal.woff2"},
}


def call(method, route, body=None, token=None):
    data = None
    if body is not None:
        data = json.dumps(body).encode()
    req = urllib.request.Request(base + route, data=data, method=method)
    if data is not None:
        req.add_header("content-type", "application/json")
    if token:
        req.add_header("authorization", "Bearer " + token)
    try:
        with urllib.request.urlopen(req, timeout=20) as res:
            raw = res.read()
            return res.status, (json.loads(raw) if raw else None)
    except urllib.error.HTTPError as err:
        raw = err.read()
        try:
            payload = json.loads(raw)
        except ValueError:
            payload = raw.decode("utf-8", "replace")
        return err.code, payload


def fail(step, status, payload):
    print(f"auth-branding: {step} failed with {status}: {payload}", file=sys.stderr)
    sys.exit(1)


form = urllib.parse.urlencode(
    {
        "grant_type": "client_credentials",
        "client_id": client_id,
        "client_secret": client_secret,
        "audience": base + "/api/v2/",
        "scope": "read:branding update:branding create:branding",
    }
).encode()
req = urllib.request.Request(base + "/oauth/token", data=form, method="POST")
req.add_header("content-type", "application/x-www-form-urlencoded")
try:
    with urllib.request.urlopen(req, timeout=20) as res:
        token = json.loads(res.read())["access_token"]
except urllib.error.HTTPError as err:
    print(f"auth-branding: the token request failed with {err.code}: {err.read().decode('utf-8', 'replace')}", file=sys.stderr)
    sys.exit(1)

desired_branding = dict(doc.get("branding", {}))
desired_branding.update(ASSETS)

# The favicon URL carries the branding's own version. Without it the URL is the
# same before and after a rebrand, so a browser that already cached the previous
# mark keeps painting it on the hosted pages.
status, meta = call("GET", "/v1/branding/meta")
if status == 200 and isinstance(meta, dict) and meta.get("favicon_version"):
    desired_branding["favicon_url"] = ASSETS["favicon_url"] + "&v=" + str(meta["favicon_version"])

status, current = call("GET", "/api/v2/branding", token=token)
if status != 200:
    fail("reading the branding", status, current)
print("auth-branding: current branding " + json.dumps(current, sort_keys=True))


def settled(want, have):
    for key, value in want.items():
        if isinstance(value, dict):
            if not isinstance(have.get(key), dict) or not settled(value, have[key]):
                return False
        elif have.get(key) != value:
            return False
    return True


if settled(desired_branding, current or {}):
    print("auth-branding: branding already matches; nothing to write")
else:
    if dry_run:
        print("auth-branding: would PATCH /api/v2/branding " + json.dumps(desired_branding, sort_keys=True))
    else:
        status, payload = call("PATCH", "/api/v2/branding", desired_branding, token=token)
        if status not in (200, 201):
            fail("writing the branding", status, payload)
        print("auth-branding: branding written")

if site_name.strip():
    status, current_settings = call("GET", "/api/v2/tenants/settings", token=token)
    if status == 200 and current_settings.get("friendly_name") == site_name.strip():
        print("auth-branding: the tenant name already matches; nothing to write")
    elif dry_run:
        print("auth-branding: would rename the tenant to " + site_name.strip())
    else:
        status, payload = call("PATCH", "/api/v2/tenants/settings", {"friendly_name": site_name.strip()}, token=token)
        if status != 200:
            fail("renaming the tenant", status, payload)
        print("auth-branding: tenant renamed to " + site_name.strip())

desired_theme = dict(doc.get("theme", {}))
widget = dict(desired_theme.get("widget") or {})
widget["logo_url"] = ASSETS["logo_url"]
desired_theme["widget"] = widget
status, current_theme = call("GET", "/api/v2/branding/themes/default", token=token)
if status not in (200, 404):
    fail("reading the default theme", status, current_theme)
if status == 200 and current_theme:
    theme_id = current_theme.get("themeId", "")
    if settled(desired_theme, current_theme):
        print("auth-branding: the theme already matches; nothing to write")
    elif dry_run:
        print(f"auth-branding: would PATCH /api/v2/branding/themes/{theme_id}")
    else:
        status, payload = call("PATCH", f"/api/v2/branding/themes/{theme_id}", desired_theme, token=token)
        if status != 200:
            fail("updating the theme", status, payload)
        print(f"auth-branding: theme {theme_id} updated")
else:
    if dry_run:
        print("auth-branding: would POST /api/v2/branding/themes")
    else:
        status, payload = call("POST", "/api/v2/branding/themes", desired_theme, token=token)
        if status != 200:
            fail("creating the theme", status, payload)
        print("auth-branding: theme " + str((payload or {}).get("themeId", "")) + " created and activated")

for prompt, languages in (doc.get("custom_text") or {}).items():
    for language, screens in languages.items():
        route = f"/api/v2/prompts/{prompt}/custom-text/{language}"
        status, current_text = call("GET", route, token=token)
        if status != 200:
            fail("reading the custom text for " + prompt, status, current_text)
        merged = json.loads(json.dumps(current_text or {}))
        for screen, keys in screens.items():
            merged.setdefault(screen, {}).update(keys)
        if merged == (current_text or {}):
            print(f"auth-branding: {prompt}/{language} text already matches; nothing to write")
            continue
        if dry_run:
            print(f"auth-branding: would PUT {route}")
            continue
        status, payload = call("PUT", route, merged, token=token)
        if status != 200:
            fail("writing the custom text for " + prompt, status, payload)
        print(f"auth-branding: {prompt}/{language} text written")

status, final = call("GET", "/api/v2/branding", token=token)
if status != 200:
    fail("reading the branding back", status, final)
missing = [key for key in desired_branding if not settled({key: desired_branding[key]}, final or {})]
if missing and not dry_run:
    print("auth-branding: the server does not hold " + ", ".join(missing), file=sys.stderr)
    sys.exit(1)
print("auth-branding: the server holds the branding: " + json.dumps(final, sort_keys=True))

status, final_theme = call("GET", "/api/v2/branding/themes/default", token=token)
if status != 200:
    if dry_run:
        print("auth-branding: would read the default theme back")
    else:
        fail("reading the default theme back", status, final_theme)
else:
    absent = [key for key in desired_theme if not settled({key: desired_theme[key]}, final_theme or {})]
    if absent and not dry_run:
        print(
            "auth-branding: the active theme does not hold " + ", ".join(absent) +
            "; the login pages will fall back to the built-in light widget",
            file=sys.stderr,
        )
        sys.exit(1)
    print("auth-branding: the active theme holds every value")
PY
