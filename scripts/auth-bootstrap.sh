#!/usr/bin/env bash
# Prepare the local zeroauthy stack for Tributary.
#
# The seed in deploy/auth/seed.yaml creates the tenant, API, applications, roles
# and users. It cannot assign roles to users, so this script does that through
# the Management API. Run it after `make auth-up`, and again after any restart
# of the auth stack (its storage is memory://, so every start begins from the
# seed alone).
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

CA="$ROOT/deploy/auth/certs/zeroauthy-ca.pem"
BASE="${ZEROAUTHY_URL:-https://localhost:8443}"

if [[ ! -f "$CA" ]]; then
	echo "auth-bootstrap: missing $CA" >&2
	echo "auth-bootstrap: run 'make auth-up' first (it copies the generated CA)." >&2
	exit 1
fi

command -v python3 >/dev/null 2>&1 || {
	echo "auth-bootstrap: python3 is required" >&2
	exit 1
}

python3 - "$CA" "$BASE" <<'PY'
import base64, json, ssl, sys, urllib.error, urllib.parse, urllib.request

ca, base = sys.argv[1], sys.argv[2]
ctx = ssl.create_default_context(cafile=ca)

# Published local-development values from deploy/auth/seed.yaml.
ADMIN_CLIENT = ("tributary-admin", "local-admin-secret-not-for-production")


def call(path, body=None, token=None, form=False):
    data, ctype = None, None
    if body is not None:
        if form:
            data, ctype = urllib.parse.urlencode(body).encode(), "application/x-www-form-urlencoded"
        else:
            data, ctype = json.dumps(body).encode(), "application/json"
    req = urllib.request.Request(base + path, data=data, method="POST" if body is not None else "GET")
    if ctype:
        req.add_header("content-type", ctype)
    if token:
        req.add_header("Authorization", "Bearer " + token)
    try:
        with urllib.request.urlopen(req, context=ctx, timeout=10) as r:
            raw = r.read()
            return r.status, (json.loads(raw) if raw else None)
    except urllib.error.HTTPError as e:
        raw = e.read()
        detail = json.loads(raw) if raw else None
        return e.code, detail
    except urllib.error.URLError as e:
        sys.exit(f"auth-bootstrap: cannot reach {base}: {e.reason}")


status, tok = call(
    "/oauth/token",
    {
        "grant_type": "client_credentials",
        "client_id": ADMIN_CLIENT[0],
        "client_secret": ADMIN_CLIENT[1],
        "audience": base + "/api/v2/",
    },
    form=True,
)
if status != 200:
    sys.exit(f"auth-bootstrap: management token failed ({status}): {tok}")
at = tok["access_token"]

status, roles = call("/api/v2/roles", token=at)
if status != 200:
    sys.exit(f"auth-bootstrap: list roles failed ({status}): {roles}")
by_name = {r["name"]: r["id"] for r in roles}

status, users = call("/api/v2/users?per_page=100", token=at)
if status != 200:
    sys.exit(f"auth-bootstrap: list users failed ({status}): {users}")

wanted = {"reader@example.test": "reader", "admin@example.test": "admin"}
assigned = 0
for u in users:
    role = wanted.get(u["email"])
    if not role:
        continue
    if role not in by_name:
        sys.exit(f"auth-bootstrap: the seed did not create role {role!r}")
    uid = urllib.parse.quote(u["user_id"], safe="")
    # An existing membership is fine: this script is safe to re-run.
    status, current = call(f"/api/v2/users/{uid}/roles", token=at)
    if status == 200 and any(r["id"] == by_name[role] for r in (current or [])):
        print(f"  {u['email']}: already {role}")
        continue
    status, detail = call(f"/api/v2/users/{uid}/roles", {"roles": [by_name[role]]}, token=at)
    if status not in (200, 201, 204):
        sys.exit(f"auth-bootstrap: assigning {role} to {u['email']} failed ({status}): {detail}")
    print(f"  {u['email']}: {role}")
    assigned += 1

print(f"auth-bootstrap: {assigned} role assignment(s) applied")
PY

# The browser must trust the CA that zeroauthy regenerates on every start.
#
# Two stores matter, and a snap-packaged Chromium cannot read the first:
#   ~/.pki/nssdb                          system-installed Chromium and Chrome
#   ~/snap/chromium/current/.pki/nssdb    snap Chromium (confined: it cannot
#                                         see ~/.pki, so a CA added there is
#                                         ignored)
# Add the CA to whichever exist, so signing in works without a manual import.
NICKNAME="tributary-auth local CA"
add_ca() {
	local db="$1"
	mkdir -p "$db" || return 0
	[[ -f "$db/cert9.db" ]] || certutil -d "sql:$db" -N --empty-password >/dev/null 2>&1 || true
	# The CA changes on every start, so replace any previous entry.
	certutil -d "sql:$db" -D -n "$NICKNAME" >/dev/null 2>&1 || true
	if certutil -d "sql:$db" -A -t "C,," -n "$NICKNAME" -i "$CA" >/dev/null 2>&1; then
		echo "auth-bootstrap: trusted the auth CA in $db"
	else
		echo "auth-bootstrap: could not write to $db (import $CA manually)" >&2
	fi
}

if command -v certutil >/dev/null 2>&1; then
	added=0
	for db in "$HOME/.pki/nssdb" "$HOME/snap/chromium/current/.pki/nssdb"; do
		if [[ -d "$db" || "$db" == "$HOME/.pki/nssdb" || -d "$HOME/snap/chromium/current" ]]; then
			add_ca "$db"
			added=1
		fi
	done
	[[ "$added" == "1" ]] || echo "auth-bootstrap: no browser certificate store found; import $CA manually" >&2
	echo "auth-bootstrap: restart the browser so it reloads the certificate store"
else
	echo "auth-bootstrap: certutil not found; import $CA into your browser's trust store." >&2
fi

cat <<EOF

The local auth server is ready.

  Issuer:   ${BASE}/
  Audience: https://api.example.test

Sign in to the web app as one of these (the seed recreates them on every start):

  reader@example.test  Local-Reader-Password-1   (chat:use)
  admin@example.test   Local-Admin-Password-1    (chat, research, admin)

If you restarted the auth stack, restart the API too so it reloads the signing keys:

  make dev-up-auth
EOF
