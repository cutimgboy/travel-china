# 旅迹中国全栈架构设计

> 状态：已采纳的总体架构设计
>
> 日期：2026-08-09
>
> 适用范围：V1 及面向 V1.1、V2、V2.1 的可演进基础
>
> 设计输入：[产品 PRD](../product/product-requirements.md)、[领域词汇表](../../CONTEXT.md)

## 1. 结论

旅迹中国采用 **monorepo + 两个 Next.js 应用 + Go 模块化单体 + Go Worker + PostgreSQL/PostGIS 单主库**。公网入口使用 CDN/WAF 和 Nginx；Nginx 同时承担 TLS 终止、同域路由和负载均衡。浏览器、Next.js 服务端渲染和管理后台都通过版本化 Go API 访问业务数据，不直连数据库。

本设计选择“先保持部署简单、在代码内保留清晰模块边界”的路线：V1 不引入微服务、独立 API Gateway、Kafka、Kubernetes、Redis 或多主数据库。服务实例保持无状态，后台任务使用 PostgreSQL Outbox，因此以后可以横向扩容，并在有量化证据时增加共享缓存、只读副本、独立搜索、消息队列或拆分服务。

```mermaid
flowchart LR
    Visitor["全球游客"]
    Operator["内容与客服运营人员"]

    subgraph Edge["公网交付层"]
        DNS["GeoDNS / DNS"]
        CDN["CDN + WAF"]
        Nginx["Nginx\nTLS、路由、限流、负载均衡"]
    end

    subgraph Apps["无状态应用层"]
        Web["Next.js Web × N\nSEO、SSR、RSC"]
        Admin["Next.js Admin × N\n运营后台"]
        API["Go API × N\n模块化单体"]
        Worker["Go Worker × N\n异步任务"]
    end

    subgraph Data["有状态数据层"]
        PG[("PostgreSQL + PostGIS\n单一写主库")]
        Replica[("只读副本\n达到扩容条件后启用")]
        Object["S3 兼容对象存储"]
        Cache[("共享缓存 / Redis\n多实例需要时启用")]
    end

    subgraph External["外围服务适配器"]
        Map["境内 / 境外地图服务"]
        Mail["邮件与验证码"]
        FX["汇率来源"]
        Observability["日志、指标、Trace、告警"]
    end

    Visitor --> DNS --> CDN --> Nginx
    Operator --> DNS
    Nginx --> Web
    Nginx --> Admin
    Nginx --> API
    Web --> API
    Admin --> API
    API --> PG
    API --> Object
    Worker --> PG
    Worker --> Object
    Worker --> Map
    Worker --> Mail
    Worker --> FX
    PG -. "流复制" .-> Replica
    Web -. "扩容阶段" .-> Cache
    API -. "扩容阶段" .-> Cache
    API --> Observability
    Worker --> Observability
```

## 2. 约束与设计目标

### 2.1 已确认约束

- 前台使用 React + Next.js，后台业务服务使用 Go，主数据库使用 PostgreSQL。
- 同时面向海外用户和中国大陆用户；ICP备案完成前采用香港或新加坡首发，不能承诺中国大陆稳定访问。
- 核心业务服务和数据库可自托管；对象存储、邮件、验证码、CDN、监控等外围能力允许使用托管服务。
- 当前交付主体是一个全栈工程师加 AI，因此架构必须减少独立服务数量和日常运维面。
- V1 是内容、发现、规则化行程和咨询平台；真实库存、支付、订单、AI Agent 和社区能力属于后续版本。
- 13 种语言、13 种货币、SEO、地图与附近查询、审核发布、审计和后台任务是基础能力，不是后补功能。

### 2.2 设计目标

1. **单人可维护**：本地一条命令启动，CI 能独立验证前端、Go、契约和数据库迁移。
2. **边界清楚**：按业务模块组织代码和数据所有权，避免按 controller/service/repository 横向堆放。
3. **可横向扩容**：Web、Admin、API、Worker 不依赖本机状态；用户上传、Session 和任务状态均进入共享存储。
4. **发布态稳定**：草稿编辑不影响公开页面，公开 API 只读取已发布快照或已发布读模型。
5. **契约一致**：OpenAPI 是 HTTP 契约的唯一来源，Go 服务端类型和 TypeScript 客户端都由它生成。
6. **按证据演进**：缓存、搜索、消息和微服务都有明确触发条件，不为假设流量预付复杂度。

## 3. 技术栈

