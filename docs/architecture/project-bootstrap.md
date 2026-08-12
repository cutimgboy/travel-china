# 旅迹中国项目启动规格

Status: approved

Type: project-bootstrap-specification

Date: 2026-08-09

## 0. 文档用途与裁决顺序

本文档是旅迹中国正式工程的单一启动入口，用于新建代码仓库结构、拆解第一阶段任务和约束 AI/工程师的实现方向。它汇总 V1 产品范围、领域规则、技术架构、前后端组织、Monorepo 目录、质量门和启动顺序。

详细字段、页面模块、字典初始值和逐项验收仍以[完整产品 PRD](../product/product-requirements.md)为事实来源；架构细节可查看[全栈架构设计](system-architecture.md)。发生冲突时按以下顺序裁决：

1. 本启动规格记录的最新明确决策。
2. [领域词汇表](../../CONTEXT.md)中的业务术语。
3. 完整产品 PRD 的功能、字段和验收要求。
4. 专项需求文档。
5. 当前 React/Vite 原型；它只提供视觉和交互参考。

本规格明确覆盖完整 PRD 第 25 节中的旧迁移策略：正式工程是 greenfield 全量重写，不执行 Vite 到 Next.js 的渐进迁移，不建设新旧系统兼容层。

## 1. 项目结论

旅迹中国是面向全球入境休闲游客的一站式中国旅行决策与服务平台。V1 帮助用户用熟悉的语言了解中国、选择城市与景点、浏览酒店和主题路线、形成规则化行程并提交人工咨询。

正式工程采用：

- Monorepo。
- 两个独立 Next.js 应用：游客公网站和运营管理后台。
- 一个 Go 模块化单体 API 和一个共享领域实现的 Go Worker。
- PostgreSQL 单一写主库，启用 PostGIS 和 `pg_trgm`。
- 所有业务 schema 不创建数据库外键；关系完整性由 Go Module 的事务校验、删除保护和 Worker 对账共同维护。
- OpenAPI 作为 HTTP 契约唯一来源。
- PostgreSQL Outbox/Jobs 处理可靠异步任务。
- CDN/WAF + Nginx 作为公网入口、同域路由和负载均衡。
- 对象存储、邮件、验证码、CDN、监控等外围能力允许托管；核心业务和数据库支持自托管。

V1 不引入独立 API Gateway、微服务、Kafka、Kubernetes、Redis、多主数据库或真实 AI。这些能力只在监控和容量测试证明需要时增加。

## 2. 产品目标与边界

### 2.1 目标用户

- 游客：无需登录即可浏览、使用规则化规划和提交咨询。
- 注册用户：可持久化收藏、足迹、行程、偏好和历史咨询。
- 普通管理员角色：内置默认业务权限模板，可维护业务内容、用户与咨询，V1 可直接发布内容。
- 系统管理员角色：受保护的最高后台角色，隐式拥有全部权限，并管理管理员账号、角色、权限分配和系统级配置。

V1 提供普通管理员和系统管理员两个内置角色，并允许系统管理员使用后端已注册的可委派权限创建自定义角色；一个管理员账号可以拥有多个角色。自定义角色不能通过名称提前启用内容审核、客服、供应商运营、财务、AI 运营或社区等后续产品能力。

### 2.2 核心用户旅程

```mermaid
flowchart LR
    Discover["发现中国\n首页、城市、搜索、地图"]
    Decide["形成决策\nPOI、酒店、路线、指南"]
    Plan["形成方案\n规则化行程"]
    Save["保存内容\n收藏、足迹、行程"]
    Consult["提交咨询\n国际电话与旅行需求"]
    Follow["人工跟进\n分配、电话、备注、状态"]

    Discover --> Decide --> Plan
    Decide --> Save
    Plan --> Save
    Decide --> Consult
    Plan --> Consult
    Consult --> Follow
```

### 2.3 V1 包含

#### 游客公网站

- 首页、全局导航、全局搜索、语言、币种和用户入口。
- 城市列表与详情。
- 六类 POI 列表与详情。
- 独立酒店列表与详情。
- 地图探索、附近查询和规则化地图助手。
- 主题路线列表与详情。
- 伴旅 AI 规则化演示，不调用真实大模型。
- 保存行程、收藏、足迹和用户偏好。
- 指南文章、FAQ、客服与咨询。
- 机票“即将开放”页面，不展示虚假实时价格或预订动作。
- 分享链接、二维码和海报。
- 13 种语言和 13 种币种估算展示。

#### 运营管理后台

- 工作台。
- 首页与推荐位。
- 城市管理。
- POI 数据中心。
- 主题路线管理。
- 酒店数据中心。
- 交通枢纽维护，作为城市、酒店和路线的辅助对象。
- 指南文章、FAQ 和媒体库。
- 多语言中心。
- 咨询中心。
- 前台用户管理。
- 管理员、角色与权限分配管理，仅系统管理员可见。
- 字典与系统配置。
- 审计日志。

#### 后端闭环

