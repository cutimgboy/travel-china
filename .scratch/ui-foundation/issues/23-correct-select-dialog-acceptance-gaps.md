# Correct Select/Dialog acceptance gaps

Status: resolved

Type: bugfix

Blocked by: 05, 22

## Goal

Correct the three Important findings from the independent Select/Dialog review without modifying the closed Task 5 trace.

## Scope

- Give keyboard-highlighted Select options a visible existing semantic background distinct from the normal listbox surface.
- Add exact Dialog last-to-first and first-to-last focus-wrap regression coverage, including a temporary reverted mutation to prove RED.
- Record a complete, user-observed Select local-browser keyboard sequence in a new Task 23 trace before closure.

## Out of scope

- Public API changes, focus-outline Option A geometry or colors, Radix privacy, native form behavior, reduced motion, density and localization changes.
- The two deferred Minor review findings, Task 6+, and any modification to closed traces.

## Comments

- 2026-08-10: Reviewer-authorized corrective scope from `task-5-corrective-acceptance-brief.md`.
- 2026-08-10: Automated fixes, RED/GREEN evidence and mapped gates are committed in `5feff3c9e907e2aead0e24c55c933465b14f9b72`. Blocked only on the actual user-operated Select Storybook keyboard sequence; no completed result or close record has been created.

## Answer

- `5feff3c9e907e2aead0e24c55c933465b14f9b72` replaces the indistinguishable Select highlighted background with the existing `--color-surface-subtle` semantic alias and adds Select/Dialog rendered regression coverage.
- User-operated Select Storybook keyboard verification and controller-observed computed styles now complete the historical Task 5 browser-evidence gap without modifying Task 5's closed trace.
