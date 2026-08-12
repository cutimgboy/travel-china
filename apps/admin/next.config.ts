import type { NextConfig } from "next";
import {
  PHASE_PRODUCTION_BUILD,
  PHASE_PRODUCTION_SERVER,
} from "next/constants";

import { configuredPoiApiOrigin } from "./lib/api/poi-api-proxy";

export function requiresPoiApiOrigin(phase: string): boolean {
  return phase === PHASE_PRODUCTION_BUILD || phase === PHASE_PRODUCTION_SERVER;
}

export default function nextConfig(phase: string): NextConfig {
  const poiApiOrigin = configuredPoiApiOrigin(
    process.env,
    requiresPoiApiOrigin(phase),
  );
  return {
    reactStrictMode: true,
    transpilePackages: ["@travel-china/ui"],
    ...(poiApiOrigin === undefined
      ? {}
      : {
          async rewrites() {
            return [
              {
                destination: `${poiApiOrigin}/api/:path*`,
                source: "/api/:path*",
              },
            ];
          },
        }),
  };
}
