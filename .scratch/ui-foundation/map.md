# UI 基础组件库任务地图

| 编号 | Ticket | 状态 | 依赖 |
|---|---|---|---|
| 01 | [初始化前端工作区](issues/01-bootstrap-frontend-workspace.md) | resolved | 无 |
| 02 | [建立 UI Harness 与设计令牌](issues/02-build-ui-harness-and-tokens.md) | resolved | 01 |
| 03 | [实现展示与动作原语](issues/03-build-presentational-primitives.md) | resolved | 02 |
| 04 | [实现表单原语](issues/04-build-form-primitives.md) | resolved | 02 |
| 05 | [实现 Select 与 Dialog](issues/05-build-select-and-dialog.md) | resolved | 03, 04 |
| 06 | [实现 DataTable](issues/06-build-data-table.md) | resolved | 03, 04 |
| 07 | [实现城市验证切片](issues/07-build-city-validation-slice.md) | resolved | 03, 04, 05, 06 |
| 08 | [建立 UI 质量门与视觉基线](issues/08-establish-ui-quality-gates.md) | resolved | 07 |
| 09 | [加固前端边界检查](issues/09-harden-frontend-boundary-check.md) | resolved | 01 |
| 10 | [修复 UI Harness 契约](issues/10-fix-ui-harness-contract.md) | resolved | 02 |
| 11 | [加强 Token Alias 测试](issues/11-strengthen-token-alias-test.md) | resolved | 10 |
| 12 | [修复展示原语回归](issues/12-fix-presentational-primitives.md) | resolved | 03 |
| 13 | [更正 Task 12 ticket 状态](issues/13-correct-task-12-ticket-status.md) | resolved | 12 |
| 14 | [更正 Task 13 ticket 状态](issues/14-correct-task-13-ticket-status.md) | resolved | 13 |
| 15 | [收紧 Task 14 ticket Status 断言](issues/15-anchor-task-14-ticket-status-assertion.md) | resolved | 14 |
| 16 | [解析 ticket 顶部 Status 元数据](issues/16-parse-ticket-metadata-status.md) | resolved | 15 |
| 17 | [修复表单原语视觉状态](issues/17-fix-form-primitive-visual-states.md) | resolved | 04 |
| 18 | [统一表单控件焦点颜色](issues/18-align-form-control-focus-colors.md) | resolved | 04, 05（实现状态） |
| 19 | [记录 Task 18 Git 追踪验证](issues/19-record-task-18-git-trace-validation.md) | resolved | 18 |
| 20 | [渲染连续的表单控件焦点轮廓](issues/20-render-single-form-control-focus-outline.md) | resolved | 18, 19 |
| 21 | [细化表单控件焦点轮廓](issues/21-refine-form-control-focus-outline.md) | resolved | 20 |
| 22 | [修复焦点轮廓测试与干净质量门](issues/22-fix-focus-outline-tests-and-clean-gates.md) | resolved | 21 |
| 23 | [修复 Select/Dialog 验收缺口](issues/23-correct-select-dialog-acceptance-gaps.md) | resolved | 05, 22 |
| 24 | [证明 Dialog 精确焦点环回回归](issues/24-prove-dialog-wrap-regressions.md) | resolved | 23 |
| 25 | [细化 DataTable 视觉层级](issues/25-refine-data-table-visual-hierarchy.md) | resolved | 06（实现状态） |
| 26 | [修正城市验证切片行为](issues/26-correct-city-validation-slice-behavior.md) | resolved | 07 |
| 27 | [修正 UI 质量门审查缺口](issues/27-correct-ui-quality-gate-review-gaps.md) | resolved | 08 |
| 28 | [修正最终 UI 审查缺口](issues/28-correct-final-ui-review-gaps.md) | resolved | 03, 05, 06, 08, 27 |
| 29 | [关闭最终 UI 审查残留](issues/29-close-final-ui-review-residuals.md) | resolved | 28 |
| 30 | [稳定 Button slotted marker](issues/30-stabilize-button-slot-marker.md) | resolved | 29 |
| 31 | [使 UI trace source 可移植](issues/31-make-ui-trace-sources-portable.md) | resolved | 30 |
| 32 | [使 trace archive 与 SDD 工具兼容](issues/32-make-trace-archive-tool-compatible.md) | resolved | 31 |
| 33 | [执行 trace archive roundtrip](issues/33-enforce-trace-archive-roundtrip.md) | resolved | 32 |
| 34 | [关闭 trace archive proof gaps](issues/34-close-trace-archive-proof-gaps.md) | resolved | 33 |
| 35 | [拒绝 multi-run SDD paths](issues/35-reject-multirun-sdd-paths.md) | resolved | 34 |

依赖关系：

```text
01 → 02 ─┬→ 03 ─┬→ 05 ─┐
         └→ 04 ─┤      ├→ 07 → 08
                └→ 06 ─┘
```

03 与 04 在文件不重叠时可以并行；05 与 06 在其依赖完成且文件不重叠时可以并行。其余 ticket 串行执行。每个 ticket 单独创建 `.trace/ui-foundation/<task-id>/`，完成实现提交和关闭提交后再解锁下游 ticket。
