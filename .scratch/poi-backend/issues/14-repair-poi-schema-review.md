# 修复 POI Schema 审查问题

Status: resolved

Type: bug

Blocked by: 03

## 目标

修复 Task 3 独立审查确认的 POI 类型字段、营业时段唯一性、发布版本不可变性、baseline 可发布状态和 sqlc 包边界缺口，同时保持已关闭 Task 3 trace 不变。

## 范围

- 在尚未部署的 greenfield 初始 migration 中补齐景点、商城和体验强类型字段及类型适用约束。
- 让无生效起始日期的营业时段也遵守业务唯一键。
- 在数据库层拒绝发布版本 UPDATE/DELETE。
- 将全部 58 个生产 baseline 字典项显式设为 inactive，开发合成夹具保持 active。
- 启用 sqlc unused struct 裁剪并重新生成三套 pgx/v5 package，避免 platform 包暴露 content models。
- 增加真实 PostGIS 行为回归并勘误 Task 3 result 中错误的 Task 4 sourceRef。

不修改 `.trace/poi-backend/03-create-poi-database-schema/task.json` 或 `result.json`，不新增第六个 migration，不实现 Task 4 Repository 或业务用例。

## 验收

- 正确主类型可保存新增字段；错误主类型、非正时长和重复 NULL `valid_from` 被数据库约束拒绝。
- `poi_publication_versions` 的 UPDATE 与 DELETE 都被数据库拒绝，migration down 仍可逆。
- 生产 baseline 58 项全部 inactive 且无翻译；开发合成 fixture 仍 active 且各具 13 语种。
- sqlc generate/compile 稳定，outbox/jobs 生成包不再导出 content models。
- pinned PostGIS、无外键双门、backend race/build 和 diff check 全部通过。

## Comments

- 2026-08-10：独立审查 verdict 为 CHANGES_REQUESTED；已关闭 Task 3 trace 作为不可变历史，仅由本票据和新 trace 承接修复。

## Answer

已补齐 POI 类型强类型字段与适用约束、NULL-aware 营业时段唯一键、publication append-only trigger、58 项 inactive production baseline 和 sqlc unused-model 裁剪。真实 PostGIS、生成边界、无外键、race/build 门均通过；Task 3 trace 保持字节不变，正确 Task 4 ticket 为 `04-implement-poi-domain-and-persistence.md`。
