# 加固前端边界检查

Status: resolved

Type: bugfix

Blocked by: 01

## 目标

修复前端工作区边界检查遗漏 CommonJS `require()` 和 TypeScript `import = require()` 形式的问题，并覆盖 Web/Admin 两个导入方向。

## 范围

- 仅修改 `scripts/check-frontend-boundaries.mjs` 及其可执行行为测试。
- 为 CommonJS `require()`、TypeScript `import = require()`、Admin→Web 与 Web→Admin 添加受控工作区回归测试。
- 不修改已关闭的 `01-bootstrap-frontend-workspace` trace 或其实现范围。

## 验收

- 从 Admin 对 `@travel-china/web/` 的 ESM、CommonJS 或 TypeScript import-equals 导入均使边界检查失败。
- 从 Web 对 `@travel-china/admin/` 的导入使边界检查失败。
- 有效工作区仍通过检查，且完整 Task 1 前端验证通过。

## Comments

- 2026-08-10：根据 Task 1 审查发现创建的窄范围后续票据；原 `01-bootstrap-frontend-workspace` trace 保持关闭且不可修改。

## Answer

- 已加固边界检查以拒绝 CommonJS `require()` 与 TypeScript `import = require()` 的跨应用导入，并覆盖 Web/Admin 两个方向。
- 真实边界检查、完整 Task 1 前端质量门和双应用生产构建均通过；详见 `.trace/ui-foundation/09-harden-frontend-boundary-check/result.json`。
