# 补全 POI 公开电话与媒体本地化契约

Status: claimed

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

实现及 gates 完成，等待独立修复复审与 controller closure。
