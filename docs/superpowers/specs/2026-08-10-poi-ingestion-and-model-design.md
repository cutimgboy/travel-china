# POI 采集导入与正式模型设计

状态：设计已确认

日期：2026-08-10

## 1. 背景

旅迹中国需要把爬虫生成的地点 Excel 转换为可运营、可审计、可发布的正式 POI。当前样例包含“店铺汇总表”和“评论明细表”：汇总表提供店名、城市、探索分类、评分、榜单、标签、营业时间、人均参考价、电话、地址、概述和采集时间；经纬度和图片暂时缺失，后续采集补充。评论表用于采集完整性检查，但真实评论不属于 V1。

采集 UUID 在不同批次之间不可靠，来源平台、原始详情 URL 和平台店铺 ID 也无法提供。店名相对稳定，但仍可能包含“最近浏览”等 UI 噪声、标点差异、同名门店、连锁品牌分店或后续改名。因此采集记录不能直接成为正式 POI，也不能用店名或爬虫 UUID 作为正式身份。

本设计遵循以下稳定来源：

- [`项目启动规格`](../../architecture/project-bootstrap.md)：Go 模块化单体、PostgreSQL/PostGIS、OpenAPI、发布快照和第一条“城市 + 六类 POI”纵向切片。
- [`系统架构`](../../architecture/system-architecture.md)：Module 所有权、公开/后台 HTTP 契约、Outbox/Worker 和公开读模型规则。
- [`产品需求`](../../product/product-requirements.md)：六类 POI、餐厅字段、探索分类、13 语种、媒体、发布、状态日志和验收要求。
- [`领域词汇表`](../../../CONTEXT.md)：POI、酒店、交通枢纽、探索分类和采集记录的规范含义。

## 2. 决策摘要

1. 正式 POI 使用平台生成、永久稳定的内部 UUID；爬虫 UUID 只属于单次采集记录。
2. 采集记录、POI 草稿和发布版本分层保存；原始数据不能直接进入公开读模型。
3. 店名是主要匹配信号，但不是唯一键。匹配同时使用城市、规范化名称、电话、地址和后续坐标，并保留人工复核。
4. 重复采集只生成新的观察与字段差异建议，不自动覆盖正式 POI。
5. 经纬度和媒体在采集记录及草稿中允许缺失；发布必须具有合法 WGS84 坐标和至少一张可公开媒体。
6. 原始缺失值保存为 `NULL`，禁止把 `0,0`、空 URL 或“UI加密/未提供”写入正式字段。
7. “美食/海鲜河鲜”是探索分类，样例对象的 POI 主类型为 `restaurant`；探索分类不写回 `pois.poi_category`。
8. 外部评分、榜单、评论数、评论正文和用户名因来源不可追溯，不成为 V1 正式 POI 或 Review 事实。
9. 采集导入属于 `content` Module 内部能力；它通过 POI Interface 创建草稿或提交变更建议，不能直接修改正式 POI 表。
10. 导入文件由 Admin API 接收、私有保存并由 Worker 异步解析；管理员通过批次和逐条记录完成匹配决策。
11. OpenAPI 是 Public/Admin HTTP Interface 的唯一事实来源；Go server Interface 和 TypeScript 客户端均由契约生成。
12. 所有表不创建数据库外键；关系完整性由 Go Module 的事务校验、删除保护、Worker 对账和集成测试共同维护。

该设计延续既有架构，不增加新顶级后端 Module、数据库 schema、微服务或消息 Broker。全库禁用外键是难以反转且非默认的架构约束，记录于 [`ADR-0001`](../../adr/0001-no-database-foreign-keys.md)。

## 3. 目标

