#!/bin/sh
# Proves `make home-import` refuses a paid corpus import without a confirmed cost
# cap and without an import invocation, and never runs docker in that case.
set -eu
cd "$(dirname "$0")/.."

failed=0
check_refused() {
	label=$1
	shift
	if output=$(make home-import HOME_COMPOSE=true "$@" 2>&1); then
		printf 'FAIL %-28s accepted without refusal: %s\n' "$label" "$output" >&2
		failed=1
	fi
}

check_refused "no cost cap"
check_refused "cap without import args" HOME_COST_CAP_USD=5.00
check_refused "import args without cap" HOME_IMPORT_ARGS="import manifest /tmp/x.jsonl --kind article"

if [ "$failed" -ne 0 ]; then
	echo "lint-home: home-import guard does not refuse what it must" >&2
	exit 1
fi
echo "lint-home: home-import guard clean"
