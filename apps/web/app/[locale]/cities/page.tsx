import { notFound } from "next/navigation";

import { CityList, type CityListState } from "../../../features/city/city-list";
import { citySummaries } from "../../../features/city/cities.fixture";

const allowedLocales = ["zh-CN"] as const;

interface CitiesPageProps {
  params: Promise<{ locale: string }>;
  searchParams: Promise<{ state?: string | string[] }>;
}

function cityListState(state: string | string[] | undefined): CityListState {
  if (state === "loading") return { kind: "loading" };
  if (state === "empty") return { kind: "empty" };
  if (state === "error") {
    return { kind: "error", message: "城市内容暂时不可用，请稍后再试。" };
  }

  return { kind: "ready", cities: citySummaries };
}

export default async function CitiesPage({
  params,
  searchParams,
}: CitiesPageProps) {
  const [{ locale }, query] = await Promise.all([params, searchParams]);

  if (!allowedLocales.includes(locale as (typeof allowedLocales)[number])) {
    notFound();
  }

  return (
    <main className="mx-auto max-w-7xl px-6 py-12 sm:px-10 sm:py-16">
      <CityList state={cityListState(query.state)} />
    </main>
  );
}
