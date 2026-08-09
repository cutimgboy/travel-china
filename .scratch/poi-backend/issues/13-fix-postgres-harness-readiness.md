# 修复 PostGIS 测试 Harness 就绪竞态

Status: resolved

Type: bug

Blocked by: 01

## 目标

确保共享 `StartPostgres` 只在固定 PostGIS 容器真正接受 SQL 连接后返回，让当前和后续集成测试可以立即使用返回的 Pool。

## 范围

- 为共享 Harness 增加 Testcontainers PostgreSQL 官方基础等待策略。
- 增加立即执行简单查询的集成回归测试。
- 保持 `postgis/postgis:16-3.4` 镜像、连接信息和 cleanup 行为不变。

不改变 migration、业务 schema 或生产数据库启动逻辑。

## 验收

- 回归测试在未修复 Harness 上因数据库尚未就绪而失败。
- `StartPostgres` 返回后立即执行 `SELECT 1` 成功。
- 后端测试和构建质量门通过。

## Comments

- 2026-08-10：testcontainers postgres v0.44.0 的 `Run` 不默认安装等待策略；官方示例显式使用 `postgres.BasicWaitStrategies()`。

## Answer

已在共享 `StartPostgres` 源头增加官方 `postgres.BasicWaitStrategies()`，保留固定 PostGIS 镜像和 cleanup 契约。回归测试证明 Harness 返回后可立即执行真实 SQL；后端竞态测试与三个命令构建通过。