- 把来源不完整、身份不稳定的爬虫结果安全转换为可运营 POI 草稿。
- 保留原始文件、原始行、规范化规则、匹配理由和人工决定，支持审计与重放。
- 让重复导入具备幂等性，避免重复创建或静默覆盖正式 POI。
- 通过强类型正式模型保护六类 POI、字典、坐标、媒体和发布不变量。
- 用样例 Excel 验证餐厅、探索分类、跨午夜营业时间和数据质量流程。
- 为 Web、Admin、Go 和数据库建立一致、生成式 HTTP 契约。

## 4. 非目标

- 不建立自动模糊合并或通用机器学习实体识别系统。
- 不自动覆盖已存在的 POI 草稿或已发布内容。
- 不自动调用地图服务补坐标，也不自动抓取或转存图片。
- 不把外部评分、榜单或评论数包装成本站评价。
- 不把评论明细导入正式 `Review`；评论、审核和 UGC 属于 V1.1。
- 不实现酒店、交通枢纽、路线、咨询、交易或真实 AI。
- 不引入 Redis、独立队列、独立导入服务或第二个 Go Module。
- 不要求首期支持任意格式的第三方表格；只支持经过版本化定义的旅迹中国 POI 采集工作簿。

## 5. 领域语言与身份

### 5.1 采集记录

采集记录是一次导入批次中的原始地点观察。它保存原始值和规范化结果，可以被忽略、关联现有 POI 或用于创建新草稿，但不具有公开身份、发布状态或前台 URL。

采集记录的技术身份由平台生成，并以 `batch_id + row_number` 保证批次内唯一。原始 `POI_xxxxxxxx` 保存为 `source_record_id` 供诊断，不承担跨批次唯一性。

### 5.2 POI

POI 是平台核验和运营的正式内容对象，使用平台 UUID。创建后 `poi_category` 锁定；酒店和交通枢纽不得进入 POI。正式 POI 的身份不随采集文件、店名、电话、地址或外部平台变化。

### 5.3 匹配候选与匹配决定

匹配候选是系统根据名称、城市、电话、地址和坐标生成的可能关联。匹配分数只用于排序和解释，不是事实。匹配决定是管理员接受现有对象、创建新草稿或忽略记录的审计动作。

## 6. Module 与 Seam

`content` 仍是拥有城市、POI、字典、翻译、发布版本和导入记录的业务 Module。内部划分两个协作区域：

```text
Admin HTTP
   ↓
content/importing
   ├─ 批次生命周期
   ├─ 工作簿解析
   ├─ 规范化与质量检查
   └─ 匹配候选与人工决定
          ↓ POI Interface
content/poi
   ├─ 创建正式草稿
   ├─ 提交字段变更建议
   ├─ 维护领域不变量
   └─ 发布与下线
```

`content/importing` 可以读取 POI 查询 Interface 生成候选，但不能直接写 `content.pois`、翻译、媒体或发布表。它通过以下少量用例使用 POI Module：

- 根据稳定查询条件取得匹配候选摘要。
- 从已解决的采集记录创建 POI 草稿。
- 为已关联 POI 创建字段变更建议。

POI Module 在自己的 Interface 后隐藏事务、行内数据库约束、引用校验、状态日志、审计和 Outbox。HTTP Transport 只转换 OpenAPI 请求与响应，不解析 Excel、不做匹配，也不决定发布状态。

## 7. 数据分层

```text
私有原始文件
    ↓
采集批次 + 采集记录
    ↓ 规范化、质量检查、匹配与人工决定
正式 POI 草稿
    ↓ 补坐标、媒体、13 语种和运营核验
不可变发布版本
    ↓
公开 API / 搜索 / 地图 / 城市聚合
```

### 7.1 采集批次

`content.poi_import_batches` 保存：

- 内部批次 UUID。
- 私有对象存储键、原始文件名、SHA-256、文件大小和 MIME。
- `source_kind=crawler_spreadsheet` 与 `trust_level=unverified`。
- 采集范围标签，例如深圳市、美食、海鲜河鲜。
- 采集数据时区；样例批次明确使用 `Asia/Shanghai`，时间转换后以 UTC 保存。
- 导入者、创建/开始/完成时间和 Worker Job ID。
- 解析器、规范化器和匹配规则版本。
- 总行数、有效数、待复核数、忽略数、失败数及错误摘要。
- 批次状态和并发控制版本。

