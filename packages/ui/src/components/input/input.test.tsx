import { render, screen } from "@testing-library/react";
import { createRef } from "react";
import { describe, expect, it } from "vitest";

import { expectNoA11yViolations } from "../../test/a11y";
import { Input } from "./input";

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

describe("Input", () => {
  it("forwards native fields and exposes the invalid state on the input", () => {
    render(
      <Input
        aria-label="Site address"
        autoComplete="off"
        inputMode="url"
        invalid
        name="slug"
        prefix={<span>／</span>}
        suffix={<span>.cn</span>}
        type="text"
      />,
    );

    const input = screen.getByRole("textbox", { name: "Site address" });
    expect(input).toHaveAttribute("name", "slug");
    expect(input).toHaveAttribute("inputmode", "url");
    expect(input).toHaveAttribute("autocomplete", "off");
    expect(input).toHaveAttribute("aria-invalid", "true");
    expect(screen.getByText("／").closest("[aria-hidden]")).toHaveAttribute(
      "aria-hidden",
      "true",
    );
    expect(screen.getByText(".cn").closest("[aria-hidden]")).toHaveAttribute(
      "aria-hidden",
      "true",
    );
    expect(input).toHaveAccessibleName("Site address");
  });

  it.each([
    ["sm", "h-[var(--control-height-sm)]"],
    ["md", "h-[var(--control-height-md)]"],
    ["lg", "h-[var(--control-height-lg)]"],
  ] as const)(
    "renders the %s semantic density size",
    (inputSize, className) => {
      render(<Input aria-label="City" inputSize={inputSize} />);

      expect(screen.getByRole("textbox", { name: "City" })).toHaveClass(
        className,
      );
    },
  );

  it("uses a continuous 1px focus-blue ring for normal state", () => {
    render(<Input aria-label="Normal destination" />);

    const input = screen.getByRole("textbox", { name: "Normal destination" });
    expectOnlyOnePixelFocusRing(input);
    expect(input).toHaveClass(
      "focus-visible:border-[var(--color-focus-ring)]",
      "focus-visible:ring-1",
      "focus-visible:ring-[var(--color-focus-ring)]",
    );
    expect(input).not.toHaveClass(
      "focus-visible:border-action-primary",
      "focus-visible:border-danger",
      "focus-visible:ring-[var(--color-danger)]",
      "focus-visible:ring-2",
      "focus-visible:ring-offset-2",
    );
    expect(input.className).not.toMatch(
      /focus-visible:ring-offset-(?:[1-9]\d*|\[[^\]]+\])/,
    );
  });

  it("preserves caller descriptions, disabled behavior and the forwarded ref", async () => {
    const ref = createRef<HTMLInputElement>();

    render(
      <Input
        aria-describedby="external-hint"
        aria-label="City name"
        disabled
        ref={ref}
      />,
    );

    const input = screen.getByRole("textbox", { name: "City name" });
    expect(input).toBeDisabled();
    expect(input).toHaveAttribute("aria-describedby", "external-hint");
    expect(ref.current).toBe(input);
  });

  it("uses the compact sm density gutter and reservation for a prefix", () => {
    render(
      <div data-density="compact">
        <Input
          aria-label="Small path"
          inputSize="sm"
          prefix={<span>／</span>}
        />
      </div>,
    );

    const input = screen.getByRole("textbox", { name: "Small path" });
    const prefix = screen.getByText("／").closest("[aria-hidden]");
    expect(prefix).toHaveClass("px-[var(--control-padding-x-sm)]");
    expect(input).toHaveClass(
      "h-[var(--control-height-sm)]",
      "pl-[calc(var(--control-padding-x-sm)*2+1em)]",
    );
  });

  it("uses the lg density gutter and reservation for a suffix", () => {
    render(
      <Input
        aria-label="Large domain"
        inputSize="lg"
        suffix={<span>.cn</span>}
      />,
    );

    const input = screen.getByRole("textbox", { name: "Large domain" });
    const suffix = screen.getByText(".cn").closest("[aria-hidden]");
    expect(suffix).toHaveClass("px-[var(--control-padding-x-lg)]");
    expect(input).toHaveClass(
      "h-[var(--control-height-lg)]",
      "pr-[calc(var(--control-padding-x-lg)*2+1em)]",
    );
  });

  it.each([true, "true"] as const)(
    "uses caller aria-invalid=%s for semantic and visual invalid state",
    (ariaInvalid) => {
      render(<Input aria-invalid={ariaInvalid} aria-label="Destination" />);

      const input = screen.getByRole("textbox", { name: "Destination" });
      expect(input).toHaveAttribute("aria-invalid", "true");
      expect(input).toHaveClass("border-danger", "focus-visible:border-danger");
    },
  );

  it("keeps caller-supplied false aria-invalid non-danger and passes axe", async () => {
    const { container } = render(
      <Input aria-invalid="false" aria-label="จังหวัดปลายทาง" />,
    );

    const input = screen.getByRole("textbox", { name: "จังหวัดปลายทาง" });
    expect(input).toHaveAttribute("aria-invalid", "false");
    expect(input).not.toHaveClass(
      "border-danger",
      "focus-visible:border-danger",
    );
    await expectNoA11yViolations(container);
  });

  it("keeps explicit invalid precedence over caller aria-invalid=false", () => {
    render(<Input aria-invalid="false" aria-label="Destination" invalid />);

    const input = screen.getByRole("textbox", { name: "Destination" });
    expect(input).toHaveAttribute("aria-invalid", "true");
    expect(input).toHaveClass("border-danger", "focus-visible:border-danger");
  });

  it("uses a continuous 1px danger ring for invalid focus", () => {
    render(<Input aria-label="Invalid destination" invalid />);

    const input = screen.getByRole("textbox", { name: "Invalid destination" });
    expectOnlyOnePixelFocusRing(input);
    expect(input).toHaveClass(
      "border-danger",
      "focus-visible:border-danger",
      "focus-visible:ring-1",
      "focus-visible:ring-[var(--color-danger)]",
    );
    expect(input).not.toHaveClass(
      "focus-visible:border-[var(--color-focus-ring)]",
      "focus-visible:ring-[var(--color-focus-ring)]",
      "focus-visible:ring-2",
      "focus-visible:ring-offset-2",
    );
    expect(input.className).not.toMatch(
      /focus-visible:ring-offset-(?:[1-9]\d*|\[[^\]]+\])/,
    );
  });
});
