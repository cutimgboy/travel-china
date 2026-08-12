import { describe, expect, it } from "vitest";

import {
  nextPageHref,
  parsePoiListQuery,
  serializePoiListQuery,
} from "./query";

describe("parsePoiListQuery", () => {
  it("treats an empty category from the no-JavaScript All selector as absent", () => {
    expect(parsePoiListQuery(new URLSearchParams("category="))).toEqual({
      kind: "ready",
      query: { limit: 20 },
    });
  });

  it("continues rejecting empty non-category filters", () => {
    expect(parsePoiListQuery(new URLSearchParams("city="))).toEqual({
      kind: "invalid-query",
      field: "city",
    });
  });

  it("rejects malformed UUID filter values", () => {
    expect(parsePoiListQuery(new URLSearchParams("city=not-a-uuid"))).toEqual({
      kind: "invalid-query",
      field: "city",
    });
  });

  it("rejects an unsupported category", () => {
    expect(parsePoiListQuery(new URLSearchParams("category=hotel"))).toEqual({
      kind: "invalid-query",
      field: "category",
    });
  });

  it("rejects repeated cursor values", () => {
    expect(
      parsePoiListQuery(new URLSearchParams("cursor=first&cursor=second")),
    ).toEqual({ kind: "invalid-query", field: "cursor" });
  });

  it.each([
    "latitude=22.5&longitude=113.9",
    "latitude=22.5&radiusMeters=100",
    "longitude=113.9&radiusMeters=100",
  ])("rejects partial geo triples: %s", (raw) => {
    expect(parsePoiListQuery(new URLSearchParams(raw))).toEqual({
      kind: "invalid-query",
      field: "geo",
    });
  });

  it.each([
    ["latitude=91&longitude=113.9&radiusMeters=100", "latitude"],
    ["latitude=22.5&longitude=181&radiusMeters=100", "longitude"],
    ["latitude=22.5&longitude=113.9&radiusMeters=0", "radiusMeters"],
    ["latitude=22.5&longitude=113.9&radiusMeters=50001", "radiusMeters"],
    ["limit=0", "limit"],
    ["limit=101", "limit"],
  ])("rejects out-of-range input %s", (raw, field) => {
    expect(parsePoiListQuery(new URLSearchParams(raw))).toEqual({
      kind: "invalid-query",
      field,
    });
  });

  it("returns normalized list filters", () => {
    expect(
      parsePoiListQuery(
        new URLSearchParams({
          limit: "20",
          cursor: "next-page",
          city: "6d1f1f1e-1234-4abc-8def-1234567890ab",
          category: "restaurant",
          cuisine: "b4fabbcb-1234-4abc-8def-1234567890ab",
          facility: "dcdc0a0a-1234-4abc-8def-1234567890ab",
          latitude: "22.5431",
          longitude: "114.0579",
          radiusMeters: "1000",
        }),
      ),
    ).toEqual({
      kind: "ready",
      query: {
        limit: 20,
        cursor: "next-page",
        cityId: "6d1f1f1e-1234-4abc-8def-1234567890ab",
        category: "restaurant",
        cuisineId: "b4fabbcb-1234-4abc-8def-1234567890ab",
        facilityId: "dcdc0a0a-1234-4abc-8def-1234567890ab",
        latitude: 22.5431,
        longitude: 114.0579,
        radiusMeters: 1000,
      },
    });
  });
});

describe("POI list query URLs", () => {
  const query = {
    limit: 20,
    cityId: "6d1f1f1e-1234-4abc-8def-1234567890ab",
    category: "restaurant" as const,
    cuisineId: "b4fabbcb-1234-4abc-8def-1234567890ab",
    facilityId: "dcdc0a0a-1234-4abc-8def-1234567890ab",
    latitude: 22.5431,
    longitude: 114.0579,
    radiusMeters: 1000,
  };

  it("serializes filters in stable order", () => {
    expect(serializePoiListQuery(query)).toBe(
      "limit=20&city=6d1f1f1e-1234-4abc-8def-1234567890ab&category=restaurant&cuisine=b4fabbcb-1234-4abc-8def-1234567890ab&facility=dcdc0a0a-1234-4abc-8def-1234567890ab&latitude=22.5431&longitude=114.0579&radiusMeters=1000",
    );
  });

  it("preserves filters while changing the cursor for the next page", () => {
    expect(nextPageHref("zh-CN", query, "cursor-two")).toBe(
      "/zh-CN/pois?limit=20&cursor=cursor-two&city=6d1f1f1e-1234-4abc-8def-1234567890ab&category=restaurant&cuisine=b4fabbcb-1234-4abc-8def-1234567890ab&facility=dcdc0a0a-1234-4abc-8def-1234567890ab&latitude=22.5431&longitude=114.0579&radiusMeters=1000",
    );
  });
});
