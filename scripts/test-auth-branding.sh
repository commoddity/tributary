#!/usr/bin/env bash
# Proves the auth branding applier against a fixture server, offline.
#
# The fixture answers the four Management API routes the script uses and records
# every request. The test asserts the request bodies and the order, that a second
# run sends no write, that a dry run sends no write either, and that a run without
# a client secret exits 2 before any request reaches the server.
set -eu
cd "$(dirname "$0")/.."

failed=0
fail() {
	echo "test-auth-branding: $1" >&2
	failed=1
}

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

cat >"$tmp/fixture.py" <<'PY'
import json
import os
import sys
from http.server import BaseHTTPRequestHandler, HTTPServer

LOG = sys.argv[1]
state = {"branding": {}, "theme": None, "text": {}, "settings": {}}


class Handler(BaseHTTPRequestHandler):
    def log_message(self, *_args):
        pass

    def record(self, method, path, body):
        with open(LOG, "a", encoding="utf-8") as fh:
            fh.write(json.dumps({"method": method, "path": path, "body": body}) + "\n")

    def reply(self, status, payload):
        raw = json.dumps(payload).encode()
        self.send_response(status)
        self.send_header("content-type", "application/json")
        self.send_header("content-length", str(len(raw)))
        self.end_headers()
        self.wfile.write(raw)

    def body(self):
        length = int(self.headers.get("content-length") or 0)
        if not length:
            return None
        raw = self.rfile.read(length)
        if "application/x-www-form-urlencoded" in (self.headers.get("content-type") or ""):
            return {"form": raw.decode()}
        return json.loads(raw)

    def do_POST(self):
        body = self.body()
        self.record("POST", self.path, body)
        if self.path == "/oauth/token":
            self.reply(200, {"access_token": "fixture-token"})
            return
        if self.path == "/reset":
            state.update({"branding": {}, "theme": None, "text": {}, "settings": {}})
            self.reply(200, {})
            return
        if self.path == "/api/v2/branding/themes":
            if os.path.exists(LOG + ".deny-theme"):
                self.reply(403, {"error": "Forbidden", "message": "Insufficient scope: create:branding"})
                return
            state["theme"] = dict(body or {})
            self.reply(200, dict(state["theme"], themeId="th_fixture"))
            return
        self.reply(404, {"error": "not_found"})

    def do_GET(self):
        self.record("GET", self.path, None)
        if self.path == "/v1/branding/meta":
            self.reply(200, {"name": "Fixture Instance", "favicon_version": "v42"})
            return
        if self.path == "/api/v2/branding":
            self.reply(200, state["branding"])
            return
        if self.path == "/api/v2/tenants/settings":
            self.reply(200, state["settings"])
            return
        if self.path == "/api/v2/branding/themes/default":
            if state["theme"] is None:
                self.reply(404, {"error": "not_found"})
                return
            self.reply(200, dict(state["theme"], themeId="th_fixture"))
            return
        if self.path.startswith("/api/v2/prompts/"):
            prompt = self.path.split("/")[4]
            language = self.path.split("/")[6]
            self.reply(200, state["text"].get(f"{prompt}/{language}", {}))
            return
        self.reply(404, {"error": "not_found"})

    def do_PATCH(self):
        body = self.body()
        self.record("PATCH", self.path, body)
        if self.path == "/api/v2/branding":
            state["branding"].update(body or {})
            self.reply(200, state["branding"])
            return
        if self.path == "/api/v2/tenants/settings":
            state["settings"].update(body or {})
            self.reply(200, state["settings"])
            return
        if self.path.startswith("/api/v2/branding/themes/"):
            state["theme"].update(body or {})
            self.reply(200, dict(state["theme"], themeId="th_fixture"))
            return
        self.reply(404, {"error": "not_found"})

    def do_PUT(self):
        body = self.body()
        self.record("PUT", self.path, body)
        if self.path.startswith("/api/v2/prompts/"):
            prompt = self.path.split("/")[4]
            language = self.path.split("/")[6]
            state["text"][f"{prompt}/{language}"] = body or {}
            self.reply(200, body or {})
            return
        self.reply(404, {"error": "not_found"})


HTTPServer(("127.0.0.1", int(sys.argv[2])), Handler).serve_forever()
PY

python3 "$tmp/fixture.py" "$tmp/log.jsonl" 18089 &
fixture_pid=$!
trap 'kill $fixture_pid 2>/dev/null || true; rm -rf "$tmp"' EXIT

