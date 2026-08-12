import { fireEvent, render, screen } from "@testing-library/react";
import { NextIntlClientProvider } from "next-intl";
import { describe, expect, it, vi } from "vitest";

import messages from "../../../../messages/en.json";
import zhMessages from "../../../../messages/zh-CN.json";
import ErrorState from "./error";
import Loading from "./loading";
import NotFound from "./not-found";

describe("POI detail route boundaries", () => {
  it("renders an accessible localized loading state", () => {
    render(
      <NextIntlClientProvider locale="en" messages={messages} timeZone="UTC">
        <Loading />
      </NextIntlClientProvider>,
    );

    expect(screen.getByRole("status", { name: "Gallery" })).toHaveAttribute(
      "aria-busy",
      "true",
    );
  });

  it("renders the localized not-found boundary without leaked route data", () => {
    render(
      <NextIntlClientProvider
        locale="zh-CN"
        messages={zhMessages}
        timeZone="UTC"
      >
        <NotFound />
      </NextIntlClientProvider>,
    );

    expect(screen.getByRole("heading", { name: "未找到地点" })).toBeVisible();
    expect(screen.queryByText(/6d1f|storage/i)).not.toBeInTheDocument();
  });

  it("renders a localized recoverable error and invokes retry", () => {
    const retry = vi.fn();
    render(
      <NextIntlClientProvider locale="en" messages={messages} timeZone="UTC">
        <ErrorState retry={retry} />
      </NextIntlClientProvider>,
    );

    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(retry).toHaveBeenCalledTimes(1);
    expect(screen.getByRole("alert")).toHaveTextContent(
      "Places are unavailable",
    );
  });
});
