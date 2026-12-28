#!/usr/bin/env bash
# Blocks tracked content that matches the operator's private term list.
#
# The list lives outside version control (default: .private/banned-terms.txt,
# override with PRIVATE_TERMS_FILE). One case-insensitive fixed string per line;
# blank lines and lines starting with # are ignored. When the list is missing
# (fresh clone, CI) the scan prints a notice and passes.
#
# Modes:
#   --staged          staged file contents and paths (lefthook pre-commit)
#   --message FILE    a commit message file (lefthook commit-msg)
#   --push            commits about to be pushed, read from stdin (lefthook pre-push)
#   --tree            working tree (tracked + untracked, not ignored) and its paths
#   --all             --tree plus the full history of every ref; a manual audit
#                     before a first push, never a gate, because history carries
#                     the author identity and cannot be reworded
set -euo pipefail

root="$(git rev-parse --show-toplevel)"
list="${PRIVATE_TERMS_FILE:-${root}/.private/banned-terms.txt}"
# The deployment denylist names providers, host addresses and operator accounts.
# It is a second source for the same question, so a branch name or commit message
# carrying one is caught here rather than only in a deployment file.
denylist="${DEPLOY_DENYLIST_FILE:-${root}/.private/deploy-denylist.txt}"
mode="${1:---staged}"

if [[ ! -s "${list}" ]]; then
  echo "private-term scan: term list not found (${list}); skipping"
  exit 0
fi

terms="$(mktemp)"
trap 'rm -f "${terms}"' EXIT
grep -v -E '^[[:space:]]*(#|$)' "${list}" >"${terms}" || true
if [[ ! -s "${terms}" ]]; then
  echo "private-term scan: term list is empty; skipping"
  exit 0
fi

hits=0
report() {
  echo "private-term scan: match in $1"
  hits=1
}

scan_paths() {
  local paths
  paths="$(cat)"
  [[ -z "${paths}" ]] && return 0
  if grep -i -F -f "${terms}" <<<"${paths}" >/dev/null; then
    grep -i -F -f "${terms}" <<<"${paths}" | while read -r p; do echo "  path: ${p}"; done
    report "file paths"
  fi
}

case "${mode}" in
  --staged)
    git -C "${root}" diff --cached --name-only --diff-filter=ACMR | scan_paths
    while IFS= read -r f; do
      [[ -z "${f}" ]] && continue
      if git -C "${root}" show ":${f}" | grep -I -i -n -F -f "${terms}" >/dev/null 2>&1; then
        git -C "${root}" show ":${f}" | grep -I -i -n -F -f "${terms}" | sed "s|^|  ${f}:|"
        report "staged file ${f}"
      fi
    done < <(git -C "${root}" diff --cached --name-only --diff-filter=ACMR)
    ;;
  --message)
    msg_file="${2:?--message needs a file}"
    if grep -i -F -f "${terms}" "${msg_file}" >/dev/null; then
      report "the commit message"
    fi
    ;;
  --push)
    zero="0000000000000000000000000000000000000000"
    while read -r local_ref local_sha _remote_ref remote_sha; do
      # A pushed branch name is public. Scan it before anything else, because a
      # name that leaks a provider cannot be fixed by a later commit.
      if grep -i -F -f "${terms}" <<<"${local_ref}" >/dev/null ||
        { [[ -s "${denylist}" ]] && grep -i -F -f <(grep -v -E '^[[:space:]]*(#|$)' "${denylist}") <<<"${local_ref}" >/dev/null; }; then
        report "the branch name ${local_ref#refs/heads/}"
      fi
      [[ -z "${local_sha:-}" || "${local_sha}" == "${zero}" ]] && continue
      if [[ "${remote_sha}" == "${zero}" ]]; then
        # A new branch: scan only commits not already reachable from a remote ref,
        # so a term in an already-pushed base commit is not reported again here.
        range="--not --remotes ${local_sha}"
      else
        range="${remote_sha}..${local_sha}"
      fi
      # shellcheck disable=SC2086
      if git -C "${root}" log --format=%B ${range} | grep -i -F -f "${terms}" >/dev/null; then
        report "commit messages in ${range}"
      fi
      git -C "${root}" ls-tree -r --name-only "${local_sha}" | scan_paths
      if git -C "${root}" grep -I -i -l -F -f "${terms}" "${local_sha}" >/dev/null 2>&1; then
        git -C "${root}" grep -I -i -l -F -f "${terms}" "${local_sha}" | sed 's|^|  |'
        report "tree of ${local_sha}"
      fi
    done
    ;;
  --tree | --all)
    git -C "${root}" ls-files -co --exclude-standard | scan_paths
    if git -C "${root}" grep --untracked -I -i -n -F -f "${terms}" >/dev/null 2>&1; then
      git -C "${root}" grep --untracked -I -i -n -F -f "${terms}" | sed 's|^|  |'
      report "working tree"
    fi
    if [[ "${mode}" == "--all" ]] && git -C "${root}" rev-parse --verify HEAD >/dev/null 2>&1; then
      if git -C "${root}" log --all -p --format='commit %H%n%B' | grep -i -F -f "${terms}" >/dev/null; then
        report "git history (run: git log --all -p | grep -i -F -f <list>)"
      fi
    fi
    ;;
  *)
    echo "usage: $0 [--staged | --message FILE | --push | --tree | --all]" >&2
    exit 2
    ;;
esac

if [[ "${hits}" -ne 0 ]]; then
  echo "private-term scan: FAILED — reword or remove the content above (see .cursor/rules/private-material.mdc)"
  exit 1
fi
echo "private-term scan: clean (${mode})"
