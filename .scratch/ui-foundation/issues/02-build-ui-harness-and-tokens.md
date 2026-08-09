# 建立 UI Harness 与设计令牌

Status: resolved

Type: tooling

Blocked by: 01

## 目标

建立 `@travel-china/ui` 的公共 Seam、语义令牌、默认与 compact 密度、Vitest/Testing Library/axe 测试 Harness 和 Storybook 工作台。

## 范围

- `packages/ui` 包清单、显式根导出和单一样式入口。
- primitive、semantic、density、globals 四层样式与 Tailwind v4 映射。
- class 合并和 ref 组合内部工具。
- Storybook、jsdom、Testing Library、axe 与必要浏览器 API polyfill。

不实现首批八个组件，不加入应用品牌 Hero 或业务词典。

## 验收

- 两个应用与 Storybook 可导入 `@travel-china/ui/styles.css`。
- Admin compact scope 只改变密度变量。
- token 契约测试阻止组件绕过语义层。
- Storybook 静态空工作台和 UI 包 typecheck 可通过。

## Comments

- 2026-08-09：用户批准 CSS 变量 + Tailwind、Storybook 起步和 Admin 密度 scope；范围未扩大。

## Answer

已建立私有 `@travel-china/ui` Harness、语义设计令牌、default/compact 密度 scope、Vitest/axe 测试基线与 Storybook 工作台；Web/Admin 已消费共享样式并通过独立构建和边界检查。
