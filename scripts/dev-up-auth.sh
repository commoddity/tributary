#!/usr/bin/env bash
# Bring up the Tributary stack with authentication enabled.
#
# This is `scripts/dev-up.sh` plus the auth overlay. It exists because the auth
# overlay needs the same environment loading as dev-up: .env.local (API keys,
# identity settings) and the config file choice (tributary.local.yaml when it
# exists, else tributary.example.yaml). Duplicating that in a Make recipe is how the
# API ended up running with an empty model key and the fake model chain.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if [[ ! -f "$ROOT/docker/auth/certs/ca.pem" ]]; then
	echo "dev-up-auth: no auth CA. Run 'make auth-up' first." >&2
	exit 1
fi

# Same precedence as scripts/dev-up.sh: real environment, then .env.local.
if [[ -f "$ROOT/.env.local" ]]; then
	set -a
	# shellcheck source=/dev/null
	source "$ROOT/.env.local"
	set +a
	echo "→ loaded .env.local"
fi

if [[ -f "$ROOT/tributary.local.yaml" ]]; then
	export DEV_ACTIVE_CONFIG=tributary.local.yaml
	echo "→ config tributary.local.yaml"
else
	export DEV_ACTIVE_CONFIG=tributary.example.yaml
	echo "→ config tributary.example.yaml"
fi
export TRIBUTARY_CONFIG="${TRIBUTARY_CONFIG:-$ROOT/$DEV_ACTIVE_CONFIG}"
# This script does not run `migrate` and does not read TRIBUTARY_DB__URL: the API
# container's database comes from compose, which interpolates TRIBUTARY_DB_NAME
# (default `development`). Exporting a URL here only looked like it chose the
# database. Apply migrations with scripts/dev-up.sh, or `make db-create DB=<name>`
# for a fresh database (that target migrates the one it creates).
COMPOSE_FILES=(
	-f docker/compose/compose.yaml
	-f docker/compose/compose.dev.yaml
	-f docker/compose/compose.auth.yaml
)

# Report which model chain the API will actually run, since that is the thing
# the banner reflects and the usual source of "why is it offline?".
if grep -q "kind: fake" "$TRIBUTARY_CONFIG" 2>/dev/null; then
	echo "→ model chain: scripted (config names a fake provider)"
elif grep -q "chat_chain:" "$TRIBUTARY_CONFIG" 2>/dev/null; then
	if [[ -t 0 ]] && ! env | grep -q '^TRIBUTARY_MODELS__[A-Z0-9_]*_API_KEY=..*'; then
		echo "→ model chain: live, but no TRIBUTARY_MODELS__<PROVIDER>_API_KEY is set" >&2
		echo "  the API will report the missing key; set it in .env.local and re-run" >&2
	fi
else
	echo "→ model chain: not configured in $DEV_ACTIVE_CONFIG"
fi

echo "→ API and web with authentication"
docker compose "${COMPOSE_FILES[@]}" up -d --build db tributary web

echo "Waiting for the API to report ready..."
for _ in $(seq 1 120); do
	if curl -sf -o /dev/null "http://127.0.0.1:8080/readyz"; then
		echo "API ready. UI: http://127.0.0.1:5173/"
		exit 0
	fi
	sleep 0.5
done

echo "dev-up-auth: API did not become ready" >&2
docker compose "${COMPOSE_FILES[@]}" logs --tail 20 tributary >&2 || true
exit 1
