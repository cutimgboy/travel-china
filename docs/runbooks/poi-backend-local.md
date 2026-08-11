# POI backend local runbook

This runbook starts the greenfield Go API/Worker with disposable local PostGIS and MinIO infrastructure. The Compose credentials are development-only defaults; deployed environments must inject their own secrets.

## Prerequisites

- Docker with Compose v2
- the Go version declared by `backend/go.mod`
- Node.js 22 and the pnpm version declared by `package.json`
- `curl`; `psql` is not required because seed loading runs inside the PostGIS container

## Start infrastructure and configure the shell

From the repository root:

```bash
cp .env.example .env
set -a
source .env
set +a
make backend-up
```

`backend-up` waits for PostGIS and MinIO health checks, then idempotently creates the private `S3_BUCKET`. The only persistent resources are the explicitly named `travel_china_postgis_data` and `travel_china_minio_data` volumes.

## Migrate and seed

Run migrations from the Go module so `MIGRATION_DIR=../db/migrations` resolves correctly:

```bash
cd backend
go run ./cmd/migrate up
go run ./cmd/migrate status
cd ..
docker compose -f deploy/compose/backend.yaml exec -T postgis \
  psql -U "${POSTGRES_USER:-travel}" -d "${POSTGRES_DB:-travel_china}" \
  < db/seeds/dev/00001_shenzhen_and_media.sql
```

The development seed is idempotent and contains only synthetic city, dictionary, and media references.

## Run API and Worker

Keep the exported `.env` values in both terminals:

```bash
cd backend && go run ./cmd/api
```

```bash
cd backend && go run ./cmd/worker
```

Check API liveness/readiness on its internal listener and Worker health, readiness, and metrics on its separate internal listener:

```bash
curl --fail http://127.0.0.1:8081/healthz
curl --fail http://127.0.0.1:8081/readyz
curl --fail http://127.0.0.1:8082/healthz
curl --fail http://127.0.0.1:8082/readyz
curl --fail http://127.0.0.1:8082/metrics
```

Worker metrics expose bounded job kind/outcome/error-code labels, job duration, and five-minute durable maintenance snapshots. `travel_china_worker_outbox_undispatched` maps Outbox event kinds. Import operations map as follows:

| Metric | Durable source and bounded labels |
| --- | --- |
| `travel_china_worker_import_batches` | Batch totals by the six batch statuses, plus `unknown` |
| `travel_china_worker_import_records` | Record totals by the six review statuses, plus `unknown` |
| `travel_china_worker_import_quality_issues` | Seven parser quality codes, plus `unknown` |
| `travel_china_worker_import_flow` | `candidates`, `accepted`, `created_drafts`, `ignored`, and `field_suggestions` |
| `travel_china_worker_import_oldest_pending_seconds` | Age of the oldest non-terminal batch |
| `travel_china_worker_import_failures` | `claim`, `object_open`, `object_read`, `file_validation`, `timezone_validation`, `version_validation`, `match_target`, `match_generation`, `commit`, or `unknown` |

The snapshot is one PostgreSQL statement per maintenance round. A database read failure fails that round instead of presenting stale values as fresh. Job IDs, batch IDs, source fields, raw errors, database URLs, and operator identities are excluded from metric labels.

To manually replay one durable Job after it reaches `dead`, use its exact UUID and explicit operator identity/reason. The command refuses jobs in every other state and never falls back to the API/Worker `DATABASE_URL`:

```bash
cd backend
JOBCTL_DATABASE_URL='postgres://travel_jobctl:...@db/travel_china?sslmode=require' \
  go run ./cmd/jobctl replay 00000000-0000-0000-0000-000000000001 \
  --operator-id 10000000-0000-4000-8000-000000000001 \
  --operator-name 'Li Wei' \
  --reason 'verified transient object-store outage'
```

Replay and its `platform.job.replayed` audit row commit in the same transaction; if audit insertion fails, the Job remains `dead`. The command's normal output contains only the replayed Job ID. In deployed environments, provision a dedicated login rather than an Admin/API/Worker role; its database grants need only:

```sql
GRANT CONNECT ON DATABASE travel_china TO travel_jobctl;
GRANT USAGE ON SCHEMA platform TO travel_jobctl;
GRANT SELECT, UPDATE ON platform.jobs TO travel_jobctl;
GRANT INSERT ON platform.audit_log TO travel_jobctl;
```

Do not grant `travel_jobctl` access to content tables, migrations, schema creation, role administration, or destructive Job operations.

The current production bootstrap deliberately mounts the Admin API with deny-all authorization until identity integration is configured. The automated end-to-end test injects its explicit test authorizer; local infrastructure does not weaken that default.

## Verify

The complete non-mutating backend gate uses only synthetic fixtures:

```bash
make backend-check
```

To inspect a private workbook locally, opt in with an absolute path. The script prints aggregate counts only and never prints the path, shop names, comments, or source fields:

```bash
POI_IMPORT_SAMPLE_PATH=/absolute/path/to/private.xlsx ./scripts/verify-poi-sample.sh
```

Private workbooks must remain outside the repository and must never be copied into CI, Compose, Git, logs, or artifacts.

## Stop or reset

Stop containers while keeping the two named data volumes:

```bash
make backend-down
```

Reset only this Compose project's explicitly named local volumes:

```bash
make backend-reset
```

`backend-reset` permanently removes `travel_china_postgis_data` and `travel_china_minio_data`; it does not target other Docker volumes.

## Common failures

- `connection refused` on 5432 or 9000: run `docker compose -f deploy/compose/backend.yaml ps` and inspect the failing service's health/logs.
- MinIO authorization errors: ensure the shell's `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, and `S3_BUCKET` match the values used by Compose, then rerun `make backend-up`.
- `no such table` or schema errors: rerun `go run ./cmd/migrate status` and `go run ./cmd/migrate up` from `backend/`.
- Testcontainers cannot find Colima: export `DOCKER_HOST=unix://$HOME/.colima/default/docker.sock` and `TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE=/var/run/docker.sock` for the test command.
- Port collision: override `POSTGRES_PORT`, `MINIO_PORT`, or `MINIO_CONSOLE_PORT` before `make backend-up` and update `DATABASE_URL`/`S3_ENDPOINT` accordingly.
