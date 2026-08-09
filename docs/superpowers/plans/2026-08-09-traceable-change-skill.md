# 可追踪代码改动 Skill 实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 在 Travel China 仓库内建立一个可隐式触发的 `tracing-code-changes` Skill，用机器可校验的 `task.json` 和 `result.json` 贯穿需求、拆解、实现、验证与上下文压缩。

**Architecture:** `.scratch/` 继续保存中文的人类工作文档，`.trace/` 保存长期机器记录，Git 保存实际变更事实。Skill 用英文工作流指令调度 AI；两个 JSON Schema 定义稳定契约；一个只依赖 Python 标准库的校验器同时执行 Schema 子集校验、跨字段语义校验和可选 Git trailer 校验。

**Tech Stack:** Markdown、JSON Schema Draft 2020-12、Python 3 标准库、`unittest`、Git、Codex repository skills。

## Global Constraints

- Skill 只服务 Travel China，位置固定为 `.agents/skills/tracing-code-changes/`。
- 人类文档使用中文；AI 指令、JSON 字段名和 Schema 描述使用英文；UI 元数据使用中文。
- `.scratch/` 是人类活跃工作区，`.trace/` 是长期机器追踪层，两者只通过 ID 和路径连接。
- V1 只使用 `task.json`、`result.json` 和可选 `evidence/`，不引入数据库或事件流。
- 实现提交必须包含 `Task-ID: <effort-id>/<task-id>` trailer；关闭记录单独提交。
- 校验器不得引入第三方依赖。
- 不修改 Travel China 产品运行时代码或增加项目包管理清单。

---

### Task 1: 建立本次 Skill 创建工作的人工与机器入口

**Files:**
- Create: `.scratch/traceable-change-harness/spec.md`
- Create: `.scratch/traceable-change-harness/map.md`
- Create: `.scratch/traceable-change-harness/issues/01-create-tracing-code-changes-skill.md`
- Create: `.trace/traceable-change-harness/01-create-tracing-code-changes-skill/task.json`

**Interfaces:**
- Consumes: `docs/agents/issue-tracker.md` 的 effort/ticket 布局和已批准设计规格。
- Produces: `traceId = traceable-change-harness/01-create-tracing-code-changes-skill`，后续提交与 `result.json` 都引用它。

- [ ] **Step 1: 写中文 effort 规格**

写明问题、目标、非目标、交付物、语言分层以及以下验收编号：

```text
AC-001 仓库能发现并隐式触发 Skill
AC-002 task.json 与 result.json 有严格 Schema
AC-003 校验器能发现结构、引用、依赖和关闭状态错误
AC-004 AI 能按依赖和审批门执行
AC-005 完成记录能关联真实提交、文件和验证结果
AC-006 人类文档为中文，AI 契约为英文
```

- [ ] **Step 2: 写 map 与独立 ticket**

`map.md` 只列本 ticket；ticket 初始使用：

```text
Status: ready-for-agent
Type: tooling
Blocked by: none
```

ticket 必须引用设计规格和本实施计划，并声明本任务不修改产品运行时代码。

- [ ] **Step 3: 写首个 `task.json`**

使用设计规格中的字段，至少建立：

```json
{
  "traceId": "traceable-change-harness/01-create-tracing-code-changes-skill",
  "effortId": "traceable-change-harness",
  "taskId": "01-create-tracing-code-changes-skill",
  "status": "in-progress",
  "approval": {
    "mode": "auto",
    "status": "approved",
    "reason": "The source ticket is ready-for-agent and the task does not expand its scope."
  }
}
```

完整记录必须包含 `REQ-001` 至 `REQ-006`、`AC-001` 至 `AC-006` 和无环的 `STEP-001` 至 `STEP-005`。

- [ ] **Step 4: 人工检查引用**

Run: `test -f .scratch/traceable-change-harness/spec.md && test -f .scratch/traceable-change-harness/map.md && test -f .scratch/traceable-change-harness/issues/01-create-tracing-code-changes-skill.md && python3 -m json.tool .trace/traceable-change-harness/01-create-tracing-code-changes-skill/task.json >/dev/null`

Expected: exit 0。

---

### Task 2: 初始化 Skill 并建立校验器 RED 测试

