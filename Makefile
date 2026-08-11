.PHONY: frontend-build frontend-check frontend-dev ui-check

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
