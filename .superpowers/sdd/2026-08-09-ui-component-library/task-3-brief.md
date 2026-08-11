### Task 3: 实现 Button、Card 与 Badge

**Trace:** `ui-foundation/03-build-presentational-primitives`

**Files:**

- Create: `packages/ui/src/components/button/{button.tsx,button.styles.ts,button.test.tsx,button.stories.tsx,index.ts}`
- Create: `packages/ui/src/components/card/{card.tsx,card.styles.ts,card.test.tsx,card.stories.tsx,index.ts}`
- Create: `packages/ui/src/components/badge/{badge.tsx,badge.styles.ts,badge.test.tsx,badge.stories.tsx,index.ts}`
- Modify: `packages/ui/src/index.ts`

**Interfaces:**

- Consumes: semantic/density Tailwind utilities, Radix Slot, `mergeClasses`, native button and div attributes.
- Produces: `Button`, `ButtonProps`, `Card`, `CardHeader`, `CardContent`, `CardFooter`, `Badge`, `BadgeProps`.
- Preserves: no city/statistics/publishing variants; Card is structural and non-interactive by default.

- [ ] **Step 1: Create and validate the trace contract**

Create and validate `.trace/ui-foundation/03-build-presentational-primitives/task.json` against the claimed ticket and current baseline. Expected: exit 0 before component files change.

- [ ] **Step 2: Write failing Button behavior and a11y tests**

Cover these observable behaviors:

```tsx
it("keeps native submit behavior", async () => {
  const onSubmit = vi.fn((event: FormEvent) => event.preventDefault());
  render(<form onSubmit={onSubmit}><Button type="submit">保存</Button></form>);
  await user.click(screen.getByRole("button", { name: "保存" }));
  expect(onSubmit).toHaveBeenCalledOnce();
});

it("blocks repeat activation while loading", async () => {
  const onClick = vi.fn();
  render(<Button loading onClick={onClick}>保存</Button>);
  const button = screen.getByRole("button", { name: "保存" });
  expect(button).toHaveAttribute("aria-busy", "true");
  await user.click(button);
  expect(onClick).not.toHaveBeenCalled();
});

it("requires an accessible name for icon-only usage", async () => {
  const { container } = render(<Button size="icon" aria-label="关闭"><span aria-hidden>×</span></Button>);
  expect(screen.getByRole("button", { name: "关闭" })).toBeVisible();
  await expectNoA11yViolations(container);
});
```

Also cover `primary`, `secondary`, `outline`, `ghost`, `destructive`, sizes, disabled, ref forwarding, custom class merging and `asChild` link semantics.

Run `pnpm --filter @travel-china/ui test -- button.test.tsx`. Expected: missing-module failure.

- [ ] **Step 3: Implement the Button public contract and minimal styles**

Use the following project-owned public types; do not export CVA or Radix types. The discriminated union prevents callers from putting native disabled/type semantics on a slotted link:

```ts
export type ButtonVariant =
  | "primary"
  | "secondary"
  | "outline"
  | "ghost"
  | "destructive";

export type ButtonSize = "sm" | "md" | "lg" | "icon";

interface ButtonVisualProps {
  disabled?: boolean;
  loading?: boolean;
  size?: ButtonSize;
  variant?: ButtonVariant;
}

type NativeButtonProps = ButtonVisualProps &
  React.ButtonHTMLAttributes<HTMLButtonElement> & {
    asChild?: false;
  };

type SlottedButtonProps = Omit<
  React.HTMLAttributes<HTMLElement>,
  "children"
> &
  Omit<ButtonVisualProps, "disabled"> & {
    asChild: true;
    children: React.ReactElement;
    disabled?: never;
  };

export type ButtonProps = NativeButtonProps | SlottedButtonProps;
```

Implement a `forwardRef` component. For native buttons, pass `disabled={disabled || loading}`. For a slotted child, set `aria-disabled` and intercept activation while disabled/loading rather than passing an invalid native `disabled` attribute. Always retain visible children so the accessible name does not disappear during loading; add an `aria-hidden` spinner and `aria-busy`.

All variant class strings must be complete static strings in `button.styles.ts`. Heights/padding use density variables; colors/radius/focus use semantic aliases. Never interpolate class fragments from props.

- [ ] **Step 4: Write failing Card and Badge tests**

Card tests assert structural composition, custom element attributes and the absence of implicit `role="button"`/`tabIndex`. Badge tests cover all six variants, visible text and axe:

```tsx
render(<Badge variant="success">已发布</Badge>);
expect(screen.getByText("已发布")).toHaveAttribute("data-variant", "success");
```

Run `pnpm --filter @travel-china/ui test -- card.test.tsx badge.test.tsx`. Expected: missing-module failures.

- [ ] **Step 5: Implement Card and Badge**

Card exports four ref-forwarding structural elements whose default tags are `div` and whose styles use surface, border, container-radius and shadow semantic tokens. No Card prop adds click behavior.

Badge uses this public contract:

```ts
export type BadgeVariant =
  | "neutral"
  | "info"
  | "success"
  | "warning"
  | "danger"
  | "brand";

export interface BadgeProps extends React.HTMLAttributes<HTMLSpanElement> {
  variant?: BadgeVariant;
}
```

Each variant maps to a full static semantic class string. Do not embed a business label or status dictionary.

- [ ] **Step 6: Add complete component Stories**

Button Stories: all variants/sizes, loading, disabled, icon-only, `asChild`, long Chinese and English labels, default and compact globals. Card Stories: header/content/footer composition and a real anchor inside the content. Badge Stories: six variants with text, Chinese/English/Russian fixtures and compact density. Add keyboard usage notes in Story descriptions.

- [ ] **Step 7: Verify exports, behavior and Storybook**

```bash
pnpm --filter @travel-china/ui test -- button.test.tsx card.test.tsx badge.test.tsx
pnpm --filter @travel-china/ui typecheck
pnpm --filter @travel-china/ui lint
pnpm --filter @travel-china/ui build-storybook
pnpm check:boundaries
```

Expected: all exit 0; `src/index.ts` explicitly re-exports only project symbols from each component `index.ts`.

- [ ] **Step 8: Commit implementation and close the trace**

Commit with trailer `Task-ID: ui-foundation/03-build-presentational-primitives`. Generate and Git-validate the result, resolve the ticket, and close with `chore(trace): close ui-foundation/03-build-presentational-primitives`.

---
