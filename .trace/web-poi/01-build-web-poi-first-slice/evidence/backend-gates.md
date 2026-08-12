# Backend gate evidence

- `make api-check`: passed; OpenAPI-generated Go and TypeScript artifacts had no drift.
- `make sqlc-compile`: passed.
- Focused Go packages passed: `internal/content/postgres`, `internal/transport/http/publicapi`, `internal/bootstrap`, `tests/contract`, `tests/generatedcontract`, and `tests/integration`.
- `make backend-check`: passed, including `go test -race ./...` and backend binary builds.
- `make db-test`: passed through migration `00010_city_translations.sql`.

The final API contract formatting correction was followed by a clean `make api-check` run.
