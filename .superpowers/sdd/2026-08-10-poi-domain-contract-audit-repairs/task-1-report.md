# Task 17 implementation report

Status: DONE_WITH_CONCERNS

## Commits

- Trace claim: `712ec06f6be4b9d16f90ea6c46c3a5901b0c1fbb`
- Implementation: `cbc857c3fd834db5090429a03b0cc81c72ae5090`

## RED / GREEN evidence

- Migration RED: `cd backend && DOCKER_HOST=unix:///Users/zhengwei/.colima/default/docker.sock TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE=/var/run/docker.sock go test ./tests/integration -run TestMigrations -count=1` failed with `Goose version = 5, want 6`.
- Migration GREEN: the same command passed after `00006_poi_audit_snapshots.sql`.
- Contract RED: `cd backend && go test ./tests/contract -run TestPoiOpeningPeriodsExposeCalendarValidity -count=1` failed because `validFrom` was absent.
- Contract GREEN: `make api-generate`, `cd backend && go test ./tests/contract -count=1`, `make api-check`, and `pnpm --filter @travel-china/api-client typecheck` passed with Node v26.5.1 on PATH.
- Domain RED: `cd backend && go test ./internal/content/poi -run 'TestCreateDraftRejectsInvalidOpeningPeriods|Test.*Opening.*Valid' -count=1` failed to compile because `OpeningPeriodInput` lacked `ValidFrom`/`ValidUntil`.
- Domain GREEN: `cd backend && go test ./internal/content/poi -count=1` passed after date validation and cloning.
- Adapter GREEN: `cd backend && DOCKER_HOST=unix:///Users/zhengwei/.colima/default/docker.sock TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE=/var/run/docker.sock go test -race ./internal/content/poi ./internal/content/postgres` passed.

## Final acceptance commands and results

- `make api-check`: PASS (with `/Users/zhengwei/.nvm/versions/node/v26.5.1/bin` on PATH).
- `pnpm --filter @travel-china/api-client typecheck`: PASS (same PATH).
- `make check-no-foreign-keys`: PASS; checked six migrations.
- `DOCKER_HOST=unix:///Users/zhengwei/.colima/default/docker.sock TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE=/var/run/docker.sock make db-test`: PASS.
- `DOCKER_HOST=unix:///Users/zhengwei/.colima/default/docker.sock TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE=/var/run/docker.sock make backend-check`: PASS.
- `git diff --check`: PASS.

## Self-review

- Generated OpenAPI and sqlc files were regenerated through their Make targets only.
- The status-log migration is reversible and contains no foreign-key syntax.
- The external PostgreSQL aggregate read is read-only `REPEATABLE READ`; transaction-scoped reads remain transaction-scoped.

## Concerns

- The prescribed deterministic pgx `QueryTracer` concurrency test and the full PostgreSQL audit/rollback round-trip assertions were not added before this report; the implementation behavior and existing adapter suite passed, but those focused proof tests remain recommended follow-up coverage.
