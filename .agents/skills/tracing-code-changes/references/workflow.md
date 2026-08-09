# Travel China trace workflow

## Contents

1. [Source hierarchy](#1-source-hierarchy)
2. [Resolve the trace](#2-resolve-the-trace)
3. [Prepare human work items](#3-prepare-human-work-items)
4. [Create the task contract](#4-create-the-task-contract)
5. [Apply the approval gate](#5-apply-the-approval-gate)
6. [Schedule and implement](#6-schedule-and-implement)
7. [Validate and commit](#7-validate-and-commit)
8. [Compact and close](#8-compact-and-close)
9. [Resume and recover](#9-resume-and-recover)
10. [Evidence policy](#10-evidence-policy)

## 1. Source hierarchy

Read sources in the order required by repository `AGENTS.md`. Resolve conflicts using `docs/README.md`. Use:

- Stable product and architecture documents for durable facts.
- `CONTEXT.md` for domain terms only.
- `.scratch/<effort>/` for the active human specification, map, tickets, investigation, and comments.
- `.trace/<effort>/<task>/` for the machine execution contract and compacted result.
- Git for actual commits and file changes.

Never copy a full stable requirement into `.trace`. Store a concise statement plus `sourceRefs` so an agent can reopen the authority when needed.

## 2. Resolve the trace

One independently reviewable ticket maps to one trace directory:

```text
.trace/<effort-id>/<task-id>/
```

Derive `taskId` from the ticket filename without `.md`. Set `traceId` to `<effortId>/<taskId>`.

Before creating a directory, search `.trace/` for the ticket path or `traceId`:

- Resume an existing non-terminal trace.
- Treat a closed trace as immutable history. Create a new ticket and trace for a later change, and add the prior `result.json` path to `source.references`.
- Never create a duplicate trace to avoid reconstructing current state.

## 3. Prepare human work items

Before `task.json`, ensure the effort contains:

```text
.scratch/<effort-id>/spec.md
.scratch/<effort-id>/map.md
.scratch/<effort-id>/issues/<task-id>.md
```

The spec states the problem, goal, scope, non-goals, constraints, and acceptance criteria. The map defines independently reviewable tickets and dependencies. The ticket uses `Status:`, `Type:`, and `Blocked by:` according to repository conventions.

Small fixes still need a small spec and one ticket. Do not turn stable PRDs or architecture documents into implementation notebooks.

## 4. Create the task contract

Read `task.schema.json` and create `task.json` before modifying implementation, tests, generated contracts, runtime configuration, dependencies, build, or deployment behavior.

Use stable IDs:

- `REQ-001`, `REQ-002`, ... for requirements.
- `AC-001`, `AC-002`, ... for acceptance criteria.
- `STEP-001`, `STEP-002`, ... for execution steps.

Every requirement references at least one acceptance criterion. Every acceptance criterion is covered by at least one step. Every step names its dependencies, target paths, requirements, acceptance criteria, parallel permission, and status.

Record `execution.baseCommit` as the full HEAD SHA before the first implementation commit. The first implementation commit includes `task.json` and the human work items. Do not place unrelated commits between the base and final implementation head.

Validate before continuing:

```bash
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py \
  .trace/<effort-id>/<task-id> --repo-root .
```

## 5. Apply the approval gate

Automatic approval requires both facts:

1. The source ticket was `ready-for-agent`.
2. The task contract does not expand scope or change acceptance.

Set `approval.mode` to `auto`, `approval.status` to `approved`, and explain the observed facts. Then set the ticket to `claimed` and the task to `in-progress`.

Set task status and approval status to `needs-input`, explain the exact ambiguity, and stop behavior changes when any of these is true:

- Required source files or acceptance criteria are missing.
- The ticket is `needs-info`.
- Two authoritative sources conflict.
- The likely implementation expands scope, changes acceptance, or crosses an unapproved architecture boundary.
- The user explicitly asks to review the plan.

Read-only investigation may continue when it helps formulate the question. Do not use “reasonable assumptions” to cross an observable scope boundary.

## 6. Schedule and implement

The scheduler selects pending steps whose `dependsOn` steps are completed or skipped.

Execute serially by default. Execute steps in parallel only when all are marked `parallelizable: true`, their target paths do not overlap, and they have no direct or transitive dependency relationship.

At most one step is `in-progress` during serial execution. Update only:

- Task and step lifecycle statuses.
- `timestamps.updatedAt`, `startedAt`, and later `closedAt`.
- Approval fields when an observable gate changes.

Do not silently rewrite approved intent, scope, requirements, acceptance criteria, or plan. Return to the approval gate when those need revision.

Implement with the repository's required development and testing skills. Map every material file change back to one or more requirement IDs. Preserve unrelated user changes.

## 7. Validate and commit

Run every acceptance check using its declared method. Record the actual command, exit code, result, acceptance IDs, and evidence references. An expected command without an actual result is not validation.

Each implementation commit must include the exact trailer:

```text
Task-ID: <effort-id>/<task-id>
```

Use one or more reviewable implementation commits. The first contains `task.json`; the last becomes `provenance.implementationHead`. Do not include the later trace-close commit in the implementation range.

If a check fails, keep the task active or blocked and continue only within approved scope. Never mark an acceptance criterion passed based on intention, code inspection alone when an automated check is required, or a stale earlier run.

## 8. Compact and close

After implementation commits exist, read `result.schema.json` and create `result.json` from durable facts.

Populate `contextCapsule` with:

- Original intent.
- Delivered behavior, not a list of edit operations.
- Key decisions, their reasons, and considered alternatives.
- Invariants future changes must preserve.
- Concrete future-change guidance.
- Unresolved work.

Record every requirement and acceptance outcome. List every non-`.scratch`/`.trace` file changed in `baseCommit..implementationHead`, its purpose, important symbols, and requirement IDs. List the exact commits in chronological order.

Set `outcome: completed` only when all required acceptance criteria passed, all requirements are satisfied, and `validation.status` is `passed`. A terminal partial, blocked, or cancelled task must state what remains and why.

Set the ticket to `resolved`, fill `## Answer`, complete all plan steps, set the task to `closed`, and add `closedAt`. Then run:

```bash
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py \
  .trace/<effort-id>/<task-id> --repo-root . --check-git
```

Commit only the closing record and human status update:

```text
chore(trace): close <effort-id>/<task-id>
```

## 9. Resume and recover

Do not infer state from an unavailable chat. Load, in order:

1. `task.json`.
2. `result.json` when present.
3. Referenced `.scratch` and stable sources.
4. Git status, implementation commits, and changed files.
5. Optional evidence only when the compact record is insufficient.

Reconcile contradictions explicitly:

- Git decides what actually changed.
- Source documents decide what was requested.
- Validation commands decide what currently passes.
- `result.json` is the default compact context, not a substitute for conflicting evidence.

If work stopped before `result.json`, compare plan statuses with the worktree and commits, correct lifecycle fields, then resume the next dependency-ready step. This workflow is not an exactly-once engine; inspect uncertain external side effects before repeating them.

## 10. Evidence policy

Do not save raw chat transcripts, full diffs, generated file contents, secrets, or long tool logs. Git already preserves diffs.

Create `evidence/` only when a compact result cannot adequately prove a material conclusion. Redact sensitive data. Add an `evidence[]` entry with a stable ID, type, reference, summary, and redaction state. Prefer committed tests and Git references over copied command output.
