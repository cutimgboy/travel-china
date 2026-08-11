# 实现 Select 与 Dialog

Status: resolved

Type: feature

Blocked by: 03, 04

## 目标

用 Radix Adapter 实现项目自有 Select 与 Dialog Interface，隐藏 Portal、焦点、键盘和 ARIA 复杂度。

## 范围

- 单选 Select 的受控/非受控状态、占位、分组和禁用项。
- Dialog 的受控/非受控状态、标题、可选说明、关闭按钮和焦点返回。
- 方向键、Enter、Escape、Tab 环、长内容、reduced motion、中文与英文 Stories。

不实现 Combobox、多选、远程加载、确认删除或发布业务。

## 验收

- 公共导出不包含 Radix 类型。
- Select 的键盘导航、禁用项和焦点返回通过自动化测试。
- Dialog 的初始焦点、焦点圈、Escape、关闭按钮名称和关闭后焦点返回通过自动化测试。
- Overlay 动效尊重 `prefers-reduced-motion`。

## Comments

- 2026-08-09：Radix 仅作为内部 Adapter 的方向已获批准；范围未扩大。

## Answer

- Select 与 Dialog 已由 `6e22e6e488d73e685aa0a4ca338c249902b38e39` 实现，并保留 project-owned public interface 与 Radix 私有边界。
- 当前分支的自动化质量门均通过；用户在可见本地 Storybook Dialog 页面完成 Tab/Shift+Tab、Enter、Space 与 Escape 焦点返回序列，作为 AC-006 的人工浏览器证据。
