---
name: tracing-code-changes
description: Use when implementing or continuing a Travel China feature, bugfix, refactor, test, API, database, configuration, dependency, build, deployment, or repository-tooling behavior change that will be committed.
---

# Tracing Code Changes

## Overview

Make one independent ticket the unit of planning, implementation, validation, Git history, and future AI context. Treat `.scratch/` as the human workspace, `.trace/` as the durable machine contract, and Git as the record of what actually changed.

## Required workflow

Read [references/workflow.md](references/workflow.md) before changing files. Follow its stages in order:

1. Read repository instructions, stable sources, and the active effort.
2. Create or confirm `.scratch/<effort>/spec.md`, `map.md`, and one ticket.
3. Reuse an open trace for that ticket or create `.trace/<effort>/<task>/task.json` before implementation.
4. Validate the task and pass the approval gate.
5. Claim the ticket, execute dependency-ready steps, and update only lifecycle fields.
6. Run mapped acceptance checks and record actual results.
7. Commit implementation with `Task-ID: <effort>/<task>` in every commit.
8. Generate `result.json`, close the task and ticket, validate with Git, then make the separate trace-close commit.

The approved intent, scope, requirements, acceptance criteria, and plan are an execution contract. If implementation requires changing them, set the task and approval to `needs-input` and stop modifying behavior until approved.

## Machine contract

- Compose `task.json` against [task.schema.json](references/task.schema.json).
- Compose `result.json` against [result.schema.json](references/result.schema.json).
- Use repository-relative paths and exact IDs; never add ad hoc fields.
- Run:

```bash
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py \
  .trace/<effort-id>/<task-id> --repo-root .
```

Add `--check-git` only after `result.json` references real implementation commits.

## Approval gate

| Observable state | Action |
|---|---|
| Ticket was `ready-for-agent`; task matches its scope and acceptance | Approve automatically and proceed |
| Source is missing, ambiguous, `needs-info`, or expanded | Set `needs-input`; stop behavior changes |
| User asks to review the plan | Wait for explicit approval |

## Completion gate

Do not write `outcome: completed` unless every required acceptance criterion passed, every requirement is satisfied, validation passed, all implementation commits have the matching trailer, and every non-trace changed file is summarized.

`result.json.contextCapsule` is the future agent's default context. Preserve intent, delivered behavior, decisions with reasons, invariants, future-change guidance, and unresolved work. Reference Git or optional redacted evidence for detail; do not copy chat transcripts, full diffs, or long tool logs.

## Common mistakes

- Creating `handoff.md`, `baseline.md`, or another competing trace format.
- Creating a second trace for an existing open ticket.
- Treating a summary as proof of execution instead of checking Git and commands.
- Mixing unrelated commits inside `baseCommit..implementationHead`.
- Including the trace-close commit in `changes.commits`.
