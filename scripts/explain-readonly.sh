#!/usr/bin/env bash
# Run EXPLAIN against a database inside a READ ONLY transaction, so a plan can
# be captured from production without any write reaching it. Reads SQL from stdin
# or from the first argument; refuses SQL that is not a single SELECT/EXPLAIN.
set -euo pipefail

DB_URL="${EXPLAIN_DB_URL:-${TRIBUTARY_DB__URL:-}}"
if [[ -z "$DB_URL" ]]; then
  echo "explain-readonly: set EXPLAIN_DB_URL or TRIBUTARY_DB__URL" >&2
  exit 1
fi

if [[ $# -gt 0 ]]; then
  sql="$1"
else
  sql="$(cat)"
fi

if [[ -z "${sql//[[:space:]]/}" ]]; then
  echo "explain-readonly: empty SQL" >&2
  exit 2
fi

trimmed="$(printf '%s' "$sql" | sed -e 's/^[[:space:]]*//' | tr '[:upper:]' '[:lower:]')"
case "$trimmed" in
  select*|with*|explain*) ;;
  *)
    echo "explain-readonly: refused: only SELECT/WITH/EXPLAIN statements are allowed" >&2
    exit 2
    ;;
esac

if printf '%s' "$trimmed" | grep -Eq '(^|[^[:alnum:]_])(insert|update|delete|merge|truncate|drop|alter|create|grant|revoke|copy)[[:space:]]'; then
  echo "explain-readonly: refused: statement contains a write keyword" >&2
  exit 2
fi

psql "$DB_URL" -v ON_ERROR_STOP=1 <<SQL
BEGIN TRANSACTION READ ONLY;
$sql;
ROLLBACK;
SQL
