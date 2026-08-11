# 编写 POI 领域、契约与审计修复实施计划

Status: resolved

Type: bug

Blocked by: 15

## 目标

把已批准的 POI 领域、契约与审计修复设计展开成两个测试驱动、可独立实施和复审的 repair tickets，并把依赖真实写入任务地图。

## 范围

- 编写逐文件、逐接口、逐测试命令的实施计划。
- 创建 Task 17、18 ticket，明确顺序和下游依赖。
- 自检设计覆盖、占位文本和类型签名一致性。

不修改运行时代码、migration、OpenAPI 或生成代码。

## 验收

- 实施计划包含 required header、全局约束、准确文件、接口、RED/GREEN 命令和提交边界。
- Task 17、18 分别覆盖已批准设计的两个 repair 单元，且 05、06、08 依赖已更新。
- 计划不存在 `TBD`、`TODO`、`implement later` 或未定义类型。

## Comments

- 2026-08-10：用户批准书面设计并要求开始；沿用此前选择的 Subagent-Driven 执行方式。

## Answer

已在 `8c307bd9e50853203325302ce37b946eaad00df4` 交付包含 46 个可执行步骤的测试驱动实施计划，创建 Task 17、18 并把两项修复真实加入 Task 5、6、8 的依赖。计划完成设计覆盖、占位扫描、类型一致性和 trace validation，自此沿用 Subagent-Driven 方式从 Task 17 开始执行。
