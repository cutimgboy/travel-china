### Task 1: 初始化 pnpm/Turbo 与两个 Next.js 应用

**Trace:** `ui-foundation/01-bootstrap-frontend-workspace`

**Files:**

- Create: `package.json`, `pnpm-workspace.yaml`, `pnpm-lock.yaml`, `turbo.json`, `tsconfig.json`
- Create: `eslint.config.mjs`, `prettier.config.mjs`, `.gitignore`, `Makefile`
- Create: `scripts/check-frontend-boundaries.mjs`
- Create: `packages/config/package.json`, `packages/config/eslint/base.mjs`, `packages/config/eslint/next.mjs`
- Create: `packages/config/typescript/base.json`, `packages/config/typescript/nextjs.json`, `packages/config/typescript/react-library.json`
- Create: `apps/web/{package.json,tsconfig.json,eslint.config.mjs,next.config.ts,next-env.d.ts,postcss.config.mjs}`
- Create: `apps/web/app/{layout.tsx,page.tsx,globals.css}`
- Create: `apps/admin/{package.json,tsconfig.json,eslint.config.mjs,next.config.ts,next-env.d.ts,postcss.config.mjs}`
- Create: `apps/admin/app/{layout.tsx,page.tsx,globals.css}`
- Delete: `packages/config/.gitkeep`
- Delete: `scripts/.gitkeep`

**Interfaces:**

- Consumes: project bootstrap frontend architecture and current stable package registry releases.
- Produces: root commands `pnpm build`, `pnpm lint`, `pnpm typecheck`, `pnpm test`; package names `@travel-china/web`, `@travel-china/admin`, `@travel-china/config`.
- Preserves: Web/Admin are independent deployables; no application imports the other application.

- [ ] **Step 1: Create and validate the trace contract**

Read the ticket, trace schemas and workflow. Record the actual 40-character `git rev-parse HEAD` result in `.trace/ui-foundation/01-bootstrap-frontend-workspace/task.json`; map the ticket acceptance statements to stable `REQ-*`, `AC-*` and `STEP-*` IDs. Validate:

```bash
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py \
  .trace/ui-foundation/01-bootstrap-frontend-workspace --repo-root .
```

Expected: exit 0. Then set the ticket to `claimed` and task to `in-progress` according to the trace workflow.

- [ ] **Step 2: Write the failing workspace boundary check**

Create `scripts/check-frontend-boundaries.mjs` with Node assertions that load the three workspace `package.json` files, assert their fixed names, assert both Next configs contain `@travel-china/ui` in `transpilePackages`, and recursively reject imports beginning with `@travel-china/web/` from Admin or `@travel-china/admin/` from Web.

Run:

```bash
node scripts/check-frontend-boundaries.mjs
```

Expected: non-zero because the package manifests and Next configs do not exist yet. The error must name the first missing path.

- [ ] **Step 3: Add the root workspace contract**

Create the root `package.json` with this script Interface before installing exact dependencies:

```json
{
  "name": "travel-china",
  "private": true,
  "packageManager": "pnpm@11.21.0",
  "engines": { "node": ">=22.0.0" },
  "scripts": {
    "build": "turbo run build",
    "dev": "turbo run dev",
    "format": "prettier --write .",
    "format:check": "prettier --check .",
    "lint": "turbo run lint",
    "test": "turbo run test",
    "typecheck": "turbo run typecheck",
    "check:boundaries": "node scripts/check-frontend-boundaries.mjs"
  }
}
```

Create `pnpm-workspace.yaml` with `apps/*` and `packages/*`. Create `turbo.json` with `build` depending on `^build`, cache outputs `.next/**`, `dist/**` and `storybook-static/**`, and with `lint`, `typecheck`, `test` depending on their upstream equivalents. Mark `dev` persistent and uncached.

Install the root toolchain without floating ranges:

```bash
pnpm add -Dw --save-exact turbo typescript eslint prettier prettier-plugin-tailwindcss
```

