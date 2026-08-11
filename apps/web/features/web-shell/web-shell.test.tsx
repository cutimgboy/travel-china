import { render, screen } from "@testing-library/react";
import { NextIntlClientProvider } from "next-intl";
import { describe, expect, it, vi } from "vitest";

import messages from "../../messages/en.json";
import zhMessages from "../../messages/zh-CN.json";

const navigationMock = vi.hoisted(() => ({
  pending: new Promise<never>(() => undefined),
  suspendSearchParams: false,
}));

vi.mock("../../lib/i18n/routing", () => ({
  Link: ({
    children,
    href,
    locale = "en",
    ...props
  }: {
    children: React.ReactNode;
    href: string;
    locale?: string;
  }) => (
    <a href={`/${locale}${href}`} {...props}>
      {children}
    </a>
  ),
  usePathname: () => "/pois",
}));

vi.mock("next/navigation", () => ({
  useSearchParams: () => {
    if (navigationMock.suspendSearchParams) throw navigationMock.pending;
    return new URLSearchParams("city=shenzhen&category=museum");
  },
}));

import { WebShell } from "./web-shell";

describe("WebShell", () => {
  it("renders the focused public navigation and preserves the current path in locale links", () => {
    render(
      <NextIntlClientProvider locale="en" messages={messages}>
        <WebShell locale="en">
          <main>Content</main>
        </WebShell>
      </NextIntlClientProvider>,
    );

    expect(screen.getByRole("banner")).toBeVisible();
    expect(screen.getByRole("link", { name: "Travel China" })).toHaveAttribute(
      "href",
      "/en/pois",
    );
    expect(
      screen.getByRole("navigation", { name: "Primary navigation" }),
    ).toHaveTextContent("POIs");
    expect(screen.getAllByLabelText("Language")).toHaveLength(2);
    expect(screen.getByRole("link", { name: "简体中文" })).toHaveAttribute(
      "href",
      "/zh-CN/pois?city=shenzhen&category=museum",
    );
    expect(
      screen.queryByText(/search|login|currency/i),
    ).not.toBeInTheDocument();
  });

  it("localizes navigation landmarks and controls", () => {
    render(
      <NextIntlClientProvider locale="zh-CN" messages={zhMessages}>
        <WebShell locale="zh-CN">
          <main>内容</main>
        </WebShell>
      </NextIntlClientProvider>,
    );

    expect(screen.getByRole("navigation", { name: "主导航" })).toBeVisible();
    expect(screen.getByRole("button", { name: "切换导航" })).toBeVisible();
  });

  it("keeps the static header visible while query-dependent locale links suspend", () => {
    navigationMock.suspendSearchParams = true;

    try {
      render(
        <NextIntlClientProvider locale="en" messages={messages}>
          <WebShell locale="en">
            <main>Content</main>
          </WebShell>
        </NextIntlClientProvider>,
      );

      expect(screen.getByRole("banner")).toBeVisible();
      expect(screen.getByRole("link", { name: "Travel China" })).toBeVisible();
      expect(screen.getByRole("button", { name: "Language" })).toBeDisabled();
      expect(screen.getByRole("main")).toHaveTextContent("Content");
    } finally {
      navigationMock.suspendSearchParams = false;
    }
  });
});
