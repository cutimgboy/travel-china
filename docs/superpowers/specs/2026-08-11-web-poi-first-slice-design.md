# Web POI 首期纵向切片设计

Status: approved-design

Date: 2026-08-11

## 1. 目标与交付边界

本设计启动第一条正式 Web 内容切片：Web Shell、13 种 locale 路由、POI 列表与 POI 详情。它以生产 Public API 为事实来源，并同步补深公开 POI 读模型。

本切片不把“能画出页面”当作完成。完成要求是：已发布 POI 从 PostgreSQL 发布快照进入 Go 公开读取，经 OpenAPI 生成客户端和 Web POI Module 后，在可索引的 Server Component 页面中稳定展示；测试 fixture 只存在于测试 Adapter。

明确不包含：城市正式页面、首页推荐、搜索、地图、币种换算、账户、收藏、咨询、分享、媒体上传/转码、发布事件缓存失效、交易、评论和其他后台模块。未来入口在能力可用前保持隐藏，不创建空白页或虚假动作。

## 2. 选择的实现路径

采用“契约优先的纵向切片”。先修正公开读模型，再生成 Go/TypeScript Interface，随后实现 Go 读取、Web Adapter 和页面。

未采用的路径：

- Web 先行、后补契约：能更快展示静态页面，但会让页面围绕不完整 DTO 和生产 fixture 成形，正式接入时仍需重写。
- 等待 Worker/Admin 全部结束：集成风险较低，但 Public POI 读取已经可用，等待会浪费文件重叠很小的并行窗口。

Worker Task09 不阻塞公开契约、页面 Module 和页面测试；它只控制最终“导入/发布后 Web 可见”的真实 Smoke 时点。Admin worktree 不作为实现基线。

真实爬虫内容预计晚于 Web 开发数日到达，也不作为本切片的开工条件。本切片先固定数据库到页面的映射链，并使用明确标记的合成数据完成测试和开发联调。合成内容只能存在于测试 Adapter、开发种子和测试夹具中；生产 Public API 失败时不得回退到它。真实数据到达后必须继续经过“采集记录 → 导入/匹配 → 草稿 → 发布快照 → Public API”，Web 不读取爬虫文件或为其建立第二套 DTO。

## 3. 路由、locale 与 Canonical

正式路由：

```text
/{locale}/pois
/{locale}/pois/{slug}-{uuid}
```

Web route locale 固定为：

```text
en, zh-CN, zh-TW, ja, ko, vi, th, ms, fr, it, id, ru, pt
```

Public API locale 固定为：

```text
en, zh, zh-TW, ja, ko, vi, th, ms, fr, it, id, ru, pt
```

Web POI Module 拥有显式映射，只有 `zh-CN → zh` 不同。路由层不得将任意字符串直接断言成生成的 Locale 类型。

UUID 是永久身份。slug 由当前命中的本地化名称生成，使用 Unicode NFKC、字母数字保留、其他连续字符折叠为连字符；结果为空时使用 `poi`。详情路由从末尾 36 个字符解析 UUID，因此名称和 slug 变化不会破坏定位。请求 slug 与当前 slug 不一致时返回当前 locale 的 Canonical 重定向；Metadata、Open Graph 和页面链接只输出 Canonical URL。

根入口按 `Accept-Language` 选择支持的 locale，无法匹配时使用 `en`。账号偏好和长期 Cookie 同步不在本切片实现。

## 4. 专用公开读模型

当前共享 `PoiSummary/PoiDetail` 同时承载后台聚合与公开读取，公开页面仍需了解媒体资产 ID、翻译数组和内部状态。此 Interface 太浅。本切片为 Public API 建立专用 read DTO，不改写 Admin 聚合模型。

公开 Summary 至少提供：

- `id`、`objectKind=poi`、六类 `poiCategory`。
- 已解析的 locale、名称、摘要和可选地址。
- `city: { id, name }`，只用于当前列表展示，不承诺城市详情路由。
- 可选 WGS84 坐标、人民币参考价、默认全局顺序和更新时间。
- 可选 `cover` 公开媒体描述。

现有 `content.cities` 只有稳定标识和 `code`，没有可展示的多语言名称。本切片新增最小 `content.city_translations` 结构，保存城市、locale 和名称，并为深圳开发种子提供 13 个 locale。公开读取只允许 `online` 城市的可公开名称进入 POI DTO；本切片不借此实现城市 CRUD、城市发布工作流或城市页面。后续城市纵向切片可扩展同一翻译结构和正式发布模型，不改变 POI DTO 的 `city: {id, name}` Interface。

`packages/api-client` 仍是 OpenAPI 生成的 TypeScript 协议客户端，而不是数据库镜像。端到端对齐由四个关口共同保证：migration/SQLC 校验数据库与查询、Go Repository 测试校验查询与领域读模型、Handler/契约测试校验领域映射与 OpenAPI、生成漂移和 Web Adapter 测试校验 OpenAPI 与页面模型。

公开 Detail 在 Summary 基础上提供：

- 描述、SEO 标题/描述、开放时间、电话、设施和六类类型专属字段。
- 排序后的公开图库。
- 当前请求命中的一份本地化内容，不返回全部 13 语种翻译数组。

公开媒体描述提供 `mediaAssetId`、用途、排序、可访问 URL、宽、高和当前 locale 的 alt text。Go 公开读取只选择 ready、权利清晰且被已发布快照引用的媒体。对象存储 `object_key`、管理元数据和全部翻译不进入响应。

媒体 URL 通过 Go 内部 `PublicMediaURLResolver` seam 生成：生产 Adapter 使用受配置约束的公开/CDN base URL，测试 Adapter 使用确定性 URL。页面不得根据资产 ID 或对象存储规则拼接地址。媒体缺失时返回无媒体而不是伪造 URL，Web 使用品牌化无图状态。

