import { ApiError } from "@travel-china/api-client/errors";
import { createEmptyPoiEditorDraft } from "../../features/poi-management/poi-editor-draft";
import { describe, expect, it } from "vitest";

import { GeneratedPoiAdminGateway } from "./generated-poi-admin-gateway";
import { configuredPoiApiOrigin } from "./poi-api-proxy";

const poiId = "90000000-0000-5000-8000-000000000001";
const cityId = "60000000-0000-5000-8000-000000000001";

function detail(version = 1, status: "draft" | "online" | "offline" = "draft") {
  return {
    category: "attraction",
    categoryDetails: { category: "attraction", recommendedDurationMinutes: 90 },
    cityId,
    createdAt: "2026-08-11T08:00:00Z",
    facilityIds: ["50000000-0000-5000-8000-000000000001"],
    id: poiId,
    media: [],
    objectKind: "poi",
    openingPeriods: [],
    referencePrice: { amount: "88.50", currency: "CNY" },
    sortOrder: 7,
    status,
    translation: { locale: "zh", name: "故宫" },
    translations: [
      {
        address: "景山前街 4 号",
        description: "世界文化遗产",
        locale: "zh",
        name: "故宫",
        seoDescription: "故宫参观指南",
        seoTitle: "故宫",
      },
    ],
    updatedAt: "2026-08-11T09:00:00Z",
    version,
  };
}

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    headers: { "Content-Type": "application/json" },
    status,
  });
}