**Files:**
- Create: `.agents/skills/tracing-code-changes/SKILL.md`（由官方初始化器生成后再改写）
- Create: `.agents/skills/tracing-code-changes/agents/openai.yaml`
- Create: `.agents/skills/tracing-code-changes/references/`
- Create: `.agents/skills/tracing-code-changes/scripts/`
- Create: `.agents/skills/tracing-code-changes/tests/test_validate_trace.py`
- Create: `.agents/skills/tracing-code-changes/tests/fixtures/valid/task.json`
- Create: `.agents/skills/tracing-code-changes/tests/fixtures/valid/result.json`

**Interfaces:**
- Consumes: Skill 名称 `tracing-code-changes` 和 `validate_trace.py` 的期望 CLI。
- Produces: 失败测试定义的接口 `validate_trace_directory(trace_dir, repo_root=None, check_git=False) -> list[str]` 与 `main(argv=None) -> int`。

- [ ] **Step 1: 使用官方初始化器生成目录**

Run:

```bash
python3 /Users/zhengwei/.codex/skills/.system/skill-creator/scripts/init_skill.py \
  tracing-code-changes \
  --path .agents/skills \
  --resources scripts,references \
  --interface 'display_name=追踪代码改动' \
  --interface 'short_description=让每次需求实现都留下完整、可验证、可恢复的机器记录' \
  --interface 'default_prompt=使用 $tracing-code-changes 按可追踪流程实现当前需求。'
```

Expected: 生成 Skill、资源目录和 `agents/openai.yaml`。

- [ ] **Step 2: 写真实行为测试**

测试文件通过 `importlib.util.spec_from_file_location` 加载尚不存在的 `scripts/validate_trace.py`，并包含以下测试：

```python
def test_valid_trace_has_no_errors(): ...
def test_schema_rejects_missing_and_unknown_fields(): ...
def test_semantics_reject_broken_references_and_step_cycle(): ...
def test_closed_task_requires_result(): ...
def test_completed_result_requires_passed_acceptance(): ...
def test_git_check_requires_matching_task_id_trailer(): ...
def test_cli_returns_nonzero_and_prints_each_error(): ...
```

每个期望值使用手工字面量；测试运行真实 JSON、文件系统和临时 Git 仓库，不断言源码文本。

- [ ] **Step 3: 运行测试确认 RED**

Run: `python3 -m unittest discover -s .agents/skills/tracing-code-changes/tests -v`

Expected: FAIL，因为 `scripts/validate_trace.py` 尚不存在或缺少约定接口。

---

### Task 3: 实现 Schema 与标准库校验器

**Files:**
- Create: `.agents/skills/tracing-code-changes/references/task.schema.json`
- Create: `.agents/skills/tracing-code-changes/references/result.schema.json`
- Create: `.agents/skills/tracing-code-changes/scripts/validate_trace.py`
- Modify: `.agents/skills/tracing-code-changes/tests/fixtures/valid/task.json`
- Modify: `.agents/skills/tracing-code-changes/tests/fixtures/valid/result.json`

**Interfaces:**
- Consumes: `task.json`、可选 `result.json`、相邻 Schema、可选 Git 仓库。
- Produces: `validate_trace_directory(...)` 返回稳定排序的错误字符串；CLI 成功输出 `OK <traceId>` 并返回 0，失败逐行输出 `ERROR <message>` 并返回 1。

- [ ] **Step 1: 写两个严格 Schema**

两个 Schema 使用 Draft 2020-12，顶层和关键嵌套对象都设置 `additionalProperties: false`。通用规则：

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "type": "object",
  "required": ["schemaVersion", "kind", "traceId"],
  "properties": {
    "schemaVersion": {"const": "1.0.0"},
    "traceId": {"pattern": "^[a-z0-9]+(?:-[a-z0-9]+)*/[a-z0-9]+(?:-[a-z0-9]+)*$"}
  }
}
```

`task.schema.json` 完整声明设计规格第 8 节字段；`result.schema.json` 完整声明第 9 节字段。路径字段使用 `^(?!/)(?!.*(?:^|/)\\.\\.(?:/|$)).+`，状态、类型、优先级、结果和验证方式使用 enum。

- [ ] **Step 2: 实现 Schema 子集校验器**

在 `validate_trace.py` 中实现：

```python
def validate_document(instance: object, schema: dict[str, object], path: str = "$") -> list[str]:
    """Validate the schema keywords used by the bundled trace schemas."""

