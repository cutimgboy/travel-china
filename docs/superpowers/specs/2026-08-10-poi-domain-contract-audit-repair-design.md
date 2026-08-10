# POI 领域、契约与审计修复设计

状态：设计内容已确认，等待书面复核

日期：2026-08-10

## 1. 背景

POI 领域与 PostgreSQL Repository 的首轮实现已经完成，但独立复审确认三个必须在下游 HTTP、发布和导入工作之前修复的问题：审计只保存版本号而不能还原字段变更，营业时段输入不能表达数据库已有的有效日期范围，对外聚合读取可能跨多个 PostgreSQL 快照拼接数据。

Task 4 同时记录了两个跨层缺口：正式 POI 没有通用联系电话，导致导入匹配无法使用电话；Admin OpenAPI 的媒体替代文本没有 locale，不能表达既有的 `poi_media_translations` 模型。已关闭 Task 2、3、4 的 trace 是不可变历史，后续修复必须使用新 ticket 和 trace。

本设计服从以下稳定来源：

- [`POI 采集导入与正式模型设计`](2026-08-10-poi-ingestion-and-model-design.md)
- [`产品需求`](../../product/product-requirements.md)
- [`系统架构`](../../architecture/system-architecture.md)
- [`ADR-0001：数据库不使用外键`](../../adr/0001-no-database-foreign-keys.md)
- [Task 4 结果](../../../.trace/poi-backend/04-implement-poi-domain-and-persistence/result.json)

## 2. 决策摘要

1. V1 的通用 POI 只保存一个主要电话，并作为公开 POI 详情中的联系方式。
2. `content.pois` 同时保存经管理员确认的展示电话和后端生成的 E.164 规范值；规范值不属于 HTTP 输入或输出。
3. 电话不是唯一键。多个分店可以共用总机，规范电话只作为候选匹配信号和查询索引。
4. 媒体标题和替代文本按媒体关系与 locale 保存；删除无 locale 的单值 `altText` 契约。
5. 营业时段输入和 HTTP 契约补齐可选的有效起止日历日期。
6. POI 状态日志和全局审计保存带版本的完整前后聚合快照；可信客户端 IP 由服务器上下文提供。
7. 对外聚合读取使用只读 `REPEATABLE READ` 事务，禁止返回跨版本拼接的 POI。
8. 使用新的可逆增量 migration，不修改已经提交的历史 migration。
9. Task 4 复审问题和跨层契约补全拆成两个独立 repair tickets，实现和复审分别闭环。

## 3. 范围与非目标

### 3.1 范围

- 通用 POI 主要电话的数据库列、领域值、Admin 写契约、Admin/Public 详情读契约和候选查询。
- 媒体关系的 locale 化标题与替代文本契约，以及 Go/TypeScript 生成结果。
- 营业时段有效日期的 OpenAPI、领域校验和持久化 round-trip。
- POI 状态日志和全局审计的完整前后快照与客户端 IP。
- 聚合读取的一致性事务边界。
- migration、错误语义、回归测试和下游任务依赖。

### 3.2 非目标

- 不建立多个电话、电话类型、邮箱、社交账号或通用 `poi_contacts` 表。
- 不实现真实媒体上传、发布快照、Admin handler 或完整导入匹配算法。
- 不把爬虫原始电话直接写入正式 POI。
- 不把电话设为全局唯一键，也不自动合并候选 POI。
- 不修改大使馆扩展已有的主要电话和紧急电话语义。
- 不重写已关闭 Task 2、3、4 的 task/result trace。

## 4. 电话模型

### 4.1 数据库

`content.pois` 新增两个可空列：

- `phone text`：管理员核验后的公开展示值。
- `phone_normalized text`：后端从 `phone` 生成的 E.164 规范值。

数据库约束要求两列同时为空或同时有值。`phone_normalized` 使用部分 B-tree 索引支持精确候选匹配，不增加唯一约束。POI Service 不根据城市隐式猜测国际区号；正式保存的电话必须包含国家呼叫代码。导入区域可以在自己的规范化阶段结合城市和国家生成建议，但管理员仍需确认后才能写入正式 POI。

