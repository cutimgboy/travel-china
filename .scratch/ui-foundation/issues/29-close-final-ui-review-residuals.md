# 关闭最终 UI 审查残留

Status: resolved

Type: bugfix

Blocked by: 28

## 目标

用一个追加且窄范围的 corrective task 关闭 final scoped re-review 的两项 load-bearing 残留与一项 lifecycle checker edge case。

## 范围

- 为 Button-asChild 组合到真实 Next `Link` 建立稳定、通用的运行时标记，并以 Web Server Component、生产 build 与 Playwright 导航证明城市 CTA 使用共享 Button。
- UI workflow 的 push/pull-request paths 与可执行配置契约都覆盖 `.gitignore` 和 `.scratch/ui-foundation/**`。
- lifecycle checker 明确拒绝重复 ticket ID，并在 map 编号存在独立唯一性契约时拒绝重复编号；真实 claimed/resolved scan 仍通过。

## 非范围

- 产品文案、视觉样式、快照、依赖或 lockfile、Next generated policy、业务逻辑、Web/Admin/Storybook 架构。
- 修改已关闭 trace/result 或更新视觉 snapshot。

## 验收

- 每项均先观察真实 RED，再以最小实现 GREEN；Button 回退成复制样式的 anchor 时，真实浏览器 CTA 组合检查失败但导航仍保留。
- 配置测试先在旧 workflow 因所需路径缺失而失败，workflow 补齐后通过；Task 8 的 `ui:check` 顶层字符串保持不变。
- lifecycle mutation 通过真实 checker 输出/exit 证明重复 map 行不再被接受，Task 29 claimed/resolved 的真实 map scan 均通过。
- focused tests、UI package tests、Web build/Playwright normal、Storybook、固定 pnpm 11.21.0 frozen install、fresh `ui:check`、trace Git validation、diff 和 clean status 全部通过，三张 PNG SHA-256 不变。

## Comments

- 2026-08-11：范围由用户明确授权；这是 Task 28 后唯一追加的 scoped re-review corrective task。
- 2026-08-11：初始 trace validation 已通过；ticket 原状态为 ready-for-agent，合同未扩大范围，按明确授权自动批准并 claim。

## Answer

- Button 的 native 与 slotted 输出现在都带有稳定、通用的 `data-slot="button"`；真实 Next 城市 CTA 在浏览器中先证明共享 Button 组合，再成功导航。
- UI workflow 和可执行配置契约都覆盖 `.gitignore` 与 `.scratch/ui-foundation/**`；Task 8 的 `ui:check` 顶层字符串未改变。
- lifecycle checker 现在明确拒绝重复 ticket ID 和重复 map 编号；Task 29 claimed/resolved 的真实 29-row scan 均通过。
- 所有 focused/full gates、固定 pnpm 11.21.0 frozen install、Playwright normal 2/2 与三个未变 PNG SHA-256 均已记录在 `.superpowers/sdd/2026-08-09-ui-component-library/task-29-report.md`。
