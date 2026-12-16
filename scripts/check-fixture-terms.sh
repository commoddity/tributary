#!/usr/bin/env bash
# Blocks topic-loaded vocabulary from creeping back into code, tests and fixtures.
#
# Distinct from check-private-terms.sh, and deliberately so. That one protects the
# operator's private material and scans git history, so a term added to it can never
# be satisfied — history is immutable. This one guards a different thing: the repo's
# code must not name or depend on the content of any ingested corpus. It therefore
# scans the working tree only, and only the paths where such vocabulary would be a
# defect: code, prompts, schemas and test fixtures.
#
# Out of scope, and deliberately:
#   samples/       ingested data; a sample article about a topic is not a code claim
#   docs/          prose describing the product
#   backend/evals/theory/  an eval set ABOUT a particular corpus, so its questions must name
#                  its works and vocabulary. Neutralising it would defeat the set.
# Everything else — code, prompts, schemas, queries, test fixtures — must not care
# what is ingested. Nothing here reads the database.
#
# Usage:
#   scripts/check-fixture-terms.sh            # staged files (lefthook pre-commit)
#   scripts/check-fixture-terms.sh --all      # whole working tree
#
# The list is `.private/banned-fixture-terms.txt`, one case-insensitive fixed string
# per line, blank lines and `#` comments ignored. Missing list (CI, fresh clone)
# prints a notice and passes, exactly like the private-term scan.
set -euo pipefail

root="$(git rev-parse --show-toplevel)"
list="${FIXTURE_TERMS_FILE:-${root}/.private/banned-fixture-terms.txt}"
mode="${1:---staged}"

if [[ ! -s "${list}" ]]; then
  echo "fixture-term scan: term list not found (${list}); skipping"
  exit 0
fi

terms="$(mktemp)"
trap 'rm -f "${terms}"' EXIT
grep -v -E '^[[:space:]]*(#|$)' "${list}" >"${terms}" || true
if [[ ! -s "${terms}" ]]; then
  echo "fixture-term scan: term list is empty; skipping"
  exit 0
fi

# Paths where corpus vocabulary is a defect. Samples and docs are exempt: one holds
# ingested data, the other describes the product in prose.
scope=(
  'backend/**.go'
  'frontend/src/**'
  'backend/prompts/**'
  'backend/schemas/**'
  'backend/database/queries/**'
  'backend/evals/sample/**.yaml'
  'backend/evals/sample/**.yml'
  'backend/evals/**.go'
)

case "${mode}" in
  --staged)
    files=$(git -C "${root}" diff --cached --name-only --diff-filter=ACMR)
    ;;
  --all)
    files=$(git -C "${root}" ls-files)
    ;;
  *)
    echo "usage: $0 [--staged | --all]" >&2
    exit 2
    ;;
esac

scoped=()
while IFS= read -r path; do
  [[ -z "${path}" ]] && continue
  matched=0
  for pattern in "${scope[@]}"; do
    # shellcheck disable=SC2053 # glob match is intended
    if [[ "${path}" == ${pattern} ]]; then
      matched=1
      break
    fi
  done
  [[ "${matched}" -eq 0 ]] && continue
  scoped+=("${path}")
done <<<"${files}"

hits=0
if ((${#scoped[@]})); then
  status=0
  git --no-pager -C "${root}" grep -I -i -n -F -f "${terms}" -- "${scoped[@]}" || status=$?
  if [[ "${status}" -eq 0 ]]; then
    hits=1
  elif [[ "${status}" -gt 1 ]]; then
    echo "fixture-term scan: search failed (git grep exit ${status})" >&2
    exit "${status}"
  fi
fi

if [[ "${hits}" -ne 0 ]]; then
  echo "fixture-term scan: FAILED — these words describe one ingested corpus. Use neutral fixtures."
  echo "  See .cursor/rules/private-material.mdc and scripts/check-fixture-terms.sh"
  exit 1
fi
echo "fixture-term scan: clean (${mode})"
