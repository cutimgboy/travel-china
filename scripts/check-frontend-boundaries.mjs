import assert from "node:assert/strict";
import { existsSync, readFileSync, readdirSync } from "node:fs";
import { join, relative } from "node:path";

const workspacePackages = [
  ["packages/config/package.json", "@travel-china/config"],
  ["apps/web/package.json", "@travel-china/web"],
  ["apps/admin/package.json", "@travel-china/admin"],
];
const appDirectories = [
  ["apps/web", "@travel-china/admin/"],
  ["apps/admin", "@travel-china/web/"],
];
const sourceExtensions = new Set([
  ".cjs",
  ".cts",
  ".js",
  ".jsx",
  ".mjs",
  ".mts",
  ".ts",
  ".tsx",
]);
const ignoredDirectories = new Set([
  ".next",
  "coverage",
  "node_modules",
  "storybook-static",
]);
const importSpecifierPattern =
  /\b(?:import|export)\s+(?:[^"']*?\s+from\s*)?["']([^"']+)["']|\bimport\s*\(\s*["']([^"']+)["']\s*\)|\brequire\s*\(\s*["']([^"']+)["']\s*\)/g;

function requiredFile(path) {
  assert.ok(existsSync(path), `Missing required path: ${path}`);
  return readFileSync(path, "utf8");
}

function collectSourceFiles(directory) {
  const files = [];

  for (const entry of readdirSync(directory, { withFileTypes: true })) {
    const path = join(directory, entry.name);
    if (entry.isDirectory()) {
      if (!ignoredDirectories.has(entry.name)) {
        files.push(...collectSourceFiles(path));
      }
    } else if (
      sourceExtensions.has(entry.name.slice(entry.name.lastIndexOf(".")))
    ) {
      files.push(path);
    }
  }

  return files;
}

function assertNoCrossAppImports(directory, forbiddenImport) {
  for (const path of collectSourceFiles(directory)) {
    const source = readFileSync(path, "utf8");
    const imports = [...source.matchAll(importSpecifierPattern)];
    assert.ok(
      !imports.some(([, staticSpecifier, dynamicSpecifier, requireSpecifier]) =>
        (staticSpecifier ?? dynamicSpecifier ?? requireSpecifier).startsWith(
          forbiddenImport,
        ),
      ),
      `Cross-app import in ${relative(process.cwd(), path)}: ${forbiddenImport}`,
    );
  }
}

for (const [path, expectedName] of workspacePackages) {
  const manifest = JSON.parse(requiredFile(path));
  assert.equal(
    manifest.name,
    expectedName,
    `Unexpected package name in ${path}`,
  );
}

for (const [path] of workspacePackages.slice(1)) {
  const configPath = join(path.replace("package.json", ""), "next.config.ts");
  const config = requiredFile(configPath);
  assert.match(
    config,
    /transpilePackages\s*:\s*\[\s*["']@travel-china\/ui["']\s*\]/,
    `Missing @travel-china/ui transpilation in ${configPath}`,
  );
}

for (const [directory, forbiddenImport] of appDirectories) {
  assertNoCrossAppImports(directory, forbiddenImport);
}

console.log("3 valid workspace packages; no cross-app imports.");
