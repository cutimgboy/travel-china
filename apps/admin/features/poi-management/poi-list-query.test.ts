import { describe, expect, it } from "vitest";

import {
  parsePoiListQuery,
  serializePoiListQuery,
  withPoiListPatch,
} from "./poi-list-query";

describe("POI list URL query contract", () => {
  it("normalizes single values and keeps the stable default sort", () => {
    expect(
      parsePoiListQuery({
        category: ["restaurant", "museum"],
        cityId: ["beijing", "shanghai"],
        keyword: " 海鲜 ",
        sort: "unexpected",
        status: "published",
      }),
    ).toEqual({
      category: "restaurant",
      cityId: "beijing",
      keyword: "海鲜",
      sort: "sortOrder",
    });
  });

  it("removes unknown category and status values", () => {
    expect(
      parsePoiListQuery({ category: "hotel", status: "published" }),
    ).toEqual({ sort: "sortOrder" });
  });

  it("serializes only supported production query parameters", () => {
    expect(
      serializePoiListQuery({
        category: "restaurant",
        cityId: "beijing",
        cursor: "next-page",
        dictionaryId: "cuisine-seafood",
        facilityId: "parking",
        keyword: "海鲜",
        sort: "updatedAt",
        status: "online",
      }).toString(),
    ).toBe(
      "keyword=%E6%B5%B7%E9%B2%9C&category=restaurant&cityId=beijing&status=online&dictionaryId=cuisine-seafood&facilityId=parking&sort=updatedAt&cursor=next-page",
    );
  });

  it("preserves the cursor only for pagination and resets it for filters or sort", () => {
    const query = parsePoiListQuery({
      category: "restaurant",
      cursor: "current-page",
      sort: "sortOrder",
    });

    expect(withPoiListPatch(query, { cursor: "next-page" })).toEqual({
      category: "restaurant",
      cursor: "next-page",
      sort: "sortOrder",
    });
    expect(withPoiListPatch(query, { status: "online" })).toEqual({
      category: "restaurant",
      sort: "sortOrder",
      status: "online",
    });
    expect(withPoiListPatch(query, { sort: "updatedAt" })).toEqual({
      category: "restaurant",
      sort: "updatedAt",
    });
  });
});
