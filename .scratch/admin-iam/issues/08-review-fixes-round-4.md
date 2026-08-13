# Admin IAM WHATWG Origin 证据可复现 Review Fix Round 4

Status: resolved

Type: bugfix

Blocked by: 08-review-3

## 目标

把 Round 3 使用的 WHATWG `URL.origin` 结论固化为仓库内可执行的零依赖合同，并纳入稳定 `make api-check` 门禁。

## 范围

- 新增 Node 合同脚本，以字面量期望验证五种 exotic IPv4-like host 均序列化为 `https://127.0.0.1`。
- 正向验证 `api0x7f.example.com` 保持 `https://api0x7f.example.com`。
- 失败时明确输出 input、expected 和 actual，随后非零退出。
- `make api-check` 在现有生成物校验之前执行该合同；沿用根 `package.json` 的 Node `>=22.0.0` 约束且不增加依赖。
- 同步 Round 3 ticket、result 和被忽略的 report，使其精确链接脚本与门禁命令。

## 验收

- 错误字面量期望能让脚本失败；未接线时 `make api-check` 不会执行该脚本的 RED 被明确见证。
- 正确 fixture 脚本独立执行通过，`make api-check` 执行它并通过。
- `git diff --check`、trace `--check-git` 与干净工作树通过。
- 生产 Go 代码不变；Round 3 已通过的 backend/IAM E2E 证据保持有效，不重复执行。

## Answer

已新增零依赖 [`contracts/scripts/check-whatwg-origin-serialization.mjs`](../../../contracts/scripts/check-whatwg-origin-serialization.mjs)：它用 Node 内置 WHATWG `URL` 与六个字面量期望，证明五种 exotic IPv4-like 输入的 `origin` 都是 `https://127.0.0.1`，并证明 `api0x7f.example.com` 保持不变。失败输出逐项包含 input、expected、actual 和 mismatch 总数。

RED 先确认旧 `make api-check` 没有该证据，再将 hex 期望故意设为 `https://127.0.0.2`；门禁在生成物检查前退出 2 并打印准确差异。恢复正确字面量后，独立脚本与 `make api-check` 均退出 0；根 `package.json` 的 Node `>=22.0.0` 约束未变且未新增依赖。

Round 3 ticket/result 和被忽略 report 已精确链接脚本与稳定命令。生产 Go 代码未改变，因此沿用 Round 3 已完成的 IAM E2E/backend 证据；本轮声明的脚本、API drift、`git diff --check` 和 trace Git 门禁全部通过。
