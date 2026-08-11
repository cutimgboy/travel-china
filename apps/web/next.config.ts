import type { NextConfig } from "next";
import createNextIntlPlugin from "next-intl/plugin";

const nextConfig: NextConfig = {
  reactStrictMode: true,
  transpilePackages: ["@travel-china/ui", "@travel-china/api-client"],
};

export default createNextIntlPlugin("./lib/i18n/request.ts")(nextConfig);
