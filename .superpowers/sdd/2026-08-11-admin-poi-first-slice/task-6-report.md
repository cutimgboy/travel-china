# Task 6 automated preparation report

## Scope delivered

- Updated `apps/admin/tests/poi-visual.spec.ts` to capture viewport screenshots instead of `fullPage`, settle fonts/animations, and remove the Next development portal before capture.
- Brought the visual API fixture forward to the generated contract by adding dictionary `applicableCategories`, editor city/media references, and complete status-log actor/status/version fields.
- Regenerated the two editor snapshots; the list snapshot was already 1440×900 and remained byte-equivalent.
- Declared `TRAVEL_CHINA_API_ORIGIN` as an input to Turbo `build` and `typecheck` tasks so strict environment mode forwards the required Admin deployment origin and keys the cache correctly.

## Visual evidence

Exactly three POI baseline files exist and `file` reports each as `1440 x 900`:

- `apps/admin/tests/poi-visual.spec.ts-snapshots/admin-poi-list.png`
- `apps/admin/tests/poi-visual.spec.ts-snapshots/admin-poi-editor-basic.png`
- `apps/admin/tests/poi-visual.spec.ts-snapshots/admin-poi-editor-translations-preview.png`

Focused update command (repository-root Playwright binary):

```text
packages/testing/node_modules/.bin/playwright test apps/admin/tests/poi-visual.spec.ts --config=playwright.config.ts --update-snapshots
exit 0; 2 passed
```

Focused ordinary verification:

```text
packages/testing/node_modules/.bin/playwright test apps/admin/tests/poi-visual.spec.ts --config=playwright.config.ts
exit 0; 2 passed
```

The plan's filtered relative-path invocation was also attempted verbatim, but Playwright resolved the test argument from `packages/testing` while `testDir` remained config-relative and reported `No tests found`. Root `pnpm test:visual` is the working canonical full-suite command.

## Centralized quality gate

Bundled Node paths were prepended for every pnpm command. `TRAVEL_CHINA_API_ORIGIN=http://127.0.0.1:8080` was set for strict Turbo typecheck/build.

| Gate | Exit/result |
|---|---|
| `pnpm format:check` | 0; all files match Prettier |
| `pnpm check:boundaries` | 0; 34 script tests and workspace scans passed |
| `pnpm lint` | 0; Admin/UI/Web lint passed |
| `pnpm typecheck` | 0 after declaring the required Turbo task env; Admin/UI/Web/API client typechecks passed |
| `pnpm test` | 0; API client 1, UI 106, Admin 100, Web 99 tests passed |
| `pnpm --filter @travel-china/ui build-storybook` | 0 |
| `pnpm build` | 0; Admin/UI/Web builds passed |
| `pnpm test:visual` | 0; 7 passed, 1 skipped (the conditional Admin identity Smoke) |
| `python3 .../validate_trace.py ... --repo-root .` | 0; trace valid |
| `git diff --check` | 0 |

## Identity-backed Admin Smoke

Status: **BLOCKED / NOT EXECUTED**.

Repository inspection confirms production `BuildAPI` injects `DenyAllAdminAuthorizer`; the only allow-all Admin routers are in Go tests. There is no runnable explicit Admin test-session server, and `TRAVEL_CHINA_ADMIN_TEST_SESSION`, `TRAVEL_CHINA_POI_SMOKE_CITY_ID`, and seeded reference values are not available. No auth bypass or fixture server was added.

Discovery evidence:

```text
packages/testing/node_modules/.bin/playwright test apps/admin/tests/poi-smoke.spec.ts --config=playwright.config.ts --list
exit 0; Total: 1 test in 1 file
```

The full visual command reports that same test as skipped. This skip is not counted as a pass. User visual confirmation, identity-backed lifecycle execution, overall code review, result/trace lifecycle mutation, and ticket closure remain outside this worker's boundary.

## Final-review fix batch

Accepted findings:

- Admin generated-client requests now explicitly use `cache: "no-store"`; the real root layout exports `robots: { index: false, follow: false }`, and the real Next metadata route emits a global `Disallow: /` policy.
- Ready POI list rows now expose Publish for draft/offline records and Offline for online records. Both use confirmation dialogs, current row version, a fresh idempotency key, the injected `PoiAdminGateway`, double-submit protection, stable session/error mapping, and a fresh authoritative list load after success.

Review ruling rejected with reason:

- `poi-admin-model.ts` does not duplicate generated HTTP DTO ownership. The approved design explicitly assigns application page/form `*View` models to the feature module and requires explicit generated DTO conversion at `GeneratedPoiAdminGateway`; these models are not exported from or structurally cast into `@travel-china/api-client`.

TDD evidence:

- RED: crawler-policy route missing, generated request cache undefined, list actions absent in both Screen and Route tests.
- GREEN: focused Admin set passed `4 files / 42 tests`; Admin lint and typecheck exited 0.
- Shared root gate exited 0: format, 34 boundary checks, lint, typecheck, API client/UI/Admin/Web tests (`1/106/106/99`), build including `/robots.txt`, and full visual (`7 passed, 1 conditional Admin identity Smoke skipped`). Storybook was not repeated because `packages/ui` did not change.

## Explicit identity final gate

- Added a fixture-only Admin server on `127.0.0.1:18083`, backed by the same ephemeral PostGIS database and generated Admin router. It accepts only the exact `travel_china_admin_session` cookie used by Playwright; missing/wrong cookies and an Admin header impersonation attempt remain unauthorized. Production `bootstrap.BuildAPI` and `DenyAllAdminAuthorizer` were not relaxed.
- The fixture now shuts down and collects errors from the public API, Admin API, and media control server. Admin requests receive transport request IDs, so status-log entries keep unique React keys while non-HTTP seed work retains the stable fallback ID.
- Playwright supplies the fixed session/city/type identity values and points Admin development rewrites at the isolated fixture Admin port. The lifecycle assertion was narrowed to the business validation alert instead of Next's route announcer.
- Focused Go verification passed: `go test -count=1 ./cmd/web-poi-test-fixture`.
- Focused Admin Smoke passed: `packages/testing/node_modules/.bin/playwright test apps/admin/tests/poi-smoke.spec.ts --config=playwright.config.ts` — `1 passed (59.2s)`.
- Full visual verification passed without skips: `pnpm test:visual` — `8 passed (1.1m)`.
- Focused TypeScript verification passed with the required deployment origin: `TRAVEL_CHINA_API_ORIGIN=http://127.0.0.1:18083 pnpm --filter @travel-china/admin typecheck`.
- `pnpm exec prettier --check playwright.config.ts apps/admin/tests/poi-smoke.spec.ts` and `git diff --check` exited 0.
