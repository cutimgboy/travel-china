# 建立 Go 运行与测试基础

Status: resolved

Type: build

Blocked by: none

## 目标

建立单一 Go Module、API/Worker/migrate 入口、显式依赖装配、配置校验、HTTP 中间件、健康检查、结构化日志和 PostgreSQL 集成测试 Harness。

## 范围

- `backend/go.mod`、统一 Makefile 后端入口和固定生成/测试工具。
- API、Worker、migrate 三个命令与 `internal/bootstrap` composition root。
- request ID、recover、访问日志、timeout、health/readiness。
- PostgreSQL/PostGIS Testcontainers Harness。

不实现 POI、OpenAPI 业务端点、migration 表或对象存储。

## 验收

- 配置错误在监听端口前返回可读错误。
- API/Worker 共享配置与依赖构造但独立运行、独立优雅停机。
- 中间件顺序、request ID、panic 恢复和 timeout 有单元测试。
- `go test -race ./...` 和三个命令构建通过。

## Comments

- 2026-08-10：用户确认开始实施计划；`du-rc` 的集中 bootstrap、配置校验、context、中间件和优雅停机作为参考，但不采用其全局资源单例和厂内框架。

## Answer

已建立单一 Go Module、API/Worker/migrate 入口、显式 bootstrap、配置验证、HTTP middleware、内部健康端点和 PostGIS Testcontainers Harness。`make backend-check` 与 `git diff --check` 均已通过。
