# Travel China

Travel China（旅迹中国）是面向全球入境休闲游客的多语言中国旅行决策与服务平台。

本仓库是正式产品的 greenfield 全量重写。当前阶段先建立产品、领域和架构文档环境，不继承旧 React/Vite 原型的运行时代码。

## Start here

- [Documentation index](docs/README.md)
- [Project bootstrap specification](docs/architecture/project-bootstrap.md)
- [Product requirements](docs/product/product-requirements.md)
- [System architecture](docs/architecture/system-architecture.md)
- [Domain glossary](CONTEXT.md)

当前仓库包含独立 Next.js Web/Admin 应用、Go API/Worker、PostgreSQL/PostGIS migrations 与版本化 OpenAPI 合同。开始实施前，先阅读根目录 [`AGENTS.md`](AGENTS.md) 和上述稳定文档，并在 `.scratch/` 建立对应 effort 规格与 tickets。

## Development

- `make frontend-check` runs the existing frontend quality gate.
- `make backend-check` runs the non-mutating backend contract, generation-drift, database, format, vet, race-test, and build gate.
- `make backend-up` starts the pinned local PostGIS and MinIO services.
- [POI backend local runbook](docs/runbooks/poi-backend-local.md) documents migration, seed, API/Worker startup, private-sample opt-in verification, diagnosis, and scoped reset.
