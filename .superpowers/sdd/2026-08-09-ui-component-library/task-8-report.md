# Task 8 report — UI quality gates and visual baselines

## Scope and trace

- Trace: `ui-foundation/08-establish-ui-quality-gates`
- Base commit: `6f52636b02e43b81737d769e643772dc7a57d548`
- Prerequisites: Tasks 07 and 26 were observed closed before this work was claimed.
- The current Web heading `从一座城市开始认识中国` is used only as the visual-test readiness selector; product copy was not changed.
- Scope is limited to repeatable local/CI quality gates, static UI-boundary enforcement, three committed screenshots, and consumer guidance. It adds no hosted visual service, deployment, publishing, API, persistence, or product redesign.

## Test-first evidence

### Visual harness RED → GREEN

The initial empty runner reported “No tests found”; that was harness setup, not a meaningful RED. After the route assertions existed and both Next development servers were reachable, `pnpm test:visual` failed with real Playwright screenshot assertions because `web-cities-default.png` and `admin-cities-compact.png` were absent. The page readiness assertions had already passed, so the failures were missing visual baselines rather than configuration/load errors.

The initial dialog route exposed a Next dev host mismatch when the browser visited `127.0.0.1`; setting each server command to `--hostname 127.0.0.1` fixed the actual harness, before baseline generation. `pnpm test:visual:update` then created exactly these PNGs, and a subsequent unchanged `pnpm test:visual` passed:

| Baseline | Viewport/image size | Inspection |
| --- | --- | --- |
| `web-cities-default.png` | 1440 × 900 | Web city heading and media cards; no error overlay |
| `admin-cities-compact.png` | 1440 × 900 | Compact city table and controls; no error overlay |
| `admin-city-dialog.png` | 576 × 386 | Beijing edit dialog; no error overlay |

The configuration fixes Desktop Chromium to `zh-CN`, `Asia/Shanghai`, reduced motion and a light color scheme; it runs local servers on 3000/3001, uses a portable snapshot template, sets `maxDiffPixelRatio` to `0.015`, enables trace on first retry, and collects screenshots only on failure. Screenshot assertions explicitly use the initial caret state: this avoids Playwright's default temporary caret-hiding DOM mutation racing React hydration.

### Boundary checker RED → GREEN

Controlled temporary mutations proved the old checker incorrectly exited 0 for deep UI imports, Radix/TanStack implementation imports, hardcoded tokens, UI-domain exports, application imports in `packages/ui`, and Vite artifacts. The strengthened checker rejected each class, aggregates all violations rather than stopping at the first one, and reports a zero-count success summary for the current workspace.

The durable Node test suite now covers all six forbidden classes and a scoped-scan false-positive guard. `node --test scripts/check-frontend-boundaries.test.mjs` passed 7 tests.

### Gate-integration RED → GREEN

Full aggregation exposed three real integration failures and their contained fixes:

- Vitest initially collected Playwright `.spec.ts` files; each app now includes only `*.test.{ts,tsx}`.
- Type checking initially saw competing Next dev/production generated declarations and Playwright test types; app `tsconfig` files exclude visual specs and use the canonical generated references.
- Lint rejected an internal raw root anchor in the Web feature; it is now the server-safe `next/link` composition expected by the application lint rule.
- The Web screenshot logged a genuine LCP diagnostic for the above-fold Beijing card. A focused test was first changed to expect an eager first image and failed (`expected eager`, `received lazy`); the implementation now makes index zero eager and preloaded while every later card remains lazy. The focused test then passed 5/5, and regenerated visual baselines passed.

## Fresh mapped gate results

All commands below exited 0 after the final configuration and formatting pass.

| Gate | Actual result |
| --- | --- |
| `pnpm install --frozen-lockfile` | passed |
| `pnpm test:visual:update && pnpm test:visual` | created/verified exactly 3 baselines; normal suite passed 2 Playwright tests |
| `CI=1 pnpm test:visual` | fresh local-server visual suite passed 2 Playwright tests |
| `node --test scripts/check-frontend-boundaries.test.mjs` | 7 tests passed |
| `pnpm ui:check` | format, boundaries, lint, typecheck, 104 Vitest tests, Storybook, both Next builds, and 2 visual tests passed |
| `make ui-check` | delegates to and passed the complete `pnpm ui:check` gate |
| `git diff --check` | passed |

The final boundary success line is: `3 valid workspace packages; cross-app imports: 0; deep UI imports: 0; third-party implementation leaks: 0; hardcoded UI tokens: 0; UI domain leaks: 0; UI application imports: 0; Vite artifacts: 0.`

## Gate contract

- Root `ui:check` is exactly `pnpm format:check && pnpm check:boundaries && pnpm lint && pnpm typecheck && pnpm test && pnpm --filter @travel-china/ui build-storybook && pnpm build && pnpm test:visual`.
- `make ui-check` delegates to that script, and Turbo marks visual tests uncacheable.
- The UI GitHub Actions workflow limits triggers to frontend/UI/root-contract files, uses packageManager-selected pnpm, installs with `--frozen-lockfile`, installs Chromium with OS dependencies, runs `pnpm ui:check`, and uploads `playwright-report` only when the job fails.
- `packages/ui/README.md` documents public-root imports, density, localization/business ownership, Server/Client responsibility, Storybook, adding components, and manual Select/Dialog/DataTable keyboard checks while linking to the approved design.

## Formatting baseline and changed files

The controller required the exact full-repository `pnpm format:check` gate. A canonical `pnpm format` pass mechanically normalized existing tracked source, configuration, and lockfile files so that check can be a reliable gate. This includes Prettier/Tailwind class-order changes in the existing Admin/Web/UI component files and normal lockfile formatting; it is behavior-neutral baseline work rather than scope expansion.

Historical SDD reports remain excluded via `.prettierignore`: Task 5 and Task 7 report contents were restored exactly with patch edits, and the SDD progress ledger was not changed. An ignore-whitespace review found the remaining class reorder diffs to be deterministic formatter output, not functional changes.

Functional additions and edits are the Playwright owner/config/specs/baselines, boundary checker and tests, root scripts/Turbo/Make/CI, app visual-test/typecheck isolation, UI README, and the server-safe internal Web link. Next generated `AGENTS.md`, `CLAUDE.md`, and dev `next-env.d.ts` files are committed as their generated canonical state; this is the narrowly necessary overlap with the deferred Task 7 generated-artifact review item.

## Self-review and concerns

- Inspected all three PNGs at native dimensions; no runtime/error overlay appeared.
- The first fresh visual run logged a React hydration warning for the Admin search input. Investigation showed that raw server HTML has no input `style`, while a direct Playwright screenshot probe temporarily adds input style; the warning's exact difference was `style={{caret-color:"transparent"}}` on the DOM versus no client style. This is Playwright's default caret-hiding screenshot mutation, not an application SSR/client difference. Setting screenshot `caret: "initial"` removed the warning on fresh update and normal runs.
- The first fresh visual run also logged Next's LCP warning for above-fold `/images/cities/beijing.jpg`. This was application behavior, not noise, and is fixed by the deterministic first-card eager/preload policy described above. Fresh visual update and normal runs emitted neither the hydration nor LCP warning.
- The only remaining repeated log is Node's informational `NO_COLOR`/`FORCE_COLOR` environment warning from the runner; it is not browser/application output.
- No browser/build artifacts are tracked. Playwright report artifacts are retained only on CI failure.
- The local fallback executed pnpm 11.16 while `packageManager` declares 11.21; frozen installs and all gates passed locally, and CI obtains the declared version through `pnpm/action-setup`.
