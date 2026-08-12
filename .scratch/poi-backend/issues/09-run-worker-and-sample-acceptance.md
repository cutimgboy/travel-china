# 接通 Worker 与样例端到端验收

Status: resolved

Type: test

Blocked by: 05, 06, 08

## 目标

用 PostgreSQL Outbox/Jobs 接通 API 与 Worker，完成样例工作簿、POI 发布和公开读取的端到端质量门。

## 范围

- Outbox 到 Job 的幂等交接，以及 Job 的 `FOR UPDATE SKIP LOCKED` 领取、租约、指数退避、失败状态和人工重放。
- 工作簿解析、候选生成、决定应用和孤儿对账处理器；发布事件保留在 Outbox，搜索/CDN 消费器不在本切片中伪实现。
- Docker Compose PostgreSQL/PostGIS + S3 兼容对象存储。
- 样例 fixture、完整 backend check 和 CI workflow。

不实现 Redis、外部 Broker、独立搜索或真实 CDN 失效。

## 验收

- Worker 多实例不会重复完成同一任务；崩溃或超时后任务可重领且业务副作用幂等。
- 正常数据的孤儿对账为零，故意注入每类异常引用时可检测并告警。
- 样例从上传到创建餐厅草稿的完整链路通过，缺坐标/媒体/翻译时发布被阻断。
- `backend-check` 运行格式、vet、race 测试、契约/生成漂移、migration、合成样例集成和 build 全部检查；私有原始样例仅通过显式本地 opt-in 验收。

## Comments

- 2026-08-10：进程内队列不能提供持久性；Worker 只消费 PostgreSQL Jobs/Outbox。

## Answer

已接通 PostgreSQL Outbox/Jobs 驱动的 Go Worker，完成多 Worker 租约/CAS/退避/dead/replay、幂等导入、全引用族只读对账、停机补偿一致性和有界运维指标。合成样例已贯通 Admin 上传、Worker 导入、餐厅草稿、发布/Public 快照与下线；固定 PostGIS/MinIO Compose、runbook、CI 和完整 `backend-check` 已通过。私有工作簿仅本地 opt-in 验收并只输出聚合计数，未进入 Git。