- 身份、Session 和 RBAC。
- 内容 CRUD、翻译、预览、发布、下线、软删除和发布版本。
- 搜索、筛选、排序、地图视野和附近查询。
- 用户收藏、足迹、行程、偏好和游客数据登录合并。
- 咨询去重、分配、状态、跟进、提醒和公开查询。
- 媒体上传、处理、引用和安全访问。
- 汇率、字典、配置、审计、通知、后台任务和最小分析事件。

### 2.4 V1 不包含

- 真实酒店、机票、门票或路线库存。
- 下单、支付、退款、出票、履约、对账和订单中心。
- 真实 LLM、RAG、Agent 工具调用和自动行程优化。
- 评论、UGC、关注、问答、结伴和旅行社区。
- 钱包、银行卡、收益、返现结算、提现和邀请分佣。
- 移动端 App。

页面出现参考价格、天气、票务或房型时必须说明来源、更新时间和“仅供参考”。未实现能力不得伪装成可购买、可预订或实时可用。

## 3. 国际化与币种

### 3.1 正式语言

英语、简体中文、繁体中文、日语、韩语、越南语、泰语、马来语、法语、意大利语、印尼语、俄语、葡萄牙语。

- 首次访问根据浏览器语言匹配，无法匹配时使用英语。
- URL 使用 `/{locale}/...`，每种语言具有独立可抓取 URL。
- UI 文案进入代码词典；城市、POI、路线等运营内容进入数据库翻译记录。
- 路由、SEO、表单、校验、错误和关键内容都必须本地化。
- 内容回退链为“请求语言 → 内容默认语言 → 平台默认语言”，响应返回实际命中的 locale。
- 发布前校验各对象要求的 13 语种完整度，不能在关键流程显示翻译 key。

### 3.2 正式币种

USD、CNY、EUR、GBP、JPY、KRW、AUD、HKD、SGD、MYR、THB、IDR、RUB。

- 后台维护人民币基准价。
- 前台展示估算币种、汇率版本和更新时间。
- 汇率不可用时回退到人民币，不静默使用来源不明的旧值。
- 金额使用定点十进制或最小货币单位，禁止以浮点数持久化。
- V1 估算价不产生锁价、库存、订单或支付语义。

## 4. 领域模型与不可违反的规则

### 4.1 核心对象

| 对象 | 定义 |
|---|---|
| 城市 | 聚合 POI、交通枢纽、酒店、路线、指南和实用信息的地理内容对象 |
| POI | 可在城市、地图或路线中定位的兴趣点；固定六类 |
| 酒店 | 独立住宿内容对象，为未来房型、库存和预订承载数据 |
| 交通枢纽 | 机场、车站、地铁站等到达与换乘辅助对象 |
| 探索分类 | 将 POI 或酒店组织到浏览场景的展示规则，不决定对象结构 |
| 主题路线 | 平台策划的多日旅行内容；V1 只浏览和咨询 |
| 保存行程 | 用户持久化的个人旅行计划 |
| 咨询线索 | 用户主动提交并等待人工跟进的需求，不是订单 |
| 发布版本 | 经校验后对前台可见的不可变内容快照 |

### 4.2 POI 规则

POI 主类型固定为：

| 代码 | 中文 | 专属结构摘要 |
|---|---|---|
| `attraction` | 景点 | 子类型、参考价、最佳季节、建议时长、提示 |
| `restaurant` | 餐厅 | 菜系、清真/素食、价格等级、人均参考价、营业时间 |
| `museum` | 博物馆 | 子类型、参考票价、免费政策、馆藏与展览亮点 |
| `shopping` | 商城 | 商城类型、简介、营业时间、代表品牌、餐饮区、停车 |
| `experience` | 体验 | 体验类别、简介、参考价、时长、集合地址和坐标 |
| `embassy` | 大使馆 | 国家、机构类型、联系方式、领事时间和签证信息 |

必须保持以下不变量：

1. 每个 POI 恰有一个主类型和一个主城市，主类型创建后不能普通编辑变更。
2. 酒店和交通枢纽不是 POI，禁止创建 `hotel`、`transport` 或旧 `food` POI。
3. 联合搜索、地图和收藏响应必须返回 `objectKind`；POI 额外返回 `poiCategory`。
4. 体验属于 POI，不建立独立体验产品主对象。
5. 探索分类不改写 POI 类型、字典、事实归属或 `sort_order`。
6. POI 专属数据使用受约束列或强类型扩展表，不能退化为无约束 JSON。
7. 发布 POI 必须有合法主城市、WGS84 坐标、类型字典、必填翻译和媒体。
8. `sort_order` 是 POI 默认全局顺序；页面精选的局部顺序保存在对应关系中。
9. `cashback_rate` 在 V1 只读，不形成余额、承诺或结算。
10. 景点、博物馆和体验只读引用票务数据；票务失败不能使 POI 主详情失败。

### 4.3 状态规则

- 通用内容 V1 启用：草稿、已发布、已下线、已归档。
- POI 使用：`draft`、`online`、`offline`；归档和删除使用独立软删除字段。
- 草稿和公开发布版本分离，公开接口只返回已发布快照。
- 状态变化必须校验合法性并记录操作者、前后值、请求 ID 和时间。
- 被已发布内容、用户资产或咨询引用的对象不得物理删除。

