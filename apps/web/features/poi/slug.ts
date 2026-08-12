import type { WebLocale } from "../../lib/i18n/locales";

const uuidPattern =
  "[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}";
const routeSegmentPattern = new RegExp(`^(.+)-(${uuidPattern})$`);

export interface ParsedPoiRouteSegment {
  id: string;
  slug: string;
}

export function slugifyPoiName(name: string): string {
  const slug = name
    .normalize("NFKC")
    .trim()
    .replace(/[^\p{L}\p{N}]+/gu, "-")
    .replace(/^-+|-+$/g, "");

  return slug === "" ? "poi" : slug;
}

export function parsePoiRouteSegment(
  routeSegment: string,
): ParsedPoiRouteSegment | undefined {
  const decodedRouteSegment = decodePoiRouteSegment(routeSegment);
  if (decodedRouteSegment === undefined) return undefined;

  const match = decodedRouteSegment.match(routeSegmentPattern);
  if (!match) return undefined;

  const [, slug, id] = match;
  if (!slug || slug.trim() === "") return undefined;

  return { id: id!.toLowerCase(), slug: slug! };
}

export function decodePoiRouteSegment(
  routeSegment: string,
): string | undefined {
  try {
    return decodeURIComponent(routeSegment);
  } catch {
    return undefined;
  }
}

export function isCanonicalPoiRouteSegment(
  routeSegment: string,
  id: string,
  name: string,
): boolean {
  return (
    decodePoiRouteSegment(routeSegment) === canonicalPoiRouteSegment(id, name)
  );
}

function canonicalPoiRouteSegment(id: string, name: string): string {
  return `${slugifyPoiName(name)}-${id}`;
}

export function canonicalPoiHref(
  locale: WebLocale,
  id: string,
  name: string,
): string {
  return `/${locale}/pois/${canonicalPoiRouteSegment(id, name)}`;
}
