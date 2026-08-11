# Automated corrective evidence

Recorded on 2026-08-10 for Task 23.

## Select semantic highlight

- RED: `pnpm --filter @travel-china/ui test -- select.test.tsx` failed one new real rendered test. The highlighted option carried `data-[highlighted]:bg-surface`, not the expected `data-[highlighted]:bg-[var(--color-surface-subtle)]`.
- GREEN: after the minimal item-style replacement, the same command passed: 12 test files and 73 tests.
- Choice: `--color-surface-subtle` is an approved semantic alias resolving to `--palette-neutral-50`, while normal `bg-surface` resolves to the canvas `--palette-neutral-0`; readable `text-text` and disabled utilities are retained.

## Dialog focus wrap

- The real DOM fixture contains three named dialog controls: `关闭`, `名称`, and `保存草稿`, plus an external `页面外操作` control.
- GREEN: it asserts `关闭 → 名称 → 保存草稿 → 关闭` via Tab and `关闭 ← 保存草稿` via Shift+Tab; `pnpm --filter @travel-china/ui test -- dialog.test.tsx` passed with 12 test files and 73 tests.
- RED: a temporary, fully reverted replacement of `RadixDialog.Content` with a bare `div[role=dialog]` removed Radix FocusScope. The focused Dialog command failed, with the first focus assertion receiving trigger `打开编辑` instead of `关闭` (and related dialog accessibility assertions also failed). The production file was restored before GREEN and has no committed Dialog implementation change.

## Fresh mapped automated gates

All exited 0 on the current corrective worktree:

1. `pnpm --filter @travel-china/ui test -- select.test.tsx dialog.test.tsx` — 12 files, 73 tests.
2. `pnpm --filter @travel-china/ui test` — 12 files, 73 tests.
3. `pnpm --filter @travel-china/ui typecheck` and `pnpm --filter @travel-china/ui lint`.
4. `NODE_OPTIONS=--disable-warning=DEP0205 pnpm --filter @travel-china/ui build-storybook` — succeeded with only the approved DEP0205-specific suppression.
5. `pnpm check:boundaries` — 3 valid workspace packages; no cross-app imports.
6. `git diff --check` and normal Task 23 trace validation.

## Prior browser handoff

At the time of the automated handoff, no browser surface was available: the local Storybook server listened on port 6006, but browser discovery returned an empty list. Therefore this document did not claim a computed-style result or manual keyboard result. The later actual completion is recorded separately in `manual-browser-observation.md`.
