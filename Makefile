.PHONY: frontend-build frontend-check frontend-dev ui-check backend-test backend-build backend-check backend-format backend-format-check backend-vet backend-up backend-down backend-reset sqlc-generate sqlc-compile sqlc-check api-generate api-check whatwg-origin-check generated-check-tests db-test check-no-foreign-keys verify-poi-sample nginx-check

frontend-build:
	pnpm build

frontend-check:
	pnpm check:boundaries
	pnpm format:check
	pnpm lint
	pnpm typecheck
	pnpm test

frontend-dev:
	pnpm dev

ui-check:
	pnpm ui:check

backend-test:
	cd backend && go test -race -timeout=20m ./...

backend-build:
	cd backend && go build ./cmd/api ./cmd/worker ./cmd/migrate ./cmd/jobctl ./cmd/adminctl

backend-check: check-no-foreign-keys api-check sqlc-check generated-check-tests db-test backend-format-check backend-vet backend-test backend-build

nginx-check:
	cd backend && go test ./tests/contract -run 'TestAdmin(AuthLimiter|APIProxy)'
	docker run --rm -v "$(CURDIR)/deploy/nginx:/etc/nginx/conf.d:ro" nginx:stable-alpine nginx -t

backend-format:
	cd backend && find . -name '*.go' -not -path './gen/*' -not -path '*/dbgen/*' -print0 | xargs -0 gofmt -w

backend-format-check:
	cd backend && test -z "$$(gofmt -l $$(find . -name '*.go' -not -path './gen/*' -not -path '*/dbgen/*'))"

backend-vet:
	cd backend && go vet ./...

backend-up:
	docker compose -f deploy/compose/backend.yaml up -d --wait postgis minio
	docker compose -f deploy/compose/backend.yaml run --rm minio-init

backend-down:
	docker compose -f deploy/compose/backend.yaml down

backend-reset:
	docker compose -f deploy/compose/backend.yaml down --volumes

sqlc-generate:
	cd backend && go tool sqlc generate

sqlc-compile:
	cd backend && go tool sqlc compile

sqlc-check: sqlc-compile
	./scripts/verify-sqlc.sh

api-generate:
	./scripts/generate-api.sh

api-check: whatwg-origin-check
	./scripts/verify-generated.sh

whatwg-origin-check:
	node contracts/scripts/check-whatwg-origin-serialization.mjs

generated-check-tests:
	bash ./scripts/verify-generated.test.sh
	bash ./scripts/verify-sqlc.test.sh

db-test:
	cd backend && go test ./tests/integration -run 'TestMigrations|TestNoForeignKeys'

check-no-foreign-keys:
	./scripts/check-no-foreign-keys.sh

verify-poi-sample:
	./scripts/verify-poi-sample.sh
