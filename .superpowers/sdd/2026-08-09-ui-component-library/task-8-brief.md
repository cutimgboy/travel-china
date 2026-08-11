### Task 8: 建立可重复的 UI 质量门与视觉基线

**Trace:** `ui-foundation/08-establish-ui-quality-gates`

**Files:**

- Create: `packages/testing/package.json`
- Create: `playwright.config.ts`
- Create: `apps/web/tests/city-visual.spec.ts`, `apps/admin/tests/city-visual.spec.ts`
- Create: generated Playwright snapshot PNGs beside the two specs
- Create: `packages/ui/README.md`
- Create: `.github/workflows/ui.yml`
- Modify: `package.json`, `turbo.json`, `Makefile`, `scripts/check-frontend-boundaries.mjs`
- Delete: `packages/testing/.gitkeep`, `.github/workflows/.gitkeep`
- Delete: `apps/web/tests/.gitkeep`, `apps/admin/tests/.gitkeep`

**Interfaces:**

- Consumes: fixed pnpm lockfile, two local Next dev servers, complete Storybook and component/feature test suites.
- Produces: `pnpm ui:check`, `make ui-check`, CI workflow, three reviewable Chromium screenshot baselines, persistent usage/keyboard guide.
- Preserves: no hosted visual service, deployment or npm publication.

- [ ] **Step 1: Create and validate the trace contract**

After Task 7 is closed, create and validate `.trace/ui-foundation/08-establish-ui-quality-gates/task.json`, record the dependency and claim the ticket. Expected: exit 0.

- [ ] **Step 2: Write failing Playwright smoke/visual specs**

Create exact scenarios before Playwright configuration and snapshots exist:

```ts
test("Web city surface", async ({ page }) => {
  await page.goto("http://127.0.0.1:3000/zh-CN/cities");
  await expect(page.getByRole("heading", { name: "探索中国城市" })).toBeVisible();
  await expect(page).toHaveScreenshot("web-cities-default.png", { fullPage: true });
});

test("Admin compact city surface and dialog", async ({ page }) => {
  await page.goto("http://127.0.0.1:3001/admin/cities");
  await expect(page.locator('[data-density="compact"]')).toBeVisible();
  await expect(page).toHaveScreenshot("admin-cities-compact.png", { fullPage: true });
  await page.getByRole("button", { name: "编辑 北京" }).click();
  await expect(page.getByRole("dialog", { name: "编辑城市" })).toHaveScreenshot("admin-city-dialog.png");
});
```

Run `pnpm exec playwright test`. Expected: non-zero because the package/configuration and baselines do not exist.

- [ ] **Step 3: Add the Playwright workspace owner and configuration**

Create private `@travel-china/testing` and install exact `@playwright/test`. Add root scripts `test:visual` and `test:visual:update`. Configure Chromium desktop, deterministic locale `zh-CN`, timezone `Asia/Shanghai`, reduced motion `reduce`, trace on first retry and screenshot only on failure. Use a platform-neutral `snapshotPathTemplate` and a documented `maxDiffPixelRatio` no higher than 0.015 so the same committed baseline is used locally and in Linux CI without masking layout changes. Configure two `webServer` entries using the Web/Admin `dev` scripts, ports 3000/3001, and reuse existing servers outside CI.

Install the local browser once:

```bash
pnpm exec playwright install chromium
```

Generate the three approved baselines:

```bash
pnpm test:visual:update
pnpm test:visual
```

Expected: the update creates exactly three named PNG baselines; the second command exits 0 without rewriting them.

- [ ] **Step 4: Strengthen the static boundary gate**

Extend `check-frontend-boundaries.mjs` to fail on:

- imports matching `@travel-china/ui/` other than `@travel-china/ui/styles.css`;
- `@radix-ui/` or `@tanstack/` imports outside their owning UI implementation files;
- hex colors or `var(--palette-` in `packages/ui/src/components`;
- domain tokens `city`, `poi`, `hotel`, `route`, `publish` in UI component filenames and exported identifiers; fixture text passed to a generic component is not treated as an Interface leak;
- application imports inside `packages/ui`;
- copied Vite entry/config filenames in the new workspace.

