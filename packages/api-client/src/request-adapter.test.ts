import { createPoi, getAdminPoi } from "./generated/admin/index.ts";
import type { CreatePoiRequest } from "./generated/admin/model/index.ts";
import { browserRequestOptions } from "./browser-client.ts";
import { ApiError } from "./errors.ts";
import { serverRequestOptions } from "./server-client.ts";

const poiID = "00000000-0000-4000-8000-000000000001";
const cityID = "00000000-0000-4000-8000-000000000002";
const cuisineID = "00000000-0000-4000-8000-000000000003";

await testBrowserAdapterPassesGeneratedRequestThroughContext();
await testServerAdapterUsesAbsoluteURLAndForwardsHeaders();
await testGeneratedOperationsNormalizeAPIErrorResponses();

async function testBrowserAdapterPassesGeneratedRequestThroughContext(): Promise<void> {
  let observedURL = "";
  let observedInit: RequestInit | undefined;
  const fetch = async (
    input: RequestInfo | URL,
    init?: RequestInit,
  ): Promise<Response> => {
    observedURL = String(input);
    observedInit = init;
    return jsonResponse(201, representativePoi());
  };

  await createPoi(
    representativeCreateRequest(),
    {
      "Idempotency-Key": "create-poi-1",
      "X-CSRF-Token": "csrf-create-poi-1",
    },
    browserRequestOptions({
      baseURL: "https://web.example.test/",
      locale: "zh",
      requestId: "req-browser",
      fetch,
    }),
  );

  equal(
    observedURL,
    "https://web.example.test/api/admin/v1/pois",
    "browser URL",
  );
  equal(observedInit?.credentials, "include", "browser credentials");
  const headers = new Headers(observedInit?.headers);
  equal(headers.get("Accept-Language"), "zh", "browser locale");
  equal(headers.get("X-Request-ID"), "req-browser", "browser request ID");
  equal(
    headers.get("Idempotency-Key"),
    "create-poi-1",
    "browser idempotency key",
  );
  equal(headers.get("X-CSRF-Token"), "csrf-create-poi-1", "browser CSRF token");
}

async function testServerAdapterUsesAbsoluteURLAndForwardsHeaders(): Promise<void> {
  let observedURL = "";
  let observedInit: RequestInit | undefined;
  const fetch = async (
    input: RequestInfo | URL,
    init?: RequestInit,
  ): Promise<Response> => {
    observedURL = String(input);
    observedInit = init;
    return jsonResponse(200, representativePoi());
  };

  await getAdminPoi(
    poiID,
    serverRequestOptions({
      baseURL: "https://api.internal.test",
      cookie: "travel_china_admin_session=session-token",
      locale: "en",
      requestId: "req-server",
      traceparent: "00-0123456789abcdef0123456789abcdef-0123456789abcdef-01",
      fetch,
    }),
  );

  equal(
    observedURL,
    `https://api.internal.test/api/admin/v1/pois/${poiID}`,
    "server URL",
  );
  const headers = new Headers(observedInit?.headers);
  equal(
    headers.get("Cookie"),
    "travel_china_admin_session=session-token",
    "server cookie",
  );
  equal(headers.get("Accept-Language"), "en", "server locale");
  equal(headers.get("X-Request-ID"), "req-server", "server request ID");
  equal(
    headers.get("traceparent"),
    "00-0123456789abcdef0123456789abcdef-0123456789abcdef-01",
    "server trace",
  );
}

async function testGeneratedOperationsNormalizeAPIErrorResponses(): Promise<void> {
  const fetch = async (): Promise<Response> =>
    jsonResponse(422, {
      requestId: "req-error",
      code: "POI_CUISINE_INVALID",
      messageKey: "errors.poiCuisineInvalid",
      fieldErrors: [{ field: "categoryDetails.cuisineId", code: "invalid" }],
      retryable: false,
    });

  let caught: unknown;
  try {
    await createPoi(
      representativeCreateRequest(),
      {
        "Idempotency-Key": "create-poi-error",
        "X-CSRF-Token": "csrf-create-poi-error",
      },
      browserRequestOptions({ baseURL: "https://web.example.test", fetch }),
    );
  } catch (error) {
    caught = error;
  }

  if (!(caught instanceof ApiError)) {
    throw new Error(`expected ApiError, received ${String(caught)}`);
  }
  equal(caught.status, 422, "normalized error status");
  equal(caught.payload.code, "POI_CUISINE_INVALID", "normalized error code");
}

function representativeCreateRequest(): CreatePoiRequest {
  return {
    cityId: cityID,
    category: "restaurant",
    translations: [
      {
        locale: "en",
        name: "Example Restaurant",
        seoTitle: "Example",
        seoDescription: "Example description",
      },
    ],
    categoryDetails: {
      category: "restaurant",
      cuisineId: cuisineID,
      isHalal: false,
      isVegetarian: true,
      priceRange: 3,
    },
  };
}

function representativePoi(): Record<string, unknown> {
  return {
    id: poiID,
    objectKind: "poi",
    cityId: cityID,
    category: "restaurant",
    status: "draft",
    version: 1,
    translation: {
      locale: "en",
      name: "Example Restaurant",
      seoTitle: "Example",
      seoDescription: "Example description",
    },
    translations: [
      {
        locale: "en",
        name: "Example Restaurant",
        seoTitle: "Example",
        seoDescription: "Example description",
      },
    ],
    openingPeriods: [],
    media: [],
    facilityIds: [],
    categoryDetails: {
      category: "restaurant",
      cuisineId: cuisineID,
      isHalal: false,
      isVegetarian: true,
      priceRange: 3,
    },
    createdAt: "2026-08-10T00:00:00Z",
    updatedAt: "2026-08-10T00:00:00Z",
  };
}

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function equal(actual: unknown, want: unknown, label: string): void {
  if (actual !== want) {
    throw new Error(`${label} = ${String(actual)}, want ${String(want)}`);
  }
}
