### Task 5: 用 Radix Adapter 实现 Select 与 Dialog

**Trace:** `ui-foundation/05-build-select-and-dialog`

**Files:**

- Create: `packages/ui/src/components/select/{select.tsx,select.styles.ts,select.test.tsx,select.stories.tsx,index.ts}`
- Create: `packages/ui/src/components/dialog/{dialog.tsx,dialog.styles.ts,dialog.test.tsx,dialog.stories.tsx,index.ts}`
- Modify: `packages/ui/src/index.ts`

**Interfaces:**

- Consumes: internal Radix Select/Dialog primitives, semantic/density styles, project Button/Input/Field composition.
- Produces: high-level project types `SelectOption`, `SelectGroup`, `SelectProps`, `DialogProps`, plus `Select` and `Dialog`.
- Preserves: no Radix type exports; Select remains single-choice; Dialog owns no confirmation or publishing workflow.

- [ ] **Step 1: Create and validate the trace contract**

After Tasks 3 and 4 are closed, create and validate `.trace/ui-foundation/05-build-select-and-dialog/task.json`, record both trace dependencies, and claim the ticket. Expected validation exit: 0.

- [ ] **Step 2: Write failing Select keyboard and state tests**

Use a high-level data Interface rather than exposing Radix subcomponents:

```tsx
const options = [
  { value: "low", label: "低" },
  { value: "medium", label: "中" },
  { value: "high", label: "高", disabled: true },
];

render(
  <Select
    aria-label="状态"
    options={options}
    placeholder="请选择状态"
    onValueChange={onValueChange}
  />,
);

await user.click(screen.getByRole("combobox", { name: "状态" }));
await user.keyboard("[ArrowDown][Enter]");
expect(onValueChange).toHaveBeenCalledWith("low");
```

Cover default and controlled value, groups, disabled options, placeholder, Escape, focus return, forwarded `id`/required/ARIA from Field, and axe. Run the focused test; expected: missing-module failure.

- [ ] **Step 3: Implement the project-owned Select Interface**

Public types are fixed as:

```ts
export interface SelectOption {
  disabled?: boolean;
  label: React.ReactNode;
  value: string;
}

export interface SelectGroup {
  label?: React.ReactNode;
  options: readonly SelectOption[];
}

export interface SelectProps {
  "aria-describedby"?: string;
  "aria-invalid"?: boolean | "true" | "false";
  "aria-label"?: string;
  className?: string;
  defaultValue?: string;
  disabled?: boolean;
  groups?: readonly SelectGroup[];
  id?: string;
  name?: string;
  onOpenChange?: (open: boolean) => void;
  onValueChange?: (value: string) => void;
  open?: boolean;
  options?: readonly SelectOption[];
  placeholder: React.ReactNode;
  required?: boolean;
  value?: string;
}
```

Require exactly one of `options` or `groups` through a TypeScript union in the exported declaration. Internally render Radix Root, Trigger, Value, Portal, Content, Viewport, Group, Label and Item. The trigger receives Field association props. Item indicators are `aria-hidden`; all user text comes from caller-provided React nodes. Use semantic/density classes and reduced-motion media variants only.

- [ ] **Step 4: Write failing Dialog focus and control tests**

Cover this final high-level API:

```tsx
render(
  <Dialog
    closeLabel="关闭"
    description="修改基础信息"
    title="编辑内容"
    trigger={<Button>打开编辑</Button>}
  >
    <Input aria-label="名称" />
  </Dialog>,
);

await user.click(screen.getByRole("button", { name: "打开编辑" }));
const dialog = screen.getByRole("dialog", { name: "编辑内容" });
expect(dialog).toBeVisible();
expect(dialog).toContainElement(document.activeElement);
await user.keyboard("{Escape}");
expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
expect(screen.getByRole("button", { name: "打开编辑" })).toHaveFocus();
```

Also test controlled open state, default open state, localized close button, optional description, Tab containment, long scrollable content, nested form submission staying in the dialog, overlay pointer dismissal policy and axe. Initial run must fail because Dialog is absent.

- [ ] **Step 5: Implement Dialog while keeping Radix internal**

Use this public contract:

```ts
export interface DialogProps {
  children: React.ReactNode;
  className?: string;
  closeLabel: string;
  defaultOpen?: boolean;
  description?: React.ReactNode;
  footer?: React.ReactNode;
  onOpenChange?: (open: boolean) => void;
  open?: boolean;
  title: React.ReactNode;
  trigger?: React.ReactElement;
}
```

Internally render Radix Root, optional Trigger `asChild`, Portal, Overlay, Content, Title, optional Description and Close. Place the close control after the title region with the provided localized name. Give content an overflow limit using viewport-relative size, preserve native form bubbling, and use Radix focus management without home-grown document listeners. Overlay/content animation must be disabled under `prefers-reduced-motion: reduce`.

- [ ] **Step 6: Add Select and Dialog Stories**

Select Stories cover controlled/uncontrolled, group, disabled item, placeholder, Field invalid association, long English and Thai labels, both densities and keyboard instructions. Dialog Stories cover controlled/uncontrolled, long content, nested form, footer actions, both densities and explicit Escape/Tab behavior. Stories use generic content labels, not Travel China business enums.

- [ ] **Step 7: Verify behavior, a11y and package boundaries**

```bash
pnpm --filter @travel-china/ui test -- select.test.tsx dialog.test.tsx
pnpm --filter @travel-china/ui typecheck
pnpm --filter @travel-china/ui lint
pnpm --filter @travel-china/ui build-storybook
pnpm check:boundaries
```

Expected: all exit 0; tests demonstrate Arrow/Enter/Escape, Tab containment and focus return; only implementation files import `@radix-ui/*`.

- [ ] **Step 8: Perform the manual keyboard check**

Run `pnpm --filter @travel-china/ui storybook`, open the Select and Dialog Stories, and verify without a pointer: Tab reaches trigger, Enter/Space opens, arrows move Select active option, Enter selects, Escape closes, Dialog focus never leaves while open, and focus returns to the trigger. Record the observed browser and result in the trace validation, not in a raw log file.

- [ ] **Step 9: Commit implementation and close the trace**

Commit with trailer `Task-ID: ui-foundation/05-build-select-and-dialog`; generate and Git-validate the result, resolve the ticket, and close with `chore(trace): close ui-foundation/05-build-select-and-dialog`.

---
