# Go 框架一手资料参考：Chi 与 Kratos

研究日期：2026-08-10

研究范围：`go-chi/chi`、`go-kratos/kratos` 及二者直接相关的官方仓库和官方文档。本文只提炼适合 Travel China 首条 POI 后端纵向切片的做法，不改变已经批准的技术栈。

版本基线：Chi 固定到提交 `8b258c7b`；Kratos 固定到已发布的 [`v3.0.0`](https://github.com/go-kratos/kratos/releases/tag/v3.0.0) 提交 `668db92c`；Kratos 官方 layout 固定到提交 `94dbfcc4`；oapi-codegen 的补充核验固定到提交 `7af7735c`。下文尽量使用 commit permalink，避免默认分支后续变化改变结论。

## 结论

- **继续采用 Chi，不切换到 Kratos。** Chi 只占据 HTTP 路由和标准 `net/http` 中间件组合这一条窄边界，正好适合当前的 Go 模块化单体、独立 Worker、pgx/sqlc 和 OpenAPI-first 设计。Chi 官方也把自己定义为轻量、可组合、完全兼容 `net/http` 的路由器，而不是应用框架。[Chi README](https://github.com/go-chi/chi/blob/8b258c7bb28f97a5f2a856ff7ef962578fec9215/README.md)
- **借鉴 Kratos 的生命周期清单、稳定错误原因和生成 transport seam，但不引入 Kratos 运行时。** Kratos `App` 对多个 `Server` 统一执行启动、信号处理和带超时的停止，并提供启动/停止前后 hook；这些是我们自己的 bootstrap 应覆盖的行为。[Kratos `app.go`](https://github.com/go-kratos/kratos/blob/668db92c2c001e9552594ba5a8aede8456af6d7e/app.go) [Kratos `transport.Server`](https://github.com/go-kratos/kratos/blob/668db92c2c001e9552594ba5a8aede8456af6d7e/transport/transport.go)
- **不改变数据架构。** Chi 不管理数据层；Kratos 的官方模板也只是示例性地在 `biz` 中定义 repository、在 `data` 中实现。Travel China 仍由模块用例在事务中维护无外键引用完整性，使用 pgx/sqlc，不为每张表机械创建 repository Interface。[Kratos layout `biz/todo.go`](https://github.com/go-kratos/kratos-layout/blob/94dbfcc4264a6be8e7b6c4929923c1e1f738b980/internal/biz/todo.go) [Kratos layout `data/todo.go`](https://github.com/go-kratos/kratos-layout/blob/94dbfcc4264a6be8e7b6c4929923c1e1f738b980/internal/data/todo.go)

## 对比与项目决定

| 关注点 | Chi 的一手事实 | Kratos 的一手事实 | Travel China 决定 |
|---|---|---|---|
| 启动与依赖装配 | Chi 只创建 `http.Handler`，不提供配置或 DI 容器。[Chi `chi.go`](https://github.com/go-chi/chi/blob/8b258c7bb28f97a5f2a856ff7ef962578fec9215/chi.go) | 官方 layout 先加载配置，再由 Wire 生成装配代码，最后构造 `kratos.App`。[layout `main.go`](https://github.com/go-kratos/kratos-layout/blob/94dbfcc4264a6be8e7b6c4929923c1e1f738b980/cmd/server/main.go) [layout `wire.go`](https://github.com/go-kratos/kratos-layout/blob/94dbfcc4264a6be8e7b6c4929923c1e1f738b980/cmd/server/wire.go) | 在 `internal/bootstrap` 手写显式 composition root；构造函数返回依赖和错误，不引入 Wire、service locator 或全局资源容器。当前规模下手写装配更容易审查生成边界和关闭顺序。 |
| HTTP 路由 | `Route`、`Group`、`Mount` 可组合子路由；middleware 是标准 `func(http.Handler) http.Handler`，按注册顺序包裹。[Chi `Router`](https://github.com/go-chi/chi/blob/8b258c7bb28f97a5f2a856ff7ef962578fec9215/chi.go) [Chi `chain.go`](https://github.com/go-chi/chi/blob/8b258c7bb28f97a5f2a856ff7ef962578fec9215/chain.go) | Kratos HTTP Server 自带 router、请求/响应 codec、middleware matcher 和 transport context，当前 v3 实现建立在 Gorilla Mux 上。[Kratos HTTP `server.go`](https://github.com/go-kratos/kratos/blob/668db92c2c001e9552594ba5a8aede8456af6d7e/transport/http/server.go) [Kratos HTTP `router.go`](https://github.com/go-kratos/kratos/blob/668db92c2c001e9552594ba5a8aede8456af6d7e/transport/http/router.go) | 用 Chi 分开挂载 Public、Admin 和 internal health/metrics Router；不再叠加第二套路由、codec 和 transport context。 |
| 中间件 | 官方提供 RequestID、Logger、Recoverer、Timeout 和可信代理 Client IP 等组件，但都是可选标准中间件。[Chi README middlewares](https://github.com/go-chi/chi/blob/8b258c7bb28f97a5f2a856ff7ef962578fec9215/README.md#middlewares) | Kratos 将 handler 抽象为 `(context, request) -> (reply, error)`，并对 logging、recovery、validate 等提供跨 HTTP/gRPC middleware。[Kratos middleware](https://github.com/go-kratos/kratos/blob/668db92c2c001e9552594ba5a8aede8456af6d7e/middleware/middleware.go) | 借用链式分层，不借用 Kratos middleware 类型。全局 HTTP 顺序固定并测试：request ID → trusted client IP → trace → access log/metrics → recover → timeout → OpenAPI validation；Admin 鉴权放在对应路由组。 |
| 错误模型 | Chi 没有业务错误协议；默认 Recoverer 记录堆栈后只写 HTTP 500，NotFound/MethodNotAllowed 也需应用定义。[Chi `recoverer.go`](https://github.com/go-chi/chi/blob/8b258c7bb28f97a5f2a856ff7ef962578fec9215/middleware/recoverer.go) | Kratos `Error` 明确区分 HTTP `Code`、机器可读 `Reason`、`Message`、`Metadata` 和内部 `cause`，默认 HTTP encoder 序列化公开 Status。[Kratos `errors.go`](https://github.com/go-kratos/kratos/blob/668db92c2c001e9552594ba5a8aede8456af6d7e/errors/errors.go) [Kratos HTTP `codec.go`](https://github.com/go-kratos/kratos/blob/668db92c2c001e9552594ba5a8aede8456af6d7e/transport/http/codec.go) | 借鉴稳定 Reason 的概念，由领域错误携带稳定 `code`，transport 映射为已批准的 OpenAPI `ErrorResponse`。不直接采用 Kratos Status JSON；内部 cause/SQL/堆栈只进受控日志。 |
| 配置 | Chi 不提供配置组件。 | Kratos 的 Config 抽象支持多个 Source、合并、Scan、Watch 和 Close；官方文档列出文件、环境变量及配置中心适配器。[Kratos `config.go`](https://github.com/go-kratos/kratos/blob/668db92c2c001e9552594ba5a8aede8456af6d7e/config/config.go) [官方配置文档](https://go-kratos.dev/docs/component/config/) | 只借鉴“加载后扫描到强类型结构”的做法。V1 用简单的一次性 env/file 加载并在监听或领取任务前 `Validate()`；不引入热更新、远程配置中心、格式注册表或层叠覆盖语义。 |
| 可观测性 | 默认 Logger 是标准库文本日志；路由 context 可在 handler 返回后提供稳定 route pattern；Client IP 中间件要求按真实代理拓扑选择可信 header/CIDR。[Chi `logger.go`](https://github.com/go-chi/chi/blob/8b258c7bb28f97a5f2a856ff7ef962578fec9215/middleware/logger.go) [Chi `context.go`](https://github.com/go-chi/chi/blob/8b258c7bb28f97a5f2a856ff7ef962578fec9215/context.go) [Chi `client_ip.go`](https://github.com/go-chi/chi/blob/8b258c7bb28f97a5f2a856ff7ef962578fec9215/middleware/client_ip.go) | Kratos v3 logging middleware 用 `slog` 记录 operation、code、reason 和 latency；官方 v3 layout 通过 contrib OTel 提取 trace 属性。[Kratos `logging.go`](https://github.com/go-kratos/kratos/blob/668db92c2c001e9552594ba5a8aede8456af6d7e/middleware/logging/logging.go) [layout `main.go`](https://github.com/go-kratos/kratos-layout/blob/94dbfcc4264a6be8e7b6c4929923c1e1f738b980/cmd/server/main.go) | 直接使用 `slog`、OpenTelemetry 和 Prometheus 接口；指标 label 使用 route pattern/operation，禁止原始 URL 造成高基数。访问日志只记录允许字段，不把请求 DTO/body 默认格式化进日志。 |
| 优雅停机 | 官方示例用 `signal.NotifyContext` 监听 SIGINT/SIGTERM，并用 30 秒 context 调用 `http.Server.Shutdown`。[Chi graceful example](https://github.com/go-chi/chi/blob/8b258c7bb28f97a5f2a856ff7ef962578fec9215/_examples/graceful/main.go) | `App.Run` 并发启动所有 `Server`，响应信号/组件错误后执行 `Stop(ctx)`；`StopTimeout` 给各 Server 的停止过程设上限，HTTP Server 超时后执行强制 Close。[Kratos `app.go`](https://github.com/go-kratos/kratos/blob/668db92c2c001e9552594ba5a8aede8456af6d7e/app.go) [Kratos HTTP `server.go`](https://github.com/go-kratos/kratos/blob/668db92c2c001e9552594ba5a8aede8456af6d7e/transport/http/server.go) | 自己实现小型 runner：API 与 Worker 是独立命令，均由根 context 和错误通道管理；API 先停止接收请求再关闭 pool，Worker 先停止领取 Job、等待在途 Job 到上限再退出。不要把 Worker 伪装为 HTTP Server，也不需要 Kratos App。 |
| 测试 | Chi 自身直接使用 `httptest.NewServer`、`httptest.NewRecorder` 和 Router `Match`，没有特殊测试运行器。[Chi `mux_test.go`](https://github.com/go-chi/chi/blob/8b258c7bb28f97a5f2a856ff7ef962578fec9215/mux_test.go) | Kratos App 测试通过 mock registry 和 lifecycle hooks 检查装配；layout 的 service 测试直接组装 data → usecase → service。[Kratos `app_test.go`](https://github.com/go-kratos/kratos/blob/668db92c2c001e9552594ba5a8aede8456af6d7e/app_test.go) [layout `todo_test.go`](https://github.com/go-kratos/kratos-layout/blob/94dbfcc4264a6be8e7b6c4929923c1e1f738b980/internal/service/todo_test.go) | HTTP 使用 `httptest` 做黑盒 transport 测试；bootstrap 用 fake lifecycle component 验证启动失败、信号、关闭顺序和超时；POI 数据规则由 use case 单测和 Testcontainers/PostGIS 集成测试覆盖。 |
| 生成代码与 transport seam | Chi 本身不生成代码。官方 oapi-codegen 支持 `chi-server + strict-server`，生成 `StrictServerInterface`、类型化 request/response object 和统一 `ResponseErrorHandlerFunc`。[oapi-codegen strict server](https://github.com/oapi-codegen/oapi-codegen/blob/7af7735c90272c3298961ee9ed7895acd175c60b/README.md#strict-server) | Kratos layout 以 Proto + `google.api.http` 为源，生成 Go、gRPC、Kratos HTTP 和 OpenAPI，再由 service 将生成 DTO 转成 biz 对象。[layout `todo.proto`](https://github.com/go-kratos/kratos-layout/blob/94dbfcc4264a6be8e7b6c4929923c1e1f738b980/api/todo/v1/todo.proto) [layout `buf.gen.yaml`](https://github.com/go-kratos/kratos-layout/blob/94dbfcc4264a6be8e7b6c4929923c1e1f738b980/buf.gen.yaml) [layout `service/todo.go`](https://github.com/go-kratos/kratos-layout/blob/94dbfcc4264a6be8e7b6c4929923c1e1f738b980/internal/service/todo.go) | 借鉴“生成协议层、手写用例层、显式转换”的 seam，但保持 OpenAPI 为唯一 HTTP 契约：OpenAPI → oapi-codegen strict Chi server + Orval client。业务模块不得依赖生成 DTO。 |

## Chi：具体借鉴与避坑

### 适合直接采用

1. **一个根 Router，三个边界清楚的子 Router。** Public 与 Admin 由各自生成的注册函数挂载；health/readiness/metrics 使用单独 internal Router，避免误套 Admin 鉴权或公开 CORS。`Route`/`Mount` 能在不引入框架 Module 概念的情况下完成这种组合。[Chi `Router`](https://github.com/go-chi/chi/blob/8b258c7bb28f97a5f2a856ff7ef962578fec9215/chi.go)
2. **所有 transport 能力保持 `net/http` 兼容。** OTel、请求验证、测试和未来替换 Router 都只面对 `http.Handler`，不会向 `content` Module 泄漏 Chi 类型。
3. **按可信代理拓扑获取客户端 IP。** 当前架构位于 CDN/WAF + Nginx 后面，只能在边缘确定“覆盖而不是追加”的 header，或明确可信代理 CIDR 后使用对应 ClientIP middleware；不能恢复使用已弃用且存在伪造风险的 `RealIP`。[Chi `client_ip.go`](https://github.com/go-chi/chi/blob/8b258c7bb28f97a5f2a856ff7ef962578fec9215/middleware/client_ip.go)
4. **把 context 取消真正传到底层。** Chi Timeout 只发出 `ctx.Done()`；官方注释明确要求 handler 主动观察取消。[Chi `timeout.go`](https://github.com/go-chi/chi/blob/8b258c7bb28f97a5f2a856ff7ef962578fec9215/middleware/timeout.go) 因此 pgx 查询、事务、对象存储调用和 Worker handler 都必须使用传入 context，不能在用例中换成 `context.Background()`。

### 不能直接使用默认实现

- **RequestID 需要项目包装。** Chi 默认接受任意入站 `X-Request-Id`，只放入 context，不保证写回响应。[Chi `request_id.go`](https://github.com/go-chi/chi/blob/8b258c7bb28f97a5f2a856ff7ef962578fec9215/middleware/request_id.go) 项目中应限制长度/字符集，非法或缺失时生成新 ID，并保证所有正常与错误响应都返回它。
- **不直接使用默认 Logger。** 它输出标准库文本格式，不满足 JSON 日志、trace 属性和敏感字段策略。[Chi `logger.go`](https://github.com/go-chi/chi/blob/8b258c7bb28f97a5f2a856ff7ef962578fec9215/middleware/logger.go) 项目应实现窄字段 `slog` middleware，并在调用下游后读取 route pattern 和最终状态码。
- **不直接使用默认 Recoverer/Timeout 响应。** Recoverer 只写 500，Timeout 只写 504，都不会产生契约要求的 `ErrorResponse`；应保留它们的恢复/取消思路，改为统一 error writer，并测试“响应已开始写入”时不重复写 header。[Chi `recoverer.go`](https://github.com/go-chi/chi/blob/8b258c7bb28f97a5f2a856ff7ef962578fec9215/middleware/recoverer.go) [Chi `timeout.go`](https://github.com/go-chi/chi/blob/8b258c7bb28f97a5f2a856ff7ef962578fec9215/middleware/timeout.go)
- **不引入 `render`、`docgen`、JWT/rate-limit 附加包作为默认栈。** 生成的 strict response 已负责协议编码，OpenAPI 已负责文档，身份与限流也已有各自边界；重复抽象只会造成两套响应、契约或策略来源。

## Kratos：只借鉴设计，不引入框架

### 值得借鉴

1. **把进程生命周期当作可测试接口。** Kratos 的 `transport.Server` 只有 `Start(context.Context)`/`Stop(context.Context)`，而 `App` 负责组合多个长生命周期组件。[Kratos `transport.go`](https://github.com/go-kratos/kratos/blob/668db92c2c001e9552594ba5a8aede8456af6d7e/transport/transport.go) Travel China 可用同样小的内部 seam 测 API/Worker runner，但不需要复制注册中心、Endpoint 或 AppInfo。
2. **机器错误原因与展示消息分离。** Kratos 的 `Reason` 可稳定匹配，`Message` 可面向人，`cause` 仍参与 Go 错误链但不属于序列化 Status。[Kratos `errors.go`](https://github.com/go-kratos/kratos/blob/668db92c2c001e9552594ba5a8aede8456af6d7e/errors/errors.go) 这支持项目现有的稳定 `code` + 本地化 `messageKey/detail` 方向。
3. **生成 DTO 只停留在 service/transport。** 官方 layout 的 service 显式执行 API DTO 与 biz 模型互转，而 use case 不承担 HTTP 编解码。[layout `service/todo.go`](https://github.com/go-kratos/kratos-layout/blob/94dbfcc4264a6be8e7b6c4929923c1e1f738b980/internal/service/todo.go) Travel China 的 strict handler 也应只把生成请求转为 `content` command/query，把用例结果转成生成响应。
4. **日志使用稳定 operation 而非原始路径。** Kratos transport 将匹配后的 path template 写入 operation，再由 logging middleware 记录。[Kratos HTTP `server.go`](https://github.com/go-kratos/kratos/blob/668db92c2c001e9552594ba5a8aede8456af6d7e/transport/http/server.go) Chi 中应实现同样的低基数维度。

### 明确不引入

- **不采用 Proto-first、gRPC 和 Kratos HTTP transport。** Kratos 官方 layout 从 Proto 生成 HTTP/OpenAPI；Travel China 已确认 OpenAPI 是 HTTP 唯一来源，同时还要生成 Orval 客户端。两套源会产生不可判定的契约漂移。
- **不采用服务注册发现、客户端负载均衡、metadata 传播、熔断和配置中心。** 这些解决跨服务问题，V1 只有 Go 模块化单体 API + Worker，公网路由和负载均衡由 Nginx 完成。
- **不采用 Wire 和统一 `biz/data/service` 横向模板。** 当前模块按领域纵向组织；只对外部端口、跨模块接口和复杂聚合形成稳定接口。为每个表生成 repo/provider 会削弱模块深度并增加导航成本。
- **不复制默认请求参数日志。** Kratos logging 会格式化请求参数，Recovery 也可记录完整 request；对包含电话、地址、管理员操作和未来凭据的 Travel China 不安全。[Kratos `logging.go`](https://github.com/go-kratos/kratos/blob/668db92c2c001e9552594ba5a8aede8456af6d7e/middleware/logging/logging.go) [Kratos `recovery.go`](https://github.com/go-kratos/kratos/blob/668db92c2c001e9552594ba5a8aede8456af6d7e/middleware/recovery/recovery.go)
- **不在 Make 目标中安装 `@latest` 工具。** Kratos layout 的 `make init` 这样做，但 Travel China 的可复现生成要求固定 oapi-codegen、sqlc、Goose 和 lint 工具版本。[layout `Makefile`](https://github.com/go-kratos/kratos-layout/blob/94dbfcc4264a6be8e7b6c4929923c1e1f738b980/Makefile)

## 对首批 Ticket 的具体输入

### Ticket 01：Go 运行与测试基础

- 启动顺序固定为：`LoadConfig → Validate → logger/telemetry → pgx pool → modules → HTTP or Worker runner`；任一步失败都返回带阶段上下文的错误，尚未启动的组件不执行假关闭。
- API runner 使用 `signal.NotifyContext`、服务器错误通道和有上限的 `http.Server.Shutdown`；不能在服务 goroutine 中 `log.Fatal`，以免绕过 defer 和清理。
- Worker 使用同一根 context，但独立二进制运行；收到停止信号后先停止领取 PostgreSQL Job，再等待在途任务，最后关闭 pool。
- 中间件分别测试执行顺序、request ID 生成/透传/响应、panic、deadline、状态码捕获、route pattern、可信代理配置和敏感信息不落日志。
- 配置只在启动时加载为强类型结构并验证；V1 不实现热重载。数据库 URL、监听地址、shutdown/request/job timeout 都必须显式且有安全边界。

### Ticket 02：POI OpenAPI 与双端生成

- 启用 oapi-codegen 的 `chi-server + strict-server`，strict handler 是生成层到 `content` 用例的 adapter；用编译期断言确保实现完整。
- 已知业务失败映射为 OpenAPI 声明的类型化 4xx/409 response object；只有未知内部失败走统一 `ResponseErrorHandlerFunc`，并返回不泄漏内部信息的 500 `ErrorResponse`。
- 为 request validation 和 security 单独接 middleware。oapi-codegen 官方明确说明 strict server 仍不包含完整入站验证，服务端生成代码也不会自动执行安全校验。[oapi-codegen request validation](https://github.com/oapi-codegen/oapi-codegen/blob/7af7735c90272c3298961ee9ed7895acd175c60b/README.md#requestresponse-validation-middleware) [oapi-codegen security](https://github.com/oapi-codegen/oapi-codegen/blob/7af7735c90272c3298961ee9ed7895acd175c60b/README.md#implementing-security)
- request validator、NotFound、MethodNotAllowed、panic、timeout 和 strict error handler 必须共用同一个 OpenAPI error writer，保证 content type、`code`、`requestId` 和字段错误一致。
- 生成响应类型提供编译期约束，但官方当前不支持用 middleware 验证响应；因此仍需契约测试和生成漂移检查。[oapi-codegen validation note](https://github.com/oapi-codegen/oapi-codegen/blob/7af7735c90272c3298961ee9ed7895acd175c60b/README.md#requestresponse-validation-middleware)

## 最终边界

```text
cmd/api or cmd/worker
        │
        ▼
internal/bootstrap        显式构造、配置校验、生命周期
        │
        ├── transport/http  Chi + oapi-codegen strict adapter + OpenAPI error writer
        │                         │
        │                         ▼
        └────────────────── content use cases ── pgx/sqlc
                                      │
                                      └── PostgreSQL Outbox/Jobs → Worker
```

Chi 类型不得进入业务用例；生成 OpenAPI 类型不得进入 `content` 领域模型；Kratos 不成为依赖。无数据库外键的一致性校验、删除保护和孤儿对账全部留在用例、持久化事务和 Worker 中，不能由 HTTP 框架决定。
