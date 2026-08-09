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
  assert.match(result.stdout, /no cross-app imports/);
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
    /Cross-app import in apps\/admin\/app\/page\.tsx/,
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
  assert.match(result.stderr, /Cross-app import in apps\/web\/app\/page\.tsx/);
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
    /Cross-app import in apps\/admin\/lib\/page\.cts/,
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
  assert.match(result.stderr, /Cross-app import in apps\/admin\/lib\/page\.ts/);
});