同一文件 SHA-256 和同一解析器版本重复提交时返回已存在批次；显式使用新解析器重放时创建新批次并引用原批次。

### 7.2 采集记录

`content.poi_import_records` 保存：

- 内部记录 UUID、`batch_id`、行号和不可靠的 `source_record_id`。
- 原始行 JSON；JSON 只用于保存采集证据，不作为正式 POI 模型。
- 原始名称、规范化名称和规范化版本。
- 原始/规范化地址、电话和采集时间。
- 原始城市、一级分类、二级分类、标签、营业时间、人均价、评分、榜单、评论数和概述。
- 解析后候选值，例如 `restaurant`、`food`、`seafood`、CNY 参考价和结构化营业时段。
- 质量标记、记录状态、最终决定、关联 POI、决定人和决定时间。
- 乐观锁版本。

质量标记可以使用受控代码数组或附属表；正式业务字段不能依赖自由文本错误说明。

### 7.3 匹配候选

`content.poi_import_matches` 保存每条采集记录的零到多个候选：

- `record_id`、`poi_id`。
- 匹配规则版本、分数和稳定理由代码。
- 生成时间、候选顺序。
- 接受/拒绝状态、操作者、时间和原因。

每条记录最多存在一个接受候选。创建新草稿和忽略记录保存在采集记录的最终决定中，不伪装成候选 POI。

### 7.4 正式 POI

正式模型延续 PRD 的强类型结构：

- `content.pois` 保存稳定 ID、`city_id`、六类 `poi_category`、状态、版本、WGS84 `location`、全局 `sort_order`、结构化非语言字段和治理信息。
- 餐厅字段至少包括 `cuisine_id`、`is_halal`、`is_vegetarian`、`price_range` 和 CNY 人均参考价。
- `content.poi_opening_periods` 保存星期、开始时间、结束时间和跨日标记；例外和说明进入翻译字段。
- `content.poi_translations` 保存 13 语种名称、地址、简介、营业说明和其他可翻译字段。
- `content.poi_facilities` 保存受控设施字典，`content.poi_facility_links` 保存 POI 与设施的多选关系。
- `content.poi_media` 引用 `platform` 拥有的媒体资产，保存用途和局部顺序；禁止把图片 URL 数组作为 POI 事实。
- `content.poi_media_translations` 保存关系级标题和替代文本，并按媒体关系与 locale 唯一；发布使用的主媒体必须覆盖 13 语种替代文本。
- `content.poi_status_log` 追加保存创建、修改、复制、删除、发布、下线和导入决定。
- `content.poi_publication_versions` 保存不可变公开快照及当前发布版本指针。

坐标和媒体在草稿中可为空。发布 Interface 同时校验合法城市、主类型、类型字典、WGS84 坐标、至少一张可公开媒体、13 语种必填内容和类型专属规则。

### 7.5 字段差异建议

`content.poi_import_field_changes` 保存采集记录对已关联 POI 的字段级建议：

- 内部 UUID、`record_id`、`poi_id`、字段代码和建议版本。
- 当前值与建议值 JSON；JSON 只承载可审计的比较值，不作为正式字段事实。
- `pending`、`accepted`、`rejected` 决定，决定人、决定时间和原因。
- 创建建议时观察到的 POI 版本；应用时版本不一致返回冲突并要求重新比较。

同一采集记录不能直接改写 POI。接受建议时由 POI Interface 重新验证字段适用性、引用对象和当前版本，并在同一事务中更新正式强类型字段、状态日志、审计和 Outbox。

### 7.6 物理表设计

首期使用以下表组。表名按业务概念组织，新增字段或字典不会改变既有对象身份。

