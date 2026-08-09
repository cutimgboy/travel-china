.PHONY: frontend-build frontend-check frontend-dev backend-test backend-build backend-check api-generate api-check db-test check-no-foreign-keys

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

backend-test:
	cd backend && go test -race ./...

backend-build:
	cd backend && go build ./cmd/api ./cmd/worker ./cmd/migrate

backend-check: backend-test backend-build

api-generate:
	./scripts/generate-api.sh

api-check:
	./scripts/verify-generated.sh

db-test:
	cd backend && go test ./tests/integration -run 'TestMigrations|TestNoForeignKeys'

check-no-foreign-keys:
	./scripts/check-no-foreign-keys.sh