## 5. 总体技术架构

```mermaid
flowchart LR
    Visitor["游客"]
    Operator["运营人员"]

    subgraph Edge["交付层"]
        CDN["CDN + WAF"]
        Nginx["Nginx\nTLS、同域路由、限流、负载均衡"]
    end

    subgraph Frontend["前端"]
        Web["Next.js Web × N\nSEO、SSR、RSC"]
        Admin["Next.js Admin × N\n运营后台"]
    end

    subgraph Backend["Go 模块化单体"]
        API["Go API × N"]
        Worker["Go Worker × N"]
    end

    subgraph Data["数据与文件"]
        PG[("PostgreSQL + PostGIS\n单一写主库")]
        Object["S3 兼容对象存储"]
    end

    External["地图、邮件、验证码、汇率、监控适配器"]

    Visitor --> CDN --> Nginx
    Operator --> CDN
    Nginx --> Web
    Nginx --> Admin
    Nginx --> API
    Web --> API
    Admin --> API
    API --> PG
    Worker --> PG
    API --> Object
    Worker --> Object
    API --> External
    Worker --> External
```

### 5.1 技术栈

| 层 | 选择 |
|---|---|
| 工作区 | pnpm workspace + Turborepo + 根 Makefile |
| 公网站 | Next.js App Router + React + TypeScript |
| 管理后台 | 独立 Next.js App Router 应用 |
| 前端 UI | Tailwind CSS + 仓库内 shadcn/ui 风格基础组件 |
| 前端表单 | React Hook Form + Zod |
| 前端服务端数据 | React Server Components/SSR + 生成的 server client |
| 前端交互数据 | 生成的 browser client；必要时 TanStack Query |
| 国际化 | `next-intl` + 数据库内容翻译 |
| Go HTTP | Go 当前稳定版 + `net/http` + Chi + `oapi-codegen` |
| Go 数据访问 | pgx + sqlc |
| 数据库迁移 | Goose SQL migrations |
| 后台任务 | Go Worker + PostgreSQL Outbox/Jobs |
| 数据库 | PostgreSQL + PostGIS + `pg_trgm` |
| 文件 | S3 兼容对象存储 |
| 前端客户端生成 | Orval fetch client |
| 入口 | CDN/WAF + Nginx |
| 可观测性 | OpenTelemetry + JSON 日志 + Prometheus 兼容指标 |
| 测试 | Vitest、Testing Library、Playwright、`go test`、Testcontainers |

## 6. 前端架构

### 6.1 两个应用

`apps/web` 和 `apps/admin` 独立构建、独立部署、独立扩容：

| 应用 | 主要职责 | 缓存策略 |
|---|---|---|
| `web` | SEO、国际化、公开内容、搜索、地图、规则行程、账户与咨询入口 | 公开内容可 CDN/Next 缓存；用户数据私有 |
| `admin` | 内容 CRUD、复杂表单、翻译、发布、咨询、权限与审计 | 默认 `no-store`，禁止搜索引擎索引 |

Next.js 只负责页面渲染和交互，不承担核心业务后端。Route Handler 仅用于健康检查、框架认证回调或必须由 Next.js 处理的协议适配；业务读写统一进入 Go API。

### 6.2 前端 Module 组织

```mermaid
flowchart TB
    Route["App Router\n路由、布局、Metadata"]
    Feature["业务 Module\ncity、poi、hotel、route、trip"]
    ServerClient["api-client/server-client"]
    BrowserClient["api-client/browser-client"]
    UI["packages/ui\n基础 UI"]
    Go["Go API"]

    Route --> Feature
    Feature --> UI
    Feature --> ServerClient --> Go
    Feature --> BrowserClient --> Go
```

- `app/` 只负责路由、布局、Metadata 和页面组合。
- `features/` 按业务能力组织深 Module；每个 Module 通过小 Interface 暴露页面模型和交互入口。
- 公共页面默认使用 Server Components；只有浏览器交互、地图、表单和局部实时刷新使用 Client Components。
- 服务端请求使用 `server-client`，注入内部 API 地址并转发 Cookie、locale、currency 和 Trace。
- 浏览器请求使用同域 `/api` 的 `browser-client`，由 Nginx 直接转发 Go API。
- 禁止页面自行拼接 API URL、解析自然语言错误或复制后端类型。

### 6.3 前端状态规则

| 状态 | 存放位置 |
|---|---|
| 城市、POI、用户、收藏等业务事实 | Go API/PostgreSQL；客户端只保留查询缓存 |
| 搜索、筛选、排序和分页 | URL Query Parameters |
| 表单 | React Hook Form |
| 弹窗、折叠和当前选择 | React 本地状态 |
| 登录 | Go Session + Secure/HttpOnly Cookie |
| locale/currency | URL、Cookie 和账号偏好 |
| 复杂行程编辑草稿 | 行程 Module 内部状态；证明确有需要后才使用 Zustand |

不建立全局万能 Store，不把业务主数据持久化到 localStorage。

### 6.4 共享包规则

