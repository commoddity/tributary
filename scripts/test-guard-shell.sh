#!/bin/sh
# Proves guard-shell.sh refuses the tree-wide staging and history commands the hub
# forbids, and allows a named path. Run by `make lint-guard`.
set -eu
cd "$(dirname "$0")/.."

probe() {
	printf '{"command":%s}' "$(printf '%s' "$1" | jq -Rs .)" | .cursor/hooks/guard-shell.sh
}

failed=0
check() {
	label=$1
	want=$2
	shift 2
	got=$(probe "$*")
	case "$got" in
	*'"deny"'*) got=deny ;;
	*'"allow"'*) got=allow ;;
	esac
	if [ "$got" != "$want" ]; then
		printf 'FAIL %-24s %s (want %s)\n' "$label" "$got" "$want" >&2
		failed=1
	fi
}

check "named cursor path" allow "git add .cursor/rules/x.mdc"
check "named backend paths" allow "git add backend/x.go backend/y.go"
check "short flag A" deny "git add -A"
check "bare dot" deny "git add ."
check "long all" deny "git add --all"
check "dot then commit" deny "git add . && git commit"
check "amend" deny "git commit --amend"
check "no-verify" deny "git commit --no-verify"
check "force push" deny "git push --force"
check "valid pr title" allow 'gh pr create --title "feat(v0b-f06): polish the beta UI"'
check "invalid pr title" deny 'gh pr create --title "V0B F06 Beta UI polish."'
check "invalid pr edit title" deny 'gh pr edit 1 --title "feat: Trailing period."'
check "valid pr edit title" allow 'gh pr edit 1 --title "feat: polish the beta ui"'

if [ "$failed" -ne 0 ]; then
	echo "lint-guard: guard-shell.sh does not refuse what it must" >&2
	exit 1
fi

EXPLAIN_DB_URL="postgres://nobody@127.0.0.1:1/none" scripts/explain-readonly.sh "UPDATE documents SET title='x'" 2>/dev/null && {
	echo "lint-guard: explain-readonly.sh accepted a write" >&2
	exit 1
} || true
EXPLAIN_DB_URL="postgres://nobody@127.0.0.1:1/none" scripts/explain-readonly.sh "EXPLAIN (ANALYZE) DELETE FROM documents" 2>/dev/null && {
	echo "lint-guard: explain-readonly.sh accepted EXPLAIN on a write" >&2
	exit 1
} || true
echo "lint-guard: clean"