| 表组 | 表 | 关键字段与约束 |
|---|---|---|
| 采集 | `content.poi_import_batches` | `id`、对象存储键、文件 SHA-256、解析/规范化/匹配版本、采集范围、时区、状态、统计、`version`、治理时间；同文件与解析器版本幂等唯一 |
| 采集 | `content.poi_import_records` | `id`、`batch_id`、`row_number`、`source_record_id`、`raw_payload`、原始/规范化字段、解析候选、质量代码、决定、`linked_poi_id`、`version`；`batch_id + row_number` 唯一 |
| 采集 | `content.poi_import_matches` | `record_id`、`poi_id`、规则版本、分数、理由代码、顺序、决定及操作者；每条记录最多一个已接受候选 |
| 采集 | `content.poi_import_field_changes` | `record_id`、`poi_id`、字段代码、当前/建议值、来源 POI 版本、决定及操作者；待处理建议按记录、对象和字段唯一 |
| POI | `content.pois` | 稳定 UUID、`city_id`、六类 `poi_category`、状态、`version`、WGS84 `location`、全局排序、结构化通用字段、类型适用字典 ID、派生评价、当前发布版本 ID、软删除和治理字段 |
| POI | `content.poi_translations` | `poi_id`、`locale`、受控字段代码、内容、来源/翻译状态、人工编辑标记和版本；`poi_id + locale + field_code` 唯一 |
| POI | `content.poi_opening_periods` | `poi_id`、星期、日内顺序、开始/结束时间、跨日标记、有效日期范围；跨午夜不能依赖自由文本表达 |
| POI | `content.poi_media` | `poi_id`、`media_asset_id`、用途、顺序、裁剪焦点和本地化辅助字段引用；同用途内顺序唯一 |
| POI | `content.poi_media_translations` | POI 媒体关系 ID、locale、标题和替代文本；按媒体关系与 locale 唯一 |
| POI | `content.poi_facility_links` | `poi_id`、`facility_id`、排序；`poi_id + facility_id` 唯一 |
| POI | `content.poi_embassies` | `poi_id`、国家、机构类型、联系电话、紧急电话、官网、邮箱、领事时间、签证服务和预约网址；`poi_id` 唯一 |
| POI | `content.poi_status_log` | `poi_id`、操作者、动作、变更前后、备注、请求 ID 和时间；只追加，不更新 |
| 发布 | `content.poi_publication_versions` | `id`、`poi_id`、发布序号、来源对象版本、`schema_version`、不可变 `snapshot`、发布者和时间；`poi_id + 发布序号` 唯一 |
| 字典 | `content.poi_types` | 适用 POI 主类型、稳定代码、状态和排序；代码唯一 |
| 字典 | `content.poi_cuisines` | 稳定菜系代码、状态和排序；代码唯一 |
| 字典 | `content.poi_shopping_types` | 稳定商城类型代码、状态和排序；代码唯一 |
| 字典 | `content.poi_experience_categories` | 稳定体验类别代码、状态和排序；代码唯一 |
| 字典 | `content.poi_facilities` | 稳定设施代码、图标、状态和排序；代码唯一 |
| 字典 | `content.dictionary_translations` | 字典种类、字典项 ID、locale、名称和说明；按种类、字典项、locale 唯一 |

`pois` 使用文本代码配合 `CHECK` 固定六类主类型和三种状态，不使用难以演进的 PostgreSQL enum。`location` 使用 `geography(Point, 4326)` 与 GiST 索引；草稿允许为空。`rating` 和 `review_count` 首期固定为派生字段默认值，不从采集数据复制。`status=online` 只要求存在当前发布版本 ID；运营继续编辑的工作数据可以暂时不完整，公开 API 仍读取此前不可变快照。发布事务会锁定 POI、校验完整聚合、创建新快照并原子切换 `current_publication_id`。