| 层 | 选择 | 用途与约束 |
|---|---|---|
| Monorepo | pnpm workspace + Turborepo + 根目录 Makefile | pnpm/Turbo 管理 TypeScript 工作区；Makefile 统一调度 Go、数据库、代码生成和容器命令 |
| 公网站 | Next.js App Router + React + TypeScript | SSR、Server Components、Metadata、Sitemap、结构化数据、按语言路由和静态/增量缓存 |
| 管理后台 | Next.js App Router + React + TypeScript | 独立部署、独立鉴权入口，不继承公网站的 SEO 和公开缓存策略 |
| UI | Tailwind CSS + shadcn/ui 风格的仓库内组件 | 共享设计令牌与无障碍基础组件；业务组合留在各应用内 |
| 前端数据 | Orval 生成的 `api-client`；必要时 TanStack Query | 使用 fetch 客户端；RSC/SSR 优先在服务端请求，仅交互密集、客户端缓存有价值的页面使用 Query |
| 表单与校验 | React Hook Form + Zod | 表单体验和客户端提示；服务端仍以 OpenAPI 与领域规则为最终校验 |
| 国际化 | `next-intl` + 数据库翻译记录 | URL 使用 locale 前缀；内容翻译与 UI 文案分开管理，支持明确的回退链 |
| Go HTTP | Go 当前稳定版 + `net/http` + Chi + `oapi-codegen` | 轻量路由、中间件、严格的生成接口和请求/响应类型；不引入大型 Web 框架 |
| Go 数据访问 | pgx + sqlc + Goose SQL migrations | 直接使用 PostgreSQL 能力；核心查询由 SQL 表达并生成类型安全代码，不使用全功能 ORM |
| 后台任务 | Go Worker + PostgreSQL Outbox/Jobs | 发布后处理、搜索同步、邮件、汇率和媒体任务；通过行锁安全横向扩容 |
| 数据库 | PostgreSQL + PostGIS + `pg_trgm` | 事务主数据、地理查询、基础搜索、审计和任务；初期一个写主库 |
| 文件 | S3 兼容对象存储 | 原图和派生资源；数据库只保存元数据、状态和对象键，不保存大二进制 |
| 入口 | CDN/WAF + Nginx | TLS、静态内容、同域 `/api` 反代、基础限流和应用实例负载均衡 |
| 可观测性 | OpenTelemetry + 结构化日志 + Prometheus 兼容指标 | `trace_id` 贯穿 Next.js、Go API 和 Worker；错误平台作为外围托管服务 |
| 测试 | Vitest、Testing Library、Playwright、`go test`、Testcontainers | 单元、契约、数据库集成和关键用户旅程分层验证 |

依赖版本不写死在设计文档中。实际工程只使用受支持的稳定版本，并由 lockfile、`package.json`、`go.mod` 和自动依赖更新记录精确版本。

## 4. 应用和部署边界

### 4.1 两个 Next.js 应用

`apps/web` 和 `apps/admin` 必须是两个可独立构建、独立扩容、独立发布的应用：

- `web` 面向游客，关注 SEO、首屏性能、国际化、CDN 缓存和公开内容稳定性。
- `admin` 面向运营人员，关注权限、复杂表单、审计和数据新鲜度；默认不允许搜索引擎索引，也不缓存用户相关响应。
- 两个应用共享 `packages/ui`、`packages/config`、`packages/testing` 和生成的 `packages/api-client`，但不共享页面级业务代码。
- Next.js 不是业务后端。Route Handler 只允许处理框架相关能力，例如健康检查、认证回调适配或必要的流式响应；业务读写统一进入 Go API。

### 4.2 Go 模块化单体

V1 只有一个 Go API 部署单元和一个共享相同领域代码的 Worker 部署单元。模块边界存在于代码、数据库所有权和接口中，而不是用网络强行隔开。

```mermaid
flowchart TB
    HTTP["HTTP Transport\nOpenAPI handlers、auth、错误映射"]
    Jobs["Job Transport\nOutbox dispatcher、scheduled jobs"]

    subgraph Modules["业务模块"]
        Identity["identity\n用户、Session、RBAC"]
        Content["content\n城市、POI、酒店、枢纽、路线、指南、FAQ、发布"]
        Discovery["discovery\n搜索、地图、探索聚合"]
        Travel["travel\n收藏、行程、足迹、分享"]
        Consultation["consultation\n咨询、客服流转"]
        Platform["platform\n媒体、i18n、汇率、审计、Outbox"]
    end

    Ports["外部端口\nObjectStore、MapProvider、Mailer、SearchIndex"]
    DB[("模块拥有的 SQL 与表")]

    HTTP --> Identity
    HTTP --> Content
    HTTP --> Discovery
    HTTP --> Travel
    HTTP --> Consultation
    Jobs --> Content
    Jobs --> Discovery
    Jobs --> Platform

    Content --> Identity
    Identity --> Platform
    Travel --> Identity
    Consultation --> Identity
    Discovery --> Content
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

依赖规则：

- `cmd` 只负责装配和进程生命周期，不包含业务规则。
- `transport` 负责协议转换，不写 SQL、不决定业务状态。
- 每个模块通过少量用例接口暴露能力；模块内部实体、SQL 和辅助函数默认不导出。
- 跨模块写操作调用目标模块的用例接口，不能直接修改目标模块的表。
- 跨模块公开读取优先使用目标模块查询接口或专用读模型；禁止形成任意跨表依赖网。
- 只有适配器实现外部端口。业务模块不能依赖具体云厂商 SDK。
- 不为每张表创建形式化 repository 接口；只有需要替换的外部能力、跨模块能力和复杂聚合查询形成稳定接口。

### 4.3 模块职责

| 模块 | 拥有的核心能力 | 允许的直接依赖 |
|---|---|---|
| `identity` | 游客账户、登录、Session、管理员、角色、权限 | `platform` 的审计能力 |
| `content` | 城市、六类 POI、酒店、交通枢纽、路线、指南、FAQ、字典、翻译、审核、发布 | `identity` 操作者、`platform` 媒体/审计/Outbox |
| `discovery` | 全局搜索、别名、地图聚合、附近查询、九类探索聚合 | `content` 的已发布读模型、`platform` |
| `travel` | 收藏、保存行程、规则行程、足迹、分享令牌 | `identity`、`content` 稳定对象引用、`platform` |
| `consultation` | 咨询提交、分配、状态流转、备注、通知 | `identity`、`content` 稳定对象引用、`platform` |
| `platform` | 媒体、语言与货币基础设施、汇率、审计、幂等键、Outbox/Job | 不依赖业务模块 |

V2 的票务、库存、订单和支付应先作为新的内部模块加入；只有当它们需要独立扩容、独立发布或更强隔离时才拆为服务。V2.1 的 AI 编排也应通过工具接口调用这些模块，不能绕过业务规则直接访问表。

## 5. API 契约和 `api-client`

### 5.1 契约布局

- `contracts/openapi/public-v1.yaml`：游客可用的公开内容、发现、账户、行程和咨询接口。
- `contracts/openapi/admin-v1.yaml`：运营后台 CRUD、审核、发布、字典和任务状态接口。
- `contracts/openapi/common.yaml`：分页、错误、语言、货币、对象引用等共享 schema。
- 对外路径使用 `/api/v1/...`，后台路径使用 `/api/admin/v1/...`。
- 破坏性变化必须产生新 API 版本；新增可选字段可在原版本演进。

```mermaid
flowchart LR
    Contract["OpenAPI YAML\n唯一 HTTP 契约"]
    GoGen["oapi-codegen"]
    TSGen["Orval\nfetch client generator"]
    GoTypes["Go server types\nstrict handler interfaces"]
    TSClient["packages/api-client\n类型、请求函数、错误解析"]
    API["Go API 实现"]
    Web["Web / Admin"]
    Check["CI drift check"]

    Contract --> GoGen --> GoTypes --> API
    Contract --> TSGen --> TSClient --> Web
    Contract --> Check
    GoTypes --> Check
    TSClient --> Check
