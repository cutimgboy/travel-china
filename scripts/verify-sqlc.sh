#!/usr/bin/env bash
set -euo pipefail

repo_root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$repo_root"

generated_paths=(
	backend/internal/content/postgres/dbgen
	backend/internal/platform/jobs/postgres/dbgen
	backend/internal/platform/outbox/postgres/dbgen
)
backup_dir=$(mktemp -d "${TMPDIR:-/tmp}/travel-china-sqlc-generated.XXXXXX")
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

(
	cd backend
	go tool sqlc generate
)

drift_detected=0
for generated_path in "${generated_paths[@]}"; do
	if [[ -f "$backup_dir/$generated_path/.tree-existed" ]]; then
		if ! diff -ru "$backup_dir/$generated_path/tree" "$generated_path"; then
			drift_detected=1
		fi
	elif [[ -e "$generated_path" ]]; then
		drift_detected=1
	fi
done
if (( drift_detected )); then
	echo "generated sqlc output drift detected; run make sqlc-generate and commit the result" >&2
	exit 1
fi
