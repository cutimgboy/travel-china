# 修正最终 UI 审查缺口

Status: resolved

Type: bugfix

Blocked by: 03, 05, 06, 08, 27

## 目标

在 UI component library 分支唯一一次 final whole-branch 修复波次中，关闭最终审查确认的全部 Important 与 Minor findings，并以真实 RED→GREEN、浏览器视觉检查、固定 pnpm 和 fresh full gate 留下可复验结果。

## 范围

- 修正 Button `asChild` 的 Server/RSC Seam，恢复城市页 Next `Link` 组合，并以真实 Next Server Component + Link 构建/浏览器回归证明。
- 修正 Web、Admin、Select、Dialog 的无效 Tailwind utility，保持主次文字层级、真实 container radius，并移除未实现动画 utility，保留 reduced-motion 无动画决策。
- 为 Admin full-page 截图增加 hydration readiness，更新且正常复跑仅受影响的 Admin baselines，并人工检查 full-page 与 Dialog 截图。
- 将 `patches/**` 纳入 CI push/PR path 和可执行配置契约。
- 保留 DataTable 自定义 `cell` 的合法 `null` 返回；把 Select controlled-open 回归改为真实传入 `open` 并由 harness 驱动。
- 遵循 Next 16.3 bundled 官方文档：忽略并取消跟踪两端 `next-env.d.ts`，typecheck 先 typegen 再 tsc，隔离 stale dev route types。
- 同步 map 01/02/03/09 lifecycle，并增加 map↔ticket 可执行一致性检查。
- 用 `packageManager` 声明的 pnpm 11.21.0 规范化 lockfile，保持 Radix patch 内容/hash，忽略 lockfile 的 Prettier 格式化，并保护 frozen install。
- 运行 focused、完整组件、Storybook、双应用 typecheck/build、Playwright update→normal、boundaries/config/lifecycle、pnpm 11.21.0 frozen install、fresh `ui:check`、trace Git、diff 与 clean status 验证；输出 final fix report。

## 非范围

- 不修改任何已关闭 trace/result 或其历史 Answer。
- 不改变产品文案、业务领域、三大架构、依赖版本或 Task 8 的精确 `ui:check` 顶层命令字符串。
- 不复制旧 Vite 原型 runtime，不无关更新 Web 视觉 baseline，不做大范围格式化。

## 验收

- 每个 finding 都有在旧实现上按预期失败的真实 focused test/check，以及修复后的对应 GREEN。
- 已编译 CSS 或 browser computed style 证明 semantic text、container radius 和动画决策真实生效。
- Next Server Component + Link Seam 经生产 build 和 Playwright 覆盖；Admin baseline 在 hydration ready 后 update→normal，且人工检查无 hydration、圆角或层级异常。
- 固定 pnpm 11.21.0 frozen install、所有 focused/full gates、Task 28 `--check-git` 和最终 clean status 通过。

## Comments

- 2026-08-11：范围来自 controller 提供的 final whole-branch review；该 ticket 是唯一修复波次，不扩展产品或架构。
- 2026-08-11：初始 trace validation 通过；ticket 原状态为 ready-for-agent，合同未扩展验收，已自动批准并 claim。
- 2026-08-11：实现提交 `cfb16968bf55cb12c09e6f4d6004019383bcb494` 通过 fresh `pnpm ui:check`；仅两张 hydration-ready Admin baseline 更新，Web baseline 保持不变。

## Answer

- 已关闭全部 final whole-branch Important/Minor findings：Button/Next Link Server seam、compiled semantic CSS、Admin hydration 视觉、CI patches 路径、DataTable null cell、Select controlled open、Next generated types、lifecycle 和固定 pnpm hermeticity 均有 RED→GREEN 与 fresh 完整门禁证据。
- `pnpm ui:check` 通过：21 个 policy/config/mutation checks、106 个单元测试、Storybook、Web/Admin typecheck/build 与 Playwright normal 2/2 全绿；pnpm 11.21.0 frozen install、Radix patch hash、所有既有 trace Git 验证、Task 28 provenance、diff 与 clean status 也通过。
- 最终证据报告位于 `.superpowers/sdd/2026-08-09-ui-component-library/final-fix-report.md`；实现提交为 `cfb16968bf55cb12c09e6f4d6004019383bcb494`。
