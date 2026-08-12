import { readFile } from "node:fs/promises";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";

import {
  getPoi as getPoiOperation,
  listPois as listPoisOperation,
} from "@travel-china/api-client";

import {
  createHttpPoiReader,
  PUBLIC_CONTENT_REVALIDATE_SECONDS,
} from "./http-adapter";
import type { PoiCategoryDetails } from "./model";

type PublicPoiSummary = Extract<
  Awaited<ReturnType<typeof listPoisOperation>>,
  { status: 200 }
>["data"]["items"][number];
type PublicPoiDetail = Extract<
  Awaited<ReturnType<typeof getPoiOperation>>,
  { status: 200 }
>["data"];

const poiId = "6d1f1f1e-1234-4abc-8def-1234567890ab";
const cityId = "b4fabbcb-1234-4abc-8def-1234567890ab";
const facilityId = "dcdc0a0a-1234-4abc-8def-1234567890ab";

const summary: PublicPoiSummary = {
  id: poiId,
  objectKind: "poi",
  poiCategory: "restaurant",
  locale: "zh",
  name: "深圳湾餐厅",
  summary: "海湾景观餐厅",
  city: { id: cityId, name: "深圳" },
  address: "南山区海湾路 1 号",
  location: { latitude: 22.5431, longitude: 114.0579 },
  referencePrice: { amount: "88.50", currency: "CNY" },
  cover: {
    mediaAssetId: "cover-id",
    purpose: "cover",
    sortOrder: 0,
    url: "https://media.example/cover.jpg",
    width: 1200,
    height: 800,
    altText: "深圳湾餐厅外观",
  },
  sortOrder: 2,
  updatedAt: "2026-08-10T12:00:00Z",
};

const detail: PublicPoiDetail = {
  ...summary,
  description: "完整介绍",
  seoTitle: "深圳湾餐厅 - Travel China",
  seoDescription: "深圳湾餐厅介绍",
  phone: "+86-755-12345678",
  openingPeriods: [
    {
      weekday: 1,
      opensAt: "10:00",
      closesAt: "22:00",
      crossesMidnight: false,
      validFrom: "2026-01-01",
      validUntil: "2026-12-31",
    },
  ],
  media: [
    summary.cover!,
    {
      mediaAssetId: "gallery-id",
      purpose: "gallery",
      sortOrder: 1,
      url: "https://media.example/gallery.jpg",
      altText: "深圳湾餐厅内景",
    },
  ],
  facilities: [{ id: facilityId, code: "parking", name: "停车场" }],
  bestTimeToVisit: "傍晚",
  tips: "请提前预约",
  freePolicy: "儿童免费",
  collectionHighlights: "海景包厢",
  categoryDetails: {
    category: "restaurant",
    cuisine: {
      id: "e4fabbcb-1234-4abc-8def-1234567890ab",
      code: "cantonese",
      name: "粤菜",
    },
    isHalal: false,
    isVegetarian: true,
    priceRange: 3,
  },
};

interface CategoryMappingCase {
  name: string;
  generated: PublicPoiDetail["categoryDetails"];
  expected: PoiCategoryDetails;
}

