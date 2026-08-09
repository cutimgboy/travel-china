import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { createRequire } from "node:module";
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import { dirname } from "node:path";
import { expect, test } from "vitest";

const require = createRequire(import.meta.url);
const packageDirectory = join(
  dirname(fileURLToPath(import.meta.url)),
  "..",
  "..",
);
const tscPath = require.resolve("typescript/bin/tsc");

test("UI TypeScript config rejects invalid dependency declarations", () => {
  const fixtureDirectory = mkdtempSync(
    join(tmpdir(), "travel-china-ui-tsconfig-"),
  );

  try {
    writeFileSync(
      join(fixtureDirectory, "tsconfig.json"),
      JSON.stringify({
        extends: join(packageDirectory, "tsconfig.json"),
        compilerOptions: { types: [] },
        files: ["broken-dependency.d.ts", "consumer.ts"],
      }),
    );
    writeFileSync(
      join(fixtureDirectory, "broken-dependency.d.ts"),
      "declare module 'broken-dependency' { export const value: MissingDependencyType; }\n",
    );
    writeFileSync(
      join(fixtureDirectory, "consumer.ts"),
      "import { value } from 'broken-dependency'; export { value };\n",
    );

    const result = spawnSync(
      process.execPath,
      [tscPath, "--project", "tsconfig.json"],
      {
        cwd: fixtureDirectory,
        encoding: "utf8",
      },
    );

    expect(result.status, result.stdout + result.stderr).not.toBe(0);
    expect(result.stdout + result.stderr).toContain("MissingDependencyType");
  } finally {
    rmSync(fixtureDirectory, { recursive: true, force: true });
  }
});
