# Task 20 validation evidence

## TDD

- RED: `PATH="/Users/zhengwei/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/bin:$PATH" pnpm --filter @travel-china/ui test -- input.test.tsx select.test.tsx` exited 1 with four expected assertion failures. Each real rendered Input/Select normal or invalid branch contained `focus-visible:ring-offset-2`; 2 files failed, 4 tests failed and 66 passed. Existing jsdom pseudo-element notices appeared.
- GREEN: the same command exited 0; 12 files and 70 tests passed, with only the existing jsdom pseudo-element notices.

## Exact grouped quality gate

```bash
PATH="/Users/zhengwei/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/bin:$PATH" pnpm --filter @travel-china/ui test && pnpm --filter @travel-china/ui typecheck && pnpm --filter @travel-china/ui lint && pnpm --filter @travel-china/ui build-storybook && pnpm check:boundaries && git diff --check
```

Result: exit 0. The full suite passed 12 files / 70 tests (existing jsdom pseudo-element notices only); typecheck and lint passed; Storybook completed successfully with the documented >500 kB chunk warning; boundaries reported `3 valid workspace packages; no cross-app imports.`; and `git diff --check` was clean.
