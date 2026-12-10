#!/usr/bin/env bash
# Bring up a local Tributary with live embeddings, live chat, and the sample library.
# Usage: make quickstart
set -euo pipefail

if [[ -t 1 ]]; then
	BOLD=$'\033[1m'
	DIM=$'\033[2m'
	RED=$'\033[31m'
	GRN=$'\033[32m'
	YEL=$'\033[33m'
	CYN=$'\033[36m'
	WHT=$'\033[37m'
	RST=$'\033[0m'
	CLR=$'\033[2K'
else
	BOLD= DIM= RED= GRN= YEL= CYN= WHT= RST= CLR=
fi

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

LOG_DIR="${TRIBUTARY_DEV_STATE:-$ROOT/.tributary-dev}"
mkdir -p "$LOG_DIR"
LOG="$LOG_DIR/quickstart.log"
: >"$LOG"

ENV_FILE="$ROOT/.env.local"
SPIN_PID=""
STEP=0
TOTAL=6

cleanup() {
	if [[ -n "${SPIN_PID}" ]]; then
		kill "${SPIN_PID}" 2>/dev/null || true
		wait "${SPIN_PID}" 2>/dev/null || true
		SPIN_PID=""
	fi
}
trap cleanup EXIT

die() {
	cleanup
	printf '\n%s\n' "${RED}${BOLD}✖${RST}   ${1}" >&2
	if [[ -s "$LOG" ]]; then
		printf '%s\n' "${DIM}Last lines from ${LOG}:${RST}" >&2
		tail -n 25 "$LOG" >&2 || true
	fi
	exit 1
}

ok() { printf '%s\n' "  ${GRN}${BOLD}✓${RST}   ${1}"; }

