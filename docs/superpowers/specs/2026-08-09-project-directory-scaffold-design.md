# Travel China Project Directory Scaffold Design

Status: approved-design

Date: 2026-08-09

## Goal

Create the complete empty Monorepo directory scaffold defined by the approved project bootstrap specification while intentionally adding no application code, dependency manifests, build configuration, runtime configuration, database migrations, deployment configuration, or scripts.

## Source of truth

The scaffold follows the target Monorepo directory in [`docs/architecture/project-bootstrap.md`](../../architecture/project-bootstrap.md#10-%E7%9B%AE%E6%A0%87-monorepo-%E7%9B%AE%E5%BD%95).

Existing repository documentation and `.scratch/README.md` remain unchanged. If this design and the target directory specification differ, the project bootstrap specification wins.

## Directory scope

Create the empty directory hierarchy for:

- `apps/web` and `apps/admin`, including their route, feature, component, library, public, and test directories.
- `backend/cmd`, `backend/internal`, `backend/gen`, and `backend/tests`, including the approved Go module boundaries.
- `contracts/openapi`.
- `packages/api-client`, `packages/ui`, `packages/config`, and `packages/testing`.
- `db/migrations` and `db/seeds/dev`.
- `deploy/compose`, `deploy/docker`, `deploy/nginx`, and `deploy/environments`.
- `scripts` and `.github/workflows`.
- Stable empty documentation directories already named by the target tree, such as `docs/adr` and `docs/runbooks`.

The existing `.scratch` directory remains an empty work-tracking root apart from its current guide. No fictional active effort is created.

## Git persistence

Git does not track empty directories. Each empty leaf directory therefore receives one zero-content `.gitkeep` file. Parent directories are preserved through their tracked descendants.

`.gitkeep` is only a repository placeholder. It carries no runtime behavior and can be removed from a directory when the first real file is added there.

## Explicit exclusions

This scaffold does not create:

- TypeScript, TSX, JavaScript, Go, SQL, shell, or application source files.
- `package.json`, `pnpm-workspace.yaml`, lockfiles, `turbo.json`, `go.mod`, `go.sum`, or `sqlc.yaml`.
- `next.config.ts`, Dockerfiles, Compose files, Nginx configuration, CI workflows, Makefiles, or generation scripts.
- `.env` files or `.env.example`.
- OpenAPI YAML contracts, migrations, seeds, fixtures, assets, or test implementations.
- A second Go module, `go.work`, Redis, a message broker, Gateway, Kubernetes, or other runtime infrastructure.

## Verification

After creation:

1. Compare the filesystem leaf directories with the approved target tree.
2. Confirm every newly created file is named `.gitkeep`.
3. Confirm every `.gitkeep` file is empty.
4. Confirm no source, manifest, build, deployment, environment, or runtime configuration file was introduced.
5. Review `git status --short` and ensure existing documentation is not modified by the scaffold operation.

## Failure and rollback

Directory creation is additive. If verification finds an incorrect placeholder, remove only the specific newly created `.gitkeep` and its now-empty directory. Existing repository content must not be deleted, reset, or overwritten.
