# Admin IAM WHATWG Origin 证据可复现 Review Fix Round 4

Status: claimed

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

待实现与验证后填写。
