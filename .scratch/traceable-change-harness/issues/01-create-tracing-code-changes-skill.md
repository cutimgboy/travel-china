# 创建 tracing-code-changes Skill

Status: resolved

Type: tooling

Blocked by: none

## 目标

创建只服务 Travel China 的仓库级 Skill，让每次会提交的行为改动都以 `task.json` 开始、以 `result.json` 结束，并由脚本和 Git 提交协议提供可追踪性。

## 范围

- Skill 发现、隐式触发、审批门和调度规则。
- 两个严格 JSON Schema。
- 标准库 Python 校验器与自动化测试。
- 中文协作者文档和 UI 元数据。
- 本任务的首组真实追踪记录。

不修改产品运行时代码，不引入数据库或第三方依赖。

## 验收

继承 [`spec.md`](../spec.md) 的 AC-001 至 AC-006。

## 设计与计划

- [`设计规格`](../../../docs/superpowers/specs/2026-08-09-traceable-change-skill-design.md)
- [`实施计划`](../../../docs/superpowers/plans/2026-08-09-traceable-change-skill.md)

## Comments

- 2026-08-09：来源需求已确认，范围未扩大；按自动审批门认领。

## Answer

已创建仓库级 `tracing-code-changes` Skill、两个严格 JSON Schema、标准库校验器、15 个自动化测试、中文协作者文档和本任务首组真实追踪记录。

实现提交：`f0cb30503807b171915cdc817584932277e95c42`

验证结果：单元测试 15/15 通过；Skill 官方校验通过；三组独立前向测试分别验证紧急执行、含糊续做和上下文压缩；最终 Git-aware trace 校验通过。
