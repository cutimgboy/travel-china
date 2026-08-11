import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

vi.mock("next/navigation", () => ({
  usePathname: () => "/admin/pois",
}));

import { AdminShell } from "./admin-shell";

describe("AdminShell", () => {
  it("renders compact POI navigation, breadcrumb, and content at the 56/224 layout seam", () => {
    render(
      <AdminShell>
        <p>页面内容</p>
      </AdminShell>,
    );

    expect(screen.getByTestId("admin-shell")).toHaveAttribute(
      "data-density",
      "compact",
    );
    expect(screen.getByRole("banner")).toHaveClass(
      "h-[var(--admin-header-height)]",
    );
    expect(
      screen.getByRole("navigation", { name: "主导航" }).closest("aside"),
    ).toHaveClass("w-[var(--admin-sidebar-width)]");
    expect(screen.getByRole("link", { name: "POI 数据中心" })).toHaveAttribute(
      "aria-current",
      "page",
    );
    expect(screen.getByRole("link", { name: "POI 数据中心" })).toHaveAttribute(
      "data-active",
      "true",
    );
    expect(screen.getByLabelText("面包屑")).toHaveTextContent("POI 数据中心");
    expect(screen.getByText("页面内容")).toBeVisible();
  });

  it("keeps future admin areas as plain labels instead of fake page links", () => {
    render(<AdminShell>内容</AdminShell>);

    expect(screen.getByText("城市管理")).not.toHaveAttribute("href");
    expect(screen.getByText("酒店管理")).not.toHaveAttribute("href");
    expect(screen.getByText("发布管理")).not.toHaveAttribute("href");
  });
});
