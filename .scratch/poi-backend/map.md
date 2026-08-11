# POI 后端首条纵向切片任务地图

| 编号 | Ticket | 状态 | 依赖 |
|---|---|---|---|
| 01 | [建立 Go 运行与测试基础](issues/01-bootstrap-go-runtime.md) | resolved | 无 |
| 02 | [建立 POI OpenAPI 与双端生成](issues/02-establish-poi-openapi.md) | resolved | 01 |
| 03 | [建立 POI 数据库 Schema](issues/03-create-poi-database-schema.md) | resolved | 01 |
| 04 | [实现 POI 领域与持久化](issues/04-implement-poi-domain-and-persistence.md) | resolved | 14 |
| 05 | [开放 Admin POI HTTP Interface](issues/05-expose-admin-poi-http.md) | resolved | 04, 11, 12, 17, 18 |
| 06 | [实现发布与 Public POI 读取](issues/06-publish-and-read-pois.md) | resolved | 04, 11, 12, 17, 18 |
| 07 | [解析和规范化 POI 采集工作簿](issues/07-parse-poi-import-workbook.md) | resolved | 01 |
| 08 | [实现采集复核与应用](issues/08-review-and-apply-poi-imports.md) | resolved | 03, 04, 07, 17, 18 |
| 09 | [接通 Worker 与样例端到端验收](issues/09-run-worker-and-sample-acceptance.md) | ready-for-agent | 05, 06, 08 |
| 10 | [修复 Go bootstrap 生命周期与路由边界](issues/10-fix-bootstrap-lifecycle-and-routing.md) | resolved | 01 |
| 11 | [修复 POI OpenAPI 审查问题](issues/11-repair-poi-openapi-review.md) | resolved | 02 |
| 12 | [完成 POI OpenAPI 审查遗留修复](issues/12-complete-poi-openapi-review-repair.md) | resolved | 11 |
| 13 | [修复 PostGIS 测试 Harness 就绪竞态](issues/13-fix-postgres-harness-readiness.md) | resolved | 01 |
| 14 | [修复 POI Schema 审查问题](issues/14-repair-poi-schema-review.md) | resolved | 03 |
| 15 | [确定 POI 领域、契约与审计修复设计](issues/15-design-poi-domain-contract-audit-repair.md) | resolved | 04 |
| 16 | [编写 POI 领域、契约与审计修复实施计划](issues/16-plan-poi-domain-contract-audit-repairs.md) | resolved | 15 |
| 17 | [修复 POI 审计、营业日期与读取一致性](issues/17-repair-poi-audit-opening-read-consistency.md) | resolved | 16 |
| 18 | [补全 POI 公开电话与媒体本地化契约](issues/18-complete-poi-phone-media-contract.md) | resolved | 17 |

依赖关系：

```text
01 → 02
01 → 03 → 14 → 04
01 → 07
11 + 12 + 04 → 05
11 + 12 + 04 → 06
03 + 04 + 07 → 08
05 + 06 + 08 → 09
01 → 10
01 → 13
04 → 15
15 → 16 → 17 → 18
17 + 18 → 05
17 + 18 → 06
17 + 18 → 08
```

02、03、07 在 01 完成且文件不重叠时可以并行；05、06 在共同依赖完成且文件不重叠时可以并行。Task 14 作为已关闭 Task 3 的独立审查修复，完成后才解锁 04。Task 15 固化 Task 4 独立复审和跨层契约缺口的获批修复设计；Task 16 将设计展开为实施计划。Task 17、18 必须顺序执行，因为 Task 18 会把电话纳入 Task 17 建立的审计快照；两者都完成后才解锁 05、06、08。Task 05、06、08 均已关闭，因此 Task 09 的依赖现已全部满足并保持 `ready-for-agent`；本次收口未启动 Task 09。每个 ticket 单独建立 `.trace/poi-backend/<task-id>/`，实现提交和 trace-close 提交完成后才解锁下游 ticket。