### 7.7 无外键的一致性协议

migration 中禁止出现 `FOREIGN KEY`、`REFERENCES` 和 `ON DELETE CASCADE`。所有 `*_id` 不是隐式“随便填的 UUID”，而是遵循统一协议：

1. 创建或变更关系时，拥有关系的 Go Module 在事务内锁定并读取目标记录，校验存在、未软删除、类型与状态适用，再写关系。
2. 关系字段按查询和删除检查路径建立索引；必填关系使用 `NOT NULL`，一对一和多对多仍使用 `UNIQUE` 约束。
3. 删除默认只设置软删除字段。删除前通过拥有对象的 Interface 检查依赖；没有数据库级联，任何子记录处理都必须显式、可审计且可重试。
4. 硬删除只能由保留期任务执行；任务先运行所有已登记关系的孤儿/反向引用查询，发现引用就拒绝清理并告警。
5. Worker 定期对 `city_id`、字典 ID、媒体 ID、POI ID、发布版本 ID 和操作者 ID 等关系执行孤儿对账；发现异常只隔离和告警，不自动猜测修复。
6. 发布事务重新校验当前 POI 的城市、字典、媒体、翻译、类型扩展和发布版本引用，避免把历史孤儿关系复制到公开快照。

每新增一个引用字段，都必须同时交付索引、写入校验、删除保护、孤儿对账查询和数据库集成测试。CI 还会静态扫描 migration，防止意外引入外键语句。

### 7.8 扩展规则

- 正式主数据保持强类型；不得用 EAV、自由文本字段代码或通用 JSON 对象替代 POI、字典和关系表。
- 原始证据、字段差异和不可变发布快照允许 `JSONB`，并分别携带解析器版本、字段建议版本或 `schema_version`。
- 新增字典项只增加数据，不改表；字典代码创建后稳定，停用项保留历史引用但禁止新建关系。
- 新增多选关系使用独立关联表；新增一组仅适用于某一主类型且相互关联的字段时使用一对一类型扩展表，避免持续膨胀 `pois`。
- 翻译按行扩展 locale 和字段，不增加 `title_xx` 列；字段代码由 Go 与 OpenAPI 的受控定义约束。
- migration 使用 expand → backfill → switch → contract 的兼容演进方式；不可变发布快照按 `schema_version` 解码，旧快照在保留期内始终可读。
- 不建立通用 `object_type + object_id` 多态表来承载任意业务关系。字典翻译只支持受控的字典种类封闭集合；其他关系由各 Module 使用明确表名和引用列，使查询、索引、权限、对账和未来拆分保持清晰。

## 8. 名称规范化与匹配

### 8.1 名称规范化

规范化必须版本化并保存原值，首期依次执行：

1. Unicode NFKC 和首尾空白清理。
2. 移除已审核的 UI 尾缀，例如“最近浏览”；不删除真实品牌或分店信息。
3. 统一全半角空格、括号和标点，用于匹配但不改写展示名。
4. 规范化连续空白和已确认的常见噪声。
5. 保留品牌与分店文本；首期不依赖自动品牌拆分。

正式展示名由运营确认，不能直接使用规范化键。

### 8.2 匹配信号

首期使用：

- 主信号：`city_id + normalized_name`。
- 强辅助信号：规范化电话、规范化详细地址。
- 后续辅助信号：WGS84 坐标距离。
- 弱辅助信号：餐厅类型、探索分类、菜系和标签。

排行、评分、评论数、概述文本和原始爬虫 UUID不参与身份唯一性。

### 8.3 决策规则

```text
同城市 + 规范化名称完全一致
  ├─ 电话或地址也一致 → 可生成高置信候选
  ├─ 只有名称一致     → 必须人工确认
  └─ 命中多个 POI     → 必须人工选择

名称近似 + 电话/地址/坐标接近
  → 只生成重复候选，不自动合并

没有可信候选
  → 允许管理员创建新 POI 草稿
```

