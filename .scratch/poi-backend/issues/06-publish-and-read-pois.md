# 实现发布与 Public POI 读取

Status: resolved

Type: feature

Blocked by: resolved 02, 04, 11, 12, 17, 18

## 目标

在一个事务中校验并生成不可变 POI 发布快照，提供发布/下线 Admin 端点和只读发布快照的 Public 列表/详情。

## 范围

- 13 语种、坐标、媒体权利、字典、类型扩展和状态发布校验。
- 发布序号、`schema_version`、快照、当前指针、审计和 Outbox。
- Public locale/城市/主类型/地理范围列表与详情。
- 下线立即排除公开读并写入幂等传播事件；搜索/CDN 消费器不在本切片中实现。

不实现独立搜索引擎、CDN 或 Next.js 页面。

## 验收

- 草稿字段不完整时不能发布，既有在线快照仍可读取。
- 同一对象并发发布只有一个版本成功切换。
- 公开查询不读取工作草稿、采集记录或软删除对象。
- locale 返回目标语种，异常回退英语时产生可观测事件但不替代发布完整度。

## Comments

- 2026-08-10：`status=online` 表示存在有效当前快照，不要求正在编辑的工作数据始终完整。

## Answer

已交付并通过独立 spec 与 quality 复审：发布和下线在单事务中追加不可变版本、切换公开指针并写状态、审计与 Outbox；持久化全局幂等绑定支持精确重放和并发冲突。Public list/detail 只读取在线且未删除对象的当前发布快照，完整实现 locale、城市、类型、菜系、设施、PostGIS 半径和 typed cursor。发布政策覆盖 13 语种、公开媒体、字典、坐标及 Embassy 公开联系方式；历史损坏快照通过 typed metadata 与统一 SnapshotV1 校验阻断，locale 异常仅整包回退英语并可观测。OpenAPI、Go/sqlc/TypeScript 生成物、9 个无外键 migration、真实 PostGIS/HTTP、race、构建和漂移质量门全部通过。