内容回退仍为“请求 locale → 内容默认 locale → 平台默认 locale”；DTO 返回实际命中的 locale。公开列表和详情继续只读取不可变发布快照，草稿、下线和软删除对象不可见。

## 5. Web POI Module

`apps/web/features/poi` 是一个深 Module，Interface 只暴露两个用例：

```text
list(query, locale) -> PoiListPage
detail(routeSegment, locale) -> ready(PoiDetailPage) | notFound | redirect(canonicalHref)
```

Interface 包含调用者必须知道的筛选、游标、Not Found、Canonical redirect 和可重试失败语义。其余复杂度留在实现中：

- Web/API locale 映射。
- 生成客户端参数和响应转换。
- `slug-uuid` 构造与 Canonical 比较。
- 公开媒体与无图状态。
- 稳定错误归一化。
- Server Component 缓存策略。

该 seam 有两个真实 Adapter：

- Production HTTP Adapter：使用 `@travel-china/api-client` 的生成操作和 `serverRequestOptions`。
- In-memory Test Adapter：只为 Module/页面/视觉测试提供确定性已发布数据。

测试和调用者都跨同一个 Interface，不为每个页面再创建一层 pass-through repository/hook。生成 DTO 不直接进入 React 展示属性，页面也不复制后端领域类型。

## 6. 页面结构与交互

### 6.1 Web Shell

Shell 使用现有 `@travel-china/ui` 令牌和公网站城市验证切片的视觉语言。只显示品牌、POI 当前入口和语言选择；搜索、币种、登录、收藏和咨询在能力存在前隐藏。详情提供返回 POI 列表的面包屑。

### 6.2 POI 列表

列表为响应式卡片网格，展示封面/无图状态、主类型、名称、城市、摘要、参考价说明和详情链接。首张首屏媒体可预加载，其余懒加载。

当前正式契约支持的筛选包括主类型、城市、菜系、设施、经纬度/半径和游标。筛选只在对应可靠数据与选择源存在时显示；不实现评分、营业状态、票务或客户端当前页伪筛选。筛选和游标始终保存在 URL Query。

### 6.3 POI 详情

详情包含标题/城市/类型、图库、摘要与描述、地址、参考价格、开放时间、电话、设施和六类专属信息。缺失区块自动隐藏。大使馆不展示评分；所有参考价格明确为参考信息。外部链接在新窗口打开并提示离开平台。

收藏、咨询、地图导航、分享海报、票务购买和交易按钮不在本切片出现。它们不能以 disabled 假动作冒充能力。

## 7. 数据流与缓存

```text
App Router 解析 locale / query / slug-uuid
→ POI Module 验证并归一化输入
→ Production HTTP Adapter + generated server client
→ Go Public POI Handler
→ 已发布快照 + 城市/媒体公开读模型
→ POI Module 转换为页面模型
→ Server Component + Metadata 渲染
```

公开 GET 使用 300 秒时间型重新验证。当前发布 Outbox 尚未接搜索/CDN 消费器，因此不声明即时失效；后续消费者可在同一 Module 内增加 tag invalidation，不改变页面 Interface。用户相关或草稿数据不存在于本切片缓存。

## 8. 错误与降级

- 非法 locale：404，不回退到任意支持值。
- 非法 UUID 或不存在/下线 POI：404。
- 过期或错误 slug：重定向当前 Canonical URL。
- 列表无数据：本地化 Empty 状态并保留清除筛选入口。
- Public API 400：显示可修正筛选错误；页面不解析自然语言。
- 网络/5xx：显示本地化可重试状态，保留当前 URL。
- 单张媒体缺失：隐藏该媒体或显示无图状态，不阻断文本内容。
- 内容 locale 回退：按实际命中 locale 渲染，并保持请求 locale URL；不得混合多份翻译。

生产失败绝不回退到城市 fixture 或 POI 测试 Adapter，也不显示成功/已上线以外的错误业务状态。

## 9. 测试与集中质量门

所有行为按 RED→GREEN 实现。

1. 契约与 Go：专用 Public DTO、发布态隔离、locale 回退、城市摘要、媒体权利/URL、六类 POI 和错误映射。
2. Module：13 locale 映射、slug/UUID、Canonical、Query/游标、DTO→页面模型、媒体缺失和稳定错误。
3. 页面：列表 Ready/Loading/Empty/Error、详情 Ready/404、条件区块、链接、Metadata 和可访问性。
4. 视觉：1440×900 的 POI 列表与 POI 详情两张 Playwright 基线；附加 1024px 操作性检查。
5. 纵向 Smoke：真实 Go Public API + 已发布合成 POI，验证列表进入详情、Canonical 和下线后不可见。Task09 整合后再补“导入/发布 → Web 可见”链路，不在活跃 Worker worktree 上实现。

集中质量门包括格式、前端边界、lint、类型、单测、OpenAPI 生成漂移、Go Public/契约/数据库测试、Web 构建、视觉基线和固定 Smoke。最终一次整体审查覆盖契约、Module Interface、SEO、可访问性和生产 fixture 隔离。

## 10. 实施与集成约束

- 一个 `web-poi` effort、一个 ticket、一个最终闭环；内部里程碑不各自创建规格和追踪。
- 设计文档确认后从最新 `main` 建 `codex/web-poi` 独立 worktree。
- 不修改 Admin 或 Worker 活跃 worktree；共享契约变更从最新 `main` 生成，集成时重新生成并解决真实漂移。
- 不把现有城市 fixture 推广为生产数据模式；城市正式页面属于后续独立切片。
- 不创建 Redis、搜索服务、媒体代理服务、Next.js 业务 Route Handler 或全局状态 Store。
