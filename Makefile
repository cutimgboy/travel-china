.PHONY: frontend-build frontend-check frontend-dev ui-check backend-test backend-build backend-check sqlc-generate sqlc-compile api-generate api-check db-test check-no-foreign-keys verify-poi-sample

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
	cd backend && go test -race ./...

backend-build:
	cd backend && go build ./cmd/api ./cmd/worker ./cmd/migrate

backend-check: sqlc-compile backend-test backend-build

sqlc-generate:
	cd backend && go tool sqlc generate

sqlc-compile:
	cd backend && go tool sqlc compile

api-generate:
	./scripts/generate-api.sh

api-check:
	./scripts/verify-generated.sh

db-test:
	cd backend && go test ./tests/integration -run 'TestMigrations|TestNoForeignKeys'

check-no-foreign-keys:
	./scripts/check-no-foreign-keys.sh

verify-poi-sample:
	./scripts/verify-poi-sample.sh
