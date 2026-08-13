# Admin IAM 最终分支审查修复 Round 2

Status: resolved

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

## Answer

实现提交 `96bac21b477eb508f08e1b61279a80ab88410e65` 统一了 Admin/Role bounded management strings 的有效 UTF-8 Unicode code-point 长度语义：显示名 200、Role description 1000、Admin note 2000、locale 2–35；Create/Update Admin 与 Create/Update Role 均拒绝 invalid UTF-8，并保留既有 trim 与 note 空格语义。真实 PostgreSQL 应用路径证明 200 个中文字符原样往返、request digest 在精确幂等回放前后不变、返回值完全一致且没有额外持久化副作用。

management cursor wrapper 已删除独立分段计数，segment/canonical Base64URL/HMAC 校验只由私有 signed envelope 负责，principal、collection、payload 与错误映射仍由 management codec 保留。聚焦 Unicode/cursor race、API generation、精确 IAM E2E/security race、fresh full backend 与 Nginx 门禁全部通过。该结果仅取代 Ticket 09 对 Unicode 长度和 cursor-wrapper 完全下沉的过度结论；Ticket 09 的 closed trace/result 未被修改。
