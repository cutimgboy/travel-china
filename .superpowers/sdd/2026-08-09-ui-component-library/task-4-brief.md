### Task 4: 实现 Input 与 Field

**Trace:** `ui-foundation/04-build-form-primitives`

**Files:**

- Create: `packages/ui/src/components/input/{input.tsx,input.styles.ts,input.test.tsx,input.stories.tsx,index.ts}`
- Create: `packages/ui/src/components/field/{field.tsx,field.styles.ts,field.test.tsx,field.stories.tsx,index.ts}`
- Modify: `packages/ui/src/index.ts`

**Interfaces:**

- Consumes: native input attributes, React `useId`, semantic/density styles, `mergeClasses`.
- Produces: `Input`, `InputProps`, `InputSize`, `Field`, `FieldProps`.
- Preserves: Input owns no validation rule; Field owns no schema, form library, API error parsing or business formatting.

- [ ] **Step 1: Create and validate the trace contract**

Create `.trace/ui-foundation/04-build-form-primitives/task.json`, validate against the current baseline, then claim the ticket. Expected: exit 0.

- [ ] **Step 2: Write failing Input tests**

Test passthrough and state on the actual native element:

```tsx
render(
  <Input
    name="slug"
    type="text"
    inputMode="url"
    autoComplete="off"
    invalid
    prefix={<span aria-hidden>／</span>}
  />,
);

const input = screen.getByRole("textbox");
expect(input).toHaveAttribute("name", "slug");
expect(input).toHaveAttribute("inputmode", "url");
expect(input).toHaveAttribute("aria-invalid", "true");
expect(input).toHaveAttribute("autocomplete", "off");
```

Also cover suffix, `sm/md/lg`, disabled, ref forwarding, caller-provided `aria-describedby`, and decoration not entering the accessible name. Run the focused test; expected: missing-module failure.

- [ ] **Step 3: Implement Input**

Use a wrapper only when a prefix or suffix is present. The public contract is:

```ts
export type InputSize = "sm" | "md" | "lg";

export interface InputProps
  extends Omit<React.InputHTMLAttributes<HTMLInputElement>, "size" | "prefix"> {
  invalid?: boolean;
  inputSize?: InputSize;
  prefix?: React.ReactNode;
  suffix?: React.ReactNode;
}
```

Forward every native field to `<input>`, merge caller ARIA attributes, and set `aria-invalid` only when `invalid` is true or the caller supplied it. Decorations are rendered in `aria-hidden` containers and never replace a label. Use semantic/density classes only.

- [ ] **Step 4: Write failing Field association tests**

Use the final intended API in the first test:

```tsx
render(
  <Field
    label="城市名称"
    description="用于前台展示"
    error="请输入城市名称"
    invalid
    required
  >
    <Input name="name" />
  </Field>,
);

const input = screen.getByRole("textbox", { name: /城市名称/ });
expect(input).toBeRequired();
expect(input).toHaveAccessibleDescription("用于前台展示 请输入城市名称");
expect(input).toHaveAttribute("aria-invalid", "true");
expect(screen.getByRole("alert")).toHaveTextContent("请输入城市名称");
```

Also cover caller-supplied id, description-only, error-only, no description/error, focus by clicking label, stable ids across rerender and axe. Expected initial run: missing-module failure.

- [ ] **Step 5: Implement Field as a deep association Module**

Keep its public Interface independent from Input so a Select can be the control:

```ts
export interface FieldControlProps {
  "aria-describedby"?: string;
  "aria-invalid"?: boolean | "true" | "false";
  id?: string;
  required?: boolean;
}

export interface FieldProps extends React.HTMLAttributes<HTMLDivElement> {
  children: React.ReactElement<FieldControlProps>;
  description?: React.ReactNode;
  error?: React.ReactNode;
  invalid?: boolean;
  label: React.ReactNode;
  required?: boolean;
}
```

`Field` declares `use client`, generates one `useId`, preserves an existing child id, clones exactly one control with merged `id`, `required`, `aria-invalid` and `aria-describedby`, and renders the matching label/description/error elements. The error uses `role="alert"`; required adds both native required state and localized-neutral visual `aria-hidden` marker. Joining description ids must preserve any caller-provided `aria-describedby` tokens.

- [ ] **Step 6: Add Input and Field Stories**

Cover raw Input sizes/decorations/disabled/invalid and composed Field normal/required/description/error states. Include long English text and Thai control text, both densities, and explicit keyboard/focus notes. No Story imports React Hook Form or an application dictionary.

- [ ] **Step 7: Verify form semantics and public exports**

```bash
pnpm --filter @travel-china/ui test -- input.test.tsx field.test.tsx
pnpm --filter @travel-china/ui typecheck
pnpm --filter @travel-china/ui lint
pnpm --filter @travel-china/ui build-storybook
```

Expected: all exit 0; label, description, error, required and focus associations pass in jsdom and axe has no violations.

- [ ] **Step 8: Commit implementation and close the trace**

Commit with trailer `Task-ID: ui-foundation/04-build-form-primitives`; produce and validate the result, resolve the ticket, and close with `chore(trace): close ui-foundation/04-build-form-primitives`.

---
