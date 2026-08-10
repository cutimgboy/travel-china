# Task 5 follow-up: refined form-control focus outline

## Scope and result

Implemented the approved Option A on `codex/ui-component-library`, based on
`4cabc8868ad8afafdd98173b049745eea6e60ff2`: Input and Select retain their
semantic 1px focus border and now use an adjacent 1px semantic ring. No ring
offset, opacity, token, variant, public API, or unrelated control changed.

## RED → GREEN

### RED

Command:

```sh
zsh -lic 'pnpm --filter @travel-china/ui test -- input.test.tsx select.test.tsx'
```

Result: exit 1 as expected. The four new real rendered-component assertions
failed because normal and invalid Input plus normal and Field-invalid Select
received `focus-visible:ring-2` instead of the required
`focus-visible:ring-1`. The run reported 2 failing files, 4 failing tests, and
66 passing tests. A non-interactive shell initially lacked `node`; rerunning
through the repository's interactive Node runtime produced the intended
assertion failures.

### GREEN

After changing only the two base style strings from `focus-visible:ring-2` to
`focus-visible:ring-1`, the same command exited 0: 12 test files and 70 tests
passed. The tests require `ring-1`, reject `ring-2` and other numeric/unknown
arbitrary ring-width utilities, and continue to reject nonzero ring offsets.
They cover normal and invalid Input plus normal and Field-composed invalid
Select while preserving normal focus-ring and invalid danger semantics.

## Browser computed-style acceptance

Local Storybook page:
`http://127.0.0.1:6006/?path=/story/components-input--decorations-and-states`

| Focused control | `border` | `box-shadow` evidence |
| --- | --- | --- |
| Normal Input (`Website path`) | `1px solid rgb(29, 78, 216)` | `rgb(29, 78, 216) 0px 0px 0px 1px`; all surrounding layers were transparent `0px` shadows. |
| Invalid Input (`Invalid input`) | `1px solid rgb(185, 28, 28)` | `rgb(185, 28, 28) 0px 0px 0px 1px`; all surrounding layers were transparent `0px` shadows. |

No white/background offset layer or mixed blue/danger ring was present. The
Storybook page remains open as the handoff page.

## Full gates

All commands used `zsh -lic` so the repository-configured Node runtime was on
`PATH`.

| Gate | Result |
| --- | --- |
| `pnpm --filter @travel-china/ui test -- input.test.tsx select.test.tsx` | exit 0; 12 files, 70 tests passed. |
| `pnpm --filter @travel-china/ui test` | exit 0; 12 files, 70 tests passed. |
| `pnpm --filter @travel-china/ui typecheck` | exit 0. |
| `pnpm --filter @travel-china/ui lint` | exit 0. |
| `pnpm --filter @travel-china/ui build-storybook` | exit 0. |
| `pnpm check:boundaries` | exit 0; `3 valid workspace packages; no cross-app imports.` |
| `git diff --check` | exit 0. |
| `validate_trace.py … --repo-root .` | exit 0; `OK ui-foundation/21-refine-form-control-focus-outline`. |

The test runner continues to print its existing jsdom pseudo-element “Not
implemented” notices, and Storybook emits its existing Vite >500 kB chunk-size
warning; neither command failed and this two-style correction does not add
warnings or alter their causes.

## Commits and trace

- `aeacdd6a624144b101c1aa0ed8c3bf0e8d5c16de` — `fix(ui): refine form-control focus outline`
  (`Task-ID: ui-foundation/21-refine-form-control-focus-outline`).
- The report/evidence commit follows this implementation commit; the separate
  trace-close commit follows post-provenance Git-aware validation.

## Changed files

- `packages/ui/src/components/input/input.styles.ts` — reduce the base focus
  ring from 2px to 1px.
- `packages/ui/src/components/select/select.styles.ts` — same minimal trigger
  focus-ring reduction.
- `packages/ui/src/components/input/input.test.tsx` — rendered normal/invalid
  Input focus-width and no-offset regressions.
- `packages/ui/src/components/select/select.test.tsx` — rendered normal and
  Field-invalid Select focus-width and no-offset regressions.
- `.scratch/ui-foundation/map.md`,
  `.scratch/ui-foundation/issues/21-refine-form-control-focus-outline.md`, and
  `.trace/ui-foundation/21-refine-form-control-focus-outline/task.json` — Task
  21 lifecycle and contract.

## Self-review

Reviewed the diff against the brief. Production edits are exactly the two
requested `ring-2` → `ring-1` substitutions. The real component tests assert
semantic colors, 1px ring width, absence of wider/unknown ring widths, and
absence of nonzero offsets. Closed traces 05, 18, 19, and 20 were not changed.