```

`packages/api-client` 不是独立服务，也不承载业务逻辑。它是由 OpenAPI 自动生成的 TypeScript SDK，并提供极薄的手写入口：

- 暴露与后端一致的请求参数、响应和错误类型。
- 自动拼接路径、序列化 Query、发送 Cookie/Token、解析统一错误。
- 分开提供浏览器客户端和 Next.js 服务端客户端，以注入不同的 base URL、Cookie 和 Trace header。
- 生成目录禁止人工修改；业务展示模型和 React hooks 放在应用内，不能塞回客户端包。

### 5.2 统一错误模型

所有 API 错误返回 `application/problem+json` 风格结构，至少包含：

```json
{
  "type": "https://travel-china.example/problems/validation-error",
  "title": "Validation failed",
  "status": 422,
  "code": "POI_COORDINATE_REQUIRED",
  "detail": "Published POI requires valid coordinates.",
  "requestId": "req_...",
  "fieldErrors": [{ "field": "latitude", "code": "required" }]
}
```

`code` 是客户端分支判断的稳定值，`detail` 用于调试或翻译后的用户提示，不能让前端解析自然语言来判断错误。

### 5.3 幂等和并发控制

- 创建咨询、发布、上传确认等可重试写请求接受 `Idempotency-Key`。
- 后台编辑使用版本号或 `updatedAt` 条件更新；冲突返回 `409`，不能静默覆盖其他运营人员的改动。
- Job 处理器必须幂等；失败使用指数退避，达到上限后进入可查询的失败状态并告警。

## 6. 数据架构

### 6.1 单库、模块所有权

初期使用一个 PostgreSQL 集群和一个写主库。数据库按逻辑 schema 区分所有权：

| Schema | 所有数据 |
|---|---|
| `identity` | 用户、凭据、Session、角色、权限 |
| `content` | 城市、POI、酒店、交通枢纽、路线、指南、FAQ、字典、翻译、发布版本 |
| `discovery` | 搜索文档、别名、聚合读模型和索引状态 |
| `travel` | 收藏、保存行程、行程日、足迹、分享 |
| `consultation` | 咨询、分配、状态历史、内部备注 |
| `platform` | 媒体、汇率、审计、幂等键、Outbox、Job |

SQL migration 仍按一个全局序列执行，保证跨 schema 变更原子和顺序稳定。每个模块只维护自己目录中的 sqlc 查询；数据库权限在生产环境限制 API、Worker 和只读任务可执行的操作。

所有业务 schema 都不创建 `FOREIGN KEY` / `REFERENCES` 约束。关系字段继续使用稳定 UUID，并按访问路径建立 B-tree 或 GiST 索引；主键、非空、唯一、检查和排除约束继续保护行内不变量。拥有数据的 Go Module 在同一事务内验证引用对象存在、未软删除且符合类型规则，删除流程显式检查依赖，Worker 定期执行孤儿引用对账。数据库不执行级联删除；硬删除只能经过保留期和依赖扫描。完整理由见 [ADR-0001](../adr/0001-no-database-foreign-keys.md)。

### 6.2 内容对象边界

- POI 固定为 `attraction`、`restaurant`、`museum`、`shopping`、`experience`、`embassy` 六种主类型。
- 酒店是独立内容对象，不是 POI；交通枢纽也是独立辅助对象。
- 搜索、地图、收藏等联合结果必须返回 `objectKind`；POI 额外返回 `poiCategory`。
- POI 通用字段保存在主表，强类型专属字段使用受约束列或一对一扩展表，不能退化为无约束 JSON。
- 探索分类是展示规则，不改写 POI 主类型、受控字典引用和全局排序。
- WGS84 是数据库中的标准坐标。境内地图展示需要的坐标转换由地图适配器完成，不覆盖主数据。
- 金额保存为定点数和 ISO 4217 币种，不能使用浮点数；时间点保存 UTC，城市和行程保留 IANA 时区。

### 6.3 草稿、发布和公开读模型

后台编辑表和公开发布读模型分离。发布操作在同一数据库事务中完成：

1. 验证对象、翻译完整度、引用有效性、坐标和状态不变量。
2. 生成不可变的发布版本和面向 API/SEO 的快照。
3. 原子切换当前发布版本指针。
4. 写入审计日志和 Outbox 事件。
5. 提交后由 Worker 更新搜索文档、刷新缓存并执行外围通知。

发布接口成功表示新的数据库发布版本已经生效；搜索、探索聚合和 CDN 传播状态通过 `publicationVersion` 单独跟踪。后台在传播完成前显示“发布处理中”，外围同步失败不回滚已经提交的内容版本，而是进入可重试任务和告警。

```mermaid
sequenceDiagram
    actor Editor as 运营人员
    participant Admin as Next.js Admin
    participant API as Go API
    participant DB as PostgreSQL
    participant Worker as Go Worker
    participant CDN as CDN / Next Cache

    Editor->>Admin: 审核并发布内容
    Admin->>API: POST /api/admin/v1/.../publish
    API->>DB: BEGIN + 锁定当前版本
    API->>DB: 校验并写发布快照
    API->>DB: 写审计日志与 Outbox
    API->>DB: COMMIT
    API-->>Admin: 返回 publicationVersion
    Worker->>DB: 锁定并领取 Outbox 任务
    Worker->>DB: 更新搜索/探索读模型
    Worker->>CDN: 按 tag/path 失效缓存
    Worker->>DB: 标记任务完成
