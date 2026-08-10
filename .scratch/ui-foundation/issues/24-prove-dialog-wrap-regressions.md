# Prove Dialog wrap regressions

Status: resolved

Type: test

Blocked by: 23

## Goal

Obtain targeted, temporary mutation RED evidence proving that the existing exact Dialog forward and backward wrap assertions each detect their own boundary regression.

## Scope

- Run a forward-only temporary production mutation that preserves initial/interior focus and fails exactly at last-to-first wrap.
- Run a backward-only temporary production mutation that preserves initial/interior and forward wrap, then fails exactly at first-to-last wrap.
- Restore `dialog.tsx` and `dialog.test.tsx` byte-for-byte to the Task 24 base, record evidence and close the new trace.

## Out of scope

- Persistent component, test, style, config, dependency or public API changes.
- Changes to Task 05, Task 23 or any other closed trace, browser/manual checks, and deferred Minor findings.

## Comments

- 2026-08-10: Reviewer-authorized evidence-only corrective scope from `task-5-wrap-mutation-evidence-brief.md`.

## Answer

- Task 24 recorded forward-only RED at the unchanged last-to-first assertion and backward-only RED at the unchanged first-to-last assertion, each receiving trigger focus after all earlier assertions passed.
- Both temporary mutations were restored; Dialog source and test byte-match `418bc7e69dc9962e419759b2975e9e5fcf8bb8b8`, and only Task 24 ticket/map/trace records persist.
