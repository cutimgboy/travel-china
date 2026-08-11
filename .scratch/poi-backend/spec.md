# POI 后端首条纵向切片实施规格

## 问题

Travel China 已确认 POI 采集导入、正式 POI、不可变发布快照和无外键数据库设计，但仓库当前只有目标目录骨架，尚无可运行 Go API、Worker、OpenAPI 生成链、PostgreSQL migration 或 POI 用例。

## 目标

建立一条可运行、可测试的 POI 后端纵向切片：管理员可创建和编辑六类 POI 草稿、补充翻译/媒体关系、发布或下线；游客只能读取不可变发布快照；管理员可上传样例采集工作簿、审查匹配候选并创建草稿或字段差异建议。

## 范围

- Go API、Worker、配置、健康检查、优雅停机和 PostgreSQL 连接基础。
- Public/Admin/common OpenAPI、Go strict server 代码与 TypeScript fetch 客户端生成。
- `content`、`platform` 首批 schema、Goose migration、sqlc 查询和种子字典。
- 正式 POI、翻译、营业时段、媒体关系、设施关系、大使馆扩展、状态日志和发布版本。
- 版本化 `.xlsx` 采集批次、记录、候选、字段差异、人工决定和异步任务。
- 无数据库外键的一致性协议、孤儿对账、样例工作簿验收和 CI 质量门。

## 非目标

- 不实现 Web/Admin 页面、真实管理员身份体系或真实媒体上传界面。
- 不实现酒店、交通枢纽、路线、票务写入、评论、交易、搜索引擎或真实 AI。
- 不自动地理编码、抓取图片、模糊合并或自动覆盖正式 POI。
- 不引入 Redis、消息 Broker、微服务、独立 Gateway、GORM 或通用 EAV 模型。

## 约束

- 设计与验收以 [`POI 采集导入与正式模型设计`](../../docs/superpowers/specs/2026-08-10-poi-ingestion-and-model-design.md) 为准。
- 全库无外键以 [`ADR-0001`](../../docs/adr/0001-no-database-foreign-keys.md) 为准。
- 架构、技术栈和目录以 [`项目启动规格`](../../docs/architecture/project-bootstrap.md) 与 [`系统架构`](../../docs/architecture/system-architecture.md) 为准。
- 领域词汇以 [`CONTEXT.md`](../../CONTEXT.md) 为准。
- OpenAPI 是唯一 HTTP 契约；`backend/gen/**` 与 `packages/api-client/src/generated/**` 禁止手改。
- 依赖在执行时选择受支持的稳定版并由 `go.mod`、`package.json` 和 lockfile 固定；不在稳定架构文档中写死依赖版本。
- 根 pnpm/Turbo 工作区是 TypeScript 客户端生成的前置条件。当前 `main` 尚未包含它，`codex/ui-component-library` 已包含等价基础；执行时必须选择包含该基础的干净 base，不能在两个 effort 中重复创建同名根文件。
- 管理员鉴权只建立可替换的 `AdminAuthorizer` seam：生产装配默认拒绝，测试注入明确的允许 Adapter；真实身份与 Session 属于后续 identity 纵向切片。

## 验收标准

- **AC-PB-001**：API 和 Worker 从同一 bootstrap 读取并验证配置，使用 context、结构化日志、健康检查和优雅停机；无全局可变资源容器。
- **AC-PB-002**：Public/Admin OpenAPI 可校验，并稳定生成 Go strict server Interface 和 TypeScript fetch 客户端；重新生成后 Git 无漂移。
- **AC-PB-003**：全部 migration 可在临时 PostgreSQL/PostGIS 上执行，且不含 `FOREIGN KEY`、`REFERENCES` 或级联删除；每个引用字段具有索引和应用层完整性测试。
- **AC-PB-004**：六类 POI 使用稳定 UUID 和强类型模型；主类型锁定，缺失引用、已删除引用、停用/跨类型字典和并发版本冲突均被拒绝。
- **AC-PB-005**：管理员 CRUD、翻译、媒体/设施关系、状态日志、软删除、发布和下线可通过生成的 Admin Interface 使用并审计。
- **AC-PB-006**：发布在单事务中校验坐标、媒体、13 语种和类型规则，生成不可变快照并切换指针；公开接口只读当前有效快照。
- **AC-PB-007**：样例工作簿解析出 14 家店铺和 229 条评论引用，完成规定的清洗、映射、异常和跨午夜时间验收，但不创建正式 Review。
- **AC-PB-008**：重复导入和 Worker 重试幂等；匹配记录只能被明确决定，重复采集只产生候选或字段差异，不自动覆盖 POI。
- **AC-PB-009**：无外键孤儿对账覆盖城市、字典、媒体、POI、发布版本、采集和任务引用；正常夹具为零，故意注入异常时可检测并告警。
- **AC-PB-010**：`go test -race ./...`、契约校验、生成漂移、migration、样例验收和构建由一个可重复质量门执行。

## 设计、研究与计划

- [`获批设计`](../../docs/superpowers/specs/2026-08-10-poi-ingestion-and-model-design.md)
- [`POI 领域、契约与审计修复设计`](../../docs/superpowers/specs/2026-08-10-poi-domain-contract-audit-repair-design.md)
- [`POI 领域、契约与审计修复实施计划`](../../docs/superpowers/plans/2026-08-10-poi-domain-contract-audit-repairs.md)
- [`du-rc 参考分析`](du-rc-reference.md)
- [`Go 框架参考分析`](go-framework-reference.md)
- [`实施计划`](../../docs/superpowers/plans/2026-08-10-poi-backend-vertical-slice.md)
