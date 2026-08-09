# 项目目录骨架实施计划

> **供自动化执行者：** 必须使用 `superpowers:subagent-driven-development`（推荐）或 `superpowers:executing-plans` 逐项执行本计划。步骤使用复选框跟踪。

**目标：** 按已批准的目标 Monorepo 结构创建可被 Git 跟踪的空目录骨架，同时不引入任何应用代码或运行配置。

**实现方式：** 以项目启动规格为事实来源，为下方固定清单中的 132 个叶子目录各创建一个空 `.gitkeep`。父目录由叶子目录中的占位文件自然保留；现有文档和 `.scratch` 内容不修改。

**使用技术：** 文件系统、Git、Markdown、`.gitkeep`

## 全局约束

- 目录结构以 `docs/architecture/project-bootstrap.md` 第 10 节为准。
- 设计边界以 `docs/superpowers/specs/2026-08-09-project-directory-scaffold-design.md` 为准。
- 只允许新增名为 `.gitkeep` 的空文件。
- 不创建源码、依赖清单、构建配置、运行配置、部署配置、数据库文件或脚本实现。
- 不创建虚构的 `.scratch/<effort>` 实施任务。
- 不修改或删除现有文件。
- 本任务不包含可执行代码，TDD 不适用；以文件系统断言和 Git 差异检查作为验证。

---

### 任务 1：创建并验证完整空目录骨架

**文件：**

- 新增：下方“批准的叶子目录清单”中每个目录内的 `.gitkeep`
- 修改：无
- 删除：无

**接口：**

- 输入：项目启动规格中的目标目录树和已批准的目录骨架设计。
- 输出：132 个空 `.gitkeep`，使完整叶子目录层级可被 Git 跟踪。

- [ ] **步骤 1：确认执行基线干净**

运行：

```bash
git status --short
```

预期：没有输出。若存在与本计划无关的变更，保留它们且不得继续批量创建占位文件，先确认不会发生路径重叠。

- [ ] **步骤 2：复核目录事实来源和设计边界**

运行：

```bash
sed -n '499,723p' docs/architecture/project-bootstrap.md
sed -n '1,220p' docs/superpowers/specs/2026-08-09-project-directory-scaffold-design.md
```

预期：目标目录树、只创建空目录、使用 `.gitkeep` 和禁止添加代码的规则与本计划一致。

- [ ] **步骤 3：严格按批准清单创建目录和空占位文件**

使用 `mkdir -p` 创建下方清单中的目录，再使用 `apply_patch` 在每个目录中新增空 `.gitkeep`。不得根据个人偏好增加、改名或删除目录。

批准的叶子目录清单，共 132 项：

