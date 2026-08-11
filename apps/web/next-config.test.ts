import { describe, expect, it } from "vitest";

import { createWebNextConfig } from "./next.config";

describe("createWebNextConfig", () => {
  it("disables dev indicators only for Playwright visual runs", () => {
    expect(
      createWebNextConfig({ PLAYWRIGHT_VISUAL_TEST: "1" }).devIndicators,
    ).toBe(false);
    expect(createWebNextConfig({}).devIndicators).toBeUndefined();
  });
});
