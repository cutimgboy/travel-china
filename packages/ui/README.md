# @travel-china/ui

`@travel-china/ui` is the private shared foundation for the Web and Admin
applications. Its public seam is deliberately small: the package root exports
components and types, while the single CSS subpath installs shared styles.

## Consume the package

Import components and public types only from the package root. Do not use a
per-component or `src` deep import; those paths are implementation details.

```tsx
import { Button, type DataTableColumn } from "@travel-china/ui";
```

Import styles once from an application root stylesheet or layout:

```css
@import "@travel-china/ui/styles.css";
```

Web uses the default density without an attribute. Admin enables compact
density once at its root layout:

```tsx
<div data-density="compact">{children}</div>
```

Do not fork a component or add per-control density classes. Density changes
spacing only; it must not change semantics or keyboard behavior.

## Caller responsibilities

- Localize every visible label, placeholder, empty/error/loading message, and
  accessible name in the application. The package owns no product dictionary.
- Keep API calls, URL state, authorization, business validation, and domain
  mappings in application features. Generic components receive already-shaped
  values and callbacks.
- Keep pages Server Components where possible. Importing a presentational UI
  component does not require a page-level client boundary; place interactive
  state at the smallest application feature boundary instead.

## Develop a component

Run Storybook locally with `pnpm --filter @travel-china/ui storybook` and
verify its static build with `pnpm --filter @travel-china/ui build-storybook`.

Add a component only for an approved product need. Create its implementation,
styles, behavior/accessibility test, and Story beside the component; use
semantic tokens, explicitly export the public API from `src/index.ts`, and
cover default/compact density plus long localized content in the Story. The
[approved UI design](../../docs/superpowers/specs/2026-08-09-ui-component-library-design.md)
defines the durable component and boundary rules.

## Manual keyboard checks

- **Select:** From its trigger, use Arrow keys to move, Enter to select, Escape
  to close, and verify focus returns to the trigger without selecting a
  disabled option.
- **Dialog:** Open from a keyboard trigger, confirm initial focus and Tab /
  Shift+Tab containment, close with Escape and the close button, and verify
  focus returns to the trigger.
- **DataTable:** Tab through sortable headers, row selection, row actions and
  pagination; verify Enter activates sortable/actions and Space toggles row
  selection without a duplicate focus outline.
