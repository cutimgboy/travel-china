# 修复展示原语回归

Status: resolved

Type: bugfix

Blocked by: 03

## 目标

修复 Button loading `asChild` 的事件拦截顺序，并为 Card 补上可访问性回归覆盖。

## 范围

- 以 child `onClick` spy 证明 loading slotted link 不执行 child activation handler 且阻止默认导航。
- 为 Card 的 structural composition 增加 axe assertion，并通过未提交的临时 accessibility-breaking mutation 证明 RED。
- 更新 Task 3 report 的 fix-round 证据。

不修改关闭的 Task 3 trace，不扩展其他组件、variant、token 或业务知识。

## 验收

- loading `asChild` child handler 不执行，click default 被阻止。
- Card composition 无 axe violations，测试可被临时 mutation 真实击穿。
- focused/full UI tests、typecheck、lint、Storybook、boundaries 及 trace Git validation 均通过。

## Answer

`b85408b037721d79d116a84bb0c314b824591e90` 修复 loading slotted Button child-handler guard，并添加 mutation-proven Card axe regression coverage。
