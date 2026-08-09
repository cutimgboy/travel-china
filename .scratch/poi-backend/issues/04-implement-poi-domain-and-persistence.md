# 实现 POI 领域与持久化

Status: resolved

Type: feature

Blocked by: 14

## 目标

实现六类 POI 强类型模型、引用校验、乐观锁和 pgx/sqlc Repository，为 HTTP 与采集 Module 提供小而完整的 POI Interface。

## 范围

- POI/翻译/营业时段/媒体/设施/大使馆领域类型和错误。
- 创建、更新、读取、软删除、翻译与关系保存用例。
- 城市、字典、媒体引用的事务锁定和类型适用校验。
- sqlc 查询、Repository Adapter、状态日志、审计和 Outbox 原子写入。

不实现发布快照、HTTP Handler 或 Excel 解析。

## 验收

- 非六类类型、类型变更、跨类型/停用字典、缺失/已删除引用和派生字段写入被稳定错误拒绝。
- 版本冲突返回当前版本且不覆盖数据。
- 关系创建与目标软删除并发时不产生新孤儿。
- 每个成功后台写入同时生成状态日志、审计和必要 Outbox。

## Comments

- 2026-08-10：正式事实使用强类型列和明确关系表，不采用 GORM、EAV 或通用多态关系。

## Answer

已在 `a6370bd03a4ee8e3b9a081bead6e7130ee0d0926` 实现并验证六类 POI 领域 Service、乐观锁 CRUD、完整关系聚合、精确 CNY 分转换、共享 audit/outbox 原子副作用与无外键双向引用锁。ImportTarget 只允许候选查询、读取比较字段和从已审核证据创建新草稿。

后续在 Task 5/8 前必须分别修复两个跨边界缺口：Admin `PoiMedia.altText` 缺少 locale，无法表达 `poi_media_translations`；通用 POI phone 同时缺少 schema、OpenAPI 和 domain 字段，当前 `CandidateSummary.Phone` 无法填充。
