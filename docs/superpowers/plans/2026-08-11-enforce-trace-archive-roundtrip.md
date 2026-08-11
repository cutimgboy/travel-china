# Trace Archive Roundtrip Enforcement Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make the UI trace archive policy test execute a versioned real SDD helper roundtrip in an isolated Git repository and reject unsafe SDD trace references.

**Architecture:** Vendor the two small SDD helper scripts under a versioned repository contract so the test does not depend on a locally cached plugin path. Extract trace-reference discovery into a repository script that canonicalizes source references before using literal Git pathspecs. The node test creates and removes its own temporary Git repository, invokes the contract helpers there, and asserts only observable policy behavior.

**Tech Stack:** Node.js built-in test runner, ESM, Git, Bash.

## Global Constraints

- Do not modify the closed Task31 or Task32 ticket, task, or result records.
- Keep durable source archives tracked and SDD progress/review artifacts ignored.
- Use `apply_patch` for repository text edits and add the exact Task33 trailer to every implementation commit.

---

### Task 1: Establish Task33 and its SDD brief

**Files:**

- Create: `.scratch/ui-foundation/issues/33-enforce-trace-archive-roundtrip.md`
- Create: `.trace/ui-foundation/33-enforce-trace-archive-roundtrip/task.json`
- Modify: `.scratch/ui-foundation/spec.md`
- Modify: `.scratch/ui-foundation/map.md`
- Create: `.superpowers/sdd/2026-08-11-enforce-trace-archive-roundtrip/task-33-brief.md` (ignored)

- [ ] **Step 1: Create and validate the human and machine contract**

Run: `python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/ui-foundation/33-enforce-trace-archive-roundtrip --repo-root .`

Expected: The Task33 contract validates before behavior changes.

### Task 2: Add failing roundtrip and canonicalization tests

**Files:**

- Modify: `scripts/ui-quality-config.test.mjs`

**Interfaces:**

- Consumes: `closedTraceSddReferences(repoRoot)` and `canonicalizeSddTraceReference(reference, repoRoot)` from `scripts/ui-quality-config.mjs`.
- Produces: a temporary-repository integration test that calls `scripts/sdd-helpers/v1/review-package`.

- [ ] **Step 1: Write the failing real behavior tests**

```js
const result = runReviewPackageInTemporaryRepository();
assert.equal(result.status, 0);
assert.equal(readFileSync(ignoreFile, "utf8"), "*\\n");
assert.equal(gitStatus(tempRepository), "");
```

- [ ] **Step 2: Verify RED**

Run: `node --test scripts/ui-quality-config.test.mjs`

Expected: It fails because the versioned helper contract and canonicalization module do not yet exist.

### Task 3: Implement the versioned contract and safe resolver

**Files:**

- Create: `scripts/sdd-helpers/v1/sdd-workspace`
- Create: `scripts/sdd-helpers/v1/review-package`
- Create: `scripts/ui-quality-config.mjs`
- Modify: `scripts/ui-quality-config.test.mjs`

**Interfaces:**

- `canonicalizeSddTraceReference(reference, repoRoot)` returns a canonical repository-relative SDD file path or throws before Git receives an unsafe path.
- `closedTraceSddReferences(repoRoot)` returns sorted unique canonical closed-trace SDD references.

- [ ] **Step 1: Vendor the v1 helper behavior**

The workspace helper writes `*\\n`; the review helper invokes it and writes the review package under the ignored SDD directory.

- [ ] **Step 2: Use canonical paths and literal Git pathspecs**

Reject non-canonical, traversal, outside-SDD, and Git-meta references before existence/tracking checks.

- [ ] **Step 3: Verify GREEN**

Run: `node --test scripts/ui-quality-config.test.mjs`

Expected: Every focused test passes, including a real isolated helper/review-package roundtrip.

### Task 4: Commit, verify, and close

**Files:**

- Create: `.trace/ui-foundation/33-enforce-trace-archive-roundtrip/result.json`
- Modify: `.scratch/ui-foundation/issues/33-enforce-trace-archive-roundtrip.md`
- Modify: `.scratch/ui-foundation/map.md`
- Modify: `.trace/ui-foundation/33-enforce-trace-archive-roundtrip/task.json`

- [ ] **Step 1: Commit implementation separately**

Run: `git commit -m "fix(trace): enforce archive helper roundtrip" -m "Task-ID: ui-foundation/33-enforce-trace-archive-roundtrip"`

- [ ] **Step 2: Run all acceptance gates**

Run: `pnpm format:check && pnpm check:boundaries && pnpm ui:check && pnpm dlx pnpm@11.21.0 install --frozen-lockfile && git diff --check`

Expected: Every command exits 0.

- [ ] **Step 3: Record and validate closure**

Run: `python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/ui-foundation/33-enforce-trace-archive-roundtrip --repo-root . --check-git`

Expected: The closed trace validates, then a separate close commit is made.
