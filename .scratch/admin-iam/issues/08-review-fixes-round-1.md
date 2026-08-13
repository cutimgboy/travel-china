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

Round 1 在提交 `669f64e0b89abb0e9031ebb1f57e4aa335edc9e9` 中完成了 Nginx Host、readiness、previous-key 截止和真实安全矩阵等修复，并通过当时声明的门禁；后续审查确认 Session gauge 仍可能在非 wrapper 撤销后长期陈旧，Origin 仍接受显式默认端口，OpenAPI parameter schema/content 尚未递归扫描，真实网络 under-limit body 也缺直接证据。因此本轮结论更正为部分完成，剩余缺口由 [Round 2](08-review-fixes-round-2.md) 跟踪并最终闭环。