Run `pnpm check:boundaries`; expected: exit 0 and a count for each checked boundary.

- [ ] **Step 5: Add the aggregate local and CI gates**

Add this root command contract:

```json
{
  "scripts": {
    "ui:check": "pnpm format:check && pnpm check:boundaries && pnpm lint && pnpm typecheck && pnpm test && pnpm --filter @travel-china/ui build-storybook && pnpm build && pnpm test:visual"
  }
}
```

Add `ui-check` to the root Makefile as `pnpm ui:check`. Create `.github/workflows/ui.yml` triggered on pull requests and pushes affecting `apps/**`, `packages/**`, root Node configs, or the workflow. It checks out code, installs the package manager from the `packageManager` field, sets up a supported Node release with pnpm cache, runs `pnpm install --frozen-lockfile`, installs Chromium with OS dependencies, and runs `pnpm ui:check`. Upload Playwright report only on failure.

- [ ] **Step 6: Document the consumer contract and manual checks**

Create `packages/ui/README.md` with only durable package guidance: root/component/style imports, default and compact density setup, localization responsibilities, Server/Client rules, Storybook commands, how to add a component, and keyboard checks for Select/Dialog/DataTable. Link to the approved design instead of duplicating all token values or acceptance criteria.

- [ ] **Step 7: Run a fresh full verification**

```bash
pnpm install --frozen-lockfile
pnpm ui:check
git diff --check
git status --short
```

Expected: install and `ui:check` exit 0; diff check is clean; status lists only Task 8 implementation/trace files before commit. Confirm the final test count and the three visual snapshot names from fresh output.

- [ ] **Step 8: Commit implementation and close the trace**

Commit with trailer `Task-ID: ui-foundation/08-establish-ui-quality-gates`. Generate `result.json` using the fresh full-check results, resolve the ticket, run Git-aware validation, and close with `chore(trace): close ui-foundation/08-establish-ui-quality-gates`.

---

## Final Acceptance Sweep

After all eight traces are closed, run:

```bash
pnpm ui:check
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/ui-foundation/01-bootstrap-frontend-workspace --repo-root . --check-git
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/ui-foundation/02-build-ui-harness-and-tokens --repo-root . --check-git
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/ui-foundation/03-build-presentational-primitives --repo-root . --check-git
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/ui-foundation/04-build-form-primitives --repo-root . --check-git
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/ui-foundation/05-build-select-and-dialog --repo-root . --check-git
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/ui-foundation/06-build-data-table --repo-root . --check-git
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/ui-foundation/07-build-city-validation-slice --repo-root . --check-git
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py .trace/ui-foundation/08-establish-ui-quality-gates --repo-root . --check-git
git diff --check
git status --short
```

Expected: every command exits 0 and the worktree is clean. Re-read AC-UI-001 through AC-UI-010 from `.scratch/ui-foundation/spec.md`; each must be backed by a named test, build, scan, screenshot or manual keyboard observation in the relevant `result.json`.

## Current Official References

- [Next.js `transpilePackages`](https://nextjs.org/docs/app/api-reference/config/next-config-js/transpilePackages)
- [Tailwind CSS source detection and `@source`](https://tailwindcss.com/docs/detecting-classes-in-source-files)
- [Storybook for Next.js with Vite](https://storybook.js.org/docs/get-started/frameworks/nextjs-vite/)
- [Vitest test environments](https://vitest.dev/guide/environment)
- [Radix Dialog](https://www.radix-ui.com/primitives/docs/components/dialog)
- [Radix Select](https://www.radix-ui.com/primitives/docs/components/select)
- [TanStack Table controlled state](https://tanstack.com/table/latest/docs/framework/react/guide/table-state)
