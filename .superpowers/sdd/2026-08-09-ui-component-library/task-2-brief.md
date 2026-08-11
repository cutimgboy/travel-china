### Task 2: 建立 `@travel-china/ui` Harness 与设计令牌

**Trace:** `ui-foundation/02-build-ui-harness-and-tokens`

**Files:**

- Create: `packages/ui/package.json`, `packages/ui/tsconfig.json`, `packages/ui/vitest.config.ts`
- Create: `packages/ui/.storybook/{main.ts,preview.ts,preview.css}`
- Create: `packages/ui/src/{index.ts,styles.css,foundation.stories.tsx}`
- Create: `packages/ui/src/internal/{merge-classes.ts,merge-classes.test.ts,compose-refs.ts,compose-refs.test.ts}`
- Create: `packages/ui/src/styles/{primitive.css,semantic.css,density.css,globals.css,tokens.test.ts}`
- Create: `packages/ui/src/test/{setup.ts,a11y.ts}`
- Modify: `apps/web/package.json`, `apps/web/app/globals.css`
- Modify: `apps/admin/package.json`, `apps/admin/app/globals.css`
- Modify: `tsconfig.json`
- Delete: `packages/ui/.gitkeep`

**Interfaces:**

- Consumes: Tailwind v4 CSS processor, shared React library TypeScript config, design anchors `#C41E3A` and decorative `#D4AF37`.
- Produces: `@travel-china/ui`, `@travel-china/ui/styles.css`, `mergeClasses`, `composeRefs`, Storybook and Vitest commands.
- Preserves: primitive tokens are private visual material; components and Tailwind utilities consume semantic/density tokens only.

- [ ] **Step 1: Create and validate the trace contract**

Create `.trace/ui-foundation/02-build-ui-harness-and-tokens/task.json` from the ticket using the current HEAD as baseline, validate it, then claim the ticket. Expected validation exit: 0.

- [ ] **Step 2: Write failing utility and token contract tests**

Write these tests before their implementations:

```ts
// merge-classes.test.ts
expect(mergeClasses("px-2", false && "hidden", "px-4")).toBe("px-4");

// compose-refs.test.ts
expect(objectRef.current).toBe(node);
expect(callbackRef).toHaveBeenCalledWith(node);

// tokens.test.ts
expect(semanticCss).toContain("--color-action-primary:");
expect(densityCss).toContain('[data-density="compact"]');
expect(densityCss).not.toMatch(/--color-|--radius-|--shadow-/);
expect(componentSources).not.toMatch(/#[0-9a-f]{3,8}|var\(--palette-/i);
expect(contrast("--color-action-primary", "--color-on-action-primary")).toBeGreaterThanOrEqual(4.5);
expect(contrast("--color-status-danger", "--color-on-status-danger")).toBeGreaterThanOrEqual(4.5);
```

Run:

```bash
pnpm --filter @travel-china/ui test
```

Expected: non-zero because the package, utilities and token files do not yet exist.

- [ ] **Step 3: Create the private UI package and exact dependency set**

Use this package export and script contract:

```json
{
  "name": "@travel-china/ui",
  "private": true,
  "type": "module",
  "exports": {
    ".": "./src/index.ts",
    "./styles.css": "./src/styles.css"
  },
  "scripts": {
    "build": "tsc --noEmit",
    "build-storybook": "storybook build",
    "lint": "eslint .",
    "storybook": "storybook dev -p 6006",
    "test": "vitest run",
    "test:watch": "vitest",
    "typecheck": "tsc --noEmit"
  },
  "peerDependencies": {
    "react": ">=19",
    "react-dom": ">=19"
  }
}
```

Install exact internal runtime and test dependencies:

```bash
pnpm --filter @travel-china/ui add --save-exact @radix-ui/react-dialog @radix-ui/react-select @radix-ui/react-slot @tanstack/react-table class-variance-authority clsx tailwind-merge
pnpm --filter @travel-china/ui add -D --save-exact '@travel-china/config@workspace:*' react react-dom @types/react @types/react-dom vitest jsdom @vitejs/plugin-react @testing-library/react @testing-library/user-event @testing-library/jest-dom axe-core storybook @storybook/nextjs-vite @storybook/addon-a11y @storybook/addon-docs tailwindcss
pnpm --filter @travel-china/web add --save-exact '@travel-china/ui@workspace:*'
pnpm --filter @travel-china/admin add --save-exact '@travel-china/ui@workspace:*'
```

