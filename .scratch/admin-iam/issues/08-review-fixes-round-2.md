# Admin IAM 生产验收 Review Fix Round 2

Status: resolved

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

Round 2 完成其明确验收：Session 指标改为每次 scrape 都执行 100ms 上限的 PostgreSQL 全局快照，业务操作不再触发指标查询；Admin Origin 与 SourceValidator 共享规范化逻辑，验证了 DNS 大小写、十进制 IPv4、压缩 IPv6、IPv4-mapped IPv6 与默认端口这些明确类别；OpenAPI 参数扫描覆盖 path-item/operation 的 `schema`、所有 `content` media schema 和 `additionalProperties`；真实网络测试证明 under-limit 请求进入 strict handler，并固定四项认证 operation classifier。这里不再声称完整覆盖 WHATWG URL host 序列化；后续发现并由 [Round 3](08-review-fixes-round-3.md) 关闭的 exotic IPv4-like 类不属于本轮测试矩阵。

最终 E2E 还暴露出 Base64URL 尾部未使用 bit 可产生“不同文本、相同签名字节”的 cursor alias。Management 与 Session cursor 均补齐 decode 后再编码的文本规范校验，并由 alias、padding、额外 segment 单测及真实 HTTP 400 断言锁定；该修复不改变服务生成的规范 cursor。

Round 1 的“全部关闭”表述已改为 `partial` 并指向本轮。五个实现提交均携带 `Task-ID: admin-iam/08-review-fixes-round-2`；所有声明验收命令、真实 PostgreSQL IAM E2E/security race、全量 backend race/build、API/SQLC drift、no-FK、迁移、Nginx 与 `git diff --check` 均退出 0。独立复核对最终 cursor 增量给出 APPROVED，未发现 Critical、Important 或 Minor。Round 3 补齐 exotic IPv4-like 类后，当前已知 review findings 才最终关闭。