即使高置信候选被自动关联，系统也只生成字段差异建议，不自动更新正式草稿或发布版本。匹配规则升级后可重算候选，但不能改写已接受的人工决定；重新决定必须形成新审计记录。

## 9. 样例字段映射

| 采集字段 | 采集层处理 | 正式模型处理 |
|---|---|---|
| `UUID` | 保存为不稳定 `source_record_id` | 不作为 POI ID |
| 所属城市 | 规范化城市标签并匹配城市 | 保存 `city_id` |
| 一级分类=`美食` | 映射候选 `food` | 探索规则输入，不写 `poi_category` |
| 二级分类=`海鲜河鲜` | 映射候选 `seafood` | 探索子分类规则输入 |
| 店铺名称 | 保存原值并规范化 | 运营确认后写中文翻译名称 |
| 评分/评论数 | 保存外部观察 | 不作为本站评分 |
| 排行榜 | 保存原始榜单快照 | 不映射 `sort_order` |
| 标签 | 拆分菜系、主题、榜单和收录年限候选 | 只写通过字典核验的菜系/标签 |
| 营业时间 | 解析时段并标记跨日/推断 | 运营确认后写结构化时段 |
| `是否收费` | 按“¥N/人”解析 CNY 人均价 | 写餐厅人均参考价；修正字段语义 |
| 电话 | 规范化并检查异常 | 核验后写联系方式 |
| 详细地址 | 保存原值并规范化 | 核验、地理编码后写翻译地址 |
| 概述 | 保存待复核摘要 | 不经运营编辑不得发布 |
| 经度/纬度 | “UI加密/未提供”转换为 `NULL` | 后续补 WGS84；发布必填 |
| 图片链接 | 占位文本转换为 `NULL` | 后续进入媒体库；发布至少一张 |
| 采集时间 | 按批次时区解析并转换为 UTC，同时保留原始文本 | 用于新鲜度提示，不替代 `updated_at` |

评论明细只用于校验批次引用和数量。原始文件保存在受限对象存储；V1 不把评论行、用户名或评论内容写入正式 Review 或公开数据库读模型。

## 10. 导入流程与状态

### 10.1 批次状态

```text
uploaded → processing → ready_for_review → applying → completed
                └──────────────→ failed ←──────────────┘
```

- `uploaded`：私有文件已保存且批次已创建。
- `processing`：Worker 解析、规范化、校验并生成候选。
- `ready_for_review`：记录可由管理员逐条决定。
- `applying`：系统通过 POI Interface 创建草稿或变更建议。
- `completed`：所有非忽略记录已处理且统计封存。
- `failed`：保存失败阶段、稳定错误码和可重试状态；重试保持幂等。

### 10.2 记录状态

```text
unmatched
suggested_match
create_draft
link_existing
ignored
invalid
```

未解决、无效或发生版本冲突的记录不能应用。批量应用在每条记录自己的事务中执行并返回成功/失败明细，避免一条坏记录丢失整批已确认结果。每个成功写入同时记录状态日志、全局审计和必要的 Outbox。

## 11. HTTP 契约

### 11.1 Admin API

- `POST /api/admin/v1/poi-imports`：以 `multipart/form-data` 接收版本化 `.xlsx` 和采集范围；流式写入私有对象存储，返回 `202` 与批次 ID。
- `GET /api/admin/v1/poi-imports/{batchId}`：读取状态、统计、错误摘要和版本。
- `GET /api/admin/v1/poi-imports/{batchId}/records`：分页筛选记录、质量问题和匹配状态。
- `POST /api/admin/v1/poi-import-records/{recordId}/resolve`：使用记录版本提交 `create_draft`、`link_existing` 或 `ignore` 决定。
- `GET/POST /api/admin/v1/pois`：查询或创建正式草稿。
- `GET/PUT/DELETE /api/admin/v1/pois/{id}`：读取、乐观锁更新或软删除。
- `POST /api/admin/v1/pois/{id}/publish`：校验并发布新版本。
- `POST /api/admin/v1/pois/{id}/offline`：下线并触发读模型更新。