- `packages/ui` 只保存 Button、Input、Dialog、DataTable 基础能力和设计令牌，不保存 POI 编辑器等业务实现。
- `packages/api-client` 只保存 OpenAPI 生成代码、fetch Adapter 和统一错误解析，不保存 React 页面、业务 hooks 或展示模型。
- `packages/config` 保存 TypeScript、ESLint、Tailwind 等通用配置。
- `packages/testing` 保存 MSW、fixtures 和前端测试工具。
- 公网站和后台不能通过共享包相互导入页面级业务代码。

### 6.5 地图 Seam

地图存在两个真实 Adapter：境外地图和境内地图。业务 Module 只依赖统一的 `MapProvider` Interface，传入 WGS84 坐标、标记、边界框和交互事件；SDK 生命周期、坐标显示转换和供应商配置留在 Adapter 内。

## 7. 后端架构

### 7.1 Go 模块化单体

```mermaid
flowchart TB
    HTTP["HTTP Transport\nOpenAPI、auth、错误映射"]
    Job["Job Transport\nOutbox、定时任务"]

    subgraph Modules["业务 Module"]
        Identity["identity"]
        Content["content"]
        Discovery["discovery"]
        Travel["travel"]
        Consultation["consultation"]
        Platform["platform"]
    end

    Ports["外部 Interface\nObjectStore、MapProvider、Mailer、SearchIndex"]
    DB[("模块拥有的 SQL 与表")]

    HTTP --> Identity
    HTTP --> Content
    HTTP --> Discovery
    HTTP --> Travel
    HTTP --> Consultation
    Job --> Content
    Job --> Discovery
    Job --> Platform

    Content --> Identity
    Identity --> Platform
    Discovery --> Content
    Travel --> Identity
    Consultation --> Identity
    Content --> Platform
    Travel --> Platform
    Consultation --> Platform

    Identity --> DB
    Content --> DB
    Discovery --> DB
    Travel --> DB
    Consultation --> DB
    Platform --> DB
    Discovery --> Ports
    Platform --> Ports
```

### 7.2 Module 职责

| Module | 拥有的能力 |
|---|---|
| `identity` | 用户、管理员、Session、RBAC、验证码和安全事件 |
| `content` | 城市、POI、酒店、交通枢纽、路线、指南、FAQ、字典、翻译和发布 |
| `discovery` | 全局搜索、别名、地图、附近查询和探索聚合 |
| `travel` | 收藏、规则行程、保存行程、足迹和分享 |
| `consultation` | 咨询提交、去重、分配、状态、活动和公开回执 |
| `platform` | 媒体、货币、i18n 基础、审计、幂等、Outbox 和 Job |

依赖规则：

- `cmd` 只装配依赖和管理进程生命周期。
- Transport 只转换协议，不写 SQL、不决定业务状态。
- 跨 Module 写操作调用目标 Module 的 Interface，不能直接修改其表。
- 跨 Module 读取使用目标 Module 查询 Interface 或专用读模型。
- 业务实现不能依赖具体云厂商 SDK；只有 Adapter 实现外部 Interface。
- 不为每张表创建形式化 repository Interface；只在行为真正变化的 Seam 建立 Interface。

## 8. 数据、发布与异步任务

### 8.1 PostgreSQL 所有权

| Schema | 数据 |
|---|---|
| `identity` | 用户、凭据、Session、角色、权限 |
| `content` | 城市、POI、酒店、交通枢纽、路线、指南、FAQ、翻译、发布版本 |
| `discovery` | 搜索文档、别名、探索聚合和索引状态 |
| `travel` | 收藏、保存行程、行程日、足迹和分享 |
| `consultation` | 咨询、分配、状态历史和内部备注 |
| `platform` | 媒体、汇率、审计、幂等键、Outbox 和 Job |

所有 Schema 使用一个全局 migration 序列。每个 Module 管理自己的 sqlc 查询和生成代码。

### 8.2 内容发布

```mermaid
sequenceDiagram
    actor Editor as 管理员
    participant Admin as Next.js Admin
    participant API as Go API
    participant DB as PostgreSQL
    participant Worker as Go Worker
    participant Cache as Search / Cache / Sitemap

    Editor->>Admin: 发布内容
    Admin->>API: POST /api/admin/v1/.../publish
    API->>DB: BEGIN + 锁定当前版本
    API->>DB: 校验并生成发布快照
    API->>DB: 写审计与 Outbox
    API->>DB: COMMIT
    API-->>Admin: publicationVersion
    Worker->>DB: 领取 Outbox
    Worker->>Cache: 更新索引与失效缓存
    Worker->>DB: 标记传播完成或重试
```

- 发布接口成功表示数据库发布版本已经生效。
- 搜索、探索、缓存和 Sitemap 的传播状态单独跟踪。
- 外围传播失败不回滚内容发布，进入可重试任务并告警。
- 下线立即从公开读接口排除，并触发异步索引和缓存失效。
- Worker 使用 `FOR UPDATE SKIP LOCKED` 安全运行多个实例。
- 所有任务至少处理一次，因此处理器必须使用事件 ID 或业务幂等键去重。

### 8.3 搜索和地图

