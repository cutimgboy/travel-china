import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { createRequire } from "node:module";
import { dirname, join } from "node:path";
import test from "node:test";
import { fileURLToPath, pathToFileURL } from "node:url";

const repositoryRoot = dirname(
  fileURLToPath(new URL("../package.json", import.meta.url)),
);
const uiDirectory = join(repositoryRoot, "packages/ui");
const requireFromUi = createRequire(
  pathToFileURL(join(uiDirectory, "package.json")),
);
const postcssEntry = requireFromUi.resolve("@tailwindcss/postcss");
const requireFromPostcss = createRequire(postcssEntry);
const tailwindNodeEntry = requireFromPostcss.resolve("@tailwindcss/node");
const { __unstable__loadDesignSystem: loadDesignSystem } = await import(
  pathToFileURL(tailwindNodeEntry).href
);

async function loadSource(path) {
  return readFile(join(repositoryRoot, path), "utf8");
}

async function compiledUtility(candidate) {
  const stylesheetPath = join(uiDirectory, ".storybook/preview.css");
  const stylesheet = await readFile(stylesheetPath, "utf8");
  const designSystem = await loadDesignSystem(stylesheet, {
    base: dirname(stylesheetPath),
  });
  return designSystem.candidatesToCss([candidate])[0];
}

test("reviewed semantic utilities compile to real CSS", async () => {
  const [webShell, localeSwitcher, admin, select, dialog] = await Promise.all([
    loadSource("apps/web/features/web-shell/web-shell.tsx"),
    loadSource("apps/web/features/web-shell/locale-switcher.tsx"),
    loadSource(
      "apps/admin/features/city-management/city-management-screen.tsx",
    ),
    loadSource("packages/ui/src/components/select/select.styles.ts"),
    loadSource("packages/ui/src/components/dialog/dialog.styles.ts"),
  ]);
  const combined = [webShell, localeSwitcher, admin, select, dialog].join("\n");

  for (const deadUtility of [
    "text-text-primary",
    "text-text-secondary",
    "rounded-container",
    "animate-in",
    "fade-in-0",
  ]) {
    assert.equal(
      combined.includes(deadUtility),
      false,
      `${deadUtility} is referenced but does not compile`,
    );
  }

  assert.match(webShell, /bg-\[var\(--color-surface-raised\)\]/);
  assert.match(webShell, /shadow-\[var\(--shadow-raised\)\]/);
  assert.match(localeSwitcher, /text-\[var\(--color-text-secondary\)\]/);
  assert.match(admin, /\btext-text\b/);
  assert.match(admin, /text-\[var\(--color-text-secondary\)\]/);
  assert.match(select, /rounded-\[var\(--radius-container\)\]/);
  assert.match(dialog, /rounded-\[var\(--radius-container\)\]/);

  const expectedDeclarations = new Map([
    ["text-text", "color: var(--color-text-primary)"],
    [
      "text-[var(--color-text-secondary)]",
      "color: var(--color-text-secondary)",
    ],
    [
      "rounded-[var(--radius-container)]",
      "border-radius: var(--radius-container)",
    ],
  ]);
  for (const [candidate, declaration] of expectedDeclarations) {
    const css = await compiledUtility(candidate);
    assert.ok(css, `${candidate} must compile`);
    assert.match(css, new RegExp(declaration.replace(/[()]/g, "\\$&")));
  }
});
