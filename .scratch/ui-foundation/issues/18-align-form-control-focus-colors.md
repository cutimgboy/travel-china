# 统一表单控件焦点颜色

Status: resolved

Type: bugfix

Blocked by: 04, 05（实现状态）

## 目标

让正常和无效的 Input/Select 焦点边框与外圈各自使用同一种现有语义颜色，避免正常状态红边蓝圈和无效状态红边蓝圈叠加。

## 范围

- Input 与 Select 静态焦点 class 的最小修正。
- Input/Select 真实组件 DOM 回归测试、Storybook computed-style 人工验证和映射质量门。
- 独立 Task 18 trace、结果和报告。

不修改 Button、Dialog 行为、Radix patch、依赖、Task 5 blocked trace 或其他组件。

## 验收

- 正常 Input/Select 使用 `--color-focus-ring` 作为 focus border 和 outer ring。
- 无效 Input/Select 保持 danger border，并使用 danger focus border 和 ring。
- 回归测试、Storybook computed-style 检查和指定质量门有实际记录。

Mapped boundary command: `pnpm check:boundaries`.

## Comments

- 2026-08-10：用户明确批准此独立 corrective scope；Task 5 的 Dialog keyboard acceptance 仍保持 blocked，未由本 ticket 声称完成。

## Answer

Input 与 Select 现在在正常焦点时统一使用 focus blue，在 invalid 焦点时统一使用 danger；真实组件回归、Storybook computed-style 检查和映射质量门均已记录。Task 5 的独立 Dialog keyboard blocker 未被修改或解除。
