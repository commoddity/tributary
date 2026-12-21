#!/bin/sh
# Surfaces the comment policy and shortcut rule in the opening context.
set -eu
cat >/dev/null 2>&1 || true
printf '%s' '{"additional_context":"COMMENT POLICY (.cursor/rules/comments.mdc; make lint-comments enforces it, and a preToolUse hook denies violating Write/StrReplace/Edit calls): no comment inside a function or method body; no trailing comment; a comment never justifies a shortcut, narrates history, marks TODO/FIXME/HACK, or carries a task/slice id. If you reach for a comment to explain why code does less than it should, or why a workaround exists, stop: the code should do the thing. Put the rule in a name, a named constant, a named function, or a test; comment only an exported identifier contract (<=3 lines, or <=5 for a function), a table that names a sibling, a file purpose, or a direct URL/directive."}'
