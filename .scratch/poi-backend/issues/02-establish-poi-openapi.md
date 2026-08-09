# 建立 POI OpenAPI 与双端生成

Status: resolved

Type: tooling

Blocked by: 01

## 目标

建立 common、Admin 和 Public V1 契约，以及可重复的 Go strict server 与 TypeScript fetch client 生成链。

## 范围

- 统一错误、分页、六类 POI、locale、金额、坐标和版本 schema。
- POI Admin CRUD/发布/下线、Public 列表/详情和采集导入端点。
- oapi-codegen、Orval、契约校验和生成漂移检查。

不实现 Handler、数据库或前端业务 hooks。

## 验收

- OpenAPI 校验通过且没有重复定义业务枚举。
- Go 和 TypeScript 生成目录可从空目录重建，生成后无 Git 漂移。
- Public/Admin 安全方案、分页和错误结构通过契约测试。
- 生成目录的手工修改会被 CI 检测。

## Comments

- 2026-08-10：OpenAPI 是唯一 HTTP 契约；`packages/api-client/src/generated` 仍是生成物而非手写协议实现。

## Answer

已建立 common、Admin 和 Public POI OpenAPI V1 契约，并完成 Go strict chi server 与 TypeScript fetch client 的可重复生成、契约断言和生成物漂移检查。共享 ErrorWriter 已对齐批准的 ErrorResponse JSON shape。
