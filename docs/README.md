# Travel China Documentation

This directory contains the stable product and architecture sources used to build Travel China. Codex and engineers should begin with this index.

## Start a new implementation effort

1. Read [`CONTEXT.md`](../CONTEXT.md).
2. Read the [project bootstrap specification](architecture/project-bootstrap.md).
3. Read the relevant section of the [product requirements](product/product-requirements.md).
4. Read the [system architecture](architecture/system-architecture.md) when changing modules, data, deployment, security, or infrastructure.
5. Create the effort specification and tickets under `.scratch/` using the [issue tracker conventions](agents/issue-tracker.md).

## Stable documents

| Document | Purpose | Ownership |
|---|---|---|
| [Product requirements](product/product-requirements.md) | Complete product scope, V1 fields, flows, dictionaries, non-functional requirements, and acceptance | Product facts |
| [Project bootstrap specification](architecture/project-bootstrap.md) | Single launch entry combining V1 scope, architecture, target directory, rewrite rules, and delivery stages | Latest startup decisions |
| [System architecture](architecture/system-architecture.md) | Detailed frontend, backend, data, deployment, security, testing, and scaling design | Technical design |
| [`CONTEXT.md`](../CONTEXT.md) | Canonical definitions of POI, 酒店, 交通枢纽, and 探索分类 | Domain language |
| [POI backend local runbook](runbooks/poi-backend-local.md) | Local PostGIS/MinIO startup, migration, seed, API/Worker execution, verification, and scoped reset | Operations |
| [Admin IAM runbook](runbooks/admin-iam.md) | Admin security configuration, bootstrap, Session/token operations, drift/reconciliation, rate limiting, rotation, and rollback | Operations |

The complete target Monorepo tree is in [Project bootstrap specification — Target Monorepo directory](architecture/project-bootstrap.md#10-目标-monorepo-目录). The architecture rationale and module rules are in [System architecture — Application and deployment boundaries](architecture/system-architecture.md#4-应用和部署边界).

## Agent conventions

| Document | Purpose |
|---|---|
| [Issue tracker](agents/issue-tracker.md) | Local Markdown effort, specification, map, and ticket layout |
| [Triage labels](agents/triage-labels.md) | Priority and work-type vocabulary |
| [Domain documentation](agents/domain.md) | Single-context glossary and ADR layout |
| [代码改动追踪](agents/change-trace.md) | 人类工作项、机器 JSON、Git 提交与上下文压缩的协作约定 |

## Plans and decisions

- `docs/superpowers/plans/` contains reviewed implementation plans.
- `docs/superpowers/specs/` contains approved design specifications, including the [DataTable visual refinement](superpowers/specs/2026-08-10-data-table-visual-refinement-design.md).
- [POI 采集导入与正式模型设计](superpowers/specs/2026-08-10-poi-ingestion-and-model-design.md) records the approved identity, import, matching, publication, contract, and acceptance design for the first backend POI slice.
- [POI 领域、契约与审计修复设计](superpowers/specs/2026-08-10-poi-domain-contract-audit-repair-design.md) records the reviewed repair boundary for POI contact data, localized media metadata, opening-period validity, audit snapshots, and aggregate read consistency.
- [Admin POI 首期纵向切片设计](superpowers/specs/2026-08-11-admin-poi-first-slice-design.md) records the approved visual-equivalence, component-library, gateway, editor, preview, error-handling, and validation boundaries for the first production Admin slice.
- [Web POI 首期纵向切片设计](superpowers/specs/2026-08-11-web-poi-first-slice-design.md) records the approved public read model, locale, canonical URL, deep Web Module, page, error-handling, caching, and validation boundaries for the first production Web slice.
- [Admin IAM 与可管理 RBAC 设计](superpowers/specs/2026-08-12-admin-iam-and-rbac-design.md) records the approved administrator account, password, PostgreSQL Session, invitation/reset, code-defined permission, data-defined role, multi-role assignment, security, contract, and validation boundaries.
- [ADR-0001：数据库不使用外键约束](adr/0001-no-database-foreign-keys.md) records the application-managed reference-integrity rule shared by all schemas.
- [ADR-0002：代码定义权限、数据定义角色](adr/0002-code-defined-permissions-data-defined-roles.md) records the RBAC ownership seam, protected system-administrator semantics, and delegation rule.
- `docs/adr/` is created only when a hard-to-reverse, surprising trade-off requires a decision record.
- `.scratch/` contains active implementation specs and issues, not permanent product truth.

## Source precedence

When documents appear to conflict:

1. Latest explicit user decision captured in the project bootstrap specification.
2. Canonical terminology in `CONTEXT.md`.
3. Functional and field-level requirements in the product requirements document.
4. System architecture for implementation choices.
5. Active effort specifications for their explicitly scoped implementation.
6. Prototype visuals and interactions as non-authoritative reference.
