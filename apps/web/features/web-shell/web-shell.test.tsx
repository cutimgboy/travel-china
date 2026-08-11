import { render, screen } from "@testing-library/react";
import { NextIntlClientProvider } from "next-intl";
import { describe, expect, it, vi } from "vitest";

import messages from "../../messages/en.json";

vi.mock("../../lib/i18n/routing", () => ({
  Link: ({children, href, locale = "en", ...props}: {
    children: React.ReactNode;
    href: string;
    locale?: string;
  }) => <a href={`/${locale}${href}`} {...props}>{children}</a>,
  usePathname: () => "/pois?city=shenzhen",
}));

import { WebShell } from "./web-shell";

describe("WebShell", () => {
  it("renders the focused public navigation and preserves the current path in locale links", () => {
    render(
      <NextIntlClientProvider locale="en" messages={messages}>
        <WebShell locale="en"><main>Content</main></WebShell>
      </NextIntlClientProvider>,
    );

    expect(screen.getByRole("banner")).toBeVisible();
    expect(screen.getByRole("link", {name: "Travel China"})).toHaveAttribute("href", "/en/pois");
    expect(screen.getByRole("navigation", {name: "Primary navigation"})).toHaveTextContent("POIs");
    expect(screen.getAllByLabelText("Language")).toHaveLength(2);
    expect(screen.getByRole("link", {name: "简体中文"})).toHaveAttribute(
      "href",
      "/zh-CN/pois?city=shenzhen",
    );
    expect(screen.queryByText(/search|login|currency/i)).not.toBeInTheDocument();
  });
});