展示值允许合法的国际展示分隔符；后端校验后生成形如 `+8675512345678` 的规范值。客户端不能提交、覆盖或读取 `phone_normalized`。

### 4.2 领域与 HTTP

- `CreateDraft` 和完整聚合 `UpdateDraft` 增加可空 `Phone`。
- `POI`、`CandidateSummary` 和 `ComparableFields` 保存或返回已核验电话；候选逻辑使用规范值比较。
- Admin 创建请求增加可选 `phone`。
- Admin 更新请求的 `phone` 可省略或显式为 `null`：省略由 handler merge 为当前值，`null` 表示清除。
- Admin 与 Public 的 POI 详情返回可选 `phone`；列表摘要不携带电话。
- 电话校验失败返回稳定的 `phone` 字段错误，不进入 Repository。

## 5. 媒体本地化契约

`PoiMedia` 使用以下结构：

```text
PoiMedia
  mediaAssetId
  purpose
  sortOrder
  cropFocusX?
  cropFocusY?
  translations[]
    locale
    title?
    altText
```

`PoiMediaTranslation.locale` 使用项目固定的 13 个 locale；`altText` 必填、非空且长度不超过 500 字符，`title` 可选。同一媒体关系内 locale 不能重复。草稿允许 `translations` 为空或未覆盖全部语言；发布用主媒体必须覆盖 13 个 locale，由发布用例校验。

OpenAPI 删除原先无 locale 的 `PoiMedia.altText`，新增明确的 `PoiMediaTranslation`。Go server 类型和 TypeScript 客户端只允许由 OpenAPI 重新生成，禁止手改生成目录。现有领域 `MediaTranslationInput`、`MediaTranslation` 和 `poi_media_translations` 继续作为实现基线，不把替代文本映射到任意默认语言。

## 6. 营业时段有效日期

`PoiOpeningPeriod` 增加可选 `validFrom` 和 `validUntil`，HTTP 表示使用 ISO `YYYY-MM-DD` 日历日期，不承载时区。领域 `OpeningPeriodInput` 同步增加两个可空日期，创建、更新和导入草稿映射不得丢失它们。

两者都有值时必须满足 `validUntil >= validFrom`。只有一个边界时允许保存，分别表示从某日开始或截至某日有效。既有星期、日内顺序、跨午夜和时间先后规则保持不变。

## 7. 审计模型

### 7.1 快照内容

状态日志和全局审计使用同一个显式审计 DTO，不直接 JSON 序列化数据库生成模型。快照包含：

- `snapshotVersion: 1`、POI ID、对象版本、状态、城市和主类型。
- 位置、公开电话、参考价、类型专属字段和治理字段。
- 翻译、营业时段及有效日期、媒体关系及媒体翻译、设施和大使馆扩展。

派生的 `phone_normalized` 不进入公开审计快照；它可以从已保存电话重新生成。集合使用稳定业务顺序序列化，使相同聚合产生确定的 JSON。

创建操作的 `before_state` 为空，`after_state` 为完整新聚合。更新、删除保存完整前后聚合。前后版本列继续保留用于快速筛选。

### 7.2 操作者与请求信息

现有 Actor 继续表达操作者身份。POI Service 通过一个与 HTTP 解耦的请求元数据 Provider 从 `context.Context` 获取请求 ID 和可选的 `netip.Addr`；IP 只能来自现有可信代理中间件。OpenAPI 请求体不能提供或覆盖 IP。Worker 或系统调用没有网络来源时允许 IP 为空。

`content.poi_status_log` 增加 `before_state jsonb`、`after_state jsonb` 和 `client_ip inet`。`platform.audit_log` 已有相同 JSONB 和 IP 列，Repository 必须写入真实值。状态日志、全局审计和 Outbox 与 POI 主写入处于同一事务，任一失败都回滚整个修改。