<!-- scaffold-paths:start -->
```text
apps/web/app/[locale]/(home)
apps/web/app/[locale]/cities
apps/web/app/[locale]/pois
apps/web/app/[locale]/hotels
apps/web/app/[locale]/routes
apps/web/app/[locale]/guides
apps/web/app/[locale]/faq
apps/web/app/[locale]/map
apps/web/app/[locale]/planner
apps/web/app/[locale]/trips
apps/web/app/[locale]/consultation
apps/web/app/[locale]/support
apps/web/app/[locale]/account
apps/web/features/city
apps/web/features/poi
apps/web/features/hotel
apps/web/features/route
apps/web/features/guide
apps/web/features/discovery
apps/web/features/planner
apps/web/features/trip
apps/web/features/consultation
apps/web/features/account
apps/web/components
apps/web/lib/api
apps/web/lib/auth
apps/web/lib/cache
apps/web/lib/i18n
apps/web/lib/seo
apps/web/lib/observability
apps/web/public
apps/web/tests
apps/admin/app/admin/login
apps/admin/app/admin/dashboard
apps/admin/app/admin/cities
apps/admin/app/admin/pois
apps/admin/app/admin/hotels
apps/admin/app/admin/transport-hubs
apps/admin/app/admin/routes
apps/admin/app/admin/guides
apps/admin/app/admin/faq
apps/admin/app/admin/media
apps/admin/app/admin/translations
apps/admin/app/admin/consultations
apps/admin/app/admin/users
apps/admin/app/admin/administrators
apps/admin/app/admin/dictionaries
apps/admin/app/admin/audit-logs
apps/admin/app/admin/settings
apps/admin/features/auth
apps/admin/features/city-management
apps/admin/features/poi-management
apps/admin/features/hotel-management
apps/admin/features/route-management
apps/admin/features/guide-management
apps/admin/features/media-management
apps/admin/features/publishing
apps/admin/features/translation
apps/admin/features/consultation-management
apps/admin/features/user-management
apps/admin/features/system-management
apps/admin/components
apps/admin/lib
apps/admin/tests
backend/cmd/api
backend/cmd/worker
backend/cmd/migrate
backend/internal/bootstrap
backend/internal/transport/http/publicapi
backend/internal/transport/http/adminapi
backend/internal/transport/http/middleware
backend/internal/identity/app
backend/internal/identity/domain
backend/internal/identity/queries
backend/internal/identity/postgres/dbgen
backend/internal/content/app
backend/internal/content/domain
backend/internal/content/city
backend/internal/content/poi
backend/internal/content/hotel
backend/internal/content/transporthub
backend/internal/content/route
backend/internal/content/guide
backend/internal/content/faq
backend/internal/content/publishing
backend/internal/content/queries
backend/internal/content/postgres/dbgen
backend/internal/discovery/app
backend/internal/discovery/search
backend/internal/discovery/geo
backend/internal/discovery/explore
backend/internal/discovery/queries
backend/internal/discovery/postgres/dbgen
backend/internal/travel/app
backend/internal/travel/domain
backend/internal/travel/queries
backend/internal/travel/postgres/dbgen
backend/internal/consultation/app
backend/internal/consultation/domain
backend/internal/consultation/queries
backend/internal/consultation/postgres/dbgen
backend/internal/platform/audit
backend/internal/platform/currency
backend/internal/platform/i18n
backend/internal/platform/idempotency
backend/internal/platform/media
backend/internal/platform/analytics
backend/internal/platform/jobs
backend/internal/adapters/objectstore
backend/internal/adapters/maps
backend/internal/adapters/mail
backend/internal/adapters/captcha
backend/internal/adapters/observability
backend/gen/publicapi
backend/gen/adminapi
backend/tests/integration
backend/tests/fixtures
contracts/openapi
packages/api-client/src/generated
packages/ui
packages/config
packages/testing
db/migrations
db/seeds/dev
deploy/compose
deploy/docker
deploy/nginx
deploy/environments
scripts
.github/workflows
docs/adr
docs/runbooks
```
<!-- scaffold-paths:end -->

- [ ] **步骤 4：确认占位文件数量、名称和内容**

运行：

```bash
test "$(find apps backend contracts packages db deploy scripts .github docs/adr docs/runbooks -type f -name .gitkeep | wc -l | tr -d ' ')" = "132"
test -z "$(find apps backend contracts packages db deploy scripts .github docs/adr docs/runbooks -type f -name .gitkeep ! -empty -print -quit)"
test -z "$(find apps backend contracts packages db deploy scripts .github docs/adr docs/runbooks -type f ! -name .gitkeep -print -quit)"
```

预期：三条命令均以状态码 0 结束；共有 132 个 `.gitkeep`，全部为空，目标目录中不存在其他新增文件。

- [ ] **步骤 5：逐项比对实际目录与批准清单**

从本计划的 `scaffold-paths:start` 与 `scaffold-paths:end` 标记之间读取 132 个路径，在内存中为每项追加 `/.gitkeep` 并排序；同时读取目标目录下实际 `.gitkeep` 路径并排序。比较两个集合。

预期：缺失路径集合和多余路径集合均为空。比较只读取文件系统，不在仓库中生成清单文件。

- [ ] **步骤 6：确认没有越界变更**

运行：

```bash
git status --short --untracked-files=all
git diff --check
```

预期：Git 状态只列出 132 个新增 `.gitkeep`；没有现有文件修改、删除或空白错误。

- [ ] **步骤 7：提交目录骨架**

运行：

```bash
git add apps backend contracts packages db deploy scripts .github docs/adr docs/runbooks
git diff --cached --check
git diff --cached --name-only
git commit -m "chore: create project directory scaffold"
```

预期：暂存区只包含 132 个 `.gitkeep`，提交成功。

- [ ] **步骤 8：提交后复验**

运行：

```bash
git show --check --stat --oneline HEAD
git status --short
```

预期：提交检查通过，工作区干净。
