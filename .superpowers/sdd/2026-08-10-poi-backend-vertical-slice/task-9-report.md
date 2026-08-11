# Task 9 implementation report

Status: in-progress (implementation only; trace closure remains pending controller review)

## TDD log

### Jobs runner and registry

- RED: `cd backend && go test ./internal/platform/jobs -count=1`
- Observed: exit 1; the tests failed to compile because the required production API (`Job`, `Handler`, `Runner`, `NewRegistry`) did not exist.
- Breaks covered: duplicate registration replacing a handler; completion without lease-owner CAS; off-by-one exponential backoff; permanent/unknown jobs not becoming dead; leaked panic; polling after cancellation.
- GREEN: `cd backend && go test ./internal/platform/jobs -count=1` exited 0.

### Outbox handoff and registry

- RED: `cd backend && go test ./internal/platform/outbox -count=1`
- Observed: exit 1; the tests failed to compile because `Event`, `Registry`, `Mapper`, `jobs.Spec`, and dispatcher production APIs did not exist.
- Breaks covered: duplicate mappers; duplicate business jobs; falsely dispatched publication events; loss of a mapping-failed event.
- GREEN: `cd backend && go test ./internal/platform/jobs ./internal/platform/outbox -count=1` exited 0 for both packages.

### PostgreSQL Job claiming and lease CAS

- RED: `cd backend && go test ./internal/platform/jobs/postgres -run 'TestTwoWorkers|TestExpiredLease|TestDeadJob' -count=1`
- Observed: exit 1; `NewStore` was undefined, proving no PostgreSQL Job store implemented the tested behavior.
- Breaks covered: missing `SKIP LOCKED` concurrency, early/expired lease handling, stale owner completion, dead transition, and manual replay.
- GREEN: with Colima's Docker host/socket explicitly configured, `cd backend && go test ./internal/platform/jobs/postgres -run TestStorePostgresBehavior -count=1` exited 0. The three isolated cases share one migrated PostGIS container.
- Environment note: the first container start failed because Testcontainers did not infer the Colima socket; `DOCKER_HOST=unix:///Users/zhengwei/.colima/default/docker.sock TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE=/var/run/docker.sock` is required in this local shell.

### PostgreSQL Outbox handoff

- RED: `cd backend && go test ./internal/platform/outbox/postgres -run TestTwoDispatchersAtomicallyDeduplicateHandoff -count=1`
- Observed: exit 1; `NewStore` was undefined.
- Breaks covered: missing concurrent `SKIP LOCKED` handoff, non-atomic Job insertion/dispatched marker, dedupe conflict creating two Jobs, and unregistered publication consumption.
- GREEN: with the Colima Docker environment above, `cd backend && go test ./internal/platform/outbox/postgres -run TestTwoDispatchersAtomicallyDeduplicateHandoff -count=1` exited 0.

### Focused platform gate

- `cd backend && DOCKER_HOST=unix:///Users/zhengwei/.colima/default/docker.sock TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE=/var/run/docker.sock go test -race -p=1 ./internal/platform/jobs/... ./internal/platform/outbox/... -count=1` exited 0.
- The PostgreSQL Job suite additionally proves two workers competing for one row produce one owner, a locked first row is skipped without waiting, and a crashed attempt is reclaimed only after lease expiry.
