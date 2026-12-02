#!/usr/bin/env bash
# Start local DB, fakeembed, serve (with UI), migrate, and load samples/.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

STATE_DIR="${TRIBUTARY_DEV_STATE:-$ROOT/.tributary-dev}"
mkdir -p "$STATE_DIR"

export TRIBUTARY_CONFIG="${TRIBUTARY_CONFIG:-tributary.dev.yaml}"
export TRIBUTARY_DB__URL="${TRIBUTARY_DB__URL:-postgres://tributary:tributary@127.0.0.1:5432/tributary?sslmode=disable}"
export TRIBUTARY_AUTH__DEV_TOKEN="${TRIBUTARY_AUTH__DEV_TOKEN:-dev}"
export CGO_ENABLED="${CGO_ENABLED:-0}"

if [[ ! -f "$TRIBUTARY_CONFIG" ]]; then
	echo "dev-up: missing config $TRIBUTARY_CONFIG" >&2
	exit 1
fi

COMPOSE=(docker compose -f deploy/compose/compose.yaml)

echo "→ database (Compose, db only — not the container app on :8080)"
make stack-db

echo "→ migrate"
go run ./cmd/tributary migrate --config "$TRIBUTARY_CONFIG"

echo "→ web UI embed"
make web-build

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
	if wait_http "http://127.0.0.1:8099/healthz" 1; then
		echo "→ fakeembed already on :8099"
		return
	fi
	echo "→ fakeembed (background, log: $STATE_DIR/fakeembed.log)"
	nohup go run ./scripts/fakeembed >>"$STATE_DIR/fakeembed.log" 2>&1 &
	echo $! >"$STATE_DIR/fakeembed.pid"
	if ! wait_http "http://127.0.0.1:8099/healthz" 40; then
		echo "dev-up: fakeembed not ready" >&2
		exit 1
	fi
}

start_serve() {
	# Always restart after web-build so go:embed picks up fresh _astro bundles.
	stop_pidfile serve
	"${COMPOSE[@]}" stop tributary 2>/dev/null || true
	if wait_http "http://127.0.0.1:8080/healthz" 1; then
		echo "dev-up: port 8080 is still in use (not this script's serve pid file)." >&2
		echo "        Stop the other listener, e.g. Ctrl+C on manual serve, or: fuser -k 8080/tcp" >&2
		exit 1
	fi
	echo "→ serve (background, log: $STATE_DIR/serve.log)"
	nohup go run ./cmd/tributary serve --config "$TRIBUTARY_CONFIG" >>"$STATE_DIR/serve.log" 2>&1 &
	echo $! >"$STATE_DIR/serve.pid"
	for _ in $(seq 1 80); do
		if curl -sf -H "Authorization: Bearer ${TRIBUTARY_AUTH__DEV_TOKEN}" \
			"http://127.0.0.1:8080/readyz" | grep -q '"status":"ok"'; then
			break
		fi
		sleep 0.25
	done
	if ! wait_http "http://127.0.0.1:8080/healthz" 1; then
		echo "dev-up: serve not ready — see $STATE_DIR/serve.log" >&2
		tail -30 "$STATE_DIR/serve.log" >&2 || true
		exit 1
	fi
	verify_ui_assets
}

verify_ui_assets() {
	local js
	js=$(find internal/webui/dist/_astro -maxdepth 1 -name '*.js' -print -quit 2>/dev/null)
	if [[ -z "$js" ]]; then
		echo "dev-up: no JS under internal/webui/dist/_astro — make web-build failed?" >&2
		exit 1
	fi
	local name url code
	name=$(basename "$js")
	url="http://127.0.0.1:8080/_astro/${name}"
	code=$(curl -sf -o /dev/null -w '%{http_code}' "$url" || echo "000")
	if [[ "$code" != "200" ]]; then
		echo "dev-up: UI bundle GET /_astro/${name} → HTTP ${code} (expected 200)" >&2
		echo "        Stale serve process or old binary without go:embed all:dist — see $STATE_DIR/serve.log" >&2
		exit 1
	fi
	echo "→ UI assets OK (/_astro/${name})"
}

start_fakeembed
start_serve

if [[ "${DEV_UP_SKIP_PUSH:-}" != "1" ]]; then
	echo "→ samples-push"
	make samples-push
else
	echo "→ samples-push skipped (DEV_UP_SKIP_PUSH=1)"
fi

cat <<EOF

Tributary dev stack is up.
  UI:    http://127.0.0.1:8080/  (use this URL, not http://localhost without :8080)
  Token: ${TRIBUTARY_AUTH__DEV_TOKEN}
  Stop:  make dev-down

Chat uses kind: fake (no API keys). For real models, use tributary.yaml and provider API keys.
EOF