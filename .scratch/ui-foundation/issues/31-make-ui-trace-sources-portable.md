# 使 UI trace source 可移植

Status: resolved

Type: tooling

Blocked by: 30

## 目标

为已关闭 UI trace 中指向 `.superpowers/sdd/2026-08-09-ui-component-library/` 的 source references 建立最小、Git 跟踪的兼容归档，使干净 Git checkout 可验证所有历史 trace。

## 范围

- 枚举全部唯一引用并恢复缺失 Markdown；计划 task briefs 使用获批计划的精确 task excerpt，其余缺失文件使用 closed trace、ticket 与 Git 指针构成简洁重建归档。
- 用精确 allowlist 更新该 SDD effort 的 ignore 规则，保持其他临时产物与 sibling effort 不变。
- 在 implementation commit 的无 hardlink、本地 detached clean clone 中验证 01–31 的 `--check-git`、所有唯一 source reference 可追踪，以及格式与边界检查。

## 非范围

- 修改既有 closed task/result、运行时行为、视觉快照、依赖或 `.superpowers/sdd/2026-08-10-data-table-visual-refinement`。
- 伪造过去的命令输出、长日志或会话文本。

## 验收

- 干净 detached clone 中所有 01–31 UI trace 的 `validate_trace.py --check-git` 通过；22 个 UI component-library plan references（21 primary `.source.references` 加 Task 02 requirement-only brief）和 Task 25 primary sibling brief 均存在且被 Git 跟踪。
- 新归档明确标识为从 closed trace 重建，而非新的执行证据；已有历史报告内容不改写。
- `pnpm format:check`、`pnpm check:boundaries`、fresh `pnpm ui:check`、diff check 和 final clean status 通过。

## Comments

- 2026-08-11：已确认 cleanup 删除 ignored SDD files 后，clean archive 首先缺少 `task-1-brief.md`；closed trace history 优先于临时 SDD 清理。
- 2026-08-11：ticket 原状态为 ready-for-agent；初始 Task 31 contract 已验证，范围与用户明确授权一致，自动批准并 claim。
- 2026-08-11：严格 `.source.references` 枚举为 21（18 缺失、3 已跟踪），但真实 validator 也读取 requirement `sourceRefs`；Task 02 的 `task-2-brief.md` 因此构成第 22 个 validator-reachable reference。为全量 validator 添加该唯一计划 excerpt；总计新增 19 个 archive 文件、保留既有 3 个 reports。
- 2026-08-11：clean clone 在 Task 25 发现 sibling Task 1 brief 是其 primary source reference。经明确授权，仅原样 Git 跟踪该已有文件；SHA-256 before/after 均为 `8bba58d213759a86aa70a947326036d576920e8f44a4763a30f302d1efd1e4f6`，不修改 sibling report、ledger 或其他文件。

## Answer

- 已建立精确 SDD allowlist：22 个 component-library validator-reachable references（21 primary 加 Task 02 requirement-only brief）与 1 个 Task 25 sibling brief 均可从 Git clean clone 获取；新增 19 个主 archive，保留既有 3 个 reports。
- 计划 briefs 为获批计划的 task excerpts；其余 archive 明确标识为 closed trace 重建且只指向 immutable trace/Git 记录。Task 25 sibling brief 内容 SHA-256 未变。
- fresh format、boundary、full UI gates 通过；close 后的 clean detached clone 验证 01–31 `--check-git`。
