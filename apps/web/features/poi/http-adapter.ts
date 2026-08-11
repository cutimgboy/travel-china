import {
  ApiError,
  getPoi,
  listPois,
  serverRequestOptions,
} from "@travel-china/api-client";

import { toPublicLocale } from "../../lib/i18n/locales";
import type { WebLocale } from "../../lib/i18n/locales";
import { canonicalPoiHref, parsePoiRouteSegment } from "./slug";
import type {
  NamedReference,
  PoiCategoryDetails,
  PoiDetailOutcome,
  PoiDetailPage,
  PoiListItem,
  PoiListOutcome,
  PoiListQuery,
  PoiMedia,
  PoiReader,
} from "./model";

export const PUBLIC_CONTENT_REVALIDATE_SECONDS = 300;

type GeneratedListResponse = Awaited<ReturnType<typeof listPois>>;
type GeneratedSummary = Extract<
  GeneratedListResponse,
  { status: 200 }
>["data"]["items"][number];
type GeneratedDetailResponse = Awaited<ReturnType<typeof getPoi>>;
type GeneratedDetail = Extract<
  GeneratedDetailResponse,
  { status: 200 }
>["data"];
type GeneratedCategoryDetails = GeneratedDetail["categoryDetails"];
type GeneratedMedia = NonNullable<GeneratedDetail["cover"]>;

interface HttpPoiReaderOptions {
  baseURL: string;
  fetch?: typeof globalThis.fetch;
}

export function createHttpPoiReader(options: HttpPoiReaderOptions): PoiReader {
  const fetch = fetchWithRevalidation(options.fetch ?? globalThis.fetch);

  return {
    async list(query, locale) {
      try {
        const response = await listPois(
          listParameters(query, locale),
          requestOptions(options.baseURL, locale, fetch),
        );
        if (response.status !== 200)
          return { kind: "unavailable", retryable: false };
        return {
          kind: "ready",
          page: {
            items: response.data.items.map(mapSummary),
            limit: response.data.limit,
            ...(response.data.nextCursor === undefined
              ? {}
              : { nextCursor: response.data.nextCursor }),
          },
        };
      } catch (error) {
        return listFailure(error);
      }
    },

    async detail(routeSegment, locale) {
      const route = parsePoiRouteSegment(routeSegment);
      if (!route) return { kind: "not-found" };

      try {
        const response = await getPoi(
          route.id,
          { locale: toPublicLocale(locale) },
          requestOptions(options.baseURL, locale, fetch),
        );
        if (response.status !== 200) return { kind: "not-found" };
        const page = mapDetail(response.data);
        const canonicalHref = canonicalPoiHref(locale, page.id, page.name);
        if (
          routeSegment !==
          canonicalHref.slice(canonicalHref.lastIndexOf("/") + 1)
        ) {
          return { kind: "redirect", canonicalHref };
        }
        return { kind: "ready", page };
      } catch (error) {
        return detailFailure(error);
      }
    },
  };
}

function listParameters(query: PoiListQuery, locale: WebLocale) {
  return {
    limit: query.limit,
    locale: toPublicLocale(locale),
    ...(query.cursor === undefined ? {} : { cursor: query.cursor }),
    ...(query.cityId === undefined ? {} : { cityId: query.cityId }),
    ...(query.category === undefined ? {} : { category: query.category }),
    ...(query.cuisineId === undefined ? {} : { cuisineId: query.cuisineId }),
    ...(query.facilityId === undefined ? {} : { facilityId: query.facilityId }),
    ...(query.latitude === undefined ? {} : { latitude: query.latitude }),
    ...(query.longitude === undefined ? {} : { longitude: query.longitude }),
    ...(query.radiusMeters === undefined
      ? {}
      : { radiusMeters: query.radiusMeters }),
  };
}

function requestOptions(
  baseURL: string,
  locale: WebLocale,
  fetch: typeof globalThis.fetch,
) {
  return serverRequestOptions({
    baseURL,
    locale: toPublicLocale(locale),
    fetch,
  });
}

function fetchWithRevalidation(
  fetch: typeof globalThis.fetch,
): typeof globalThis.fetch {
  return (input, init) =>
    fetch(input, {
      ...init,
      next: { revalidate: PUBLIC_CONTENT_REVALIDATE_SECONDS },
    } as RequestInit);
}

function listFailure(error: unknown): PoiListOutcome {
  if (error instanceof ApiError && error.status === 400) {
    return {
      kind: "invalid-query",
      field: error.payload.fieldErrors[0]?.field ?? "query",
    };
  }
  return unavailable(error);
}

function detailFailure(error: unknown): PoiDetailOutcome {
  if (error instanceof ApiError && error.status === 404)
    return { kind: "not-found" };
  return unavailable(error);
}

function unavailable(error: unknown): {
  kind: "unavailable";
  retryable: boolean;
} {
  if (error instanceof ApiError) {
    return { kind: "unavailable", retryable: error.payload.retryable };
  }
  return { kind: "unavailable", retryable: true };
}

