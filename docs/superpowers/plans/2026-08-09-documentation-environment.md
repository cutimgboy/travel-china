# Travel China Documentation Environment Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Turn the empty `/Users/zhengwei/code/travel-china` directory into the Git-backed, Codex-ready documentation home for the Travel China greenfield rewrite.

**Architecture:** Stable product and architecture sources live under `docs/`, domain vocabulary lives in root `CONTEXT.md`, and root `AGENTS.md` gives Codex a deterministic reading order. Active implementation specs and tickets live under `.scratch/`; the existing prototype repository remains unchanged as a migration source and safety copy.

**Tech Stack:** Markdown, Git, Codex `AGENTS.md`, Mermaid diagrams

## Global Constraints

- Copy source documents without deleting or editing the originals in `/Users/zhengwei/code/旅迹中国`.
- Preserve the approved greenfield rewrite decision; do not restore gradual Vite migration language.
- Preserve the canonical domain distinction among POI, 酒店, 交通枢纽, and 探索分类.
- Do not add application code, package managers, containers, or runtime configuration in this task.
- Commit only files created inside `/Users/zhengwei/code/travel-china`.

---

### Task 1: Initialize the documentation repository

**Files:**
- Create: `.git/` through `git init`
- Create: `AGENTS.md`
- Create: `README.md`
- Create: `docs/README.md`
- Create: `.scratch/README.md`

**Interfaces:**
- Consumes: the empty target directory and the source repository documentation conventions.
- Produces: a Git repository and a single Codex reading path from `AGENTS.md` to the document index and active work conventions.

- [ ] **Step 1: Initialize Git with `main` as the initial branch**

Run: `git init -b main`

Expected: `git branch --show-current` prints `main`.

- [ ] **Step 2: Create the Codex repository instructions**

Create `AGENTS.md` with the exact reading order: `docs/README.md`, `CONTEXT.md`, the relevant stable specification, then the active `.scratch/<effort>/spec.md` and issues. State that the current project is a greenfield rewrite and the prototype is reference-only. Create `README.md` as the human-facing repository entry and link it to the documentation index.

- [ ] **Step 3: Create the documentation index and scratch-work guide**

Create `docs/README.md` listing the product PRD, project bootstrap specification, system architecture, repository structure section, domain glossary, agent conventions, and implementation plan directory. Create `.scratch/README.md` documenting the local Markdown issue layout.

- [ ] **Step 4: Verify the entry points**

Run: `test -f AGENTS.md && test -f README.md && test -f docs/README.md && test -f .scratch/README.md`

Expected: exit status 0.

### Task 2: Migrate the approved source documents

**Files:**
- Create: `CONTEXT.md`
- Create: `docs/product/product-requirements.md`
- Create: `docs/architecture/system-architecture.md`
- Create: `docs/architecture/project-bootstrap.md`

**Interfaces:**
- Consumes: the approved source files in `/Users/zhengwei/code/旅迹中国`.
- Produces: stable, repository-local product, domain, architecture, and project-start documents linked from `docs/README.md`.

- [ ] **Step 1: Copy the domain glossary exactly**

Source: `/Users/zhengwei/code/旅迹中国/CONTEXT.md`

Destination: `CONTEXT.md`

- [ ] **Step 2: Copy the complete product PRD exactly**

Source: `/Users/zhengwei/code/旅迹中国/.scratch/travel-china-product-prd/spec.md`

Destination: `docs/product/product-requirements.md`

- [ ] **Step 3: Copy the approved architecture exactly**

Source: `/Users/zhengwei/code/旅迹中国/docs/superpowers/specs/2026-08-09-travel-china-architecture-design.md`

Destination: `docs/architecture/system-architecture.md`

- [ ] **Step 4: Copy the consolidated bootstrap specification**

Source: `/Users/zhengwei/code/旅迹中国/.scratch/travel-china-project-bootstrap/spec.md`

Destination: `docs/architecture/project-bootstrap.md`

- [ ] **Step 5: Rewrite only repository-local links**

Update links in the copied architecture and bootstrap documents so they resolve to `docs/product/product-requirements.md`, `docs/architecture/system-architecture.md`, and `CONTEXT.md` inside the new repository. Do not alter product requirements or architecture decisions.

- [ ] **Step 6: Verify content preservation**

Run SHA-256 checks immediately after copying. After repository-local cleanup, verify `CONTEXT.md` remains byte-for-byte identical; verify the PRD differs only where intentional Markdown hard-break whitespace is replaced with equivalent blank blockquote lines; verify architecture/bootstrap differences are limited to relative links and the new documentation directory tree.

Expected: an exact checksum for the glossary and targeted documentation-layout diffs for the PRD, architecture, and bootstrap documents.

### Task 3: Install Codex documentation conventions

**Files:**
- Create: `docs/agents/issue-tracker.md`
- Create: `docs/agents/triage-labels.md`
- Create: `docs/agents/domain.md`

**Interfaces:**
- Consumes: the proven conventions from `/Users/zhengwei/code/旅迹中国/docs/agents/`.
- Produces: local rules Codex can follow without reading the prototype repository.

- [ ] **Step 1: Copy the three agent convention documents exactly**

Copy issue tracking, triage labels, and single-context domain documentation instructions to the same relative paths in the new repository.

- [ ] **Step 2: Verify AGENTS links and conventions**

Run: `rg -n 'docs/README.md|CONTEXT.md|docs/agents|\.scratch' AGENTS.md docs/README.md docs/agents .scratch/README.md`

Expected: each required path appears in the relevant entry document and all linked files exist.

### Task 4: Validate and commit the documentation environment

**Files:**
- Verify: all files created by Tasks 1–3

**Interfaces:**
- Consumes: the complete documentation tree.
- Produces: one clean initial Git commit that can be opened directly by Codex.

- [ ] **Step 1: Check Markdown integrity**

Verify balanced fenced code blocks, no unresolved placeholder markers in the bootstrap and architecture documents, and no broken local Markdown links.

- [ ] **Step 2: Check required decisions**

Search for `greenfield 全量重写`, all six POI codes, `objectKind`, `Next.js App Router`, `Go 模块化单体`, `PostgreSQL Outbox`, and the complete target Monorepo tree.

- [ ] **Step 3: Review Git scope**

Run: `git status --short`

Expected: only the new documentation environment appears; no files outside `/Users/zhengwei/code/travel-china` are modified.

- [ ] **Step 4: Commit**

Run:

```bash
git add AGENTS.md CONTEXT.md README.md .scratch docs
git commit -m "docs: initialize Travel China project documentation"
```

- [ ] **Step 5: Verify the commit**

Run: `git show --check --stat --oneline HEAD && git status --short`

Expected: the initial documentation commit passes whitespace checks and the target repository is clean.
