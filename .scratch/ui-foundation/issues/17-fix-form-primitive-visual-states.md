# 修复表单原语视觉状态

Status: resolved

Type: bugfix

Blocked by: 04

## 目标

修复 Task 4 review 发现的两个视觉状态回归：Field 注入的 invalid 语义必须驱动 Input danger 样式，prefix/suffix gutter 必须跟随 Input 的 sm/md/lg 与 compact density token。

## 范围

- 让 Input 从显式 `invalid` 或 caller/Field 提供的 true `aria-invalid` 派生同一个视觉 invalid 状态，同时保持 caller ARIA precedence。
- 为 prefix/suffix decoration container 使用与 `inputSize` 对应的 density padding token。
- 添加 composed Field/Input danger class 与 decorated sm/lg compact-aware 回归测试。
- 追加 Task 4 fix round 证据，不修改已关闭 Task 4 trace。

## 非范围

- 不改 Field public Interface、validation rules、form-library adapter、全局 token、Stories 或其他组件。
- 不回写 `.trace/ui-foundation/04-build-form-primitives/` 的闭合历史。

## 验收

- `<Field invalid><Input /></Field>` 同时输出 `aria-invalid="true"`、danger border 与 danger focus border class。
- caller `aria-invalid="true"` 也驱动 danger 样式；caller false 保持 false 且不驱动 danger 样式；显式 `invalid` 继续优先输出 true。
- decorated sm prefix 与 lg suffix 的 gutter、input height 和 reservation 分别消费对应 size 的 density token；compact scope 不改变 Interface 或 class mapping。
- focused/full UI tests、typecheck、lint、Storybook、boundaries 与 trace Git validation 通过。

## Comments

- 2026-08-09：review findings 只要求修复 Task 4 的 invalid visual derivation 与 decoration gutter size mapping。

## Answer

Input 现在从显式 `invalid` 或 boolean/string true `aria-invalid` 派生 danger visual state，同时保持 caller false 与显式 invalid precedence；prefix/suffix gutter 通过 `inputSize` 选择 sm/md/lg density padding token。composed Field/Input 与 decorated sm/lg compact-aware 回归测试均已记录 RED/GREEN。
