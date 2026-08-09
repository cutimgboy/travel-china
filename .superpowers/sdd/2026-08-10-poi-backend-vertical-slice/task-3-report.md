# Task 3 report: POI database schema

## Outcome

Task 3 establishes five reversible Goose migrations for the `content` and `platform` schemas. The schema includes the typed POI write model, immutable publication versions, five dictionary tables and typed translations, exactly four import tables, audit/outbox/jobs infrastructure, deterministic PRD section 29 baseline codes, and opt-in synthetic development fixtures.

All business relationships remain UUID columns without PostgreSQL foreign keys or cascade behavior. Every UUID relationship column is covered by an index, while row-local invariants use `CHECK`, `UNIQUE`, partial unique, B-tree, and GiST indexes. `db/README.md` records the application-side write validation, deletion protection, and Worker reconciliation contract.

## TDD evidence

- Initial migration RED: `go test ./tests/integration -run 'TestMigrations|TestNoForeignKeys' -count=1` reached the pinned PostGIS container and failed because no versioned migrations existed.
- Migration GREEN: the same focused suite passed after implementing the migrations, including up, down to zero, up again, catalog checks, constraint behavior, deterministic baseline, and two idempotent development-seed runs.
- Production CLI RED: the focused migrate test initially failed to compile because `parseCommand` did not exist.
- Production CLI GREEN: `go test ./cmd/migrate -run TestParseCommand -count=1` passed after the minimal command-parser extraction; rollback commands remain unavailable.

## Verification

The Colima Docker socket and Testcontainers socket override were supplied only as command-level environment variables and were not stored in repository configuration.

- Focused pinned PostGIS suite: PASS, `14.715s` after the final exact-code-set assertion was added.
- `make check-no-foreign-keys db-test`: PASS; the shell scanner checked all five migration files and the Go migration suite passed in `13.622s`.
- `go tool sqlc generate`: PASS with sqlc `v1.31.1`; a second generation produced the same aggregate SHA-1 (`552e3c1f425784cff7435f11c44c70487e68f34e`).
- `go tool sqlc compile && go build ./cmd/migrate`: PASS.
- `make backend-check`: PASS; race-enabled integration tests passed in `27.274s` and API, Worker, and migrate builds completed.
- `git diff --check`: PASS.
- Trace validation before implementation commit: PASS.

`go tool sqlc generate` requires at least one annotated query for each configured package. Each of the `content`, `platform/outbox`, and `platform/jobs` packages therefore contains a deliberately non-business `SELECT 1::bigint` schema probe. The generated pgx/v5 packages are checked in and generation is deterministic; Task 4 owns the real repository queries.

## Self-review

- `00005` exactly matches every PRD section 29 code across the 27 categorized POI type entries, 10 cuisines, 5 shopping types, 6 experience categories, and 10 facilities. Production migrations contain no translations or POI records.
- The import surface contains only `poi_import_batches`, `poi_import_records`, `poi_import_matches`, and `poi_import_field_changes`; `(batch_id,row_number)`, single accepted match, and single pending field-suggestion invariants are enforced.
- Each migration drops objects in reverse dependency order. The final down migration removes only Travel China schemas and leaves image-owned PostGIS companion extensions intact.
- All generated content/outbox/jobs files are included, and a second generation left them byte-for-byte stable.

Implementation commit subject: `feat(database): add POI schema`, with `Task-ID: poi-backend/03-create-poi-database-schema`.
