import coreWebVitals from "eslint-config-next/core-web-vitals";
import nextTypeScript from "eslint-config-next/typescript";

const nextConfig = [
  ...coreWebVitals,
  ...nextTypeScript,
  {
    ignores: [
      "**/.next/**",
      "**/storybook-static/**",
      "**/coverage/**",
      "**/generated/**",
    ],
  },
];

export default nextConfig;