### 11.2 Public API

- `GET /api/v1/pois`：按 locale、城市、六类主类型、餐厅字典、设施和地理范围查询已发布对象。
- `GET /api/v1/pois/{id}`：读取已发布且未删除的本地化详情。

OpenAPI 定义分页、`PoiCategory`、`objectKind=poi`、批次/记录状态、质量问题、字段错误、幂等键、对象版本和安全方案。`oapi-codegen` 生成 Go strict handler Interface，Orval 生成 `packages/api-client/src/generated`；生成目录禁止手改。

## 12. 错误、安全与隐私

首批稳定错误码：

- `IMPORT_FILE_INVALID`
- `IMPORT_FILE_DUPLICATE`
- `IMPORT_RECORD_UNRESOLVED`
- `IMPORT_RECORD_VERSION_CONFLICT`
- `POI_DUPLICATE_REVIEW_REQUIRED`
- `POI_CATEGORY_LOCKED`
- `POI_COORDINATE_REQUIRED`
- `POI_MEDIA_REQUIRED`
- `POI_CUISINE_INVALID`
- `POI_VERSION_CONFLICT`

导入只允许具备 POI 导入权限的管理员。服务端校验扩展名、真实 MIME、ZIP 结构、工作表名称、列版本、文件大小、行数和解压上限，防止伪造文件和 ZIP Bomb。原始文件使用私有对象存储策略，不经 CDN 公开。

原始评论用户名和正文不进入公开缓存、搜索、日志或正式 Review。批次查询、文件下载、匹配决定、草稿创建和字段应用全部记录审计；日志只记录批次/记录 ID 和错误码，不复制评论或完整原始行。

来源无法追溯的媒体、评分、榜单和评论默认标记为不可发布。后续补充图片只有完成使用权确认、媒体安全处理和引用关系后才能用于发布。

## 13. Worker、幂等与可观测性

API 保存文件和批次后，在同一事务中写 Outbox。Worker 使用 `FOR UPDATE SKIP LOCKED` 领取任务，按批次 ID 和解析器版本幂等处理。

需要记录的信号：

- 批次处理时长、总行数、有效率、待复核率和失败率。
- 各质量问题数量，例如缺坐标、缺媒体、电话异常和无法解析营业时间。
- 匹配候选数量、人工接受率、新建草稿率和忽略率。
- Worker 重试次数、最老待处理批次和失败阶段。
- 应用后的 POI 草稿数、字段建议数和版本冲突数。

失败重试不得重复创建采集记录、匹配决定、POI 草稿、状态日志或审计记录。

## 14. 测试策略

### 14.1 Go 单元测试

- 名称规范化、UI 尾缀清理和规范化版本。
- `restaurant`、`food`、`seafood` 映射。
- 人均价、电话、营业时间和跨午夜时段解析。
- 匹配分数、候选排序和人工决定状态机。
- POI 主类型锁定、发布条件和状态流转。

### 14.2 PostgreSQL 集成测试

- migration 静态扫描确保不存在外键或级联删除语句，并验证主键、非空、唯一、检查、索引、PostGIS 和软删除约束。
- 缺失、已软删除或类型错误的引用被 Go 用例拒绝；关系创建与目标软删除并发时不会产生新孤儿。
- 所有已登记关系的孤儿对账查询在正常夹具中返回零，并能识别故意注入的异常引用。
- 重复文件、重复任务和重复应用的幂等性。
- 并发解决同一记录和并发更新 POI 的版本冲突。
- 发布快照、状态日志、审计和 Outbox 的事务一致性。

### 14.3 契约测试

