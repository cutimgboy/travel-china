# Task 4 report — Establish the 13-Locale Web Shell

## Completed work

- Added `@travel-china/api-client` and exact `next-intl@4.13.6` Web dependencies.
- Added the exact 13-locale tuple, public-API locale mapper, next-intl routing/request configuration, and Next 16 `proxy.ts` matcher.
- Replaced the fixture root and city route with a locale root layout and a focused, responsive POI shell.
- Matched the approved prototype's in-scope header treatment: 64px sticky white header, centered `max-w-7xl` frame, copied logo assets, medium-weight POI navigation, China-red active/hover treatment, subtle shadow, and `md` mobile menu.
- Added all 13 localized catalogs with a catalog-completeness test and a shell accessibility/path-preservation test.
- Removed the obsolete city fixtures, route, visual test/snapshot, and their now-unreferenced JPEGs. The deleted tracked image files remain recoverable through Git history.
- Added `webpack@5.101.3` as a Web-only development dependency because `next-intl@4.13.6` publicly imports webpack's `LoaderContext` type. This replaces the earlier ambient declaration with the package that owns the type.

## Files changed

- `apps/web/app/[locale]/layout.tsx`, `apps/web/proxy.ts`, and `apps/web/lib/i18n/*`
- `apps/web/features/web-shell/*`, `apps/web/messages/*.json`, and `apps/web/public/icons/{logo,logo-white}.svg`
- `apps/web/package.json`, `apps/web/next.config.ts`, and `pnpm-lock.yaml`
- Removed the listed city fixture application/test/assets from the task brief.

## Verification

Passed with the repository-pinned pnpm 11.21.0:

```text
pnpm install --frozen-lockfile --ignore-scripts
pnpm --filter @travel-china/web test
pnpm --filter @travel-china/web typecheck
pnpm --filter @travel-china/web lint
git diff --check
```

Results: install, 5 Web tests, typecheck, lint, and whitespace validation all passed.

## Lockfile policy notes

- Fix round 1 removed every Task 4 change to the repository-wide `pnpm-workspace.yaml` security/build policy. The exact next-intl releases now pass the unchanged minimum-release-age policy.
- `webpack@5.101.3` is scoped to `apps/web` development dependencies. Its lock records were mechanically merged without accepting pnpm's unrelated full-graph normalization.

## Fix round 1 review evidence

RED evidence:

- The locale-switch test expected a query inside mocked `usePathname`; after correcting the mock to `/pois` plus `useSearchParams`, it failed with `/zh-CN/pois` instead of the expected filtered URL.
- The localized landmark/control test failed because the shell exposed English literals.
- The metadata test failed because `generateMetadata` did not exist.
- Removing the ambient webpack declaration caused `next-intl`'s public `LoaderContext` import to fail typecheck, establishing the need for a proper Web-only type owner dependency.
- `pnpm format:check` identified all Task 4 TypeScript files as unformatted.

GREEN evidence:

- Locale links now combine next-intl's locale-free `usePathname()` result with `useSearchParams().toString()`, preserving real query state across locale changes.
- Shell landmarks, mobile controls, title, and description use localized catalog keys in all 13 target languages.
- Header and menu colors, borders, surfaces, and shadows now use existing `@travel-china/ui` semantic tokens.
- `pnpm install --frozen-lockfile --ignore-scripts`, all 5 Web tests, Web typecheck, Web lint, scoped Prettier validation, and `git diff --check` pass.
- Repository-wide `pnpm format:check` still identifies only `contracts/openapi/public-v1.yaml`, an earlier Task 1 contract file. Its unrelated formatting was intentionally excluded from this Task 4 fix at the coordinator's direction; all Task 4 files pass Prettier.

## Commit

`93216b9 feat(web): establish localized public shell`

Fix round 1 commit: `7f11851 fix(web): preserve localized shell state`

## Fix round 2 review evidence

- Moved `useSearchParams()` and locale-free pathname handling into the focused `LocaleSwitcher` client component.
- Wrapped only that query-dependent component in `Suspense`; the fallback keeps the current locale and accessible language label visible while the stable header, navigation, and page content remain renderable.
- Added a regression test that makes the search-parameter hook suspend indefinitely and proves the banner, brand, fallback language control, and page content still render outside the boundary.
- Next 16 production build succeeds and statically prerenders its currently available route without a missing-Suspense CSR bailout. Future static POI pages inherit the same locale layout boundary.
- All 6 Web tests, typecheck, lint, production build, scoped Prettier validation, and `git diff --check` pass.
- Corrected the stale file list: the final Task 4 implementation restores `pnpm-workspace.yaml` to its pre-task content.

Fix round 2 commit: `7e98827 fix(web): bound query-aware locale switcher`
