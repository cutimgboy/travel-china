import { cache } from "react";

import type { WebLocale } from "../../lib/i18n/locales";
import { createHttpPoiReader } from "./http-adapter";
import type { PoiReader } from "./model";

let reader: PoiReader | undefined;

export function getPublicPoiReader(): PoiReader {
  reader ??= createHttpPoiReader({ baseURL: publicApiBaseURL() });
  return reader;
}

export const readPoiDetail = cache(
  async (routeSegment: string, locale: WebLocale) =>
    getPublicPoiReader().detail(routeSegment, locale),
);

function publicApiBaseURL(): string {
  const value = process.env.PUBLIC_API_BASE_URL;
  if (!value) {
    throw new Error("PUBLIC_API_BASE_URL must be set for public POI reads.");
  }

  let parsed: URL;
  try {
    parsed = new URL(value);
  } catch {
    throw new Error("PUBLIC_API_BASE_URL must be an absolute HTTP(S) URL.");
  }
  if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
    throw new Error("PUBLIC_API_BASE_URL must be an absolute HTTP(S) URL.");
  }
  return value.replace(/\/$/, "");
}
