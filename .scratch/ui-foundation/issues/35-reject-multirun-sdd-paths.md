# 拒绝 multi-run SDD paths

Status: resolved

Type: tooling

Blocked by: 34

## 目标

让 closed-trace SDD source 收集器识别含重复路径分隔符的 `.superpowers/sdd` 候选，并交给既有 canonicalization 在 Git 操作前拒绝。

## 范围

- 先添加 `./.superpowers//sdd/archive.md` 与 `./.superpowers/sdd//archive.md` 的 RED 回归行为。
- 将候选识别的 slash normalization 修正为全局处理。

## 非范围

- 修改 closed Task31–34 ticket、task.json 或 result.json；改变 helper、运行时、依赖、视觉或产品行为。

## 验收

- focused policy suite 在修正前因多-run SDD reference 被静默略过而 RED，修正后在 Git pathspec 操作前拒绝两种形式。
- implementation 与 close 分离；focused、format、boundaries、full UI、pnpm 11.21 frozen install、35 trace validators、diff/status，以及 final no-hardlinks detached clone 的 focused/validators/clean 均通过并记录实际命令和 exit 0。

## Comments

- 2026-08-11：Task34 re-review 发现 `.replace(/\\/+/, "/")` 只处理首个 slash run，导致带前缀 `./` 的 multi-run SDD path 不会被视为候选。
- 2026-08-11：ticket 原状态为 ready-for-agent；Task35 contract 已验证，范围与明确授权 finding 一致，自动批准并 claim。

## Answer

- Closed-trace SDD candidate recognition now collapses every separator run before checking exact `.superpowers/sdd` segments.
- Collector-level regression coverage rejects both `./.superpowers//sdd/archive.md` and `./.superpowers/sdd//archive.md` through the existing canonical rejection path.
- Focused/full gates, all 35 validators, and no-hardlinks detached-clone validation passed without changing closed Task31–34 history.
