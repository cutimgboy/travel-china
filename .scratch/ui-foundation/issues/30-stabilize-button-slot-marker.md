# 稳定 Button slotted marker

Status: resolved

Type: bugfix

Blocked by: 29

## 目标

修复 slotted child 的普通 `data-slot` 属性可覆盖 Button 共享 marker 的唯一 scoped review finding。

## 范围

- 为 `<Button asChild><a data-slot="link">` 写真实回归，最终 output 必须保持 `data-slot="button"`。
- 以最小实现让 Radix Slot 的最终 child marker 归属 Button，并保留 Button 的既有行为契约。
- 验证 Task 29 city CTA marker/navigation、完整 UI/Web/Playwright 和未变视觉基线。

## 非范围

- 业务 marker、产品文案、视觉样式、snapshot、依赖、Next 策略或已关闭 trace/result。

## 验收

- child marker 冲突在旧实现真实 RED，在最小修复后 GREEN；不 mock Slot 或 source grep。
- UI full tests、Web test/build、normal Playwright 2/2、fixed pnpm frozen install、fresh ui:check、trace Git、diff 与 clean status 均通过，三个 PNG SHA-256 不变。

## Comments

- 2026-08-11：范围由 Task 29 scoped review finding 明确限定；仅修复 Radix child ordinary props 的覆盖行为。
- 2026-08-11：初始 Task 30 trace validation 已通过；ticket 原状态为 ready-for-agent，合同匹配明确授权 finding，自动批准并 claim。

## Answer

- slotted child 即使带有 `data-slot="link"`，最终 DOM 也稳定输出 `data-slot="button"`；native Button 与真实 Next 城市 CTA 既有 marker/navigation 契约保持通过。
- UI 96/96、Web build、normal Playwright 2/2、fresh `ui:check` 与固定 pnpm frozen install 通过；三张 PNG SHA-256 未变。