spin_start() {
	local msg="$1"
	if [[ ! -t 1 ]]; then
		printf '%s\n' "  ${DIM}${msg}...${RST}"
		return
	fi
	local frames=('⠋' '⠙' '⠹' '⠸' '⠼' '⠴' '⠦' '⠧' '⠇' '⠏')
	(
		local i=0
		while true; do
			printf '\r%s  %s  %s' "${CLR}" "${CYN}${frames[i]}${RST}" "${DIM}${msg}${RST}"
			i=$(((i + 1) % ${#frames[@]}))
			sleep 0.08
		done
	) &
	SPIN_PID=$!
	disown "${SPIN_PID}" 2>/dev/null || true
}

spin_stop() {
	if [[ -n "${SPIN_PID}" ]]; then
		kill "${SPIN_PID}" 2>/dev/null || true
		wait "${SPIN_PID}" 2>/dev/null || true
		SPIN_PID=""
		printf '\r%s' "${CLR}"
	fi
}

step_done() {
	local emoji="$1" title="$2" detail="$3"
	STEP=$((STEP + 1))
	printf '%s\n' "  ${GRN}${BOLD}✓${RST}   ${DIM}${STEP}/${TOTAL}${RST}  ${emoji}  ${BOLD}${title}${RST}  ${DIM}· ${detail}${RST}"
}

run_step() {
	local emoji="$1" title="$2" detail="$3" fn="$4"
	spin_start "$title"
	if "$fn" >>"$LOG" 2>&1; then
		spin_stop
		step_done "$emoji" "$title" "$detail"
	else
		spin_stop
		die "${title} failed"
	fi
}

play_intro() {
	[[ -t 1 ]] || return 0
	local frames=(
		"        ·"
		"      ·   ·"
		"    ·   ·   ·"
		"  ·   ·   ·   ·"
		"·   ·   ·   ·   ·"
		"  ·   ·   ·   ·"
		"    ·   ·   ·"
		"      ·   ·"
		"        ·"
	)
	local frame
	for frame in "${frames[@]}"; do
		printf '\r%s  %s%s%s' "$CLR" "$CYN" "$frame" "$RST"
		sleep 0.07
	done
	printf '\r%s' "$CLR"
}

banner() {
	local line
	printf '\n'
	while IFS= read -r line; do
		printf '  %s%s%s\n' "${CYN}${BOLD}" "$line" "$RST"
		[[ -t 1 ]] && sleep 0.035
	done <<'EOF'
████████╗██████╗ ██╗██████╗ ██╗   ██╗████████╗ █████╗ ██████╗ ██╗   ██╗
╚══██╔══╝██╔══██╗██║██╔══██╗██║   ██║╚══██╔══╝██╔══██╗██╔══██╗╚██╗ ██╔╝
   ██║   ██████╔╝██║██████╔╝██║   ██║   ██║   ███████║██████╔╝ ╚████╔╝
   ██║   ██╔══██╗██║██╔══██╗██║   ██║   ██║   ██╔══██║██╔══██╗  ╚██╔╝
   ██║   ██║  ██║██║██████╔╝╚██████╔╝   ██║   ██║  ██║██║  ██║   ██║
   ╚═╝   ╚═╝  ╚═╝╚═╝╚═════╝  ╚═════╝    ╚═╝   ╚═╝  ╚═╝╚═╝  ╚═╝   ╚═╝
EOF
	printf '\n'
	printf '  %s\n\n' "${DIM}ask your library  ·  it cites the passage${RST}"
}

require_tools() {
	command -v docker >/dev/null 2>&1 || die "Docker is required. Install Docker, then run this again."
	docker compose version >/dev/null 2>&1 || die "Docker Compose is required."
	command -v go >/dev/null 2>&1 || die "Go 1.27 or newer is required."
	command -v python3 >/dev/null 2>&1 || die "python3 is required."
	command -v curl >/dev/null 2>&1 || die "curl is required."
}

env_value() {
	local key="$1"
	[[ -f "$ENV_FILE" ]] || return 0
	python3 - "$ENV_FILE" "$key" <<'PY'
import sys
path, key = sys.argv[1:]
prefix = key + "="
try:
    lines = open(path, encoding="utf-8").read().splitlines()
except FileNotFoundError:
    raise SystemExit(0)
for line in lines:
    if line.startswith(prefix):
        sys.stdout.write(line[len(prefix):])
        break
PY
}

upsert_env() {
	local key="$1" value="$2"
	python3 - "$ENV_FILE" "$key" "$value" <<'PY'
import sys
path, key, value = sys.argv[1:]
try:
    lines = open(path, encoding="utf-8").read().splitlines()
except FileNotFoundError:
    lines = []
prefix = key + "="
found = False
out = []
for line in lines:
    if line.startswith(prefix):
        out.append(prefix + value)
        found = True
    else:
        out.append(line)
if not found:
    if out and out[-1] != "":
        out.append("")
    out.append(prefix + value)
text = "\n".join(out)
if not text.endswith("\n"):
    text += "\n"
open(path, "w", encoding="utf-8").write(text)
PY
	chmod 600 "$ENV_FILE"
}

ask_key() {
	local key="$1" label="$2" url="$3"
	local current value
	current="$(env_value "$key")"
	printf '  %s  %s\n' "${BOLD}${label}${RST}" "${DIM}${url}${RST}"
	if [[ ! -t 0 ]]; then
		if [[ -n "$current" ]]; then
			return 0
		fi
		if [[ -n "${!key:-}" ]]; then
			upsert_env "$key" "${!key}"
			return 0
		fi
		die "No ${label} key yet. Run make quickstart in a terminal so it can ask."
	fi
	if [[ -n "$current" ]]; then
		printf '  %s' "${DIM}Already saved. Press enter to keep it, or paste a new key:${RST} "
	else
		printf '  %s' "${DIM}Paste your key (it stays hidden):${RST} "
	fi
	read -rs value
	printf '\n'
	value="${value#"${value%%[![:space:]]*}"}"
	value="${value%"${value##*[![:space:]]}"}"
	if [[ -z "$value" ]]; then
		[[ -n "$current" ]] || die "${label} key is required."
		return 0
	fi
	upsert_env "$key" "$value"
}

prepare_config() {
	if [[ -f tributary.local.yaml ]] && grep -q 'kind: fake' tributary.local.yaml; then
		die "tributary.local.yaml still uses the demo model. Move that file aside and run this again."
	fi
	if [[ ! -f tributary.local.yaml ]]; then
		cp tributary.example.yaml tributary.local.yaml
	fi
	if [[ ! -f "$ENV_FILE" ]]; then
		cp .env.local.example "$ENV_FILE"
		chmod 600 "$ENV_FILE"
	fi
}

step_auth() { make auth-up; }
step_db() {
	make stack-db
	local _
	for _ in $(seq 1 60); do
		# pg_isready reports whether the *server* accepts connections; it answers
		# the same for a database that does not exist, so `-d postgres` is the
		# honest target. Whether `development` exists is `make db-list`'s question.
		if docker compose -f docker/compose/compose.yaml exec -T db pg_isready -U tributary -d postgres >/dev/null 2>&1; then
			return 0
		fi
		sleep 1
	done
	echo "database did not become ready" >&2
	return 1
}
step_migrate() {
	export TRIBUTARY_DB_NAME="${TRIBUTARY_DB_NAME:-development}"
	export TRIBUTARY_DB__URL="${TRIBUTARY_DB__URL:-postgres://tributary:tributary@127.0.0.1:5432/$TRIBUTARY_DB_NAME?sslmode=disable}"
	go -C backend run ./cmd/tributary-cli migrate --config tributary.local.yaml
}
step_up() { make dev-up-auth; }
step_samples() {
	local resp token
	resp="$(curl -sk --max-time 30 https://localhost:8443/oauth/token \
		-H 'content-type: application/json' \
		-d '{"grant_type":"client_credentials","client_id":"tributary-ingest","client_secret":"local-ingest-secret-not-for-production","audience":"https://api.example.test"}')" \
		|| {
			echo "the sign-in server did not answer" >&2
			return 1
		}
	token="$(python3 -c 'import json,sys; print(json.loads(sys.argv[1]).get("access_token") or "")' "$resp")"
	if [[ -z "$token" ]]; then
		echo "the sign-in server did not return an ingest token" >&2
		return 1
	fi
	TRIBUTARY_AUTH__PUSH_TOKEN="$token" make samples-push
}

finale() {
	printf '\n'
	printf '  %s\n' "${CYN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${RST}"
	printf '\n'
	printf '  %s\n\n' "${BOLD}${WHT}Tributary is up.${RST}"
	printf '  %s  %s\n' "${BOLD}Open${RST}" "${CYN}http://127.0.0.1:5173/${RST}"
	printf '  %s  %s\n' "${BOLD}Sign in${RST}" "reader@example.test"
	printf '  %s  %s\n\n' "${BOLD}Password${RST}" "Local-Reader-Password-1"
	printf '  %s\n' "${DIM}Ask about Tagore, Rizal, Machado de Assis, or Poe's The Raven.${RST}"
	printf '  %s\n\n' "${DIM}The answer should cite the passage it used.${RST}"
	printf '  %s\n' "${YEL}If the browser blocks the sign-in certificate, run${RST} ${BOLD}make auth-trust-system${RST} ${YEL}once.${RST}"
	printf '\n'
}

play_intro
banner
require_tools
prepare_config

printf '  %s\n\n' "${BOLD}Two keys, then the library comes up on this machine.${RST}"
ask_key TRIBUTARY_EMBED__API_KEY "DeepInfra" "https://deepinfra.com/"
printf '\n'
ask_key TRIBUTARY_MODELS__DEEPSEEK_API_KEY "DeepSeek" "https://platform.deepseek.com/"
printf '\n'
step_done "🔐" "Keys" "saved on this machine in .env.local"
printf '\n'

run_step "🪪" "Sign-in server" "so the app can let you in" step_auth
run_step "🗄️" "Database" "Postgres on this machine" step_db
run_step "🧱" "Schema" "tables the library will live in" step_migrate
run_step "🚀" "App" "API and the web page" step_up

printf '\n'
printf '  %s\n' "${DIM}Next, the sample library is read and indexed. DeepInfra embeds each passage (a small paid call).${RST}"
printf '\n'
run_step "📚" "Sample library" "books, stories, a poem, a landing" step_samples

finale
