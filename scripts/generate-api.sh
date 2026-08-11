#!/usr/bin/env bash
set -euo pipefail

repo_root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$repo_root"

require_command() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "API generation preflight failed: required command '$1' is unavailable" >&2
    exit 1
  fi
}

# Preflight every external runtime before deleting or writing generated output.
# In particular, pnpm can be present while the node executable it delegates to
# is absent from PATH.
require_command node
require_command pnpm
require_command go
require_command mktemp
require_command rm
(
  cd backend
  go tool oapi-codegen --version >/dev/null
)
pnpm --filter @travel-china/api-client exec orval --version >/dev/null
pnpm exec prettier --version >/dev/null

generated_paths=(
  backend/gen/adminapi
  backend/gen/publicapi
  packages/api-client/src/generated/admin
  packages/api-client/src/generated/public
)
bundled_admin=$(mktemp "${TMPDIR:-/tmp}/travel-china-admin-openapi.XXXXXX.json")
bundled_public=$(mktemp "${TMPDIR:-/tmp}/travel-china-public-openapi.XXXXXX.json")
trap 'rm -f "$bundled_admin" "$bundled_public"' EXIT

(
  cd backend
  go test ./tests/contract
)

for generated_path in "${generated_paths[@]}"; do
  rm -rf -- "$generated_path"
done

(
  cd backend
  go tool oapi-codegen --package adminapi --generate types,skip-prune -o gen/adminapi/common.gen.go ../contracts/openapi/common.yaml
  go tool oapi-codegen --package publicapi --generate types,skip-prune -o gen/publicapi/common.gen.go ../contracts/openapi/common.yaml
  go tool oapi-codegen -config ../contracts/openapi/oapi-codegen-admin.yaml ../contracts/openapi/admin-v1.yaml
  go tool oapi-codegen -config ../contracts/openapi/oapi-codegen-public.yaml ../contracts/openapi/public-v1.yaml
  go run ./internal/tools/openapibundle -root ../contracts/openapi/admin-v1.yaml -common ../contracts/openapi/common.yaml -output "$bundled_admin"
  go run ./internal/tools/openapibundle -root ../contracts/openapi/public-v1.yaml -common ../contracts/openapi/common.yaml -output "$bundled_public"
  go tool oapi-codegen --package adminapi --generate spec -o gen/adminapi/spec.gen.go "$bundled_admin"
  go tool oapi-codegen --package publicapi --generate spec -o gen/publicapi/spec.gen.go "$bundled_public"
)

pnpm --filter @travel-china/api-client generate
pnpm exec prettier --write packages/api-client/src/generated/admin packages/api-client/src/generated/public