- V1 搜索使用 PostgreSQL 全文索引、规范化别名和 `pg_trgm`。
- 搜索按语言生成文档，只索引已发布内容。
- 地图、附近、半径和边界框查询使用 PostGIS GiST 索引。
- 独立搜索引擎通过 `SearchIndex` Interface 预留，但不作为 V1 依赖。
- 数据库标准坐标是 WGS84；地图显示坐标转换不覆盖主数据。

## 9. HTTP 契约

### 9.1 OpenAPI

```text
contracts/openapi/
├── public-v1.yaml       # 游客、账户、行程和咨询
├── admin-v1.yaml        # 后台 CRUD、发布、字典和任务
└── common.yaml          # 分页、错误、locale、currency、对象引用
```

- 公开路径：`/api/v1/...`。
- 后台路径：`/api/admin/v1/...`。
- OpenAPI 是请求、响应和错误类型的唯一 HTTP 契约。
- `oapi-codegen` 生成 Go 类型和 strict handler Interface。
- Orval 生成 TypeScript fetch 客户端。
- 生成目录禁止人工修改，CI 重新生成并检查无漂移。
- 写接口接受 `Idempotency-Key`；更新接口接受对象版本并在冲突时返回 `409`。
- 所有响应带 request ID；客户端只依据稳定错误码分支，不解析自然语言。

错误使用 `application/problem+json` 的统一超集：

```json
{
  "type": "https://travel-china.example/problems/validation-error",
  "title": "Validation failed",
  "status": 422,
  "code": "POI_COORDINATE_REQUIRED",
  "messageKey": "errors.poiCoordinateRequired",
  "detail": "Published POI requires valid coordinates.",
  "requestId": "req_...",
  "fieldErrors": [{ "field": "latitude", "code": "required" }],
  "retryable": false
}
```

`messageKey` 必须存在于 13 种语言词典；`detail` 用于诊断，不能包含堆栈、SQL、密钥或敏感数据。可重试错误额外返回建议重试时间。

### 9.2 `packages/api-client`

它不是独立服务，只是生成的 TypeScript SDK 和薄 Adapter：

- `generated/public.ts` 和 `generated/admin.ts`：生成的类型和请求函数。
- `browser-client.ts`：使用同域 `/api`，发送 Cookie、locale 和 currency。
- `server-client.ts`：使用内部 Go 地址，转发 Cookie、request ID 和 Trace。
- `errors.ts`：将统一错误结构转换为前端可处理结果。

页面展示模型、React hooks、权限判断和业务规则不进入这个包。

## 10. 目标 Monorepo 目录

