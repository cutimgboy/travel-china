# 实现采集复核与应用

Status: resolved

Type: feature

Blocked by: 03, 04, 07

## 目标

持久化采集批次与记录，生成可解释候选，允许管理员明确创建草稿、关联现有 POI 或忽略，并对重复采集生成字段差异建议。

## 范围

- 私有对象存储 Interface 与 S3 兼容 Adapter。
- 批次、记录、候选、决定、字段差异和状态机 Repository/用例。
- 城市 + 规范化名称主匹配，电话/地址/坐标辅助；只生成候选，不模糊自动合并。
- 采集 Admin Handler、幂等上传、版本冲突和逐记录应用。

不自动覆盖 POI、不自动补坐标/图片、不导入外部评分或评论。

## 验收

- 同文件和解析器版本重复上传返回同一批次，显式新解析器重放创建关联批次。
- 未解决/无效/版本冲突记录不能应用，每个已解决记录至多一个最终决定。
- 创建草稿只使用已核验字段；关联现有对象只产生字段差异建议。
- 采集 Module 只能调用 POI Interface，不能直接写正式 POI 表。

## Comments

- 2026-08-10：爬虫 UUID 仅保留为批次证据；店名是主信号而不是正式唯一键。
- 2026-08-11：用户确认扩展既有 POI ImportTarget：以 importRecordID 提供持久幂等的 create_draft 身份，并补齐 link_existing 所需的已核验 ComparableFields；不新增 migration。

## Answer

已交付私有幂等上传、批次/记录/候选持久化、可解释匹配、Admin 复核接口和仅经 `poi.ImportTarget` 的 create/link/ignore 应用流程。人工决定采用短事务持久 claim、无连接占用的 POI 调用和原子 finalize；独立复审确认 pool-starvation Important 已关闭且无新增 Critical/Important。完整 race、生成漂移、依赖、sqlc、trace 与 diff 检查均通过；Task 09 已依赖就绪但未启动。
