import { ApiError } from "@travel-china/api-client/errors";
import { createEmptyPoiEditorDraft } from "../../features/poi-management/poi-editor-draft";
import { poiEditorDraftSchema } from "../../features/poi-management/poi-editor-schema";
import { requiresPoiApiOrigin } from "../../next.config";
import {
  PHASE_PRODUCTION_BUILD,
  PHASE_PRODUCTION_SERVER,
} from "next/constants";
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

function currentSession(csrfToken = "v1.current-session-csrf") {
  return {
    absoluteExpiresAt: "2026-08-13T18:00:00Z",
    admin: {
      authVersion: 1,
      displayName: "运营员甲",
      id: "80000000-0000-5000-8000-000000000001",
      roleCodes: ["poi_editor"],
      roleIds: ["81000000-0000-5000-8000-000000000001"],
    },
    csrfToken,
    idleExpiresAt: "2026-08-13T12:30:00Z",
    permissions: ["poi.create"],
    sessionId: "82000000-0000-5000-8000-000000000001",
  };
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
    expect(calls[0]?.init?.cache).toBe("no-store");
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

  it("round-trips ISO opening weekdays and optional validity dates", async () => {
    const response = detail(6, "online") as Omit<
      ReturnType<typeof detail>,
      "openingPeriods"
    > & {
      openingPeriods: Array<{
        closesAt: string;
        crossesMidnight: boolean;
        opensAt: string;
        validFrom: string;
        validUntil: string;
        weekday: number;
      }>;
    };
    response.openingPeriods = [
      {
        closesAt: "17:00",
        crossesMidnight: false,
        opensAt: "09:00",
        validFrom: "2026-08-01",
        validUntil: "2026-12-31",
        weekday: 7,
      },
    ];
    const gateway = new GeneratedPoiAdminGateway({
      fetch: async () => jsonResponse(response),
    });

    const record = await gateway.loadEditor(poiId);

    expect(record.draft.openingPeriods).toEqual([
      {
        closesAt: "17:00",
        crossesMidnight: false,
        opensAt: "09:00",
        validFrom: "2026-08-01",
        validUntil: "2026-12-31",
        weekday: 7,
      },
    ]);
    expect(poiEditorDraftSchema.safeParse(record.draft).success).toBe(true);
  });

  it("loads the current in-memory CSRF token before an atomic create request", async () => {
    const calls: Array<{ input: RequestInfo | URL; init?: RequestInit }> = [];
    const gateway = new GeneratedPoiAdminGateway({
      fetch: async (input, init) => {
        calls.push({ input, ...(init === undefined ? {} : { init }) });
        if (String(input) === "/api/admin/v1/auth/session") {
          return jsonResponse(currentSession());
        }
        return jsonResponse(detail(), 201);
      },
    });
    const draft = createEmptyPoiEditorDraft("attraction");
    draft.cityId = cityId;
    draft.translations.zh.name = "故宫";
    draft.facilityIds = ["50000000-0000-5000-8000-000000000001"];
    draft.media = [
      {
        altTextByLocale: Object.fromEntries(
          [
            "en",
            "zh",
            "zh-TW",
            "ja",
            "ko",
            "vi",
            "th",
            "ms",
            "fr",
            "it",
            "id",
            "ru",
            "pt",
          ].map((locale) => [locale, `${locale} alt`]),
        ) as (typeof draft.media)[number]["altTextByLocale"],
        mediaAssetId: "70000000-0000-5000-8000-000000000001",
        purpose: "cover",
        sortOrder: 0,
      },
    ];

    await gateway.createDraft(draft, "create-key");

    expect(calls.map((call) => String(call.input))).toEqual([
      "/api/admin/v1/auth/session",
      "/api/admin/v1/pois",
    ]);
    expect(JSON.parse(String(calls[1]?.init?.body))).toMatchObject({
      facilityIds: draft.facilityIds,
      media: [
        {
          mediaAssetId: "70000000-0000-5000-8000-000000000001",
          purpose: "cover",
          sortOrder: 0,
        },
      ],
    });
    expect(new Headers(calls[1]?.init?.headers).get("X-CSRF-Token")).toBe(
      "v1.current-session-csrf",
    );
  });

  it("projects every status-log page from server actor and transition facts", async () => {
    const calls: string[] = [];
    const gateway = new GeneratedPoiAdminGateway({
      fetch: async (input) => {
        calls.push(String(input));
        if (calls.length === 1) {
          return jsonResponse({
            items: [
              {
                action: "published",
                actorName: "运营员甲",
                afterStatus: "online",
                afterVersion: 3,
                beforeStatus: "draft",
                beforeVersion: 2,
                occurredAt: "2026-08-12T08:00:00Z",
                poiId,
                requestId: "req-published",
              },
            ],
            limit: 100,
            nextCursor: "older-log",
          });
        }
        return jsonResponse({
          items: [
            {
              action: "created",
              actorName: "运营员乙",
              afterStatus: "draft",
              afterVersion: 1,
              beforeVersion: 0,
              occurredAt: "2026-08-11T08:00:00Z",
              poiId,
              requestId: "req-created",
            },
          ],
          limit: 100,
        });
      },
    });

    const entries = await gateway.loadStatusLog(poiId);

    expect(calls).toEqual([
      `/api/admin/v1/pois/${poiId}/status-log?limit=100`,
      `/api/admin/v1/pois/${poiId}/status-log?limit=100&cursor=older-log`,
    ]);
    expect(entries).toEqual([
      {
        actorName: "运营员甲",
        afterVersion: 3,
        at: "2026-08-12T08:00:00Z",
        beforeVersion: 2,
        fromStatus: "draft",
        requestId: "req-published",
        toStatus: "online",
      },
      {
        actorName: "运营员乙",
        afterVersion: 1,
        at: "2026-08-11T08:00:00Z",
        beforeVersion: 0,
        requestId: "req-created",
        toStatus: "draft",
      },
    ]);
  });

  it("loads every editor-reference page and retains dictionary category applicability", async () => {
    const calls: string[] = [];
    const gateway = new GeneratedPoiAdminGateway({
      fetch: async (input) => {
        calls.push(String(input));
        if (String(input).includes("poi-dictionaries")) {
          return jsonResponse({
            items: [
              {
                active: true,
                applicableCategories: ["attraction", "museum"],
                code: "museum",
                id: "10000000-0000-5000-8000-000000000001",
                kind: "type",
                name: "博物馆类型",
              },
            ],
            limit: 100,
          });
        }
        if (!String(input).includes("cursor=")) {
          return jsonResponse({
            items: [
              {
                id: cityId,
                kind: "city",
                name: "北京",
              },
            ],
            limit: 100,
            nextCursor: "next-reference",
          });
        }
        return jsonResponse({
          items: [
            {
              id: "70000000-0000-5000-8000-000000000001",
              kind: "media_asset",
              name: "media/forbidden-city.jpg",
            },
          ],
          limit: 100,
        });
      },
    });

    const dictionaries = await gateway.loadEditorOptions();

    expect(calls).toEqual([
      "/api/admin/v1/poi-dictionaries?locale=zh&limit=100",
      "/api/admin/v1/poi-editor-references?locale=zh&limit=100",
      "/api/admin/v1/poi-editor-references?locale=zh&limit=100&cursor=next-reference",
    ]);
    expect(dictionaries.cities).toEqual([{ label: "北京", value: cityId }]);
    expect(dictionaries.mediaAssets).toEqual([
      {
        label: "media/forbidden-city.jpg",
        value: "70000000-0000-5000-8000-000000000001",
      },
    ]);
    expect(dictionaries.poiTypes).toEqual([
      {
        applicableCategories: ["attraction", "museum"],
        disabled: false,
        label: "博物馆类型",
        value: "10000000-0000-5000-8000-000000000001",
      },
    ]);
  });

  it("chains base, translations, media, and facilities with the latest version", async () => {
    const calls: Array<{ input: RequestInfo | URL; init?: RequestInit }> = [];
    let version = 1;
    const fetch: typeof globalThis.fetch = async (input, init) => {
      calls.push({ input, ...(init === undefined ? {} : { init }) });
      if (String(input) === "/api/admin/v1/auth/session") {
        return jsonResponse(currentSession("v1.save-session-csrf"));
      }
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
      ["GET", "/api/admin/v1/auth/session"],
      ["PUT", `/api/admin/v1/pois/${poiId}`],
      ["PUT", `/api/admin/v1/pois/${poiId}/translations`],
      ["PUT", `/api/admin/v1/pois/${poiId}/media`],
      ["PUT", `/api/admin/v1/pois/${poiId}/facilities`],
    ]);
    expect(
      calls.slice(1).map((call) => JSON.parse(String(call.init?.body)).version),
    ).toEqual([1, 2, 3, 4]);
    for (const [index, call] of calls.slice(1).entries()) {
      const headers = new Headers(call.init?.headers);
      expect(headers.get("Idempotency-Key")).toBe("save-key");
      expect(headers.get("X-CSRF-Token")).toBe("v1.save-session-csrf");
      expect(headers.get("X-Request-ID")).toBe(`req-save-${index + 2}`);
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
    const fetch: typeof globalThis.fetch = async (input) =>
      String(input) === "/api/admin/v1/auth/session"
        ? jsonResponse(currentSession())
        : jsonResponse(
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

  it("rejects missing origin during a production build too", () => {
    expect(requiresPoiApiOrigin(PHASE_PRODUCTION_BUILD)).toBe(true);
    expect(requiresPoiApiOrigin(PHASE_PRODUCTION_SERVER)).toBe(true);
    expect(() =>
      configuredPoiApiOrigin({ NODE_ENV: "production" }, true),
    ).toThrow(/TRAVEL_CHINA_API_ORIGIN is required/);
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
