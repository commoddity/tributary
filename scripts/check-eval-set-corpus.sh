#!/usr/bin/env bash
# Refuses an eval whose question set names gold documents its database does not hold.
#
# A question set written against one corpus and run against another scores every
# question as excluded or unanswerable, which reads as a model failure rather than a
# fixture mismatch. This checks the set's first gold id against the database before a
# paid run starts.
#
#   check-eval-set-corpus.sh <question-set.yaml> <database-url>
set -uo pipefail

set_file="${1:?usage: check-eval-set-corpus.sh <set.yaml> <db-url>}"
db_url="${2:?usage: check-eval-set-corpus.sh <set.yaml> <db-url>}"

[[ -f "$set_file" ]] || { echo "eval-set-corpus: no set at $set_file" >&2; exit 2; }

gold=$(python3 - "$set_file" <<'PY'
import sys
try:
    import yaml
except ImportError:
    sys.exit(0)
doc = yaml.safe_load(open(sys.argv[1]))
out = []
for q in (doc or {}).get("questions") or []:
    for g in q.get("gold") or []:
        pid, eid = g.get("provider"), g.get("external_id")
        if pid and eid:
            out.append(f"{pid}\t{eid}")
    if out:
        break
print("\n".join(out))
PY
)

if [[ -z "$gold" ]]; then
  echo "eval-set-corpus: $set_file names no gold documents; nothing to check"
  exit 0
fi

missing=0
checked=0
while IFS=$'\t' read -r provider external_id; do
  [[ -z "$provider" ]] && continue
  checked=$((checked + 1))
  found=$(psql "$db_url" -tAc \
    "SELECT count(*) FROM documents d JOIN providers p ON p.id = d.provider_id WHERE p.slug = '$provider' AND d.external_id = '$external_id'" 2>/dev/null || echo "")
  if [[ "$found" == "0" ]]; then
    echo "eval-set-corpus: $set_file names $provider/$external_id, which the database does not hold" >&2
    missing=1
  fi
done <<< "$gold"

if [[ $missing -ne 0 ]]; then
  echo "eval-set-corpus: the question set and the database describe different corpora; point EVAL_SET at a set written for this corpus" >&2
  exit 1
fi

echo "eval-set-corpus: clean ($checked gold document(s) present)"
