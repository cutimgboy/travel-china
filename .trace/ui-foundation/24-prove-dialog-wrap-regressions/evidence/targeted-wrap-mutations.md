# Targeted Dialog wrap mutation evidence

Oracle: the unchanged Task 23 Dialog test at `packages/ui/src/components/dialog/dialog.test.tsx`.

## Forward-only RED

Temporary production mutation only:

1. Set `RadixDialog.Root` to `modal={false}` so an intentional outside focus move is not reclaimed by trapped focus.
2. Add a capture-phase Content handler that runs only for non-Shift `Tab` when the event target is the final focusable control. It prevents the built-in loop and focuses the dialog trigger.

The unchanged focused Dialog command failed exactly at `dialog.test.tsx:46`, after initial focus (`关闭`) and interior `关闭 → 名称 → 保存草稿` assertions had passed.

- Expected: `关闭`.
- Received: trigger `打开编辑`.

## Backward-only RED

Temporary production mutation only:

1. Set `RadixDialog.Root` to `modal={false}`.
2. Add a capture-phase Content handler that runs only for Shift+`Tab` when the event target is the first focusable control. It prevents the built-in loop and focuses the dialog trigger.

The unchanged focused Dialog command passed initial focus, interior order and the forward wrap at line 46, then failed exactly at `dialog.test.tsx:48`.

- Expected: `保存草稿`.
- Received: trigger `打开编辑`.

## Restoration and GREEN

Both temporary mutations were fully reverted before any commit. The following completed with exit 0:

1. `git diff --exit-code 418bc7e69dc9962e419759b2975e9e5fcf8bb8b8 -- packages/ui/src/components/dialog/dialog.tsx packages/ui/src/components/dialog/dialog.test.tsx`.
2. Focused Dialog suite and full UI suite — 12 test files, 73 tests each.
3. UI typecheck, lint, frontend boundaries, whitespace check and normal Task 24 trace validation.

No Dialog source or test diff persists; Task 24's persistent scope is trace/ticket/map evidence only.
