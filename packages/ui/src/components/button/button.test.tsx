import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import {
  createRef,
  type FormEvent,
  type MouseEvent,
  type ReactElement,
} from "react";
import { describe, expect, it, vi } from "vitest";

import { expectNoA11yViolations } from "../../test/a11y";
import { Button, type ButtonProps } from "./button";

describe("Button", () => {
  it("keeps native submit behavior", async () => {
    const user = userEvent.setup();
    const onSubmit = vi.fn((event: FormEvent) => event.preventDefault());

    render(
      <form onSubmit={onSubmit}>
        <Button type="submit">保存</Button>
      </form>,
    );

    await user.click(screen.getByRole("button", { name: "保存" }));

    expect(onSubmit).toHaveBeenCalledOnce();
  });

  it("blocks repeat activation while loading", async () => {
    const user = userEvent.setup();
    const onClick = vi.fn();

    render(
      <Button loading onClick={onClick}>
        保存
      </Button>,
    );

    const button = screen.getByRole("button", { name: "保存" });
    expect(button).toHaveAttribute("aria-busy", "true");
    await user.click(button);

    expect(onClick).not.toHaveBeenCalled();
  });

  it("requires an accessible name for icon-only usage", async () => {
    const { container } = render(
      <Button size="icon" aria-label="关闭">
        <span aria-hidden="true">×</span>
      </Button>,
    );

    expect(screen.getByRole("button", { name: "关闭" })).toBeVisible();
    await expectNoA11yViolations(container);
  });

  it.each([
    ["primary", "bg-action-primary"],
    ["secondary", "bg-text"],
    ["outline", "border-border"],
    ["ghost", "bg-transparent"],
    ["destructive", "bg-danger"],
  ] as const)("renders the %s variant", (variant, expectedClass) => {
    render(<Button variant={variant}>操作</Button>);

    expect(screen.getByRole("button", { name: "操作" })).toHaveClass(
      expectedClass,
    );
  });

  it.each([
    ["sm", "h-[var(--control-height-sm)]"],
    ["md", "h-[var(--control-height-md)]"],
    ["lg", "h-[var(--control-height-lg)]"],
    ["icon", "h-[var(--control-height-md)]"],
  ] as const)("renders the %s size", (size, expectedClass) => {
    render(
      <Button aria-label="操作" size={size}>
        <span aria-hidden="true">×</span>
      </Button>,
    );

    expect(screen.getByRole("button", { name: "操作" })).toHaveClass(
      expectedClass,
    );
  });

  it("uses native disabled behavior", async () => {
    const user = userEvent.setup();
    const onClick = vi.fn();

    render(
      <Button disabled onClick={onClick}>
        保存
      </Button>,
    );

    const button = screen.getByRole("button", { name: "保存" });
    expect(button).toBeDisabled();
    await user.click(button);
    expect(onClick).not.toHaveBeenCalled();
  });

  it("forwards refs and lets custom classes override default spacing", () => {
    const ref = createRef<HTMLButtonElement>();

    render(
      <Button className="px-1" ref={ref}>
        保存
      </Button>,
    );

    expect(ref.current).toBe(screen.getByRole("button", { name: "保存" }));
    expect(ref.current).toHaveClass("px-1");
    expect(ref.current).not.toHaveClass("px-[var(--control-padding-x-md)]");
  });

  it("preserves link semantics when slotted", () => {
    render(
      <Button asChild>
        <a href="/cities">浏览城市</a>
      </Button>,
    );

    expect(screen.getByRole("link", { name: "浏览城市" })).toHaveAttribute(
      "href",
      "/cities",
    );
  });

  it("marks native and slotted output as shared Button ownership", () => {
    const { rerender } = render(<Button>保存</Button>);

    expect(screen.getByRole("button", { name: "保存" })).toHaveAttribute(
      "data-slot",
      "button",
    );

    rerender(
      <Button asChild>
        <a href="/cities">浏览城市</a>
      </Button>,
    );

    expect(screen.getByRole("link", { name: "浏览城市" })).toHaveAttribute(
      "data-slot",
      "button",
    );
  });

  it("keeps Button ownership when a slotted child supplies its own marker", () => {
    render(
      <Button asChild>
        <a data-slot="link" href="/cities">
          浏览城市
        </a>
      </Button>,
    );

    expect(screen.getByRole("link", { name: "浏览城市" })).toHaveAttribute(
      "data-slot",
      "button",
    );
  });

  it("keeps an idle slotted element free of server-unsafe event handler props", () => {
    const renderButton = Button as unknown as {
      render: (
        props: ButtonProps,
        ref: null,
      ) => ReactElement<{
        onClick?: (event: MouseEvent<HTMLElement>) => void;
      }>;
    };

    const element = renderButton.render(
      {
        asChild: true,
        children: <a href="/cities">浏览城市</a>,
      },
      null,
    );

    expect(element.props.onClick).toBeUndefined();
  });

  it("prevents loading slotted links from running their child handler or navigating", () => {
    const onChildClick = vi.fn();

    render(
      <Button asChild loading>
        <a href="/cities" onClick={onChildClick}>
          浏览城市
        </a>
      </Button>,
    );

    const link = screen.getByRole("link", { name: "浏览城市" });
    const click = new MouseEvent("click", { bubbles: true, cancelable: true });

    expect(link.dispatchEvent(click)).toBe(false);
    expect(onChildClick).not.toHaveBeenCalled();
    expect(link).toHaveAttribute("aria-disabled", "true");
  });
});
