# Current-branch quality gates

Run on 2026-08-10 from the current Task 5 closing branch state.

All commands exited `0`:

1. `pnpm --filter @travel-china/ui test -- select.test.tsx dialog.test.tsx` — 12 test files, 72 tests passed.
2. `pnpm --filter @travel-china/ui test` — 12 test files, 72 tests passed.
3. `pnpm --filter @travel-china/ui typecheck` — passed.
4. `pnpm --filter @travel-china/ui lint` — passed.
5. `NODE_OPTIONS=--disable-warning=DEP0205 pnpm --filter @travel-china/ui build-storybook` — passed; the approved suppression applies only to `DEP0205`.
6. `pnpm check:boundaries` — 3 valid workspace packages; no cross-app imports.
7. `git diff --check` — passed.

The focused command runs the Select and Dialog test files together; its two named suites satisfy the declared focused Select and focused Dialog checks recorded in the result.
