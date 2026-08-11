# 初始化前端工作区

Status: resolved

Type: build

Blocked by: none

## 目标

建立 pnpm/Turbo 根工作区、共享 TypeScript/ESLint 配置以及 Web/Admin 两个最小 Next.js App Router 应用，使后续 UI 包有稳定消费端。

## 范围

- 根 Node 工作区清单、lockfile、Turbo、Prettier、Git ignore 和 Makefile 前端入口。
- `packages/config` 的共享 TypeScript 与 ESLint 配置。
- `apps/web` 与 `apps/admin` 的最小 App Router、Tailwind PostCSS、lint/typecheck/build 脚本。
- 两个应用的 `transpilePackages: ["@travel-china/ui"]` 预配置。

不建立业务页面、UI 组件、Go 服务或部署配置。

## 验收

- pnpm 能发现三个工作区包。
- 根格式检查、lint 和 typecheck 命令可运行。
- 两个 Next.js 应用分别通过生产构建。
- Web 与 Admin 不互相导入页面或 feature 代码。

## Comments

- 2026-08-09：用户批准 UI 组件库设计和顺序实施方向；范围与验收已明确，可由代理执行。

## Answer

- 已建立 pnpm/Turbo 根工作区、共享配置和独立的 Web/Admin Next.js 应用。
- 边界检查、格式化、lint、类型检查、测试及两端生产构建全部通过；详见 `.trace/ui-foundation/01-bootstrap-frontend-workspace/result.json`。
