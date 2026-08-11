#!/usr/bin/env bash
set -euo pipefail

if [[ -z "${POI_IMPORT_SAMPLE_PATH:-}" ]]; then
  echo "skipped: POI_IMPORT_SAMPLE_PATH is not set"
  exit 0
fi

if [[ ! -f "$POI_IMPORT_SAMPLE_PATH" ]]; then
  echo "error: POI_IMPORT_SAMPLE_PATH does not point to a file" >&2
  exit 1
fi

(
  cd backend
  go test -v ./internal/content/importing -run '^TestPrivateSampleWorkbook$' -count=1
)
