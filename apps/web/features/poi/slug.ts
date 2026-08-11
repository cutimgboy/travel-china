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
  const match = routeSegment.match(routeSegmentPattern);
  if (!match) return undefined;

  const [, slug, id] = match;
  if (!slug || slug.trim() === "") return undefined;

  return { id: id!.toLowerCase(), slug: slug! };
}

export function canonicalPoiHref(
  locale: WebLocale,
  id: string,
  name: string,
): string {
  return `/${locale}/pois/${slugifyPoiName(name)}-${id}`;
}