function mapSummary(value: GeneratedSummary): PoiListItem {
  return {
    id: value.id,
    category: value.poiCategory,
    locale: value.locale,
    name: value.name,
    ...(value.summary === undefined ? {} : { summary: value.summary }),
    city: { id: value.city.id, name: value.city.name },
    ...(value.address === undefined ? {} : { address: value.address }),
    ...(value.location === undefined
      ? {}
      : {
          location: {
            latitude: value.location.latitude,
            longitude: value.location.longitude,
          },
        }),
    ...(value.referencePrice === undefined
      ? {}
      : {
          referencePrice: {
            amount: value.referencePrice.amount,
            currency: value.referencePrice.currency,
          },
        }),
    ...(value.cover === undefined ? {} : { cover: mapMedia(value.cover) }),
    sortOrder: value.sortOrder,
    updatedAt: value.updatedAt,
  };
}

function mapDetail(value: GeneratedDetail): PoiDetailPage {
  return {
    ...mapSummary(value),
    description: value.description,
    seoTitle: value.seoTitle,
    seoDescription: value.seoDescription,
    ...(value.phone === undefined ? {} : { phone: value.phone }),
    openingPeriods: value.openingPeriods.map((period) => ({
      weekday: period.weekday,
      opensAt: period.opensAt,
      closesAt: period.closesAt,
      crossesMidnight: period.crossesMidnight,
      ...(period.validFrom === undefined
        ? {}
        : { validFrom: period.validFrom }),
      ...(period.validUntil === undefined
        ? {}
        : { validUntil: period.validUntil }),
    })),
    media: value.media.map(mapMedia),
    facilities: value.facilities.map(mapReference),
    ...(value.bestTimeToVisit === undefined
      ? {}
      : { bestTimeToVisit: value.bestTimeToVisit }),
    ...(value.tips === undefined ? {} : { tips: value.tips }),
    ...(value.freePolicy === undefined ? {} : { freePolicy: value.freePolicy }),
    ...(value.collectionHighlights === undefined
      ? {}
      : { collectionHighlights: value.collectionHighlights }),
    categoryDetails: mapCategoryDetails(value.categoryDetails),
  };
}

function mapMedia(value: GeneratedMedia): PoiMedia {
  return {
    mediaAssetId: value.mediaAssetId,
    purpose: value.purpose,
    sortOrder: value.sortOrder,
    url: value.url,
    ...(value.width === undefined ? {} : { width: value.width }),
    ...(value.height === undefined ? {} : { height: value.height }),
    altText: value.altText,
  };
}

function mapReference(value: {
  id: string;
  code: string;
  name: string;
}): NamedReference {
  return { id: value.id, code: value.code, name: value.name };
}

function mapCategoryDetails(
  value: GeneratedCategoryDetails,
): PoiCategoryDetails {
  switch (value.category) {
    case "attraction":
      return {
        category: value.category,
        type: mapReference(value.type),
        ...(value.recommendedDurationMinutes === undefined
          ? {}
          : { recommendedDurationMinutes: value.recommendedDurationMinutes }),
      };
    case "restaurant":
      return {
        category: value.category,
        cuisine: mapReference(value.cuisine),
        ...(value.isHalal === undefined ? {} : { isHalal: value.isHalal }),
        ...(value.isVegetarian === undefined
          ? {}
          : { isVegetarian: value.isVegetarian }),
        ...(value.priceRange === undefined
          ? {}
          : { priceRange: value.priceRange }),
      };
    case "museum":
      return {
        category: value.category,
        type: mapReference(value.type),
        isFree: value.isFree,
      };
    case "shopping":
      return {
        category: value.category,
        shoppingType: mapReference(value.shoppingType),
        representativeBrands: [...value.representativeBrands],
        ...(value.hasDiningArea === undefined
          ? {}
          : { hasDiningArea: value.hasDiningArea }),
        ...(value.hasParking === undefined
          ? {}
          : { hasParking: value.hasParking }),
      };
    case "experience":
      return {
        category: value.category,
        experienceCategory: mapReference(value.experienceCategory),
        ...(value.durationMinutes === undefined
          ? {}
          : { durationMinutes: value.durationMinutes }),
      };
    case "embassy":
      return {
        category: value.category,
        countryCode: value.countryCode,
        missionType: value.missionType,
        ...(value.phone === undefined ? {} : { phone: value.phone }),
        ...(value.emergencyPhone === undefined
          ? {}
          : { emergencyPhone: value.emergencyPhone }),
        ...(value.website === undefined ? {} : { website: value.website }),
        ...(value.email === undefined ? {} : { email: value.email }),
        ...(value.consularHours === undefined
          ? {}
          : { consularHours: value.consularHours }),
        visaService: value.visaService,
        ...(value.visaAppointmentUrl === undefined
          ? {}
          : { visaAppointmentUrl: value.visaAppointmentUrl }),
      };
  }
}
