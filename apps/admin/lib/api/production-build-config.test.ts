import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { join } from "node:path";

import { describe, expect, it } from "vitest";

const appRoot = process.cwd();
const nextCLI = join(appRoot, "node_modules/next/dist/bin/next");

function buildEnvironment(origin?: string): NodeJS.ProcessEnv {
  const environment = { ...process.env };
  delete environment.TRAVEL_CHINA_API_ORIGIN;
  if (origin !== undefined) environment.TRAVEL_CHINA_API_ORIGIN = origin;
  return environment;
}

describe.sequential("Admin production build configuration", () => {
  it("emits the same-origin API rewrite into a real production build", () => {
    const origin = "https://api.travel-china.example";
    execFileSync(process.execPath, [nextCLI, "build"], {
      cwd: appRoot,
      encoding: "utf8",
      env: buildEnvironment(origin),
      stdio: "pipe",
    });

    const manifest = JSON.parse(
      readFileSync(`${appRoot}/.next/routes-manifest.json`, "utf8"),
    ) as {
      rewrites: {
        afterFiles: Array<{ destination: string; source: string }>;
        beforeFiles: Array<{ destination: string; source: string }>;
        fallback: Array<{ destination: string; source: string }>;
      };
    };
    const rewrites = [
      ...manifest.rewrites.beforeFiles,
      ...manifest.rewrites.afterFiles,
      ...manifest.rewrites.fallback,
    ];
    expect(rewrites).toEqual(
      expect.arrayContaining([
        expect.objectContaining({
          destination: `${origin}/api/:path*`,
          source: "/api/:path*",
        }),
      ]),
    );
  }, 120_000);

  it("rejects a real production build without an API origin", () => {
    expect(() =>
      execFileSync(process.execPath, [nextCLI, "build"], {
        cwd: appRoot,
        encoding: "utf8",
        env: buildEnvironment(),
        stdio: "pipe",
      }),
    ).toThrow();
  }, 30_000);
});
