# 建立 POI 数据库 Schema

Status: resolved

Type: data

Blocked by: 01

## 目标

用 Goose migration 建立 POI、字典、发布、采集、审计、Outbox/Jobs 和最小支持对象，并落实全库无外键规则。

## 范围

- `content`、`platform` schema、PostGIS/pg_trgm 扩展。
- 城市、媒体元数据、POI 正式表组、字典、采集表组和任务表。
- 初始字典/深圳城市测试种子、sqlc 配置和无外键静态门。

不实现 Repository 或业务用例。

## 验收

- 空 PostgreSQL/PostGIS 可执行 up → down → up 演练。
- migration 不含外键、`REFERENCES` 或级联删除。
- 主键、非空、唯一、检查、引用索引、GiST、部分唯一和软删除约束符合设计。
- 六个主类型在 `CHECK`/OpenAPI 中固定；类型、菜系、购物、体验和设施字典代码可重复 seed 且无重复。

## Comments

- 2026-08-10：全库无外键是明确约束；JSONB 仅用于采集证据、字段差异、审计和发布快照。

## Answer

已交付五个可逆 Goose migration、完整 PRD 第 29 节字典 baseline、幂等合成开发 seed、三套 sqlc pgx/v5 生成包及 Go/shell 双无外键门。Pinned PostGIS up-down-up、精确 schema/约束/索引/seed 断言、sqlc 重复生成与 backend race/build 门全部通过；生产 migrate CLI 继续只允许 `up`、`status`、`version`。