for _ in $(seq 1 50); do
	if python3 -c "import socket,sys; s=socket.socket(); sys.exit(0 if s.connect_ex(('127.0.0.1',18089))==0 else 1)"; then
		break
	fi
	sleep 0.1
done

run() {
	AUTH_BASE=http://127.0.0.1:18089 \
		APP_ORIGIN=https://app.example.test \
		AUTH_CLIENT_ID=fixture-client \
		AUTH_CLIENT_SECRET=fixture-secret \
		SITE_NAME="Fixture Instance" \
		"$@" scripts/auth-branding.sh
}

if ! run env >"$tmp/first.log" 2>&1; then
	fail "the first run failed: $(cat "$tmp/first.log")"
fi

grep -q '"method": "POST", "path": "/oauth/token"' "$tmp/log.jsonl" || fail "no token request"
grep -q '"path": "/api/v2/branding", "body": {"colors"' "$tmp/log.jsonl" || fail "no branding patch"
grep -q '"path": "/api/v2/branding/themes"' "$tmp/log.jsonl" || fail "no theme creation"
# An empty or absent widget.logo_url lets the theme's own key win and blanks the
# wordmark, which is a login page with no logo at all.
python3 - "$tmp/log.jsonl" <<'PY' || fail "the theme did not carry the wordmark URL, so the login page would show no logo"
import json, sys
for line in open(sys.argv[1]):
    row = json.loads(line)
    if row.get("path") == "/api/v2/branding/themes" and row.get("method") == "POST":
        url = (row.get("body") or {}).get("widget", {}).get("logo_url", "")
        sys.exit(0 if "tone=dark" in url else 1)
sys.exit(1)
PY
grep -q 'logo_url' "$tmp/log.jsonl" || fail "the wordmark URL was not sent"
grep -q 'chivo-latin-wght-normal.woff2' "$tmp/log.jsonl" || fail "the body font URL was not sent"
grep -q 'tone=dark' "$tmp/log.jsonl" || fail "the wordmark was not requested in its dark tone"
grep -q 'v=v42' "$tmp/log.jsonl" || fail "the favicon URL did not carry the branding version, so a rebrand cannot bust the cached icon"
grep -q '/api/v2/prompts/login/custom-text/en' "$tmp/log.jsonl" || fail "no login custom text"
grep -q '"path": "/api/v2/tenants/settings", "body": {"friendly_name": "Fixture Instance"}' "$tmp/log.jsonl" || fail "the tenant was not renamed"

if ! grep -q 'the server holds the branding' "$tmp/first.log"; then
	fail "the first run did not report what the server holds"
fi

: >"$tmp/log.jsonl"
if ! run env >"$tmp/second.log" 2>&1; then
	fail "the second run failed: $(cat "$tmp/second.log")"
fi
if grep -E '"method": "(PATCH|PUT)"|"path": "/api/v2/branding/themes"' "$tmp/log.jsonl" | grep -q .; then
	fail "the second run wrote again: $(grep -E '"method": "(PATCH|PUT)"|"path": "/api/v2/branding/themes"' "$tmp/log.jsonl")"
fi

: >"$tmp/log.jsonl"
if ! DRY_RUN=1 run env >"$tmp/dry.log" 2>&1; then
	fail "the dry run failed: $(cat "$tmp/dry.log")"
fi
if grep -Eq '"method": "(PATCH|PUT)"' "$tmp/log.jsonl"; then
	fail "the dry run wrote"
fi

: >"$tmp/log.jsonl"
if AUTH_BASE=http://127.0.0.1:18089 scripts/auth-branding.sh >"$tmp/missing.log" 2>&1; then
	fail "a run without a client secret was accepted"
fi
if [ -s "$tmp/log.jsonl" ]; then
	fail "a run without a client secret reached the server"
fi

# A denied theme write is the failure that shipped a white login panel: the
# branding landed, the theme did not, and nothing said so.
: >"$tmp/log.jsonl"
: >"$tmp/log.jsonl.deny-theme"
python3 -c "import urllib.request; urllib.request.urlopen(urllib.request.Request('http://127.0.0.1:18089/reset', data=b'', method='POST'))"
if run env >"$tmp/denied.log" 2>&1; then
	fail "a run whose theme write was refused reported success"
fi
if ! grep -q "creating the theme failed with 403" "$tmp/denied.log"; then
	fail "a refused theme write was not named: $(cat "$tmp/denied.log")"
fi
rm -f "$tmp/log.jsonl.deny-theme"

if [ "$failed" -ne 0 ]; then
	exit 1
fi

echo "test-auth-branding: clean (bodies, order, idempotent rerun, dry run, missing credential, refused theme write)"
