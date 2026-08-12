import { render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";

import type {
  PoiDetailOutcome,
  PoiDetailPage,
} from "../../../../features/poi/model";

const mocks = vi.hoisted(() => ({
  detail: vi.fn(),
  notFound: vi.fn(),
  permanentRedirect: vi.fn(),
}));

vi.mock("next/navigation", () => ({
  notFound: mocks.notFound,
  permanentRedirect: mocks.permanentRedirect,
}));

vi.mock("../../../../features/poi/server", () => ({
  readPoiDetail: mocks.detail,
}));

vi.mock("../../../../features/poi/poi-detail", () => ({
  PoiDetail: ({ page }: { page: PoiDetailPage }) => <h1>{page.name}</h1>,
}));

import PoiPage, { generateMetadata, revalidate } from "./page";

const poiId = "6d1f1f1e-1234-4abc-8def-1234567890ab";
const page: PoiDetailPage = {
  id: poiId,
  category: "attraction",
  locale: "en",
  name: "Shenzhen Bay Park",
  description: "A waterfront public park.",
  seoTitle: "Shenzhen Bay Park | Travel China",
  seoDescription: "Plan a visit to Shenzhen Bay Park.",
  city: { id: "b4fabbcb-1234-4abc-8def-1234567890ab", name: "Shenzhen" },
  sortOrder: 1,
  updatedAt: "2026-08-10T12:00:00Z",
  openingPeriods: [],
  media: [],
  facilities: [],
  categoryDetails: {
    category: "attraction",
    type: { id: "type-id", code: "park", name: "Park" },
  },
};
const canonicalSegment = `Shenzhen-Bay-Park-${poiId}`;

function outcome(value: PoiDetailOutcome) {
  mocks.detail.mockResolvedValue(value);
}

describe("POI detail route", () => {
  beforeEach(() => {
    mocks.detail.mockReset();
    mocks.notFound.mockReset();
    mocks.permanentRedirect.mockReset();
  });

  it("uses the cached detail read from both the page and Metadata with a 300-second revalidation", async () => {
    mocks.detail.mockImplementation(
      async (_segment: string, locale: string): Promise<PoiDetailOutcome> =>
        locale === "en"
          ? { kind: "ready", page }
          : {
              kind: "redirect",
              canonicalHref: `/${locale}/pois/${locale}-Park-${poiId}`,
            },
    );

    expect(revalidate).toBe(300);
    await expect(
      generateMetadata({
        params: Promise.resolve({ locale: "en", poi: canonicalSegment }),
      }),
    ).resolves.toMatchObject({
      title: page.seoTitle,
      alternates: {
        canonical: `/en/pois/${canonicalSegment}`,
        languages: {
          en: `/en/pois/${canonicalSegment}`,
          "zh-CN": `/zh-CN/pois/zh-CN-Park-${poiId}`,
          pt: `/pt/pois/pt-Park-${poiId}`,
        },
      },
    });
    render(
      await PoiPage({
        params: Promise.resolve({ locale: "en", poi: canonicalSegment }),
      }),
    );

    expect(mocks.detail).toHaveBeenCalledTimes(14);
    expect(mocks.detail).toHaveBeenNthCalledWith(1, canonicalSegment, "en");
    expect(mocks.detail).toHaveBeenLastCalledWith(canonicalSegment, "en");
    expect(screen.getByRole("heading", { name: page.name })).toBeVisible();
  });

  it("redirects stale slugs and sends malformed or missing results to notFound", async () => {
    outcome({
      kind: "redirect",
      canonicalHref: `/en/pois/${canonicalSegment}`,
    });
    await PoiPage({
      params: Promise.resolve({ locale: "en", poi: `old-name-${poiId}` }),
    });
    expect(mocks.permanentRedirect).toHaveBeenCalledWith(
      `/en/pois/${canonicalSegment}`,
    );

    mocks.detail.mockReset();
    outcome({ kind: "not-found" });
    await PoiPage({
      params: Promise.resolve({ locale: "en", poi: `missing-${poiId}` }),
    });
    expect(mocks.notFound).toHaveBeenCalledTimes(1);
    expect(mocks.detail).toHaveBeenCalledWith(`missing-${poiId}`, "en");
  });

  it("uses the route error boundary when the public read is unavailable", async () => {
    outcome({ kind: "unavailable", retryable: true });

    await expect(
      PoiPage({
        params: Promise.resolve({ locale: "en", poi: canonicalSegment }),
      }),
    ).rejects.toThrow("Public POI detail is unavailable.");
  });

  it("does not make a public read for an invalid locale", async () => {
    await PoiPage({
      params: Promise.resolve({
        locale: "not-a-locale",
        poi: canonicalSegment,
      }),
    });
    expect(mocks.notFound).toHaveBeenCalledTimes(1);
    expect(mocks.detail).not.toHaveBeenCalled();
  });
});
