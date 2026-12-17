#!/usr/bin/env sh
# Classify changed paths into go, web and shared groups.
# With --skip-when-irrelevant, exit 0 when changed paths affect no gate area.
set -eu

go=false
web=false
shared=false

while IFS= read -r file; do
  [ -n "$file" ] || continue
  case "$file" in
    backend/*|go.work*|docker/Dockerfile|docker/compose/*|docker/auth/*|Makefile)
      go=true ;;
    frontend/*|e2e/*|docker/frontend.Dockerfile|Makefile)
      web=true ;;
    .github/*|.cursor/*|scripts/*|docs/*|README.md|lefthook.yml|.golangci.yml|Makefile)
      shared=true ;;
  esac
done

if [ "${1:-}" = "--skip-when-irrelevant" ]; then
  [ "$go" = false ] && [ "$web" = false ] && [ "$shared" = false ]
  exit
fi

printf 'AREA_GO=%s\nAREA_WEB=%s\nAREA_SHARED=%s\n' "$go" "$web" "$shared"
