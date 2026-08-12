# Admin IAM 生产验收 Review Fix Round 1

Status: resolved

Type: bugfix

Blocked by: 08

## 目标

修复 Ticket 08 独立审查确认的生产代理 Host、retired 权限 readiness、previous key 硬截止、全局 Session 指标、真实安全矩阵、OpenAPI 深层 bearer 检查和 origin canonicalization 问题。

## 范围

- Nginx 四个代理 location 保留原始 Host，并用可执行代理语义测试证明。
- readiness 允许合法 retired 历史权限，同时继续严格拒绝 active/内置角色漂移。
- previous one-time key 使用可测试绝对截止时间，截止后仅 current key 有效。
- Session 指标从 PostgreSQL 聚合读取全局 active/revoked snapshot，观测失败不影响业务。
- 扩展真实生产 Router/PostgreSQL 安全矩阵及最后系统管理员并发 HTTP 映射证据。
- OpenAPI bearer 检查递归遍历所有 schema 组合和 response media type，并用负向变异夹具证明。
- Admin origin 拒绝空端口、尾随冒号和非规范 round-trip。

## 验收

- 所有新行为先有准确 RED，再最小实现 GREEN。
- focused race、真实 Postgres/Router、精确 E2E race 和 Nginx 语义测试通过。
- `make api-check`、`make sqlc-check`、`make check-no-foreign-keys`、`make db-test`、`make backend-check`、精确 Nginx `nginx -t`、`git diff --check` 和 trace Git 校验通过。

## Answer

已关闭七项生产验收 review 缺口：Nginx 四个代理 location 保留原始 Host；readiness 仅对 active 权限做精确目录检查并容纳 retired 历史；previous one-time key 使用最多 30 分钟且重启不延长的绝对 UTC 截止；Session gauge 从 PostgreSQL 读取全局有效 active/累计 revoked snapshot 且观测失败不影响业务；真实生产 Router/PostgreSQL 安全矩阵覆盖 Host/Origin/Fetch/CSRF/Cookie/body/cursor/permission 与最后系统管理员并发；OpenAPI bearer 扫描递归覆盖组合 schema 和全部 response media；Admin origin 拒绝非规范 host/port round-trip。实现提交 `669f64e0b89abb0e9031ebb1f57e4aa335edc9e9`，全部 focused race、真实 E2E、生成/SQLC/migration/no-FK、全 backend、Nginx 语义/语法、diff 和 trace Git 门禁通过。
