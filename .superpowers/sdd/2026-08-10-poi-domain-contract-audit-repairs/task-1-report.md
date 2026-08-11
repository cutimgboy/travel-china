# Task 17 implementation report

Status: DONE

## Commits

- Trace claim: `712ec06f6be4b9d16f90ea6c46c3a5901b0c1fbb`
- Implementation: `cbc857c3fd834db5090429a03b0cc81c72ae5090`
- Evidence record: `00c45ed7080acdb371212473b5ea733286d56097`
- Open-trace state: `6c743620a866e1f9b073bfbe9f971056283155bb`
- PostgreSQL proof tests: `c27431338b9e262fe651d09c377e0adafd9f7789`
- Fix round 1 complete snapshot: `a44fb0197d80baf7f9c4e5e9d75aec1f0ae57baf`
- Fix round 2 canonical date/time and SQL inet assertion: `77246ab70c10b273cc3e3432d2dfd89244b8c35a`
- Trace evidence updates committed: `81861e116cc0924da5d76924835dbee72a957b2d`, `7723a32686f017843bc4e2d86a49a586ff44e9c2`, `4803c3fa7807d1559979587ca4519b22376003bc`, and `943fec63ce01ce0b0b5c0e5e8b03f6f6bbdfa9ce`.
- Fix round 3 lifecycle coverage: `a689a55d30901992e7cd5048881decde8e8a64cf` asserts create/update/delete status and global audit snapshots plus exact request IP propagation.
- Fix round 3 completeness iterations: `dfd6aeff492ba6e2487b35e829fb6e09e437d0c3` introduced the full aggregate fixture; `2528867d89d20b2473b84c12112aff25c1984c4b` compared canonical outputs but did not independently pin every JSON key.
- Fix round 3 independent golden: `f313e2e46f607c735c5c1fc3d15b0f744f66e821` assigns observable values to every top-level and nested audit field, permutes every owned collection and every media translation collection, and compares the canonical bytes against a static full JSON golden.

## RED / GREEN evidence

- Migration RED: `cd backend && DOCKER_HOST=unix:///Users/zhengwei/.colima/default/docker.sock TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE=/var/run/docker.sock go test ./tests/integration -run TestMigrations -count=1` failed with `Goose version = 5, want 6`.
- Migration GREEN: the same command passed after `00006_poi_audit_snapshots.sql`.
- Contract RED: `cd backend && go test ./tests/contract -run TestPoiOpeningPeriodsExposeCalendarValidity -count=1` failed because `validFrom` was absent.
- Contract GREEN: `make api-generate`, `cd backend && go test ./tests/contract -count=1`, `make api-check`, and `pnpm --filter @travel-china/api-client typecheck` passed with Node v26.5.1 on PATH.
- Domain RED: `cd backend && go test ./internal/content/poi -run 'TestCreateDraftRejectsInvalidOpeningPeriods|Test.*Opening.*Valid' -count=1` failed to compile because `OpeningPeriodInput` lacked `ValidFrom`/`ValidUntil`.
- Domain GREEN: `cd backend && go test ./internal/content/poi -count=1` passed after date validation and cloning.
- Adapter GREEN: `cd backend && DOCKER_HOST=unix:///Users/zhengwei/.colima/default/docker.sock TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE=/var/run/docker.sock go test -race ./internal/content/poi ./internal/content/postgres` passed.
- Snapshot proof RED: parent `cbc857c^` implemented `GetPOI` as `getPOIAggregate(ctx, r.queries, id)`, so each aggregate query ran independently and the new root-query barrier would permit a committed version-two relation read after a version-one root read. The current test is GREEN under `REPEATABLE READ`: `go test ./internal/content/postgres -run TestGetPOIUsesOneDatabaseSnapshot -count=1` passed with the tracer barrier, no sleeps.
- PostgreSQL audit/date GREEN: `go test ./internal/content/postgres -run TestPOIRepositoryPersistsAuditSnapshotsDatesAndRollback -count=1` passed. It decodes both logs, validates price/date/dictionary/media/IP, and proves rollback using a BEFORE INSERT audit trigger.
- Fix round 1 RED/GREEN: the former map snapshot omitted governance and mutable POI fields. The replacement private DTO has explicit tags and covers core, derived, category-specific, governance, relation, media crop, facility and embassy state; `go test ./internal/content/poi` and the focused PostgreSQL audit/snapshot command passed.
- Fix round 2 GREEN: canonical audit opening clocks now encode `HH:MM:SS`; validity dates encode `YYYY-MM-DD` or null. Focused PostgreSQL tests use SQL `inet` equality, not textual-prefix matching.
- Fix round 3 GREEN: `cd backend && go test ./internal/content/poi -count=1` passed with lifecycle assertions and the independent complete snapshot golden; removing a DTO field, changing a key, or changing collection canonicalization now changes the expected bytes and fails the test.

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

- None. PostgreSQL SQL `inet` equality is verified directly.

## Independent review

- Fix round 3 approved all remaining findings: exhaustive independent snapshot golden, six-log lifecycle/IP matrix, canonical date/time, trace provenance and report accuracy.
- No Critical, Important or Minor breakage remained before controller closure.
