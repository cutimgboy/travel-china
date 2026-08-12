#!/usr/bin/env bash
set -euo pipefail

repo_root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$repo_root"

target="backend/internal/platform/jobs/postgres/dbgen/jobs.sql.go"
backup=$(mktemp "${TMPDIR:-/tmp}/travel-china-sqlc-test.XXXXXX")
missing_dir="backend/internal/platform/outbox/postgres/dbgen"
missing_backup=$(mktemp -d "${TMPDIR:-/tmp}/travel-china-sqlc-missing.XXXXXX")
other_backup=$(mktemp -d "${TMPDIR:-/tmp}/travel-china-sqlc-other.XXXXXX")
cp "$target" "$backup"
cleanup() {
	cp "$backup" "$target"
	if [[ -d "$missing_backup/tree" ]]; then
		rm -rf -- "$missing_dir"
		mkdir -p "$(dirname "$missing_dir")"
		cp -R "$missing_backup/tree" "$missing_dir"
	fi
	rm -rf -- "$backup" "$missing_backup" "$other_backup"
}
trap cleanup EXIT

printf '\n// deliberate sqlc drift\n' >> "$target"
if ./scripts/verify-sqlc.sh; then
	echo "verify-sqlc.sh accepted generated SQL drift" >&2
	exit 1
fi
if ! tail -n 1 "$target" | grep -q 'deliberate sqlc drift'; then
	echo "verify-sqlc.sh did not restore the pre-check generated SQL tree" >&2
	exit 1
fi
cp "$backup" "$target"

for path in backend/internal/content/postgres/dbgen backend/internal/platform/jobs/postgres/dbgen; do
	mkdir -p "$other_backup/$path"
	cp -R "$path/." "$other_backup/$path/"
done
mv "$missing_dir" "$missing_backup/tree"
if ./scripts/verify-sqlc.sh; then
	echo "verify-sqlc.sh accepted a missing generated SQL tree" >&2
	exit 1
fi
if [[ -e "$missing_dir" ]]; then
	echo "verify-sqlc.sh did not preserve the pre-check missing-tree state" >&2
	exit 1
fi
for path in backend/internal/content/postgres/dbgen backend/internal/platform/jobs/postgres/dbgen; do
	if ! diff -ru "$other_backup/$path" "$path"; then
		echo "verify-sqlc.sh changed $path while another generated tree was missing" >&2
		exit 1
	fi
done
