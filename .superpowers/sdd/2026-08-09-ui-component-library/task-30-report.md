# Task 30 stabilize Button slotted marker

Implementation commit: `258c64a1ff57ccaea7d2dfcf548cc16b141d4a38`

## RED→GREEN

The root cause was Radix `Slot` ordinary-prop precedence: Button supplied
`data-slot="button"` to Slot, but a child anchor's own `data-slot="link"`
won during prop merging. The real regression added
`<Button asChild><a data-slot="link">…</a></Button>` and the RED command
`pnpm --filter @travel-china/ui test -- button.test.tsx` failed with
`Expected data-slot="button"; Received: data-slot="link"`.

The minimal fix retains the existing asChild `cloneElement` path and sets the
generic marker on that final child. Its local ReactElement type now permits the
marker. This preserves Slot class/style/ref/event merging, children handling,
and the existing loading activation prevention; native Button output remains
`data-slot="button"`.

The focused GREEN command passed the Button suite (96/96), Web production
build, and normal Playwright 2/2. The real Web `探索北京` CTA still asserts
`data-slot="button"` before navigating.

## Fresh verification and closure

- Fresh `pnpm ui:check` passed: format, 23 boundary/config/lifecycle checks,
  lint/typecheck, UI 96/96, Web 5/5, Admin 7/7, Storybook, both Next builds
  and normal Playwright 2/2.
- `pnpm dlx pnpm@11.21.0 --version` reported `11.21.0`; frozen install passed.
- PNG SHA-256 values remained unchanged:

  - Web: `05fc769816a7b7016dbc0a51088ff7c489e1a8cc138ffeee36539c906948f8b0`
  - Admin list: `6424385ebd36b16c1fc44957039f52eb6f290b48944f38635ac4fe62f0b14718`
  - Admin dialog: `2873b42d9c1f0a41186933c4edc633e0fe0b13d4548b66a03e50983335bf8e59`

## Closure evidence

With the Codex bundled Node directory prepended to `PATH`, these commands were
rerun after the trace-close commit:

- `node scripts/check-ui-lifecycle.mjs` exited 0 and reported `30 ui-foundation map rows match ticket lifecycle metadata.`
- `python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/ui-foundation/30-stabilize-button-slot-marker --repo-root . --check-git` exited 0 and reported `OK ui-foundation/30-stabilize-button-slot-marker`.
- `git diff --check` exited 0.
- `git status --short` produced no output.