```text
travel-china/
├── apps/
│   ├── web/
│   │   ├── app/
│   │   │   ├── [locale]/
│   │   │   │   ├── (home)/
│   │   │   │   ├── cities/
│   │   │   │   ├── pois/
│   │   │   │   ├── hotels/
│   │   │   │   ├── routes/
│   │   │   │   ├── guides/
│   │   │   │   ├── faq/
│   │   │   │   ├── map/
│   │   │   │   ├── planner/
│   │   │   │   ├── trips/
│   │   │   │   ├── consultation/
│   │   │   │   ├── support/
│   │   │   │   └── account/
│   │   │   ├── sitemap.ts
│   │   │   ├── robots.ts
│   │   │   ├── layout.tsx
│   │   │   └── error.tsx
│   │   ├── features/
│   │   │   ├── city/
│   │   │   ├── poi/
│   │   │   ├── hotel/
│   │   │   ├── route/
│   │   │   ├── guide/
│   │   │   ├── discovery/
│   │   │   ├── planner/
│   │   │   ├── trip/
│   │   │   ├── consultation/
│   │   │   └── account/
│   │   ├── components/
│   │   ├── lib/
│   │   │   ├── api/
│   │   │   ├── auth/
│   │   │   ├── cache/
│   │   │   ├── i18n/
│   │   │   ├── seo/
│   │   │   └── observability/
│   │   ├── public/
│   │   ├── tests/
│   │   ├── next.config.ts
│   │   └── package.json
│   └── admin/
│       ├── app/admin/
│       │   ├── login/
│       │   ├── dashboard/
│       │   ├── cities/
│       │   ├── pois/
│       │   ├── hotels/
│       │   ├── transport-hubs/
│       │   ├── routes/
│       │   ├── guides/
│       │   ├── faq/
│       │   ├── media/
│       │   ├── translations/
│       │   ├── consultations/
│       │   ├── users/
│       │   ├── administrators/
│       │   ├── dictionaries/
│       │   ├── audit-logs/
│       │   └── settings/
│       ├── features/
│       │   ├── auth/
│       │   ├── city-management/
│       │   ├── poi-management/
│       │   ├── hotel-management/
│       │   ├── route-management/
│       │   ├── guide-management/
│       │   ├── media-management/
│       │   ├── publishing/
│       │   ├── translation/
│       │   ├── consultation-management/
│       │   ├── user-management/
│       │   └── system-management/
│       ├── components/
│       ├── lib/
│       ├── tests/
│       ├── next.config.ts
│       └── package.json
├── backend/
│   ├── cmd/
│   │   ├── api/main.go
│   │   ├── worker/main.go
│   │   └── migrate/main.go
│   ├── internal/
│   │   ├── bootstrap/
│   │   ├── transport/
│   │   │   └── http/
│   │   │       ├── publicapi/
│   │   │       ├── adminapi/
│   │   │       └── middleware/
│   │   ├── identity/
│   │   │   ├── app/
│   │   │   ├── domain/
│   │   │   ├── queries/
│   │   │   └── postgres/dbgen/
│   │   ├── content/
│   │   │   ├── app/
│   │   │   ├── domain/
│   │   │   ├── city/
│   │   │   ├── poi/
│   │   │   ├── hotel/
│   │   │   ├── transporthub/
│   │   │   ├── route/
│   │   │   ├── guide/
│   │   │   ├── faq/
│   │   │   ├── publishing/
│   │   │   ├── queries/
│   │   │   └── postgres/dbgen/
│   │   ├── discovery/
│   │   │   ├── app/
│   │   │   ├── search/
│   │   │   ├── geo/
│   │   │   ├── explore/
│   │   │   ├── queries/
│   │   │   └── postgres/dbgen/
│   │   ├── travel/
│   │   │   ├── app/
│   │   │   ├── domain/
│   │   │   ├── queries/
│   │   │   └── postgres/dbgen/
│   │   ├── consultation/
│   │   │   ├── app/
│   │   │   ├── domain/
│   │   │   ├── queries/
│   │   │   └── postgres/dbgen/
│   │   ├── platform/
│   │   │   ├── audit/
│   │   │   ├── currency/
│   │   │   ├── i18n/
│   │   │   ├── idempotency/
│   │   │   ├── media/
│   │   │   ├── analytics/
│   │   │   └── jobs/
│   │   └── adapters/
│   │       ├── objectstore/
│   │       ├── maps/
│   │       ├── mail/
│   │       ├── captcha/
│   │       └── observability/
│   ├── gen/
│   │   ├── publicapi/
│   │   └── adminapi/
│   ├── tests/
│   │   ├── integration/
│   │   └── fixtures/
│   ├── go.mod
│   ├── go.sum
│   ├── sqlc.yaml
│   └── Dockerfile
├── contracts/
│   └── openapi/
│       ├── public-v1.yaml
│       ├── admin-v1.yaml
│       └── common.yaml
├── packages/
│   ├── api-client/
│   │   ├── src/generated/
│   │   │   ├── public.ts
│   │   │   └── admin.ts
│   │   ├── src/browser-client.ts
│   │   ├── src/server-client.ts
│   │   ├── src/errors.ts
│   │   ├── src/index.ts
│   │   └── package.json
│   ├── ui/
│   ├── config/
│   └── testing/
├── db/
│   ├── migrations/
│   ├── seeds/dev/
│   └── README.md
├── deploy/
│   ├── compose/
│   ├── docker/
│   ├── nginx/
│   └── environments/
├── docs/
│   ├── README.md
│   ├── product/
│   │   └── product-requirements.md
│   ├── architecture/
│   │   ├── project-bootstrap.md
│   │   └── system-architecture.md
│   ├── agents/
│   ├── adr/
│   ├── superpowers/plans/
│   └── runbooks/
├── .scratch/
│   ├── README.md
│   └── <effort-slug>/
│       ├── spec.md
│       ├── map.md
│       └── issues/
├── scripts/
│   ├── generate-api.sh
│   ├── verify-generated.sh
│   └── dev-bootstrap.sh
├── .github/workflows/
├── Makefile
├── package.json
├── pnpm-workspace.yaml
├── pnpm-lock.yaml
├── turbo.json
├── .env.example
├── AGENTS.md
├── CONTEXT.md
└── README.md
```

目录规则：

- 根目录不放业务源代码。
- 可部署进程只来自 `apps/` 和 `backend/cmd/`。
- Go 初期只使用 `backend/go.mod`；没有第二个 Go Module 时不创建 `go.work`。
- pnpm/Turbo 管理 TypeScript 工作区，Makefile 统一调度 Go、Node、数据库、代码生成和容器。
- 生成代码禁止手改。
- Secret 由环境注入，仓库只保存 `.env.example`。

## 11. 安全、隐私和权限

- 所有环境强制 HTTPS，配置 CSP 和安全响应头。
- 浏览器 Session 使用 Secure、HttpOnly、合适 SameSite 属性的 Cookie。
- 用户和管理员使用不同登录入口、Cookie 名和会话策略。
- Go API 在每个后台用例检查 RBAC；前端隐藏操作不构成授权。
- 管理员账号、角色和权限分离；权限码及可委派属性由后端注册，系统管理员可组合自定义角色并为账号分配多个角色。
- 受保护的系统管理员角色隐式拥有全部当前和未来权限，不能修改、停用或删除；任何并发操作都必须保留至少一个启用持有人。
- Cookie 写请求实施 CSRF 防护并验证 Origin/Host。
- 密码使用自适应哈希，验证码短期有效、单次使用并限频。
- 上传使用短期签名、类型/大小限制、内容嗅探和异步安全检查。
- 咨询电话、邮箱、IP、位置和旅行需求按敏感个人数据处理，不进入公开缓存或日志。
- 管理员登录、读取敏感数据、导出和全部写操作记录不可变审计。
- 数据库不暴露公网，API 与 Worker 使用不同的最小权限角色。
- Nginx 做 IP 级限流，Go 做账户、操作和资源级限流。

