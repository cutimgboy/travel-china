import { describe, expect, it, vi } from "vitest";

vi.mock("next-intl/server", () => ({
  getTranslations:
    async ({ locale, namespace }: { locale: string; namespace: string }) =>
    (key: string) =>
      `${locale}:${namespace}.${key}`,
  setRequestLocale: vi.fn(),
}));

vi.mock("next/navigation", () => ({
  notFound: vi.fn(),
}));

vi.mock("../../features/web-shell/web-shell", () => ({
  WebShell: ({ children }: { children: React.ReactNode }) => children,
}));

import { generateMetadata } from "./layout";

describe("locale layout metadata", () => {
  it("uses the requested locale for the page title and description", async () => {
    await expect(
      generateMetadata({ params: Promise.resolve({ locale: "fr" }) }),
    ).resolves.toEqual({
      title: "fr:Metadata.title",
      description: "fr:Metadata.description",
    });
  });
});
