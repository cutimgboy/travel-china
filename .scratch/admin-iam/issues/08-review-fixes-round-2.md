# Admin IAM 生产验收 Review Fix Round 2

Status: claimed

Type: bugfix

Blocked by: 08-review-1

## 目标

修复 Round 1 后续审查确认的 Session gauge 陈旧、Admin origin 默认端口/IPv6 浏览器序列化、OpenAPI parameter schema 漏扫与真实网络 under-limit body 证据缺口。

## 范围

- Session gauge 改为 scrape-time、短超时、固定标签的 PostgreSQL 全局 snapshot；采集失败不影响业务且不会无限阻塞 scrape。
- Admin origin 与浏览器 Origin 序列化一致：拒绝显式默认端口和非最简 IPv6，继续接受合法压缩 IPv6、IPv4 与 localhost。
- OpenAPI bearer 检查递归遍历 path-item/operation parameter 的 schema 和 content media schema。
- 用真实 `httptest.NewServer`/`http.Client` 证明 under-limit authentication JSON 进入 strict handler，并固定四项分类。
- 更正 Round 1 产物中“全部关闭”的不实表述，由本轮完成最终闭环。

## 验收

- 所有新行为先有准确 RED，再最小实现 GREEN。
- 无后续 auth wrapper 调用时，reset、disable、role permission change 后的下一次 scrape 立即反映 active/revoked；多账号/过期规则正确；失败不影响业务且 scrape 有界。
- production/development origin 正反例以及 IPv4、localhost、规范/非最简 IPv6 全部覆盖。
- path-item、operation parameter 负向变异被拒绝；`X-CSRF-Token` 名称可用但其 schema 仍禁止 token。
- 真实网络 under-limit、declared Content-Length over-limit、chunked over-limit 与固定四项 classifier 证据通过。
- 全量 API、SQLC、no-FK、数据库、IAM E2E race、backend、Nginx、diff、trace Git 门禁通过。

## Answer

待实现与验证后填写。
