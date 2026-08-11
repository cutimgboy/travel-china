# 修复 POI 审计、营业日期与读取一致性

Status: resolved

Type: bug

Blocked by: 16

## 目标

修复 Task 4 独立复审确认的三个 Important：保存可还原字段变更的完整审计快照、让营业时段有效日期贯穿契约与领域输入、保证多查询 POI 聚合来自同一数据库快照。

## 范围

- 新增可逆 migration，为 `poi_status_log` 增加前后 JSON 和可信客户端 IP。
- 补齐营业时段 `validFrom`、`validUntil` OpenAPI、生成类型、领域校验和持久化。
- 引入显式 POI 审计快照与请求元数据 Provider，并让状态日志、全局审计和 Outbox 同事务。
- 将外部 POI 聚合读取放入只读 `REPEATABLE READ` 事务。

不增加电话字段，不修改媒体 HTTP 契约，不实现 handler、发布或导入流程。

## 验收

- 价格、营业时段、字典和既有媒体关系变更具有确定的完整前后快照；可信 IP 写入两类日志。
- 营业有效日期可创建、更新保留并拒绝反向范围。
- 确定性并发测试证明外部聚合读取不会跨版本拼接。
- migration 可逆，无外键、契约生成、sqlc、PostgreSQL race 和 `backend-check` 全通过。

## Comments

- 2026-08-10：来源为 Task 4 独立复审及 Task 15 已批准设计；不得修改已关闭 Task 4 trace。

## Answer

已交付并独立复审通过：POI 状态日志和全局审计在同一事务保存完整、确定性的前后快照与可信客户端 IP；营业有效日期贯穿契约、领域和 PostgreSQL；对外聚合读取使用只读 `REPEATABLE READ`。五条声明验收命令、无外键检查、trace validation 与 git provenance validation 全部通过。
