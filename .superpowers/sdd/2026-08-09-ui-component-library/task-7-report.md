# Task 7 report — city validation slice

## Scope and trace

- Trace: `ui-foundation/07-build-city-validation-slice`
- Base commit: `a0e43a6467cad65ba73149dd5f49679ba3ffcbb3`
- The ready ticket was claimed only after observing completed closed traces for Tasks 03, 04, 05, and 06.
- Scope stayed limited to deterministic local fixtures, the two validation routes, app-local test harnesses, and the three explicitly permitted static images. No API, authentication, persistence, publishing state machine, or shared city business component was added.

## Test-first evidence

The app packages had Vitest but could not resolve jsdom or Testing Library, so the smallest app-local harness was added: matching existing UI-package versions of jsdom, React Testing Library, user-event, jest-dom, and the React Vite plugin; each app has a local jsdom Vitest config/setup. This is mapped to the feature-test acceptance requirement and does not add a shared testing package or non-test tooling.

### Web RED → GREEN

- RED command: `pnpm --filter @travel-china/web test -- city-list.test.tsx`
- RED result: 4 tests failed against the zero-behavior typed CityList scaffold. Failures were real missing output assertions: no `article`, `status`, empty heading/action, or error alert/retry—not a module/config/PATH error.
- GREEN command: `pnpm --filter @travel-china/web test -- city-list.test.tsx`
- GREEN result: 1 file passed, 4 tests passed.

### Admin RED → GREEN

- RED command: `pnpm --filter @travel-china/admin test -- city-management-screen.test.tsx`
- RED result: 6 tests failed against the zero-behavior typed CityManagementScreen scaffold. Failures were real missing table/edit/state UI assertions.
- GREEN command: `pnpm --filter @travel-china/admin test -- city-management-screen.test.tsx`
- GREEN result: 1 file passed, 6 tests passed. Coverage exercises final UI filtering, Radix status selection, controlled sort callback, edit dialog, required-name error, local submit callback, cancellation focus return, and Loading/Empty/Error slots.

## Assets

| Asset | Source SHA-256 | Destination SHA-256 |
| --- | --- | --- |
| `beijing.jpg` | `0fd595ac7ad18274e252851d04cb1150c168c3774fec22bf5a62eefe283eb7f2` | `0fd595ac7ad18274e252851d04cb1150c168c3774fec22bf5a62eefe283eb7f2` |
| `shanghai.jpg` | `067ac09c8a697b7359c6e54ff68e2494fb317ff18ad50569380d96a44255188b` | `067ac09c8a697b7359c6e54ff68e2494fb317ff18ad50569380d96a44255188b` |
| `chongqing.jpg` | `fba21215aeba7e1f938a521b1dc6b5debb6353ae23e632c83066e23ed02c5d4f` | `fba21215aeba7e1f938a521b1dc6b5debb6353ae23e632c83066e23ed02c5d4f` |

Sources are the three approved prototype-owned hero images; no prototype source, runtime, data, or configuration file was copied or modified.

## Fresh mapped gate results

All commands below exited 0 after the final Server Component correction.

| Gate | Actual result |
| --- | --- |
| `pnpm --filter @travel-china/web test -- city-list.test.tsx` | 1 file, 4 tests passed |
| `pnpm --filter @travel-china/admin test -- city-management-screen.test.tsx` | 1 file, 6 tests passed |
| `pnpm --filter @travel-china/web typecheck` | passed |
| `pnpm --filter @travel-china/admin typecheck` | passed |
| `pnpm --filter @travel-china/web build` | passed; `/[locale]/cities` server-rendered on demand |
| `pnpm --filter @travel-china/admin build` | passed; `/admin/cities` server-rendered on demand |
| `pnpm check:boundaries` | passed: `3 valid workspace packages; no cross-app imports.` |
| client/deep-import inspection | Web city feature: no `use client`; Admin: only `city-edit-form.tsx` and `city-management-screen.tsx`; no `@travel-china/ui/` deep import found |
| asset checksum inspection | all three source/destination SHA-256 pairs match |
| trace validation | `validate_trace.py .trace/ui-foundation/07-build-city-validation-slice --repo-root .` passed before implementation commit |

During local route inspection, `next dev` generated dev route declarations which conflict with production declarations when both are present. The generated `.next/dev` directories were moved recoverably out of the worktree and tracked `next-env.d.ts` files were restored to their production generated references before the final full gate. This is a Next generated-artifact condition, not a source change.

## Route observations

- `/zh-CN/cities`: live route rendered a generous media-led page: destination eyebrow, oversized public heading, responsive three-card image grid, localized tags, city summaries, and real detail links. It uses semantic controls/colors without importing cinematic/glass styling into shared tokens. A live Server Component runtime error initially exposed that `Button asChild` injects an event handler into links. The app composition now uses semantic styled anchors for the two links and retains shared Card, Badge, and native Button; no change to `packages/ui` was required. The corrected route rendered normally.
- `/admin/cities`: live route rendered content-management heading, compact density, filter/search controls, status selection, the accepted light-boundary DataTable, localized statuses and edit actions. Opening 北京 showed the compact `编辑城市` dialog with Field/Input/Select/Button composition and prefilled values. It is deliberately table/form-led and shares semantic colors without copying Web media styling.

## Changed files

- Trace/ticket: `.trace/ui-foundation/07-build-city-validation-slice/task.json`; `.scratch/ui-foundation/issues/07-build-city-validation-slice.md`.
- Web feature: `apps/web/app/[locale]/cities/page.tsx`; `apps/web/features/city/{cities.fixture.ts,city-list.tsx,city-list.test.tsx}`; `apps/web/app/page.tsx`; three approved `apps/web/public/images/cities/*.jpg`; deleted placeholder `.gitkeep` files.
- Admin feature: `apps/admin/app/admin/{layout.tsx,cities/page.tsx}`; `apps/admin/features/city-management/{cities.fixture.ts,city-management-screen.tsx,city-management-screen.test.tsx,city-edit-form.tsx}`; `apps/admin/app/page.tsx`; deleted placeholder `.gitkeep` files.
- Test prerequisite: `apps/{web,admin}/package.json`, `pnpm-lock.yaml`, `apps/{web,admin}/vitest.config.mts`, and `apps/{web,admin}/tests/setup.ts`.
- Report: this file.

## Self-review and concerns

- Confirmed application shared-component imports use only `@travel-china/ui`; no package UI code was changed.
- Confirmed the Web feature has no client directive and the Admin client boundary is restricted to the interactive screen/form.
- Local state is intentionally ephemeral: filter, sort, dialog selection, and draft state do not claim persistence.
- The `Button asChild` Server Component limitation remains an existing shared-component behavior. Future Server Component pages should use plain anchors for navigation unless a reviewed UI-interface change makes `asChild` server-safe.
- `next dev` modifies generated route references in `next-env.d.ts`; avoid mixing dev and production `.next` outputs when running standalone typecheck gates.
