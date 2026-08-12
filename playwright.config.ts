import { defineConfig, devices } from "@playwright/test";
import { randomUUID } from "node:crypto";
import { existsSync } from "node:fs";
import { homedir } from "node:os";
import { join } from "node:path";

import { createPlaywrightWebEnvironment } from "./apps/web/playwright-environment";

const adminTestSession = "travel-china-admin-playwright-session-v1";
const fixtureCityId = "60000000-0000-5000-8000-000000000001";
const fixtureAttractionTypeId = "1f000000-0000-5000-8000-000000000001";
process.env.TRAVEL_CHINA_ADMIN_TEST_SESSION = adminTestSession;
process.env.TRAVEL_CHINA_POI_SMOKE_CITY_ID = fixtureCityId;
process.env.TRAVEL_CHINA_POI_SMOKE_TYPE_ID = fixtureAttractionTypeId;

const fixtureEnvironment: Record<string, string> = {};
const webEnvironment = createPlaywrightWebEnvironment(randomUUID());
const adminEnvironment = {
  TRAVEL_CHINA_API_ORIGIN: "http://127.0.0.1:18083",
};
const colimaSocket = join(homedir(), ".colima/default/docker.sock");
if (!process.env.DOCKER_HOST && existsSync(colimaSocket)) {
  fixtureEnvironment.DOCKER_HOST = `unix://${colimaSocket}`;
  fixtureEnvironment.TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE =
    "/var/run/docker.sock";
}

export default defineConfig({
  testDir: "./apps",
  testMatch: "**/tests/**/*.spec.ts",
  fullyParallel: false,
  workers: 1,
  retries: process.env.CI ? 1 : 0,
  snapshotPathTemplate: "{testDir}/{testFilePath}-snapshots/{arg}{ext}",
  reporter: [["html", { open: "never" }]],
  expect: {
    toHaveScreenshot: {
      caret: "initial",
      maxDiffPixelRatio: 0.015,
    },
  },
  projects: [
    {
      name: "chromium-desktop",
      use: {
        ...devices["Desktop Chrome"],
        viewport: { width: 1440, height: 900 },
        locale: "zh-CN",
        timezoneId: "Asia/Shanghai",
        reducedMotion: "reduce",
        colorScheme: "light",
        trace: "on-first-retry",
        screenshot: "only-on-failure",
      },
    },
  ],
  webServer: [
    {
      command: "cd backend && go run ./cmd/web-poi-test-fixture",
      env: fixtureEnvironment,
      url: "http://127.0.0.1:18081/healthz",
      reuseExistingServer: false,
      timeout: 300_000,
    },
    {
      command: "pnpm --filter @travel-china/web dev --hostname 127.0.0.1",
      env: webEnvironment,
      url: "http://127.0.0.1:3000/zh-CN/pois",
      reuseExistingServer: false,
      timeout: 120_000,
    },
    {
      command: "pnpm --filter @travel-china/admin dev --hostname 127.0.0.1",
      env: adminEnvironment,
      url: "http://127.0.0.1:3001/admin/cities",
      reuseExistingServer: !process.env.CI,
      timeout: 120_000,
    },
  ],
});
