# 收紧 Task 14 ticket Status 断言

Status: resolved

Type: tooling

Blocked by: 14

## 目标

为 Task 14 lifecycle acceptance 的 ticket Status 检查建立独立 corrective trace：证明现有 substring assertion 会接受临时的 malformed Status 字段，并将后续 assertion 收紧为只接受唯一、完整的 `Status: resolved` 字段。

## 范围

- 保持已关闭的 Task 14 trace 不变。
- 用临时、未提交的 Task 14 ticket mutation 记录旧 assertion 的 false-pass RED evidence，并立即还原数据。
- 在 Task 15 acceptance 中使用 line-anchored、唯一 Status field assertion 验证 Tasks 13 和 14。
- 在 Task 15 implementation commit 前将本 ticket 与 map row 设为 `resolved`，再用独立 commit 关闭 trace。
- 追加 Task 3 report 的 fix round 4 evidence。

## 非范围

- 不修改组件、组件测试或通用 validation tooling。
- 不修改 Task 13 或 Task 14 trace artifacts。

## 验收

- 有证据显示 Task 14 的旧 substring assertion 对临时 `Status: resolved-but-not-terminal` 错误地 exit 0；新的 assertion 对该值 exit 非零、在还原的真实 `Status: resolved` 字段上 exit 0。
- Tasks 13、14 与 15 的 ticket/map/trace lifecycle 在各自关闭后保持一致；Task 15 的 ticket/map 在其 trace-close commit 前已经 resolved。

## Answer

Task 15 用独立 corrective trace 保留了 Task 14 closed history：旧 substring assertion 在临时 `Status: resolved-but-not-terminal` 上错误地 exit 0；新 assertion 只接受唯一完整的 `Status: resolved` field line，并在还原数据后通过。
