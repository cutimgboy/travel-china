import type {
  PoiDetailPage,
  PoiListItem,
  PoiListOutcome,
  PoiListQuery,
  PoiReader,
} from "../model";
import {
  canonicalPoiHref,
  isCanonicalPoiRouteSegment,
  parsePoiRouteSegment,
} from "../slug";

export function createInMemoryPoiReader(
  records: readonly PoiDetailPage[],
): PoiReader {
  const sortedRecords = [...records].sort(
    (left, right) =>
      left.sortOrder - right.sortOrder || left.id.localeCompare(right.id),
  );

  return {
    async list(query) {
      const filtered = sortedRecords.filter((record) => matches(record, query));
      const start =
        query.cursor === undefined ? 0 : afterCursor(filtered, query.cursor);
      if (start === undefined)
        return { kind: "invalid-query", field: "cursor" };

      const recordsForPage = filtered.slice(start, start + query.limit);
      const hasNextPage = filtered.length > start + query.limit;
      return readyList(
        recordsForPage.map(toListItem),
        query.limit,
        hasNextPage ? recordsForPage.at(-1)?.id : undefined,
      );
    },

    async detail(routeSegment, locale) {
      const route = parsePoiRouteSegment(routeSegment);
      if (!route) return { kind: "not-found" };
      const record = sortedRecords.find(
        (candidate) => candidate.id === route.id,
      );
      if (!record) return { kind: "not-found" };

      const canonicalHref = canonicalPoiHref(locale, record.id, record.name);
      if (!isCanonicalPoiRouteSegment(routeSegment, record.id, record.name)) {
        return { kind: "redirect", canonicalHref };
      }
      return { kind: "ready", page: record };
    },
  };
}

function readyList(
  items: readonly PoiListItem[],
  limit: number,
  nextCursor: string | undefined,
): PoiListOutcome {
  return {
    kind: "ready",
    page: {
      items,
      limit,
      ...(nextCursor === undefined ? {} : { nextCursor }),
    },
  };
}

function afterCursor(
  records: readonly PoiDetailPage[],
  cursor: string,
): number | undefined {
  const index = records.findIndex((record) => record.id === cursor);
  return index === -1 ? undefined : index + 1;
}

function matches(record: PoiDetailPage, query: PoiListQuery): boolean {
  if (query.cityId !== undefined && record.city.id !== query.cityId)
    return false;
  if (query.category !== undefined && record.category !== query.category)
    return false;
  if (
    query.cuisineId !== undefined &&
    (record.categoryDetails.category !== "restaurant" ||
      record.categoryDetails.cuisine.id !== query.cuisineId)
  ) {
    return false;
  }
  if (
    query.facilityId !== undefined &&
    !record.facilities.some((facility) => facility.id === query.facilityId)
  ) {
    return false;
  }
  if (
    query.latitude !== undefined &&
    query.longitude !== undefined &&
    query.radiusMeters !== undefined
  ) {
    if (!record.location) return false;
    const distance = distanceMeters(
      query.latitude,
      query.longitude,
      record.location.latitude,
      record.location.longitude,
    );
    if (distance > query.radiusMeters) return false;
  }
  return true;
}

function toListItem(record: PoiDetailPage): PoiListItem {
  return {
    id: record.id,
    category: record.category,
    locale: record.locale,
    name: record.name,
    ...(record.summary === undefined ? {} : { summary: record.summary }),
    city: record.city,
    ...(record.address === undefined ? {} : { address: record.address }),
    ...(record.location === undefined ? {} : { location: record.location }),
    ...(record.referencePrice === undefined
      ? {}
      : { referencePrice: record.referencePrice }),
    ...(record.cover === undefined ? {} : { cover: record.cover }),
    sortOrder: record.sortOrder,
    updatedAt: record.updatedAt,
  };
}

function distanceMeters(
  latitudeOne: number,
  longitudeOne: number,
  latitudeTwo: number,
  longitudeTwo: number,
): number {
  const radians = Math.PI / 180;
  const latitudeDelta = (latitudeTwo - latitudeOne) * radians;
  const longitudeDelta = (longitudeTwo - longitudeOne) * radians;
  const haversine =
    Math.sin(latitudeDelta / 2) ** 2 +
    Math.cos(latitudeOne * radians) *
      Math.cos(latitudeTwo * radians) *
      Math.sin(longitudeDelta / 2) ** 2;
  return (
    6_371_000 * 2 * Math.atan2(Math.sqrt(haversine), Math.sqrt(1 - haversine))
  );
}
