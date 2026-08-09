# 实现表单原语

Status: ready-for-agent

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
