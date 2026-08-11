import type { NextConfig } from "next";
import { PHASE_PRODUCTION_SERVER } from "next/constants";

import { configuredPoiApiOrigin } from "./lib/api/poi-api-proxy";

export default function nextConfig(phase: string): NextConfig {
  const poiApiOrigin = configuredPoiApiOrigin(
    process.env,
    phase === PHASE_PRODUCTION_SERVER,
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
