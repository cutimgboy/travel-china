# 实现 DataTable

Status: resolved

Type: feature

Blocked by: 03, 04

## 目标

以 TanStack Table 为内部 Adapter，实现项目自有泛型 DataTable Interface 和受控排序、选择、分页状态。

## 范围

- `DataTableColumn<T>`、排序、选择、分页和状态插槽的项目类型。
- 稳定 row id、表头语义、排序按钮、选择复选框、行操作区域和 compact 溢出。
- Loading、Empty、Error、正常数据、分页与多语言 Stories。

不请求 API，不管理 URL，不定义城市列，不实现权限、服务端分页协议或业务删除动作。

## 验收

- 根入口不导出 TanStack `ColumnDef` 或其他第三方类型。
- 排序、选择和分页完全受控，回调返回项目自有类型。
- 表头、排序状态、选择名称和行操作区域可由键盘访问。
- 四种数据状态和 compact 密度通过行为、axe 与 Story 测试。

## Comments

- 2026-08-09：DataTable 作为首期最深 Module 的 Interface 和非职责已获批准。

## Answer

DataTable 的项目自有泛型接口、受控排序/选择/分页、语义 table、四态、Stories 与自动化门禁均已完成。用户已明确确认 Default/Compact 场景的视觉与键盘验收，包括 Tab、Shift+Tab、Space、Enter、单层焦点环、本地化控件以及排序、选择、行操作和分页。
