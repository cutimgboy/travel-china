import { describe, expect, it } from "vitest";

import type { PoiDetailPage } from "../model";
import { createInMemoryPoiReader } from "./in-memory-adapter";

const cityId = "b4fabbcb-1234-4abc-8def-1234567890ab";
const restaurantId = "6d1f1f1e-1234-4abc-8def-1234567890ab";
const museumId = "dcdc0a0a-1234-4abc-8def-1234567890ab";

const restaurant: PoiDetailPage = {
  id: restaurantId,
  category: "restaurant",
  locale: "en",
  name: "Bay Restaurant",
  city: { id: cityId, name: "Shenzhen" },
  sortOrder: 1,
  updatedAt: "2026-08-10T12:00:00Z",
  description: "Description",
  seoTitle: "Bay Restaurant",
  seoDescription: "Bay Restaurant in Shenzhen",
  openingPeriods: [],
  media: [],
  facilities: [
    {
      id: "e4fabbcb-1234-4abc-8def-1234567890ab",
      code: "parking",
      name: "Parking",
    },
  ],
  categoryDetails: {
    category: "restaurant",
    cuisine: {
      id: "f5fabbcb-1234-4abc-8def-1234567890ab",
      code: "cantonese",
      name: "Cantonese",
    },
  },
};

const museum: PoiDetailPage = {
  ...restaurant,
  id: museumId,
  category: "museum",
  name: "City Museum",
  sortOrder: 2,
  categoryDetails: {
    category: "museum",
    type: {
      id: "a5fabbcb-1234-4abc-8def-1234567890ab",
      code: "history",
      name: "History",
    },
    isFree: true,
  },
};

describe("in-memory POI reader", () => {
  it("filters, sorts, and paginates the same page model used by the production reader", async () => {
    const reader = createInMemoryPoiReader([museum, restaurant]);

    await expect(
      reader.list(
        {
          limit: 1,
          cityId,
          category: "restaurant",
          cuisineId: "f5fabbcb-1234-4abc-8def-1234567890ab",
          facilityId: "e4fabbcb-1234-4abc-8def-1234567890ab",
        },
        "en",
      ),
    ).resolves.toEqual({
      kind: "ready",
      page: {
        limit: 1,
        items: [
          {
            id: restaurantId,
            category: "restaurant",
            locale: "en",
            name: "Bay Restaurant",
            city: { id: cityId, name: "Shenzhen" },
            sortOrder: 1,
            updatedAt: "2026-08-10T12:00:00Z",
          },
        ],
      },
    });
  });

  it("returns a next cursor and uses it to read the following sorted record", async () => {
    const reader = createInMemoryPoiReader([museum, restaurant]);

    await expect(reader.list({ limit: 1 }, "en")).resolves.toEqual({
      kind: "ready",
      page: {
        limit: 1,
        nextCursor: restaurantId,
        items: [
          {
            id: restaurantId,
            category: "restaurant",
            locale: "en",
            name: "Bay Restaurant",
            city: { id: cityId, name: "Shenzhen" },
            sortOrder: 1,
            updatedAt: "2026-08-10T12:00:00Z",
          },
        ],
      },
    });
    await expect(
      reader.list({ limit: 1, cursor: restaurantId }, "en"),
    ).resolves.toEqual({
      kind: "ready",
      page: {
        limit: 1,
        items: [
          {
            id: museumId,
            category: "museum",
            locale: "en",
            name: "City Museum",
            city: { id: cityId, name: "Shenzhen" },
            sortOrder: 2,
            updatedAt: "2026-08-10T12:00:00Z",
          },
        ],
      },
    });
  });

  it("returns a canonical redirect for a stale slug and not-found for a missing ID", async () => {
    const reader = createInMemoryPoiReader([restaurant]);

    await expect(reader.detail(`old-${restaurantId}`, "en")).resolves.toEqual({
      kind: "redirect",
      canonicalHref: `/en/pois/Bay-Restaurant-${restaurantId}`,
    });
    await expect(
      reader.detail("missing-6d1f1f1e-1234-4abc-8def-1234567890ac", "en"),
    ).resolves.toEqual({ kind: "not-found" });
  });

  it("accepts a percent-encoded canonical Unicode route segment", async () => {
    const unicodeRecord: PoiDetailPage = {
      ...restaurant,
      name: "深圳湾餐厅",
    };
    const reader = createInMemoryPoiReader([unicodeRecord]);

    await expect(
      reader.detail(
        `${encodeURIComponent(unicodeRecord.name)}-${restaurantId}`,
        "zh-CN",
      ),
    ).resolves.toMatchObject({ kind: "ready" });
  });
});
