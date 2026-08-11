# 实现城市验证切片

Status: resolved

Type: feature

Blocked by: 03, 04, 05, 06

## 目标

用静态城市 fixture 在 Web 与 Admin 建立首个纵向切片，验证共享 UI Seam、Server/Client 边界和默认/compact 密度。

## 范围

- Web 城市列表：Button、Card、Badge；城市卡片留在 `apps/web/features/city`。
- Admin 城市列表：Button、Input、Select、Badge、Dialog、DataTable；列与操作留在 `apps/admin/features/city-management`。
- Admin 城市编辑基础表单：Field、Input、Select、Button。
- 正常、Loading、Empty、Error 四种 fixture 状态和 feature 测试。

不接入 API、权限、真实保存、完整城市详情或后台 19 个配置 Section。

## 验收

- 两个应用只通过 `@travel-china/ui` 根入口导入共享组件。
- Admin 根布局使用 `data-density="compact"`，不 fork 组件。
- Web 展示 Module 保持 Server Component；Admin 只在需要交互的 feature 边界声明 `use client`。
- 四种状态可确定性访问并通过 feature 测试。

## Comments

- 2026-08-09：用户批准以城市列表和基础编辑表单验证组件库，不扩展到真实业务流程。

## Answer

- 已交付 `/zh-CN/cities` 和 `/admin/cities` 本地确定性验证切片：Web 保持 Server Component，Admin 以 layout-scoped compact density 和最小 client feature/form 边界消费 `@travel-china/ui` 根入口。
- Web/Admin feature suites、两端 typecheck/build、边界检查、root-import/client-directive 检查与三张批准资产 SHA-256 检查均已通过；完整记录见 `.superpowers/sdd/2026-08-09-ui-component-library/task-7-report.md`。
