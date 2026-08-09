# 旅迹中国项目目录骨架设计

状态：设计已确认

日期：2026-08-09

## 目标

按照已批准的项目启动规格创建完整的空 Monorepo 目录骨架，但暂不添加应用代码、依赖清单、构建配置、运行时配置、数据库迁移、部署配置或脚本。

## 事实来源

目录骨架以[`docs/architecture/project-bootstrap.md`](../../architecture/project-bootstrap.md#10-%E7%9B%AE%E6%A0%87-monorepo-%E7%9B%AE%E5%BD%95)中的目标 Monorepo 目录为准。

现有仓库文档和 `.scratch/README.md` 保持不变。如果本设计与目标目录规格出现差异，以项目启动规格为准。

## 目录范围

创建以下空目录层级：

- `apps/web` 和 `apps/admin`，包括各自的路由、业务功能、组件、基础库、公共资源和测试目录。
- `backend/cmd`、`backend/internal`、`backend/gen` 和 `backend/tests`，包括已批准的 Go 模块边界。
- `contracts/openapi`。
- `packages/api-client`、`packages/ui`、`packages/config` 和 `packages/testing`。
- `db/migrations` 和 `db/seeds/dev`。
- `deploy/compose`、`deploy/docker`、`deploy/nginx` 和 `deploy/environments`。
- `scripts` 和 `.github/workflows`。
- 目标目录已经规定的稳定空文档目录，例如 `docs/adr` 和 `docs/runbooks`。

现有 `.scratch` 目录除当前说明文档外，继续作为空的实施工作跟踪根目录；本次不虚构任何尚未启动的实施任务。

## Git 持久化方式

Git 不会跟踪空目录，因此每个空的叶子目录放置一个内容为空的 `.gitkeep` 文件。父目录通过其下已跟踪的文件自然保留。

`.gitkeep` 只用于保留仓库目录，不具有任何运行时行为。目录加入第一个真实文件后，可以删除其中的 `.gitkeep`。

## 明确排除

本次目录骨架不创建：

- TypeScript、TSX、JavaScript、Go、SQL、Shell 或其他应用源码。
- `package.json`、`pnpm-workspace.yaml`、锁文件、`turbo.json`、`go.mod`、`go.sum` 或 `sqlc.yaml`。
- `next.config.ts`、Dockerfile、Compose 文件、Nginx 配置、CI 工作流、Makefile 或代码生成脚本。
- `.env` 或 `.env.example`。
- OpenAPI YAML 契约、数据库迁移、种子数据、测试夹具、静态资源或测试实现。
- 第二个 Go Module、`go.work`、Redis、消息代理、Gateway、Kubernetes 或其他运行时基础设施。

## 验证方式

目录创建完成后：

1. 将实际叶子目录与已批准的目标目录树逐项对照。
2. 确认所有新增文件均命名为 `.gitkeep`。
3. 确认所有 `.gitkeep` 文件内容为空。
4. 确认没有引入源码、依赖清单、构建配置、部署配置、环境配置或运行时配置。
5. 检查 `git status --short`，确认目录创建过程没有修改现有文档。

## 失败处理与回退

目录创建是纯新增操作。如果验证发现错误占位文件，只删除对应的新 `.gitkeep` 及其随后变为空的目录。不得删除、重置或覆盖仓库中的现有内容。
