import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";

import { Input } from "../input";
import { expectNoA11yViolations } from "../../test/a11y";
import { Field } from "./field";

describe("Field", () => {
  it("associates label, description and invalid error with its one control", async () => {
    const { container } = render(
      <Field
        description="Used in public listings"
        error="Enter a city name"
        invalid
        label="城市名称"
        required
      >
        <Input name="name" />
      </Field>,
    );

    const input = screen.getByRole("textbox", { name: "城市名称" });
    expect(input).toBeRequired();
    expect(input).toHaveAccessibleDescription(
      "Used in public listings Enter a city name",
    );
    expect(input).toHaveAttribute("aria-invalid", "true");
    expect(input).toHaveClass("border-danger", "focus-visible:border-danger");
    expect(screen.getByRole("alert")).toHaveTextContent("Enter a city name");
    expect(screen.getByText("*").closest("[aria-hidden]")).toHaveAttribute(
      "aria-hidden",
      "true",
    );
    await expectNoA11yViolations(container);
  });

  it("preserves a caller id and description token while appending field details", () => {
    render(
      <>
        <p id="external-hint">Use a stable URL segment.</p>
        <Field description="Shown in public links" label="URL slug">
          <Input aria-describedby="external-hint" id="city-slug" name="slug" />
        </Field>
      </>,
    );

    const input = screen.getByRole("textbox", { name: "URL slug" });
    const descriptions = input.getAttribute("aria-describedby")?.split(" ");
    expect(input).toHaveAttribute("id", "city-slug");
    expect(descriptions).toContain("external-hint");
    expect(descriptions).toContain(
      screen.getByText("Shown in public links").id,
    );
    expect(input).toHaveAccessibleDescription(
      "Use a stable URL segment. Shown in public links",
    );
  });

  it("associates a description without creating an error alert", () => {
    render(
      <Field description="Visible on the destination page" label="Display name">
        <Input />
      </Field>,
    );

    expect(
      screen.getByRole("textbox", { name: "Display name" }),
    ).toHaveAccessibleDescription("Visible on the destination page");
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("associates an error without creating a description", () => {
    render(
      <Field error="This value is required" invalid label="Destination">
        <Input />
      </Field>,
    );

    expect(
      screen.getByRole("textbox", { name: "Destination" }),
    ).toHaveAccessibleDescription("This value is required");
    expect(screen.getByRole("alert")).toHaveTextContent(
      "This value is required",
    );
  });

  it("does not add aria-describedby when no field details exist", () => {
    render(
      <Field label="Country">
        <Input />
      </Field>,
    );

    expect(
      screen.getByRole("textbox", { name: "Country" }),
    ).not.toHaveAttribute("aria-describedby");
  });

  it("focuses the control when its label is clicked", async () => {
    const user = userEvent.setup();
    render(
      <Field label="จังหวัดปลายทาง">
        <Input />
      </Field>,
    );

    const input = screen.getByRole("textbox", { name: "จังหวัดปลายทาง" });
    await user.click(screen.getByText("จังหวัดปลายทาง"));

    expect(input).toHaveFocus();
  });

  it("keeps generated associations stable across rerenders", () => {
    const { rerender } = render(
      <Field description="Initial guidance" label="Name">
        <Input />
      </Field>,
    );
    const input = screen.getByRole("textbox", { name: "Name" });
    const initialId = input.id;
    const initialDescriptionId = screen.getByText("Initial guidance").id;

    rerender(
      <Field description="Updated guidance" label="Name">
        <Input />
      </Field>,
    );

    expect(screen.getByRole("textbox", { name: "Name" })).toHaveAttribute(
      "id",
      initialId,
    );
    expect(screen.getByText("Updated guidance")).toHaveAttribute(
      "id",
      initialDescriptionId,
    );
  });
});
