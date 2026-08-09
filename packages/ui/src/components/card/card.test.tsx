import { render, screen } from "@testing-library/react";
import { createRef } from "react";
import { describe, expect, it } from "vitest";

import { expectNoA11yViolations } from "../../test/a11y";
import { Card, CardContent, CardFooter, CardHeader } from "./card";

describe("Card", () => {
  it("composes structural sections without becoming interactive", async () => {
    const ref = createRef<HTMLDivElement>();

    const { container } = render(
      <Card data-region="summary" ref={ref}>
        <CardHeader>行程概览</CardHeader>
        <CardContent>
          <a href="/cities/beijing">浏览北京</a>
        </CardContent>
        <CardFooter>最后更新：今天</CardFooter>
      </Card>,
    );

    const card = ref.current;
    expect(card).toHaveAttribute("data-region", "summary");
    expect(card?.tagName).toBe("DIV");
    expect(card).not.toHaveAttribute("role", "button");
    expect(card).not.toHaveAttribute("tabindex");
    expect(card).toHaveClass("bg-surface");
    expect(screen.getByText("行程概览").tagName).toBe("DIV");
    expect(screen.getByText("最后更新：今天").tagName).toBe("DIV");
    expect(screen.getByRole("link", { name: "浏览北京" })).toHaveAttribute(
      "href",
      "/cities/beijing",
    );
    await expectNoA11yViolations(container);
  });

  it("forwards attributes to each structural element", () => {
    render(
      <Card>
        <CardHeader data-slot="header">标题</CardHeader>
        <CardContent data-slot="content">内容</CardContent>
        <CardFooter data-slot="footer">操作</CardFooter>
      </Card>,
    );

    expect(screen.getByText("标题")).toHaveAttribute("data-slot", "header");
    expect(screen.getByText("内容")).toHaveAttribute("data-slot", "content");
    expect(screen.getByText("操作")).toHaveAttribute("data-slot", "footer");
  });
});
