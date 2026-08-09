.PHONY: frontend-build frontend-check frontend-dev backend-test backend-build backend-check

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
