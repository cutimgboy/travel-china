# 实现表单原语

Status: resolved

Type: feature

Blocked by: 02

## 目标

以测试优先方式实现 Input 与 Field，让应用可以组合原生表单能力，并稳定关联 label、description 和 error。

## 范围

- Input 的原生属性、尺寸、invalid 与前后装饰。
- 高层 Field 对单个原生控制项的 label、description、error 和 id/ARIA 关联。
- required、invalid、错误播报、焦点和多语言 Stories。

不内置校验 schema、业务格式化、API 错误解析或 React Hook Form context。

## 验收

- autocomplete、name、type、inputMode 和 ref 能传到原生 input。
- Field 为控制项生成稳定 id，并正确关联 description/error。
- invalid 状态同时反映在语义、视觉和错误播报上。
- Input 与 Field 从根入口导出并通过行为与 axe 测试。

## Comments

- 2026-08-09：表单基础 Seam 已获批准；React Hook Form Adapter 明确保留在应用层。

## Answer

Input 现在保留原生 input 能力、尺寸、invalid 与无障碍装饰；generic Field 以稳定 id 关联 label、description 与 error，保留 caller id/ARIA tokens 并提供 required、alert 和 label-focus 语义。两者均从 `@travel-china/ui` 根入口导出，并有行为、axe、Storybook 与质量门验证。
