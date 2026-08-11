# 实现展示与动作原语

Status: resolved

Type: feature

Blocked by: 02

## 目标

以测试优先方式实现 Button、Card 和 Badge，建立一致的组件目录、显式导出、变体和 Story 规范。

## 范围

- Button 的变体、尺寸、loading、原生属性和 `asChild`。
- Card 的结构原语。
- Badge 的六种语义变体。
- 三个组件的行为、axe、密度、长文本与多语言 Stories。

不实现城市卡片、统计卡片、权限或发布状态映射。

## 验收

- Button 保持原生提交语义，loading 时忙碌且不会重复触发，icon-only 调用必须有可访问名称。
- Card 默认不可交互；链接或按钮由调用方显式组合。
- Badge 的状态始终含可读文本，组件不依赖业务枚举。
- 三个组件从根入口导出，并在默认与 compact scope 下通过测试和 Storybook 构建。

## Comments

- 2026-08-09：首批 Interface 已在获批设计中确认；范围未扩大。

## Answer

- 已实现并验证 Button、Card、Badge 的公共 Interface、行为/a11y 测试和 default/compact Stories。
- 实现提交：`c76b569d8a39a390f86235de92c88d0cbdc72a9f`。
