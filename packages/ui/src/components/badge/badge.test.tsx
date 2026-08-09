import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { expectNoA11yViolations } from "../../test/a11y";
import { Badge } from "./badge";

describe("Badge", () => {
  it.each([
    ["neutral", "草稿"],
    ["info", "Information"],
    ["success", "已发布"],
    ["warning", "Требует проверки"],
    ["danger", "已拒绝"],
    ["brand", "精选"],
  ] as const)("renders visible %s text", async (variant, label) => {
    const { container } = render(<Badge variant={variant}>{label}</Badge>);

    expect(screen.getByText(label)).toHaveAttribute("data-variant", variant);
    await expectNoA11yViolations(container);
  });

  it("forwards native span attributes", () => {
    render(
      <Badge aria-label="当前状态" data-status="draft">
        草稿
      </Badge>,
    );

    expect(screen.getByText("草稿")).toHaveAttribute("aria-label", "当前状态");
    expect(screen.getByText("草稿")).toHaveAttribute("data-status", "draft");
  });
});
