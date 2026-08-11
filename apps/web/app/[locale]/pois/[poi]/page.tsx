import type { Metadata } from "next";
import { notFound, permanentRedirect } from "next/navigation";

import {
  canonicalLanguageAlternates,
  detailMetadata,
  detailRouteAction,
} from "../../../../features/poi/detail-route";
import { PoiDetail } from "../../../../features/poi/poi-detail";
import { readPoiDetail } from "../../../../features/poi/server";
import { isWebLocale } from "../../../../lib/i18n/locales";
import { parsePoiRouteSegment } from "../../../../features/poi/slug";

export const revalidate = 300;

interface Props {
  params: Promise<{ locale: string; poi: string }>;
}

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { locale, poi } = await params;
  if (!isWebLocale(locale) || !parsePoiRouteSegment(poi)) {
    notFound();
    return {};
  }

  const action = detailRouteAction(await readPoiDetail(poi, locale));
  switch (action.kind) {
    case "render":
      return detailMetadata(
        locale,
        action.page,
        await canonicalLanguageAlternates(
          poi,
          locale,
          action.page,
          readPoiDetail,
        ),
      );
    case "redirect":
      return { alternates: { canonical: action.canonicalHref } };
    case "not-found":
      notFound();
      return {};
    case "error":
      return {};
    default:
      return assertNever(action);
  }
}

export default async function PoiPage({ params }: Props) {
  const { locale, poi } = await params;
  if (!isWebLocale(locale) || !parsePoiRouteSegment(poi)) {
    notFound();
    return null;
  }

  const action = detailRouteAction(await readPoiDetail(poi, locale));
  switch (action.kind) {
    case "render":
      return <PoiDetail locale={locale} page={action.page} />;
    case "redirect":
      permanentRedirect(action.canonicalHref);
      return null;
    case "not-found":
      notFound();
      return null;
    case "error":
      throw new Error("Public POI detail is unavailable.");
    default:
      return assertNever(action);
  }
}

function assertNever(value: never): never {
  throw new Error(
    `Unhandled POI detail route action: ${JSON.stringify(value)}`,
  );
}