```

公开 API 不读取未发布草稿。内容下线也生成新版本并触发缓存失效；旧版本保留用于审计和必要的回滚，但回滚本身仍产生一次新发布操作。

### 6.4 Outbox 和后台任务

业务写入与 Outbox 事件在同一事务中提交，避免“数据库成功但消息丢失”。Worker 使用 `FOR UPDATE SKIP LOCKED` 领取任务，因此可运行多个实例。V1 任务包括：

- 内容发布后的搜索/探索读模型更新和缓存失效。
- 图片转码、缩略图、元数据提取和安全检查。
- 咨询邮件通知及重试。
- 汇率定时抓取、校验和生效。
- 失效引用、缺失翻译、失败任务和数据质量扫描。

Outbox 只承诺至少一次处理；每个处理器用事件 ID 或业务幂等键去重。长任务只保存对象键和业务 ID，不在消息行中保存大文件。

### 6.5 搜索和地图

V1 的搜索由 PostgreSQL 实现，并通过 `SearchIndex` 端口隔离：

- 每个可搜索对象生成按语言拆分的规范化搜索文档和别名。
- 空格分词语言使用 PostgreSQL 全文索引；名称、拼音、别名和不适合内建分词的文本使用 `pg_trgm`。
- 搜索结果统一返回 `objectKind`、稳定 ID、locale、匹配原因和跳转信息。
- 附近、半径、边界框和地图视野查询使用 PostGIS GiST 索引。
- Dedicated search engine 只在第 14 节的触发条件满足时引入；替换的是 `SearchIndex` 适配器，不改变业务对象模型。

## 7. 请求和数据流

### 7.1 公共页面读取

```mermaid
sequenceDiagram
    actor User as 游客
    participant Edge as CDN / Nginx
    participant Web as Next.js Web
    participant API as Go API
    participant DB as PostgreSQL / Replica

    User->>Edge: GET /en/cities/beijing
    alt CDN 命中
        Edge-->>User: HTML + 静态资源
    else CDN 未命中
        Edge->>Web: 页面请求
        Web->>API: GET /api/v1/cities/beijing
        API->>DB: 读取已发布版本
        DB-->>API: 本地化读模型
        API-->>Web: JSON + ETag/Cache-Control
        Web-->>Edge: SSR HTML + cache tags
        Edge-->>User: 页面
    end
