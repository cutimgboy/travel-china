# 解析 ticket 顶部 Status 元数据

Status: resolved

Type: tooling

Blocked by: 15

## 目标

以独立 Task 16 corrective trace 修复 Task 15 assertion 的 header/prose false pass：lifecycle 验证只接受 H1 后顶部元数据块中的首个非空行 `Status: resolved`，并拒绝该块中的竞争 Status 字段。

## 范围

- 保持已关闭 Tasks 13–15 trace 和 ticket 不变。
- 使用 Task 15 ticket 的临时、未提交 adversarial mutation 证明其现有 assertion false-pass，并立即恢复。
- 在 Task 16 acceptance/result 中统一使用顶部元数据块 Status parser 验证 Tasks 13–15。
- 在 implementation commit 前将 Task 16 own ticket/map 转为 `resolved`，随后以独立 commit 关闭 trace。
- 追加 Task 3 report 的 fix round 5 evidence。

## 非范围

- 不修改组件、组件测试或一般 validation tooling。
- 不回写闭合 Tasks 13–15 的 trace 或 ticket artifacts。

## 验收

- 在 intended header 被缩进且正文后有单独 `Status: resolved` 行的临时 mutation 下，Task 15 current assertion 错误 exit 0；Task 16 parser exit 非零。
- 恢复 source 后，Task 16 parser 接受 Tasks 13–15；关闭后 final exact check 覆盖 Tasks 13–16 的 ticket/map/trace lifecycle。

## Answer

Task 16 保留所有 closed history：临时缩进 Task 15 的 intended header 并在正文加入 standalone `Status: resolved` 后，Task 15 old scan 错误 exit 0；Task 16 parser 只读取 H1 后的顶部元数据块，拒绝该 mutation 并在 source 恢复后通过。
