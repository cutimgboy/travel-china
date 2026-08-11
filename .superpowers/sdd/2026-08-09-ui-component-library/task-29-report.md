# Task 29 final scoped re-review residuals

Implementation commit: `9a8af3aff83659976b67e81ec441a68177618cc4`

## Root causes and RED→GREEN evidence

1. **Button / Next Link composition.** The existing city browser test asserted only
   navigation, while the UI test asserted only `href`; replacing the shared
   Button composition with a styled anchor could therefore still pass. The RED
   command `pnpm --filter @travel-china/ui test -- button.test.tsx` failed with
   `Expected data-slot="button"; Received: null`. The real Next command
   `pnpm --filter @travel-china/testing exec playwright test --config=../../playwright.config.ts apps/web/tests/city-visual.spec.ts --grep "Web city surface"`
   failed on `探索北京` with `Expected: "button"; Received: ""` (attribute
   `null`). Button now emits generic `data-slot="button"` for native and
   Radix-slotted output. The unit suite passed 95/95 and the real Next browser
   check passed 1/1 while navigating to `/zh-CN/cities/beijing`.

2. **CI gate inputs.** The workflow maintained a manually enumerated path
   list, but its executable config test did not require the `.gitignore` input
   that governs Next generated output or `.scratch/ui-foundation/**` that
   governs lifecycle work. After adding those contract expectations, the old
   workflow RED was `pull_request paths omit .gitignore` from
   `node --test scripts/ui-quality-config.test.mjs`. Adding both paths to
   push and pull_request made that suite pass 5/5; the exact Task 8
   `ui:check` aggregate string remains asserted unchanged.

3. **Lifecycle duplicate rows.** `mappedTickets` was a Set, so duplicate rows
   collapsed before equality against the issue file list. Controlled duplicate
   ticket-ID and duplicate-number fixtures each produced `Missing expected
   exception` from the old real checker. The checker now rejects duplicate
   ticket IDs before the issue-set comparison and separately rejects duplicate
   map numbers. `node --test scripts/ui-lifecycle.test.mjs` passed 5/5 and the
   real claimed Task 29 scan reported `29 ui-foundation map rows match ticket
   lifecycle metadata.`

## Fresh full verification

- `pnpm check:boundaries`: 23/23 policy, compiled-CSS, lifecycle and config
  mutation tests passed; the real workspace and 29-row scan passed.
- UI suite: 95/95; Web suite: 5/5; Admin suite: 7/7 (107 workspace unit tests).
- `pnpm --filter @travel-china/web build`, `pnpm --filter @travel-china/ui build-storybook`, and the fresh `pnpm ui:check` all exited 0. The aggregate also ran format, lint, both Next typechecks, both builds and visual tests.
- `pnpm dlx pnpm@11.21.0 --version` reported `11.21.0`; its frozen install
  completed with `Already up to date`.
- Normal Playwright passed 2/2. No snapshots were updated; all PNG SHA-256
  values remained unchanged:

  - `web-cities-default.png`: `05fc769816a7b7016dbc0a51088ff7c489e1a8cc138ffeee36539c906948f8b0`
  - `admin-cities-compact.png`: `6424385ebd36b16c1fc44957039f52eb6f290b48944f38635ac4fe62f0b14718`
  - `admin-city-dialog.png`: `2873b42d9c1f0a41186933c4edc633e0fe0b13d4548b66a03e50983335bf8e59`

The first aggregate attempt stopped at Prettier's single-line wrapping of the
new duplicate-number assertion. Formatting that one file, then restarting the
entire aggregate, produced the successful fresh result above.

## Closure evidence

With the Codex bundled Node directory prepended to `PATH`, these commands were
rerun after the trace-close commit:

- `node scripts/check-ui-lifecycle.mjs` exited 0 and reported `29 ui-foundation map rows match ticket lifecycle metadata.`
- `python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/ui-foundation/29-close-final-ui-review-residuals --repo-root . --check-git` exited 0 and reported `OK ui-foundation/29-close-final-ui-review-residuals`.
- `git diff --check` exited 0.
- `git status --short` produced no output.
