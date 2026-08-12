export function createPlaywrightWebEnvironment(
  runId: string,
): Record<string, string> {
  return {
    PLAYWRIGHT_VISUAL_TEST: "1",
    PLAYWRIGHT_NEXT_DIST_DIR: `.next/playwright-${runId}`,
    PUBLIC_API_BASE_URL: "http://127.0.0.1:18080",
  };
}
