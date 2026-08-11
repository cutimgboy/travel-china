# Task 4 report — Establish the 13-Locale Web Shell

## Completed work

- Added `@travel-china/api-client` and exact `next-intl@4.13.6` Web dependencies.
- Added the exact 13-locale tuple, public-API locale mapper, next-intl routing/request configuration, and Next 16 `proxy.ts` matcher.
- Replaced the fixture root and city route with a locale root layout and a focused, responsive POI shell.
- Matched the approved prototype's in-scope header treatment: 64px sticky white header, centered `max-w-7xl` frame, copied logo assets, medium-weight POI navigation, China-red active/hover treatment, subtle shadow, and `md` mobile menu.
- Added all 13 localized catalogs with a catalog-completeness test and a shell accessibility/path-preservation test.
- Removed the obsolete city fixtures, route, visual test/snapshot, and their now-unreferenced JPEGs. The deleted tracked image files remain recoverable through Git history.
- Added a local type-only `webpack` declaration because `next-intl@4.13.6` exposes a webpack `LoaderContext` type while Next 16.3 does not install webpack as a runtime dependency.

## Files changed

- `apps/web/app/[locale]/layout.tsx`, `apps/web/proxy.ts`, and `apps/web/lib/i18n/*`
- `apps/web/features/web-shell/*`, `apps/web/messages/*.json`, and `apps/web/public/icons/{logo,logo-white}.svg`
- `apps/web/package.json`, `apps/web/next.config.ts`, `pnpm-lock.yaml`, and `pnpm-workspace.yaml`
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

Results: install, 3 Web tests, typecheck, lint, and whitespace validation all passed.

## Lockfile policy notes

- `minimumReleaseAgeExclude` lists `icu-minify@4.13.6`, `next-intl@4.13.6`, and `use-intl@4.13.6`. These exact releases were required by the task and were a few seconds inside the repository's minimum-release-age gate during installation.
- `@parcel/watcher` and `@swc/core` are explicitly set to `false` in `allowBuilds`. They are transitive optional dependencies of next-intl; disabling their install scripts keeps the existing workspace build policy explicit while the prebuilt optional packages support local checks.
- The generated lockfile initially rewrote thousands of unrelated records. It was restored and mechanically merged so the committed lock diff contains only the 401 records required for next-intl and its transitive dependencies.

## Commit

`93216b9 feat(web): establish localized public shell`
