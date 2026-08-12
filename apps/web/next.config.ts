import type { NextConfig } from "next";
import createNextIntlPlugin from "next-intl/plugin";

export function createWebNextConfig(
  environment: Readonly<Record<string, string | undefined>>,
): NextConfig {
  const isPlaywrightVisualRun = environment.PLAYWRIGHT_VISUAL_TEST === "1";

  return {
    ...(isPlaywrightVisualRun ? { devIndicators: false } : {}),
    ...(isPlaywrightVisualRun && environment.PLAYWRIGHT_NEXT_DIST_DIR
      ? { distDir: environment.PLAYWRIGHT_NEXT_DIST_DIR }
      : {}),
    reactStrictMode: true,
    transpilePackages: ["@travel-china/ui", "@travel-china/api-client"],
  };
}

const nextConfig = createWebNextConfig(process.env);

export default createNextIntlPlugin("./lib/i18n/request.ts")(nextConfig);
