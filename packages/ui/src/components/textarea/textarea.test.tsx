import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createRef, useState } from "react";
import { describe, expect, it } from "vitest";

import { Textarea } from "../../index";

function ControlledTextarea() {
  const [value, setValue] = useState("草稿");

  return (
    <Textarea
      aria-label="简介"
      onChange={(event) => setValue(event.target.value)}
      value={value}
    />
  );
}

describe("Textarea", () => {
  it("renders controlled native textarea content", () => {
    render(<ControlledTextarea />);

    expect(screen.getByRole("textbox", { name: "简介" })).toHaveValue("草稿");
  });

  it("forwards the native ref, disabled state, and controlled change callback", async () => {
    const user = userEvent.setup();
    const ref = createRef<HTMLTextAreaElement>();
    render(
      <>
        <ControlledTextarea />
        <Textarea aria-label="不可编辑" disabled ref={ref} />
      </>,
    );

    const textarea = screen.getByRole("textbox", { name: "简介" });
    await user.type(textarea, "内容");
    expect(textarea).toHaveValue("草稿内容");
    expect(screen.getByRole("textbox", { name: "不可编辑" })).toBeDisabled();
    expect(ref.current).toBe(screen.getByRole("textbox", { name: "不可编辑" }));
  });

  it("uses a visible focus treatment", () => {
    render(<Textarea aria-label="说明" />);

    expect(screen.getByRole("textbox", { name: "说明" })).toHaveClass(
      "focus-visible:ring-1",
      "focus-visible:ring-[var(--color-focus-ring)]",
    );
  });
});
