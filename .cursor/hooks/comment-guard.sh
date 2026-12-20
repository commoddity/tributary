#!/bin/sh
# Refuse a comment `make lint-comments` refuses, before a write lands.
set -eu
exec python3 "$(dirname "$0")/comment-guard.py"
