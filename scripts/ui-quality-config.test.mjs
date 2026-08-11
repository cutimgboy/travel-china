import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import { spawnSync } from "node:child_process";
import test from "node:test";

function workflowPaths(source, event) {
  const eventStart = source.indexOf(`  ${event}:\n`);
  assert.notEqual(eventStart, -1, `missing ${event} event`);
  const nextEvent = source.indexOf("  push:\n", eventStart + 1);
  const permissions = source.indexOf("\npermissions:\n", eventStart + 1);
  const end = event === "pull_request" ? nextEvent : permissions;
  assert.notEqual(end, -1, `missing end of ${event} event`);
  return [
    ...source.slice(eventStart, end).matchAll(/^      - "([^"]+)"$/gm),
  ].map(([, path]) => path);
}

function closedTraceSddReferences() {
  const taskFiles = spawnSync(
    "git",
    ["ls-files", ".trace/ui-foundation/*/task.json"],
    { encoding: "utf8" },
  );
  assert.equal(taskFiles.status, 0);

  const references = new Set();
  for (const taskFile of taskFiles.stdout.trim().split("\n")) {
    if (!taskFile) continue;
    const task = JSON.parse(readFileSync(taskFile, "utf8"));
    if (task.status !== "closed") continue;
    for (const reference of task.source.references) {
      if (reference.startsWith(".superpowers/sdd/")) references.add(reference);
    }
    for (const requirement of task.requirements) {
      for (const reference of requirement.sourceRefs) {
        if (reference.startsWith(".superpowers/sdd/"))
          references.add(reference);
      }
    }
  }
  return [...references].sort();
}

test("uses one CI retry so on-first-retry tracing can produce an artifact", () => {
  const config = readFileSync(
    new URL("../playwright.config.ts", import.meta.url),
    "utf8",
  );

  assert.match(config, /retries:\s*process\.env\.CI\s*\?\s*1\s*:\s*0/);
  assert.match(config, /trace:\s*"on-first-retry"/);
});

test("runs the UI workflow when any gate-owning root or script path changes", () => {
  const workflow = readFileSync(
    new URL("../.github/workflows/ui.yml", import.meta.url),
    "utf8",
  );
  const requiredPaths = [
    "apps/**",
    "packages/**",
    "patches/**",
    "scripts/**",
    ".github/workflows/ui.yml",
    ".gitignore",
    ".scratch/ui-foundation/**",
    ".trace/ui-foundation/**",
    ".superpowers/sdd/**",
    ".prettierignore",
    "eslint.config.mjs",
    "package.json",
    "playwright.config.ts",
    "pnpm-lock.yaml",
    "pnpm-workspace.yaml",
    "prettier.config.mjs",
    "tsconfig.json",
    "turbo.json",
    "Makefile",
  ];

  for (const event of ["pull_request", "push"]) {
    const paths = workflowPaths(workflow, event);
    for (const path of requiredPaths) {
      assert.ok(paths.includes(path), `${event} paths omit ${path}`);
    }
  }
});

test("keeps durable trace sources tracked while standard SDD artifacts stay ignored", () => {
  const sddIgnore = readFileSync(
    new URL("../.superpowers/sdd/.gitignore", import.meta.url),
    "utf8",
  );
  assert.equal(sddIgnore, "*\n");

  const references = closedTraceSddReferences();
  assert.ok(references.length > 0, "closed traces must reference SDD sources");
  for (const reference of references) {
    assert.doesNotThrow(() => readFileSync(reference, "utf8"), reference);
    const tracked = spawnSync("git", [
      "ls-files",
      "--error-unmatch",
      reference,
    ]);
    assert.equal(tracked.status, 0, `${reference} must be Git tracked`);
  }

  for (const temporaryPath of [
    ".superpowers/sdd/2026-08-09-ui-component-library/progress.md",
    ".superpowers/sdd/2026-08-10-data-table-visual-refinement/review-example.diff",
  ]) {
    const ignored = spawnSync("git", ["check-ignore", "-q", temporaryPath]);
    assert.equal(ignored.status, 0, `${temporaryPath} must remain ignored`);
  }
});

test("runs boundary mutations before the workspace scan without changing ui:check", () => {
  const manifest = JSON.parse(
    readFileSync(new URL("../package.json", import.meta.url), "utf8"),
  );

  assert.equal(
    manifest.scripts["check:boundaries"],
    "node --test scripts/check-frontend-boundaries.test.mjs scripts/ui-compiled-css.test.mjs scripts/ui-lifecycle.test.mjs scripts/ui-quality-config.test.mjs && node scripts/check-frontend-boundaries.mjs && node scripts/check-ui-lifecycle.mjs",
  );
  assert.equal(
    manifest.scripts["ui:check"],
    "pnpm format:check && pnpm check:boundaries && pnpm lint && pnpm typecheck && pnpm test && pnpm --filter @travel-china/ui build-storybook && pnpm build && pnpm test:visual",
  );
});

test("regenerates ignored Next declarations before isolated typechecking", () => {
  const gitignore = readFileSync(
    new URL("../.gitignore", import.meta.url),
    "utf8",
  );
  assert.match(gitignore, /^next-env\.d\.ts$/m);

  for (const app of ["web", "admin"]) {
    const manifest = JSON.parse(
      readFileSync(
        new URL(`../apps/${app}/package.json`, import.meta.url),
        "utf8",
      ),
    );
    const tsconfig = JSON.parse(
      readFileSync(new URL(`../apps/${app}/tsconfig.json`, import.meta.url)),
    );
    assert.equal(manifest.scripts.typecheck, "next typegen && tsc --noEmit");
    assert.ok(tsconfig.exclude.includes(".next/dev/**"));
  }

  const trackedDeclarations = spawnSync(
    "git",
    ["ls-files", "apps/web/next-env.d.ts", "apps/admin/next-env.d.ts"],
    { encoding: "utf8" },
  );
  assert.equal(trackedDeclarations.status, 0);
  const deletedDeclarations = spawnSync(
    "git",
    [
      "diff",
      "HEAD",
      "--name-only",
      "--diff-filter=D",
      "--",
      "apps/web/next-env.d.ts",
      "apps/admin/next-env.d.ts",
    ],
    { encoding: "utf8" },
  );
  assert.equal(deletedDeclarations.status, 0);
  const deleted = new Set(deletedDeclarations.stdout.trim().split("\n"));
  for (const tracked of trackedDeclarations.stdout.trim().split("\n")) {
    if (tracked) {
      assert.ok(deleted.has(tracked), `${tracked} remains tracked`);
    }
  }
});

test("pins lockfile generation and preserves the declared Radix patch", () => {
  const manifest = JSON.parse(
    readFileSync(new URL("../package.json", import.meta.url), "utf8"),
  );
  const prettierIgnore = readFileSync(
    new URL("../.prettierignore", import.meta.url),
    "utf8",
  );
  const lockfile = readFileSync(
    new URL("../pnpm-lock.yaml", import.meta.url),
    "utf8",
  );
  const patch = readFileSync(
    new URL("../patches/@radix-ui__react-select@2.3.7.patch", import.meta.url),
  );
  const patchHash = createHash("sha256").update(patch).digest("hex");

  assert.equal(manifest.packageManager, "pnpm@11.21.0");
  assert.match(prettierIgnore, /^pnpm-lock\.yaml$/m);
  assert.match(
    lockfile,
    new RegExp(`"@radix-ui/react-select@2\\.3\\.7": ${patchHash}`),
  );
});