def validate_trace_directory(
    trace_dir: Path,
    repo_root: Path | None = None,
    check_git: bool = False,
) -> list[str]:
    """Validate files, cross-document semantics, repository paths, and optional Git evidence."""
```

Schema 子集必须支持：`type`、`required`、`properties`、`additionalProperties`、`items`、`enum`、`const`、`pattern`、`minLength`、`minItems`、`uniqueItems`、`minimum` 和本 Skill 使用的组合规则。

- [ ] **Step 3: 实现跨字段语义检查**

依次检查：

```text
目录名与 effortId/taskId/traceId 一致
source 路径是安全的仓库相对路径且存在
REQ、AC、STEP ID 唯一
需求引用的 AC 存在
步骤引用的 REQ、AC 和依赖 STEP 存在
步骤依赖图无环
每个 AC 至少被一个步骤覆盖
needs-input 与 approval 状态一致
closed 任务存在 result.json
task/result 身份一致
completed 结果覆盖全部 REQ/AC 且必需 AC 全部 passed
结果中的文件、证据路径安全
validation.status 与 checks 的实际状态一致
```

- [ ] **Step 4: 实现可选 Git 校验**

对 `changes.commits[]` 中每个 SHA 执行：

```bash
git cat-file -e <sha>^{commit}
git show -s --format=%B <sha>
```

提交正文必须含独立 trailer 行 `Task-ID: <traceId>`；`provenance.baseCommit` 与 `implementationHead` 也必须存在。

- [ ] **Step 5: 运行测试确认 GREEN**

Run: `python3 -m unittest discover -s .agents/skills/tracing-code-changes/tests -v`

Expected: 全部 PASS，输出无 warning。

- [ ] **Step 6: 运行本次真实 task 校验**

Run: `python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/traceable-change-harness/01-create-tracing-code-changes-skill --repo-root .`

Expected: `OK traceable-change-harness/01-create-tracing-code-changes-skill`。

---

### Task 4: 写 Skill 调度指令和中文人类文档

**Files:**
- Modify: `.agents/skills/tracing-code-changes/SKILL.md`
- Create: `.agents/skills/tracing-code-changes/references/workflow.md`
- Modify: `.agents/skills/tracing-code-changes/agents/openai.yaml`
- Create: `docs/agents/change-trace.md`
- Modify: `docs/README.md`

**Interfaces:**
- Consumes: 两个 JSON Schema、校验 CLI、`.scratch` 约定、Git trailer 约定。
- Produces: 可隐式触发的 AI 工作流和可供协作者阅读的中文说明。

- [ ] **Step 1: 写精简英文 `SKILL.md`**

frontmatter 只包含：

```yaml
---
name: tracing-code-changes
description: Use when implementing or continuing a Travel China feature, bugfix, refactor, test, API, database, configuration, dependency, build, or deployment behavior change that will be committed.
---
```

正文使用命令式英语，包含核心规则、触发后的加载顺序、审批门、执行循环、提交协议、关闭协议、快速参考和常见错误。详细字段只链接 `references/workflow.md` 与两个 Schema，不在正文复制。

- [ ] **Step 2: 写英文 `references/workflow.md`**

工作流按以下固定阶段展开：

```text
Discover source → Prepare human work items → Create/validate task.json
→ Approval gate → Claim and schedule → Implement and verify
→ Commit with trailer → Compact result.json → Close trace
```

明确继续旧任务、依赖调度、并行条件、范围变化、失败验证、证据脱敏和 Git/JSON 冲突处理。

- [ ] **Step 3: 校准中文 UI 元数据**

`agents/openai.yaml` 必须为：

```yaml
interface:
  display_name: "追踪代码改动"
  short_description: "让每次需求实现都留下完整、可验证、可恢复的机器记录"
  default_prompt: "使用 $tracing-code-changes 按可追踪流程实现当前需求。"
policy:
  allow_implicit_invocation: true
