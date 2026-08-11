import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { describe, expect, it } from "vitest";

import { Tabs, TabsList, TabsPanel, TabsTrigger } from "../../index";

function ControlledTabs() {
  const [value, setValue] = useState("basic");

  return (
    <Tabs onValueChange={setValue} value={value}>
      <TabsList aria-label="编辑器分区">
        <TabsTrigger value="basic">基础信息</TabsTrigger>
        <TabsTrigger value="media">媒体</TabsTrigger>
        <TabsTrigger disabled value="history">
          状态历史
        </TabsTrigger>
      </TabsList>
      <TabsPanel value="basic">基础表单</TabsPanel>
      <TabsPanel value="media">媒体表单</TabsPanel>
      <TabsPanel value="history">状态历史内容</TabsPanel>
    </Tabs>
  );
}

describe("Tabs", () => {
  it("shows the controlled selected tab and its associated panel", () => {
    render(<ControlledTabs />);

    expect(screen.getByRole("tab", { name: "基础信息" })).toHaveAttribute(
      "aria-selected",
      "true",
    );
    expect(screen.getByRole("tabpanel", { name: "基础信息" })).toBeVisible();
    expect(
      screen.getByRole("tabpanel", { name: "基础信息" }),
    ).toHaveTextContent("基础表单");
  });

  it("moves selection among enabled tabs with ArrowLeft, ArrowRight, Home, and End", async () => {
    const user = userEvent.setup();
    render(<ControlledTabs />);

    const basic = screen.getByRole("tab", { name: "基础信息" });
    const media = screen.getByRole("tab", { name: "媒体" });
    basic.focus();

    await user.keyboard("{ArrowRight}");
    expect(media).toHaveFocus();
    expect(media).toHaveAttribute("aria-selected", "true");

    await user.keyboard("{ArrowLeft}");
    expect(basic).toHaveFocus();
    expect(basic).toHaveAttribute("aria-selected", "true");

    await user.keyboard("{End}");
    expect(media).toHaveFocus();
    await user.keyboard("{Home}");
    expect(basic).toHaveFocus();
  });

  it("exposes disabled and visible keyboard-focus states on tab triggers", () => {
    render(<ControlledTabs />);

    expect(screen.getByRole("tab", { name: "状态历史" })).toBeDisabled();
    expect(screen.getByRole("tab", { name: "基础信息" })).toHaveClass(
      "focus-visible:ring-2",
      "focus-visible:ring-[var(--color-focus-ring)]",
    );
  });
});
