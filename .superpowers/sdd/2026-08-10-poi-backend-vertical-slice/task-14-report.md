# Task 14 report: POI schema review repair

## Outcome

Task 14 repairs the six issues found by the independent Task 3 review without modifying the closed Task 3 trace or adding a sixth migration. Because the project remains an undeployed greenfield rewrite, the fixes update the existing initial migrations.

- `content.pois` now stores `recommended_duration_minutes`, `representative_brands`, `has_dining_area`, `has_parking`, and `duration_minutes` in typed columns aligned with PRD section 12.4 and `contracts/openapi/common.yaml`.
- Row-local checks restrict the fields to their applicable attraction, shopping, or experience category and require positive durations. Brand arrays reject NULL and empty elements; Task 4 remains responsible for OpenAPI string-length and whitespace normalization at input boundaries.
- `poi_opening_periods` uses PostgreSQL 16 `UNIQUE NULLS NOT DISTINCT`, so two undated periods cannot share the same POI/day/order business key.
- `poi_publication_versions` has a reversible trigger that rejects UPDATE and DELETE. The function is explicitly dropped during migration Down, and the existing down-to-zero test proves the `content` schema leaves no residue.
- All 58 production baseline dictionary rows are explicitly inserted as `inactive` and remain untranslated. The five synthetic development fixtures remain active with 13 locales each.
- All three sqlc packages use `omit_unused_structs: true`; regenerated outbox/jobs packages no longer expose any `Content*` types.

## TDD evidence

Before implementation, the real pinned PostGIS regression failed for each database defect:

- the applicable-field round trip failed because `recommended_duration_minutes` did not exist;
- a second `(poi_id,weekday,period_order,NULL)` opening period succeeded;
- publication-version UPDATE and DELETE both succeeded;
- production baseline status was `58/0` total/inactive instead of `58/58`.

The generated-package boundary test also failed by listing 20 exported `Content*` types in each outbox and jobs package. A later focused RED proved shopping brand arrays accepted both NULL and empty elements. Each regression passed after the corresponding minimal migration/configuration change. An intermediate GREEN attempt found that wrapping baseline `VALUES` in `SELECT` inferred UUID literals as text; all five groups now cast `id::uuid` explicitly.

## Final verification

Colima/Testcontainers socket values and the reachable Go proxy were supplied only as command-level environment variables and were not stored in the repository.

- `cd backend && go test ./tests/integration -run TestMigrations`: PASS, `14.462s`.
- `cd backend && go tool sqlc generate && go tool sqlc compile && go test ./tests/integration -run TestSQLCGeneratedPackageBoundaries`: PASS, boundary test `1.426s`.
- Second sqlc generation was byte-stable with aggregate SHA-1 `c5ca56bd74548e8c7fec204c599cc31ac703ce06`.
- `make check-no-foreign-keys db-test backend-check`: PASS; ordinary migration suite `13.899s`, race integration `26.705s`, and API/Worker/migrate builds completed.
- `git diff --check`, pre-commit trace validation, and Task 3 task/result immutability checks: PASS.

## Trace correction

The immutable Task 3 result incorrectly named `.scratch/poi-backend/issues/04-implement-poi-persistence.md`. The correct downstream ticket is `.scratch/poi-backend/issues/04-implement-poi-domain-and-persistence.md`. Task 14 records this correction and changes Task 4's dependency to Task 14; it does not rewrite Task 3 history.

Implementation commit subject: `fix(database): repair POI schema review`, with `Task-ID: poi-backend/14-repair-poi-schema-review`.
