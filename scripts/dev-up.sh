#!/usr/bin/env bash
# Start the Compose database, migrate, fakeembed, the API container, and the Vite app.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

STATE_DIR="${TRIBUTARY_DEV_STATE:-$ROOT/.tributary-dev}"
mkdir -p "$STATE_DIR"

if [[ -f "$ROOT/.env.local" ]]; then
	set -a
	# shellcheck source=/dev/null
	source "$ROOT/.env.local"
	set +a
	echo "→ loaded .env.local"
fi

if [[ -f "$ROOT/tributary.local.yaml" ]]; then
	export DEV_ACTIVE_CONFIG=tributary.local.yaml
	echo "→ config tributary.local.yaml (set TRIBUTARY_MODELS__DEEPSEEK_API_KEY in .env.local for live chat)"
else
	export DEV_ACTIVE_CONFIG=tributary.example.yaml
fi
export TRIBUTARY_CONFIG="${TRIBUTARY_CONFIG:-$ROOT/$DEV_ACTIVE_CONFIG}"
# The corpus database. This export is what the host-side `migrate` below uses, and
# compose interpolates the same name from the environment, so both sides of the
# stack come from one variable. Setting TRIBUTARY_DB__URL directly still wins for
# the migration but does not move the container; set TRIBUTARY_DB_NAME for that.
export TRIBUTARY_DB_NAME="${TRIBUTARY_DB_NAME:-development}"
export TRIBUTARY_DB__URL="${TRIBUTARY_DB__URL:-postgres://tributary:tributary@127.0.0.1:5432/$TRIBUTARY_DB_NAME?sslmode=disable}"
export CGO_ENABLED="${CGO_ENABLED:-0}"

if [[ ! -f "$TRIBUTARY_CONFIG" ]]; then
	echo "dev-up: missing config $TRIBUTARY_CONFIG" >&2
	exit 1
fi

COMPOSE=(docker compose -f docker/compose/compose.yaml -f docker/compose/compose.dev.yaml)
# compose.override.yaml is gitignored: it carries CA mounts and extra_hosts for
# the operator's auth host.
if [[ -f docker/compose/compose.override.yaml ]]; then
	COMPOSE+=(-f docker/compose/compose.override.yaml)
fi

echo "→ database (Compose db only)"
make stack-db

echo "→ migrate"
go -C backend run ./cmd/tributary-cli migrate --config "$TRIBUTARY_CONFIG"

wait_http() {
	local url=$1 tries=$2
	for _ in $(seq 1 "$tries"); do
		if curl -sf "$url" >/dev/null 2>&1; then
			return 0
		fi
		sleep 0.25
	done
	return 1
}

stop_pidfile() {
	local name=$1
	local pidfile="$STATE_DIR/$name.pid"
	[[ -f "$pidfile" ]] || return 0
	local pid
	pid=$(<"$pidfile")
	if kill -0 "$pid" 2>/dev/null; then
		kill "$pid" 2>/dev/null || true
		wait "$pid" 2>/dev/null || true
	fi
	rm -f "$pidfile"
}

start_fakeembed() {
	# API in Compose reaches the host via host.docker.internal; loopback-only bind breaks search.
	export FAKEEMBED_LISTEN="${FAKEEMBED_LISTEN:-0.0.0.0:8099}"
	stop_pidfile fakeembed
	if wait_http "http://127.0.0.1:8099/healthz" 1; then
		echo "dev-up: :8099 in use (not managed by $STATE_DIR/fakeembed.pid); free it or set FAKEEMBED_LISTEN" >&2
		exit 1
	fi
	echo "→ fakeembed on $FAKEEMBED_LISTEN (background, log: $STATE_DIR/fakeembed.log)"
	nohup env FAKEEMBED_LISTEN="$FAKEEMBED_LISTEN" go run ./scripts/fakeembed >>"$STATE_DIR/fakeembed.log" 2>&1 &
	echo $! >"$STATE_DIR/fakeembed.pid"
	if ! wait_http "http://127.0.0.1:8099/healthz" 40; then
		echo "dev-up: fakeembed not ready" >&2
		exit 1
	fi
}

# Hosted embed configs (DeepInfra, …) do not need the local fake server.
if grep -qE 'model:\s*fake-sample|base_url:.*:8099' "$TRIBUTARY_CONFIG" 2>/dev/null; then
	start_fakeembed
else
	echo "→ fakeembed skipped (config uses a remote embedder)"
fi

stop_pidfile serve
if wait_http "http://127.0.0.1:8080/healthz" 1; then
	echo "dev-up: port 8080 is still in use." >&2
	echo "        Stop the other listener, then run make dev-up again." >&2
	exit 1
fi

echo "→ API and Vite"
"${COMPOSE[@]}" up -d --build tributary web

ready=0
for _ in $(seq 1 120); do
	if curl -sf "http://127.0.0.1:8080/readyz" | grep -q '"status":"ok"'; then
		ready=1
		break
	fi
	sleep 0.5
done
if [[ "$ready" != "1" ]]; then
	echo "dev-up: API /readyz did not report status ok" >&2
	"${COMPOSE[@]}" logs --tail 20 tributary >&2 || true
	echo "  serve needs identity.issuer and identity.audience from the auth server;" >&2
	echo "  see docs/src/content/docs/self-hosting/auth.md" >&2
	exit 1
fi

shell_ok=0
for _ in $(seq 1 180); do
	if curl -sf "http://127.0.0.1:5173/search" | grep -q 'id="app"'; then
		shell_ok=1
		break
	fi
	sleep 1
done
if [[ "$shell_ok" != "1" ]]; then
	echo "dev-up: http://127.0.0.1:5173/search did not serve the app shell" >&2
	exit 1
fi

asset_code=$(curl -s -o /dev/null -w '%{http_code}' "http://127.0.0.1:5173/assets/missing.js" || echo "000")
if [[ "$asset_code" != "404" ]]; then
	echo "dev-up: missing asset HTTP ${asset_code} (expected 404)" >&2
	exit 1
fi

root_code=$(curl -s -o /dev/null -w '%{http_code}' "http://127.0.0.1:8080/" || echo "000")
if [[ "$root_code" != "404" ]]; then
	echo "dev-up: API root HTTP ${root_code} (expected 404)" >&2
	exit 1
fi

if [[ "${DEV_UP_SKIP_PUSH:-}" == "1" ]]; then
	echo "→ samples-push skipped (DEV_UP_SKIP_PUSH=1)"
elif [[ -n "${TRIBUTARY_AUTH__PUSH_TOKEN:-}" ]]; then
	echo "→ samples-push"
	make samples-push
else
	echo "→ samples-push skipped (set TRIBUTARY_AUTH__PUSH_TOKEN to an ingest:write token)"
fi

cat <<EOF

Tributary dev stack is up.
  UI:    http://127.0.0.1:5173/
  Token: paste an access token with chat:use into Access token (docs: self-hosting/auth)
  Stop:  make dev-down

Chat mode is shown in the UI banner.
  Live RAG chat: tributary.local.yaml when present, otherwise tributary.example.yaml.
  Copy the example once if you do not have a local file yet:
                 cp tributary.example.yaml tributary.local.yaml
                 cp .env.local.example .env.local
                 set TRIBUTARY_MODELS__DEEPSEEK_API_KEY in .env.local, then make dev-up again.
EOF
