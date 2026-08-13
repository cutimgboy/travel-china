# Admin IAM 最终分支审查修复 Round 2

Status: claimed

Type: bugfix

Blocked by: 09

## 目标

修复 Ticket 09 后续复审发现的 Unicode 字符长度、management cursor wrapper 重复协议判断和 tracker 过度结论，使应用校验与 OpenAPI `maxLength`、PostgreSQL `char_length` 精确一致。

## 范围

- Admin/Role 显示名 200、Role description 1000、Admin note 2000、locale 2–35 全部按有效 UTF-8 Unicode code point 计数；显示名和 locale 保持 trim 语义，note 保留原始空格。
- CreateAdmin、UpdateAdmin、CreateRole、UpdateRole 一致拒绝 invalid UTF-8；200 个中文显示名接受、201 拒绝、200 ASCII 接受。
- 至少一条 200 中文真实 PostgreSQL 管理路径证明 request digest、幂等重放和数据库往返。
- management cursor wrapper 删除分段计数并完全委托私有 signed envelope 负责两段/canonical/HMAC 协议校验，保留 principal、payload、domain 与错误映射。
- Ticket 09 Answer 和本 Ticket/trace 明确说明后续结论取代关系；不修改已关闭 Ticket 09 trace/result。

## 验收

- Unicode 表测试先 RED 后 GREEN，真实 PostgreSQL Unicode 路径通过。
- 现有 cursor alias、padding、extra segment、cross-codec 和 handler 映射测试保持通过。
- `make api-check`、精确 IAM E2E/security race、fresh `make backend-check`、`make nginx-check`、`git diff --check` 和 trace `--check-git` 全部通过。
- 实现提交使用 `Task-ID: admin-iam/10-final-branch-review-fixes-round-2`，trace 封存单独提交；不合并、不推送。