const categoryMappingCases: readonly CategoryMappingCase[] = [
  {
    name: "attraction",
    generated: {
      category: "attraction",
      type: {
        id: "11111111-1234-4abc-8def-1234567890ab",
        code: "garden",
        name: "Garden",
      },
      recommendedDurationMinutes: 135,
    },
    expected: {
      category: "attraction",
      type: {
        id: "11111111-1234-4abc-8def-1234567890ab",
        code: "garden",
        name: "Garden",
      },
      recommendedDurationMinutes: 135,
    },
  },
  {
    name: "restaurant",
    generated: {
      category: "restaurant",
      cuisine: {
        id: "22222222-1234-4abc-8def-1234567890ab",
        code: "teochew",
        name: "Teochew",
      },
      isHalal: false,
      isVegetarian: true,
      priceRange: 4,
    },
    expected: {
      category: "restaurant",
      cuisine: {
        id: "22222222-1234-4abc-8def-1234567890ab",
        code: "teochew",
        name: "Teochew",
      },
      isHalal: false,
      isVegetarian: true,
      priceRange: 4,
    },
  },
  {
    name: "museum",
    generated: {
      category: "museum",
      type: {
        id: "33333333-1234-4abc-8def-1234567890ab",
        code: "science",
        name: "Science",
      },
      isFree: false,
    },
    expected: {
      category: "museum",
      type: {
        id: "33333333-1234-4abc-8def-1234567890ab",
        code: "science",
        name: "Science",
      },
      isFree: false,
    },
  },
  {
    name: "shopping",
    generated: {
      category: "shopping",
      shoppingType: {
        id: "44444444-1234-4abc-8def-1234567890ab",
        code: "outlet",
        name: "Outlet",
      },
      representativeBrands: ["Brand A", "Brand B"],
      hasDiningArea: false,
      hasParking: true,
    },
    expected: {
      category: "shopping",
      shoppingType: {
        id: "44444444-1234-4abc-8def-1234567890ab",
        code: "outlet",
        name: "Outlet",
      },
      representativeBrands: ["Brand A", "Brand B"],
      hasDiningArea: false,
      hasParking: true,
    },
  },
  {
    name: "experience",
    generated: {
      category: "experience",
      experienceCategory: {
        id: "55555555-1234-4abc-8def-1234567890ab",
        code: "workshop",
        name: "Workshop",
      },
      durationMinutes: 75,
    },
    expected: {
      category: "experience",
      experienceCategory: {
        id: "55555555-1234-4abc-8def-1234567890ab",
        code: "workshop",
        name: "Workshop",
      },
      durationMinutes: 75,
    },
  },
  {
    name: "embassy",
    generated: {
      category: "embassy",
      countryCode: "PT",
      missionType: "consulate_general",
      phone: "+86-755-10000000",
      emergencyPhone: "+86-755-19999999",
      website: "https://consulate.example",
      email: "consular@example.com",
      consularHours: "Monday to Friday, 09:00–12:00",
      visaService: true,
      visaAppointmentUrl: "https://appointments.example",
    },
    expected: {
      category: "embassy",
      countryCode: "PT",
      missionType: "consulate_general",
      phone: "+86-755-10000000",
      emergencyPhone: "+86-755-19999999",
      website: "https://consulate.example",
      email: "consular@example.com",
      consularHours: "Monday to Friday, 09:00–12:00",
      visaService: true,
      visaAppointmentUrl: "https://appointments.example",
    },
  },
];

