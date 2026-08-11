# 使 trace archive 与 SDD 工具兼容

Status: resolved

Type: tooling

Blocked by: 31

## 目标

让 SDD helper 保持其标准 `*` ignore 行为，同时以 Git 跟踪和可执行 policy test 保证 closed UI trace archive 可从 clean checkout 验证。

## 范围

- 真实复现 helper/review-package 覆盖旧 allowlist 的副作用，并恢复受控状态。
- 在既有 UI quality config suite 添加 trace-archive policy 行为测试，并让 CI path filters 覆盖 trace/archive 输入。
- 纠正 Task 31 RED 记录的语义：保留 closed history，在 Task 32 记录真实 nonzero/wrapped RED 与 supersession。

## 非范围

- 修改 Task 31 或其他已关闭 ticket/task/result，删除 durable archives，或追踪 SDD progress/review artifacts。

## 验收

- `.superpowers/sdd/.gitignore` 精确等于 `*`；all closed trace SDD refs 存在且 Git tracked，临时 artifacts 仍 ignored。
- 标准 helper/review-package roundtrip 后 worktree 不 dirty；policy test 在旧 allowlist 状态先 RED、最终 GREEN。
- workflow paths 覆盖 `.trace/ui-foundation/**` 和 `.superpowers/sdd/**`，full gates、frozen install、01–32 validators 与 clean clone 全部通过。

## Comments

- 2026-08-11：review finding 确认 helper 的标准写入行为与 Task 31 allowlist 不兼容；Task 32 在不改 closed history 的前提下修正 policy。
- 2026-08-11：ticket 原状态为 ready-for-agent；Task 32 contract 已验证，范围与明确授权 finding 一致，自动批准并 claim。

## Answer

- Standard SDD policy is now exactly `*`; durable archive portability is enforced by Git tracking and a quality-gate behavior test, not ignore negations.
- The test enumerates closed trace SDD references, requires tracked source files, requires temporary artifacts to stay ignored, and CI watches both trace and SDD paths.
- A real helper/review-package roundtrip leaves Git status unchanged. Task 32 records a genuine wrapped nonzero baseline validator RED and supersedes, without changing, Task 31's inaccurate direct-failure exit-code record.
