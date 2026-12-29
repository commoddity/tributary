#!/usr/bin/env bash
# Proves the corpus guard refuses a set whose later questions name documents the
# database does not hold, not only the first one.
#
# A set is usually correct on its first question and wrong further down, because it
# was written against one corpus and then pointed at another. A guard that stops at
# the first question passes that set and the paid run scores every later question as
# a model failure.
set -uo pipefail

here=$(cd "$(dirname "$0")" && pwd)
guard="$here/check-eval-set-corpus.sh"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# psql is stubbed: a document is present when its id appears in $present.
cat >"$work/psql" <<'SH'
#!/usr/bin/env bash
# Last argument is the query; a match means the document is held.
query="${*: -1}"
id=$(printf '%s' "$query" | sed -n "s/.*external_id = '\([^']*\)'.*/\1/p")
if grep -qx "$id" "$PRESENT_IDS" 2>/dev/null; then echo 1; else echo 0; fi
SH
chmod +x "$work/psql"
export PATH="$work:$PATH"
export PRESENT_IDS="$work/present.txt"
printf '111\n222\n' >"$PRESENT_IDS"

cat >"$work/ok.yaml" <<'YAML'
questions:
- id: q1
  gold:
  - provider: corpus
    external_id: '111'
- id: q2
  gold:
  - provider: corpus
    external_id: '222'
YAML

# The first question is present and the second is not: the case the old guard missed.
cat >"$work/late-mismatch.yaml" <<'YAML'
questions:
- id: q1
  gold:
  - provider: corpus
    external_id: '111'
- id: q2
  gold:
  - provider: corpus
    external_id: '999'
YAML

fail=0
run_case() {
  local name="$1" set_file="$2" want="$3"
  local out rc
  out=$("$guard" "$set_file" "postgres://stub" 2>&1)
  rc=$?
  if [[ "$want" == refuse && $rc -eq 0 ]]; then
    echo "FAIL $name: guard accepted a set it must refuse"
    echo "  $out"
    fail=1
  elif [[ "$want" == accept && $rc -ne 0 ]]; then
    echo "FAIL $name: guard refused a set it must accept"
    echo "  $out"
    fail=1
  else
    echo "ok   $name"
  fi
}

run_case all-present "$work/ok.yaml" accept
run_case later-question-mismatch "$work/late-mismatch.yaml" refuse

[[ $fail -eq 0 ]] || exit 1
echo "check-eval-set-corpus: selftest clean (2 cases)"
