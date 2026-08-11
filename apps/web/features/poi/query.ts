import type { WebLocale } from "../../lib/i18n/locales";
import type { PoiCategory, PoiListQuery } from "./model";

const defaultLimit = 20;
const uuidPattern =
  /^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$/;
const categories = new Set<PoiCategory>([
  "attraction",
  "restaurant",
  "museum",
  "shopping",
  "experience",
  "embassy",
]);

export type ParsedPoiListQuery =
  | { kind: "ready"; query: PoiListQuery }
  | { kind: "invalid-query"; field: string };

export function parsePoiListQuery(
  searchParams: URLSearchParams,
): ParsedPoiListQuery {
  const limit = parseOptionalInteger(searchParams, "limit");
  if (limit.kind === "invalid") return invalid(limit.field);
  if (limit.value !== undefined && (limit.value < 1 || limit.value > 100)) {
    return invalid("limit");
  }

  const cursor = parseOptionalString(searchParams, "cursor");
  if (cursor.kind === "invalid") return invalid(cursor.field);

  const cityId = parseOptionalUuid(searchParams, "city");
  if (cityId.kind === "invalid") return invalid(cityId.field);
  const cuisineId = parseOptionalUuid(searchParams, "cuisine");
  if (cuisineId.kind === "invalid") return invalid(cuisineId.field);
  const facilityId = parseOptionalUuid(searchParams, "facility");
  if (facilityId.kind === "invalid") return invalid(facilityId.field);

  const category = parseOptionalCategory(searchParams);
  if (category.kind === "invalid") return invalid(category.field);
  if (
    category.value !== undefined &&
    !categories.has(category.value as PoiCategory)
  ) {
    return invalid("category");
  }

  const geo = parseGeo(searchParams);
  if (geo.kind === "invalid") return invalid(geo.field);

  return {
    kind: "ready",
    query: {
      limit: limit.value ?? defaultLimit,
      ...(cursor.value === undefined ? {} : { cursor: cursor.value }),
      ...(cityId.value === undefined ? {} : { cityId: cityId.value }),
      ...(category.value === undefined
        ? {}
        : { category: category.value as PoiCategory }),
      ...(cuisineId.value === undefined ? {} : { cuisineId: cuisineId.value }),
      ...(facilityId.value === undefined
        ? {}
        : { facilityId: facilityId.value }),
      ...(geo.value ?? {}),
    },
  };
}

export function serializePoiListQuery(query: PoiListQuery): string {
  const params = new URLSearchParams();
  params.set("limit", String(query.limit));
  if (query.cursor !== undefined) params.set("cursor", query.cursor);
  if (query.cityId !== undefined) params.set("city", query.cityId);
  if (query.category !== undefined) params.set("category", query.category);
  if (query.cuisineId !== undefined) params.set("cuisine", query.cuisineId);
  if (query.facilityId !== undefined) params.set("facility", query.facilityId);
  if (query.latitude !== undefined)
    params.set("latitude", String(query.latitude));
  if (query.longitude !== undefined)
    params.set("longitude", String(query.longitude));
  if (query.radiusMeters !== undefined)
    params.set("radiusMeters", String(query.radiusMeters));
  return params.toString();
}

export function nextPageHref(
  locale: WebLocale,
  query: PoiListQuery,
  cursor: string,
): string {
  return `/${locale}/pois?${serializePoiListQuery({ ...query, cursor })}`;
}

type ParsedValue<T> =
  { kind: "ready"; value: T | undefined } | { kind: "invalid"; field: string };

function parseOptionalString(
  searchParams: URLSearchParams,
  field: string,
): ParsedValue<string> {
  const values = searchParams.getAll(field);
  if (values.length > 1 || values.some((value) => value === "")) {
    return { kind: "invalid", field };
  }
  return { kind: "ready", value: values[0] };
}

function parseOptionalCategory(
  searchParams: URLSearchParams,
): ParsedValue<string> {
  const values = searchParams.getAll("category");
  if (values.length > 1) return { kind: "invalid", field: "category" };
  if (values[0] === "") return { kind: "ready", value: undefined };
  return { kind: "ready", value: values[0] };
}

function parseOptionalUuid(
  searchParams: URLSearchParams,
  field: string,
): ParsedValue<string> {
  const value = parseOptionalString(searchParams, field);
  if (value.kind === "invalid") return value;
  if (value.value !== undefined && !uuidPattern.test(value.value)) {
    return { kind: "invalid", field };
  }
  return value;
}

function parseOptionalInteger(
  searchParams: URLSearchParams,
  field: string,
): ParsedValue<number> {
  const value = parseOptionalString(searchParams, field);
  if (value.kind === "invalid") return value;
  if (value.value === undefined) return { kind: "ready", value: undefined };
  if (!/^[0-9]+$/.test(value.value)) return { kind: "invalid", field };
  return { kind: "ready", value: Number(value.value) };
}

function parseGeo(
  searchParams: URLSearchParams,
): ParsedValue<Pick<PoiListQuery, "latitude" | "longitude" | "radiusMeters">> {
  const rawLatitude = parseOptionalString(searchParams, "latitude");
  const rawLongitude = parseOptionalString(searchParams, "longitude");
  const rawRadius = parseOptionalString(searchParams, "radiusMeters");
  if (rawLatitude.kind === "invalid") return rawLatitude;
  if (rawLongitude.kind === "invalid") return rawLongitude;
  if (rawRadius.kind === "invalid") return rawRadius;

  const supplied = [rawLatitude.value, rawLongitude.value, rawRadius.value];
  if (
    supplied.some((value) => value !== undefined) &&
    supplied.some((value) => value === undefined)
  ) {
    return { kind: "invalid", field: "geo" };
  }
  if (rawLatitude.value === undefined)
    return { kind: "ready", value: undefined };

  const latitude = Number(rawLatitude.value);
  const longitude = Number(rawLongitude.value);
  const radiusMeters = Number(rawRadius.value);
  if (!Number.isFinite(latitude) || latitude < -90 || latitude > 90) {
    return { kind: "invalid", field: "latitude" };
  }
  if (!Number.isFinite(longitude) || longitude < -180 || longitude > 180) {
    return { kind: "invalid", field: "longitude" };
  }
  if (
    !Number.isInteger(radiusMeters) ||
    radiusMeters < 1 ||
    radiusMeters > 50_000
  ) {
    return { kind: "invalid", field: "radiusMeters" };
  }

  return { kind: "ready", value: { latitude, longitude, radiusMeters } };
}

function invalid(field: string): ParsedPoiListQuery {
  return { kind: "invalid-query", field };
}
