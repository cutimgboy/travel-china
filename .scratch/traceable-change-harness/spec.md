# 可追踪代码改动 Harness 规格

## 问题

Travel China 已有 `.scratch/` 人类工作记录和 Git 变更历史，但缺少统一、长期、可由 AI 直接执行和校验的机器任务契约。不同代理会自行发明 `handoff.md`、`baseline.md` 等格式，后续 AI 难以稳定恢复需求、范围、验证和设计原因。

## 目标

在仓库中创建 `tracing-code-changes` Skill，使每个会提交的需求、缺陷或重构都形成以下闭环：

1. 编写或确认人类可读的 PRD、map 和 ticket。
2. 修改代码前生成并校验 `task.json`。
3. 按需求、验收和步骤依赖执行实现。
4. 用真实命令和结果完成验证。
5. 实现提交带稳定 `Task-ID` trailer。
6. 生成 `result.json` 压缩上下文并单独提交关闭记录。

## 非目标

- 不修改 Travel China 产品运行时代码。
- 不引入 SQLite、消息队列、事件流或第三方 Python 包。
- 不保存完整聊天、完整 diff 或默认保存工具原始日志。
- 不将 Skill 扩展为跨仓库通用方案。

## 交付物

- `.agents/skills/tracing-code-changes/` 仓库级 Skill。
- `task.schema.json` 与 `result.schema.json`。
- 只依赖 Python 标准库的追踪记录校验器和单元测试。
- `docs/agents/change-trace.md` 中文协作者说明。
- 本 effort 自举生成的 `task.json` 与 `result.json`。

## 语言规则

- 本规格、ticket 和协作者文档使用中文。
- Skill 指令、工作流参考、JSON 字段名和 Schema 描述使用英文。
- Codex Skill UI 元数据使用中文。

## 验收标准

- **AC-001**：Codex 能发现 Skill，且会对需要提交的行为改动隐式触发。
- **AC-002**：`task.json` 与 `result.json` 由严格、版本化的 JSON Schema 约束。
- **AC-003**：校验器能发现结构、路径、交叉引用、依赖环、关闭状态和 Git trailer 错误。
- **AC-004**：Skill 明确审批门、依赖调度、续做恢复、范围变化和验证失败时的处理方式。
- **AC-005**：完成记录能关联真实实现提交、改动文件、需求、验收和实际验证结果。
- **AC-006**：人类文档为中文，AI 契约为英文，UI 元数据为中文。

## 设计来源

- [`可追踪代码改动 Skill 设计`](../../docs/superpowers/specs/2026-08-09-traceable-change-skill-design.md)
- [`可追踪代码改动 Skill 实施计划`](../../docs/superpowers/plans/2026-08-09-traceable-change-skill.md)
