import { describe, expect, it } from "vitest";

import { webLocales } from "../../lib/i18n/locales";
import type { PoiDetailOutcome, PoiDetailPage } from "./model";
import { detailMetadata, detailRouteAction } from "./detail-route";

const poiId = "6d1f1f1e-1234-4abc-8def-1234567890ab";
const page: PoiDetailPage = {
  id: poiId,
  category: "attraction",
  locale: "en",
  name: "Shenzhen Bay Park",
  summary: "Sea views.",
  description: "A waterfront public park.",
  seoTitle: "Shenzhen Bay Park | Travel China",
  seoDescription: "Plan a visit to Shenzhen Bay Park.",
  city: { id: "b4fabbcb-1234-4abc-8def-1234567890ab", name: "Shenzhen" },
  sortOrder: 1,
  updatedAt: "2026-08-10T12:00:00Z",
  openingPeriods: [],
  media: [
    {
      mediaAssetId: "gallery-id",
      purpose: "gallery",
      sortOrder: 1,
      url: "https://media.example/shenzhen-bay.jpg",
      altText: "Shenzhen Bay shoreline",
    },
  ],
  facilities: [],
  categoryDetails: {
    category: "attraction",
    type: { id: "type-id", code: "park", name: "Park" },
  },
};

describe("detailRouteAction", () => {
  it("maps malformed and missing route results to the detail 404 boundary", () => {
    const outcome: PoiDetailOutcome = { kind: "not-found" };
    expect(detailRouteAction(outcome)).toEqual({ kind: "not-found" });
  });

  it("maps an unavailable upstream result to the error boundary", () => {
    expect(detailRouteAction({ kind: "unavailable", retryable: true })).toEqual(
      { kind: "error" },
    );
  });

  it("maps a stale route segment to a permanent canonical redirect", () => {
    expect(
      detailRouteAction({
        kind: "redirect",
        canonicalHref: `/en/pois/Shenzhen-Bay-Park-${poiId}`,
      }),
    ).toEqual({
      kind: "redirect",
      canonicalHref: `/en/pois/Shenzhen-Bay-Park-${poiId}`,
    });
  });

  it("maps a ready outcome to renderer data", () => {
    expect(detailRouteAction({ kind: "ready", page })).toEqual({
      kind: "render",
      page,
    });
  });
});

describe("detailMetadata", () => {
  it("uses public SEO facts, a canonical URL, 13 alternates, and the public image", () => {
    const metadata = detailMetadata("en", page);
    const segment = `Shenzhen-Bay-Park-${poiId}`;

    expect(metadata).toMatchObject({
      title: "Shenzhen Bay Park | Travel China",
      description: "Plan a visit to Shenzhen Bay Park.",
      alternates: {
        canonical: `/en/pois/${segment}`,
        languages: Object.fromEntries(
          webLocales.map((locale) => [locale, `/${locale}/pois/${segment}`]),
        ),
      },
      openGraph: {
        title: "Shenzhen Bay Park | Travel China",
        description: "Plan a visit to Shenzhen Bay Park.",
        images: ["https://media.example/shenzhen-bay.jpg"],
      },
    });
    expect(Object.keys(metadata.alternates!.languages!)).toHaveLength(13);
    expect(JSON.stringify(metadata)).not.toContain("gallery-id");
  });

  it("omits Open Graph images when no public media is available", () => {
    const { media, cover, ...withoutMedia } = page;
    expect(media).toHaveLength(1);
    expect(cover).toBeUndefined();

    expect(
      detailMetadata("en", { ...withoutMedia, media: [] }).openGraph,
    ).not.toHaveProperty("images");
  });
});