```

- [ ] **Step 4: 写中文稳定文档并更新索引**

`docs/agents/change-trace.md` 解释使用场景、两层记录、生命周期、目录、提交和恢复方式；不复制完整 Schema。`docs/README.md` 的 Agent conventions 表新增该文档。

- [ ] **Step 5: 校验 Skill 结构**

Run: `uv run --with pyyaml python /Users/zhengwei/.codex/skills/.system/skill-creator/scripts/quick_validate.py .agents/skills/tracing-code-changes`

Expected: `Skill is valid!`。

---

### Task 5: 前向验证、提交实现并生成关闭记录

**Files:**
- Modify: `.agents/skills/tracing-code-changes/SKILL.md`（仅当压力测试暴露缺口）
- Modify: `.agents/skills/tracing-code-changes/references/workflow.md`（仅当压力测试暴露缺口）
- Modify: `.scratch/traceable-change-harness/issues/01-create-tracing-code-changes-skill.md`
- Modify: `.trace/traceable-change-harness/01-create-tracing-code-changes-skill/task.json`
- Create: `.trace/traceable-change-harness/01-create-tracing-code-changes-skill/result.json`

**Interfaces:**
- Consumes: 完整 Skill、实现提交 SHA、测试输出和真实文件变更。
- Produces: 通过 Git 校验的关闭记录以及后续 AI 可直接加载的上下文胶囊。

- [ ] **Step 1: 用相同三类压力场景前向测试**

让独立代理显式使用 `$tracing-code-changes` 处理：紧急实现、含糊续做、完成压缩。成功标准：

```text
紧急实现仍先生成固定 task.json，并使用 Task-ID trailer
含糊或扩范围任务进入 needs-input，不改代码
完成压缩生成固定 result.json，不发明 handoff.md/baseline.md
三个场景都使用 .trace/<effort>/<task>/ 和同一字段契约
```

- [ ] **Step 2: 修补压力测试暴露的最小缺口并重测**

只修改能解释实际失败的指令；继续使用正向输出配方，不添加泛化叙事。

- [ ] **Step 3: 运行实现前全量验证**

Run:

```bash
python3 -m unittest discover -s .agents/skills/tracing-code-changes/tests -v
uv run --with pyyaml python /Users/zhengwei/.codex/skills/.system/skill-creator/scripts/quick_validate.py .agents/skills/tracing-code-changes
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/traceable-change-harness/01-create-tracing-code-changes-skill --repo-root .
```

Expected: 单元测试全部 PASS、Skill valid、真实 task 输出 OK。

- [ ] **Step 4: 提交实现**

Run:

```bash
git add .agents .scratch/traceable-change-harness .trace/traceable-change-harness docs/README.md docs/agents/change-trace.md docs/superpowers/specs/2026-08-09-traceable-change-skill-design.md docs/superpowers/plans/2026-08-09-traceable-change-skill.md
git commit -m "feat(harness): add traceable change workflow" -m "Task-ID: traceable-change-harness/01-create-tracing-code-changes-skill"
```

Expected: 创建实现提交并获得完整 SHA。

- [ ] **Step 5: 生成并校验 `result.json`**

将真实 SHA、文件列表、需求/验收结果、测试命令、关键设计原因和未来修改不变量写入 `result.json`；将 task 状态设为 `closed`，补齐 `closedAt`；将 ticket 状态设为 `resolved` 并填写 `## Answer`。

Run: `python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/traceable-change-harness/01-create-tracing-code-changes-skill --repo-root . --check-git`

Expected: 输出 OK。

- [ ] **Step 6: 提交关闭记录**

Run:

```bash
git add .scratch/traceable-change-harness/issues/01-create-tracing-code-changes-skill.md .trace/traceable-change-harness/01-create-tracing-code-changes-skill/task.json .trace/traceable-change-harness/01-create-tracing-code-changes-skill/result.json
git commit -m "chore(trace): close traceable-change-harness/01-create-tracing-code-changes-skill"
```

Expected: 关闭提交与实现提交分离。

- [ ] **Step 7: 最终验证**

Run:

```bash
python3 -m unittest discover -s .agents/skills/tracing-code-changes/tests -v
uv run --with pyyaml python /Users/zhengwei/.codex/skills/.system/skill-creator/scripts/quick_validate.py .agents/skills/tracing-code-changes
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/traceable-change-harness/01-create-tracing-code-changes-skill --repo-root . --check-git
git status --short
```

Expected: 全部验证通过且工作树为空。

## Self-Review

- Spec coverage：五个任务覆盖人工工作项、机器契约、Schema、校验器、调度指令、UI 元数据、中文文档、前向测试、Git 关联和上下文压缩。
- Placeholder scan：计划中没有占位符语句或未定义接口。
- Type consistency：统一使用 `traceId = effortId/taskId`、`validate_trace_directory(...) -> list[str]`、`Task-ID` trailer 和 `task.json/result.json` 文件名。
