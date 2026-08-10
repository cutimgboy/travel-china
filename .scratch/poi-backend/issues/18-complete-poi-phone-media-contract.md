# 补全 POI 公开电话与媒体本地化契约

Status: resolved

Type: bug

Blocked by: 17

## 目标

补全通用 POI 单一公开主要电话及规范化匹配值，并让媒体标题和替代文本在 OpenAPI 中显式按 locale 表达。

## 范围

- 新增可逆 migration，为 `pois` 增加 `phone`、`phone_normalized`、配对约束和非唯一索引。
- 增加电话 OpenAPI、领域校验、导入 seam、Repository round-trip、候选查询和审计快照。
- 把 `PoiMedia.altText` 替换为 locale 化 `PoiMediaTranslation[]`，补齐裁剪焦点并重新生成 Go/TypeScript。

不建立 `poi_contacts` 表，不支持多个电话，不实现 handler、发布或自动匹配评分。

## 验收

- 电话创建、更新、清除、读取、E.164 规范化、审计和候选查询 round-trip；共享总机合法。
- Admin/Public 详情公开 `phone`，但不公开或接受 `phoneNormalized`。
- 媒体多 locale 标题/替代文本生成类型正确，重复 locale 被拒绝，不存在默认 locale 映射。
- migration 可逆，无外键、契约生成、sqlc、PostgreSQL race 和 `backend-check` 全通过。

## Comments

- 2026-08-10：用户确认 V1 只保留一个主要电话并作为公开联系方式。

## Answer

已交付并独立复审通过：通用 POI 单一公开主要电话支持创建、完整替换更新、显式清除、审计、候选匹配和 PostgreSQL round-trip；私有规范值为非唯一 E.164 键。Admin 更新通过生成的 Nullable 类型区分省略、null 和 value；媒体标题/替代文本显式按 locale 存储并保留 crop，不推断默认语言。六条声明验收命令、无外键、生成漂移、trace 与 git provenance 校验全部通过。
