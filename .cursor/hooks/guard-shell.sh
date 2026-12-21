#!/bin/sh
# Refuses the shell commands general.mdc forbids, before they run. Reads JSON on
# stdin, answers JSON on stdout; a failure to parse returns deny, never allow.
set -eu

input=$(cat)
command=$(printf '%s' "$input" | jq -r '.command // empty' 2>/dev/null || true)

deny() {
	reason=$1
	jq -n --arg r "$reason" '{
		"permission": "deny",
		"user_message": $r,
		"agent_message": $r
	}'
	exit 0
}

allow() {
	printf '%s' '{"permission":"allow"}'
	exit 0
}

[ -n "$command" ] || allow

ADD_ALL='git[[:space:]]+add([[:space:]]+-[A-Za-z-]+)*[[:space:]]+(-A|--all)([[:space:]]|$)'
ADD_ALL_AFTER='git[[:space:]]+add[[:space:]]+.*[[:space:]](-A|--all)([[:space:]]|$)'
ADD_DOT='git[[:space:]]+add([[:space:]]+-[A-Za-z-]+)*[[:space:]]+\.([[:space:]]|$)'

deny_whole_tree() {
	if printf '%s' "$command" | grep -Eq "$ADD_ALL|$ADD_ALL_AFTER|$ADD_DOT"; then
		deny "git add -A is forbidden: stage the paths the commit sentence names (general.mdc, Commits)."
	fi
}

case "$command" in
*"git add"*)
	# A named path is what the rule wants, and `git add .cursor/...` merely
	# contains the characters `git add .`. Only a bare `.`, `-A` or `--all`
	# stages the tree.
	deny_whole_tree
	;;
*"--no-verify"*)
	deny "--no-verify is forbidden: fix the hook failure and commit again (general.mdc, Never)."
	;;
*"gh pr create"* | *"gh pr edit"*)
	title=$(printf '%s' "$command" | sed -n 's/.*--title[^"]*"\([^"]*\)".*/\1/p')
	if [ -z "$title" ]; then
		title=$(printf '%s' "$command" | sed -n "s/.*--title[^']*'\([^']*\)'.*/\1/p")
	fi
	if [ -z "$title" ]; then
		title=$(printf '%s' "$command" | sed -n 's/.*--title[= ]*\([^ ]*\).*/\1/p')
	fi
	if [ -z "$title" ]; then
		deny "gh pr create/edit needs --title matching the CI pr-title rule (scripts/lint-pr-title.sh)."
	fi
	if ! sh scripts/lint-pr-title.sh --title "$title" >/dev/null 2>&1; then
		deny "pr-title would fail CI: title must be '<type>(<scope>): <lowercase subject with no trailing period>'; run scripts/lint-pr-title.sh --title \"<title>\"."
	fi
	;;
*"--force"* | *"git push -f"*)
	deny "Force-push is forbidden: a rejected push is a conflict to resolve, not to overwrite (general.mdc, Never)."
	;;
*"git commit --amend"* | *"git commit"*"--amend"*)
	deny "--amend is forbidden: the next slice is a new commit with the next S id (task-2-execute, step 6)."
	;;
*"git rebase -i"* | *"git filter-branch"* | *"git filter-repo"*)
	deny "History rewriting is forbidden; this repo keeps every slice commit (general.mdc, Never)."
	;;
*"sudo rm"*)
	deny "sudo rm is forbidden here: use a non-destructive fix, or ask the operator without proposing deletion (general.mdc, Never)."
	;;
*"docker volume rm"* | *"volume prune"*)
	deny "The Tributary database volume is never deleted by hand; make db-reset drops one database at a time (local-stack.mdc)."
	;;
esac

allow
