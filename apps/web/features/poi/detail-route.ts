import type { Metadata } from "next";

import { webLocales, type WebLocale } from "../../lib/i18n/locales";
import type { PoiDetailOutcome, PoiDetailPage, PoiMedia } from "./model";
import { canonicalPoiHref, parsePoiRouteSegment } from "./slug";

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
  languages: Partial<Record<WebLocale, string>>,
): Metadata {
  const canonical = canonicalPoiHref(locale, page.id, page.name);
  const image = firstPublicMedia(page);

  return {
    title: page.seoTitle,
    description: page.seoDescription,
    alternates: {
      canonical,
      languages,
    },
    openGraph: {
      title: page.seoTitle,
      description: page.seoDescription,
      ...(image ? { images: [image.url] } : {}),
    },
  };
}

export async function canonicalLanguageAlternates(
  routeSegment: string,
  currentLocale: WebLocale,
  currentPage: PoiDetailPage,
  read: (routeSegment: string, locale: WebLocale) => Promise<PoiDetailOutcome>,
): Promise<Partial<Record<WebLocale, string>>> {
  const entries = await Promise.all(
    webLocales.map(
      async (locale): Promise<readonly [WebLocale, string] | undefined> => {
        if (locale === currentLocale) {
          return [
            locale,
            canonicalPoiHref(locale, currentPage.id, currentPage.name),
          ];
        }

        let outcome: PoiDetailOutcome;
        try {
          outcome = await read(routeSegment, locale);
        } catch {
          return undefined;
        }

        switch (outcome.kind) {
          case "ready":
            return outcome.page.id === currentPage.id
              ? [
                  locale,
                  canonicalPoiHref(locale, outcome.page.id, outcome.page.name),
                ]
              : undefined;
          case "redirect":
            return isCanonicalHrefFor(
              outcome.canonicalHref,
              locale,
              currentPage.id,
            )
              ? [locale, outcome.canonicalHref]
              : undefined;
          case "not-found":
          case "unavailable":
            return undefined;
          default:
            return assertNever(outcome);
        }
      },
    ),
  );

  return Object.fromEntries(
    entries.filter(
      (entry): entry is readonly [WebLocale, string] => entry !== undefined,
    ),
  );
}

function isCanonicalHrefFor(
  href: string,
  locale: WebLocale,
  poiId: string,
): boolean {
  const prefix = `/${locale}/pois/`;
  if (!href.startsWith(prefix) || href.includes("?") || href.includes("#")) {
    return false;
  }
  return parsePoiRouteSegment(href.slice(prefix.length))?.id === poiId;
}

function firstPublicMedia(page: PoiDetailPage): PoiMedia | undefined {
  return page.cover ?? page.media[0];
}

function assertNever(value: never): never {
  throw new Error(`Unhandled POI detail outcome: ${JSON.stringify(value)}`);
}
