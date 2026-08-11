# 执行 trace archive roundtrip

Status: resolved

Type: tooling

Blocked by: 32

## 目标

让 UI trace archive 质量门在受控临时 Git 仓库中真实执行版本化的 SDD helper/review-package roundtrip，并在 Git 操作前拒绝不安全的 SDD source reference。

## 范围

- 为标准 `sdd-workspace` 与 `review-package` 建立最小、版本化的仓库 helper contract。
- 用真实临时仓库 roundtrip 断言 exact-star ignore、ignored review artifact、review package 生成和工作树状态不变。
- canonicalize closed trace 的 SDD source references，拒绝 traversal、非规范路径和 Git pathspec metacharacter，并使用 literal Git pathspec。
- 在 Task33 immutable result 中记录 01–33 validators、no-hardlinks detached clone、全量门禁和 clean status 的真实命令/exit 证据。

## 非范围

- 修改 closed Task31/Task32 ticket、task.json 或 result.json，删除 durable archives，或改变运行时、视觉、依赖和产品行为。

## 验收

- focused policy test 先因缺少 versioned helper contract/safe resolver 而 RED，之后在 isolated temporary Git repository 对真实 v1 helper/review-package roundtrip GREEN；helper 若写入非 `*` ignore 会失败。
- closed trace SDD refs 均解析为 `.superpowers/sdd` 下的规范文件；unsafe ref 在 Git 调用前被拒绝，正常 refs 以 literal Git pathspec 验证 tracked。
- implementation 和 close 分离提交；full gates、frozen install、01–33 `--check-git`、diff/clean status 以及 no-hardlinks detached clone 必须通过并被 Task33 result 准确记录。

## Comments

- 2026-08-11：scoped review 发现 Task32 没有把 helper roundtrip 纳入持续执行的临时仓库行为测试，且 source-ref Git 边界没有 canonicalization；Task33 在不改 closed history 的前提下修复。
- 2026-08-11：ticket 原状态为 ready-for-agent；Task33 contract 已验证且范围与明确授权 finding 一致，自动批准并 claim。

## Answer

- UI quality policy now runs a repository-versioned v1 `review-package` contract in an isolated temporary Git repository; its default path genuinely invokes `sdd-workspace` and proves exact `*` ignore, an ignored generated review artifact, and unchanged tracked status.
- Closed trace SDD source references are canonicalized below `.superpowers/sdd` and use literal Git pathspec tracking checks; traversal, noncanonical strings, and pathspec metacharacters are rejected before Git receives them.
- This Task33 result supersedes Task32's missing durable roundtrip/clean-clone evidence without changing any closed Task31 or Task32 record.
