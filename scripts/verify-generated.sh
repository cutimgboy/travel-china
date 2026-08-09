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
backup_dir=$(mktemp -d "${TMPDIR:-/tmp}/travel-china-api-generated.XXXXXX")
trap 'rm -rf "$backup_dir"' EXIT

for generated_path in "${generated_paths[@]}"; do
  mkdir -p "$backup_dir/$(dirname "$generated_path")"
  cp -R "$generated_path" "$backup_dir/$generated_path"
done

./scripts/generate-api.sh
git diff --exit-code -- "${generated_paths[@]}"
