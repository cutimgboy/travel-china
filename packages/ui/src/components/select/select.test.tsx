import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { describe, expect, expectTypeOf, it, vi } from "vitest";

import { Field } from "../field";
import { expectNoA11yViolations } from "../../test/a11y";
import { Select, type SelectProps } from "./select";

const semanticFocusRingUtilities = new Set([
  "focus-visible:ring-[var(--color-focus-ring)]",
  "focus-visible:ring-[var(--color-danger)]",
]);

function expectOnlyOnePixelFocusRing(element: HTMLElement): void {
  const ringWidthUtilities = element.className
    .split(/\s+/)
    .filter(
      (utility) =>
        utility.startsWith("focus-visible:ring-") &&
        !semanticFocusRingUtilities.has(utility),
    );

  expect(ringWidthUtilities).toEqual(["focus-visible:ring-1"]);
}

const options = [
  { value: "low", label: "低" },
  { value: "medium", label: "中" },
  { value: "high", label: "高", disabled: true },
] as const;

describe("Select", () => {
  it("supports the exactly-one options/groups public data interface", () => {
    expectTypeOf<SelectProps>().toMatchTypeOf<
      | {
          options: readonly { label: React.ReactNode; value: string }[];
          groups?: never;
        }
      | {
          groups: readonly {
            options: readonly { label: React.ReactNode; value: string }[];
          }[];
          options?: never;
        }
    >();
  });

  it("uses a continuous 1px focus-blue ring for normal state", () => {
    render(
      <Select
        aria-label="Normal status"
        options={options}
        placeholder="Choose status"
      />,
    );

    const trigger = screen.getByRole("combobox", { name: "Normal status" });
    expectOnlyOnePixelFocusRing(trigger);
    expect(trigger).toHaveClass(
      "focus-visible:border-[var(--color-focus-ring)]",
      "focus-visible:ring-1",
      "focus-visible:ring-[var(--color-focus-ring)]",
    );
    expect(trigger).not.toHaveClass(
      "focus-visible:border-action-primary",
      "focus-visible:border-danger",
      "focus-visible:ring-[var(--color-danger)]",
      "focus-visible:ring-2",
      "focus-visible:ring-offset-2",
    );
    expect(trigger.className).not.toMatch(
      /focus-visible:ring-offset-(?:[1-9]\d*|\[[^\]]+\])/,
    );
  });

  it("shows a placeholder and selects the first enabled option with ArrowDown and Enter", async () => {
    const user = userEvent.setup();
    const onValueChange = vi.fn();

    render(
      <Select
        aria-label="状态"
        onValueChange={onValueChange}
        options={options}
        placeholder="请选择状态"
      />,
    );

    const trigger = screen.getByRole("combobox", { name: "状态" });
    expect(trigger).toHaveTextContent("请选择状态");

    await user.tab();
    expect(trigger).toHaveFocus();
    await user.keyboard("[ArrowDown][Enter]");

    expect(onValueChange).toHaveBeenCalledWith("low");
    expect(trigger).toHaveFocus();
  });

  it("gives the keyboard-highlighted option a semantic cue distinct from the listbox surface", async () => {
    const user = userEvent.setup();
    render(
      <Select
        aria-label="Keyboard status"
        options={options}
        placeholder="Choose status"
      />,
    );

    const trigger = screen.getByRole("combobox", { name: "Keyboard status" });
    await user.tab();
    await user.keyboard("[ArrowDown]");

    const listbox = screen.getByRole("listbox");
    const highlightedOption = screen.getByRole("option", { name: "低" });

    expect(listbox).toHaveClass("bg-surface");
    expect(highlightedOption).toHaveAttribute("data-highlighted", "");
    expect(highlightedOption).toHaveClass(
      "data-[highlighted]:bg-[var(--color-surface-subtle)]",
      "data-[highlighted]:text-text",
      "data-[disabled]:pointer-events-none",
      "data-[disabled]:opacity-50",
    );
    expect(highlightedOption).not.toHaveClass("data-[highlighted]:bg-surface");
  });

  it("honors a default value and skips disabled items during keyboard navigation", async () => {
    const user = userEvent.setup();
    const onValueChange = vi.fn();

    render(
      <Select
        aria-label="Priority"
        defaultValue="medium"
        onValueChange={onValueChange}
        options={options}
        placeholder="Choose priority"
      />,
    );

    const trigger = screen.getByRole("combobox", { name: "Priority" });
    expect(trigger).toHaveTextContent("中");

    await user.click(trigger);
    await user.keyboard("[ArrowUp][Enter]");

    expect(onValueChange).toHaveBeenCalledWith("low");
    expect(trigger).toHaveTextContent("低");
  });

  it("forwards caller-driven controlled open state and reports open requests", async () => {
    const user = userEvent.setup();
    const onOpenChange = vi.fn();

    function ControlledSelect() {
      const [open, setOpen] = useState(false);
      return (
        <>
          <button onClick={() => setOpen(true)} type="button">
            Harness open
          </button>
          <button onClick={() => setOpen(false)} type="button">
            Harness close
          </button>
          <Select
            aria-label="Controlled state"
            onOpenChange={onOpenChange}
            open={open}
            options={options}
            placeholder="Choose state"
            value="low"
          />
        </>
      );
    }

    render(<ControlledSelect />);
    const trigger = screen.getByRole("combobox", { name: "Controlled state" });
    const closeHarness = screen.getByRole("button", { name: "Harness close" });
    expect(trigger).toHaveTextContent("低");

    await user.click(trigger);
    expect(onOpenChange).toHaveBeenCalledWith(true);
    expect(screen.queryByRole("listbox")).not.toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Harness open" }));
    expect(screen.getByRole("listbox")).toBeVisible();

    fireEvent.click(closeHarness);
    expect(screen.queryByRole("listbox")).not.toBeInTheDocument();

    expect(trigger).toHaveTextContent("低");
  });

  it("renders caller-provided groups and keeps disabled items unavailable", async () => {
    const user = userEvent.setup();
    render(
      <Select
        aria-label="Language"
        groups={[
          { label: "亚洲", options: [{ label: "中文", value: "zh" }] },
          {
            label: "Europe",
            options: [{ label: "ไทย", value: "th", disabled: true }],
          },
        ]}
        placeholder="Choose language"
      />,
    );

    await user.click(screen.getByRole("combobox", { name: "Language" }));
    expect(screen.getByText("亚洲")).toBeVisible();
    expect(screen.getByRole("option", { name: "ไทย" })).toHaveAttribute(
      "data-disabled",
    );
  });

  it("forwards Field association, native name/required and caller ARIA tokens", async () => {
    const { container } = render(
      <form>
        <p id="external-help">Use the public status.</p>
        <Field
          description="Shown to travelers"
          invalid
          label="公开状态"
          required
        >
          <Select
            aria-describedby="external-help"
            name="status"
            options={options}
            placeholder="请选择状态"
          />
        </Field>
      </form>,
    );

    const trigger = screen.getByRole("combobox", { name: "公开状态" });
    expect(trigger).toHaveAttribute("aria-required", "true");
    expect(trigger).toHaveAttribute("aria-invalid", "true");
    expect(trigger).toHaveAccessibleDescription(
      "Use the public status. Shown to travelers",
    );
    expect(container.querySelector('select[name="status"]')).toBeRequired();
    await expectNoA11yViolations(container);
  });

  it("uses a continuous 1px danger ring when Field marks the trigger invalid", () => {
    render(
      <Field invalid label="Status">
        <Select options={options} placeholder="Choose status" />
      </Field>,
    );

    const trigger = screen.getByRole("combobox", { name: "Status" });
    expectOnlyOnePixelFocusRing(trigger);
    expect(trigger).toHaveClass(
      "border-danger",
      "focus-visible:border-danger",
      "focus-visible:ring-1",
      "focus-visible:ring-[var(--color-danger)]",
    );
    expect(trigger).not.toHaveClass(
      "focus-visible:border-[var(--color-focus-ring)]",
      "focus-visible:ring-[var(--color-focus-ring)]",
      "focus-visible:ring-2",
      "focus-visible:ring-offset-2",
    );
    expect(trigger.className).not.toMatch(
      /focus-visible:ring-offset-(?:[1-9]\d*|\[[^\]]+\])/,
    );
  });

  it("closes on Escape and returns focus to the trigger", async () => {
    const user = userEvent.setup();
    render(
      <Select
        aria-label="City tier"
        options={options}
        placeholder="Choose tier"
      />,
    );

    const trigger = screen.getByRole("combobox", { name: "City tier" });
    await user.click(trigger);
    expect(screen.getByRole("listbox")).toBeVisible();

    await user.keyboard("{Escape}");
    expect(screen.queryByRole("listbox")).not.toBeInTheDocument();
    expect(trigger).toHaveFocus();
  });
});