## 12. SEO、缓存和性能

- 公共内容使用 SSR、预渲染或稳定可抓取的 Server Components 输出。
- 每种语言提供 canonical、`hreflang`、Sitemap、Open Graph 和结构化数据。
- 草稿、后台、账号、咨询详情和搜索参数组合禁止索引。
- 城市、POI、酒店、路线和指南可使用 CDN + Next Cache。
- 账户、收藏、行程、咨询和后台响应必须 `private/no-store`。
- 内容发布通过 `publicationVersion` 触发按 tag/path 缓存失效。
- 公共内容页 LCP 目标不超过 2.5 秒。
- 普通读取 API P95 不超过 500 ms；全局搜索 P95 不超过 1 秒。
- 咨询提交在不等待外部通知时 P95 不超过 1 秒。
- 前台初始 JavaScript gzip 目标不超过 500 KB。
- 生产月度可用性目标 99.9%，RPO 不超过 24 小时，RTO 不超过 4 小时。
- 支持 Chrome、Edge、Safari、Firefox 最新版及前两个主要版本。
- 桌面优先，1280px 及以上为主要设计宽度，1024px 可完成核心任务。
- 核心页面满足 WCAG 2.1 AA 基线。

## 13. 部署与演进

### 13.1 初始部署

ICP备案前从香港或新加坡部署单一写区域：

```text
海外 CDN/WAF
    ↓
Nginx
    ├── Next.js Web
    ├── Next.js Admin
    └── Go API

Go Worker ── PostgreSQL/PostGIS
           └─ S3 兼容对象存储
```

ICP备案前不能承诺中国大陆稳定访问。备案和合规确认后，可在大陆增加公开内容和媒体交付平面；默认不复制账户、咨询和管理数据。

### 13.2 横向扩容

- Web、Admin、API 和 Worker 必须无本地持久状态，可直接增加实例。
- Nginx 负责健康检查和实例负载均衡。
- 多 Web 实例且需要跨实例 tag 失效时增加共享 Next Cache。
- 数据库连接预算超过安全上限 70% 时增加 PgBouncer。
- 查询优化后公开读仍使主库峰值 CPU 持续超过 60% 时评估只读副本。
- PostgreSQL 搜索在代表性语料下相关性不合格，或目标负载下 p95 持续超过 300 ms 时评估独立搜索引擎。
- 出现第二个独立部署后端并需要统一服务发现、配额或治理时再引入 Gateway。
- 只有 Module 需要独立扩容、发布、故障隔离且有运维所有者时才拆微服务。

## 14. 全量重写规则

当前 React/Vite 项目只是原型和 UI，不作为正式工程基础。允许参考：

- 页面信息架构。
- 视觉与交互方向。
- PRD 已确认的表单和用户流程。
- 经评审可用的图片、图标等静态素材。

禁止迁入：

- Vite 路由、入口、构建配置和目录组织。
- mock、localStorage 主数据、演示账号和硬编码统计。
- 旧 TypeScript 领域类型、旧 POI 枚举和页面拼装模型。
- 原型鉴权、权限、缓存、数据访问和状态管理。
- 不符合 V1 边界的演示功能。

开始正式工程前先用 Git 保留原型历史和必要截图，然后清理旧运行时代码，从目标目录空建。正式分支不长期保留 `legacy` 应用，不建设双写、兼容路由或数据迁移层。

全量重写不等于一次性提交全部功能。工程仍按生产级纵向切片交付，但每个切片都从正式契约、正式数据库和正式目录开始实现。

## 15. 开工顺序

### 阶段 0：工程骨架

交付：

- 清理 Vite 运行时代码，创建目标 Monorepo 目录。
- 建立 pnpm/Turbo、Go module、Makefile、Docker Compose 和环境配置。
- 创建 `web`、`admin`、`api`、`worker` 四个可构建入口。
- 建立 PostgreSQL/PostGIS、本地对象存储和 migration 流程。
- 建立格式化、lint、类型检查、测试、镜像构建和 CI。

验收：一条命令启动本地依赖和四个进程；空应用可通过 Nginx 访问；CI 从干净环境成功构建。

### 阶段 1：契约与平台底座

交付：

- OpenAPI public/admin/common 契约骨架和双端代码生成。
- 统一配置、日志、Trace、request ID、错误结构和健康检查。
- 身份、管理员、Session、RBAC 和审计。
- 媒体、i18n、货币、幂等、Outbox/Job 和发布框架。
- 数据库 Schema、角色和首批 migration。

验收：管理员可登录，权限越权被拒绝并审计；生成代码无漂移；Worker 可领取、重试和完成测试 Job。

### 阶段 2：第一条生产纵向切片

范围：城市 + 六类 POI + 后台 POI 数据中心。

交付：