function response(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function recordingFetch(responses: readonly Response[]) {
  const calls: Array<{ input: RequestInfo | URL; init?: RequestInit }> = [];
  return {
    calls,
    fetch: async (input: RequestInfo | URL, init?: RequestInit) => {
      calls.push(init === undefined ? { input } : { input, init });
      const next = responses[calls.length - 1];
      if (!next) throw new Error("unexpected fetch");
      return next.clone();
    },
  };
}

describe("HTTP POI reader", () => {
  it("uses generated list operation with the mapped public locale and revalidation", async () => {
    const recording = recordingFetch([
      response({ items: [summary], limit: 20, nextCursor: "page-two" }),
    ]);
    const reader = createHttpPoiReader({
      baseURL: "https://api.example/",
      fetch: recording.fetch,
    });

    await expect(reader.list({ limit: 20 }, "zh-CN")).resolves.toEqual({
      kind: "ready",
      page: {
        items: [
          {
            id: poiId,
            category: "restaurant",
            locale: "zh",
            name: "深圳湾餐厅",
            summary: "海湾景观餐厅",
            city: { id: cityId, name: "深圳" },
            address: "南山区海湾路 1 号",
            location: { latitude: 22.5431, longitude: 114.0579 },
            referencePrice: { amount: "88.50", currency: "CNY" },
            cover: summary.cover,
            sortOrder: 2,
            updatedAt: "2026-08-10T12:00:00Z",
          },
        ],
        limit: 20,
        nextCursor: "page-two",
      },
    });

    expect(recording.calls).toHaveLength(1);
    const firstCall = recording.calls[0];
    if (!firstCall) throw new Error("expected a request");
    const { input, init } = firstCall;
    expect(String(input)).toBe(
      "https://api.example/api/v1/pois?limit=20&locale=zh",
    );
    expect((init as RequestInit & { next?: unknown }).next).toEqual({
      revalidate: PUBLIC_CONTENT_REVALIDATE_SECONDS,
    });
    expect(new Headers(init?.headers).get("Accept-Language")).toBe("zh");
  });

  it("maps every detail field and accepts a canonical route segment", async () => {
    const recording = recordingFetch([response(detail)]);
    const reader = createHttpPoiReader({
      baseURL: "https://api.example",
      fetch: recording.fetch,
    });

    await expect(
      reader.detail(`深圳湾餐厅-${poiId}`, "zh-CN"),
    ).resolves.toEqual({
      kind: "ready",
      page: {
        id: poiId,
        category: "restaurant",
        locale: "zh",
        name: "深圳湾餐厅",
        summary: "海湾景观餐厅",
        city: { id: cityId, name: "深圳" },
        address: "南山区海湾路 1 号",
        location: { latitude: 22.5431, longitude: 114.0579 },
        referencePrice: { amount: "88.50", currency: "CNY" },
        cover: summary.cover,
        sortOrder: 2,
        updatedAt: "2026-08-10T12:00:00Z",
        description: "完整介绍",
        seoTitle: "深圳湾餐厅 - Travel China",
        seoDescription: "深圳湾餐厅介绍",
        phone: "+86-755-12345678",
        openingPeriods: detail.openingPeriods,
        media: detail.media,
        facilities: detail.facilities,
        bestTimeToVisit: "傍晚",
        tips: "请提前预约",
        freePolicy: "儿童免费",
        collectionHighlights: "海景包厢",
        categoryDetails: detail.categoryDetails,
      },
    });
    expect(String(recording.calls[0]?.input)).toBe(
      `https://api.example/api/v1/pois/${poiId}?locale=zh`,
    );
  });

  it("accepts a percent-encoded canonical Unicode route segment", async () => {
    const reader = createHttpPoiReader({
      baseURL: "https://api.example",
      fetch: recordingFetch([response(detail)]).fetch,
    });

    await expect(
      reader.detail(`${encodeURIComponent("深圳湾餐厅")}-${poiId}`, "zh-CN"),
    ).resolves.toMatchObject({ kind: "ready" });
  });

  it.each(categoryMappingCases)(
    "maps every $name category-detail value into the page model",
    async ({ generated, expected }) => {
      const categoryDetail: PublicPoiDetail = {
        ...detail,
        poiCategory: generated.category,
        locale: "en",
        name: "Mapper Fixture",
        categoryDetails: generated,
      };
      const reader = createHttpPoiReader({
        baseURL: "https://api.example",
        fetch: recordingFetch([response(categoryDetail)]).fetch,
      });

      const outcome = await reader.detail(`Mapper-Fixture-${poiId}`, "en");

      expect(outcome.kind).toBe("ready");
      if (outcome.kind !== "ready") throw new Error("expected ready detail");
      expect(outcome.page.category).toBe(generated.category);
      expect(outcome.page.categoryDetails).toEqual(expected);
    },
  );

  it("keeps absent optional fields absent and maps no-cover empty-media content", async () => {
    const minimalDetail: PublicPoiDetail = {
      id: poiId,
      objectKind: "poi",
      poiCategory: "attraction",
      locale: "en",
      name: "Minimal Attraction",
      city: { id: cityId, name: "Shenzhen" },
      sortOrder: 9,
      updatedAt: "2026-08-11T08:00:00Z",
      description: "Only required detail content",
      seoTitle: "Minimal Attraction",
      seoDescription: "Minimal attraction description",
      openingPeriods: [],
      media: [],
      facilities: [],
      categoryDetails: {
        category: "attraction",
        type: {
          id: "66666666-1234-4abc-8def-1234567890ab",
          code: "park",
          name: "Park",
        },
      },
    };
    const reader = createHttpPoiReader({
      baseURL: "https://api.example",
      fetch: recordingFetch([response(minimalDetail)]).fetch,
    });

    await expect(
      reader.detail(`Minimal-Attraction-${poiId}`, "en"),
    ).resolves.toEqual({
      kind: "ready",
      page: {
        id: poiId,
        category: "attraction",
        locale: "en",
        name: "Minimal Attraction",
        city: { id: cityId, name: "Shenzhen" },
        sortOrder: 9,
        updatedAt: "2026-08-11T08:00:00Z",
        description: "Only required detail content",
        seoTitle: "Minimal Attraction",
        seoDescription: "Minimal attraction description",
        openingPeriods: [],
        media: [],
        facilities: [],
        categoryDetails: {
          category: "attraction",
          type: {
            id: "66666666-1234-4abc-8def-1234567890ab",
            code: "park",
            name: "Park",
          },
        },
      },
    });
  });

  it("redirects a valid stale slug without leaking it into the canonical URL", async () => {
    const reader = createHttpPoiReader({
      baseURL: "https://api.example",
      fetch: recordingFetch([response(detail)]).fetch,
    });

    await expect(reader.detail(`old-name-${poiId}`, "zh-CN")).resolves.toEqual({
      kind: "redirect",
      canonicalHref: `/zh-CN/pois/深圳湾餐厅-${poiId}`,
    });
  });

  it("does not request a malformed detail route", async () => {
    const recording = recordingFetch([]);
    const reader = createHttpPoiReader({
      baseURL: "https://api.example",
      fetch: recording.fetch,
    });

    await expect(reader.detail("not-a-route", "en")).resolves.toEqual({
      kind: "not-found",
    });
    expect(recording.calls).toHaveLength(0);
  });

  it.each([
    [400, "invalid-query"],
    [404, "not-found"],
  ] as const)("maps HTTP %s to %s", async (status, kind) => {
    const reader = createHttpPoiReader({
      baseURL: "https://api.example",
      fetch: recordingFetch([
        response(
          {
            requestId: "request-id",
            code: "bad_request",
            messageKey: "errors.badRequest",
            fieldErrors: [{ field: "limit", code: "invalid" }],
            retryable: false,
          },
          status,
        ),
      ]).fetch,
    });

    if (status === 400) {
      await expect(reader.list({ limit: 20 }, "en")).resolves.toEqual({
        kind,
        field: "limit",
      });
    } else {
      await expect(reader.detail(`name-${poiId}`, "en")).resolves.toEqual({
        kind,
      });
    }
  });

  it("maps server and network failures to an unavailable outcome", async () => {
    const serverReader = createHttpPoiReader({
      baseURL: "https://api.example",
      fetch: recordingFetch([
        response(
          {
            requestId: "request-id",
            code: "unavailable",
            messageKey: "errors.unavailable",
            fieldErrors: [],
            retryable: true,
          },
          503,
        ),
      ]).fetch,
    });
    const networkReader = createHttpPoiReader({
      baseURL: "https://api.example",
      fetch: async () => {
        throw new TypeError("network down");
      },
    });

    await expect(serverReader.list({ limit: 20 }, "en")).resolves.toEqual({
      kind: "unavailable",
      retryable: true,
    });
    await expect(networkReader.list({ limit: 20 }, "en")).resolves.toEqual({
      kind: "unavailable",
      retryable: true,
    });
  });

  it("relies on generated operations instead of handwritten public POI paths", async () => {
    const source = await readFile(
      resolve(process.cwd(), "features/poi/http-adapter.ts"),
      "utf8",
    );

    expect(source).toContain('from "@travel-china/api-client"');
    expect(source).not.toContain("/api/v1/pois");
  });
});
