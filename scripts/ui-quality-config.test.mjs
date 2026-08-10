import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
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
    "scripts/**",
    ".github/workflows/ui.yml",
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

test("runs boundary mutations before the workspace scan without changing ui:check", () => {
  const manifest = JSON.parse(
    readFileSync(new URL("../package.json", import.meta.url), "utf8"),
  );

  assert.equal(
    manifest.scripts["check:boundaries"],
    "node --test scripts/check-frontend-boundaries.test.mjs scripts/ui-quality-config.test.mjs && node scripts/check-frontend-boundaries.mjs",
  );
  assert.equal(
    manifest.scripts["ui:check"],
    "pnpm format:check && pnpm check:boundaries && pnpm lint && pnpm typecheck && pnpm test && pnpm --filter @travel-china/ui build-storybook && pnpm build && pnpm test:visual",
  );
});