describe("GeneratedPoiAdminGateway", () => {
  it("uses the exact generated list URL, same-origin cookies, request ID, and maps server totals", async () => {
    const calls: Array<{ input: RequestInfo | URL; init?: RequestInit }> = [];
    const fetch: typeof globalThis.fetch = async (input, init) => {
      calls.push({ input, ...(init === undefined ? {} : { init }) });
      return jsonResponse({
        items: [
          {
            category: "attraction",
            cityId,
            createdAt: "2026-08-11T08:00:00Z",
            id: poiId,
            objectKind: "poi",
            sortOrder: 7,
            status: "draft",
            translation: { locale: "zh", name: "故宫" },
            updatedAt: "2026-08-11T09:00:00Z",
            version: 3,
          },
        ],
        limit: 20,
        nextCursor: "next-token",
        overview: {
          all: 42,
          draft: 9,
          offline: 4,
          online: 25,
          translationMissing: 4,
        },
        total: 9,
      });
    };
    const gateway = new GeneratedPoiAdminGateway({
      fetch,
      requestIdFactory: () => "req-list",
    });

    const page = await gateway.list({
      category: "attraction",
      cityId,
      cursor: "opaque cursor",
      dictionaryId: "10000000-0000-5000-8000-000000000001",
      facilityId: "50000000-0000-5000-8000-000000000001",
      keyword: "故宫",
      sort: "updatedAt",
      status: "draft",
    });

    expect(String(calls[0]?.input)).toBe(
      "/api/admin/v1/pois?cursor=opaque+cursor&cityId=60000000-0000-5000-8000-000000000001&category=attraction&status=draft&keyword=%E6%95%85%E5%AE%AB&dictionaryId=10000000-0000-5000-8000-000000000001&facilityId=50000000-0000-5000-8000-000000000001&sort=updatedAt",
    );
    expect(calls[0]?.init?.credentials).toBe("include");
    expect(new Headers(calls[0]?.init?.headers).get("X-Request-ID")).toBe(
      "req-list",
    );
    expect(page).toEqual({
      items: [
        {
          category: "attraction",
          cityId,
          id: poiId,
          name: "故宫",
          sortOrder: 7,
          status: "draft",
          updatedAt: "2026-08-11T09:00:00Z",
          version: 3,
        },
      ],
      nextCursor: "next-token",
      overview: {
        all: 42,
        draft: 9,
        offline: 4,
        online: 25,
        translationMissing: 4,
      },
      total: 9,
    });
  });

  it("maps generated detail DTOs into the editor draft", async () => {
    const gateway = new GeneratedPoiAdminGateway({
      fetch: async () => jsonResponse(detail(6, "online")),
      requestIdFactory: () => "req-detail",
    });

    const record = await gateway.loadEditor(poiId);

    expect(record).toMatchObject({ id: poiId, status: "online", version: 6 });
    expect(record.draft).toMatchObject({
      categoryDetails: {
        category: "attraction",
        recommendedDurationMinutes: "90",
      },
      cityId,
      referencePrice: "88.50",
      sortOrder: "7",
      translations: {
        zh: {
          address: "景山前街 4 号",
          description: "世界文化遗产",
          name: "故宫",
        },
      },
    });
  });

  it("chains base, translations, media, and facilities with the latest version", async () => {
    const calls: Array<{ input: RequestInfo | URL; init?: RequestInit }> = [];
    let version = 1;
    const fetch: typeof globalThis.fetch = async (input, init) => {
      calls.push({ input, ...(init === undefined ? {} : { init }) });
      version += 1;
      return jsonResponse(detail(version));
    };
    const gateway = new GeneratedPoiAdminGateway({
      fetch,
      requestIdFactory: () => `req-save-${calls.length + 1}`,
    });
    const draft = createEmptyPoiEditorDraft("attraction");
    draft.cityId = cityId;
    draft.sortOrder = "7";
    draft.translations.zh.name = "故宫";

    const result = await gateway.saveDraft({
      draft,
      idempotencyKey: "save-key",
      poiId,
      version: 1,
    });

    expect(
      calls.map((call) => [call.init?.method, String(call.input)]),
    ).toEqual([
      ["PUT", `/api/admin/v1/pois/${poiId}`],
      ["PUT", `/api/admin/v1/pois/${poiId}/translations`],
      ["PUT", `/api/admin/v1/pois/${poiId}/media`],
      ["PUT", `/api/admin/v1/pois/${poiId}/facilities`],
    ]);
    expect(
      calls.map((call) => JSON.parse(String(call.init?.body)).version),
    ).toEqual([1, 2, 3, 4]);
    for (const [index, call] of calls.entries()) {
      const headers = new Headers(call.init?.headers);
      expect(headers.get("Idempotency-Key")).toBe("save-key");
      expect(headers.get("X-Request-ID")).toBe(`req-save-${index + 1}`);
      expect(call.init?.credentials).toBe("include");
    }
    expect(result.version).toBe(5);
  });

  it.each([
    [401, "unauthorized"],
    [403, "forbidden"],
    [404, "notFound"],
    [409, "conflict"],
    [422, "validation"],
    [500, "service"],
  ] as const)("maps HTTP %s to stable %s failure", async (status, kind) => {
    const fetch: typeof globalThis.fetch = async () =>
      jsonResponse(
        {
          code: "TEST_FAILURE",
          fieldErrors:
            status === 422
              ? [{ code: "required", field: "translations.zh.name" }]
              : [],
          messageKey: "errors.test",
          requestId: `req-${status}`,
          retryable: status === 500,
        },
        status,
      );
    const gateway = new GeneratedPoiAdminGateway({ fetch });

    await expect(
      gateway.softDelete({ idempotencyKey: "delete-key", poiId, version: 3 }),
    ).rejects.toMatchObject({ kind, requestId: `req-${status}` });
  });

  it("never leaks the generated ApiError through the feature boundary", async () => {
    const error = new ApiError(500, {
      code: "TEST",
      fieldErrors: [],
      messageKey: "errors.test",
      requestId: "req-api-error",
      retryable: true,
    });
    const gateway = new GeneratedPoiAdminGateway({
      fetch: async () => {
        throw error;
      },
    });

    await expect(gateway.list({ sort: "sortOrder" })).rejects.toEqual({
      kind: "service",
      requestId: "req-api-error",
      retryable: true,
    });
  });
});

describe("configuredPoiApiOrigin", () => {
  it("rejects missing production deployment configuration", () => {
    expect(() => configuredPoiApiOrigin({ NODE_ENV: "production" })).toThrow(
      /TRAVEL_CHINA_API_ORIGIN is required/,
    );
  });

  it("accepts only a bare HTTP(S) origin", () => {
    expect(
      configuredPoiApiOrigin({
        NODE_ENV: "production",
        TRAVEL_CHINA_API_ORIGIN: "https://api.travel-china.example",
      }),
    ).toBe("https://api.travel-china.example");
    expect(() =>
      configuredPoiApiOrigin({
        NODE_ENV: "production",
        TRAVEL_CHINA_API_ORIGIN: "https://api.travel-china.example/v1",
      }),
    ).toThrow(/only an HTTP\(S\) origin/);
  });
});
