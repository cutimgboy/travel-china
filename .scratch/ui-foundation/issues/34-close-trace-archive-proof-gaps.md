# 关闭 trace archive proof gaps

Status: resolved

Type: tooling

Blocked by: 33

## 目标

让临时 Git roundtrip 复现 tracked SDD ignore 被 helper 覆写的真实风险，并把 all-trace 与 detached-clone 的命令化证据作为 Task34 durable result 的独立记录。

## 范围

- 先 force-track exact `*\n` `.superpowers/sdd/.gitignore`，再真实运行 v1 review-package/sdd-workspace，断言 bytes/blob/status 幂等且 review artifact ignored。
- 精确识别 `.superpowers/sdd` path segment；保留 malformed SDD source 拒绝，并接受非 SDD `.superpowers` 名称。
- 以 pre-close evidence commit、后续 immutable close commit 的顺序记录 actual validator/clone command、exit 0、count、关键门禁和 clean status。

## 非范围

- 修改 closed Task31–33 ticket、task.json 或 result.json，删除 durable archives，或改变产品与运行时行为。

## 验收

- focused test 经 RED→GREEN 覆盖 tracked ignore roundtrip 和 exact SDD segment parsing。
- Task34 result 的独立 validation entries/证据文件包含 all-34 validator 与 no-hardlinks detached-clone 的实际命令、exit 0、count、key gates 与 clean status。
- implementation、pre-close evidence 和 final close 分离；完整门禁、frozen install、all validators 与最终 clean worktree 通过。

## Comments

- 2026-08-11：re-review 发现 Task33 roundtrip 没有先追踪 ignore 文件，且 durable clone/validator 证据只存在 prose summary；Task34 在不改 closed history 的前提下补齐。
- 2026-08-11：ticket 原状态为 ready-for-agent；Task34 contract 已验证，范围与明确授权 finding 一致，自动批准并 claim。

## Answer

- The isolated real helper roundtrip now first force-tracks exact-star SDD ignore and proves unchanged bytes/blob/status; a mutant helper writing different bytes is detected.
- Source collection recognizes only exact `.superpowers/sdd` candidates, retains malformed-SDD rejection, and ignores legitimate non-SDD `.superpowers` names.
- Durable Task34 evidence files retain the independent local all-34 and no-hardlinks detached-clone commands, exit codes, counts, gates, and clean status from the verified evidence revision.