- Public/Admin OpenAPI 校验和生成代码无漂移。
- 六类 `PoiCategory` 排除 `hotel`、`transport` 和旧 `food`。
- 批次/记录状态、统一错误、分页、`objectKind` 和版本字段。
- 公开接口只返回发布版本，不返回采集记录、评论或草稿。

### 14.4 样例工作簿验收

样例文件必须验证：

1. 识别 14 家店铺和 229 条评论引用。
2. 店铺原始 UUID 无批次内重复，评论店铺 ID、店名和汇总数量完全对齐。
3. 14 条地点记录映射为 `poiCategory=restaurant`、`exploreCategory=food`、`exploreSubcategory=seafood`。
4. 移除 11 个“最近浏览”匹配噪声，同时保留原始名称。
5. 标记 14 条缺坐标、14 条缺媒体和异常电话 `000000007610`。
6. 正确解析 9 家跨午夜营业时段。
7. 重复导入同一文件不会重复创建正式 POI。
8. 未解决匹配的记录不能应用。
9. 评论引用可校验，但不产生正式 Review。
10. 缺坐标、媒体或必填翻译的草稿不能发布。

## 15. 首期交付范围

首期交付：

- Go API、Worker、PostgreSQL/PostGIS 和 migration 基础。
- Public/Admin OpenAPI 骨架和 Go/TypeScript 双端生成流程。
- POI、餐厅字段、翻译、媒体关系、状态日志和发布版本。
- 版本化 Excel 批次导入、私有文件保存和异步处理。
- 规范化、质量检查、匹配候选和人工决定。
- 从采集记录创建草稿或为现有 POI 生成字段差异建议。
- 审计、Outbox、集成测试、契约测试和样例工作簿验收。

实现顺序遵循契约优先：

```text
POI 领域不变量与数据模型设计
→ OpenAPI 最小契约
→ Go/TypeScript 代码生成
→ migration、sqlc 查询与数据库集成测试
→ 导入与 POI 用例实现
→ Worker、审计和发布
→ 样例工作簿集成验收
```

## 16. 验收标准

- **AC-POI-001**：正式 POI 使用平台 UUID；爬虫 UUID 或店名不能成为正式唯一身份。
- **AC-POI-002**：采集记录、正式草稿和发布版本分层，公开读不访问原始数据或草稿。
- **AC-POI-003**：同城市规范化名称是主匹配信号，电话、地址和坐标作为辅助；不确定或多命中时必须人工确认。
- **AC-POI-004**：重复导入和 Worker 重试保持幂等，不重复创建正式 POI 或审计记录。
- **AC-POI-005**：导入能力只通过 POI Interface 创建草稿或变更建议，不能直接修改 POI 所有表。
- **AC-POI-006**：样例数据映射为餐厅 POI 与美食/海鲜河鲜探索规则，不把探索分类当作主类型。
- **AC-POI-007**：经纬度和媒体在草稿中允许为空；发布必须有合法 WGS84 坐标、至少一张可公开媒体和完整必填翻译。
- **AC-POI-008**：外部评分、榜单、评论数、评论正文和用户名不成为 V1 正式评价数据。
- **AC-POI-009**：新采集结果只生成字段差异建议，不自动覆盖正式内容。
- **AC-POI-010**：管理员导入、查看原始记录、匹配、创建草稿、应用字段、发布和下线均可审计。
- **AC-POI-011**：OpenAPI 是 HTTP Interface 唯一事实来源，生成代码由 CI 校验无漂移。
- **AC-POI-012**：样例工作簿的数量、清洗、异常、跨日营业时间和发布阻断场景全部通过自动化验收。
- **AC-POI-013**：所有 migration 不含外键或级联删除；每个引用字段具备索引、应用层写入校验、删除保护、孤儿对账和集成测试。
- **AC-POI-014**：正式模型以强类型主表、扩展表、关系表、按行翻译和版本化快照演进，不以 EAV 或无约束 JSON 替代业务事实。
