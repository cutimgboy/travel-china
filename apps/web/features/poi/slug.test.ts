import { describe, expect, it } from "vitest";

import { canonicalPoiHref, parsePoiRouteSegment, slugifyPoiName } from "./slug";

const poiId = "6d1f1f1e-1234-4abc-8def-1234567890ab";

describe("slugifyPoiName", () => {
  it("normalizes Unicode and collapses punctuation into one separator", () => {
    expect(slugifyPoiName("  深圳・湾  ")).toBe("深圳-湾");
    expect(slugifyPoiName("Ｃａｆé — 中国！！")).toBe("Café-中国");
  });

  it("uses poi when the name contains no letters or numbers", () => {
    expect(slugifyPoiName("***")).toBe("poi");
  });
});

describe("parsePoiRouteSegment", () => {
  it("extracts a trailing UUID and its preceding slug", () => {
    expect(parsePoiRouteSegment(`old-name-${poiId}`)).toEqual({
      id: poiId,
      slug: "old-name",
    });
  });

  it("decodes a percent-encoded Unicode slug from a dynamic route param", () => {
    expect(
      parsePoiRouteSegment(`${encodeURIComponent("深圳湾公园")}-${poiId}`),
    ).toEqual({
      id: poiId,
      slug: "深圳湾公园",
    });
  });

  it.each([
    "old-name-not-a-uuid",
    `${poiId}`,
    `-${poiId}`,
    `old-name-${poiId}-suffix`,
    "old-name-6d1f1f1e-1234-4abc-8def-1234567890a",
    `broken%slug-${poiId}`,
  ])("rejects malformed route segment %s", (segment) => {
    expect(parsePoiRouteSegment(segment)).toBeUndefined();
  });
});

describe("canonicalPoiHref", () => {
  it("uses the current localized name and locale", () => {
    expect(canonicalPoiHref("zh-CN", poiId, "深圳湾公园")).toBe(
      `/zh-CN/pois/深圳湾公园-${poiId}`,
    );
  });
});
