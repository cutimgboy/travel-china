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
  mkdir -p "$backup_dir/$generated_path"
  if [[ -d "$generated_path" ]]; then
    cp -R "$generated_path/." "$backup_dir/$generated_path/"
  fi
done

./scripts/generate-api.sh

drift_detected=0
for generated_path in "${generated_paths[@]}"; do
  if ! diff -ru "$backup_dir/$generated_path" "$generated_path"; then
    drift_detected=1
  fi
done

if (( drift_detected )); then
  echo "generated API output drift detected; run ./scripts/generate-api.sh and commit the result" >&2
  exit 1
fi
