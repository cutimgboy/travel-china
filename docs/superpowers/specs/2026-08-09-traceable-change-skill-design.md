# 可追踪代码改动 Skill 设计

## 1. 背景

Travel China 将逐步建立面向 AI 开发的 harness。每个独立需求、缺陷或重构都需要经过“需求规格 → 任务拆解 → 代码实现 → 验证 → 上下文压缩”，并留下可由人审阅、可由 AI 直接加载、可由脚本校验的长期记录。

现有 `.scratch/` 已经承担人类可读的活跃工作管理，但缺少稳定的机器契约。Git 能回答“实际改了什么”，却不能独立回答“为什么改、对应哪条需求、如何验证、以后修改时必须保留什么”。

## 2. 目标

- 为每个独立 ticket 建立唯一的机器追踪目录。
- 在修改代码前生成 `task.json`，把需求、范围、验收、依赖与执行步骤变成 AI 可执行契约。
- 在实现提交后生成 `result.json`，把本次任务压缩成后续 AI 可直接加载的权威上下文。
- 让每条需求、执行步骤、改动文件、验证结果和实现提交可以相互追溯。
- 通过 JSON Schema 和仓库内脚本提供确定性校验。
- 保持 JSON 结构稳定、顺序清晰，便于未来 UI 渲染任务状态、进度、依赖、文件和验证结果。

## 3. 非目标

- V1 不建立 SQLite、消息队列或独立工作流服务。
- V1 不保存完整聊天记录、完整 diff 或默认保存工具原始日志。
- V1 不保证外部工具副作用的 exactly-once 语义。
- V1 不取代 `.scratch/`、稳定 PRD、架构文档、ADR 或 Git。
- V1 不实现跨仓库通用 Skill，只服务 Travel China。

## 4. 文档与语言分层

- 人类阅读的稳定文档、设计文档、PRD、ticket 使用中文。
- AI 执行的 `SKILL.md`、工作流参考、JSON 字段名和 Schema 描述使用英文。
- Skill 列表中的名称、简介和默认提示属于人机 UI，使用中文。
- 业务术语继续服从 `CONTEXT.md`，机器记录不得创造冲突同义词。

## 5. 文件布局

仓库级 Skill：

```text
.agents/skills/tracing-code-changes/
├── SKILL.md
├── agents/
│   └── openai.yaml
├── references/
│   ├── workflow.md
│   ├── task.schema.json
│   └── result.schema.json
├── scripts/
│   └── validate_trace.py
└── tests/
    ├── fixtures/
    └── test_validate_trace.py
```

长期机器追踪记录：

```text
.trace/<effort-id>/<task-id>/
├── task.json
├── result.json
└── evidence/          # 仅在确有必要时创建
```

人类活跃工作区保持现状：

```text
.scratch/<effort-id>/
├── spec.md
├── map.md
└── issues/<NN>-<slug>.md
```

`.scratch` 与 `.trace` 只通过稳定 ID 和仓库相对路径互相引用，不复制整份 PRD 或 ticket 内容。

## 6. 标识规则

- `effortId` 和 `taskId` 都是小写 kebab-case。
- `taskId` 默认使用 ticket 文件名去掉 `.md`，例如 `01-add-city-search`。
- 全局追踪标识 `traceId` 为 `<effortId>/<taskId>`。
- Git trailer 使用 `Task-ID: <traceId>`，避免不同 effort 的同号 ticket 冲突。
- 所有文件引用使用仓库根目录相对路径，禁止绝对路径和 `..` 跳转。

## 7. 生命周期

1. 读取 `AGENTS.md` 指定的稳定文档和活跃工作文件。
2. 若没有 `.scratch/<effort>/spec.md`、`map.md` 和 ticket，先创建人类可读的需求规格与任务拆解。
3. 从 ticket 生成 `.trace/<effort>/<task>/task.json`。
4. 校验 JSON 结构、来源文件、依赖、需求到验收的覆盖关系。
5. 执行审批门：
   - ticket 为 `ready-for-agent` 且 `task.json` 没有扩大范围时自动批准；
   - 来源缺失、含糊、扩大范围或改变验收时写入 `needs-input` 并停止修改代码；
   - 用户明确要求先审阅计划时始终等待确认。
6. 将 ticket 标记为 `claimed`，将任务标记为 `in-progress`，按依赖顺序执行计划。
7. 每个实现提交都带 `Task-ID` trailer；首个实现提交同时纳入 `task.json`。
8. 按 `acceptanceCriteria` 执行验证，保存实际结果而不是只保存命令名称。
9. 生成 `result.json`，引用真实实现提交 SHA，并压缩长期上下文。
10. 将 ticket 标记为 `resolved`，将任务标记为 `closed`。
11. 单独提交关闭记录：`chore(trace): close <traceId>`。

## 8. `task.json` 契约

`task.json` 是执行契约，不是聊天记录。顶层字段按 UI 常用信息优先排列：

- Schema 元数据：`$schema`、`schemaVersion`、`kind`。
- 展示与身份：`traceId`、`effortId`、`taskId`、`title`、`summary`、`taskType`、`status`、`priority`、`labels`。
- 来源：`source.spec`、`source.map`、`source.ticket`、`source.references`。
- 意图：`intent.problem`、`intent.objective`、`intent.userValue`。
- 范围：`scope.inScope`、`scope.outOfScope`、`scope.assumptions`。
- 需求：带稳定 `REQ-*` ID 的 `requirements[]`。
- 验收：带稳定 `AC-*` ID、验证方式和期望结果的 `acceptanceCriteria[]`。
- 调度：`plan.steps[]`，每步包含 `STEP-*` ID、依赖、目标路径、覆盖的需求和验收、并行标志与状态。
- 约束与依赖：`constraints[]`、`dependencies.tasks[]`。
- 审批：`approval.mode`、`approval.status`、`approval.reason`。
- 执行基线：`execution.baseCommit`、`execution.branch`。
- 时间：`timestamps.createdAt`、`updatedAt`、`startedAt`、`closedAt`。

