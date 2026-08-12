# Admin IAM WHATWG IPv4-like Origin Review Fix Round 3

Status: resolved

Type: bugfix

Blocked by: 08-review-2

## 目标

拒绝浏览器会改写为另一 Origin 的非十进制 IPv4-like Admin public origin，同时保留普通含数字/字母 DNS、规范十进制 IPv4 和规范 IPv6。

## 范围

- 用 [`contracts/scripts/check-whatwg-origin-serialization.mjs`](../../../contracts/scripts/check-whatwg-origin-serialization.mjs) 的明确字面量 fixtures 确认 hex、octal、缩短段和单整数 IPv4-like host 的 WHATWG `URL.origin` 序列化；该合同由 `make api-check` 稳定执行。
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

已完成严格限定的 Round 3 收尾。可执行 [`contracts/scripts/check-whatwg-origin-serialization.mjs`](../../../contracts/scripts/check-whatwg-origin-serialization.mjs) 使用 Node 内置 WHATWG `URL` 与字面量期望，确认 hex `0x7f.0.0.1`、octal `0177.0.0.1`、short `127.1`/`127.0.1` 与单整数 `2130706433` 都序列化成 `https://127.0.0.1`，并确认 `api0x7f.example.com` 不变；`make api-check` 持续执行该合同。Go RED 证明现有 seam 只错误接受 hex 形式；其余纯数字形式已由原有保护拒绝。最小 GREEN 将“所有 dot segment 都是十进制或显式 `0x` 十六进制数”的 host 归入 IPv4-like 拒绝，不修改完整 URL/IDNA 规则。

共享 `CanonicalOrigin`、`NewSourceValidator` 以及 production/development 配置矩阵都覆盖这些反例；`api0x7f.example.com`、普通 DNS、规范十进制 IPv4 与规范 IPv6 正例保持接受。Round 2 的 result、report 与 Answer 已精确收窄为当时实际验证的 DNS casing、十进制 IPv4、IPv6/mapped IPv6 和默认端口类别，不再声称完整 WHATWG 覆盖。

Focused Origin/Source race 连续十次、API drift、相关 vet、真实 IAM E2E/security race、全量 backend race/vet/build、Nginx 和 `git diff --check` 均退出 0。当前已知 Ticket 08 review findings 已关闭；未实现也未声称完整 WHATWG URL parser 或 IDNA 重写。
