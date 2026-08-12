# Admin IAM WHATWG IPv4-like Origin Review Fix Round 3

Status: claimed

Type: bugfix

Blocked by: 08-review-2

## 目标

拒绝浏览器会改写为另一 Origin 的非十进制 IPv4-like Admin public origin，同时保留普通含数字/字母 DNS、规范十进制 IPv4 和规范 IPv6。

## 范围

- 用明确的 WHATWG URL fixtures 确认 hex、octal、缩短段和单整数 IPv4-like host 的浏览器序列化。
- 在共享 `CanonicalOrigin` seam 最小拒绝这些非规范 IPv4-like host。
- production/staging 与 development/test 都在环境策略之前执行相同拒绝。
- 同步更正 Round 2 result、report 和 Answer 对“完整 WHATWG/browser canonical”覆盖的过度表述。
- 不实现完整 WHATWG URL parser、IDNA 重写或无关 origin 规则。

## 验收

- `0x7f.0.0.1`、`0177.0.0.1`、`127.1`、`127.0.1` 和 `2130706433` 在共享 origin 解析以及 production/development 配置中被拒绝。
- `api0x7f.example.com`、规范 DNS、`127.0.0.1` 和规范 IPv6 不被误拒。
- 新行为具备真实 RED→GREEN 证据；focused Origin/Source race 连续十次通过。
- API drift、相关 vet、真实 IAM E2E/security race、全 backend gate、Nginx、diff 与 trace Git 门禁通过。

## Answer

待实现与验证后填写。
