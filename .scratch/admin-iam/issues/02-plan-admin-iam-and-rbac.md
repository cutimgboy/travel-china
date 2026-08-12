# 规划 Admin IAM 与可管理 RBAC 实施

Status: resolved

Type: feature

Blocked by: 01

## 目标

把已获批的 Admin IAM 与可管理 RBAC 设计转换为可以逐 ticket、逐测试执行的详细实施计划。

## 范围

- 明确六个实施 ticket 的文件所有权、依赖、公开接口、RED/GREEN 测试和集中验收命令。
- 处理 Admin OpenAPI 增加 operation 后 generated strict interface 立即扩张，以及现有 Router 全局 deny-all 无法承载匿名认证端点的真实依赖。
- 把实施 ticket 登记到活动地图，并为每个 ticket 写出验收与非范围。

不修改 Go 运行时、OpenAPI、migration、生成代码或生产配置；不实现 Admin 前端。

## 验收

- 实施计划不存在 `TBD`、`TODO`、待定接口或伪造路径。
- 每个实施 ticket 都有精确文件、接口、先失败测试、GREEN 命令、依赖和完成边界。
- 计划明确保持 OpenAPI 唯一来源、无外键、默认拒绝、秘密不泄漏和逐 ticket trace。
- 地图包含六个按依赖排序、可单独 claim 的实施 ticket。

## Comments

- 2026-08-12：用户已复核并确认完整书面设计，批准进入实施计划。
- 2026-08-12：规划前核对发现，新增 IAM operation 会扩张现有 `adminapi.StrictServerInterface`；契约 ticket 必须同步提供编译期 fail-closed handler seam。
- 2026-08-12：现有 Admin Router 在 OpenAPI 校验外层无条件鉴权，匿名 login/activate/reset 无法进入 handler；契约 ticket 必须先按 operation security 区分匿名与受保护路由，且受保护路由默认拒绝。

## Answer

已在 `fc7a15d64ba784d0877a70a68cab053785a03ad1` 交付 605 行 Admin IAM 后端实施计划，并登记 Ticket 03–08 六个按依赖顺序执行的实现任务。计划明确处理 OpenAPI strict interface 扩张、按 operation security 区分匿名/受保护路由、无外键 identity schema、PostgreSQL Session/RBAC、HTTP Cookie/CSRF/Origin、管理员管理、`adminctl`、审计对账和生产端到端；本规划任务未修改运行时行为。