```

游客浏览的公开 GET 可以使用 CDN 和条件请求。账户、收藏、行程、咨询以及后台接口必须返回私有缓存策略，禁止 CDN 缓存用户数据。

### 7.2 同域入口路由

生产环境由 Nginx 暴露统一域名：

| 路径 | 上游 |
|---|---|
| `/api/*` | Go API 实例池 |
| `/admin/*` | Next.js Admin 实例池 |
| `/_next/*`、公开页面和资源 | Next.js Web 实例池或 CDN |
| `/media/*` | 对象存储/CDN 签名或公开资源域名 |

同域路由减少 CORS 和跨站 Cookie 复杂度。Nginx 只处理基础设施职责，不包含业务授权、字段校验或业务路由规则。

### 7.3 登录与访客数据合并

- Web Session 使用带 `Secure`、`HttpOnly`、合适 `SameSite` 属性的 Cookie，服务端 Session 存入 PostgreSQL。
- 匿名收藏或规则行程使用随机访客 ID；登录时由 `travel` 模块执行幂等合并并记录归属变化。
- 管理员使用独立登录入口、独立 Cookie 名和更短 Session 生命周期；权限由 Go API 的 RBAC 在每个后台用例上检查。
- 管理员账号、角色与权限分离；权限码及其可委派策略由代码定义，角色与多角色分配由 `identity` 数据维护。受保护的系统管理员角色隐式拥有全部当前和未来权限，完整理由见 [ADR-0002](../adr/0002-code-defined-permissions-data-defined-roles.md)。
- 浏览器中的 UI 隐藏不是授权。Admin API 必须重新验证角色、对象状态和字段级规则。

## 8. 目标 Monorepo 目录

Monorepo 适合本项目，因为一次功能变更经常同时涉及 OpenAPI、Go、数据库 migration、Web 和 Admin。把它们放在同一提交中可以做原子评审和 CI 校验，也便于 AI 在统一上下文中完成纵向切片。共享的是契约、基础 UI 和工具配置，不共享业务状态；Web、Admin、API、Worker 仍分别构建镜像和部署，因此未来拆仓库不会成为扩容前提。

```text
travel-china/
├── apps/
│   ├── web/                         # 公网站 Next.js
│   │   ├── app/
│   │   │   ├── [locale]/            # 13 种语言的路由树
│   │   │   ├── sitemap.ts
│   │   │   └── robots.ts
│   │   ├── features/                # 页面级业务功能
│   │   ├── components/              # Web 专用组件
│   │   ├── lib/                     # server client、SEO、cache、i18n
│   │   ├── public/
│   │   ├── tests/
│   │   ├── next.config.ts
│   │   └── package.json
│   └── admin/                       # 运营后台 Next.js
│       ├── app/admin/
│       ├── features/                # POI、酒店、路线、咨询等后台功能
│       ├── components/
│       ├── lib/                     # auth、permissions、admin client
│       ├── tests/
│       ├── next.config.ts
│       └── package.json
├── backend/
│   ├── cmd/
│   │   ├── api/main.go              # API 进程装配
│   │   ├── worker/main.go           # Worker 进程装配
│   │   └── migrate/main.go          # Goose 迁移命令入口
│   ├── internal/
│   │   ├── bootstrap/               # 配置、依赖装配、生命周期
│   │   ├── transport/
│   │   │   └── http/
│   │   │       ├── publicapi/       # public-v1 生成接口与薄 handler
│   │   │       ├── adminapi/        # admin-v1 生成接口与薄 handler
│   │   │       └── middleware/      # auth、trace、日志、限流、恢复
│   │   ├── identity/
│   │   │   ├── app/                 # 登录、Session、RBAC 用例
│   │   │   ├── domain/
│   │   │   ├── queries/             # 本模块 sqlc SQL
│   │   │   └── postgres/dbgen/       # 本模块 sqlc 生成代码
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
│   │   │   └── jobs/
│   │   └── adapters/
│   │       ├── objectstore/
│   │       ├── maps/
│   │       ├── mail/
│   │       ├── captcha/
│   │       └── observability/
│   ├── gen/                          # Go 生成代码；禁止手改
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
│   ├── api-client/                   # OpenAPI 生成的 TypeScript SDK
│   │   ├── src/generated/            # 禁止手改
│   │   │   ├── public.ts
│   │   │   └── admin.ts
│   │   ├── src/browser-client.ts     # 注入浏览器 fetch
│   │   ├── src/server-client.ts      # 转发 Cookie/Trace 的服务端 fetch
│   │   ├── src/errors.ts
│   │   ├── src/index.ts
│   │   └── package.json
│   ├── ui/                           # 设计令牌和通用基础组件
│   ├── config/                       # eslint、TypeScript、Tailwind 配置
│   └── testing/                      # 前端 fixtures、MSW、测试工具
├── db/
│   ├── migrations/                   # 全局顺序 SQL migration
│   ├── seeds/dev/                    # 仅开发环境演示数据
│   └── README.md
├── deploy/
│   ├── compose/                      # 本地与单机环境
│   ├── docker/                       # 镜像构建辅助
│   ├── nginx/                        # 路由、TLS、限流、LB 配置
│   └── environments/                 # 环境模板，不保存 secret
├── docs/
│   ├── README.md                     # 文档索引与阅读顺序
│   ├── product/
│   │   └── product-requirements.md
│   ├── architecture/
│   │   ├── project-bootstrap.md
│   │   └── system-architecture.md
│   ├── agents/
│   ├── adr/                          # 仅在真实决策需要时创建记录
│   ├── superpowers/plans/
│   └── runbooks/
├── .scratch/                         # 活动实施规格与 tickets
├── scripts/
│   ├── generate-api.sh
│   ├── verify-generated.sh
│   └── dev-bootstrap.sh
├── .github/workflows/
├── Makefile                           # 跨 Go/Node/DB 的统一入口
├── package.json                       # 只放工作区脚本和工具
├── pnpm-workspace.yaml
├── pnpm-lock.yaml
├── turbo.json
├── .env.example
├── AGENTS.md
├── CONTEXT.md
└── README.md
```

### 8.1 目录约束

- 根目录不能堆业务源代码；可部署应用只在 `apps/` 和 `backend/cmd/`。
- `packages/ui` 只包含通用基础组件，不把城市页、POI 表单等业务功能抽成共享“大组件”。
- `packages/api-client/src/generated` 和 `backend/gen` 由 CI 校验无漂移，任何人工修改都会被下一次生成覆盖。
- Go 初期只使用 `backend/go.mod` 一个 module；没有第二个 Go module 时不创建无意义的 `go.work`。
- TypeScript 工具链不接管 Go 构建。Turbo 负责 JS 任务缓存，Makefile 负责跨语言编排。
- Secret 由部署平台注入；仓库只保存带注释的 `.env.example` 和非敏感环境模板。

## 9. 安全设计

- 密码使用经过评审的自适应哈希参数；重置令牌、验证码和 API 密钥只保存不可逆摘要或加密值。
- Session 可撤销、可过期并记录最近活动；修改密码、禁用管理员或角色变更时使相关 Session 失效。
- 角色权限、角色状态或账号角色关系发生变化时，受影响管理员的既有 Session 必须在同一事务撤销；系统管理员不变量通过并发安全的事务检查保护。
- Cookie 鉴权的状态变更接口实施 CSRF 防护；同时验证 `Origin`/`Host`，后台使用更严格策略。
- Nginx 提供 IP 级基础限流，Go 提供账户、操作和资源级限流。多 API 实例且需要全局准确限流时再启用共享 Redis。
- 管理后台所有创建、修改、审核、发布、下线和权限操作写不可变审计日志，包含操作者、对象、前后版本、请求 ID、IP 和时间。
- 上传使用短期签名、MIME 与大小白名单、内容嗅探和异步安全检查；未通过处理的对象不可公开。
- 咨询、账户和内部备注属于私有数据，不进入公开快照、CDN、搜索索引或客户端日志。
- 数据库不暴露公网；API 与 Worker 使用不同数据库角色并遵循最小权限。
- 外部地图、邮件、验证码和汇率响应先经过适配器校验，不能直接作为可信领域数据写入。

## 10. 国际化、地图和多区域交付

### 10.1 国际化

- URL 采用 `/{locale}/...`，默认语言和 canonical/hreflang 规则由 Web 集中维护。
- UI 文案进入代码词典；城市、POI、路线等运营内容进入数据库翻译表，两者不能混用。
- 语言回退链固定为“请求语言 → 内容默认语言 → 平台默认语言”；响应返回实际命中的 locale，避免界面误认为已完整翻译。
- 货币转换只用于参考展示，保留原始金额、币种、汇率版本和换算时间；V1 不产生锁价或结算语义。

### 10.2 地图适配

应用内部只使用统一的 `MapProvider` 接口和 WGS84 主坐标。根据部署区域和用户访问路径选择境内或境外地图提供商，地址搜索、瓦片、路线和坐标转换都留在适配器中。这样可以更换供应商，也不会让 GCJ-02 等展示坐标污染内容主数据。

### 10.3 分阶段部署

```mermaid
flowchart LR
    subgraph Phase1["阶段 1：ICP备案前"]
        GlobalCDN["海外 CDN/WAF"] --> HK["香港或新加坡\nNginx + Web/Admin/API/Worker"]
        HK --> Primary[("单一 PostgreSQL 主库")]
        HK --> Object["对象存储"]
    end

    subgraph Phase2["阶段 2：ICP备案及合规确认后"]
        ChinaCDN["中国大陆 CDN/交付入口"] --> ChinaWeb["大陆 Web 交付节点"]
        PublicCopy["公开内容快照与媒体副本"] --> ChinaWeb
        GlobalCDN2["海外 CDN/交付入口"] --> GlobalApps["海外应用节点"]
        GlobalApps --> Primary2[("单一写主库")]
        Primary2 --> PublicCopy
    end

    subgraph Phase3["阶段 3：容量扩展"]
        LB["Nginx 负载均衡"] --> WebN["Web × N"]
        LB --> APIN["API × N"]
        APIN --> Pool["连接池 / PgBouncer"]
        Pool --> Primary3[("写主库")]
        Primary3 -.-> ReadReplica["只读副本"]
        APIN -.-> Redis["共享缓存 / 限流"]
    end
```

阶段 2 默认只向大陆交付平面复制公开、已发布、可缓存的内容和媒体。账户、咨询、管理后台及其他私有数据是否落地或跨境传输，必须在部署前根据当时的法律、备案、云服务和数据分类结果决定；本架构不通过技术图假设其自动合规。

同一 Git commit 构建同一组镜像和静态制品，通过环境配置选择域名、CDN、地图、对象存储和外围服务。禁止维护“大陆版业务代码”和“海外版业务代码”两条长期分叉。

## 11. Nginx、Gateway 和扩容关系

初期 Nginx 已能满足入口需求：

- TLS 终止、HTTP/2/HTTP/3 能力按运行环境开启。
- `/api`、`/admin`、Web 与静态资源路由。
- Web/API 多实例的健康检查和负载均衡。
- 请求体限制、超时、基础 IP 限流、安全头和访问日志。
- 生成或透传 `request_id`、`traceparent` 和真实客户端地址。

初期不叠加独立 Gateway。出现第二个独立部署的后端服务，并且确实需要统一服务发现、细粒度路由、集中认证、租户配额或 API 产品治理时，再在 Nginx 后或云入口处引入 Gateway。Gateway 仍不能拥有业务权限规则或聚合业务数据。

## 12. 可观测性和运行保障

### 12.1 信号

- **日志**：JSON 结构化日志，包含时间、级别、服务、版本、环境、request/job ID、trace ID、路由、状态码和耗时；禁止记录密码、Token、完整咨询内容。
- **指标**：请求量、错误率、延迟、实例资源、数据库连接与慢查询、缓存命中率、Outbox 积压、Job 失败、发布耗时和第三方调用质量。
- **Trace**：Next.js 服务端请求、Go Handler、SQL、Worker 和外部适配器保持同一 trace 上下文。
- **健康检查**：`/health/live` 只检查进程；`/health/ready` 检查接收流量所需依赖。部署系统不能因短暂外围服务故障重启核心 API。

### 12.2 备份与恢复

- PostgreSQL 执行自动基准备份和 WAL 归档；恢复演练在非生产环境定期执行。
- 对象存储开启版本控制或等价保护，数据库记录与对象清理采用延迟删除。
- migration 在部署前备份并做向前兼容；应用采用“扩展 → 回填 → 切换 → 收缩”的多步变更，避免滚动发布期间新旧实例互相破坏。
- 发布快照、审计日志和任务历史设置明确保留策略；隐私数据删除通过审计过的专用流程执行。

## 13. 测试和 CI/CD

### 13.1 测试分层

| 层 | 必须覆盖的内容 |
|---|---|
| Go 单元测试 | 领域状态机、权限、发布规则、幂等、语言/货币回退 |
| PostgreSQL 集成测试 | migration、sqlc 查询、PostGIS 距离、并发发布、Outbox 领取 |
| 契约测试 | OpenAPI 校验、生成代码无漂移、错误模型、公开/后台鉴权边界 |
| 前端组件测试 | 表单、locale、权限可见性、错误与空状态 |
| E2E | 游客搜索与查看、匿名保存后登录合并、提交咨询、后台审核发布、前台看到新版本 |
| 容量测试 | 热门公开读、地图视野、搜索、发布风暴、Worker 积压恢复 |

### 13.2 CI 顺序

1. 格式化、lint、TypeScript 类型检查和 `go vet`。
2. 校验 OpenAPI 并重新生成客户端/服务端代码，确认工作区没有 diff。
3. 启动临时 PostgreSQL/PostGIS，执行全部 migration 和集成测试。
4. 运行前端、Go 和契约测试。
5. 构建 Web、Admin、API、Worker 镜像。
6. 对关键路径执行 Playwright smoke test。
7. 只从已验证的同一 commit 产出各区域制品，并记录 migration 与应用版本。

生产部署先执行兼容性 migration，再滚动 API/Worker，最后切换 Web/Admin；发布后运行 smoke test，失败时回退应用版本。数据库回退优先采用前向修复，不能依赖危险的自动向下 migration。

## 14. 演进触发条件

| 能力 | 初始方案 | 引入条件 |
|---|---|---|
| Web/API 横向扩容 | 各 1 个实例 | 可用性需要滚动部署，或单实例在峰值持续超过 60% CPU/内存并经压测确认 |
| 共享 Next.js 缓存 | 单实例本地缓存 + CDN | Web 达到 2 个实例且需要跨实例一致的按 tag 失效 |
| Redis | 不启用 | 多实例需要严格全局限流、短期共享状态或热点缓存；先证明 PostgreSQL/CDN 不能满足 |
| PgBouncer | 应用连接池 | 实例扩容后连接预算超过主库安全上限的 70% |
| PostgreSQL 只读副本 | 单一写主库 | 索引和查询优化完成后，公开读仍使主库峰值 CPU 持续超过 60%，或读延迟不能达到产品目标 |
| 独立搜索引擎 | PostgreSQL FTS + `pg_trgm` | 代表性 13 语言语料的相关性验收失败，或目标负载下搜索 p95 持续超过 300 ms 且 SQL/索引优化无效 |
| 外部消息队列 | PostgreSQL Outbox/Jobs | 任务吞吐使数据库成为瓶颈，或需要多消费者流、长保留、跨服务事件回放 |
| 独立 API Gateway | Nginx | 出现至少两个独立部署的后端服务，并需要统一服务发现、配额或 API 治理 |
| 微服务拆分 | Go 模块化单体 | 模块同时满足独立发布/扩容/故障隔离需求，并有清楚数据所有权和可承担其运维的团队 |
| Kubernetes | Compose/虚拟机或托管容器 | 服务和实例数量让现有部署方式无法可靠完成调度、滚动发布和自愈，且团队能承担集群运维 |
| 多区域写入 | 单一写主库 | 业务证明必须进行低延迟区域写入，并完成冲突模型、数据合规和灾备复杂度评审 |

这些条件是进入容量测试和技术评审的门槛，不代表达到单个数值后自动上线新组件。每次演进应记录 ADR、压测证据、故障模式和回退方案。

## 15. 全量重写与原型参考边界

当前 React/Vite 项目只是产品原型和 UI 展示，不承担线上流量，没有需要保留的生产数据、兼容接口或持续运行约束。因此正式工程采用 **greenfield 全量重写**：不把 Vite 项目渐进改造成 Next.js，也不在新旧架构之间建设兼容层。

原型只作为以下内容的参考：

- 页面信息架构、视觉方向和已确认的交互行为。
- PRD 已采纳的运营表单、字段展示和用户流程。
- 经评审仍适用的图片、图标等静态素材。

以下实现不得迁入正式工程：

- Vite 路由、应用入口、构建配置和目录组织。
- mock service、localStorage 主数据、演示账号和硬编码统计数据。
- 旧 TypeScript 领域类型、旧 POI 枚举和直接面向页面拼装的数据模型。
- 原型中的鉴权、权限、缓存、数据访问和状态管理实现。
- 只为演示效果存在、但不符合 PRD 版本边界的页面和功能。

重写实施顺序如下：

1. 在开始删除旧代码前，用 Git 提交保留原型历史，并把关键页面整理成可验收的截图或交互清单；正式分支不长期保留 `legacy` 应用。
2. 清理原型运行时代码，从空的目标目录建立 monorepo、两个 Next.js 应用、Go API/Worker、OpenAPI 和 PostgreSQL/PostGIS 基础设施。
3. 先完成身份、媒体、国际化、数据库 migration、统一错误、审计、Outbox 和发布框架等公共底座。
4. 从零实现“城市 + POI 列表/详情 + 后台 POI 数据中心”第一条生产级纵向切片，用它验证 13 语言、PostGIS、发布快照和生成客户端。
5. 按 PRD 优先级继续从零实现酒店、交通枢纽、路线、指南、FAQ、搜索/地图、规则行程和咨询；每个模块直接使用正式契约和真实数据库。
6. 新页面以 PRD、领域词汇表和验收清单为准复现或改进 UI，不以旧组件代码是否容易复用为设计约束。

“全量重写”指不继承原型的技术架构和运行时代码，不代表把所有功能堆到一次提交中。正式工程仍按可验证的纵向切片交付，以便尽早发现领域模型、契约和部署问题，但不存在新旧系统并行迁移阶段。

## 16. 明确不采用的方案

| 方案 | 不采用原因 |
|---|---|
| 在现有 Vite 原型上渐进改造 | 原型没有生产连续性约束，兼容旧路由、状态和类型只会增加双轨成本；正式工程直接全量重写 |
| 用 Next.js Route Handler 承担全部后端 | 与已确认的 Go 后端冲突，并把 SEO/页面部署与核心业务、Worker 生命周期耦合 |
| V1 直接拆微服务 | 单人团队的部署、调试、契约和数据一致性成本明显高于收益 |
| Nginx 后再固定增加独立 Gateway | 当前只有一个后端部署单元，产生重复跳转和配置面，没有新增治理价值 |
| Kafka/RabbitMQ 作为 V1 前置依赖 | 当前任务量可由事务 Outbox 可靠处理，引入 Broker 会扩大运维面 |
| Redis 作为所有请求必经缓存 | 缓存失效和一致性成本高，CDN、Next 缓存、索引良好的 PostgreSQL 足以支撑起步 |
| Kubernetes 起步 | 服务数量和团队规模不足以抵消集群复杂度 |
| PostgreSQL 多主或全球强一致写 | 冲突、延迟、故障切换和合规复杂度过高，V1 没有对应业务必要性 |
| 浏览器直连数据库或 Supabase Data API | 绕过 Go 领域规则、审计和统一授权，造成两套后端边界 |
| 一张巨型 POI 表承载酒店和交通 | 违反已确认领域模型，产生大量无效字段和错误业务语义 |

## 17. 架构不变量

实现和评审时必须持续检查以下规则：

1. 前端不直连数据库，业务写入只经过 Go 用例。
2. 公开读取不泄露草稿、私有数据或未通过审核的媒体。
3. 酒店和交通枢纽不属于六类 POI；联合结果使用 `objectKind` 区分。
4. OpenAPI 是 HTTP 契约唯一来源，生成代码不手改。
5. 跨模块写入调用目标模块，不能直接改目标模块表。
6. 业务事务和其异步副作用通过 Outbox 衔接。
7. API、Worker 和 Next.js 实例不依赖本地持久状态。
8. Nginx/Gateway 不拥有领域授权和业务编排。
9. 外围供应商通过端口适配，不让云 SDK 进入领域模块。
10. 新基础设施必须由可观测数据和第 14 节的触发条件驱动。

## 18. 参考资料

- [Next.js App Router](https://nextjs.org/docs/app)
- [Next.js self-hosting and multi-instance considerations](https://nextjs.org/docs/app/guides/self-hosting)
- [Go routing enhancements](https://go.dev/blog/routing-enhancements)
- [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen)
- [Orval OpenAPI client generation](https://orval.dev/)
- [sqlc with pgx](https://docs.sqlc.dev/en/stable/guides/using-go-and-pgx.html)
- [PostGIS reference](https://postgis.net/docs/postgis-en.html)
- [PostgreSQL warm standby and read replicas](https://www.postgresql.org/docs/current/warm-standby.html)
- [Nginx HTTP load balancing](https://nginx.org/en/docs/http/load_balancing.html)
- [OpenTelemetry for Go](https://opentelemetry.io/docs/languages/go/)