重要结构约束：

- 每个需求至少关联一个验收 ID。
- 每个验收至少被一个计划步骤覆盖。
- 依赖 ID 必须存在，且计划依赖图不得成环。
- `parallelizable: true` 只表示允许并行，不表示必须并行。
- `status: needs-input` 时审批状态必须为 `needs-input`。
- `status: closed` 时必须存在同目录 `result.json`。

## 9. `result.json` 契约

`result.json` 是权威的上下文压缩包。后续 AI 应先读它，再按引用回看 Git、PRD、ticket 或证据。

主要字段：

- Schema 与身份：`$schema`、`schemaVersion`、`kind`、`traceId`、`effortId`、`taskId`、`title`。
- 结果摘要：`outcome`、`summary`。
- 上下文胶囊 `contextCapsule`：原始意图、交付行为、关键决策及原因、必须保留的不变量、未来修改提示、未解决事项。
- 覆盖结果：`requirementResults[]` 和 `acceptanceResults[]`。
- 改动：`changes.files[]` 与 `changes.commits[]`；文件条目记录用途、主要符号及对应需求 ID。
- 验证：`validation.status` 和 `validation.checks[]`；每项保存命令、退出码、实际结果、关联验收和可选证据引用。
- 风险与后续：`risks[]`、`followUps[]`。
- 证据索引：`evidence[]`，只保存类型、路径或 Git 引用、摘要及脱敏状态。
- 来源信息：`provenance.baseCommit`、`provenance.implementationHead`、生成者与完成时间。

关闭约束：

- `outcome: completed` 要求全部必需验收为 `passed`。
- `changes.commits` 只记录实现提交，不记录尚未产生的关闭提交，避免自引用。
- 每个实现提交必须存在并包含完全匹配的 `Task-ID` trailer。
- `changes.files` 必须覆盖实现提交范围内的非追踪文件变更。
- 验证失败、未运行或部分通过时不得声明完整完成。

## 10. AI 调度规则

- 每次只选择依赖全部完成的 `pending` 步骤。
- 默认串行执行；只有多个步骤均标记为可并行、目标路径不重叠、无直接或间接依赖时才允许并行。
- 每完成一步就更新其状态和 `updatedAt`，但不得改写已批准的需求、范围和验收；这些内容如需变化必须重新经过审批门。
- 继续旧任务时先按 `traceId` 查找现有记录，禁止为同一 ticket 创建第二套目录。
- AI 不从旧会话猜测完成状态；以 `task.json`、`result.json`、Git 和实际工作树为准。
- 若 JSON 与 Git 冲突，Git 决定“实际发生了什么”，来源文档决定“原本要求什么”，冲突必须在结果中显式记录。

## 11. 上下文压缩与证据策略

借鉴 Goose 的分层思想，完整历史与 Agent 当前上下文分开保存：

- Git、PRD、ticket 和可选证据保存可审计事实。
- `result.json.contextCapsule` 保存后续 AI 默认加载的高密度上下文。
- 不复制完整会话、完整 diff、生成文件全文或冗长测试日志。
- 只有当简短结果不足以证明关键结论时才创建 `evidence/`。
- 证据必须脱敏，并在 `result.json.evidence` 中记录摘要和引用。

这套记录提供恢复入口，但不是持久化工作流引擎。若未来引入真实外部副作用或长时间运行任务，再单独设计幂等键、步骤日志和不确定状态对账。

## 12. Skill 触发边界

隐式触发：

- 功能、缺陷、重构。
- API、数据库、配置、依赖、构建、部署行为变化。
- 新增或改变测试。
- 继续此前未完成的实现任务。

不触发：

- 只读分析、解释、评审或状态报告。
- 不改变行为的纯文字或格式调整。
- 明确不会提交的抛弃式原型。

显式调用 `$tracing-code-changes` 始终触发。

## 13. 基线压力测试结论

在没有本 Skill 时，三个独立代理分别提出了 `spec.md + map.md`、`baseline.md` 和 `handoff.md` 等不同记录方式。它们普遍能守住范围和验证原则，但没有自然形成：

- 统一的 `task.json` 与 `result.json`。
- 稳定的 task/requirement/acceptance/step ID。
- 可机器检查的覆盖关系和依赖图。
- 精确的实现提交 trailer 与关闭提交协议。
- 后续 AI 的权威加载顺序。

因此 Skill 应使用正向结构契约和确定性校验脚本塑造输出，不依赖代理自行发明记录格式。

## 14. 验证策略

- 使用 Python 标准库实现校验器，避免给绿色项目引入包管理依赖。
- 单元测试覆盖有效记录、缺字段、未知字段、非法 ID、断裂引用、依赖环、关闭但缺结果、完成但验收失败、提交 trailer 不匹配等行为。
- 使用 Skill 官方 `quick_validate.py` 校验 Skill 元数据和目录。
- 使用三组基线场景再次前向测试，确认代理能够生成统一记录、执行审批门并正确压缩上下文。
- 最终在本次 Skill 创建任务上自举生成一组真实 `task.json` 和 `result.json`。