- 城市和 POI 正式数据库模型、字典与约束。
- 后台新增、编辑、13 语种、媒体、预览、发布、下线和状态日志。
- 前台城市列表/详情、POI 列表/详情。
- 已发布快照、搜索文档、地图视野、附近查询和缓存失效。
- `objectKind`、六类 `poiCategory` 和酒店/交通排除规则。

验收：完整执行“后台创建 → 翻译 → 发布 → 城市/搜索/地图可见 → 切换语言/币种 → 收藏 → 咨询 → 后台跟进 → 审计”链路；六类 POI 逐类通过字段和不变量测试。

### 阶段 3：其余内容能力

按顺序从零实现：

1. 酒店与交通枢纽。
2. 主题路线。
3. 指南与 FAQ。
4. 首页推荐位和九类探索聚合。
5. 全局搜索、地图体验和 SEO 完整化。

每类公开内容都必须完成后台维护、13 语种、发布、公开读取、搜索、下线和审计闭环。

### 阶段 4：用户与转化闭环

交付：

- 注册、登录、账号安全和个人中心。
- 收藏、足迹、保存行程和游客数据登录合并。
- 伴旅 AI 规则化演示。
- 咨询提交、去重、分配、电话跟进、提醒和公开回执。
- 分享和最小分析事件。

### 阶段 5：上线加固

交付：

- 13 语种关键旅程验收。
- 性能、无障碍、SEO、安全和权限测试。
- 备份、WAL、恢复演练、监控、告警和运行手册。
- 生产镜像、Nginx、域名、CDN/WAF 和发布回滚。
- 香港或新加坡首发环境。

## 16. 测试与上线质量门

### 16.1 测试层级

| 层 | 重点 |
|---|---|
| Go 单元测试 | 状态机、权限、POI 枚举、发布、幂等、语言/货币回退 |
| PostgreSQL 集成测试 | migration、约束、PostGIS、并发发布、Outbox 领取 |
| 契约测试 | public/admin 字段、错误、分页、`objectKind`、生成代码漂移 |
| 前端测试 | 表单、locale、权限可见性、Loading/Empty/Error |
| E2E | 浏览、登录、保存、咨询、后台发布、下线和跟进 |
| 安全测试 | 越权、Session、XSS、注入、CSRF、上传、限流和敏感泄露 |
| 性能测试 | 首页、详情、搜索、地图、咨询和后台任务 |
| 国际化测试 | 13 语种、日期、数字、货币、文本溢出和搜索 |

原 PRD 的“迁移测试”在正式重写中改为“种子/导入验证”：只有被明确选中的原型静态内容需要经过转换、去重、关系、翻译和回滚验证；原型运行时代码不进入迁移测试。

### 16.2 每次生产发布必须通过

1. 可复现依赖安装。
2. TypeScript、Go 静态检查和 lint。
3. 单元、集成、契约和核心 E2E。
4. OpenAPI 及生成代码无漂移。
5. 高危依赖、容器和安全扫描。
6. 数据库 migration 演练和兼容性检查。
7. 13 语种关键流程、性能预算和无障碍关键页。
8. 监控、告警、备份、恢复和应用回滚确认。

## 17. 启动约束

拿本规格启动工程时必须遵守：

1. 先搭骨架和第一条纵向切片，不同时铺开全部页面。
2. 先写或更新 OpenAPI，再生成客户端和 Go Interface，然后实现业务。
3. 数据库使用主键、非空、唯一、检查和索引保护行内不变量，但不创建外键；Go 领域规则在事务内校验引用和聚合不变量，Worker 对引用完整性持续对账，不能只靠前端表单。
4. 前端不直连 PostgreSQL、Supabase Data API 或对象存储管理接口。
5. 公开读取只访问发布快照；后台草稿不进入 CDN、搜索或 Sitemap。
6. 管理员操作、导出、状态变化和发布全部审计。
7. 异步副作用使用 Outbox；请求事务中不等待邮件、索引或图片处理。
8. 不为假设流量加入 Redis、消息 Broker、Gateway、Kubernetes 或微服务。
9. 不复制原型的技术实现；视觉复现也必须使用新 Module、正式契约和真实数据。
10. 一个功能只有同时具备前台、后台、后端、数据、安全、测试和监控闭环后才算完成。

## 18. V1 完成定义

V1 可以上线必须同时满足：

- 游客无需登录即可浏览核心内容、使用规则化规划和提交咨询。
- 注册用户可持久化收藏、足迹、行程和偏好，游客数据可安全合并。
- 城市、六类 POI、独立酒店、交通枢纽、路线、指南和 FAQ 均完成管理、翻译、发布、搜索、下线和审计闭环。
- 13 种语言关键流程无缺失，13 种币种有明确估算和更新时间。
- 酒店、路线、门票和机票不出现真实库存、支付或虚假预订承诺。
- 持有普通管理员内置角色的账号可直接发布但不能管理管理员、角色或权限分配；系统管理员可管理管理员账号与自定义角色但不能删除审计。
- 咨询支持国际电话、时区、联系时段、分配、跟进和公开状态。
- 公开业务事实不永久依赖 localStorage，浏览器不直连数据库。
- 性能、可用性、安全、隐私、无障碍、监控、备份和恢复达到本规格质量门。
