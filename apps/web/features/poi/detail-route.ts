import type { Metadata } from "next";

import { webLocales, type WebLocale } from "../../lib/i18n/locales";
import type { PoiDetailOutcome, PoiDetailPage, PoiMedia } from "./model";
import { canonicalPoiHref } from "./slug";

export type PoiDetailRouteAction =
  | { kind: "render"; page: PoiDetailPage }
  | { kind: "not-found" }
  | { kind: "redirect"; canonicalHref: string }
  | { kind: "error" };

export function detailRouteAction(
  outcome: PoiDetailOutcome,
): PoiDetailRouteAction {
  switch (outcome.kind) {
    case "ready":
      return { kind: "render", page: outcome.page };
    case "not-found":
      return { kind: "not-found" };
    case "redirect":
      return { kind: "redirect", canonicalHref: outcome.canonicalHref };
    case "unavailable":
      return { kind: "error" };
    default:
      return assertNever(outcome);
  }
}

export function detailMetadata(
  locale: WebLocale,
  page: PoiDetailPage,
): Metadata {
  const canonical = canonicalPoiHref(locale, page.id, page.name);
  const stableSegment = canonical.slice(canonical.lastIndexOf("/") + 1);
  const image = firstPublicMedia(page);

  return {
    title: page.seoTitle,
    description: page.seoDescription,
    alternates: {
      canonical,
      languages: Object.fromEntries(
        webLocales.map((alternateLocale) => [
          alternateLocale,
          `/${alternateLocale}/pois/${stableSegment}`,
        ]),
      ),
    },
    openGraph: {
      title: page.seoTitle,
      description: page.seoDescription,
      ...(image ? { images: [image.url] } : {}),
    },
  };
}

function firstPublicMedia(page: PoiDetailPage): PoiMedia | undefined {
  return page.cover ?? page.media[0];
}

function assertNever(value: never): never {
  throw new Error(`Unhandled POI detail outcome: ${JSON.stringify(value)}`);
}
