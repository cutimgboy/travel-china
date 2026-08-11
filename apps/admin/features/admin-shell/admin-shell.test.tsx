import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

vi.mock("next/navigation", () => ({
  usePathname: () => "/admin/pois",
}));

import { AdminShell } from "./admin-shell";
import AdminLayout from "../../app/admin/layout";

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

  it("uses the subtle page canvas and an independently scrolling sidebar", () => {
    render(<AdminShell>内容</AdminShell>);

    expect(screen.getByRole("main")).toHaveClass(
      "bg-[var(--color-surface-subtle)]",
    );
    expect(
      screen.getByRole("navigation", { name: "主导航" }).closest("aside"),
    ).toHaveClass(
      "h-[calc(100vh-var(--admin-header-height))]",
      "overflow-y-auto",
    );
  });

  it("does not apply POI landmarks or breadcrumb to the existing city route layout", () => {
    render(
      <AdminLayout>
        <main aria-label="城市页面内容">城市页面内容</main>
      </AdminLayout>,
    );

    expect(screen.getAllByRole("main")).toHaveLength(1);
    expect(screen.queryByLabelText("面包屑")).not.toBeInTheDocument();
  });

  it("keeps future admin areas as plain labels instead of fake page links", () => {
    render(<AdminShell>内容</AdminShell>);

    expect(screen.getByText("城市管理")).not.toHaveAttribute("href");
    expect(screen.getByText("酒店管理")).not.toHaveAttribute("href");
    expect(screen.getByText("发布管理")).not.toHaveAttribute("href");
  });
});
