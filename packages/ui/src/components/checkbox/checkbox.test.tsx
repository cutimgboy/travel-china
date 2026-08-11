import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createRef, useState } from "react";
import { describe, expect, it } from "vitest";

import {
  Checkbox,
  Tabs,
  TabsList,
  TabsPanel,
  TabsTrigger,
  Textarea,
} from "../../index";
import { expectNoA11yViolations } from "../../test/a11y";

function ControlledCheckbox() {
  const [checked, setChecked] = useState(true);

  return (
    <Checkbox
      aria-label="提供停车位"
      checked={checked}
      onCheckedChange={setChecked}
    />
  );
}

function ControlledIndeterminateCheckbox() {
  const [checked, setChecked] = useState(false);

  return (
    <Checkbox
      aria-label="部分选择后保持中间态"
      checked={checked}
      indeterminate
      onCheckedChange={setChecked}
    />
  );
}

describe("Checkbox", () => {
  it("renders its controlled checked state and reports changes", async () => {
    const user = userEvent.setup();
    render(<ControlledCheckbox />);

    const checkbox = screen.getByRole("checkbox", { name: "提供停车位" });
    expect(checkbox).toBeChecked();
    await user.click(checkbox);
    expect(checkbox).not.toBeChecked();
  });

  it("forwards its native input ref and preserves disabled and indeterminate states", () => {
    const ref = createRef<HTMLInputElement>();
    render(
      <>
        <Checkbox
          aria-label="部分选择"
          checked={false}
          indeterminate
          ref={ref}
        />
        <Checkbox aria-label="不可编辑" checked={false} disabled />
      </>,
    );

    expect(ref.current).toBe(
      screen.getByRole("checkbox", { name: "部分选择" }),
    );
    expect(ref.current?.indeterminate).toBe(true);
    expect(screen.getByRole("checkbox", { name: "不可编辑" })).toBeDisabled();
  });

  it("restores a controlled indeterminate state after a checked-state change", async () => {
    const user = userEvent.setup();
    render(<ControlledIndeterminateCheckbox />);

    const checkbox = screen.getByRole("checkbox", {
      name: "部分选择后保持中间态",
    });
    expect((checkbox as HTMLInputElement).indeterminate).toBe(true);

    await user.click(checkbox);

    expect(checkbox).toBeChecked();
    expect((checkbox as HTMLInputElement).indeterminate).toBe(true);
  });

  it("uses a visible focus treatment and is accessible in a combined form", async () => {
    const { container } = render(
      <form aria-label="内容表单">
        <Tabs onValueChange={() => undefined} value="basic">
          <TabsList aria-label="表单区域">
            <TabsTrigger value="basic">基础信息</TabsTrigger>
          </TabsList>
          <TabsPanel value="basic">
            <Textarea aria-label="简介" value="草稿" readOnly />
            <Checkbox
              aria-label="提供停车位"
              checked
              onCheckedChange={() => undefined}
            />
          </TabsPanel>
        </Tabs>
      </form>,
    );

    expect(screen.getByRole("checkbox", { name: "提供停车位" })).toHaveClass(
      "focus-visible:ring-2",
      "focus-visible:ring-[var(--color-focus-ring)]",
    );
    await expectNoA11yViolations(container);
  });
});
