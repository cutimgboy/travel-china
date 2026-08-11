import assert from "node:assert/strict";
import { mkdtemp, mkdir, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { spawnSync } from "node:child_process";
import test from "node:test";

const repositoryRoot = new URL("..", import.meta.url).pathname;

async function writeWorkspaceFile(root, path, content) {
  const target = join(root, path);
  await mkdir(join(target, ".."), { recursive: true });
  await writeFile(target, content);
}

async function createValidWorkspace() {
  const root = await mkdtemp(join(tmpdir(), "travel-china-boundaries-"));
  await writeWorkspaceFile(
    root,
    "packages/config/package.json",
    JSON.stringify({ name: "@travel-china/config" }),
  );

  for (const app of ["web", "admin"]) {
    await writeWorkspaceFile(
      root,
      `apps/${app}/package.json`,
      JSON.stringify({ name: `@travel-china/${app}` }),
    );
    await writeWorkspaceFile(
      root,
      `apps/${app}/next.config.ts`,
      'const nextConfig = { transpilePackages: ["@travel-china/ui"] };\nexport default nextConfig;\n',
    );
  }

  await writeWorkspaceFile(
    root,
    "apps/web/app/styles.ts",
    'import "@travel-china/ui/styles.css";\n',
  );
  await writeWorkspaceFile(
    root,
    "packages/ui/src/components/button/button.tsx",
    'import { Slot } from "@radix-ui/react-slot";\nexport const Button = Slot;\n',
  );
  await writeWorkspaceFile(
    root,
    "packages/ui/src/components/dialog/dialog.tsx",
    'import * as Dialog from "@radix-ui/react-dialog";\nexport { Dialog };\n',
  );
  await writeWorkspaceFile(
    root,
    "packages/ui/src/components/select/select.tsx",
    'import * as Select from "@radix-ui/react-select";\nexport { Select };\n',
  );
  await writeWorkspaceFile(
    root,
    "packages/ui/src/components/data-table/data-table.tsx",
    'import { createColumnHelper } from "@tanstack/react-table";\nexport { createColumnHelper };\n',
  );
  await writeWorkspaceFile(
    root,
    "packages/ui/src/components/generic.tsx",
    "export const Generic = ({ label }: { label: string }) => label;\n",
  );

  return root;
}

function runBoundaryCheck(workspaceRoot) {
  return spawnSync(
    process.execPath,
    [join(repositoryRoot, "scripts/check-frontend-boundaries.mjs")],
    { cwd: workspaceRoot, encoding: "utf8" },
  );
}

test("accepts a valid independent web and admin workspace", async (t) => {
  const workspaceRoot = await createValidWorkspace();
  t.after(() => rm(workspaceRoot, { force: true, recursive: true }));

  const result = runBoundaryCheck(workspaceRoot);

  assert.equal(result.status, 0);
  assert.match(result.stdout, /3 valid workspace packages/);
  assert.match(result.stdout, /cross-app imports: 0/);
  assert.match(result.stdout, /deep UI imports: 0/);
  assert.match(result.stdout, /third-party implementation leaks: 0/);
});

test("rejects Admin imports from the Web application", async (t) => {
  const workspaceRoot = await createValidWorkspace();
  t.after(() => rm(workspaceRoot, { force: true, recursive: true }));
  await writeWorkspaceFile(
    workspaceRoot,
    "apps/admin/app/page.tsx",
    'import { page } from "@travel-china/web/app/page";\nexport { page };\n',
  );

  const result = runBoundaryCheck(workspaceRoot);

  assert.notEqual(result.status, 0);
  assert.match(
    result.stderr,
    /cross-app imports \(1\):\napps\/admin\/app\/page\.tsx: @travel-china\/web\/app\/page/,
  );
});

test("rejects Web imports from the Admin application", async (t) => {
  const workspaceRoot = await createValidWorkspace();
  t.after(() => rm(workspaceRoot, { force: true, recursive: true }));
  await writeWorkspaceFile(
    workspaceRoot,
    "apps/web/app/page.tsx",
    'import { page } from "@travel-china/admin/app/page";\nexport { page };\n',
  );

  const result = runBoundaryCheck(workspaceRoot);

  assert.notEqual(result.status, 0);
  assert.match(
    result.stderr,
    /cross-app imports \(1\):\napps\/web\/app\/page\.tsx: @travel-china\/admin\/app\/page/,
  );
});

test("rejects CommonJS requires from Admin to Web", async (t) => {
  const workspaceRoot = await createValidWorkspace();
  t.after(() => rm(workspaceRoot, { force: true, recursive: true }));
  await writeWorkspaceFile(
    workspaceRoot,
    "apps/admin/lib/page.cts",
    'const page = require("@travel-china/web/app/page");\nexport = page;\n',
  );

  const result = runBoundaryCheck(workspaceRoot);

  assert.notEqual(result.status, 0);
  assert.match(
    result.stderr,
    /cross-app imports \(1\):\napps\/admin\/lib\/page\.cts: @travel-china\/web\/app\/page/,
  );
});

test("rejects TypeScript import-equals imports from Admin to Web", async (t) => {
  const workspaceRoot = await createValidWorkspace();
  t.after(() => rm(workspaceRoot, { force: true, recursive: true }));
  await writeWorkspaceFile(
    workspaceRoot,
    "apps/admin/lib/page.ts",
    'import page = require("@travel-china/web/app/page");\nexport = page;\n',
  );

  const result = runBoundaryCheck(workspaceRoot);

  assert.notEqual(result.status, 0);
  assert.match(
    result.stderr,
    /cross-app imports \(1\):\napps\/admin\/lib\/page\.ts: @travel-china\/web\/app\/page/,
  );
});

test("rejects a bare cross-application package import", async (t) => {
  const workspaceRoot = await createValidWorkspace();
  t.after(() => rm(workspaceRoot, { force: true, recursive: true }));
  await writeWorkspaceFile(
    workspaceRoot,
    "apps/web/app/page.tsx",
    'import "@travel-china/admin";\n',
  );

  const result = runBoundaryCheck(workspaceRoot);

  assert.notEqual(result.status, 0);
  assert.match(
    result.stderr,
    /cross-app imports \(1\):\napps\/web\/app\/page\.tsx: @travel-china\/admin/,
  );
});

test("rejects a relative import that resolves into the sibling application", async (t) => {
  const workspaceRoot = await createValidWorkspace();
  t.after(() => rm(workspaceRoot, { force: true, recursive: true }));
  await writeWorkspaceFile(
    workspaceRoot,
    "apps/web/app/page.tsx",
    'import "../../admin/app/page";\n',
  );

  const result = runBoundaryCheck(workspaceRoot);

  assert.notEqual(result.status, 0);
  assert.match(
    result.stderr,
    /cross-app imports \(1\):\napps\/web\/app\/page\.tsx: \.\.\/\.\.\/admin\/app\/page/,
  );
});

test("rejects deep UI imports from a non-application workspace consumer", async (t) => {
  const workspaceRoot = await createValidWorkspace();
  t.after(() => rm(workspaceRoot, { force: true, recursive: true }));
  await writeWorkspaceFile(
    workspaceRoot,
    "packages/testing/leak.ts",
    'import "@travel-china/ui/button";\n',
  );

  const result = runBoundaryCheck(workspaceRoot);

  assert.notEqual(result.status, 0);
  assert.match(
    result.stderr,
    /deep UI imports \(1\):\npackages\/testing\/leak\.ts: @travel-china\/ui\/button/,
  );
});

test("rejects hardcoded colors in component CSS", async (t) => {
  const workspaceRoot = await createValidWorkspace();
  t.after(() => rm(workspaceRoot, { force: true, recursive: true }));
  await writeWorkspaceFile(
    workspaceRoot,
    "packages/ui/src/components/generic.css",
    ".generic { color: #fff; background: var(--palette-red-500); }\n",
  );

  const result = runBoundaryCheck(workspaceRoot);

  assert.notEqual(result.status, 0);
  assert.match(result.stderr, /hardcoded UI tokens \(2\)/);
  assert.match(result.stderr, /generic\.css: hex color/);
  assert.match(result.stderr, /generic\.css: primitive palette variable/);
});

test("rejects domain identifiers exported through an export list", async (t) => {
  const workspaceRoot = await createValidWorkspace();
  t.after(() => rm(workspaceRoot, { force: true, recursive: true }));
  await writeWorkspaceFile(
    workspaceRoot,
    "packages/ui/src/components/generic.tsx",
    "const CityCard = () => null;\nexport { CityCard };\n",
  );

  const result = runBoundaryCheck(workspaceRoot);

  assert.notEqual(result.status, 0);
  assert.match(
    result.stderr,
    /UI domain leaks \(1\):\npackages\/ui\/src\/components\/generic\.tsx: domain term in exported identifier CityCard/,
  );
});

test("rejects each new UI boundary leak through one workspace mutation", async (t) => {
  const workspaceRoot = await createValidWorkspace();
  t.after(() => rm(workspaceRoot, { force: true, recursive: true }));
  await writeWorkspaceFile(
    workspaceRoot,
    "apps/web/app/leaks.ts",
    'import "@radix-ui/react-dialog";\nimport "@tanstack/react-table";\nimport "@travel-china/ui/button";\n',
  );
  await writeWorkspaceFile(
    workspaceRoot,
    "apps/web/vite.config.ts",
    "export default {};\n",
  );
  await writeWorkspaceFile(
    workspaceRoot,
    "packages/ui/src/components/city-card.tsx",
    'import "@travel-china/web";\nexport function publishCityCard() { return "#C41E3A var(--palette-red-500)"; }\n',
  );

  const result = runBoundaryCheck(workspaceRoot);

  assert.notEqual(result.status, 0);
  assert.match(result.stderr, /deep UI imports \(1\)/);
  assert.match(result.stderr, /third-party implementation leaks \(2\)/);
  assert.match(result.stderr, /hardcoded UI tokens \(2\)/);
  assert.match(result.stderr, /UI domain leaks \(2\)/);
  assert.match(result.stderr, /UI application imports \(1\)/);
  assert.match(result.stderr, /Vite artifacts \(1\)/);
});

test("does not treat checker fixture strings as application imports", async (t) => {
  const workspaceRoot = await createValidWorkspace();
  t.after(() => rm(workspaceRoot, { force: true, recursive: true }));
  await writeWorkspaceFile(
    workspaceRoot,
    "scripts/check-frontend-boundaries.test.mjs",
    "const fixture = 'import \"@radix-ui/react-dialog\";';\nvoid fixture;\n",
  );

  const result = runBoundaryCheck(workspaceRoot);

  assert.equal(result.status, 0);
});

test("rejects test fixture imports from Admin production modules", async (t) => {
  const workspaceRoot = await createValidWorkspace();
  t.after(() => rm(workspaceRoot, { force: true, recursive: true }));

  await writeWorkspaceFile(
    workspaceRoot,
    "apps/admin/app/admin/pois/page.tsx",
    'import "../../../tests/fixtures/poi-admin-gateway.fixture";\n',
  );
  await writeWorkspaceFile(
    workspaceRoot,
    "apps/admin/features/poi-management/poi-list-screen.tsx",
    'import "../../tests/fixtures/poi-admin-gateway.fixture";\n',
  );
  await writeWorkspaceFile(
    workspaceRoot,
    "apps/admin/lib/admin-session.ts",
    'import "../tests/fixtures/poi-admin-gateway.fixture";\n',
  );

  const result = runBoundaryCheck(workspaceRoot);

  assert.notEqual(result.status, 0);
  assert.match(result.stderr, /Admin fixture isolation \(3\)/);
  assert.match(
    result.stderr,
    /apps\/admin\/app\/admin\/pois\/page\.tsx: \.\.\/\.\.\/\.\.\/tests\/fixtures\/poi-admin-gateway\.fixture/,
  );
  assert.match(
    result.stderr,
    /apps\/admin\/features\/poi-management\/poi-list-screen\.tsx: \.\.\/\.\.\/tests\/fixtures\/poi-admin-gateway\.fixture/,
  );
  assert.match(
    result.stderr,
    /apps\/admin\/lib\/admin-session\.ts: \.\.\/tests\/fixtures\/poi-admin-gateway\.fixture/,
  );
});

test("allows Admin test files to use the in-memory gateway fixture", async (t) => {
  const workspaceRoot = await createValidWorkspace();
  t.after(() => rm(workspaceRoot, { force: true, recursive: true }));
  await writeWorkspaceFile(
    workspaceRoot,
    "apps/admin/features/poi-management/poi-list-screen.test.tsx",
    'import "../../tests/fixtures/poi-admin-gateway.fixture";\n',
  );
  await writeWorkspaceFile(
    workspaceRoot,
    "apps/admin/tests/poi-visual.spec.ts",
    'import "./fixtures/poi-admin-gateway.fixture";\n',
  );

  const result = runBoundaryCheck(workspaceRoot);

  assert.equal(result.status, 0);
});
