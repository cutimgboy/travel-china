# 细化 DataTable 视觉层级

Status: resolved

Type: improvement

Blocked by: 06（实现状态）

## 目标

按已批准的方案 A 细化 DataTable 的轻边界、左右 gutter、表格滚动区和独立分页底栏。

## 范围

- 24px 默认与 20px Compact 两端 gutter。
- 表格专属横向滚动区、轻描边、微阴影和独立分页底栏。
- 缩短 Story 行操作可见文案，同时保留完整可访问名称。

不改变公共 props、受控状态、TanStack Adapter、业务列或分页协议。

## 验收

- 结构、样式、Story、自动化门禁和 Default/Compact 人工视觉与键盘检查满足已批准设计。

## Answer

用户已明确确认请求的 Default/Compact 视觉与键盘验收；重新运行的全部自动化门禁也已通过。DataTable 视觉层级细化完成。
