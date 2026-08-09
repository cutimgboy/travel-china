# `du-rc` Go 工程参考分析

检查对象：`/Users/zhengwei/code/du-rc` 当前工作树，日期 2026-08-10。该目录仅作只读参考，不是 Travel China 的代码来源。

## 可以借鉴

- `main.go`、`bootstrap/config.go`、`bootstrap/server.go` 把入口、配置解析、依赖初始化和 Server 启动集中管理。Travel China 保留集中 composition root，但使用显式返回错误和依赖注入，不建立全局资源容器。
- `bootstrap/config.go` 在启动前执行 `Config.Check()`。Travel China 的 `Config.Validate()` 同样在监听端口或领取任务前校验地址、数据库、对象存储和超时配置。
- `httpserver/router.go` 的 recover → access log → metrics → timeout 顺序，以及 `context.Context` 贯穿请求处理，适合作为 HTTP 中间件顺序参考。
- `bootstrap/server.go` 区分业务端口与不可公网暴露的管理/指标端口，并统一优雅停机。Travel China 使用公开业务 Router 与内部 health/metrics Router，并由 `signal.NotifyContext` 管理 API/Worker 生命周期。
- `library/errorcode/errorcode.go` 说明稳定机器错误码和内部模块信息应分离。Travel China 进一步让 OpenAPI 定义公开 `code`、`messageKey`、`fieldErrors` 和 `retryable`，内部错误链只进入结构化日志。
- `Makefile` 的构建、race 测试和覆盖率入口可借鉴为统一命令，但 Travel China 不在 Make 目标中隐式安装 `@latest` 工具。

## 不借鉴

- `library/resource/resource.go` 使用大量包级可变单例，隐藏依赖并放大测试耦合；Travel China 的 bootstrap 显式构造 DB、Repository、Module、Handler 和 Worker。
- `MustLoadAppConfig` / `MustInit` 广泛 panic，且配置解析会修改进程工作目录；Travel China 只允许真正不可恢复的入口错误终止进程，Module 构造和用例返回带上下文错误。
- 路由与请求结构由手工 controller 注册；Travel China 必须由 OpenAPI 生成 strict handler Interface，Transport 不复制业务类型。
- GORM、MySQL、Redis 和厂内 GDP/Hestia/RAL 组件与已确认的 pgx/sqlc/PostgreSQL/PostGIS/Chi 架构冲突，不引入。
- `library/wqueue` 是进程内队列，进程退出会丢任务；Travel China 使用 PostgreSQL Outbox/Jobs、幂等键和 `FOR UPDATE SKIP LOCKED`。
- 当前工程只有 2 个 `*_test.go`，且没有 SQL migration、OpenAPI、数据库结构或生成漂移检查；不能作为数据层、契约层或测试密度模板。