## 8. 聚合读取与更新语义

Repository 的外部 `GetPOI` 在只读 `REPEATABLE READ` 事务内读取主记录、翻译、营业时段、媒体、媒体翻译、设施和大使馆扩展，然后提交。任何查询或提交失败都不返回部分聚合。

写用例继续通过同一个读写事务执行。乐观锁以 `pois.version` 为 CAS 门；并发修改导致版本不一致时，关系替换、审计和 Outbox 全部回滚。

`UpdateDraft` 明确定义为完整聚合替换。后续 Task 5 把可选 Admin 更新请求先与当前聚合 merge：字段省略保留当前值，显式空数组清空集合，电话显式 `null` 清除。Transport 不绕过 Service 直接执行关系查询。

## 9. Migration 策略

后续两个 repair tickets 分别新增 migration：

1. 审计与领域一致性 repair：为 `poi_status_log` 增加前后 JSON 快照和客户端 IP。
2. 电话与媒体契约 repair：为 `pois` 增加电话列、配对约束和规范化电话索引。

两个 migration 均支持 `up -> down -> up`，并通过全库静态和运行时无外键门。不得添加 `FOREIGN KEY`、`REFERENCES` 或级联删除。电话索引不是唯一索引。

## 10. 错误语义

- 非法国际电话：领域字段 `phone` 的稳定校验错误。
- `validUntil < validFrom`：领域字段 `openingPeriods.validUntil` 的稳定校验错误。
- 重复媒体 locale：领域字段 `media.translations.locale` 的稳定校验错误。
- 审计快照、状态日志或 Outbox 写失败：事务错误，业务写入不可见。
- 只读事务任一查询或提交失败：返回错误，不返回不完整 POI。
- 乐观锁冲突：保持现有版本冲突语义并返回当前版本。

## 11. 验收矩阵

### 11.1 审计与领域一致性 repair

- 营业时段有效日期创建、更新保留和非法范围单元测试。
- 价格、营业时段、字典关系和既有媒体关系变更的完整前后快照断言。
- 状态日志和全局审计的可信 IP 断言。
- 审计写失败时 POI、关系和 Outbox 全部回滚。
- 可控并发测试证明聚合读取不会拼接不同版本。
- migration `up -> down -> up`、PostgreSQL race 和 `backend-check`。

### 11.2 电话与媒体契约 repair

- OpenAPI 校验、Go/TypeScript 确定性生成和编译。
- 电话创建、更新、清除、公开读取、规范化和候选查询 round-trip。
- 电话变更进入完整前后审计快照。
- 共享总机不会触发唯一约束。
- 媒体多 locale 标题/替代文本 round-trip，重复 locale 被拒绝。
- migration `up -> down -> up`、无外键扫描、PostgreSQL race 和 `backend-check`。

## 12. 实施拆分与依赖

书面设计复核后，实施计划创建两个独立 repair tickets：

1. 修复 Task 4 三个 Important：完整审计、营业时段有效日期和一致性聚合读取。
2. 补全跨层契约：公开主要电话、电话规范化和媒体 locale 契约。

每个 ticket 独立建立 trace、测试驱动实现和独立复审。两项 repair 都完成前不启动 Admin handler（Task 5）和发布（Task 6）；导入复核（Task 8）必须等待电话修复。已关闭 Task 2、3、4 的 trace 只作为来源引用，不做修改。

## 13. 被否决的方案

- 通用 `poi_contacts` 表：V1 只有一个主要电话，引入联系人类型、主记录、排序和无外键对账属于过度设计。
- 只保存展示电话并在查询时临时规范化：不同入口会产生不一致结果，也无法提供稳定索引。
- 给媒体替代文本指定默认 locale：会制造虚假语言事实，破坏 13 语种发布校验。
- 只保存字段 diff：难以稳定重放关系变化；V1 数据量允许使用版本化完整聚合快照。
- 继续使用默认 `READ COMMITTED` 的多语句聚合读取：不能保证所有关系来自同一提交版本。
