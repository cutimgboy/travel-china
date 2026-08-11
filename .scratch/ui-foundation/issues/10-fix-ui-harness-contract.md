# 修复 UI Harness 契约

Status: resolved

Type: bugfix

Blocked by: 02

## 目标

修复 `@travel-china/ui` 的两个 Task 2 契约缺口：不得弱化共享 TypeScript 严格性，且 Tailwind semantic bridge 必须暴露规定的 action、radius 与 shadow alias。

## 范围

- 移除 UI package 的 `skipLibCheck` override，并将 Storybook-only 文件排除在 UI source typecheck 之外；用受控 TypeScript fixture 验证损坏依赖声明会被拒绝。
- 用公开 CSS artifact 的行为测试验证 `--color-action-primary`、`--radius-control` 与 `--shadow-overlay` 的 Tailwind alias 解析；最小化修复 styles bridge。
- 重新验证 UI tests/lint/typecheck、Storybook、双应用构建和边界检查。

## 非目标

- 不修改已关闭的 02 trace 或 result。
- 不升级依赖、不弱化共享 TypeScript config、不实现 Task 3 组件或产品功能。

## 验收

- UI package 不在任何配置中设置 `skipLibCheck: true`，且受控 fixture 的无效 `.d.ts` 使 `tsc` 非零退出。
- public CSS artifact 的 Tailwind `@theme inline` bridge 解析 `--color-action-primary`、`--radius-control` 与 `--shadow-overlay` 为语义 token。
- UI tests/lint/typecheck、Storybook、两个 Next.js build 和 boundaries 均通过；Storybook 大 chunk warning 如出现则记录。

## Comments

- 2026-08-10：根据 Task 2 审查发现创建；原 trace `ui-foundation/02-build-ui-harness-and-tokens` 保持关闭且不可变。

## Answer

已恢复 strict TypeScript dependency declaration 验证，并补齐三个公开 Tailwind semantic alias；完整 UI/消费者质量门通过。
