# 建立 UI 质量门与视觉基线

Status: resolved

Type: test

Blocked by: 07

## 目标

把组件库的格式、lint、类型、行为、Storybook、双应用构建和视觉回归变成一条可重复执行的质量门。

## 范围

- 根 Makefile/Turbo 的 `ui-check` 聚合入口。
- GitHub Actions 前端 UI workflow。
- Playwright Chromium 配置与 Web 默认、Admin compact、Dialog Overlay 三张基线。
- 人工键盘检查清单和最终边界扫描。

不接入 Chromatic，不发布 npm 包，不部署应用。

## 验收

- 干净环境可安装固定 lockfile 并运行完整 `ui-check`。
- CI 执行格式、lint、typecheck、Vitest、Storybook build、两个 Next build 和 Playwright。
- 三个视觉基线稳定，失败时输出可审阅差异。
- 深层导入、第三方类型泄漏、原型源码复制和业务词汇进入 UI 包的扫描均为空。

## Comments

- 2026-08-09：质量门和三类视觉基线来自获批设计；不引入托管视觉服务。

## Answer

- 已交付 deterministic Playwright Chromium 三张城市基线、可执行前端边界扫描、精确 `ui:check`/Make/CI 门禁和 `packages/ui` 消费者指南。
- `pnpm install --frozen-lockfile`、`pnpm ui:check`、`make ui-check`、边界测试、视觉基线检查与 trace/Git 验证均通过。
- 完整 RED/GREEN、告警根因和最终门禁证据见 `.superpowers/sdd/2026-08-09-ui-component-library/task-8-report.md`。
