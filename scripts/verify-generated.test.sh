#!/usr/bin/env bash
set -euo pipefail

repo_root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$repo_root"

extra_file="backend/gen/adminapi/handwritten-extra.go"
sentinel_file=".verify-generated-outside-sentinel.$$"
before_dir=$(mktemp -d "${TMPDIR:-/tmp}/travel-china-api-verify-test.XXXXXX")
cleanup() {
	rm -f -- "$extra_file" "$sentinel_file"
	rm -rf -- "$before_dir"
}
trap cleanup EXIT

./scripts/generate-api.sh
printf 'outside generated directories\n' > "$sentinel_file"
printf 'package adminapi\n' > "$extra_file"
for generated_path in backend/gen/adminapi backend/gen/publicapi packages/api-client/src/generated/admin packages/api-client/src/generated/public; do
	mkdir -p "$before_dir/$generated_path"
	cp -R "$generated_path/." "$before_dir/$generated_path/"
done

if ./scripts/verify-generated.sh; then
  echo "verify-generated.sh accepted a handwritten generated file" >&2
  exit 1
fi

if [[ ! -f "$sentinel_file" ]]; then
  echo "generation removed a sentinel outside the four approved generated directories" >&2
  exit 1
fi

for generated_path in backend/gen/adminapi backend/gen/publicapi packages/api-client/src/generated/admin packages/api-client/src/generated/public; do
	if ! diff -ru "$before_dir/$generated_path" "$generated_path"; then
		echo "verify-generated.sh did not restore $generated_path after detecting drift" >&2
		exit 1
	fi
done