- [ ] **Step 4: Implement the test Harness and internal helpers**

Configure Vitest with React plugin, `environment: "jsdom"`, `setupFiles: ["./src/test/setup.ts"]`, CSS enabled, and test globs under `src/**/*.test.{ts,tsx}`. Setup imports `@testing-library/jest-dom/vitest`, calls Testing Library cleanup after every test, and provides deterministic `matchMedia`, `ResizeObserver`, `PointerEvent`, and pointer-capture shims required by Radix.

Extend the root `tsconfig.json` project references with `packages/ui` so editor and explicit project builds see the new package.

Implement `mergeClasses` exactly as the stable composition of `clsx` and `tailwind-merge`:

```ts
export function mergeClasses(...inputs: ClassValue[]): string {
  return twMerge(clsx(inputs));
}
```

Implement `composeRefs<T>` so callback refs and mutable object refs receive the same value and receive `null` during cleanup. Add `expectNoA11yViolations(container)` using `axe.run(container)` and an assertion over `results.violations`.

- [ ] **Step 5: Implement token layers and the Tailwind semantic bridge**

Create primitive scales for neutral, brand, success, warning, danger and information colors; 4px spacing; type; radius; border; shadow; z-index; and motion. The brand action anchor is exactly `#C41E3A`; `#D4AF37` remains decorative and must not map to body text, link, action, focus or sole status tokens. Map the scales in `semantic.css` to the approved surface, text, border, action, status, focus, radius and shadow names. In `tokens.test.ts`, parse and recursively resolve custom properties, calculate WCAG relative luminance, and assert every foreground/background action and status pair is at least 4.5:1 plus every focus/border indicator pair is at least 3:1.

The density public contract is fixed:

```css
:root {
  --control-height-sm: 2rem;
  --control-height-md: 2.5rem;
  --control-height-lg: 3rem;
  --control-padding-x-sm: 0.75rem;
  --control-padding-x-md: 1rem;
  --control-padding-x-lg: 1.25rem;
  --table-row-height: 3rem;
  --density-gap: 1rem;
}

[data-density="compact"] {
  --control-height-sm: 1.75rem;
  --control-height-md: 2rem;
  --control-height-lg: 2.5rem;
  --control-padding-x-sm: 0.5rem;
  --control-padding-x-md: 0.75rem;
  --control-padding-x-lg: 1rem;
  --table-row-height: 2.5rem;
  --density-gap: 0.75rem;
}
```

`styles.css` imports the four layers and declares `@theme inline` aliases such as `--color-surface`, `--color-text`, `--color-border`, `--color-action-primary`, `--color-danger`, `--radius-control` and `--shadow-overlay`. No component may consume `--palette-*`.

- [ ] **Step 6: Wire Tailwind source detection and Storybook**

In each app `globals.css`, use this portable structure with the app-relative source path adjusted only where necessary:

```css
@import "tailwindcss" source("..");
@import "@travel-china/ui/styles.css";
@source "../../../packages/ui/src";
```

Storybook `.storybook/preview.css` imports Tailwind with `source("../src")` and then `../src/styles.css`. `main.ts` uses `@storybook/nextjs-vite`, discovers `../src/**/*.stories.@(ts|tsx)`, and enables docs and a11y addons. `preview.ts` imports the CSS, exposes `density` global values `default`/`compact`, and wraps every story in a `div` whose `data-density` is set only for compact.

Add `foundation.stories.tsx` showing semantic colors, control heights and both density scopes without importing application code.

- [ ] **Step 7: Verify Harness, styles and both consumers**

```bash
pnpm --filter @travel-china/ui test
pnpm --filter @travel-china/ui typecheck
pnpm --filter @travel-china/ui build-storybook
pnpm --filter @travel-china/web build
pnpm --filter @travel-china/admin build
pnpm check:boundaries
```

Expected: all commands exit 0; token tests prove compact changes density only and component source contains no hex or primitive-token consumption.

- [ ] **Step 8: Commit implementation and close the trace**

Commit with trailer `Task-ID: ui-foundation/02-build-ui-harness-and-tokens`. Build `result.json` from fresh evidence, resolve the ticket, pass Git-aware trace validation, then create `chore(trace): close ui-foundation/02-build-ui-harness-and-tokens`.

---