Expected: `package.json` contains exact versions and `pnpm-lock.yaml` is created.

- [ ] **Step 4: Add shared TypeScript and ESLint configuration**

Create `@travel-china/config` with explicit exports:

```json
{
  "name": "@travel-china/config",
  "private": true,
  "type": "module",
  "exports": {
    "./eslint/base": "./eslint/base.mjs",
    "./eslint/next": "./eslint/next.mjs",
    "./typescript/base.json": "./typescript/base.json",
    "./typescript/nextjs.json": "./typescript/nextjs.json",
    "./typescript/react-library.json": "./typescript/react-library.json"
  }
}
```

Use strict TypeScript settings in `base.json`: `strict`, `noUncheckedIndexedAccess`, `exactOptionalPropertyTypes`, `noImplicitOverride`, `useUnknownInCatchVariables`, `moduleResolution: "Bundler"`, `verbatimModuleSyntax`, `isolatedModules`, `resolveJsonModule`, `skipLibCheck: false`. `nextjs.json` adds DOM libs, `jsx: "preserve"`, `noEmit`, `incremental` and the Next plugin. `react-library.json` uses `jsx: "react-jsx"`, DOM libs and `noEmit`.

Install `eslint-config-next` exactly into the config package:

```bash
pnpm --filter @travel-china/config add --save-exact eslint-config-next typescript-eslint
```

Export a flat `nextConfig` from `eslint/next.mjs` by composing `eslint-config-next/core-web-vitals` and `eslint-config-next/typescript`; add ignores for `.next`, `storybook-static` and generated files. The root `eslint.config.mjs` re-exports the shared base configuration.

- [ ] **Step 5: Add minimal Web and Admin applications**

Create both package manifests with `dev`, `build`, `lint`, `typecheck`, and a no-tests-success command `vitest run --passWithNoTests`. Web runs port 3000; Admin runs port 3001. Install exact runtime and build dependencies:

```bash
pnpm --filter @travel-china/web add --save-exact next react react-dom
pnpm --filter @travel-china/web add -D --save-exact '@travel-china/config@workspace:*' @types/node @types/react @types/react-dom tailwindcss @tailwindcss/postcss vitest
pnpm --filter @travel-china/admin add --save-exact next react react-dom
pnpm --filter @travel-china/admin add -D --save-exact '@travel-china/config@workspace:*' @types/node @types/react @types/react-dom tailwindcss @tailwindcss/postcss vitest
```

Both `next.config.ts` files must export:

```ts
import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  reactStrictMode: true,
  transpilePackages: ["@travel-china/ui"],
};

export default nextConfig;
```

Both PostCSS configs use only `@tailwindcss/postcss`. Each app `eslint.config.mjs` exports `nextConfig` from `@travel-china/config/eslint/next`. Each root layout imports `./globals.css`, declares `lang="zh-CN"`, and renders its own plain product name. `app/page.tsx` remains a Server Component and contains no UI-library import yet. `.gitignore` excludes `node_modules`, `.turbo`, `.next`, `storybook-static`, `coverage`, `playwright-report`, `test-results` and local environment files while preserving `.env.example`.

- [ ] **Step 6: Run the workspace checks and build both consumers**

```bash
pnpm check:boundaries
pnpm format
pnpm lint
pnpm typecheck
pnpm --filter @travel-china/web build
pnpm --filter @travel-china/admin build
```

Expected: every command exits 0; boundary output reports three valid workspace packages and no cross-app imports.

- [ ] **Step 7: Commit implementation and close the trace**

Commit all Task 1 implementation files, human status update and `task.json` with:

```text
Task-ID: ui-foundation/01-bootstrap-frontend-workspace
```

Create `result.json` from actual files, commits and fresh validation output; resolve the ticket; run:

```bash
python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py \
  .trace/ui-foundation/01-bootstrap-frontend-workspace --repo-root . --check-git
```

Then commit only the closing record/status as:

```text
chore(trace): close ui-foundation/01-bootstrap-frontend-workspace
```

---
