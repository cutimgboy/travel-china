import { notFound } from "next/navigation";

import { PoiList } from "../../../features/poi/poi-list";
import { parsePoiListQuery } from "../../../features/poi/query";
import { getPublicPoiReader } from "../../../features/poi/server";
import { isWebLocale } from "../../../lib/i18n/locales";

export const revalidate = 300;

interface Props {
  params: Promise<{ locale: string }>;
  searchParams: Promise<Record<string, string | string[] | undefined>>;
}

export default async function PoisPage({ params, searchParams }: Props) {
  const { locale } = await params;
  if (!isWebLocale(locale)) notFound();

  const parsed = parsePoiListQuery(toSearchParams(await searchParams));
  if (parsed.kind === "invalid-query") {
    return <PoiList locale={locale} outcome={parsed} query={{ limit: 20 }} />;
  }

  const outcome = await getPublicPoiReader().list(parsed.query, locale);
  return <PoiList locale={locale} outcome={outcome} query={parsed.query} />;
}

function toSearchParams(
  value: Record<string, string | string[] | undefined>,
): URLSearchParams {
  const params = new URLSearchParams();
  for (const [key, raw] of Object.entries(value)) {
    if (typeof raw === "string") params.append(key, raw);
    else if (Array.isArray(raw))
      raw.forEach((item) => params.append(key, item));
  }
  return params;
}
