#!/usr/bin/env bash
set -euo pipefail

repo_root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$repo_root"

generated_paths=(
  backend/gen/adminapi
  backend/gen/publicapi
  packages/api-client/src/generated/admin
  packages/api-client/src/generated/public
)
backup_dir=$(mktemp -d "${TMPDIR:-/tmp}/travel-china-api-preflight.XXXXXX")
cleanup() {
  rm -rf -- "$backup_dir"
}
trap cleanup EXIT

for generated_path in "${generated_paths[@]}"; do
  mkdir -p "$backup_dir/$generated_path"
  cp -R "$generated_path/." "$backup_dir/$generated_path/"
done

if PATH=/usr/bin:/bin /bin/bash ./scripts/generate-api.sh >/dev/null 2>&1; then
  echo "generate-api.sh succeeded without its required runtime PATH" >&2
  exit 1
fi

for generated_path in "${generated_paths[@]}"; do
  if ! diff -ru "$backup_dir/$generated_path" "$generated_path"; then
    echo "generate-api.sh changed $generated_path before preflight completed" >&2
    exit 1
  fi
done
