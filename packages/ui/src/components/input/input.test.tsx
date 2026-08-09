import { render, screen } from "@testing-library/react";
import { createRef } from "react";
import { describe, expect, it } from "vitest";

import { expectNoA11yViolations } from "../../test/a11y";
import { Input } from "./input";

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

  it("keeps caller-supplied aria-invalid and passes axe", async () => {
    const { container } = render(
      <Input aria-invalid="false" aria-label="จังหวัดปลายทาง" />,
    );

    expect(
      screen.getByRole("textbox", { name: "จังหวัดปลายทาง" }),
    ).toHaveAttribute("aria-invalid", "false");
    await expectNoA11yViolations(container);
  });
});
