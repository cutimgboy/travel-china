# 修正 UI 质量门审查缺口

Status: resolved

Type: bugfix

Blocked by: 08

## 目标

在唯一集中修复轮中关闭 Task 8 review 确认的 retry、CI 路径覆盖、边界扫描和 mutation-suite 门禁缺口，并纳入同一 checker/现有行为的最小 standards 修正。

## 范围

- CI 至少一次 Playwright retry，并保留 `trace: on-first-retry`。
- UI workflow 覆盖 gate 自身和现有根配置路径。
- 边界 checker 覆盖所有 workspace consumer、组件 CSS、完整导出形式、裸跨应用包名和 sibling-app 相对导入。
- `check:boundaries` 先跑 mutation suite，再扫描真实 workspace；Task 8 的精确 `ui:check` 字符串不变。
- Web 首图只使用一种 Next 16.3 preload 策略；Task 7 map row 修正为 resolved。

不修改三张视觉基线、产品功能、格式化 baseline 或 Task 7/8/26 已关闭 trace/result。

## 验收

- 每个 checker 盲点都有独立 mutation RED→GREEN。
- 配置测试证明 CI retry、first-retry trace 和 workflow path coverage。
- focused tests、fresh `pnpm ui:check`、trace/Git validation、diff check 全部通过，三张 PNG 未变化。

## Comments

- 2026-08-11：范围来自 Task 8 review 与 controller 指定的同一轮 standards 最小修正。

## Answer

- 已补齐 CI retry 与 gate-owning workflow paths，`check:boundaries` 现在先运行 15 个 config/mutation tests，再扫描真实 workspace。
- checker 已覆盖所有 workspace consumer 深层 UI imports、组件 CSS tokens、syntax-aware export identifiers、裸跨应用包名与 sibling-app 相对 imports。
- Web 首图只保留 Next 16.3 preload，后续图片仍 lazy；三张视觉基线 SHA-256 未变化；Task 7 map row 已修正为 resolved。
- focused checks、fresh `pnpm ui:check`、diff 与 trace/Git validation 全部通过。
