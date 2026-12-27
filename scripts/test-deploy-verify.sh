#!/bin/sh
# Proves the deploy command's seam checks, against fakes.
#
# Each seam the deploy command claims to prove is exercised here: readiness
# reports the expected version, the web app answers with its policy header, and
# the auth host's discovery document names the expected issuer. A fake server
# stands in for each side, so this runs offline.
set -eu
cd "$(dirname "$0")/.."

verify="$PWD/scripts/deploy-verify.sh"
failed=0

fail() {
  echo "test-deploy-verify: $1" >&2
  failed=1
}

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

cat >"$tmp/fake.py" <<'PY'
import http.server, json, sys

class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path == "/readyz":
            body = json.dumps({"version": VERSION, "checks": [{"name": "db", "status": "ok"}]}).encode()
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.end_headers()
            self.wfile.write(body)
        elif self.path == "/.well-known/openid-configuration":
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.end_headers()
            self.wfile.write(json.dumps({"issuer": ISSUER}).encode())
        else:
            self.send_response(200)
            self.send_header("Content-Type", "text/html")
            self.send_header("Content-Security-Policy", "default-src 'self'")
            self.end_headers()
            self.wfile.write(b"<html></html>")
    def do_HEAD(self):
        self.send_response(200)
        self.send_header("Content-Type", "text/html")
        self.send_header("Content-Security-Policy", "default-src 'self'")
        self.end_headers()

    def log_message(self, *a):
        pass

port = int(sys.argv[1])
VERSION = sys.argv[2]
ISSUER = sys.argv[3]
http.server.HTTPServer(("127.0.0.1", port), H).serve_forever()
PY

python3 "$tmp/fake.py" 18081 v0.1.0 "https://auth.example.test/" &
srv=$!
trap 'kill $srv 2>/dev/null; rm -rf "$tmp"' EXIT
sleep 1

base=http://127.0.0.1:18081
if sh "$verify" "$base" "$base" v0.1.0 "https://auth.example.test/" >/dev/null 2>&1; then
  :
else
  fail "a correct pair of fakes was refused"
fi

if sh "$verify" "$base" "$base" v0.2.0 "https://auth.example.test/" >/dev/null 2>&1; then
  fail "a version mismatch was accepted"
fi

if sh "$verify" "$base" "$base" v0.1.0 "https://other.example.test/" >/dev/null 2>&1; then
  fail "an issuer mismatch was accepted"
fi

if [ "$failed" -ne 0 ]; then
  exit 1
fi
echo "test-deploy-verify: clean (3 cases)"
