# 代码改动追踪

Travel China 使用一套仓库级 Skill，把每个会提交的需求、缺陷或重构连接到人类工作文档、机器执行契约、Git 提交和最终上下文。

## 两层记录

`.scratch/<effort>/` 是人类活跃工作区：

- `spec.md` 说明问题、范围和验收。
- `map.md` 说明 ticket 与依赖。
- `issues/<NN>-<slug>.md` 是独立实现单元。

`.trace/<effort>/<task>/` 是长期机器追踪层：

- `task.json` 在修改行为前生成，记录需求、验收、执行步骤、依赖、审批和基线提交。
- `result.json` 在实现提交后生成，记录实际交付、设计原因、改动文件、提交、验证和未来修改提示。
- `evidence/` 仅在 Git 和简短结果不足以证明关键结论时创建。

两层记录通过相同的 `effortId`、`taskId` 和仓库相对路径连接，不互相复制全文。

## 生命周期

```text
需求规格 → 任务拆解 → task.json → 审批门 → 实现与验证
→ 带 Task-ID 的实现提交 → result.json → 关闭提交
```

一个独立 ticket 对应一个追踪目录。后续改动即使修改同一功能，也应创建新 ticket 和新追踪记录，并引用旧 `result.json`，这样能保留每次决策当时的原因。

## 审批门

ticket 已达到 `ready-for-agent` 且机器任务没有扩大范围时，AI 可以自动执行。来源缺失、含糊、处于 `needs-info`、改变验收或扩大范围时，任务必须进入 `needs-input`，AI 只能继续只读调查，不能擅自修改行为。

## Git 约定

每个实现提交都带完整追踪 ID：

```text
Task-ID: <effort-id>/<task-id>
```

首个实现提交包含 `task.json`。实现完成后，`result.json` 引用真实实现提交 SHA，再使用独立提交关闭记录：

```text
chore(trace): close <effort-id>/<task-id>
```

关闭提交不属于 `result.json` 的实现提交列表，避免文件自引用自己的提交 SHA。

## 恢复旧任务

后续 AI 不依赖旧会话猜测状态，而是依次读取：

1. `task.json`。
2. 已存在的 `result.json`。
3. 引用的 `.scratch` 和稳定文档。
4. Git 状态、提交与实际 diff。
5. 必要时再读可选证据。

Git 回答“实际发生了什么”，来源文档回答“原本要求什么”，验证命令回答“现在是否通过”。三者冲突时必须显式记录，不能用上下文摘要覆盖事实。

## 校验

实现过程中运行结构和语义校验：

```bash
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py \
  .trace/<effort-id>/<task-id> --repo-root .
```

生成 `result.json` 后增加 Git 校验：

```bash
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py \
  .trace/<effort-id>/<task-id> --repo-root . --check-git
```

完整 AI 调度规则在 [tracing-code-changes Skill](../../.agents/skills/tracing-code-changes/SKILL.md)，精确字段以 Skill 内两个 JSON Schema 为准。
