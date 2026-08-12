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
restore_generated() {
	for generated_path in "${generated_paths[@]}"; do
		rm -rf -- "$generated_path"
		if [[ -f "$backup_dir/$generated_path/.tree-existed" ]]; then
			mkdir -p "$generated_path"
			cp -R "$backup_dir/$generated_path/tree/." "$generated_path/"
		fi
	done
	rm -rf -- "$backup_dir"
}
trap restore_generated EXIT

for generated_path in "${generated_paths[@]}"; do
	mkdir -p "$backup_dir/$generated_path/tree"
  if [[ -d "$generated_path" ]]; then
		touch "$backup_dir/$generated_path/.tree-existed"
		cp -R "$generated_path/." "$backup_dir/$generated_path/tree/"
  fi
done

./scripts/generate-api.sh

drift_detected=0
for generated_path in "${generated_paths[@]}"; do
	if [[ ! -f "$backup_dir/$generated_path/.tree-existed" ]] || ! diff -ru "$backup_dir/$generated_path/tree" "$generated_path"; then
    drift_detected=1
  fi
done

if (( drift_detected )); then
  echo "generated API output drift detected; run ./scripts/generate-api.sh and commit the result" >&2
  exit 1
fi

# Regeneration must leave its handwritten consumers compilable from a cold Go
# cache; otherwise a stale cache can hide an incompatible OpenAPI shape.
(
  cd backend
  go clean -cache
  go test -run '^$' ./internal/transport/http/adminapi
)
