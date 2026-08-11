#!/usr/bin/env bash
set -euo pipefail

repo_root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$repo_root"

extra_file="backend/gen/adminapi/handwritten-extra.go"
sentinel_file=".verify-generated-outside-sentinel.$$"
cleanup() {
  rm -f -- "$extra_file" "$sentinel_file"
}
trap cleanup EXIT

./scripts/generate-api.sh
printf 'outside generated directories\n' > "$sentinel_file"
printf 'package adminapi\n' > "$extra_file"

if ./scripts/verify-generated.sh; then
  echo "verify-generated.sh accepted a handwritten generated file" >&2
  exit 1
fi

if [[ -e "$extra_file" ]]; then
  echo "generate-api.sh did not rebuild backend/gen/adminapi from an empty directory" >&2
  exit 1
fi

if [[ ! -f "$sentinel_file" ]]; then
  echo "generation removed a sentinel outside the four approved generated directories" >&2
  exit 1
fi
