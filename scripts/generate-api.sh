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
)

pnpm --filter @travel-china/api-client generate
pnpm exec prettier --write packages/api-client/src/generated/admin packages/api-client/src/generated/public
