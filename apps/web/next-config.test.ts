import { describe, expect, it } from "vitest";

import { createWebNextConfig } from "./next.config";
import { createPlaywrightWebEnvironment } from "./playwright-environment";

describe("createWebNextConfig", () => {
  it("disables dev indicators only for Playwright visual runs", () => {
    expect(
      createWebNextConfig({
        PLAYWRIGHT_VISUAL_TEST: "1",
        PLAYWRIGHT_NEXT_DIST_DIR: ".next/playwright-run-a",
      }).devIndicators,
    ).toBe(false);
    expect(createWebNextConfig({}).devIndicators).toBeUndefined();
  });

  it("isolates persistent Next data per Playwright invocation", () => {
    const firstRun = createWebNextConfig({
      PLAYWRIGHT_VISUAL_TEST: "1",
      PLAYWRIGHT_NEXT_DIST_DIR: ".next/playwright-run-a",
    });
    const secondRun = createWebNextConfig({
      PLAYWRIGHT_VISUAL_TEST: "1",
      PLAYWRIGHT_NEXT_DIST_DIR: ".next/playwright-run-b",
    });

    expect(firstRun.distDir).toBe(".next/playwright-run-a");
    expect(secondRun.distDir).toBe(".next/playwright-run-b");
    expect(firstRun.distDir).not.toBe(secondRun.distDir);
    expect(createWebNextConfig({}).distDir).toBeUndefined();
  });

  it("gives each Playwright invocation a dedicated Web cache directory", () => {
    const firstRun = createPlaywrightWebEnvironment(
      "11111111-1111-4111-8111-111111111111",
    );
    const secondRun = createPlaywrightWebEnvironment(
      "22222222-2222-4222-8222-222222222222",
    );

    expect(firstRun).toMatchObject({
      PLAYWRIGHT_VISUAL_TEST: "1",
      PUBLIC_API_BASE_URL: "http://127.0.0.1:18080",
    });
    expect(firstRun.PLAYWRIGHT_NEXT_DIST_DIR).toBe(
      ".next/playwright-11111111-1111-4111-8111-111111111111",
    );
    expect(secondRun.PLAYWRIGHT_NEXT_DIST_DIR).toBe(
      ".next/playwright-22222222-2222-4222-8222-222222222222",
    );
    expect(firstRun.PLAYWRIGHT_NEXT_DIST_DIR).not.toBe(
      secondRun.PLAYWRIGHT_NEXT_DIST_DIR,
    );
    expect(createWebNextConfig(firstRun).distDir).toBe(
      firstRun.PLAYWRIGHT_NEXT_DIST_DIR,
    );
  });
});
